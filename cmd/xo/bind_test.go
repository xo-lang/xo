package main

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestBindGoRemoved: `xo bind` without --c bound Go packages for `use
// go`, removed in 0.56 (decision 0746 stage 2): it is a usage error (exit
// 2) that names --c and the decision, and binds nothing.
func TestBindGoRemoved(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{"xo.mod": "module ex\n"})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"bind", "--dir", dir, "strconv"}, &out, &errOut); code != 2 {
		t.Fatalf("exit %d, want 2\nstdout %q\nstderr %q", code, out.String(), errOut.String())
	}
	if e := errOut.String(); !strings.Contains(e, "decision 0746") || !strings.Contains(e, "xo bind --c") || out.Len() != 0 {
		t.Errorf("stdout %q stderr %q", out.String(), e)
	}
	if _, err := os.Stat(filepath.Join(dir, ".xo")); err == nil {
		t.Errorf("xo bind wrote %s", filepath.Join(dir, ".xo"))
	}
}

// TestBindC runs `xo bind --c` (decision 0116): the binding of a header
// of the module lands in the project's .xo/cbind, with its coverage;
// `xo check` says `use c` needs --no-gc and `xo check --no-gc` accepts it.
func TestBindC(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("clang"); err != nil && os.Getenv("XO_CLANG") == "" {
		t.Skip("clang not found")
	}
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod":      "module ex\n",
		"app/two.h":   "int two_add(int a, int b);\nint two_va(int n, ...);\n",
		"app/two.c":   "#include \"two.h\"\nint two_add(int a, int b) { return a + b; }\nint two_va(int n, ...) { return n; }\n",
		"app/main.xo": "use c \"two.h\" link \"two.c\"\n\nfn main(os: Os) {\n  os.stdio.println(\"${two.two_add(1, 2)}\")\n}\n",
	})
	app := filepath.Join(dir, "app")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"bind", "--c", "--dir", app, "--link", "two.c", "two.h", "no_such_xo.h"}, &out, &errOut); code != 1 {
		t.Fatalf("exit %d, want 1 (one header fails): %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "two.h (") || !strings.Contains(out.String(), "functions 1/2 bound, 1 skipped") || !strings.Contains(errOut.String(), `cannot bind C header "no_such_xo.h"`) {
		t.Errorf("stdout %q stderr %q", out.String(), errOut.String())
	}
	if ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_two_*.xo")); len(ms) != 1 {
		t.Fatalf("binding not in the project cache: %v", ms)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"bind", "--c", "--json", "--dir", app, "two.h"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var res []cBindResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil || len(res) != 1 || res[0].Bound != 1 || res[0].Skipped["two_va"] == "" {
		t.Fatalf("json %s: %v", out.String(), err)
	}
	out.Reset()
	errOut.Reset()
	// `xo check` checks by the native backends' rules, as a build does, so
	// `use c` passes (owner, 2026-10-23, field report 0.26.0 b08)
	if code := run(t, []string{"check", app}, &out, &errOut); code != 0 {
		t.Errorf("check: exit %d, want 0 (use c is valid natively)\n%s%s", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"check", "--no-gc", app}, &out, &errOut); code != 0 {
		t.Fatalf("check --no-gc exit %d: %s%s", code, out.String(), errOut.String())
	}
}

// TestUseCFailsErrors: a `fails` clause (decision 0748 part 4) that
// names a function the header lacks, a void function, a floating point
// result or an unsigned one under `on negative` is XO1109 at the clause,
// one per name; `xo fmt` keeps each clause on a line of its own.
func TestUseCFailsErrors(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	src := "use c \"f.h\" link \"f.c\"\n  fails \"f_none\" \"f_void\" on nonzero errno\n  fails \"f_float\" on zero result\n  fails \"f_unsigned\" on negative errno\n  fails \"f_ok\" on value -1 errno\n\nfn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"f.h":     "void f_void(int a);\ndouble f_float(int a);\nunsigned f_unsigned(int a);\nint f_ok(int a);\n",
		"f.c":     "#include \"f.h\"\nvoid f_void(int a) {}\ndouble f_float(int a) { return a; }\nunsigned f_unsigned(int a) { return a; }\nint f_ok(int a) { return a; }\n",
		"main.xo": src,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"check", dir}, &out, &errOut); code != 1 {
		t.Fatalf("check: exit %d, want 1\n%s%s", code, out.String(), errOut.String())
	}
	all := out.String() + errOut.String()
	for _, want := range []string{
		"main.xo:2:3: error XO1109: `fails` names `f_none`: f.h declares no function `f_none`",
		"main.xo:2:3: error XO1109: `fails` names `f_void`: it returns void",
		"main.xo:3:3: error XO1109: `fails` names `f_float`: `fails` needs an integer or pointer result, not double",
		"main.xo:4:3: error XO1109: `fails` names `f_unsigned`: `on negative` needs a signed result",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
	if n := strings.Count(all, "XO1109"); n != 4 {
		t.Errorf("%d XO1109, want 4 (f_ok applies)\n%s", n, all)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"fmt", "--check", filepath.Join(dir, "main.xo")}, &out, &errOut); code != 0 {
		t.Errorf("fmt --check: exit %d (the fails clauses do not round trip)\n%s%s", code, out.String(), errOut.String())
	}
}

// TestBindCIncludedHeaderSameBase: a header on the include path that
// includes another of the same base name first (macOS unistd.h includes
// sys/unistd.h) binds the one the line names. The binder took the first
// declaration whose file ended in /unistd.h and bound sys/unistd.h's 7
// functions instead of unistd.h's (task #736, 2026-12-01).
func TestBindCIncludedHeaderSameBase(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	inc := writeFiles(t, map[string]string{
		"dupbase.h":     "#include <sub/dupbase.h>\nint dup_outer(int a);\n",
		"sub/dupbase.h": "int dup_inner(int a);\n",
	})
	setenv(t, "CPATH", inc)
	dir := writeFiles(t, map[string]string{"xo.mod": "module ex\n"})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"bind", "--c", "--json", "--dir", dir, "dupbase.h"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var res []cBindResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil || len(res) != 1 {
		t.Fatalf("json %s: %v", out.String(), err)
	}
	ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_dupbase_*.xo"))
	if len(ms) != 1 {
		t.Fatalf("binding files %v", ms)
	}
	b, _ := os.ReadFile(ms[0])
	if !strings.Contains(string(b), "fn dup_outer(") || strings.Contains(string(b), "fn dup_inner(") {
		t.Errorf("bound the wrong dupbase.h (%d bound)\n%s", res[0].Bound, b)
	}
}

