package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestKinds0769 (task #873; decision 0820, task #2189): every module
// needs interop and scaling, and invariants where its spec states a
// security rule or it has an invariants.md, with no backfill window: a
// module Proven before the kinds landed (adler32 was) needs them as well.
func TestKinds0769(t *testing.T) {
	oldRepo, oldCache := repo, evCache
	defer func() { repo, evCache = oldRepo, oldCache }()
	repo = t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "std/evidence/zzold"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "std/evidence/zzold/invariants.md"), []byte("kind: invariants\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	evCache = map[string]map[string]evFile{"zzold": {}, "ui": {}, "zznew": {}, "adler32": {}}
	for _, c := range []struct {
		mod  string
		want []string
	}{
		{"zznew", []string{"interop", "scaling"}},
		{"adler32", []string{"interop", "scaling"}},
		{"ui", []string{"interop", "scaling", "invariants"}},
		// an invariants.md that exists must pass, as review.md
		{"zzold", []string{"interop", "scaling", "invariants"}},
	} {
		if got := need0769(c.mod); !reflect.DeepEqual(got, c.want) {
			t.Errorf("need0769(%s) = %v, want %v", c.mod, got, c.want)
		}
		need := strings.Join(testNeed(c.mod), " ")
		for _, k := range c.want {
			if !strings.Contains(" "+need+" ", " "+k+" ") {
				t.Errorf("testNeed(%s) = %q, want %s in it", c.mod, need, k)
			}
		}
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
}
