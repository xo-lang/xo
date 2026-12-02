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