// TestUseCInErrors: an `in` clause (decision 0748 part 7) that names a
// function the header lacks, a position past its parameters or one that
// is not a pointer is XO1110 at the clause, one per name; a clause that
// applies is accepted, and `xo fmt` keeps each clause on its own line.
func TestUseCInErrors(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	src := "use c \"f.h\" link \"f.c\"\n  in \"f_none\" 1\n  in \"f_two\" 3\n  in \"f_num\" 1\n  in \"f_ok\" 1\n\nfn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"f.h":     "int f_two(int *p, int n);\nint f_num(int a);\nint f_ok(int *p);\n",
		"f.c":     "#include \"f.h\"\nint f_two(int *p, int n) { return n; }\nint f_num(int a) { return a; }\nint f_ok(int *p) { return *p; }\n",
		"main.xo": src,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"check", dir}, &out, &errOut); code != 1 {
		t.Fatalf("check: exit %d, want 1\n%s%s", code, out.String(), errOut.String())
	}
	all := out.String() + errOut.String()
	for _, want := range []string{
		"main.xo:2:3: error XO1110: `in` names `f_none`: f.h declares no function `f_none`",
		"main.xo:3:3: error XO1110: `in` names `f_two`:",
		"main.xo:4:3: error XO1110: `in` names `f_num`:",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
	if n := strings.Count(all, "XO1110"); n != 3 {
		t.Errorf("%d XO1110, want 3 (f_ok applies)\n%s", n, all)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"fmt", "--check", filepath.Join(dir, "main.xo")}, &out, &errOut); code != 0 {
		t.Errorf("fmt --check: exit %d (the in clauses do not round trip)\n%s%s", code, out.String(), errOut.String())
	}
}

// TestUseCNullable: a `nullable` clause (xw decision #575 on ADR 0748)
// makes a flat struct pointer `S?`: Some passes a pointer to a copy,
// None passes NULL, for a const pointer, a pointer copied back (inout)
// and a function under `fails` too. Without the clause there was no way
// to pass NULL (SetConsoleCursorInfo's, CreateProcessW's
// lpProcessAttributes). A lone number pointer an `in` clause names takes
// `N?` the same way (xw decision #577: UpdateProcThreadAttribute's
// lpReturnSize must be NULL). A const wide string takes `Str?` (task
// #1126): None passes NULL, Some("") an empty string.
func TestUseCNullable(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"np.h":   "#include <wchar.h>\nstruct np_pt { int x; int y; };\nstruct np_pt np_make(int x, int y);\nint np_sum(const struct np_pt *p, int d);\nint np_bump(struct np_pt *p);\nint np_fail(const struct np_pt *p);\nlong long np_num(unsigned long long *n);\nlong long np_wlen(const wchar_t *s);\n",
		"np.c": "#include <stddef.h>\n#include \"np.h\"\nstruct np_pt np_make(int x, int y) { struct np_pt p = {x, y}; return p; }\n" +
			"int np_sum(const struct np_pt *p, int d) { return p == NULL ? -d : p->x + p->y + d; }\n" +
			"int np_bump(struct np_pt *p) { if (p == NULL) return -1; p->x += 10; return 0; }\n" +
			"int np_fail(const struct np_pt *p) { return p == NULL ? -5 : p->x; }\n" +
			"long long np_num(unsigned long long *n) { return n == NULL ? -1 : (long long)*n; }\n" +
			"long long np_wlen(const wchar_t *s) { return s == NULL ? -1 : (long long)wcslen(s); }\n",
		"main.xo": "use c \"np.h\" link \"np.c\"\n  fails \"np_fail\" on negative result\n  in \"np_num\" 1\n  nullable \"np_sum\" \"np_bump\" 1\n  nullable \"np_fail\" 1\n  nullable \"np_num\" 1\n  nullable \"np_wlen\" 1\n\n" +
			"fn main(os: Os) {\n  let p = np.np_make(3, 4)\n  let (r, q) = np.np_bump(Some(p))\n  let (rn, _) = np.np_bump(None)\n" +
			"  let f = match np.np_fail(None) {\n    Ok(v) => \"ok ${v}\"\n    Err(_) => \"err\"\n  }\n" +
			"  let g = match np.np_fail(Some(p)) {\n    Ok(v) => \"ok ${v}\"\n    Err(_) => \"err\"\n  }\n" +
			"  os.stdio.println(\"${np.np_sum(Some(p), 1)} ${np.np_sum(None, 7)} ${r} ${q.x} ${rn} ${f} ${g} ${np.np_num(Some(UInt64(9)))} ${np.np_num(None)} ${np.np_wlen(Some(\"h\u00e9llo\"))} ${np.np_wlen(Some(\"\"))} ${np.np_wlen(None)}\")\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "8 -7 0 13 -1 err ok 3 9 -1 5 0 -1\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"fmt", "--check", filepath.Join(dir, "main.xo")}, &out, &errOut); code != 0 {
		t.Errorf("fmt --check: exit %d (the nullable clauses do not round trip)\n%s%s", code, out.String(), errOut.String())
	}
}

// TestUseCNullableErrors: a `nullable` clause naming a function the
// header lacks, a position past its parameters or a parameter that is
// not a pointer to a flat struct is XO1112 at the clause, one per name;
// a clause that applies is accepted.
func TestUseCNullableErrors(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	src := "use c \"f.h\" link \"f.c\"\n  nullable \"f_none\" 1\n  nullable \"f_two\" 3\n  nullable \"f_int\" 1\n  nullable \"f_ok\" 1\n\nfn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n"
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"f.h":     "struct f_pt { int x; };\nint f_two(const struct f_pt *p, int n);\nint f_int(const int *p);\nint f_ok(const struct f_pt *p);\n",
		"f.c":     "#include \"f.h\"\nint f_two(const struct f_pt *p, int n) { return n; }\nint f_int(const int *p) { return *p; }\nint f_ok(const struct f_pt *p) { return p ? p->x : 0; }\n",
		"main.xo": src,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"check", dir}, &out, &errOut); code != 1 {
		t.Fatalf("check: exit %d, want 1\n%s%s", code, out.String(), errOut.String())
	}
	all := out.String() + errOut.String()
	for _, want := range []string{
		"main.xo:2:3: error XO1112: `nullable` names `f_none`: f.h declares no function `f_none`",
		"main.xo:3:3: error XO1112: `nullable` names `f_two`: position 3 is past its 2 parameters",
		"main.xo:4:3: error XO1112: `nullable` names `f_int`: parameter 1 is not a pointer to a flat struct",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
	if n := strings.Count(all, "XO1112"); n != 3 {
		t.Errorf("%d XO1112, want 3 (f_ok applies)\n%s", n, all)
	}
}

