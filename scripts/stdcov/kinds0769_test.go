package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestKinds0769 (task #873): a module Proven when decision 0769 landed
// owes interop and scaling (and invariants where its spec states a
// security rule) by the 0.57 tag; a module outside that list needs them
// now; the window closes at a v0.57.0 tag or a -release cutting 0.57.
func TestKinds0769(t *testing.T) {
	oldRepo, oldCache, oldSet, oldMinor := repo, evCache, proven0769Set, releaseMinor
	oldOverSet, oldOverRead := backfillOverSet, backfillOverRead
	defer func() {
		repo, evCache, proven0769Set, releaseMinor = oldRepo, oldCache, oldSet, oldMinor
		backfillOverSet, backfillOverRead = oldOverSet, oldOverRead
	}()
	repo = t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "std/evidence/zzold"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "std/evidence/zzold/invariants.md"), []byte("kind: invariants\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	proven0769Set = map[string]bool{"zzold": true, "ui": true}
	evCache = map[string]map[string]evFile{
		"zzold": {"interop": {hdr: map[string]string{"result": "n/a", "measure": "ports nothing"}}},
		"ui":    {},
		"zznew": {},
	}
	backfillOverRead, backfillOverSet = true, false
	releaseMinor = ""

	if got := need0769("zznew"); !reflect.DeepEqual(got, []string{"interop", "scaling"}) {
		t.Errorf("need zznew %v", got)
	}
	if got := need0769("ui"); !reflect.DeepEqual(got, []string{"interop", "scaling", "invariants"}) {
		t.Errorf("need ui %v", got)
	}
	// An invariants.md that exists must pass, as review.md.
	if got := need0769("zzold"); !reflect.DeepEqual(got, []string{"interop", "scaling", "invariants"}) {
		t.Errorf("need zzold %v", got)
	}
	if !grandfathered0769("zzold") || grandfathered0769("zznew") {
		t.Error("grandfathered: zzold is in the window, zznew is not")
	}
	if got := owed0769("zzold"); !reflect.DeepEqual(got, []string{"scaling", "invariants"}) {
		t.Errorf("owed zzold %v (interop n/a counts)", got)
	}
	if owed0769("zznew") != nil {
		t.Error("zznew is not in the window: testNeed asks, nothing is owed")
	}
	if n := owedNote("ui"); n != "; decision 0769 backfill by the 0.57 tag: interop, scaling, invariants" {
		t.Errorf("note %q", n)
	}

	releaseMinor = "v0.55.0"
	if !grandfathered0769("ui") {
		t.Error("a release cutting 0.56 keeps the window")
	}
	releaseMinor = "v0.56.0"
	if grandfathered0769("ui") || owedNote("ui") != "" {
		t.Error("a release cutting 0.57 closes the window")
	}
	releaseMinor = ""
	backfillOverSet = true
	if grandfathered0769("ui") {
		t.Error("a v0.57.0 tag closes the window")
	}
}

// TestEvCounts0769: interop n/a counts only with its reason.
func TestEvCounts0769(t *testing.T) {
	for _, c := range []struct {
		kind, result, measure string
		want                  bool
	}{
		{"interop", "n/a", "ports nothing: no Go peer", true},
		{"interop", "n/a", " ", false},
		{"scaling", "n/a", "reason", false},
		{"interop", "fail", "x", false},
		{"scaling", "pass", "", true},
	} {
		if got := evCounts(c.kind, map[string]string{"result": c.result, "measure": c.measure}); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
	for _, c := range []struct {
		tag  string
		n    int
		want bool
	}{{"v0.57.0", 57, true}, {"v0.60.0", 57, true}, {"v0.56.0", 57, false}, {"v0.57.1", 57, false}, {"", 56, false}} {
		if minorAtLeast(c.tag, c.n) != c.want {
			t.Errorf("minorAtLeast(%q, %d) != %v", c.tag, c.n, c.want)
		}
	}
}

// inWindow0769 puts mods in decision 0769's backfill window for a test of
// another rule, whose fixtures have no interop or scaling evidence.
func inWindow0769(t *testing.T, mods ...string) {
	t.Helper()
	saveSet, saveMinor, saveOverSet, saveOverRead := proven0769Set, releaseMinor, backfillOverSet, backfillOverRead
	t.Cleanup(func() {
		proven0769Set, releaseMinor, backfillOverSet, backfillOverRead = saveSet, saveMinor, saveOverSet, saveOverRead
	})
	proven0769Set = map[string]bool{}
	for _, m := range mods {
		proven0769Set[m] = true
	}
	releaseMinor, backfillOverSet, backfillOverRead = "", false, true
}
