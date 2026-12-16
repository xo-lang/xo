package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestXoTestNoTests: `xo test` on a package with no tests says so on
// standard error and exits 0, and with --fail-empty exits 1 (2026-10-24:
// a gate's `xo test --std-module=time`, a module with no tests, printed
// "ok: 0 passed" and read as a pass).
func TestXoTestNoTests(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte("fn main(os: Os) uses (stdio) {\n  os.stdio.println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module example.com/notests\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run(t, []string{"test", dir}, &out, &errb); code != 0 || !strings.Contains(errb.String(), "xo test: no tests in") {
		t.Fatalf("xo test: want exit 0 and a no tests line, got %d:\n%s%s", code, out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := run(t, []string{"test", "--fail-empty", dir}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "(--fail-empty)") {
		t.Fatalf("xo test --fail-empty: want exit 1, got %d:\n%s%s", code, out.String(), errb.String())
	}
}

// TestXoTestStdModuleNames (decision 0437): `xo test --std-module` takes
// a bare name for the module with tests (base64, merged by decision 0588,
// is std/base64 with its tests; a split module's bare name is native/NAME),
// fails a run
// that tests nothing, and rejects an unknown name with exit 2 and the
// nearest tested modules; `xo test` on a path in std names the flag.
func TestXoTestStdModuleNames(t *testing.T) {
	t.Parallel()
	xt := func(args ...string) (int, string, string) {
		t.Helper()
		var out, errb bytes.Buffer
		code := run(t, append([]string{"test"}, args...), &out, &errb)
		return code, out.String(), errb.String()
	}
	if code, out, errs := xt("--std-module=base64"); code != 0 || !strings.Contains(out, "ok: ") || strings.Contains(out, "ok: 0 passed") {
		t.Errorf("--std-module=base64: want base64's tests run, exit %d:\n%s%s", code, out, errs)
	}
	// a nested std module (std/term/vt.xo and its tests beside it, task
	// #2323): the bare and prefixed names resolve and run its tests
	for _, m := range []string{"term/vt", "std/term/vt"} {
		if code, out, errs := xt("--std-module=" + m); code != 0 || !strings.Contains(out, "ok: ") || strings.Contains(out, "ok: 0 passed") {
			t.Errorf("--std-module=%s: want its tests run, exit %d:\n%s%s", m, code, out, errs)
		}
	}
	if code, out, errs := xt("--std-module=bas64"); code != 2 || !strings.Contains(errs, "did you mean base64?") {
		t.Errorf("--std-module=bas64: want exit 2 and a did-you-mean, exit %d:\n%s%s", code, out, errs)
	}
	// a module with no tests of its own: a temporary std tree, so the case
	// does not depend on any real module staying testless (uniclass gained
	// its first test file on 2026-12-03, and this check went red on main)
	std := t.TempDir()
	if err := os.WriteFile(filepath.Join(std, "zznotests.xo"), []byte("pub fn nothing() -> Int { 0 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := xt("--std="+std, "--std-module=zznotests"); code != 2 || !strings.Contains(errs, "has no tests") {
		t.Errorf("--std-module=zznotests (no tests): want exit 2, exit %d:\n%s%s", code, out, errs)
	}
	if code, out, errs := xt(filepath.Join(xoStd(), "native", "json.xo")); code != 2 || !strings.Contains(errs, "--std-module=native/json") {
		t.Errorf("xo test on std's native/json.xo: want exit 2 naming --std-module=native/json, exit %d:\n%s%s", code, out, errs)
	}
	// task #1846: std itself (no trailing /) faulted with slice 42..41
	for _, d := range []string{xoStd(), xoStd() + "/"} {
		if code, out, errs := xt(d); code != 2 || !strings.Contains(errs, "is the standard library: test one std module with `xo test --std-module=NAME`") || strings.Contains(errs, "out of range") {
			t.Errorf("xo test %s: want exit 2 naming --std-module=NAME, exit %d:\n%s%s", d, code, out, errs)
		}
	}
}