// TestUseCKernProcDarwin is decision 0748's darwin proof: sysctl's
// KERN_PROC entry for the process through the system header, its MIB a
// View and its new value an empty Bytes (NULL) under `in "sysctl" 1 5`,
// read with the accessors of struct kinfo_proc (its nested struct eproc
// too), beside getpgid from unistd.h. unistd.h declares unwhiteout,
// which libSystem does not export: the link dead-strips the adapters the
// program does not call, or it fails on an undefined symbol.
func TestUseCKernProcDarwin(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" {
		t.Skip("darwin's sysctl KERN_PROC")
	}
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"main.xo": `use c "sys/sysctl.h"
  in "sysctl" 1 5
use c "unistd.h"

fn main(os: Os) {
  let pid = unistd.getpid()
  let mib = view_of([Int32(sysctl.CTL_KERN), Int32(sysctl.KERN_PROC), Int32(sysctl.KERN_PROC_PID), pid])
  let n = UInt64(sysctl.kinfo_proc_size())
  let (rc, b, got) = sysctl.sysctl(mib, n, Bytes.zeroed(0))
  os.stdio.println("rc ${rc} full ${got == n}")
  os.stdio.println("pid ${sysctl.kinfo_proc_kp_proc_p_pid(b) == pid}")
  os.stdio.println("ppid ${sysctl.kinfo_proc_kp_eproc_e_ppid(b) == unistd.getppid()}")
  os.stdio.println("pgid ${sysctl.kinfo_proc_kp_eproc_e_pgid(b) == unistd.getpgid(0)} ${unistd.getpgid(pid) == unistd.getpgrp()}")
  os.stdio.println("comm ${sysctl.kinfo_proc_kp_proc_p_comm(b).len() > 0}")
}
`,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--no-gc", dir}, &out, &errOut); code != 0 {
		t.Fatalf("run: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	if want := "rc 0 full true\npid true\nppid true\npgid true true\ncomm true\n"; out.String() != want {
		t.Errorf("stdout %q, want %q\nstderr %s", out.String(), want, errOut.String())
	}
}

// TestInlineStrWarnsOffArm64: --inline-str works on the native arm64
// backend only (decision 0370); a build where it does nothing says so
// instead of accepting it silently (Intel tester, 0.32.0), and an arm64
// build does not warn.
func TestInlineStrWarnsOffArm64(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"main.xo": "fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n",
	})
	for _, c := range []struct {
		backend string
		warn    bool
	}{{"amd64", true}, {"arm64", false}} {
		var out, errOut bytes.Buffer
		code := run(t, []string{"build", "--backend=" + c.backend, "--inline-str", "-o", filepath.Join(dir, "prog-"+c.backend), dir}, &out, &errOut)
		if code != 0 {
			t.Fatalf("build --backend=%s --inline-str: exit %d\n%s%s", c.backend, code, out.String(), errOut.String())
		}
		got := strings.Contains(errOut.String(), "--inline-str has no effect here")
		if got != c.warn {
			t.Errorf("build --backend=%s --inline-str: warned %v, want %v\n%s", c.backend, got, c.warn, errOut.String())
		}
	}
}

// The h1 hashes of testdata/goproxy's synthetic example.com/top v1.0.0.
const (
	topSum    = "h1:mQgP8iM1qrNwUXzGFEMyuvgIhqc8aGeDqP53BfeWUOc="
	topModSum = "h1:9sH8E+n3/TzkC5xDbX0fMVl4CSZkfi4asaW3+Kn3Fcg="
)

// TestUseCLengthNotAString: a `void *` before a `const char *` whose
// name reads "len" inside "filename" (BackupEventLogA(HANDLE,
// LPCSTR lpBackupFileName) in windows.h) is not a buffer and its length:
// the adapter referenced the string as a length and did not compile
// (task #736). The function is skipped; the rest of the header builds.
// A buffer's length passed by pointer before a capacity (CryptEncrypt's
// `BYTE *pbData, DWORD *pdwDataLen, DWORD dwBufLen`) is that length, not
// a second buffer, which also referenced an undeclared argument.
func TestUseCLengthNotAString(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"bk.h": "int bk_backup(void *h, const char *lpBackupFileName);\nint bk_one(int a);\n" +
			"int bk_enc(unsigned char *pbData, unsigned int *pdwDataLen, unsigned int dwBufLen);\n",
		"bk.c": "#include \"bk.h\"\nint bk_backup(void *h, const char *lpBackupFileName) { return 0; }\nint bk_one(int a) { return a + 1; }\n" +
			"int bk_enc(unsigned char *pbData, unsigned int *pdwDataLen, unsigned int dwBufLen) { for (unsigned i = 0; i < 3 && i < dwBufLen; i++) pbData[i] = 'a' + i; *pdwDataLen = 3; return 1; }\n",
		"main.xo": "use c \"bk.h\" link \"bk.c\"\n\nfn main(os: Os) {\n  os.stdio.println(\"${bk.bk_one(1)}\")\n" +
			"  let (ok, data, n) = bk.bk_enc(8, 8)\n  os.stdio.println(\"${ok} ${data.to_str() ?? \"?\"} ${n}\")\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "2\n1 abc 3\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
	ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_bk_*.xo"))
	if len(ms) != 1 {
		t.Fatalf("binding: %v", ms)
	}
	b, _ := os.ReadFile(ms[0])
	if !strings.Contains(string(b), "// skip: bk_backup: parameter h:") {
		t.Errorf("bk_backup is not skipped at h:\n%s", b)
	}
}

