package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRanRecord (decision 0790): --cover=func profiles of several
// processes become one ran: header of the runtime files' functions, after
// host: and reach:; a profile of another mode is an error; no profile
// leaves the evidence as it was.
func TestRanRecord(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	p1 := write("cover-1.out", "mode: func\nstd/native/llrt/unwind.xo unwind.lookup_frame\nstd/native/llrt/alloc.xo alloc.new\nstd/otp.xo otp.totp\n")
	p2 := write("cover-2.out", "mode: func\nstd/native/llrt/unwind.xo unwind.step\nstd/native/llrt/unwind.xo unwind.lookup_frame\n")
	keep := map[string]bool{"std/native/llrt/unwind.xo": true, "std/native/llrt/alloc.xo": true}
	ran, err := parseRan([]string{p1, p2}, keep)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ranValue(ran), "std/native/llrt/alloc.xo: new; std/native/llrt/unwind.xo: lookup_frame, step"; got != want {
		t.Errorf("ranValue: %q, want %q", got, want)
	}
	bad := write("cover-3.out", "mode: set\nx.xo:1.1,2.2 1 1\n")
	if _, err := parseRan([]string{bad}, keep); err == nil {
		t.Errorf("a mode: set profile: no error")
	}

	ev := "kind: race\nmodule: m\nresult: pass\nhost: linux/arm64 host 2\nreach: std/native/llrt/alloc.xo\ncommand: x\n\nbody\n"
	got, err := setHeader(ev, "ran", "std/native/llrt/alloc.xo: new")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "reach: std/native/llrt/alloc.xo\nran: std/native/llrt/alloc.xo: new\ncommand: x\n\nbody\n") {
		t.Errorf("setHeader ran after reach:\n%s", got)
	}
	noReach := strings.Replace(ev, "reach: std/native/llrt/alloc.xo\n", "", 1)
	got, _ = setHeader(noReach, "ran", "v")
	if !strings.Contains(got, "host: linux/arm64 host 2\nran: v\ncommand: x") {
		t.Errorf("setHeader ran after host: without reach:\n%s", got)
	}
	got, _ = setHeader(got, "reach", "r")
	if !strings.Contains(got, "host: linux/arm64 host 2\nreach: r\nran: v\ncommand: x") {
		t.Errorf("setHeader reach before ran:\n%s", got)
	}

	// no profile: the evidence file is not touched
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "std", "evidence", "m"), 0o755)
	os.WriteFile(filepath.Join(root, "std", "evidence", "m", "race.md"), []byte(ev), 0o644)
	if err := recordRan(root, t.TempDir(), "m", "race"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "std", "evidence", "m", "race.md")); string(b) != ev {
		t.Errorf("recordRan with no profile changed the evidence:\n%s", b)
	}
}

// TestRanRecordOwn (decision 0807, task #1843): recordRan keeps the
// module's own functions with the runtime's, drops other modules', and
// marks the header ran-scope: rt, own.
func TestRanRecordOwn(t *testing.T) {
	root := t.TempDir()
	put := func(rel, text string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("std/m.xo", "pub fn parse(s: Str) -> Int {\n  s.len()\n}\n")
	put("std/other.xo", "pub fn x() -> Int {\n  1\n}\n")
	put("std/native/llrt/alloc.xo", "// owner: rt\n\nfn new() -> Int {\n  1\n}\n")
	ev := "kind: race\nmodule: m\nresult: pass\nhost: linux/arm64 host 2\ncommand: x\n\nbody\n"
	put("std/evidence/m/race.md", ev)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "cover-1.out"), []byte("mode: func\nstd/m.xo m.parse\nstd/other.xo other.x\nstd/native/llrt/alloc.xo alloc.new\n"), 0o644)
	if err := recordRan(root, dir, "m", "race"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "std", "evidence", "m", "race.md"))
	if want := "host: linux/arm64 host 2\nran: std/m.xo: parse; std/native/llrt/alloc.xo: new\nran-scope: rt, own\ncommand: x\n"; !strings.Contains(string(b), want) {
		t.Errorf("recordRan:\n%s\nwant it to hold:\n%s", b, want)
	}
}

// TestCoverKindsRace: race records coverage again since task #1700 made
// the hit byte an atomic store (50705fba46 had dropped it for the
// .xo.cover data races), and every evidence kind still does.
func TestCoverKindsRace(t *testing.T) {
	for _, k := range []string{"race", "stress", "fuzz", "scaling", "interop", "invariants"} {
		if !coverKinds[k] {
			t.Errorf("coverKinds lost %s", k)
		}
	}
}
