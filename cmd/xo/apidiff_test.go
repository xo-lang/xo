package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAPIDiffOwnedLLRT: xo api-diff counts a change to a std/native/llrt
// file whose `// owner: m` header names std/m as std/m's body change, and
// a change to a file owned by rt or another module as none of m's
// (decision 0765 step 4a, task #828: tls's own llrt code read as
// unchanged), at a revision and in the work tree.
func TestAPIDiffOwnedLLRT(t *testing.T) {
	cli := shippedXo(t)
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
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
	git("init", "-q")
	write("std/m.xo", "fn decode(s: Str) -> Int\n")
	write("std/native/m.xo", "use native/llrt/mcore\n\nfn decode(s: Str) -> Int {\n  mcore.count(s)\n}\n")
	write("std/native/llrt/mcore.xo", "// owner: m\n// m's core.\n\npub fn count(s: Str) -> Int {\n  s.len()\n}\n")
	write("std/native/llrt/shared.xo", "// owner: rt\n\npub fn one() -> Int {\n  1\n}\n")
	write("std/native/llrt/other.xo", "// owner: n\n\npub fn two() -> Int {\n  2\n}\n")
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	chdir(t, root)
	run := func(args ...string) (int, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := execCLI(t, cli, append([]string{"api-diff"}, args...), &out, &errOut)
		return code, strings.TrimSpace(out.String() + errOut.String())
	}
	// rt's and another module's files: no change to std/m
	write("std/native/llrt/shared.xo", "// owner: rt\n\npub fn one() -> Int {\n  0 + 1\n}\n")
	write("std/native/llrt/other.xo", "// owner: n\n\npub fn two() -> Int {\n  1 + 1\n}\n")
	if code, out := run("std/m", "HEAD"); code != 0 {
		t.Errorf("rt and n owned edits, work tree: exit %d, %q; want 0", code, out)
	}
	git("commit", "-q", "-am", "shared")
	// m's own llrt file: a body change, at a revision and in the work tree
	write("std/native/llrt/mcore.xo", "// owner: m\n// m's core.\n\npub fn count(s: Str) -> Int {\n  s.len() + 0\n}\n")
	if code, out := run("std/m", "HEAD"); code != 1 || !strings.Contains(out, "body fn count") {
		t.Errorf("m owned edit, work tree: exit %d, %q; want 1 and body fn count", code, out)
	}
	git("commit", "-q", "-am", "core")
	if code, out := run("std/m", "HEAD~2", "HEAD"); code != 1 || !strings.Contains(out, "body fn count") {
		t.Errorf("m owned edit, HEAD~2 to HEAD: exit %d, %q; want 1 and body fn count", code, out)
	}
	if code, out := run("std/m", "HEAD~2", "HEAD~1"); code != 0 {
		t.Errorf("rt and n owned edits, HEAD~2 to HEAD~1: exit %d, %q; want 0", code, out)
	}
}