// TestUseCHandleTypedef: a typedef of non-const void * not named P... or
// LP... (HANDLE, HPCON) binds as a handle type (decision #572 on ADR
// 0748): a result is `Handle?` with None for NULL, a parameter takes
// `Handle?` (None passes NULL), and a PHANDLE with no length after it is
// an out handle, an extra `Handle?` result; PVOID stays unbound.
func TestUseCHandleTypedef(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"hd.h": "typedef void *HANDLE;\ntypedef HANDLE *PHANDLE;\ntypedef void *PVOID;\n" +
			"HANDLE h_open(int n);\nint h_get(HANDLE h);\nint h_make(int n, PHANDLE out);\nint h_pv(PVOID p);\n" +
			"typedef struct _PI { HANDLE hProcess; unsigned dwId; } PI, *LPPI;\nint pi_fill(int n, LPPI pi);\nint pi_read(const PI *pi);\nPI pi_ret(int n);\n",
		"hd.c": "#include <stdlib.h>\n#include \"hd.h\"\n" +
			"HANDLE h_open(int n) { if (n < 0) return 0; int *p = malloc(sizeof *p); *p = n; return p; }\n" +
			"int h_get(HANDLE h) { return h ? *(int *)h : -1; }\n" +
			"int h_make(int n, PHANDLE out) { *out = h_open(n); return *out != 0; }\n" +
			"int h_pv(PVOID p) { return p != 0; }\n" +
			"int pi_fill(int n, LPPI pi) { pi->hProcess = h_open(n); pi->dwId = (unsigned)n + 1; return 1; }\n" +
			"int pi_read(const PI *pi) { return h_get(pi->hProcess) * 100 + (int)pi->dwId; }\n" +
			"PI pi_ret(int n) { PI p = { h_open(n), 9 }; return p; }\n",
		"main.xo": "use c \"hd.h\" link \"hd.c\"\n\nfn name(h: hd.Handle?) -> Str {\n  match h {\n    Some(_) => \"some\"\n    None => \"none\"\n  }\n}\n\n" +
			"fn main(os: Os) {\n  let a = hd.h_open(5)\n  let b = hd.h_open(-1)\n  os.stdio.println(\"${hd.h_get(a)} ${hd.h_get(b)} ${name(a)} ${name(b)} ${hd.h_get(None)}\")\n" +
			"  let (r, o) = hd.h_make(7)\n  os.stdio.println(\"${r} ${hd.h_get(o)}\")\n  let (r2, o2) = hd.h_make(-1)\n  os.stdio.println(\"${r2} ${name(o2)}\")\n" +
			"  let p0 = hd.pi_ret(-1)\n  let (_, p) = hd.pi_fill(4, p0)\n  os.stdio.println(\"${hd.pi_read(p)} ${name(p.h_process)} ${name(p0.h_process)} ${p.dw_id} ${hd.pi_read(p0)}\")\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "5 -1 some none -1\n1 7\n0 none\n405 some none 5 -91\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
	ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_hd_*.xo"))
	if len(ms) != 1 {
		t.Fatalf("binding: %v", ms)
	}
	b, _ := os.ReadFile(ms[0])
	for _, want := range []string{"/// C: HANDLE\nstruct Handle {}", "fn h_make(n: Int32) -> (Int32, Handle?)", "// skip: h_pv: parameter p:", "  h_process: Handle?\n"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("binding lacks %q:\n%s", want, b)
		}
	}
}

// TestUseCLocalUmbrella: a local header with no declarations of its own
// (a w.h of #include <windows.h> and <tlhelp32.h>) binds what its
// includes declare outside the C library, and its own macros (decision
// #572 on ADR 0748, item 4); it bound nothing before. A macro whose
// body calls a function-like macro (PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
// item 5) is a constant.
func TestUseCLocalUmbrella(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"inner.h": "int in_add(int a, int b);\n#define IN_K 4\n",
		"inner.c": "#include \"inner.h\"\nint in_add(int a, int b) { return a + b; }\n",
		"w.h":     "#include <stdint.h>\n#include \"inner.h\"\n#define W_X 3\n#define PV(n, a) ((n) | ((a) ? 0x100 : 0))\n#define W_PV PV(22, 1)\n",
		"main.xo": "use c \"w.h\" link \"inner.c\"\n\nfn main(os: Os) {\n  os.stdio.println(\"${w.in_add(1, 2)} ${w.IN_K} ${w.W_X} ${w.W_PV}\")\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "3 4 3 278\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
}

// TestUseCAllocator: an incomplete struct pointer followed by a size
// pointer (InitializeProcThreadAttributeList's shape) binds as an
// allocator (decision #573 on ADR 0748): the adapter asks for the size,
// allocates, calls again and returns the block as `T?` (None for size
// 0); other functions take the handle; the block is freed at the
// handle's last release, so 200 dropped 1 MB lists leave the heap about
// where it was (they leaked before the free). A function that returns
// the type is skipped. The heap in use is mallinfo2's on Linux, the
// default zone's on macOS and the process heap's (UCRT's malloc) on
// Windows (task #1140).
func TestUseCAllocator(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, allocatorFiles())
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "3 42 none true\n13 7 7 66\n11 111 90 -1\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
	ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_al_*.xo"))
	if len(ms) != 1 {
		t.Fatalf("binding: %v", ms)
	}
	b, _ := os.ReadFile(ms[0])
	for _, want := range []string{"/// @c_owned", "fn al_init(count: Int32) -> ALIST?", "fn al_set(l: ALIST, i: Int32, v: Int32)", "// skip: al_raw: result: ALIST, a block an allocator", "fn al_put_hpc(l: ALIST, lp_value: Hpc?, cb_size: UInt64)", "fn al_put_alist(l: ALIST, lp_value: ALIST?, cb_size: UInt64)", "fn al_env(lp_environment: Bytes) -> Int32", "fn al_upd(l: ALIST, lp_value: Bytes, lp_previous_value: Bytes, lp_return_size: UInt64) -> Int32", "functions 8/9"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("binding lacks %q:\n%s", want, b)
		}
	}
}

