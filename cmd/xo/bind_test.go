package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
// the type is skipped.
func TestUseCAllocator(t *testing.T) {
	t.Parallel()
	needClang(t)
	setenv(t, "XO_CBIND_DIR", "")
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"al.h": "typedef struct _ALIST *PALIST;\ntypedef unsigned long long SIZE_T, *PSIZE_T;\n" +
			"int al_init(PALIST l, int count, PSIZE_T lpSize);\nint al_get(PALIST l, int i);\nvoid al_set(PALIST l, int i, int v);\nlong long al_heap(void);\nPALIST al_raw(void);\ntypedef void *HPC;\nHPC hpc_new(int n);\nint al_put(PALIST l, void *lpValue, SIZE_T cbSize);\n",
		"al.c": "#include <stdlib.h>\n#include <string.h>\n#ifdef __APPLE__\n#include <malloc/malloc.h>\n#else\n#include <malloc.h>\n#endif\n#include \"al.h\"\n" +
			"int al_init(PALIST l, int count, PSIZE_T lpSize) { SIZE_T need = (SIZE_T)count * sizeof(int); if (!l || *lpSize < need) { *lpSize = need; return 0; } memset(l, 0, need); ((int *)l)[0] = count; return 1; }\n" +
			"int al_get(PALIST l, int i) { return l ? ((int *)l)[i] : -1; }\n" +
			"void al_set(PALIST l, int i, int v) { ((int *)l)[i] = v; }\n" +
			"long long al_heap(void) {\n#ifdef __APPLE__\n\tmalloc_statistics_t st;\n\tmalloc_zone_statistics(NULL, &st);\n\treturn (long long)st.size_in_use;\n#else\n\tstruct mallinfo2 m = mallinfo2();\n\treturn (long long)(m.uordblks + m.hblkhd);\n#endif\n}\n" +
			"PALIST al_raw(void) { return 0; }\n" +
			"HPC hpc_new(int n) { int *p = malloc(sizeof *p); *p = n; return p; }\n" +
			"int al_put(PALIST l, void *lpValue, SIZE_T cbSize) { (void)l; return (int)cbSize + (lpValue ? *(unsigned char *)lpValue : -1); }\n",
		"main.xo": "use c \"al.h\" link \"al.c\"\n  in \"al_put\" 2\n\nfn main(os: Os) {\n  let keep = al.al_init(3)\n  match keep {\n    Some(l) => al.al_set(l, 1, 42)\n    None => {}\n  }\n" +
			"  let before = al.al_heap()\n  var i = 0\n  while i < 200 {\n    match al.al_init(262144) {\n      Some(l) => al.al_set(l, 1, 7)\n      None => {}\n    }\n    i += 1\n  }\n  let grown = al.al_heap() - before\n" +
			"  let got = match keep {\n    Some(l) => \"${al.al_get(l, 0)} ${al.al_get(l, 1)}\"\n    None => \"none\"\n  }\n  let empty = match al.al_init(0) {\n    Some(_) => \"some\"\n    None => \"none\"\n  }\n" +
			"  os.stdio.println(\"${got} ${empty} ${grown < 50000000}\")\n" +
			"  let h = al.hpc_new(5)\n  match keep {\n    Some(l) => os.stdio.println(\"${al.al_put_hpc(l, h, 8)} ${al.al_put_hpc(l, None, 8)} ${al.al_put_alist(l, keep, 4)} ${al.al_put(l, \"A\".bytes())}\")\n    None => {}\n  }\n}\n",
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", dir}, &out, &errOut); code != 0 || out.String() != "3 42 none true\n13 7 7 66\n" {
		t.Fatalf("run: exit %d stdout %q\n%s", code, out.String(), errOut.String())
	}
	ms, _ := filepath.Glob(filepath.Join(dir, ".xo", "cbind", "c_al_*.xo"))
	if len(ms) != 1 {
		t.Fatalf("binding: %v", ms)
	}
	b, _ := os.ReadFile(ms[0])
	for _, want := range []string{"/// @c_owned", "fn al_init(count: Int32) -> ALIST?", "fn al_set(l: ALIST, i: Int32, v: Int32)", "// skip: al_raw: result: ALIST, a block an allocator", "fn al_put_hpc(l: ALIST, lp_value: Hpc?, cb_size: UInt64)", "fn al_put_alist(l: ALIST, lp_value: ALIST?, cb_size: UInt64)", "functions 6/7"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("binding lacks %q:\n%s", want, b)
		}
	}
}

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
