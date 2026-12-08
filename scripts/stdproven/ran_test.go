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

// TestCoverKindsNoRace: a --race run records no coverage until task
// #1700 makes the hit byte an atomic store; with it the race kind failed
// every module on .xo.cover data races (2026-12-07).
func TestCoverKindsNoRace(t *testing.T) {
	if coverKinds["race"] {
		t.Fatal("coverKinds has race: --race builds with --cover=func race on .xo.cover until task #1700")
	}
	for _, k := range []string{"stress", "fuzz", "scaling", "interop", "invariants"} {
		if !coverKinds[k] {
			t.Errorf("coverKinds lost %s", k)
		}
	}
}