// allocatorFiles: TestUseCAllocator's program (InitializeProcThreadAttributeList's
// allocator shape, its heap growth after 200 dropped 1 MB blocks).
func allocatorFiles() map[string]string {
	return map[string]string{
		"xo.mod": "module ex\n",
		"al.h": "typedef struct _ALIST *PALIST;\ntypedef unsigned long long SIZE_T, *PSIZE_T;\n" +
			"int al_init(PALIST l, int count, PSIZE_T lpSize);\nint al_get(PALIST l, int i);\nvoid al_set(PALIST l, int i, int v);\nlong long al_heap(void);\nPALIST al_raw(void);\ntypedef void *HPC;\nHPC hpc_new(int n);\nint al_put(PALIST l, void *lpValue, SIZE_T cbSize);\n" +
			"int al_upd(PALIST l, void *lpValue, SIZE_T cbSize, void *lpPreviousValue, PSIZE_T lpReturnSize);\nint al_env(void *lpEnvironment);\n",
		"al.c": "#include <stdlib.h>\n#include <string.h>\n#ifdef __APPLE__\n#include <malloc/malloc.h>\n#elif defined(_WIN32)\ntypedef struct { unsigned long cb; unsigned long long allocated, committed, reserved, max_reserve; } heap_sum;\n__declspec(dllimport) void *__stdcall GetProcessHeap(void);\n__declspec(dllimport) int __stdcall HeapSummary(void *heap, unsigned long flags, heap_sum *s);\n#else\n#include <malloc.h>\n#endif\n#include \"al.h\"\n" +
			"int al_init(PALIST l, int count, PSIZE_T lpSize) { SIZE_T need = (SIZE_T)count * sizeof(int); if (!l || *lpSize < need) { *lpSize = need; return 0; } memset(l, 0, need); ((int *)l)[0] = count; return 1; }\n" +
			"int al_get(PALIST l, int i) { return l ? ((int *)l)[i] : -1; }\n" +
			"void al_set(PALIST l, int i, int v) { ((int *)l)[i] = v; }\n" +
			"long long al_heap(void) {\n#ifdef __APPLE__\n\tmalloc_statistics_t st;\n\tmalloc_zone_statistics(NULL, &st);\n\treturn (long long)st.size_in_use;\n#elif defined(_WIN32)\n\theap_sum s = {sizeof s};\n\tHeapSummary(GetProcessHeap(), 0, &s);\n\treturn (long long)s.allocated;\n#else\n\tstruct mallinfo2 m = mallinfo2();\n\treturn (long long)(m.uordblks + m.hblkhd);\n#endif\n}\n" +
			"PALIST al_raw(void) { return 0; }\n" +
			"HPC hpc_new(int n) { int *p = malloc(sizeof *p); *p = n; return p; }\n" +
			"int al_put(PALIST l, void *lpValue, SIZE_T cbSize) { (void)l; return (int)cbSize + (lpValue ? *(unsigned char *)lpValue : -1); }\n" +
			"int al_upd(PALIST l, void *lpValue, SIZE_T cbSize, void *lpPreviousValue, PSIZE_T lpReturnSize) { (void)l; (void)lpValue; return (int)cbSize + (lpPreviousValue ? 100 : 0) + (lpReturnSize ? (int)*lpReturnSize : -1000); }\n" +
			"int al_env(void *lpEnvironment) { return lpEnvironment ? *(unsigned char *)lpEnvironment : -1; }\n",
		"main.xo": "use c \"al.h\" link \"al.c\"\n  in \"al_put\" 2\n  in \"al_upd\" 2 4 5\n  in \"al_env\" 1\n\nfn main(os: Os) {\n  let keep = al.al_init(3)\n  match keep {\n    Some(l) => al.al_set(l, 1, 42)\n    None => {}\n  }\n" +
			"  let before = al.al_heap()\n  var i = 0\n  while i < 200 {\n    match al.al_init(262144) {\n      Some(l) => al.al_set(l, 1, 7)\n      None => {}\n    }\n    i += 1\n  }\n  let grown = al.al_heap() - before\n" +
			"  let got = match keep {\n    Some(l) => \"${al.al_get(l, 0)} ${al.al_get(l, 1)}\"\n    None => \"none\"\n  }\n  let empty = match al.al_init(0) {\n    Some(_) => \"some\"\n    None => \"none\"\n  }\n" +
			"  os.stdio.println(\"${got} ${empty} ${grown < 50000000}\")\n" +
			"  let h = al.hpc_new(5)\n  match keep {\n    Some(l) => os.stdio.println(\"${al.al_put_hpc(l, h, 8)} ${al.al_put_hpc(l, None, 8)} ${al.al_put_alist(l, keep, 4)} ${al.al_put(l, \"A\".bytes())}\")\n    None => {}\n  }\n" +
			"  match keep {\n    Some(l) => os.stdio.println(\"${al.al_upd_hpc(l, h, 8, \"\".bytes(), 3)} ${al.al_upd_hpc(l, h, 8, \"x\".bytes(), 3)} ${al.al_env(\"Z\".bytes())} ${al.al_env(\"\".bytes())}\")\n    None => {}\n  }\n}\n",
	}
}

// TestUseCAllocatorStdVariant: TestUseCAllocator's program built against
// std's separate variant, as every build is once `xo dev stdcache` (or a
// background build) has made it (task #1613). A linux `use c` program
// links that way through Xo's ELF linker since task #1572, and the
// store, built for a link with no C library, defined `free` weak: the
// adapter's free of glibc's calloc block went to std's allocator and all
// 200 blocks stayed allocated (grown 210,534,400 bytes). The binary
// defines no `free` of its own: the C library's frees what it made.
func TestUseCAllocatorStdVariant(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("the store link with glibc is linux's (task #1572)")
	}
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	cache := t.TempDir()
	setenv(t, "XO_CACHE_HOME", cache)
	setenv(t, "XO_BIN_CACHE", "off")
	// std's variants: separate compilation's default, whatever a gate
	// exports (sepcompDefault)
	sepcompDefault(t)
	// std's variants need the backend cache: on, in the test's own
	// directory, whatever the run's environment says (the ctier runs
	// with XO_BACKEND_CACHE=off, and stdcache then refused)
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	for _, conc := range []string{"0", "1"} {
		var out, errOut bytes.Buffer
		if code := run(t, []string{"dev", "stdcache", "--conc=" + conc}, &out, &errOut); code != 0 {
			t.Fatalf("xo dev stdcache --conc=%s: exit %d\n%s%s", conc, code, out.String(), errOut.String())
		}
	}
	dir := writeFiles(t, allocatorFiles())
	bin := filepath.Join(t.TempDir(), "al")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "--phase-times", "-o", bin, dir}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	if !strings.Contains(errOut.String(), "cache std ") {
		t.Fatalf("the build did not use std's variant (no \"cache std\" line):\n%s", errOut.String())
	}
	got, err := exec.Command(bin).Output()
	if err != nil || string(got) != "3 42 none true\n13 7 7 66\n11 111 90 -1\n" {
		t.Errorf("run: %v stdout %q (the third word is whether 200 dropped 1 MB blocks were freed)", err, got)
	}
	f, err := elf.Open(bin)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	syms, _ := f.Symbols()
	for _, s := range syms {
		if s.Section != elf.SHN_UNDEF && (s.Name == "free" || s.Name == "malloc" || s.Name == "calloc" || s.Name == "realloc") {
			t.Errorf("the binary defines %s (%v): a program linked with glibc takes the C library's", s.Name, elf.ST_BIND(s.Info))
		}
	}
}

