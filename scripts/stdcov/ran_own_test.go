package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestOwnRanStale (decision 0807, task #1843): a row whose ran: header
// records the module's own functions (ran-scope: rt, own) counts an
// own-code change only in a function its runs executed; a row without the
// scope counts any own-code change. A changed method counts for the
// method, not for the function above it, and a fuzz row's ran: of case
// counts is no record. At staleBar 0 (any counted line) this tests which
// code decision 0820 counts.
func TestOwnRanStale(t *testing.T) {
	saveRepo, saveKey := repo, staleKey
	defer func() { repo, staleKey = saveRepo, saveKey }()
	anyLine(t)
	repo = t.TempDir()
	staleKey = "reach"
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, text string) {
		p := filepath.Join(repo, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const m0 = "pub struct S {\n  w: Int\n}\n\npub fn parse(s: Str) -> Int {\n  s.len()\n}\n\npub fn (s: S) area() -> Int {\n  s.w * 2\n}\n\npub fn unused() -> Int {\n  7\n}\n"
	write("std/m.xo", m0)
	write("std/native/llrt/a.xo", "// owner: rt\n\nfn f() -> Int {\n  1\n}\n")
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", "c0")
	c0 := run("rev-parse", "HEAD")
	own := []string{"std/m.xo"}
	stale := func(hdr map[string]string) bool {
		hdr["commit"] = c0
		return kindStale("m", "race", hdr, own, map[string]bool{"m": true})
	}
	scoped := func(ran string) map[string]string {
		return map[string]string{"ran": ran, "ran-scope": "rt, own"}
	}
	for _, c := range []struct {
		name string
		m    string
		hdr  map[string]string
		want bool
	}{
		{"a function the runs executed", strings.Replace(m0, "s.len()", "s.len() + 1", 1), scoped("std/m.xo: parse, area"), true},
		{"a function they did not execute", strings.Replace(m0, "  7\n", "  8\n", 1), scoped("std/m.xo: parse, area"), false},
		{"a new function (never executed)", m0 + "\npub fn added() -> Int {\n  9\n}\n", scoped("std/m.xo: parse, area"), false},
		{"a method the runs executed", strings.Replace(m0, "s.w * 2", "s.w * 3", 1), scoped("std/m.xo: area"), true},
		{"a method edit is not the function above it", strings.Replace(m0, "s.w * 2", "s.w * 3", 1), scoped("std/m.xo: parse"), false},
		{"a struct changed, the file's functions executed", strings.Replace(m0, "  w: Int\n", "  w: Int\n  h: Int\n", 1), scoped("std/m.xo: area"), true},
		{"no ran-scope: any own-code change (0789 rule 1)", strings.Replace(m0, "  7\n", "  8\n", 1), map[string]string{"ran": "std/m.xo: parse"}, true},
		{"a fuzz row's case counts are no ran: record", strings.Replace(m0, "  7\n", "  8\n", 1), map[string]string{"ran": "std/m_test.xo=1000000", "ran-scope": "rt, own"}, true},
	} {
		run("reset", "-q", "--hard", c0)
		write("std/m.xo", c.m)
		run("commit", "-q", "-am", "x")
		if got := stale(c.hdr); got != c.want {
			t.Errorf("%s: stale %v, want %v", c.name, got, c.want)
		}
	}

	// the report names the line count and the file
	run("reset", "-q", "--hard", c0)
	write("std/m.xo", strings.Replace(m0, "s.w * 2", "s.w * 3", 1))
	run("commit", "-q", "-am", "x")
	why := staleReason("m", "race", map[string]string{"commit": c0, "ran": "std/m.xo: area", "ran-scope": "rt, own"}, own, map[string]bool{"m": true})
	if want := "executed code changed since " + c0 + ": 2 lines, over 0 (std/m.xo 2; rerun)"; why != want {
		t.Errorf("staleReason: %q, want %q", why, want)
	}
}

// anyLine sets staleBar to 0 for a test of which code decision 0820
// counts: any counted line makes a row stale.
func anyLine(t *testing.T) {
	t.Helper()
	save := staleBar
	t.Cleanup(func() { staleBar = save })
	staleBar = 0
}

// TestEnclosingDecl: a method's receiver is skipped, and a line in a test
// block or a struct has no function.
func TestEnclosingDecl(t *testing.T) {
	src := strings.Split("fn a() {\n  1\n}\npub fn (s: S) b() {\n  2\n}\ntest \"t\" {\n  3\n}\nstruct T {\n  x: Int\n}\n", "\n")
	for _, c := range []struct {
		ln         int
		name, decl string
	}{{1, "a", "fn"}, {4, "b", "fn"}, {7, "", "test"}, {10, "", "struct"}} {
		if n, d := enclosingDecl(src, c.ln); n != c.name || d != c.decl {
			t.Errorf("line %d: (%q, %q), want (%q, %q)", c.ln, n, d, c.name, c.decl)
		}
	}
}
