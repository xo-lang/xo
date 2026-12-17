package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// TestFresh (task #2192, decision 0820): the page counts evidence by the
// release check's rule, not by age: a record 100 days old with a minor
// tagged after it and no code change since its commit is fresh; 41 changed
// lines of its module's code make it stale; a matching source: hash keeps
// it fresh whatever changed.
func TestFresh(t *testing.T) {
	saveRepo, saveCl, saveCache := repo, closureFiles, evCache
	defer func() { repo, closureFiles, evCache = saveRepo, saveCl, saveCache }()
	repo = t.TempDir()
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
	run("init", "-q", "-b", "main")
	write("std/m.xo", "pub fn f() -> Int { 1 }\n")
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	c1 := run("rev-parse", "--short=9", "HEAD")
	old := time.Now().UTC().AddDate(0, 0, -100).Format("2006-01-02")
	write("std/evidence/m/race.md", "kind: race\nmodule: m\nresult: pass\nsource: old\ncommit: "+c1+"\ndate: "+old+"\nmeasure: 1 case\n\ntext\n")
	write("std/m_test.xo", "test \"t\" {}\n")
	run("add", "-A")
	run("commit", "-q", "-m", "evidence and a test")
	run("tag", "v0.99.0")
	closureFiles = func(m string) (string, []string) { return "cur-" + m, []string{"std/m.xo"} }
	got := func() bool {
		evCache = map[string]map[string]evFile{}
		_, ok := evidence("m")["race"]
		return ok
	}
	if !got() {
		t.Errorf("a %s record (100 days old, v0.99.0 tagged after it), no code change: not fresh, want fresh", old)
	}
	var b strings.Builder
	for i := 0; i < 41; i++ {
		fmt.Fprintf(&b, "pub fn g%d() -> Int { %d }\n", i, i)
	}
	write("std/m.xo", "pub fn f() -> Int { 1 }\n"+b.String())
	run("commit", "-q", "-am", "41 lines")
	if got() {
		t.Error("41 changed lines of its own code: fresh, want stale")
	}
	closureFiles = func(m string) (string, []string) { return "old", []string{"std/m.xo"} }
	if !got() {
		t.Error("source: hash equal to the module's: not fresh, want fresh")
	}
}

func TestDecimals(t *testing.T) {
	for in, want := range map[string][]float64{
		"decode 1.04, encode 0.94 of Go's wall": {1.04, 0.94},
		"v0.35.0 and 2026-11-02 and 1/2.5":      {0.35},
		"x1.25y -0.5 12.75":                     {1.25, 12.75},
		"1.2.3":                                 {1.2},
	} {
		// the answers are Python's re.findall(r"(?<![\d./-])\d+\.\d+(?![\d])") on each
		if got := decimals(in); !reflect.DeepEqual(got, want) {
			t.Errorf("decimals(%q) = %v, want %v", in, got, want)
		}
	}
}

// TestFeatAuditGaps: decision 0655, a module whose rows are all done is
// Proven only when its Go packages have no open stdaudit gap and no row
// outside Go's standard library lacks its audit.
func TestFeatAuditGaps(t *testing.T) {
	rowsByMod = map[string][]string{"utf": {"done"}, "clean": {"done", "done"}, "part": {"done", "partial"}, "cbor": {"unaudited"}, "pg": {"done"}}
	pkgsByMod = map[string][]string{"utf": {"utf8"}, "clean": {"base64", "utf16"}, "part": {"csv"}, "pg": {"pgtype"}}
	gapsByPkg = map[string][]string{"utf8": {"utf8.FullRune", "utf8.DecodeLastRune"}, "csv": {"csv.Reader.FieldPos"}}
	// rule 8: categorized not planned rows are resolved and counted
	npByPkg = map[string][]string{"pgtype": {"pgtype.Point", "pgtype.Box"}}
	for _, c := range []struct{ mod, level, text string }{
		{"utf", "Solid", "all 1 mapped Go rows done, 2 open stdaudit gaps (utf8.DecodeLastRune, utf8.FullRune)"},
		{"clean", "Proven", "all 2 mapped Go rows done, no open stdaudit gap"},
		{"part", "Solid", "1 of 2 mapped Go rows done, 1 partial, 1 open stdaudit gaps"},
		{"cbor", "Solid", "all 1 mapped rows done, 1 outside Go's standard library without a symbol audit yet (decision 0655)"},
		{"pg", "Proven", "all 1 mapped Go rows done, no open stdaudit gap (2 not planned by category, decision 0655 rule 8)"},
	} {
		if f := feat(c.mod); f.level != c.level || f.text != c.text {
			t.Errorf("feat(%s) = %s %q, want %s %q", c.mod, f.level, f.text, c.level, c.text)
		}
	}
}

