package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestDevDeprecations covers `xo dev deprecations` (decision 0775 section
// 4, task #1106) in a repository of its own: the plain form lists each
// std marker with `due` on one two minors before the minor in development,
// and --check TAG fails on a pub std declaration removed without a marker
// at TAG, but not on a marked one, a method of a marked type, or a module
// that carried a module marker, or a type kept as a pub alias of its name.
func TestDevDeprecations(t *testing.T) {
	cli := shippedXo(t)
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		c.Dir = root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, src string) {
		t.Helper()
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) (int, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := execCLI(t, cli, append([]string{"dev", "deprecations"}, args...), &out, &errOut)
		return code, strings.TrimSpace(out.String() + errOut.String())
	}
	git("init", "-q")
	write("std/VERSION", "0.56.0\n")
	write("std/m.xo", `pub fn keep() -> Int {
  1
}

// xo:deprecated 0.55 use keep
pub fn old() -> Int {
  1
}

pub fn plain() -> Int {
  2
}

// xo:deprecated 0.57 use keep: going
pub struct T {
  pub x: Int
}

pub fn (t: T) get() -> Int {
  t.x
}

pub enum E {
  A
  B
}
`)
	write("std/gone.xo", "// xo:deprecated module 0.56 use std/m\n\npub fn g() -> Int {\n  3\n}\n")
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	git("tag", "v0.56.0")
	chdir(t, root)

	code, out := run()
	if code != 0 {
		t.Fatalf("list: exit %d\n%s", code, out)
	}
	for _, w := range []string{"std/m old 0.55 due", "std/m T 0.57", "std/gone (module) 0.56"} {
		if !strings.Contains(out, w) {
			t.Errorf("list lacks %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "T 0.57 due") || strings.Contains(out, "plain") {
		t.Errorf("list marks too much:\n%s", out)
	}

	// marked removals only: old, T with its method, the marked module; E
	// moves to F and stays a pub alias (task #1101: jpeg.Subsample), so its
	// name is kept
	write("std/m.xo", "pub fn keep() -> Int {\n  1\n}\n\npub fn plain() -> Int {\n  2\n}\n\npub enum F {\n  A\n  B\n}\n\npub type E = F\n")
	os.Remove(filepath.Join(root, "std/gone.xo"))
	if code, out := run("--check", "v0.56.0"); code != 0 {
		t.Errorf("marked removals: exit %d, want 0\n%s", code, out)
	}
	// plain was never marked
	write("std/m.xo", "pub fn keep() -> Int {\n  1\n}\n")
	code, out = run("--check", "v0.56.0")
	if code != 1 || !strings.Contains(out, "plain") || strings.Contains(out, "old") {
		t.Errorf("unmarked removal: exit %d, want 1 naming plain only\n%s", code, out)
	}
	if code, out := run("--check", "v9.9.9"); code != 3 {
		t.Errorf("unknown tag: exit %d, want 3\n%s", code, out)
	}
}
