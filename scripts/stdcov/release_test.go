package main

import (
	"encoding/json"
	"os"
	"os/exec"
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
	defer func() { repo, curHash = saveRepo, saveHash }()
	repo = t.TempDir()
	curHash = func(m string) string { return "cur-" + m }
	// every module needs interop and scaling (decision 0769, task #873;
	// no backfill window since decision 0820)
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

	// Decision 0769 (task #873): a module without scaling.md is short
	if err := os.Remove(filepath.Join(repo, "std/evidence/zzok/scaling.md")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(releaseShort("zzok"), "|"); got != "no std/evidence/zzok/scaling.md" {
		t.Errorf("zzok without scaling.md: %q", got)
	}
}

// TestStdModulesNested (task #2404): stdModules lists a nested module
// std/DIR/NAME.xo beside its parent std/DIR.xo, as compiler/check/locate.xo's
// std_module_path does (term/vt under term), and nothing else below std/:
// not a directory without a parent module, not std's own directories
// (native, llrt, testdata), not a test file, not a deeper path.
func TestStdModulesNested(t *testing.T) {
	saveRepo := repo
	defer func() { repo = saveRepo }()
	repo = t.TempDir()
	for _, rel := range []string{
		"std/term.xo", "std/term/vt.xo", "std/term/vt_test.xo", "std/term/testdata/x.xo",
		"std/term/vt/deep.xo", "std/orphan/x.xo", "std/native/http.xo", "std/native.xo",
		"std/llrt/rt.xo", "std/testdata/y.xo", "std/prelude.xo", "std/internal.xo", "std/.hid/z.xo",
	} {
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(stdModules(), " "); got != "native term term/vt" {
		t.Fatalf("stdModules = %q, want %q", got, "native term term/vt")
	}
}

// TestStdModulesMatchDoc (task #2404): stdPublic is a Go copy of
// check.std_module_path, so the real std tree's stdModules must be what
// `xo doc --json std` lists (the compiler's rule): the two cannot drift.
// It runs $XO_CLI, else the repository's bin/xo.
func TestStdModulesMatchDoc(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		xo = filepath.Join(root, "bin", "xo")
	}
	if _, err := os.Stat(xo); err != nil {
		t.Skipf("no xo (%v): build bin/xo with go run ./scripts/xobuild", err)
	}
	cmd := exec.Command(xo, "doc", "--json", "std")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("xo doc --json std: %v", err)
	}
	var docs []struct{ Module string }
	if err := json.Unmarshal(out, &docs); err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, d := range docs {
		want = append(want, strings.TrimPrefix(d.Module, "std/"))
	}
	saveRepo := repo
	defer func() { repo = saveRepo }()
	repo = root
	got := stdModules()
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("stdModules (%d) and xo doc std (%d) differ:\n got %v\nwant %v", len(got), len(want), got, want)
	}
	if !strings.Contains(" "+strings.Join(got, " ")+" ", " term/vt ") {
		t.Fatalf("no term/vt in %v", got)
	}
}