// TestGapOwner: a `gap(MODULE): what` row counts against MODULE only; a
// `gap: what` row against every module of its Go package (task #2343:
// net.Dialer.KeepAlive dropped dns, netip and udp with the prelude).
func TestGapOwner(t *testing.T) {
	old := repo
	t.Cleanup(func() { repo = old })
	repo = t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "scripts", "stdaudit"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := "net.Dialer.KeepAlive = gap(prelude): no TCP keep-alive settings\nnet.Foo = gap: shared\nnet.Bar = std/prelude.Net\n"
	if err := os.WriteFile(filepath.Join(repo, "scripts", "stdaudit", "map.txt"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	gapsByPkg, gapsByMod, npByPkg = map[string][]string{}, map[string][]string{}, map[string][]string{}
	pkgsByMod = map[string][]string{"prelude": {"net"}, "dns": {"net"}}
	readAuditGaps()
	if got := strings.Join(auditGaps("prelude"), ","); got != "net.Dialer.KeepAlive,net.Foo" {
		t.Errorf("auditGaps(prelude) = %s", got)
	}
	if got := strings.Join(auditGaps("dns"), ","); got != "net.Foo" {
		t.Errorf("auditGaps(dns) = %s, want only the unowned net.Foo", got)
	}
	for _, c := range []struct {
		val, owner string
		bad        bool
	}{
		{"gap(x509): no raw TBS", "x509", false},
		{"gap: shared", "", false},
		{"gap(): x", "", true},
		{"gap(a b): x", "", true},
		{"gap(x509) no colon", "", true},
	} {
		o, err := gapOwner(c.val)
		if o != c.owner || (err != nil) != c.bad {
			t.Errorf("gapOwner(%q) = %q, %v; want %q, bad %v", c.val, o, err, c.owner, c.bad)
		}
	}
}

// TestNotPlannedCategory: decision 0655 rule 8's `not planned: CATEGORY:
// reason`: a known category is resolved, a design choice must name its
// decision, an older reason has no category.
func TestNotPlannedCategory(t *testing.T) {
	for _, c := range []struct {
		reason, cat string
		bad         bool
	}{
		{"platform-specific: GSSAPI needs a system library", "platform-specific", false},
		{"design choice: decision 0278: text format results", "design choice", false},
		{"design choice: text format results", "", true},
		{"plug-in extension points: Go's codec interface", "plug-in extension points", false},
		{"the scheduler (decision 0474)", "", false},
		{"see x: y", "", false},
	} {
		cat, err := npCategory(c.reason)
		if cat != c.cat || (err != nil) != c.bad {
			t.Errorf("npCategory(%q) = %q, %v; want %q, bad %v", c.reason, cat, err, c.cat, c.bad)
		}
	}
}

// TestPerfHelpers: an internal helper takes the lowest perf mark among
// its users (lead, 2026-11-15), and says whose.
func TestPerfHelpers(t *testing.T) {
	for h, users := range perfHelpers {
		got := perf(h)
		low := 2
		for _, u := range users {
			if l := lv[perf(u).level]; l < low {
				low = l
			}
		}
		if got.level != nm[low] {
			t.Errorf("perf(%q) = %s, want %s (the lowest of %v)", h, got.level, nm[low], users)
		}
		if !strings.Contains(got.text, users[0]) {
			t.Errorf("perf(%q) text %q does not name its users", h, got.text)
		}
	}
}

// TestMissingPerfHelper (task #2410): a helper with its own passing perf
// row (protowire's 0.763 "over the cases above 5 ms") is marked Early
// because one of its users has no row; missing() must say so, not read
// the row as "worst Xo / Go 0.763 over 1.05".
func TestMissingPerfHelper(t *testing.T) {
	oldRepo := repo
	repo = t.TempDir()
	defer func() { repo = oldRepo }()
	perfHelpers["zzh"] = []string{"zzu1", "zzu2"}
	defer delete(perfHelpers, "zzh")
	evCache["zzh"] = map[string]evFile{"perf": {
		hdr: map[string]string{
			"kind": "perf", "result": "pass", "host": "linux/amd64 host", "arch": "linux/amd64",
			"date":    "2026-12-14",
			"measure": "3 cases of 1 twin directories, worst Xo / Go 0.763 over the cases above 5 ms (Proven at or under 1.05), 17s",
		},
		path: "std/evidence/zzh/perf.md",
	}}
	defer delete(evCache, "zzh")
	xs := missing("zzh", mark{level: "Proven"}, mark{level: "Proven"}, perf("zzh"))["performance"]
	if len(xs) != 1 || !strings.Contains(xs[0], "its users' marks") || strings.Contains(xs[0], "over 1.05") {
		t.Errorf("missing(zzh) performance = %q, want its users' marks, not over 1.05", xs)
	}
}

// TestMarksJSON: the -json snapshot's shape, which xw std (workstream
// std.xo) parses.
func TestMarksJSON(t *testing.T) {
	data, err := marksJSON("abc", "2026-11-15T18:00:00-05:00", []modMarks{{Module: "std/json", Features: "Proven", Testing: "Solid", Performance: "Early", Overall: "Early"}})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"sha": "abc", "at": "2026-11-15T18:00:00-05:00", "modules": []any{map[string]any{"module": "std/json", "features": "Proven", "testing": "Solid", "performance": "Early", "overall": "Early"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestMissing: what a module lacks for Proven on each axis below it (xw
// #93); a Proven axis has no entry.
func TestMissing(t *testing.T) {
	rowsByMod = map[string][]string{"zzpart": {"done", "partial", "unaudited"}, "zzdone": {"done"}}
	pkgsByMod = map[string][]string{"zzpart": {"zzcsv"}}
	gapsByPkg = map[string][]string{"zzcsv": {"csv.Reader.FieldPos", "csv.Writer.UseCRLF"}}
	got := missing("zzpart", mark{level: "Solid"}, mark{level: "Early"}, mark{level: "Early", text: "x"})
	want := map[string][]string{
		"features":    {"1 partial Go rows", "1 rows without a symbol audit (decision 0655)", "2 open map.txt gaps: csv.Reader.FieldPos, csv.Writer.UseCRLF"},
		"testing":     {"race evidence", "stress evidence", "fuzz evidence", "interop evidence", "scaling evidence"},
		"performance": {"no committed row against Go: a Go twin and a timing row"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("missing(zzpart) = %v, want %v", got, want)
	}
	if m := missing("zzdone", mark{level: "Proven"}, mark{level: "Proven"}, mark{level: "Proven"}); m != nil {
		t.Fatalf("missing of an all-Proven module = %v, want nil", m)
	}
}

// TestFeatAudit: decision 0691: a module no Go package maps to is Proven
// when std/evidence/MODULE/features.md lists every feature with a test that
// exists and none open; Solid otherwise, naming what is open.
func TestFeatAudit(t *testing.T) {
	old, oldBG := repo, beyondGo
	defer func() { repo, beyondGo = old, oldBG }()
	repo = t.TempDir()
	rowsByMod = map[string][]string{}
	beyondGo = map[string]string{"ws": "Go has no websocket in std"}
	write := func(p, s string) {
		p = filepath.Join(repo, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("test/golden/ui_live/main.xo", "")
	write("std/ui_test.xo", "")
	write("std/evidence/ui/features.md", "# std/ui features\n\n- [x] live pages | decision 0689 | test/golden/ui_live\n- [x] slots | decision 0670 | `std/ui_test.xo:test_slot`\n")
	write("std/evidence/half/features.md", "- [x] a | decision 1 | std/ui_test.xo\n- [ ] b | decision 2 | streaming not done\n- [x] c | decision 3 |\n- [x] d | decision 4 | std/gone_test.xo\n")
	write("std/evidence/empty/features.md", "# nothing yet\n")
	for _, c := range []struct{ mod, level, text string }{
		{"ui", "Proven", "feature audit: all 2 features tested, none open (decision 0691)"},
		{"half", "Solid", "feature audit: 1 of 4 features tested, 1 open (b), 2 done without a test (c (no test), d (no file std/gone_test.xo))"},
		{"empty", "Solid", "feature audit lists no feature (decision 0691)"},
		{"ws", "Solid", "beyond Go: Go has no websocket in std; no feature audit yet (decision 0691)"},
		{"none", "Solid", "no Go package maps to it; no feature audit yet (decision 0691)"},
	} {
		if f := feat(c.mod); f.level != c.level || f.text != c.text {
			t.Errorf("feat(%s) = %s %q, want %s %q", c.mod, f.level, f.text, c.level, c.text)
		}
	}
}

// TestPerfEvidenceHosts: perf evidence counts from the hosts ADR 0712 (as
// amended, 9985b92af; task #301) times it on: the amd64 host and host 2. A
// host 1 row (or an unlabelled linux/arm64 one, as json's and time's were)
// dated on or before 2026-11-17 that meets the bar stays; a newer host 1 row,
// and any row from hosts 3 or 4 (containers on the Mac Studio) or the Mac,
// (TestEvCounts covers which results count.)
// does not count. serverperf's measure line ("worst Xo / Go cost N") counts
// as perf's does ("worst Xo / Go N").
func TestPerfEvidenceHosts(t *testing.T) {
	const pm = "4 cases of 1 twin directories, worst Xo / Go 1.020 over the cases above 5 ms (Proven at or under 1.05), 3m0s"
	// commit times: a host 1 row counts when committed at or before ADR
	// 0712's commit (task #304), whatever its UTC date line says
	const old, at01, at03, none = 1794571200, 1794963600, 1794970800, 0
	keep := evCommitted
	defer func() { evCommitted = keep }()
	for _, c := range []struct {
		m, host, arch, date, measure string
		committed                    int64
		want                         string
	}{
		{"zz-amd64", "linux/amd64 host", "linux/amd64", "2026-11-18", pm, at03, "Proven"},
		{"zz-amd64-uncommitted", "linux/amd64 host", "linux/amd64", "2026-11-18", pm, none, "Proven"},
		{"zz-amd64-bare", "linux/amd64", "linux/amd64", "2026-12-10", pm, at03, "Proven"},
		{"zz-amd64-bare-mac", "linux/amd64", "darwin/arm64", "2026-12-14", pm, at03, "Early"},
		{"zz-amd64-bare-noarch", "linux/amd64", "", "2026-12-10", pm, at03, "Early"},
		{"zz-host2", "linux/arm64 host 2", "linux/arm64", "2026-11-18", pm, at03, "Proven"},
		{"zz-host1-old", "linux/arm64 host 1", "linux/arm64", "2026-11-13", pm, old, "Proven"},
		{"zz-bare-old", "linux/arm64", "linux/arm64", "2026-11-14", pm, old, "Proven"},
		{"zz-host1-0100z", "linux/arm64 host 1", "linux/arm64", "2026-11-18", pm, at01, "Proven"},
		{"zz-bare-0100z", "linux/arm64", "linux/arm64", "2026-11-18", pm, at01, "Proven"},
		{"zz-host1-0300z", "linux/arm64 host 1", "linux/arm64", "2026-11-18", pm, at03, "Early"},
		{"zz-host1-uncommitted", "linux/arm64 host 1", "linux/arm64", "2026-11-17", pm, none, "Early"},
		{"zz-bare-0300z", "linux/arm64", "linux/arm64", "2026-11-18", pm, at03, "Early"},
		{"zz-host3", "linux/arm64 host 3", "linux/arm64", "2026-11-18", pm, at03, "Early"},
		{"zz-host4", "linux/arm64 host 4", "linux/arm64", "2026-11-18", pm, at03, "Early"},
		{"zz-host4-old", "linux/arm64 host 4", "linux/arm64", "2026-11-13", pm, old, "Early"},
		{"zz-mac", "darwin/arm64", "darwin/arm64", "2026-11-18", pm, at03, "Early"},
		{"zz-serverperf-amd64", "linux/amd64 host", "linux/amd64", "2026-11-18", "6 workload and backend figures, worst Xo / Go cost 1.040 (the worse of throughput and CPU or wall per figure; Proven at or under 1.05), 9m0s", at03, "Proven"},
		{"zz-serverperf-slow", "linux/amd64 host", "linux/amd64", "2026-11-18", "6 workload and backend figures, worst Xo / Go cost 1.200 (the worse of throughput and CPU or wall per figure; Proven at or under 1.05), 9m0s", at03, "Solid"},
		{"zz-amd64-slow", "linux/amd64 host", "linux/amd64", "2026-11-19", "4 cases of 1 twin directories, worst Xo / Go 1.409 over the cases above 5 ms (Proven at or under 1.05), 3m0s", at03, "Solid"},
		{"zz-host2-veryslow", "linux/arm64 host 2", "linux/arm64", "2026-11-19", "4 cases of 1 twin directories, worst Xo / Go 1.591 over the cases above 5 ms (Proven at or under 1.05), 3m0s", at03, "Early"},
	} {
		path := "std/evidence/" + c.m + "/perf.md"
		evCommitted = func(p string) int64 {
			if p != path {
				t.Fatalf("%s: commit time asked for %s, want %s", c.m, p, path)
			}
			return c.committed
		}
		evCache[c.m] = map[string]evFile{"perf": {hdr: map[string]string{"kind": "perf", "result": "pass", "host": c.host, "arch": c.arch, "date": c.date, "measure": c.measure}, path: path}}
		if got := perf(c.m); got.level != c.want {
			t.Errorf("%s (%s, %s): perf = %s %q, want %s", c.m, c.host, c.date, got.level, got.text, c.want)
		}
		if c.want == "Early" && c.host != "linux/amd64 host" && c.host != "linux/arm64 host 2" && !(c.host == "linux/amd64" && c.arch == "linux/amd64") {
			if xs := missing(c.m, mark{level: "Proven"}, mark{level: "Proven"}, perf(c.m))["performance"]; len(xs) == 0 || !strings.Contains(xs[0], "ADR 0712") {
				t.Errorf("%s: missing performance = %q, want the host named against ADR 0712", c.m, xs)
			}
		}
		delete(evCache, c.m)
	}
}

// TestGotestsEvidence: decision 0720's gotests kind. A module with a
// gotests.md needs it to pass (a failed run is a mismatch with Go) for a
// Proven testing mark, as a review.md is needed once it exists; one
// without needs none while gotestsRequired is off; a counted run's cases
// show in the mark, and lift a module with no other Go differential from
// Early to Solid.
func TestGotestsEvidence(t *testing.T) {
	old, oldCache, oldCorpus, oldDiff, oldParsers := repo, evCache, corpus, godiff, parsers
	defer func() { repo, evCache, corpus, godiff, parsers = old, oldCache, oldCorpus, oldDiff, oldParsers }()
	repo = t.TempDir()
	corpus, godiff, parsers = map[string]bool{}, map[string]evText{}, map[string]bool{}
	for _, m := range []string{"zzg", "zzf", "zze"} {
		p := filepath.Join(repo, "std/evidence", m)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "gotests.md"), []byte("kind: gotests\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	base := func() map[string]evFile {
		return map[string]evFile{
			"race":    {map[string]string{}, ""},
			"stress":  {map[string]string{}, ""},
			"fuzz":    {map[string]string{"measure": "fz"}, ""},
			"interop": {map[string]string{}, ""},
			"scaling": {map[string]string{}, ""},
		}
	}
	gt := evFile{map[string]string{"measure": "307 cases from 10 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go"}, ""}
	zzg := base()
	zzg["gotests"] = gt
	evCache = map[string]map[string]evFile{"zzg": zzg, "zzf": base(), "zzn": base(), "zze": {"gotests": gt}}
	for _, c := range []struct{ mod, level, text string }{
		{"zzg", "Proven", "Proven evidence (race, stress, fuzz, gotests, interop, scaling; decisions 0616 and 0820): fz; Go test tables: 307 cases from 10 tables"},
		{"zzn", "Proven", "Proven evidence (race, stress, fuzz, interop, scaling; decisions 0616 and 0820): fz"},
		{"zze", "Solid", "Go test tables: 307 cases from 10 tables"},
	} {
		if g := test(c.mod); g.level != c.level || g.text != c.text {
			t.Errorf("test(%s) = %s %q, want %s %q", c.mod, g.level, g.text, c.level, c.text)
		}
	}
	if g := test("zzf"); g.level == "Proven" {
		t.Errorf("test(zzf) = Proven with a gotests.md that does not count")
	}
	if got := missing("zzf", mark{level: "Proven"}, mark{level: "Solid"}, mark{level: "Proven"})["testing"]; !reflect.DeepEqual(got, []string{"gotests evidence"}) {
		t.Errorf("missing(zzf) testing = %v, want [gotests evidence]", got)
	}
}

// TestEvCounts: a perf row over 1.05 (stdproven writes result: fail) is the
// module's committed row and counts, so stdcov reports its worst case
// instead of "no committed row against Go" (brotli 1.555 and random 1.591,
// 2026-11-19); a failed run of any other kind does not count.
func TestEvCounts(t *testing.T) {
	const slow = "7 cases of 1 twin directories, worst Xo / Go 1.555 over the cases above 5 ms (Proven at or under 1.05), 11s"
	for _, c := range []struct {
		kind, result, measure string
		want                  bool
	}{
		{"perf", "pass", "", true},
		{"perf", "fail", slow, true},
		{"perf", "fail", "build failed", false},
		{"fuzz", "fail", slow, false},
		{"race", "pass", "", true},
		{"stress", "", "", false},
	} {
		if got := evCounts(c.kind, map[string]string{"result": c.result, "measure": c.measure}); got != c.want {
			t.Errorf("evCounts(%s, result %q, measure %q) = %v, want %v", c.kind, c.result, c.measure, got, c.want)
		}
	}
}

// TestTodaySummaryTestingNote: the "Today:" line's note on the testing
// evidence follows the testing count (task #626: at c593847d75 it said no
// module had the Proven testing evidence beside "testing 96/0/0").
// TestHowTested: ADR 0774 (task #1081): the page says how std is tested
// and what tests each module has, never a Proven count.
func TestHowTested(t *testing.T) {
	facts := map[string]testFact{
		"json":  {ported: true, fuzz: []string{"json_fuzz_test.xo"}, stress: true, history: []string{"stress 2026-12-01"}},
		"cron":  {tables: true, tablesText: "Go test tables: 40 cases from 2 tables"},
		"deque": {},
	}
	got := howTested(facts, 3, 2)
	for _, want := range []string{
		"0774-continuous-testing-replaces-proven.md",
		"- **own**: the module's own tests, `xo test --std-module` (3; 1 have only these).",
		"- **Go**: Go's tests ported, `internal/stdtest/testdata/corpus` (1).",
		"- **T**N: N cases of Go's test tables run through Go and the module (1).",
		"(0, 1, 0)",
		"- **F**: a fuzz harness in the fuzz rotation, or a recorded fuzz run (1).",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("howTested: no %q in\n%s", want, got)
		}
	}
	if regexp.MustCompile(`\d+ Proven`).MatchString(got) {
		t.Errorf("howTested counts Proven modules:\n%s", got)
	}
	// task #2381: compact marks; a recorded run's date only when stale
	if s := facts["json"].marks(); s != "own Go S* F" {
		t.Errorf("json marks: %q", s)
	}
	j := facts["json"]
	j.fresh = map[string]bool{"stress": true}
	if s := j.marks(); s != "own Go S F" {
		t.Errorf("json marks, stress fresh: %q", s)
	}
	if s := facts["cron"].marks(); s != "own T40" {
		t.Errorf("cron marks: %q", s)
	}
	if s := facts["deque"].marks(); s != "own" {
		t.Errorf("deque marks: %q", s)
	}
}

// TestWriteModules: task #2381's condensed table: one row per module with
// its anchor, Status, full Go package names, the open gaps counted and
// named under the table, and a note only for a module off the pattern.
func TestWriteModules(t *testing.T) {
	saveGaps, savePkgs := gapsByMod, pkgsByMod
	defer func() { gapsByMod, pkgsByMod = saveGaps, savePkgs }()
	gapsByMod = map[string][]string{"xml": {"xml.Decoder.DefaultSpace"}}
	pkgsByMod = map[string][]string{"xml": {"xml"}, "csv": {"csv"}, "big": {"big"}}
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	writeModules(w, []modRow{
		{m: "xml", f: mark{"Solid", "all 1 mapped Go rows done, 1 open stdaudit gaps (xml.Decoder.DefaultSpace)", ""}, p: mark{"Solid", "no committed row", ""}, rel: "v0.30.0"},
		{m: "csv", f: mark{"Proven", "all 1 mapped Go rows done, no open stdaudit gap", ""}, p: mark{"Solid", "no committed row", ""}, rel: "v0.31.0"},
		{m: "big", f: mark{"Proven", "all 2 mapped Go rows done, no open stdaudit gap (3 not planned by category, decision 0655 rule 8)", ""}, p: mark{"Solid", "no committed row", ""}, rel: "unreleased"},
	})
	got := b.String()
	for _, want := range []string{
		"| {{< anchor \"mod-xml\" >}}`xml` | Solid | [1](#gaps-xml) | own | none | 0.30.0 |",
		"| {{< anchor \"mod-csv\" >}}`csv` | Proven | 0 | own | none | 0.31.0 |",
		"| unreleased |\n{.stdcov}\n",
		"- {{< anchor \"gaps-xml\" >}}[`std/xml`](#mod-xml): `xml.Decoder.DefaultSpace`",
		"- {{< anchor \"note-big\" >}}[`std/big`](#mod-big): 3 Go symbols not planned by category (rule 8).",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("writeModules: no %q in\n%s", want, got)
		}
	}
	for _, bad := range []string{"[`std/csv`](#mod-csv):", "[`std/xml`](#mod-xml): All", "mapped Go rows"} {
		if strings.Contains(got, bad) {
			t.Errorf("writeModules: a note for a module on the pattern (%q) in\n%s", bad, got)
		}
	}
}

// TestAsOfLine (task #2382, lead msg #2458): the page names main's commit
// and the newest release in CHANGELOG.md's first `## vX.Y.Z` heading, not
// std/VERSION, which stays at the last version main was bumped to while a
// patch release is cut on its own branch (0.64.1: the page said "0.64.0").
func TestAsOfLine(t *testing.T) {
	dir := t.TempDir()
	log := "# Changelog\n\n## Unreleased\n\n- x\n\n## v0.64.1 (2026-12-16)\n\n## v0.64.0 (2026-12-15)\n"
	if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := latestRelease(dir); got != "0.64.1" {
		t.Errorf("latestRelease = %q, want 0.64.1", got)
	}
	if got := asOf("a9f0ab62dd", "2026-12-17", "0.64.1"); got != "Xo main a9f0ab62dd (2026-12-17), after release 0.64.1" {
		t.Errorf("asOf = %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte("# Changelog\n\n## Unreleased\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := latestRelease(dir); got != "" {
		t.Errorf("latestRelease with no release = %q, want empty", got)
	}
}

// TestPerfStaleRow (task #2413): a perf.md whose code changed since is
// still the module's newest row: its own figure at most Solid, with a
// rerun in missing, never an older bench/results row from perfRows
// (prelude's "Str.trim_chars 1.62" of 2026-11-03 showed while its perf.md
// row, worst 1.010, was stale).
func TestPerfStaleRow(t *testing.T) {
	old, oldCache := repo, evCache
	defer func() { repo, evCache = old, oldCache }()
	repo = t.TempDir()
	evCache = map[string]map[string]evFile{}
	write := func(m, measure string) {
		d := filepath.Join(repo, "std/evidence", m)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		body := "kind: perf\nmodule: " + m + "\nresult: pass\ndate: 2026-12-14\nhost: linux/amd64 host\narch: linux/amd64\nmeasure: " + measure + "\n"
		if err := os.WriteFile(filepath.Join(d, "perf.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		evCache[m] = map[string]evFile{} // stale: ev leaves it out
	}
	write("zzstale", "107 cases of 13 twin directories, worst Xo / Go 1.010 over the cases above 5 ms (Proven at or under 1.05), 6m47s")
	perfRows["zzstale"] = perfRow{"Early", "bench/results/x-2026-11-03.md", "Str.trim_chars 1.62 of Go's wall (2026-11-03)"}
	defer delete(perfRows, "zzstale")
	p := perf("zzstale")
	if p.level != "Solid" || !strings.Contains(p.text, "1.010") || !strings.Contains(p.text, "stale") {
		t.Errorf("perf = %s %q, want Solid from the stale perf.md's 1.010", p.level, p.text)
	}
	xs := missing("zzstale", mark{level: "Proven"}, mark{level: "Proven"}, p)["performance"]
	if len(xs) != 1 || !strings.Contains(xs[0], "rerun") || strings.Contains(xs[0], "1.62") {
		t.Errorf("missing performance = %q, want one rerun of the perf.md", xs)
	}
	write("zzslow", "4 cases of 1 twin directories, worst Xo / Go 1.700 over the cases above 5 ms (Proven at or under 1.05), 3m0s")
	if p := perf("zzslow"); p.level != "Early" {
		t.Errorf("a stale row over 1.5: perf = %s %q, want Early", p.level, p.text)
	}
}

// TestPerfRowsSuperseded (task #2413): no perfRows entry outlives a
// module's std/evidence/MODULE/perf.md from a host ADR 0712 counts, which
// supersedes it (a Mac row does not: deque's and tls's stay).
func TestPerfRowsSuperseded(t *testing.T) {
	root := filepath.Join("..", "..")
	for m := range perfRows {
		path := "std/evidence/" + m + "/perf.md"
		hdr, ok := readHdr(filepath.Join(root, path))
		if ok && perfHostWhy(hdr, path) == "" {
			t.Errorf("perfRows[%q] stays while %s counts: remove the row", m, path)
		}
	}
}
