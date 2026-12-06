package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStdModuleOtherCheckoutRefused: `xo test --std-module=M` run inside
// an Xo checkout whose std/M differs from the std beside the xo binary
// exits 2 and names --std, since the binary tests its own tree's M
// (task #1589, gotchas/worktree-bin-xo-reads-its-own-std.md: a bin/xo
// borrowed from another worktree ignored this one's edits and ran
// effect properties once). The same files, --std or XO_STD run as
// before.
func TestStdModuleOtherCheckoutRefused(t *testing.T) {
	bin := xoBin(t)
	own := filepath.Join(filepath.Dir(filepath.Dir(bin)), "std")
	if _, err := os.Stat(filepath.Join(own, "prelude.xo")); err != nil {
		t.Skipf("the xo binary has no std beside it (%v)", err)
	}
	src, err := os.ReadFile(filepath.Join(own, "native", "cbor.xo"))
	if err != nil {
		t.Skipf("no native/cbor in the binary's std: %v", err)
	}
	// the real path: xo reads its working directory as the system gives it
	// (macOS's /var is /private/var)
	co, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"compiler", "std/native"} {
		if err := os.MkdirAll(filepath.Join(co, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(co, rel), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("std/prelude.xo", []byte("// a checkout's prelude\n"))
	write("std/native/cbor.xo", append(append([]byte{}, src...), []byte("\n// an edit in this checkout\n")...))
	sub := filepath.Join(co, "compiler")
	setenv(t, "XO_STD", "")
	chdir(t, sub)
	var out, errOut bytes.Buffer
	code := run(t, []string{"test", "--std-module=native/cbor", "--run=^NoSuchTest$"}, &out, &errOut)
	if code != 2 || !strings.Contains(errOut.String(), "--std="+filepath.Join(co, "std")) || !strings.Contains(errOut.String(), "differs from this checkout's") {
		t.Fatalf("an edited checkout module: exit %d, want 2 and a --std hint\nstdout: %s\nstderr: %s", code, out.String(), errOut.String())
	}
	// the same bytes in both trees: no refusal
	write("std/native/cbor.xo", src)
	for _, f := range []string{"cbor_test.xo"} {
		if b, err := os.ReadFile(filepath.Join(own, "native", f)); err == nil {
			write(filepath.Join("std/native", f), b)
		}
	}
	out.Reset()
	errOut.Reset()
	run(t, []string{"test", "--std-module=native/cbor", "--run=^NoSuchTest$"}, &out, &errOut)
	if strings.Contains(errOut.String(), "differs from this checkout's") {
		t.Fatalf("the same files were refused:\n%s", errOut.String())
	}
	// the edit again, but XO_STD names the tree on purpose: no refusal
	write("std/native/cbor.xo", append(append([]byte{}, src...), []byte("\n// an edit\n")...))
	setenv(t, "XO_STD", own)
	out.Reset()
	errOut.Reset()
	run(t, []string{"test", "--std-module=native/cbor", "--run=^NoSuchTest$"}, &out, &errOut)
	if strings.Contains(errOut.String(), "differs from this checkout's") {
		t.Fatalf("XO_STD set: refused anyway:\n%s", errOut.String())
	}
}