// TestUseCStdVariantMatrix (task #1613, lead 2026-12-06): `xo build`
// and `xo test` of a linux `use c` program and of one without C, first
// with no std variant, then twice once std's variants and test variants
// are built (`xo dev stdcache`), the second time from the half the first
// kept. #1613's first fix took std's weak exit, free, memcpy ... out of
// the link's globals for glibc's, and the half kept from that link lost
// them: from the second test run on, "exit is not defined".
func TestUseCStdVariantMatrix(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("the store link with glibc is linux's (task #1572)")
	}
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	setenv(t, "XO_CACHE_HOME", t.TempDir())
	setenv(t, "XO_BIN_CACHE", "off")
	// std's variants: separate compilation's default, whatever a gate
	// exports (sepcompDefault)
	sepcompDefault(t)
	setenv(t, "XO_TEST_CACHE", "off")
	// std's variants need the backend cache: on, in the test's own
	// directory, whatever the run's environment says (the ctier runs
	// with XO_BACKEND_CACHE=off, and stdcache then refused)
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	files := allocatorFiles()
	// a binding's names are its file's (main.xo's), so the test reaches
	// the C through a function there
	files["main.xo"] += "\nfn c_ok() -> Bool {\n  al.al_env(\"Z\".bytes()) == 90 && al.al_init(3).is_some()\n}\n"
	files["main_test.xo"] = "test \"the C library\" {\n  expect(c_ok()) == true\n}\n"
	cdir := writeFiles(t, files)
	pdir := writeFiles(t, map[string]string{
		"xo.mod":       "module plain\n",
		"main.xo":      "fn twice(n: Int) -> Int { n * 2 }\n\nfn main(os: Os) {\n  os.stdio.println(\"${twice(21)}\")\n  os.proc.exit(0)\n}\n",
		"main_test.xo": "test \"twice\" {\n  expect(twice(4)) == 8\n}\n",
	})
	xo := func(stage string, args ...string) string {
		t.Helper()
		var out, errOut bytes.Buffer
		if code := run(t, args, &out, &errOut); code != 0 {
			t.Fatalf("%s: xo %s: exit %d\n%s%s", stage, strings.Join(args, " "), code, out.String(), errOut.String())
		}
		return out.String() + errOut.String()
	}
	round := func(stage string, variant bool) {
		t.Helper()
		cbin := filepath.Join(t.TempDir(), "al")
		got := xo(stage+" build use c", "build", "--phase-times", "-o", cbin, cdir)
		if variant && !strings.Contains(got, "cache std ") {
			t.Fatalf("%s: the build did not use std's variant (no \"cache std\" line):\n%s", stage, got)
		}
		if o, err := exec.Command(cbin).Output(); err != nil || string(o) != "3 42 none true\n13 7 7 66\n11 111 90 -1\n" {
			t.Errorf("%s: run: %v stdout %q", stage, err, o)
		}
		got = xo(stage+" test use c", "test", "--real", "--phase-times", cdir)
		if variant && !strings.Contains(got, "test=1") {
			t.Fatalf("%s: the test did not use std's test variant (no test=1 line):\n%s", stage, got)
		}
		if !strings.Contains(got, "ok: 1 passed") {
			t.Errorf("%s: test use c:\n%s", stage, got)
		}
		pbin := filepath.Join(t.TempDir(), "plain")
		xo(stage+" build plain", "build", "-o", pbin, pdir)
		if o, err := exec.Command(pbin).Output(); err != nil || string(o) != "42\n" {
			t.Errorf("%s: run plain: %v stdout %q", stage, err, o)
		}
		if got := xo(stage+" test plain", "test", pdir); !strings.Contains(got, "ok: 1 passed") {
			t.Errorf("%s: test plain:\n%s", stage, got)
		}
	}
	round("no variant", false)
	for _, a := range [][]string{{"--conc=0"}, {"--conc=1"}, {"--test", "--conc=0"}, {"--test", "--conc=1"}} {
		xo("stdcache", append([]string{"dev", "stdcache"}, a...)...)
	}
	round("variant, first", true)
	round("variant, again (the kept half)", true)
}

// TestUseCWideField: a wide char array field (PROCESSENTRY32W's WCHAR
// szExeFile[260], task #736) reads and sets as a Str in an owned block
// and over Bytes, cut to leave a NUL; and Win32's nNumberOfBytesToRead
// is a length, so ReadFile's buffer binds (rd).
func TestUseCWideField(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"wf.h": "#include <wchar.h>\ntypedef wchar_t WCHAR;\ntypedef struct tagPE { unsigned int dwSize; WCHAR szExe[8]; } PE;\ntypedef struct tagPO { int k; WCHAR szName[8]; } PO, *LPPO;\n" +
			"int po_fill(LPPO p);\nint po_len(LPPO p);\nint rd(void *lpBuffer, unsigned nNumberOfBytesToRead, unsigned *lpNumberOfBytesRead);\n",
		"wf.c": "#include <string.h>\n#include \"wf.h\"\n" +
			"int po_fill(LPPO p) { const wchar_t *s = L\"h\\u00e9llo\"; int i = 0; for (; s[i]; i++) p->szName[i] = s[i]; p->szName[i] = 0; return i; }\n" +
			"int po_len(LPPO p) { int i = 0; while (p->szName[i]) i++; return i * 1000 + (int)p->szName[0]; }\n" +
			"int rd(void *lpBuffer, unsigned nNumberOfBytesToRead, unsigned *lpNumberOfBytesRead) { memcpy(lpBuffer, \"abc\", 3); *lpNumberOfBytesRead = 3; return (int)nNumberOfBytesToRead; }\n",
		"main.xo": "use c \"wf.h\" link \"wf.c\"\n\nfn main(os: Os) {\n  let p = wf.tag_po_new()\n  let n = wf.po_fill(Some(p))\n  os.stdio.println(\"${n} ${wf.tag_po_sz_name(p)}\")\n" +
			"  wf.tag_po_set_sz_name(p, \"xyz\")\n  os.stdio.println(\"${wf.po_len(Some(p))} ${wf.tag_po_sz_name(p)}\")\n" +
			"  wf.tag_po_set_sz_name(p, \"abcdefghij\")\n  os.stdio.println(\"${wf.po_len(Some(p))} ${wf.tag_po_sz_name(p)}\")\n" +
			"  let b = wf.tag_pe_set_sz_exe(\"\".bytes(), \"é\U0001F600z\")\n  os.stdio.println(\"${wf.tag_pe_sz_exe(b)} ${wf.tag_pe_sz_exe(\"\".bytes())}|\")\n" +
			"  let (r, buf, got) = wf.rd(5, 0)\n  os.stdio.println(\"${r} ${buf.len()} ${got} ${buf[0..Int(got)].to_str_lossy()}\")\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "5 héllo\n3120 xyz\n7097 abcdefg\né\U0001F600z |\n5 5 3 abc\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
}

// TestUseCWin32: the Win32 process API Crosswalk needs, through use c
// alone (task #736, ADR 0748 part 8): a Job with KILL_ON_JOB_CLOSE
// (SetInformationJobObject over the extended limit accessors), a
// CREATE_SUSPENDED child found by Toolhelp32 (PROCESSENTRY32W's szExeFile
// and parent pid) and assigned to the job, its exit code after
// ResumeThread, a second child killed by closing the job, and ConPTY
// (CreatePseudoConsole, an attribute list in STARTUPINFOEXW,
// UpdateProcThreadAttribute with the HPCON, ReadFile of the console's
// output). It runs on Windows (windows/amd64 and windows/arm64, with
// clang there); elsewhere, with XO_WINSYSROOT set, it cross-builds for
// windows/arm64 only.
func TestUseCWin32(t *testing.T) {
	t.Parallel()
	needClang(t)
	cross := runtime.GOOS != "windows"
	if cross && os.Getenv("XO_WINSYSROOT") == "" {
		t.Skip("needs Windows, or XO_WINSYSROOT to cross-build")
	}
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module ex\n",
		"w.h":     "#include <windows.h>\n#include <tlhelp32.h>\n",
		"main.xo": usecWin32Main,
	})
	var out, errOut bytes.Buffer
	if cross {
		if code := run(t, []string{"build", "--target=windows/arm64", "-o", filepath.Join(dir, "a.exe"), dir}, &out, &errOut); code != 0 {
			t.Fatalf("build: exit %d\n%s", code, errOut.String())
		}
		return
	}
	want := "job true true\nchild true true cmd.exe true\nexit 0 7\nkill true 258 0\npty true true 0 true\nspawn true true\nread true\n"
	exe := filepath.Join(dir, "a.exe")
	if code := run(t, []string{"build", "-o", exe, dir}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d\n%s", code, errOut.String())
	}
	// a deadline of its own: a wait that never ends (a ConPTY read) shows
	// the lines printed before it, not the package's 10 minute timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var got, gotErr bytes.Buffer
	cmd := exec.CommandContext(ctx, exe)
	cmd.Stdout, cmd.Stderr = &got, &gotErr
	err := cmd.Run()
	if err != nil || got.String() != want {
		t.Fatalf("run: %v (deadline: %v) stdout %q, want %q\n%s", err, ctx.Err(), got.String(), want, gotErr.String())
	}
}

