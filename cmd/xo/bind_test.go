package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
