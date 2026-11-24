package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReleaseCheck: decision 0760 (task #789): a module ships in a release
// only when every evidence kind it needs passes at its hash now. A fixture
// std tree: zzok has all five kinds at the current hash; zzstale's fuzz.md
// is at an older hash, however recent its date (no grace, unlike the
// page's fresh()); zzmiss has no stress.md and no perf.md; zzfail's race.md
// says result: fail; zzrow has no perf.md but a committed bench/results
// row (perfRows), which needs none.
func TestReleaseCheck(t *testing.T) {
	saveRepo, saveHash := repo, curHash
	saveSet, saveMinor, saveOverSet, saveOverRead := proven0769Set, releaseMinor, backfillOverSet, backfillOverRead
	defer func() {
		repo, curHash = saveRepo, saveHash
		proven0769Set, releaseMinor, backfillOverSet, backfillOverRead = saveSet, saveMinor, saveOverSet, saveOverRead
	}()
	repo = t.TempDir()
	curHash = func(m string) string { return "cur-" + m }
	// Decision 0769's window open, no module in it: every module needs
	// interop and scaling (task #873).
	proven0769Set, releaseMinor, backfillOverSet, backfillOverRead = map[string]bool{}, "", false, true
	perfRows["zzrow"] = perfRow{"Proven", "bench/results/x.md", "x"}
	defer delete(perfRows, "zzrow")

	write := func(rel, text string) {
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ev := func(m, kind, result, source string) {
		meas := "1 case"
		if kind == "perf" {
			meas = "4 cases of 1 twin directories, worst Xo / Go 0.990 over the cases above 5 ms (Proven at or under 1.05), 3m0s"
		}
		write("std/evidence/"+m+"/"+kind+".md", "kind: "+kind+"\nmodule: "+m+"\nresult: "+result+"\nsource: "+source+"\ndate: 2026-11-23\nmeasure: "+meas+"\n\ntext\n")
	}
	for _, m := range []string{"zzok", "zzstale", "zzmiss", "zzfail", "zzrow"} {
		write("std/"+m+".xo", "pub fn f() {}\n")
	}
	write("std/zzok_test.xo", "")
	write("std/internal.xo", "")
	write("std/prelude.xo", "")
	all := []string{"race", "stress", "fuzz", "perf", "interop", "scaling"}
	for _, k := range all {
		ev("zzok", k, "pass", "cur-zzok")
		ev("zzstale", k, "pass", "cur-zzstale")
		ev("zzfail", k, "pass", "cur-zzfail")
	}
	ev("zzstale", "fuzz", "pass", "old-zzstale")
	ev("zzfail", "race", "fail", "cur-zzfail")
	ev("zzmiss", "race", "pass", "cur-zzmiss")
	ev("zzmiss", "fuzz", "pass", "cur-zzmiss")
	ev("zzmiss", "interop", "n/a", "cur-zzmiss")
	ev("zzmiss", "scaling", "pass", "cur-zzmiss")
	for _, k := range []string{"race", "stress", "fuzz", "interop", "scaling"} {
		ev("zzrow", k, "pass", "cur-zzrow")
	}

	mods := stdModules()
	if got := strings.Join(mods, " "); got != "zzfail zzmiss zzok zzrow zzstale" {
		t.Fatalf("stdModules = %q, want the five modules (no _test, internal or prelude)", got)
	}
	for _, c := range []struct {
		m    string
		want []string
	}{
		{"zzok", nil},
		{"zzrow", nil},
		{"zzstale", []string{"std/evidence/zzstale/fuzz.md source old-zzstale, the module's hash is cur-zzstale (rerun)"}},
		{"zzmiss", []string{"no std/evidence/zzmiss/stress.md", "no std/evidence/zzmiss/perf.md"}},
		{"zzfail", []string{`std/evidence/zzfail/race.md result "fail"`}},
	} {
		if got := releaseShort(c.m); strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("releaseShort(%s) = %q, want %q", c.m, got, c.want)
		}
	}
	if n := releaseCheck(mods); n != 3 {
		t.Errorf("releaseCheck = %d short, want 3", n)
	}
	if n := releaseCheck([]string{"zzok", "zzrow"}); n != 0 {
		t.Errorf("releaseCheck of the Proven modules = %d short, want 0", n)
	}

	// Decision 0769 (task #873): a module without scaling.md is short,
	// unless it was Proven when the kinds landed and 0.57 is not cut yet.
	if err := os.Remove(filepath.Join(repo, "std/evidence/zzok/scaling.md")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(releaseShort("zzok"), "|"); got != "no std/evidence/zzok/scaling.md" {
		t.Errorf("zzok without scaling.md: %q", got)
	}
	proven0769Set = map[string]bool{"zzok": true}
	if got := releaseShort("zzok"); got != nil {
		t.Errorf("zzok in 0769's backfill window: %q, want nil", got)
	}
	releaseMinor = "v0.56.0"
	if got := strings.Join(releaseShort("zzok"), "|"); got != "no std/evidence/zzok/scaling.md" {
		t.Errorf("zzok at the 0.57 cut: %q", got)
	}
}
