package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestLandingCommit (task #1620): a branch commit's landing on main. An
// evidence-only branch lands at its merge base; a branch whose code main
// took as a squash lands at that squash (also with another module's
// evidence program and a std/changes log main edited since); a branch
// whose code never reached main has none; a missing object is an error.
func TestLandingCommit(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, text string) {
		os.MkdirAll(filepath.Dir(rel), 0o755)
		if err := os.WriteFile(rel, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	short := func(ref string) string { return run("rev-parse", "--short=9", ref) }
	run("init", "-q", "-b", "main")
	write("std/m.xo", "pub fn f() -> Int { 1 }\n")
	write("std/changes/m.md", "a\n")
	write("std/evidence/m/race.md", "commit: x\n")
	run("add", "-A")
	run("commit", "-q", "-m", "c0")
	c0 := short("HEAD")

	run("checkout", "-q", "-b", "ev")
	write("std/evidence/m/race.md", "commit: y\n")
	run("commit", "-q", "-am", "evidence only")
	ev := short("HEAD")

	run("checkout", "-q", "-b", "code", "main")
	write("std/m.xo", "pub fn f() -> Int { 2 }\n")
	write("std/evidence/other/scaling/main.xo", "fn main() {}\n")
	write("std/changes/m.md", "b\n")
	run("add", "-A")
	run("commit", "-q", "-m", "code")
	code := short("HEAD")

	run("checkout", "-q", "-b", "lost", "main")
	write("std/m.xo", "pub fn f() -> Int { 3 }\n")
	run("commit", "-q", "-am", "never pushed")
	lost := short("HEAD")

	run("checkout", "-q", "main")
	write("std/changes/m.md", "c\n") // main edits the log first: not a closure file
	run("commit", "-q", "-am", "someone else")
	write("std/m.xo", "pub fn f() -> Int { 2 }\n") // the squash of "code"
	write("std/evidence/other/scaling/main.xo", "fn main() { }\n")
	run("add", "-A")
	run("commit", "-q", "-m", "squash")
	sq := short("HEAD")

	// a branch whose code lands after main changed a runtime file of the
	// closure: no main commit measures what it measured
	run("checkout", "-q", "-b", "late", "main")
	write("std/m.xo", "pub fn f() -> Int { 4 }\n")
	run("commit", "-q", "-am", "late")
	late := short("HEAD")
	run("checkout", "-q", "main")
	write("std/native/llrt/rt.xo", "// owner: rt\nfn r() {}\n")
	run("add", "-A")
	run("commit", "-q", "-m", "runtime change")
	write("std/m.xo", "pub fn f() -> Int { 4 }\n")
	run("commit", "-q", "-am", "squash of late")

	files := []string{"std/m.xo", "std/native/llrt/rt.xo", "std/evidence/m/race/main.xo"}
	for _, c := range []struct{ commit, want string }{
		{ev, c0},
		{code, sq},
		{lost, ""},
		{late, ""},
		{c0, c0},
	} {
		got, err := landingCommit(c.commit, "main", files)
		if err != nil || got != c.want {
			t.Errorf("landingCommit(%s) = %q, %v; want %q", c.commit, got, err, c.want)
		}
	}
	if _, err := landingCommit("deadbeef12", "main", files); err == nil {
		t.Errorf("landingCommit of a missing object: no error")
	}
}

// TestEvidenceFiles (task #2204): std/evidence/MODULE's programs, its
// .md files (also in a subdirectory) left out. The old pathspec,
// `:(exclude)*.md`, listed none of them with git 2.54.0.
func TestEvidenceFiles(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	git := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	for rel, text := range map[string]string{
		"std/log.xo":                            "pub fn f() -> Int { 1 }\n",
		"std/evidence/log/race.md":              "commit: x\n",
		"std/evidence/log/interop/run.sh":       "#!/bin/sh\n",
		"std/evidence/log/scaling/main.xo":      "fn main() {}\n",
		"std/evidence/log/scaling/notes.md":     "n\n",
		"std/evidence/log/scaling/twin/main.go": "package main\n",
		"std/evidence/logx/stress/main.xo":      "fn main() {}\n",
	} {
		os.MkdirAll(filepath.Dir(rel), 0o755)
		if err := os.WriteFile(rel, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "c0")
	got := strings.Join(evidenceFiles("log"), " ")
	want := "std/evidence/log/interop/run.sh std/evidence/log/scaling/main.xo std/evidence/log/scaling/twin/main.go"
	if got != want {
		t.Errorf("evidenceFiles(log) = %q, want %q", got, want)
	}
}
