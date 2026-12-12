package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestRanStale (decision 0790): a row with a ran: header goes stale only
// through the runtime functions its runs executed: a changed body counts
// for its function, a changed const for the functions using it (also as
// FILE.NAME in another rt file), a comment for none, any other top-level
// change for the whole file; the reach rule then no longer applies.
func TestRanStale(t *testing.T) {
	saveRepo, saveAD, saveKey := repo, apiDiff, staleKey
	defer func() { repo, apiDiff, staleKey = saveRepo, saveAD, saveKey }()
	repo = t.TempDir()
	apiDiff = func(string, string) int { return 0 }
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
	const a0 = "// owner: rt\n\nconst K = 1\n\nfn f() -> Int {\n  1\n}\n\nfn g() -> Int {\n  K + 1\n}\n\nfn lookup_frame() -> Int {\n  2\n}\n"
	const b0 = "// owner: rt\n\nfn h() -> Int {\n  a.K\n}\n\nfn other() -> Int {\n  3\n}\n"
	write("std/native/llrt/a.xo", a0)
	write("std/native/llrt/b.xo", b0)
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", "c0")
	c0 := run("rev-parse", "HEAD")
	commit := func(a string) {
		write("std/native/llrt/a.xo", a)
		run("commit", "-q", "-am", "x")
	}
	reset := func() { run("reset", "-q", "--hard", c0) }

	stale := func(ran string) bool {
		return kindStale("m", "gotests", map[string]string{"commit": c0, "reach": "std/native/llrt/a.xo", "ran": ran}, nil, nil)
	}
	for _, c := range []struct {
		name, a, ran string
		want         bool
	}{
		{"body of a function the runs executed", strings.Replace(a0, "  2\n", "  3\n", 1), "std/native/llrt/a.xo: lookup_frame", true},
		{"body of a function they did not execute", strings.Replace(a0, "  2\n", "  3\n", 1), "std/native/llrt/a.xo: f, g", false},
		{"a const the executed function uses", strings.Replace(a0, "const K = 1", "const K = 2", 1), "std/native/llrt/a.xo: g", true},
		{"a const used as a.K in another rt file", strings.Replace(a0, "const K = 1", "const K = 2", 1), "std/native/llrt/b.xo: h", true},
		{"a const no executed function uses", strings.Replace(a0, "const K = 1", "const K = 2", 1), "std/native/llrt/a.xo: f; std/native/llrt/b.xo: other", false},
		{"a new use line (task #1957)", strings.Replace(a0, "// owner: rt\n", "// owner: rt\n\nuse native/llrt/mapslot\n", 1), "std/native/llrt/a.xo: f, g, lookup_frame", false},
		{"a new use line beside a changed executed body", strings.Replace(strings.Replace(a0, "// owner: rt\n", "// owner: rt\n\nuse native/llrt/mapslot as ms\n", 1), "  2\n", "  ms.give(2)\n", 1), "std/native/llrt/a.xo: lookup_frame", true},
		{"a comment", strings.Replace(a0, "fn f() -> Int {\n", "fn f() -> Int {\n  // why\n", 1), "std/native/llrt/a.xo: f, g, lookup_frame", false},
		{"a top-level declaration: the whole file", a0 + "\nstruct S {\n  x: Int\n}\n", "std/native/llrt/a.xo: f", true},
		{"a whole-file change, no executed function there", a0 + "\nstruct S {\n  x: Int\n}\n", "std/native/llrt/b.xo: other", false},
	} {
		reset()
		commit(c.a)
		if got := stale(c.ran); got != c.want {
			t.Errorf("%s: stale %v, want %v", c.name, got, c.want)
		}
	}

	// the reach: rule no longer decides once ran: is there: a linked file
	// changed in a function the runs did not execute
	reset()
	commit(strings.Replace(a0, "  2\n", "  3\n", 1))
	if kindStale("m", "gotests", map[string]string{"commit": c0, "reach": "std/native/llrt/a.xo"}, nil, nil) != true {
		t.Errorf("reach without ran: a changed linked file is not stale")
	}
	if stale("std/native/llrt/a.xo: f") {
		t.Errorf("ran: f only: stale through lookup_frame, which the runs did not execute")
	}

	// the report names the changed runtime function, not "own code
	// changed (0 lines)" (task #1558: 11 rows said that on 2026-12-08)
	if w := staleWhy(map[string]string{"commit": c0, "ran": "std/native/llrt/a.xo: f, lookup_frame"}, nil); w != "runtime code its runs executed changed since "+c0+" (std/native/llrt/a.xo lookup_frame; rerun)" {
		t.Errorf("staleWhy, ran: %q", w)
	}
	if w := staleWhy(map[string]string{"commit": c0, "reach": "std/native/llrt/a.xo std/native/llrt/b.xo"}, nil); w != "runtime files it was built with changed since "+c0+" (std/native/llrt/a.xo; rerun)" {
		t.Errorf("staleWhy, reach: %q", w)
	}

	// the header round trip
	got := parseRanHdr("std/native/llrt/a.xo: f, g; std/native/llrt/b.xo: h")
	var flat []string
	for p, fns := range got {
		for f := range fns {
			flat = append(flat, p+" "+f)
		}
	}
	sort.Strings(flat)
	if w := "std/native/llrt/a.xo f|std/native/llrt/a.xo g|std/native/llrt/b.xo h"; strings.Join(flat, "|") != w {
		t.Errorf("parseRanHdr: %q, want %q", strings.Join(flat, "|"), w)
	}
}
