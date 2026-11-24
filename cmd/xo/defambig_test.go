package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDefBareNameSeveralStdModules: a bare name that the program does not
// declare but several std modules do (`encode`: std/base32, std/base64)
// is answered with every std declaration, each with its module and file,
// not "no declaration named encode; did you mean ..." with exit 1 (task
// #834; #820 fell back to grep). refs answers the same way, and
// MODULE.NAME still names one.
func TestDefBareNameSeveralStdModules(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module example.com/ambig\n\nxo 0.55\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte("fn main() {\n  println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run1 := func(args ...string) (int, string, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, append(args, "--dir="+dir), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	for _, cmd := range []string{"def", "doc"} {
		code, out, errOut := run1(cmd, "encode")
		if code != 0 {
			t.Fatalf("xo %s encode = %d, want 0 with every std match\nstdout:\n%s\nstderr:\n%s", cmd, code, out, errOut)
		}
		for _, want := range []string{"std/base32.xo:", "std/base64.xo:"} {
			if !strings.Contains(out, want) {
				t.Errorf("xo %s encode: no %s match\n%s", cmd, want, out)
			}
		}
	}
	code, out, errOut := run1("refs", "encode")
	if code != 0 || !strings.Contains(out, "std/base32.xo:") || !strings.Contains(out, "std/base64.xo:") {
		t.Errorf("xo refs encode = %d, want both std declarations\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	code, out, errOut = run1("def", "base64.encode")
	if code != 0 || !strings.Contains(out, "std/base64.xo:") || strings.Contains(out, "std/base32.xo:") {
		t.Errorf("xo def base64.encode = %d, want base64's alone\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	// a name no std module declares still misses
	if code, out, errOut := run1("def", "no_such_name_834"); code != 1 {
		t.Errorf("xo def no_such_name_834 = %d, want 1\n%s%s", code, out, errOut)
	}
}