// usecWin32Main mirrors each line on stderr: stdout is buffered until exit
// (gotchas/native-stdout-buffer-waits.md), so a hang shows its place there.
const usecWin32Main = `use c "w.h" link "kernel32"
  in "CreateProcessW" 2 7
  in "UpdateProcThreadAttribute" 4 6 7
  nullable "UpdateProcThreadAttribute" 7
  in "SetInformationJobObject" 3

/// "true", or "false(" GetLastError ")".
fn e(ok: Bool) -> Str {
  if ok {
    return "true"
  }
  "false(${w.get_last_error()})"
}

fn zero_pi() -> w.PROCESSINFORMATION {
  w.PROCESSINFORMATION{h_process: None, h_thread: None, dw_process_id: 0, dw_thread_id: 0}
}

/// The executable name Toolhelp32 lists for pid, and its parent pid.
fn find_proc(pid: UInt32) -> (Str, UInt32) {
  let snap = w.create_toolhelp32_snapshot(UInt32(w.TH32CS_SNAPPROCESS), 0)
  let pe = w.tag_processentry32_w_new()
  w.tag_processentry32_w_set_dw_size(pe, UInt32(w.tag_processentry32_w_size()))
  var more = w.process32_first_w(snap, Some(pe))
  var out = ("", UInt32(0))
  while more != 0 {
    if w.tag_processentry32_w_th32_process_id(pe) == pid {
      out = (w.tag_processentry32_w_sz_exe_file(pe), w.tag_processentry32_w_th32_parent_process_id(pe))
      break
    }
    more = w.process32_next_w(snap, Some(pe))
  }
  w.close_handle(snap)
  out
}

fn main(os: Os) {
  let root = os.env.get("SystemRoot") ?? "C:\\Windows"
  let cmd = "${root}\\System32\\cmd.exe"

  // a job that kills its processes when its last handle closes
  let job = w.create_job_object_w(None, "")
  let info = w.jobobject_extended_limit_information_set_basic_limit_information_limit_flags("".bytes(), UInt32(w.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE))
  let set = w.set_information_job_object(job, 9, info)
  os.stdio.println("job ${job.is_some()} ${e(set != 0)}")
  os.stdio.eprintln("job ${job.is_some()} ${e(set != 0)}")

  // a suspended child in the job, found by Toolhelp32, then resumed
  let si = w.startupinfow_new()
  w.startupinfow_set_cb(si, UInt32(w.startupinfow_size()))
  let (ok1, pi1) = w.create_process_w(cmd, "cmd.exe /c exit 7", None, None, 0, UInt32(w.CREATE_SUSPENDED), "".bytes(), root, Some(si), zero_pi())
  let asg = w.assign_process_to_job_object(job, pi1.h_process)
  let (name, parent) = find_proc(pi1.dw_process_id)
  os.stdio.println("child ${e(ok1 != 0)} ${e(asg != 0)} ${name.to_lower()} ${parent == w.get_current_process_id()}")
  os.stdio.eprintln("child ${e(ok1 != 0)} ${e(asg != 0)} ${name.to_lower()} ${parent == w.get_current_process_id()}")
  w.resume_thread(pi1.h_thread)
  let wt1 = w.wait_for_single_object(pi1.h_process, UInt32(w.INFINITE))
  let (_, code1) = w.get_exit_code_process(pi1.h_process, 0)
  os.stdio.println("exit ${wt1} ${code1}")
  os.stdio.eprintln("exit ${wt1} ${code1}")
  w.close_handle(pi1.h_thread)
  w.close_handle(pi1.h_process)

  // a long child in the job dies when the job's handle closes
  let (ok2, pi2) = w.create_process_w(cmd, "cmd.exe /c ping -n 60 127.0.0.1 >nul", None, None, 0, UInt32(w.CREATE_SUSPENDED), "".bytes(), root, Some(si), zero_pi())
  w.assign_process_to_job_object(job, pi2.h_process)
  w.resume_thread(pi2.h_thread)
  let alive = w.wait_for_single_object(pi2.h_process, 200)
  w.close_handle(job)
  let wt2 = w.wait_for_single_object(pi2.h_process, 20000)
  os.stdio.println("kill ${e(ok2 != 0)} ${alive} ${wt2}")
  os.stdio.eprintln("kill ${e(ok2 != 0)} ${alive} ${wt2}")
  w.close_handle(pi2.h_thread)
  w.close_handle(pi2.h_process)

  // ConPTY through STARTUPINFOEXW's attribute list
  let (p1, in_read, in_write) = w.create_pipe(None, 0)
  let (p2, out_read, out_write) = w.create_pipe(None, 0)
  let (hr, hpc) = w.create_pseudo_console(w.COORD{x: 80, y: 25}, in_read, out_write, 0)
  os.stdio.println("pty ${e(p1 != 0)} ${e(p2 != 0)} ${hr} ${hpc.is_some()}")
  os.stdio.eprintln("pty ${e(p1 != 0)} ${e(p2 != 0)} ${hr} ${hpc.is_some()}")
  match w.initialize_proc_thread_attribute_list(1, 0) {
    Some(list) => {
      let up = w.update_proc_thread_attribute_hpcon(list, 0, UInt64(w.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE), hpc, 8, "".bytes(), None)
      let six = w.startupinfoexw_new()
      w.startupinfoexw_set_startup_info_cb(six, UInt32(w.startupinfoexw_size()))
      // null standard handles, or the child writes on this program's
      // stdout and the read below waits forever (gotchas/conpty-null-handles-and-end.md)
      w.startupinfoexw_set_startup_info_dw_flags(six, UInt32(w.STARTF_USESTDHANDLES))
      w.startupinfoexw_set_lp_attribute_list(six, Some(list))
      let (ok3, pi3) = w.create_process_w_startupinfoexw(cmd, "cmd.exe /c echo hi-from-conpty", None, None, 0, UInt32(w.EXTENDED_STARTUPINFO_PRESENT), "".bytes(), root, Some(six), zero_pi())
      os.stdio.println("spawn ${e(up != 0)} ${e(ok3 != 0)}")
      os.stdio.eprintln("spawn ${e(up != 0)} ${e(ok3 != 0)}")
      w.close_handle(in_read)
      w.close_handle(out_write)
      var got = ""
      var tries = 0
      while !got.contains("hi-from-conpty") && tries < 64 {
        let (r, buf, n) = w.read_file(out_read, 4096, 0, None)
        if r == 0 {
          break
        }
        got = got + buf[0..Int(n)].to_str_lossy()
        tries += 1
      }
      os.stdio.println("read ${got.contains("hi-from-conpty")}")
      os.stdio.eprintln("read ${got.contains("hi-from-conpty")}")
      w.wait_for_single_object(pi3.h_process, 20000)
      w.close_pseudo_console(hpc)
      w.close_handle(pi3.h_thread)
      w.close_handle(pi3.h_process)
    }
    None => os.stdio.println("no attribute list")
  }
  w.close_handle(in_write)
  w.close_handle(out_read)
}
`

// TestUseCOwnedStruct: a pointer to a struct the header defines that is
// not flat (decision #574 on ADR 0748: STARTUPINFOEXW, SECURITY_ATTRIBUTES)
// binds as an owned handle: <struct>_new makes a zeroed block, accessors
// read and set its fields in place (numbers, char arrays, handles), None
// passes NULL, and a struct whose first member is it passes where C takes
// the inner pointer (create_siex). The attribute list's setter keeps a
// reference: set_list drops every Xo reference to the list, then 50 lists
// of its size come and go, and create still reads 42 from it (7 or garbage
// without the kept reference, the freed block reused).
func TestUseCOwnedStruct(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"own.h": "typedef void *HANDLE;\ntypedef struct _ALIST *PALIST;\ntypedef unsigned long long SIZE_T, *PSIZE_T;\n" +
			"int al_init(PALIST l, int count, PSIZE_T lpSize);\nint al_get(PALIST l, int i);\nvoid al_set(PALIST l, int i, int v);\nHANDLE h_new(int n);\n" +
			"typedef struct _SI { long long cb; char *desk; HANDLE hIn; char title[8]; int flags[2]; } SI, *LPSI;\n" +
			"typedef struct _SIEX { SI StartupInfo; PALIST lpAttributeList; } SIEX;\n" +
			"typedef struct _SA { unsigned n; void *sd; } SA, *LPSA;\n" +
			"int create(LPSA sa, LPSI si);\n",
		"own.c": "#include <stdlib.h>\n#include <string.h>\n#include \"own.h\"\n" +
			"int al_init(PALIST l, int count, PSIZE_T lpSize) { SIZE_T need = (SIZE_T)count * sizeof(int); if (!l || *lpSize < need) { *lpSize = need; return 0; } memset(l, 0, need); ((int *)l)[0] = count; return 1; }\n" +
			"int al_get(PALIST l, int i) { return l ? ((int *)l)[i] : -1; }\n" +
			"void al_set(PALIST l, int i, int v) { ((int *)l)[i] = v; }\n" +
			"HANDLE h_new(int n) { int *p = malloc(sizeof *p); *p = n; return p; }\n" +
			"int create(LPSA sa, LPSI si) {\n\tif (!si) {\n\t\treturn -1;\n\t}\n\tint r = (sa ? (int)sa->n : 9) * 1000000 + (si->hIn ? *(int *)si->hIn : 0) * 10000 + (int)strlen(si->title) * 100;\n" +
			"\tif (si->cb != (long long)sizeof(SIEX)) {\n\t\treturn r + 98;\n\t}\n\tPALIST l = ((SIEX *)si)->lpAttributeList;\n\treturn r + (l ? al_get(l, 1) : 99);\n}\n",
		"main.xo": "use c \"own.h\" link \"own.c\"\n\nfn set_list(si: own.SIEX) {\n  match own.al_init(3) {\n    Some(l) => {\n      own.al_set(l, 1, 42)\n      own.siex_set_lp_attribute_list(si, Some(l))\n    }\n    None => {}\n  }\n}\n\n" +
			"fn main(os: Os) {\n  let si = own.siex_new()\n  own.siex_set_startup_info_cb(si, own.siex_size())\n  own.siex_set_startup_info_h_in(si, own.h_new(5))\n  own.siex_set_startup_info_title(si, \"abcdefghijk\")\n  own.siex_set_startup_info_flags(si, 1, 6)\n  set_list(si)\n" +
			"  var i = 0\n  while i < 50 {\n    match own.al_init(3) {\n      Some(l) => own.al_set(l, 1, 7)\n      None => {}\n    }\n    i += 1\n  }\n" +
			"  let sa = own.sa_new()\n  own.sa_set_n(sa, 3)\n  let h = match own.siex_startup_info_h_in(si) {\n    Some(_) => \"some\"\n    None => \"none\"\n  }\n" +
			"  os.stdio.println(\"${own.create_siex(Some(sa), Some(si))} ${own.create(None, Some(own.si_new()))} ${own.create(None, None)}\")\n" +
			"  os.stdio.println(\"${own.siex_startup_info_title(si)} ${own.siex_startup_info_flags(si, 1)} ${own.siex_startup_info_flags(si, 2)} ${h} ${own.sa_n(sa)}\")\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "3050742 9000098 -1\nabcdefg 6 0 some 3\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
	ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_own_*.xo"))
	if len(ms) != 1 {
		t.Fatalf("binding: %v", ms)
	}
	b, _ := os.ReadFile(ms[0])
	for _, want := range []string{"fn siex_new() -> SIEX", "fn create(sa: SA?, si: SI?) -> Int32", "fn create_siex(sa: SA?, si: SIEX?) -> Int32", "fn siex_set_lp_attribute_list(s: SIEX, v: ALIST?)", "fn siex_startup_info_h_in(s: SIEX) -> Handle?"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("binding lacks %q:\n%s", want, b)
		}
	}
	if strings.Contains(string(b), "fn siex_lp_attribute_list(") {
		t.Errorf("binding has a getter of a kept handle:\n%s", b)
	}
}

// needClang skips a test whose program has a `use c` header when clang,
// which reads it (XO1104), is missing: the Windows host has none, and
// TestLSPUseCNative and TestDevEdgesOwnStd failed there on "needs clang
// to read C headers" (task #597, 2026-11-21).
func needClang(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("clang"); err != nil && os.Getenv("XO_CLANG") == "" {
		t.Skip("clang not found")
	}
}
