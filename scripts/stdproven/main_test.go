package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMain runs every test from the repository root. Tests used to move
// there themselves (one os.Chdir that never moved back), so a test's
// paths depended on which tests ran before it: run alone,
// TestStressProgramsSkipRSSUnderCheck found the stress programs; after
// TestSourceHashStopsAtRuntime it found none (main red at a8b0c9cc4,
// task #226).
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(m.Run())
}

// TestSourceHashStopsAtRuntime: decision 0616 section 3 (amended
// 2026-11-14). A module that uses no other std module (deque; uuid used
// none until its v3 and v5 used crypto, 2026-11-15) hashes its own file
// alone (std/internal.xo too when it uses it), and no module's hash
// reaches the runtime core or the prelude.
func TestSourceHashStopsAtRuntime(t *testing.T) {
	_, files, err := sourceHash("deque")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"std/deque.xo"}; !reflect.DeepEqual(files, want) {
		t.Fatalf("deque hashes %v, want %v", files, want)
	}
	rt, err := runtimeFiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"time", "json", "url", "http"} {
		_, files, err := sourceHash(m)
		if err != nil {
			t.Fatal(err)
		}
		own := false
		for _, f := range files {
			if rt[f] || strings.HasPrefix(filepath.Base(f), "sys_") {
				t.Errorf("%s hashes runtime file %s", m, f)
			}
			own = own || f == filepath.Join("std", m+".xo")
		}
		if !own {
			t.Errorf("%s does not hash std/%s.xo: %v", m, m, files)
		}
	}
	// url hashes its native half too; the modules it imports (netip since
	// the URL type, decision 0642) may change, so present, not exact
	_, files, _ = sourceHash("url")
	has := map[string]bool{}
	for _, f := range files {
		has[f] = true
		if rt[f] {
			t.Errorf("url hashes runtime file %s", f)
		}
	}
	if !has["std/native/url_native.xo"] || !has["std/url.xo"] {
		t.Errorf("url hashes %v, want std/url.xo and its std/native/url_native.xo", files)
	}
}

// TestPreludeHash: the prelude's source hash covers the runtime it is the
// entry of (the other modules' hashes stop there).
func TestPreludeHash(t *testing.T) {
	_, files, err := sourceHash("prelude")
	if err != nil {
		t.Fatal(err)
	}
	has := map[string]bool{}
	for _, f := range files {
		has[filepath.ToSlash(f)] = true
	}
	for _, want := range []string{"std/prelude.xo", "std/native/prelude.xo", "std/native/rt.xo", "std/native/llrt/alloc.xo"} {
		if !has[want] {
			t.Errorf("prelude hash files %d, missing %s", len(files), want)
		}
	}
}

// TestPerfOwner: a bench/perf directory is the longest std module's its
// name starts with, or the one perfOwners names.
func TestPerfOwner(t *testing.T) {
	for dir, want := range map[string]string{"termvt": "term/vt", "term": "term", "termline": "term", "html": "html", "htmlparse": "htmlparse", "htmltok": "htmltok", "jsontoken": "json", "timeformat-cache": "time", "url": "url", "aesgcm": "crypto", "ed25519": "crypto", "sort": "prelude", "strsplit": "prelude", "gomath": "prelude", "bytessearch": "prelude"} {
		if got := perfOwner(dir); got != want {
			t.Errorf("perfOwner(%q) = %q, want %q", dir, got, want)
		}
	}
}

// TestSummaryLine: a stress program that returns Err prints its summary,
// then main's "error: ..." line; the race kind judges the summary.
// TestRaceMemOnly: a stress program under --race that failed on memory
// alone, with every result right, is judged by the task churn, whatever
// its summary calls the count (2026-11-17: dns's "0 wrong answers" failed
// its race evidence on memory).
func TestRaceMemOnly(t *testing.T) {
	for _, c := range []struct {
		line string
		want bool
	}{
		{"bufio stress: 9 operations by 64 tasks in 10 min, 0 mismatches, rss 1 MB, FAIL (memory grew)", true},
		{"dns stress: 39309508 lookups by 64 clients in 10 min, 0 wrong answers, rss 204 MB at the mark, 273 MB at the end (34.0%), peak 273 MB, FAIL (memory grew)", true},
		{"smtp stress: 5 sends by 64 clients in 10 min (1 MB of bodies taken), 0 wrong results, rss 3 MB, FAIL (memory grew)", true},
		{"bufio stress: 9 operations by 64 tasks in 10 min, 10 mismatches, rss 1 MB, FAIL (memory grew)", false},
		{"jsonrpc stress: 3703204 calls by 128 tasks in 10 min, 231461 notifications, every answer right, rss 1223 MB at the mark, 2223 MB at the end (82.0%), peak 2223 MB, FAIL (memory grew)", true},
		{"asn1 stress: 9 values by 64 tasks in 10 min, 0 identities broken, rss 1 MB, FAIL (memory grew)", true},
		{"amqptest stress: 9 messages by 64 producers, 9 accepted once and 0 dead lettered by 64 consumers in 10 min, none lost, rss 1 MB, FAIL (memory grew)", true},
		{"otlp stress: 9 exports by 64 tasks in 10 min (9 traces and 9 metrics requests taken), 0 wrong, rss 1 MB, FAIL (memory grew)", true},
		{"multipart stress: 9 forms by 64 tasks in 10 min (1 MB written and read back 3 ways), 0 differences, rss 1 MB, FAIL (memory grew)", true},
		{"sse stress: 9 events by 64 subscribers in 10 min over 9 streams, every event once and in order, rss 1 MB, FAIL (memory grew)", true},
		{"trace stress: 9 spans recorded and 9 read back by 64 tasks in 10 min, 0 promises broken, rss 1 MB, FAIL (memory grew)", true},
		{"asn1 stress: 9 values by 64 tasks in 10 min, 2 identities broken, rss 1 MB, FAIL (memory grew)", false},
		{"otlp stress: 9 exports by 64 tasks in 10 min, 10 wrong, rss 1 MB, FAIL (memory grew)", false},
		{"dns stress: 9 lookups by 64 clients in 10 min, 3 wrong answers, rss 1 MB, FAIL (memory grew)", false},
		{"dns stress: 9 lookups by 64 clients in 10 min, 0 wrong answers, rss 1 MB, pass", false},
	} {
		if got := raceMemOnly(c.line); got != c.want {
			t.Errorf("raceMemOnly(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}

func TestSummaryLine(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"a\ncrc32 stress: 1 operations, 0 mismatches, rss 1 MB, FAIL (memory grew)\nerror: memory grew 12.6%", "crc32 stress: 1 operations, 0 mismatches, rss 1 MB, FAIL (memory grew)"},
		{"x stress: ok, pass", "x stress: ok, pass"},
		// task #1072: an uncaught error's crash bundle line follows the error line
		{"dns stress: 9 lookups by 64 clients in 10 min, 0 wrong answers, rss 1 MB, FAIL (memory grew)\nerror: memory grew 17.06%\ncrash bundle: /home/xo/.cache/xo/crash/s-race-20261201T103458.761816459.xocrash", "dns stress: 9 lookups by 64 clients in 10 min, 0 wrong answers, rss 1 MB, FAIL (memory grew)"},
		{"error: only", "error: only"},
	} {
		if got := summaryLine(c.in); got != c.want {
			t.Errorf("summaryLine(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestKilledUnchecked(t *testing.T) {
	for _, c := range []struct {
		out  string
		want bool
	}{
		{"    idnafuzz_test.go:34: xo test --backend=llvm: signal: killed; 0 passed, 0 failed; the generated file holds 1 tests (40000 generated cases)", true},
		{"    idnafuzz_test.go:34: xo test --backend=llvm: exit status 1; 0 passed, 1 failed; the generated file holds 1 tests", false},
		{"    idnafuzz_test.go:34: xo test --backend=arm64: signal: killed; 3 passed, 0 failed", false},
	} {
		if got := killedUnchecked(c.out); got != c.want {
			t.Errorf("killedUnchecked(%q) = %v, want %v", c.out, got, c.want)
		}
	}
}

func TestNotRun(t *testing.T) {
	for _, c := range []struct{ out, want string }{
		{"=== RUN   TestYamlFuzz\n    yamlfuzz_test.go:34: yamloracle cannot run\n--- SKIP: TestYamlFuzz (0.10s)\nPASS\nok  \tx/internal/stdtest\t0.2s", "skipped"},
		{"testing: warning: no tests to run\nPASS\nok  \tx/internal/stdtest\t0.1s [no tests to run]", "did not run"},
		{"PASS\nok  \tx/internal/stdtest\t0.1s", "did not run"},
		{"=== RUN   TestYamlFuzz\n--- PASS: TestYamlFuzz (12.00s)\nPASS\nok  \tx/internal/stdtest\t12.1s", ""},
	} {
		if got := notRun("TestYamlFuzz", c.out); got != c.want {
			t.Errorf("notRun(%q) = %q, want %q", c.out, got, c.want)
		}
	}
}

// TestEveryFuzzHasHarness: every fuzz test of internal/stdtest is named by
// a harness, so a module's fuzz evidence runs it (gguf, safetensors, region
// and float16 had none: their fuzz runs ran nothing and wrote result [],
// task #788).
func TestEveryFuzzHasHarness(t *testing.T) {
	named := map[string]bool{}
	for _, hs := range harnesses {
		for _, h := range hs {
			named[h.test] = true
		}
	}
	files, err := filepath.Glob("internal/stdtest/*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no internal/stdtest test files: %v", err)
	}
	re := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9]+Fuzz)\(`)
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllSubmatch(b, -1) {
			n++
			if !named[string(m[1])] {
				t.Errorf("%s (%s) is named by no harness in scripts/stdproven/main.go", m[1], filepath.Base(f))
			}
		}
	}
	// No fixed floor: decision 0764 stage F turns Go-ref fuzz harnesses into
	// Xo property tests one module at a time, so the count only falls. The
	// check that the glob still finds them is the other direction: every
	// harness names a fuzz test that exists.
	found := map[string]bool{}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, m := range re.FindAllSubmatch(b, -1) {
			found[string(m[1])] = true
		}
	}
	for name := range named {
		if strings.HasSuffix(name, "Fuzz") && !found[name] {
			t.Errorf("harness test %s is in no internal/stdtest/*_test.go file", name)
		}
	}
	// only Go harnesses (a TestXxxFuzz) need one: since task #1543 retired
	// pty's, the last, every harness names a std test file
	goNamed := 0
	for name := range named {
		if strings.HasSuffix(name, "Fuzz") {
			goNamed++
		}
	}
	if n == 0 && goNamed > 0 {
		t.Fatalf("found no fuzz tests in internal/stdtest, %d harnesses name one", goNamed)
	}
}

func TestRaceRunsStdModuleTests(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"std/htmlent.xo", "std/htmlent_test.xo", "std/cbor_test.xo", "std/native/cbor_test.xo", "std/json.xo", "std/jsonrpc.xo", "std/native/json_test.xo",
		"internal/stdtest/testdata/corpus/json/a.xo", "internal/stdtest/testdata/corpus/jsonfuzz/a.xo", "internal/stdtest/testdata/corpus/jsonrpc/a.xo"} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	targets := func(m string) []string {
		var out []string
		for _, r := range raceRuns(root, m) {
			out = append(out, strings.TrimPrefix(r.target, root+string(filepath.Separator)))
		}
		return out
	}
	if got, want := targets("htmlent"), []string{"--std-module=std/htmlent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("htmlent: %q, want %q", got, want)
	}
	// both std/native/cbor and std/cbor: a bare cbor is ambiguous to xo
	// test (#152: cbor's race failed in 5 s on host 4)
	if got, want := targets("cbor"), []string{"--std-module=native/cbor", "--std-module=std/cbor"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cbor: %q, want %q", got, want)
	}
	c := filepath.Join("internal", "stdtest", "testdata", "corpus")
	if got, want := targets("json"), []string{"--std-module=native/json", filepath.Join(c, "json"), filepath.Join(c, "jsonfuzz")}; !reflect.DeepEqual(got, want) {
		t.Errorf("json: %q, want %q", got, want)
	}
}

// A module whose tests use net runs them with --real: the fake network has
// no UDP, so std/udp's tests failed under stdproven race (2026-11-16).
func TestRaceRunsRealNet(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"std/udp_test.xo":  "use std/task\n\ntest \"a datagram\" uses (net, clock) {\n}\n",
		"std/text_test.xo": "test \"plain\" {\n}\n// uses (net) in a comment\n",
		// a bare uses without net (task #750: std/pty's tests were all
		// skipped under the race kind)
		"std/pty_test.xo":   "test \"a read\" uses proc {\n}\n",
		"std/clock_test.xo": "test \"a tick\" uses (clock) {\n}\n",
	}
	for f, body := range files {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for m, want := range map[string]bool{"udp": true, "text": false, "pty": true, "clock": true} {
		runs := raceRuns(root, m)
		if len(runs) != 1 || runs[0].real != want {
			t.Errorf("%s: runs %+v, want one with real=%v", m, runs, want)
		}
	}
}

func TestRaceStressOnly(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "std", "evidence", "websocket", "stress", "main.xo")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		module    string
		runs, min int
		want      bool
		err       string
	}{
		{"websocket", 0, 10, true, ""},
		{"websocket", 2, 10, false, ""},
		{"websocket", 0, 0, false, "-stress-minutes 0 skips"},
		{"dns", 0, 10, false, "no stress program"},
		{"dns", 1, 10, false, ""},
	} {
		got, err := raceStressOnly(root, c.module, c.runs, c.min)
		if got != c.want || (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
			t.Errorf("%s runs %d minutes %d: %v, %v; want %v, %q", c.module, c.runs, c.min, got, err, c.want, c.err)
		}
	}
	if n := stressOnlyNote("websocket"); !strings.Contains(n, "std/websocket") || !strings.Contains(n, "#120") {
		t.Errorf("note: %s", n)
	}
}

// fuzz shards (#98, lead 2026-11-16: an 8 hour fuzz held host 2 outside
// its lane; one module's 1M cases took 2.5 h and a batch hit offload.sh's
// 180 minutes with no evidence): a shard stops at its minutes with result
// partial, and the next resumes it until the cases or the hours are reached
// a shard does not start a seed round that would end past its minutes
// (#320: a 55 minute jsonrpc shard ran 1h25m and heavyd stopped it at its
// lease's -max): two harnesses of 12 minutes a seed stop after 2 rounds
// (48 minutes), not 3 (72)
func TestFuzzShardStopsBeforeLongRound(t *testing.T) {
	var clock time.Time
	f := fuzzRun{
		hs:    []harness{{"TestAFuzz", "XO_AFUZZ"}, {"TestBFuzz", "XO_BFUZZ"}},
		cases: 1000000, batch: 5000, backends: "arm64,llvm",
		limit: 8 * time.Hour, shard: 55 * time.Minute,
		now: func() time.Time { return clock },
		run: func(h harness, seed, batch int, backends string) ([]byte, error) {
			clock = clock.Add(12 * time.Minute)
			return []byte("--- PASS: " + h.test + " (1s)\n"), nil
		},
	}
	st := fuzzResume("", "src1")
	if err := f.loop(&st); err != nil {
		t.Fatal(err)
	}
	if st.prior > 55*time.Minute || st.seed != st.first+2 || st.pass {
		t.Errorf("shard ran %s, seeds %d to %d (pass %v); want at most 55m, 2 seeds", st.prior, st.first, st.seed-1, st.pass)
	}
}

func TestFuzzShardsMerge(t *testing.T) {
	var clock time.Time
	var seeds []int
	f := fuzzRun{
		hs:    []harness{{"TestXFuzz", "XO_XFUZZ"}},
		cases: 15000, batch: 5000, backends: "arm64,llvm",
		limit: 8 * time.Hour, shard: 20 * time.Minute,
		now: func() time.Time { return clock },
		run: func(h harness, seed, batch int, backends string) ([]byte, error) {
			seeds = append(seeds, seed)
			clock = clock.Add(10 * time.Minute)
			return []byte("--- PASS: " + h.test + " (1s)\n"), nil
		},
	}
	at := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)
	st := fuzzResume("", "src1")
	if err := f.loop(&st); err != nil {
		t.Fatal(err)
	}
	one := f.evidence(st, "x", "abc", "src1", "h2", 8, "h2", at)
	for _, want := range []string{"result: partial\n", "seeds: 2 to 3\n", "cases: TestXFuzz=10000\n", "elapsed: 1200\n", "shards: 1\n", "- TestXFuzz seed 3: 5000 cases"} {
		if !strings.Contains(one, want) {
			t.Errorf("shard 1 evidence lacks %q:\n%s", want, one)
		}
	}
	st = fuzzResume(one, "src1")
	if st.first != 2 || st.seed != 4 || st.ran["TestXFuzz"] != 10000 || st.prior != 20*time.Minute || st.shards != 1 || len(st.log) != 2 {
		t.Fatalf("resume: %+v", st)
	}
	// task #1843: the counts are cases:, since recordRan writes decision
	// 0790's ran: (the functions the runs executed) over a ran: line; a
	// file from before keeps its ran: counts, and a function list is no count
	if st := fuzzResume(strings.Replace(one, "cases: ", "ran: ", 1), "src1"); st.ran["TestXFuzz"] != 10000 {
		t.Errorf("resume from a ran: of counts: %v", st.ran)
	}
	if st := fuzzResume(strings.Replace(one, "cases: TestXFuzz=10000\n", "cases: TestXFuzz=10000\nran: std/x.xo: f\n", 1), "src1"); st.ran["TestXFuzz"] != 10000 {
		t.Errorf("resume with cases: and a ran: of functions: %v", st.ran)
	}
	if st := fuzzResume(strings.Replace(one, "cases: TestXFuzz=10000\n", "ran: std/x.xo: f\n", 1), "src1"); len(st.ran) != 0 {
		t.Errorf("a ran: of functions read as counts: %v", st.ran)
	}
	if err := f.loop(&st); err != nil {
		t.Fatal(err)
	}
	two := f.evidence(st, "x", "abc", "src1", "h2", 8, "h2", at)
	for _, want := range []string{"result: pass\n", "seeds: 2 to 4\n", "TestXFuzz 15000 cases per backend, 2 backends (arm64,llvm), 30m0s in 2 shards", "shards: 2\n", "- TestXFuzz seed 2:", "- TestXFuzz seed 4:"} {
		if !strings.Contains(two, want) {
			t.Errorf("merged evidence lacks %q:\n%s", want, two)
		}
	}
	if fmt.Sprint(seeds) != "[2 3 4]" {
		t.Errorf("seeds run %v, want [2 3 4]", seeds)
	}
	// the hours count over every shard: a 25 minute run passes in shard 2
	f.limit = 25 * time.Minute
	st = fuzzResume(one, "src1")
	f.loop(&st)
	if !st.pass || st.seed != 5 {
		t.Errorf("a run past its hours over two shards: pass %v seed %d", st.pass, st.seed)
	}
	// another source starts over past the last seed; a pass file only moves the seed
	if st := fuzzResume(one, "src2"); st.first != 4 || st.ran["TestXFuzz"] != 0 || st.prior != 0 || len(st.log) != 0 {
		t.Errorf("another source resumed: %+v", st)
	}
	if st := fuzzResume(two, "src1"); st.first != 5 || st.ran["TestXFuzz"] != 0 || st.shards != 0 {
		t.Errorf("a pass file resumed: %+v", st)
	}
	// stdcov counts result: pass only, so a partial file is no evidence yet
	if strings.Contains(one, "result: pass") {
		t.Error("a partial shard says pass")
	}
}

// TestFuzzPartialKeepsPass (#152, lead 2026-11-18: a 385,000-case
// partial amqptest shard replaced the passing 1,000,000-case fuzz.md in
// bfd76fd9f and the module fell from Proven to Early): a partial never
// replaces a pass. It goes to fuzz-partial.md, which the next shard
// resumes; the pass that ends the run writes fuzz.md and removes it.
func TestFuzzPartialKeepsPass(t *testing.T) {
	dir := t.TempDir()
	old := "kind: fuzz\nresult: pass\nsource: src0\nseeds: 2 to 201\n\n- TestXFuzz seed 201\n"
	if err := os.WriteFile(filepath.Join(dir, "fuzz.md"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		return string(b)
	}
	part := "kind: fuzz\nresult: partial\nsource: src1\nseeds: 202 to 278\nshards: 1\n\n- TestXFuzz seed 278\n"
	if err := fuzzWrite(dir, part, false); err != nil {
		t.Fatal(err)
	}
	if got := read("fuzz.md"); got != old {
		t.Errorf("a partial replaced the pass:\n%s", got)
	}
	if got := read("fuzz-partial.md"); got != part {
		t.Errorf("fuzz-partial.md holds %q, want the partial", got)
	}
	if st := fuzzResume(fuzzPrev(dir), "src1"); st.first != 202 || st.seed != 279 || st.shards != 1 {
		t.Errorf("the next shard does not resume the partial: %+v", st)
	}
	pass := "kind: fuzz\nresult: pass\nsource: src1\nseeds: 202 to 401\n\n- TestXFuzz seed 401\n"
	if err := fuzzWrite(dir, pass, true); err != nil {
		t.Fatal(err)
	}
	if got := read("fuzz.md"); got != pass {
		t.Errorf("the pass did not replace fuzz.md:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "fuzz-partial.md")); err == nil {
		t.Error("fuzz-partial.md stays after the pass")
	}
	// with no pass yet, a partial is fuzz.md as before (the shard loop commits it)
	d2 := t.TempDir()
	if err := fuzzWrite(d2, part, false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(d2, "fuzz.md")); string(b) != part {
		t.Errorf("a first partial went elsewhere: %q", b)
	}
}

// TestRunSteps (#152): in parallel every step runs at once (each waits for
// all to start), the lines keep the steps' order, and an error is the
// first step's in that order.
func TestRunSteps(t *testing.T) {
	var started sync.WaitGroup
	started.Add(3)
	lines, err := runSteps([]string{"arm64", "llvm", "check"}, true, func(s string) (string, error) {
		started.Done()
		started.Wait()
		return "- " + s, nil
	})
	if err != nil || strings.Join(lines, ",") != "- arm64,- llvm,- check" {
		t.Fatalf("parallel: %q %v", lines, err)
	}
	var order []string
	lines, err = runSteps([]string{"a", "b"}, false, func(s string) (string, error) {
		order = append(order, s)
		return s, nil
	})
	if err != nil || strings.Join(order, "") != "ab" || strings.Join(lines, "") != "ab" {
		t.Fatalf("in turn: %q %q %v", order, lines, err)
	}
	_, err = runSteps([]string{"a", "b", "c"}, true, func(s string) (string, error) {
		if s != "a" {
			return "", errors.New("fail " + s)
		}
		return s, nil
	})
	if err == nil || err.Error() != "fail b" {
		t.Fatalf("error: %v", err)
	}
}

// TestHarnessesCoverEveryFuzz: every Test...Fuzz of internal/stdtest is a
// harness of some module, so stdproven fuzz runs it (TestMimeFuzz,
// TestPemFuzz and TestProtojsonFuzz were in none until 2026-11-17, and
// mime and protojson had no fuzz evidence to run). unregistered lists the
// exceptions with their reason.
func TestHarnessesCoverEveryFuzz(t *testing.T) {
	unregistered := map[string]string{}
	dir := "internal/stdtest"
	files, err := filepath.Glob(dir + "/*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("internal/stdtest: %v (%d files)", err, len(files))
	}
	have := map[string]bool{}
	for _, hs := range harnesses {
		for _, h := range hs {
			have[h.test] = true
		}
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			name, ok := strings.CutPrefix(l, "func ")
			if !ok || !strings.HasPrefix(name, "Test") {
				continue
			}
			name, _, _ = strings.Cut(name, "(")
			if !strings.HasSuffix(name, "Fuzz") || have[name] || unregistered[name] != "" {
				continue
			}
			t.Errorf("%s (%s) is no module's harness: add it to harnesses in scripts/stdproven/main.go", name, filepath.Base(f))
		}
	}
}

// a harness with a fixed case count per seed (TestProtobufFuzz, 8,942)
// counts its own cases, not -batch, and stops once they reach -cases
func TestFuzzFixedCases(t *testing.T) {
	var clock time.Time
	f := fuzzRun{
		hs:    []harness{{"TestProtobufFuzz", "XO_PROTOFUZZ"}},
		cases: 20000, batch: 5000, backends: "arm64",
		limit: 8 * time.Hour,
		now:   func() time.Time { return clock },
		run: func(h harness, seed, batch int, backends string) ([]byte, error) {
			clock = clock.Add(time.Minute)
			return []byte("--- PASS: " + h.test + " (1s)\n"), nil
		},
	}
	st := fuzzResume("", "src1")
	if err := f.loop(&st); err != nil {
		t.Fatal(err)
	}
	ev := f.evidence(st, "protobuf", "abc", "src1", "h2", 8, "h2", time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC))
	for _, want := range []string{"result: pass\n", "TestProtobufFuzz 26826 cases per backend", "seeds: 2 to 4\n", "- TestProtobufFuzz seed 4: 8942 cases"} {
		if !strings.Contains(ev, want) {
			t.Errorf("evidence lacks %q:\n%s", want, ev)
		}
	}
}

// rssHelper is every stress program's rss_kib, which must return 0 under
// stdproven's --check=all run (stressCheckEnv).
func rssHelper(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\nfn rss_kib(os: Os) -> Int {\n")
	if i < 0 {
		t.Fatalf("%s: no fn rss_kib", path)
	}
	j := strings.Index(s[i:], "\n}\n")
	if j < 0 {
		t.Fatalf("%s: rss_kib has no end", path)
	}
	return s[i+1 : i+j+3]
}

// TestStressProgramsSkipRSSUnderCheck: one rss_kib in every stress
// program, reading the flag stressCheck sets (lead, 2026-11-17, #152:
// std/udp's --check=all run failed on memory alone, 0 mismatches).
func TestStressProgramsSkipRSSUnderCheck(t *testing.T) {
	progs, err := filepath.Glob(filepath.Join("std", "evidence", "*", "stress", "main.xo"))
	if err != nil || len(progs) == 0 {
		t.Fatalf("no stress programs: %v", err)
	}
	name, val, _ := strings.Cut(stressCheckEnv, "=")
	want := rssHelper(t, progs[0])
	if !strings.Contains(want, `os.env.get("`+name+`") ?? "") == "`+val+`" { return 0 }`) {
		t.Fatalf("%s: rss_kib does not return 0 under %s:\n%s", progs[0], stressCheckEnv, want)
	}
	for _, p := range progs[1:] {
		if got := rssHelper(t, p); got != want {
			t.Errorf("%s: rss_kib differs from %s's:\n%s", p, progs[0], got)
		}
	}
}

// TestStressCheckMemoryOnly: a program whose resident set grows with
// every result right passes stressCheck, and the leak report prints; the
// same binary run without the flag fails on memory, as std/udp's did.
// Linux only (rss_kib reads /proc), with the checkout's bin/xo.
func TestStressCheckMemoryOnly(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "arm64" {
		t.Skip("rss_kib reads /proc; --check=all builds arm64")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "bin", "xo")); err != nil {
		t.Skip("no bin/xo (go run ./scripts/xobuild)")
	}
	helper := rssHelper(t, filepath.Join(root, "std", "evidence", "udp", "stress", "main.xo"))
	dir := filepath.Join(t.TempDir(), "grow")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := helper + `
fn main(os: Os) ! {
  let at_mark = rss_kib(os)
  var hold: List[Str] = []
  for i in 0..64 {
    hold.push("${i % 10}".repeat(1 << 20))
  }
  let last = rss_kib(os)
  let growth = if at_mark > 0 { Float(last - at_mark) * 100.0 / Float(at_mark) } else { 0.0 }
  let mem = if at_mark > 0 { "rss ${at_mark / 1024} MB at the mark, ${last / 1024} MB at the end (${growth.round()}%)" } else { "rss not sampled" }
  let mem_ok = at_mark == 0 || growth < 10.0 || last - at_mark < 4096
  os.stdio.println("grow stress: ${hold.len()} strings held, 0 mismatches, ${mem}, ${if mem_ok { "pass" } else { "FAIL (memory grew)" }}")
  if !mem_ok {
    return Err("memory grew ${growth}%")
  }
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	tmp := t.TempDir()
	line, note, err := stressCheck(dir, tmp, 1, 1)
	if err != nil {
		t.Fatalf("stressCheck: %v", err)
	}
	if !strings.Contains(line, "rss not sampled, pass; xo leakcheck: 0 live ") || note == "" {
		t.Errorf("line %q, note %q", line, note)
	}
	out, err := exec.Command(filepath.Join(tmp, "s-check"), "1", "1").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "FAIL (memory grew)") {
		t.Errorf("without %s: %v, want a memory failure:\n%s", stressCheckEnv, err, out)
	}
}

// A race run gives each test the race timeout, not xo test's 60 s default:
// brotli's quality 0 to 11 round trip passed its race checks but ran past a
// minute under --race on host 4 (2026-11-17, #152).
func TestRaceTestTimeout(t *testing.T) {
	got := raceTestArgs("llvm", "10m", raceRun{target: "--std-module=std/brotli"})
	want := []string{"test", "--race", "--backend=llvm", "--timeout=10m", "--std-module=std/brotli"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("raceTestArgs = %q, want %q", got, want)
	}
	if got := raceTestArgs("llvm", "10m", raceRun{target: "x", real: true}); got[len(got)-2] != "--real" {
		t.Errorf("a real run: %q", got)
	}
}

// TestDefaultBackends: on linux/amd64 the runs take the x86-64 backend and
// llvm, on arm64 the arm64 backend and llvm (decision 0708, task #297).
func TestDefaultBackends(t *testing.T) {
	for _, c := range []struct{ arch, want, native string }{
		{"amd64", "amd64,llvm", "amd64"},
		{"arm64", "arm64,llvm", "arm64"},
	} {
		if got := defaultBackends(c.arch); got != c.want {
			t.Errorf("defaultBackends(%q) = %q, want %q", c.arch, got, c.want)
		}
		if got := nativeBackend(c.arch); got != c.native {
			t.Errorf("nativeBackend(%q) = %q, want %q", c.arch, got, c.native)
		}
	}
}

// TestTwoOfThree: decision 0717's memory bar. Two passes end it with no
// third run; one memory failure takes a third run, recorded with the
// others; two memory failures fail the kind; a mismatch fails at once.
func TestTwoOfThree(t *testing.T) {
	for _, c := range []struct {
		runs  string // per run: p pass, m memory only, e error
		lines int
		ok    bool
	}{
		{"pp", 2, true},
		{"mpp", 3, true},
		{"pmp", 3, true},
		{"pmm", 3, false},
		{"mm", 2, false},
		{"pe", 1, false},
		{"mpe", 2, false},
	} {
		n := 0
		lines, err := twoOfThree(func(i int) (string, bool, error) {
			if i != n+1 || n >= len(c.runs) {
				t.Fatalf("%s: run %d after %d runs", c.runs, i, n)
			}
			r := c.runs[n]
			n++
			if r == 'e' {
				return "", false, errors.New("2 mismatches")
			}
			return fmt.Sprintf("- arm64 run %d", i), r == 'm', nil
		})
		if n != len(c.runs) || len(lines) != c.lines || (err == nil) != c.ok {
			t.Errorf("%s: %d runs, lines %q, err %v", c.runs, n, lines, err)
		}
	}
	if !memOnly("websocket stress: 9 messages by 64 tasks in 30 min, 0 mismatches, rss 200 MB at the mark (median of minutes 15 to 17), 240 MB at the end (median of the last 3 minutes; 20%), peak 241 MB, FAIL (memory grew)") {
		t.Error("a memory-only failure is not memOnly")
	}
}

// TestCheckFailureNamesModuleAndTrap (task #349): a failed --check=all
// stress run names the module and the trap first. The fault is a real one:
// native/llrt/heapos's planted write after free under --check=free (a
// stress program cannot plant it: safe Xo frees nothing and a `use c`
// program's malloc is the C library's, not Xo's heap; 2026-11-18). The
// other traps are their report lines.
func TestCheckFailureNamesModuleAndTrap(t *testing.T) {
	dir := filepath.Join("std", "evidence", "zlib", "stress")
	for _, c := range []struct {
		name, text string
		err        error
		want       string
	}{
		{"leak", "zlib stress: 9 rounds, 0 mismatches, rss not sampled, pass\nxo leakcheck: 3 live of 90 allocations", errors.New("exit status 1"), "std/zlib: the arm64 --check=all stress run trapped: blocks live at exit (xo leakcheck: 3 live of 90 allocations)"},
		{"crash", "(the crash report faulted: SIGSEGV)", errors.New("signal: segmentation fault"), "std/zlib: the arm64 --check=all stress run trapped: a crash whose report faulted (the crash report faulted: SIGSEGV)"},
		{"no pass", "zlib stress: 9 rounds, 1 mismatches, FAIL\nxo leakcheck: 0 live of 90 allocations", nil, "std/zlib: the arm64 --check=all stress run trapped: no pass line"},
	} {
		if got := checkFailure(dir, "arm64", c.err, c.text).Error(); !strings.HasPrefix(got, c.want+" (decision 0638") {
			t.Errorf("%s: %q, want prefix %q", c.name, got, c.want)
		}
	}
	if runtime.GOARCH != "arm64" || testing.Short() {
		t.Skip("the planted fault builds arm64 programs")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	xo := filepath.Join(root, "bin", "xo")
	if _, err := os.Stat(xo); err != nil {
		t.Skip("no bin/xo (go run ./scripts/xobuild)")
	}
	cmd := exec.Command(xo, "test", "--count=1", "--std-module=native/llrt/heapos", "--backend=arm64", "--run=write after free", "--check=free")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"))
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the planted write after free ran to the end under --check=free:\n%s", out)
	}
	want := "std/zlib: the arm64 --check=all stress run trapped: XO_FREE_CHECK: a freed block was written after its free"
	if got := checkFailure(dir, "arm64", err, string(out)).Error(); !strings.HasPrefix(got, want) {
		t.Errorf("got %q, want prefix %q", got[:min(len(got), 300)], want)
	}
}

// TestPerfRef: a case whose Go side adds "pkg" is package math's reference
// time beside the portable baseline's row (decision 0721); other cases with
// their own Go arguments are judged rows.
func TestPerfRef(t *testing.T) {
	for _, c := range []struct {
		name, row string
		ok        bool
	}{
		{"bench/perf/gomath/erf///erf/pkg", "bench/perf/gomath/erf", true},
		{"bench/perf/gomath/pow/20///pow/20/pkg", "bench/perf/gomath/pow/20", true},
		{"bench/perf/gomath/erf", "", false},
		{"bench/perf/fan/4///fanout/4", "", false},
		{"bench/perf/gomath/erf///erfc/pkg", "", false},
	} {
		row, ok := perfRef(c.name)
		if row != c.row || ok != c.ok {
			t.Errorf("perfRef(%q) = %q, %v; want %q, %v", c.name, row, ok, c.row, c.ok)
		}
	}
}

// TestPerfDiag: a case whose one argument starts with diag_ is a
// diagnostic row (xw decision #207), and no other.
func TestPerfDiag(t *testing.T) {
	for _, c := range []struct {
		name string
		want bool
	}{
		{"bench/perf/bridge/diag_startup", true},
		{"bench/perf/bridge/diag_str_checked", true},
		{"bench/perf/bridge/str", false},
		{"bench/perf/diag_x/str", false},
		{"bench/perf/gomath/erf///erf/pkg", false},
	} {
		if got := perfDiag(c.name); got != c.want {
			t.Errorf("perfDiag(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestNotRunXoTarget: a ported harness (decision 0764 item 5) ran when
// every backend's xo test says ok with a test passed.
func TestNotRunXoTarget(t *testing.T) {
	for _, c := range []struct{ out, want string }{
		{"== std/deque_test.xo on arm64, seed 2\nok: 1 passed, 0 failed, 0 skipped\n", ""},
		{"== std/deque_test.xo on arm64, seed 2\nno tests to run in the std module deque\n", "did not run"},
		{"== std/deque_test.xo on arm64, seed 2\nok: 0 passed, 0 failed, 1 skipped\n", "did not run"},
	} {
		if got := notRun("std/deque_test.xo", c.out); got != c.want {
			t.Errorf("notRun(%q) = %q, want %q", c.out, got, c.want)
		}
	}
	if h := harnesses["deque"]; len(h) != 1 || h[0].module() != "deque" || h[0].env != "" {
		t.Errorf("deque's harness is %+v, want its property test", h)
	}
}

// TestDNSStressListenPair runs a test of std/evidence/dns/stress's
// listen_pair beside a copy of the program: evidence programs are not std
// modules, so `xo test --std-module` does not reach them, and a std test
// file would run in the gate's wasm step, where WASI has no sockets. The test
// holds a TCP port and asks listen_pair for it first; listen_pair must
// take another port, where the program used to bind UDP on a port the
// system picked and then die when TCP on that port was taken (task
// #1072: dns llvm stress run 1 on host 2, "bind: address already in use").
func TestDNSStressListenPair(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	xo := filepath.Join(root, "bin", "xo")
	if _, err := os.Stat(xo); err != nil {
		t.Skip("no bin/xo (go run ./scripts/xobuild)")
	}
	src := filepath.Join(root, "std", "evidence", "dns", "stress")
	dir := filepath.Join(t.TempDir(), "dnsstress")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(src, "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main_test.xo"), []byte(dnsListenPairTest), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(xo, "test", "--real", dir).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "1 passed, 0 failed") {
		t.Fatalf("xo test --real %s: %v\n%s", dir, err, out)
	}
}

const dnsListenPairTest = `test "listen_pair picks another port when the TCP side of the first is taken" uses (net) {
  let held = os.net.listen("127.0.0.1:0").or_fault("hold a tcp port")
  let taken = held.addr()
  let (u, l) = listen_pair(os.net, [taken]).or_fault("listen_pair")
  expect(u.local_addr() != taken) == true
  expect(l.addr()) == u.local_addr()
  u.close()
  l.close()
  held.close()
}
`

// TestEvidenceProgramsBuild builds every std/evidence program (each dir
// with a main.xo). They sit outside the module tests, so a std or language
// change that breaks one went unseen until its evidence run: decision
// 0649's open enums (XO0306 in the jpeg and png stress programs) and
// 42418b18d1's rewrite of four yaml NODE_CASES rows as pairs (XO0401)
// failed only when task #1072 reran them on 2026-12-01.
func TestEvidenceProgramsBuild(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	xo := filepath.Join(root, "bin", "xo")
	if _, err := os.Stat(xo); err != nil {
		t.Skip("no bin/xo (go run ./scripts/xobuild)")
	}
	var dirs []string
	err = filepath.WalkDir(filepath.Join("std", "evidence"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == "main.xo" {
			dirs = append(dirs, filepath.Dir(p))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) < 100 {
		t.Fatalf("found %d evidence programs, want 100 or more", len(dirs))
	}
	out := t.TempDir()
	var mu sync.Mutex
	var failed []string
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, d := range dirs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, d string) {
			defer wg.Done()
			defer func() { <-sem }()
			b, err := exec.Command(xo, "build", "-o", filepath.Join(out, fmt.Sprint(i)), "./"+d).CombinedOutput()
			if err != nil {
				mu.Lock()
				failed = append(failed, fmt.Sprintf("%s: %v\n%s", d, err, b))
				mu.Unlock()
			}
		}(i, d)
	}
	wg.Wait()
	for _, f := range failed {
		t.Error(f)
	}
}

// TestFuzzMods: the fuzz rotation's order (scripts/lead/fuzzrot.sh, task
// #1107) is every module with a harness, once, sorted.
func TestFuzzMods(t *testing.T) {
	ms := fuzzMods()
	if len(ms) != len(harnesses) {
		t.Fatalf("fuzzMods has %d modules, harnesses %d", len(ms), len(harnesses))
	}
	for i, m := range ms {
		if len(harnesses[m]) == 0 {
			t.Errorf("%s has no harness", m)
		}
		if i > 0 && ms[i-1] >= m {
			t.Errorf("not sorted: %s before %s", ms[i-1], m)
		}
	}
}

// TestHarnessModulesQualified: every ported harness's module goes to xo
// test as std/NAME or native/NAME, a file that exists: a bare archive was
// ambiguous (std/archive_test.xo beside std/native/archive_test.xo), so the
// rotation's archive run failed at seed 202 without running a case (task
// #1113).
func TestHarnessModulesQualified(t *testing.T) {
	root := "." // TestMain runs the tests from the repository root
	for name, hs := range harnesses {
		for _, h := range hs {
			m := h.module()
			if m == "" {
				continue
			}
			a := stdModuleArg(root, m)
			rel := strings.TrimPrefix(a, "std/")
			if strings.HasPrefix(a, "std/native/") || (!strings.HasPrefix(a, "std/") && !strings.HasPrefix(a, "native/")) {
				t.Errorf("%s: --std-module=%s is not qualified (std/NAME or native/NAME)", name, a)
				continue
			}
			if _, err := os.Stat(filepath.Join(root, "std", rel+"_test.xo")); err != nil {
				t.Errorf("%s: --std-module=%s: %v", name, a, err)
			}
		}
	}
	if a := stdModuleArg(root, "archive"); a != "std/archive" {
		t.Errorf("archive goes to xo test as %q, want std/archive", a)
	}
	// std/native/crypto_test.xo's harness: module native/crypto, not
	// std/native/crypto (task #1201: the rotation's crypto run failed at
	// seed 202 with XO0601 for every native/llrt import)
	if a := stdModuleArg(root, "native/crypto"); a != "native/crypto" {
		t.Errorf("native/crypto goes to xo test as %q, want native/crypto", a)
	}
}

// TestEveryPropertyTestInHarness (task #2260): every property test in a std
// test file (a test with a testing.Gen parameter) is reached by some fuzz
// harness, so a fuzz run actually exercises it. Go-reference properties had
// lived in std/native/llrt/http1_test.xo, std/native/llrt/neturl_test.xo and
// std/uniclass_test.xo with no harness naming those files, so their fuzz
// rows never ran them. A test in std/testing_test.xo is reached by the
// harness whose sharedRun text its name holds (or the testing harness, whole
// file); a noHarness module's file is run by the tool noHarness names.
func TestEveryPropertyTestInHarness(t *testing.T) {
	re := regexp.MustCompile(`^test "([^"]+)".*for\s+\w+:\s*(?:testing\.)?Gen\b`)
	type prop struct{ file, name string }
	var props []prop
	err := filepath.WalkDir("std", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "evidence" || d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.xo") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, ln := range strings.Split(string(b), "\n") {
			if m := re.FindStringSubmatch(ln); m != nil {
				props = append(props, prop{filepath.ToSlash(p), m[1]})
			}
		}
		return nil
	})
	if err != nil || len(props) == 0 {
		t.Fatalf("walk std for property tests: %v (%d found)", err, len(props))
	}
	noHarnessFile := map[string]bool{}
	for m := range noHarness {
		noHarnessFile["std/"+m+"_test.xo"] = true
	}
	reached := func(file, name string) bool {
		if noHarnessFile[file] {
			return true
		}
		for mod, hs := range harnesses {
			for _, h := range hs {
				if h.test != file || h.env != "" {
					continue
				}
				if file != sharedHarness || mod == "testing" {
					return true
				}
				if r := sharedRun(mod); r != "" && strings.Contains(name, r) {
					return true
				}
			}
		}
		return false
	}
	for _, p := range props {
		if !reached(p.file, p.name) {
			t.Errorf("%s: property test %q is reached by no fuzz harness in scripts/stdproven/main.go", p.file, p.name)
		}
	}
}

// Every module with fuzz evidence has a harness here, or a noHarness line
// naming the tool that writes it (task #1670: 22 modules whose Go harness
// was retired had neither, so stdproven fuzz refused them with "no fuzz
// harness names M" and their evidence could not be refreshed).
func TestEveryFuzzEvidenceHasHarness(t *testing.T) {
	files, err := filepath.Glob("std/evidence/*/fuzz.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no std/evidence/*/fuzz.md: %v", err)
	}
	// a nested module's (std/evidence/term/vt/fuzz.md, task #2404)
	nested, _ := filepath.Glob("std/evidence/*/*/fuzz.md")
	files = append(files, nested...)
	for _, f := range files {
		m := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(f)), "std/evidence/")
		if len(harnesses[m]) == 0 && noHarness[m] == "" {
			t.Errorf("%s has fuzz evidence (%s) but no harness in scripts/stdproven/main.go and no noHarness line", m, f)
		}
	}
	for m := range noHarness {
		if len(harnesses[m]) > 0 {
			t.Errorf("%s is in both harnesses and noHarness", m)
		}
	}
}

// TestSharedHarnessRunsOnlyItsModule (task #1893): a module whose fuzz
// harness is std/testing_test.xo runs only its own tests there (xo test
// --run), so a url or time fuzz no longer runs std/tls's properties,
// whose seeds opened about 10,000 loopback connections each and used up
// darwin's ephemeral ports. Each such module's --run text picks at least
// one test, and none that uses the network but std/tls's own and
// testing's.
func TestSharedHarnessRunsOnlyItsModule(t *testing.T) {
	b, err := os.ReadFile(sharedHarness)
	if err != nil {
		t.Fatal(err)
	}
	type test struct {
		name string
		net  bool
	}
	var tests []test
	for _, ln := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(ln, `test "`) {
			continue
		}
		name := ln[len(`test "`):]
		name = name[:strings.Index(name, `"`)]
		rest := ln[len(`test "`)+len(name)+1:]
		tests = append(tests, test{name, strings.Contains(name, "std/tls") || strings.Contains(rest, "net")})
	}
	if len(tests) < 20 {
		t.Fatalf("read %d tests from %s", len(tests), sharedHarness)
	}
	n := 0
	for m, hs := range harnesses {
		for _, h := range hs {
			if h.test != sharedHarness {
				continue
			}
			n++
			fuzzModule = m
			r := runText(h)
			if m == "testing" {
				if r != "" {
					t.Errorf("testing: --run %q, want the whole file", r)
				}
				continue
			}
			var picked []string
			for _, x := range tests {
				if !strings.Contains(x.name, r) {
					continue
				}
				picked = append(picked, x.name)
				if x.net && m != "tls" {
					t.Errorf("%s: --run %q picks %q, which opens connections", m, r, x.name)
				}
			}
			if len(picked) == 0 {
				t.Errorf("%s: --run %q picks no test of %s", m, r, sharedHarness)
			}
		}
	}
	fuzzModule = ""
	if n < 10 {
		t.Fatalf("only %d modules use %s", n, sharedHarness)
	}
	if got := runText(harness{sharedHarness, ""}); got != "" {
		t.Errorf("no module under fuzz: --run %q", got)
	}
}

// task #1964: a host that sleeps mid-run fails the run; a run with far
// less work than its backend's best, or than the same host's previous
// row, is named in the row.
func TestStressSuspended(t *testing.T) {
	if err := suspended(30*time.Minute+20*time.Second, 30*time.Minute); err != nil {
		t.Errorf("20 s of drift failed: %v", err)
	}
	err := suspended(30*time.Minute, 19*time.Minute)
	if err == nil || !strings.Contains(err.Error(), "suspended for about 11m0s") {
		t.Errorf("11 min asleep: %v", err)
	}
}

func TestStressLowWork(t *testing.T) {
	// otp on host 2, 2026-12-11: arm64 run 2 slept through
	lines := []string{
		"- arm64 run 1: otp stress: 105416825 keys by 64 tasks in 30 min, 0 identities broken, pass, 30m1s\n- arm64 run 2: otp stress: 48504360 keys by 64 tasks in 30 min, 0 identities broken, pass, 30m1s",
		"- llvm run 1: otp stress: 60349964 keys by 64 tasks in 30 min, 0 identities broken, pass, 30m1s\n- llvm run 2: otp stress: 60577651 keys by 64 tasks in 30 min, 0 identities broken, pass, 30m1s",
	}
	got := lowWork(lines, "", "linux/arm64 host 2")
	if len(got) != 1 || !strings.HasPrefix(got[0], "arm64 run 2 did 48504360, under half of the backend's best run (105416825)") {
		t.Errorf("lowWork = %q", got)
	}
	// the dns arm64 spread in the evidence (0.556) is not flagged
	if got := lowWork([]string{"- arm64 run 1: dns stress: 469505278 lookups by 64 tasks, pass\n- arm64 run 2: dns stress: 261086105 lookups by 64 tasks, pass"}, "", "h"); len(got) != 0 {
		t.Errorf("dns spread flagged: %q", got)
	}
	// the previous row counts only from the same host
	prev := "kind: stress\nhost: linux/arm64 host 3\n\n- llvm run 1: otp stress: 130000000 keys by 64 tasks, pass\n- llvm run 2: otp stress: 125000000 keys by 64 tasks, pass\n"
	if got := lowWork(lines, prev, "linux/arm64 host 3"); len(got) != 3 || !strings.Contains(got[1], "llvm run 1 did 60349964, under half of the previous row's least on llvm (125000000, same host)") {
		t.Errorf("same-host prev: %q", got)
	}
	if got := lowWork(lines, prev, "linux/arm64 host 2"); len(got) != 1 {
		t.Errorf("another host's prev counted: %q", got)
	}
}

// TestInfraError: a seed the host failed (no port, no file descriptor, no
// disk) says so, not that the property failed (task #2035).
func TestInfraError(t *testing.T) {
	for _, c := range []struct{ out, want string }{
		{"--- FAIL: client reads the messages gorilla's does\n    listen: bind: Address already in use\n", "address already in use"},
		{"dial tcp 127.0.0.1:0: connect: cannot assign requested address", "cannot assign requested address"},
		{"open x: too many open files", "too many open files"},
		{"--- FAIL: a property\n    property failed on case 3 with\n", ""},
	} {
		if got := infraError(c.out); got != c.want {
			t.Errorf("infraError(%q) = %q, want %q", c.out, got, c.want)
		}
	}
}

// TestKeepWhole: a failing run's output past tailBytes is kept whole in
// outDir and the error shows its tail after the file's name; a short one
// is shown whole and writes nothing (task #2043).
func TestKeepWhole(t *testing.T) {
	old := outDir
	outDir = filepath.Join(t.TempDir(), "stdproven-out")
	defer func() { outDir = old }()
	short := keepWhole("std/x_test.xo-seed-1", "short")
	if short != "short" {
		t.Fatalf("short output = %q, want it whole", short)
	}
	if _, err := os.Stat(outDir); err == nil {
		t.Fatalf("a short output wrote %s", outDir)
	}
	text := "goroutine 7 [chan receive]:\nthe blocked frame\n" + strings.Repeat("x", tailBytes+100)
	got := keepWhole("std/native/http_test.xo-seed-7", text)
	path := filepath.Join(outDir, "std_native_http_test.xo-seed-7.txt")
	if !strings.HasPrefix(got, "(the whole output, ") || !strings.Contains(got, path) {
		t.Fatalf("the error does not name %s: %.200q", path, got)
	}
	if !strings.HasSuffix(got, text[len(text)-tailBytes:]) || strings.Contains(got, "the blocked frame") {
		t.Fatalf("the error is not the note and the last %d bytes", tailBytes)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != text {
		t.Fatalf("%s holds %d bytes (%v), want the whole %d", path, len(b), err, len(text))
	}
}

// TestFuzzSharedScope (task #2061): a fuzz row from the shared harness
// records its --run text and the properties that ran under it, across
// shards; a seed that names no test it ran fails the run, so a row cannot
// claim cases of properties it did not run (ds-3's tls row, 2026-12-12).
func TestFuzzSharedScope(t *testing.T) {
	saveMod := fuzzModule
	defer func() { fuzzModule = saveMod }()
	fuzzModule = "tls"
	var clock time.Time
	out := "--- PASS: std/tls server reads hellos as crypto/tls (task #1)\n--- PASS: std/tls client reads hostile servers (task #2)\nok: 2 passed, 0 failed, 0 skipped\n"
	f := fuzzRun{
		hs:    []harness{{sharedHarness, ""}},
		cases: 15000, batch: 5000, backends: "arm64,llvm",
		limit: 8 * time.Hour, shard: 20 * time.Minute,
		now: func() time.Time { return clock },
		run: func(h harness, seed, batch int, backends string) ([]byte, error) {
			clock = clock.Add(10 * time.Minute)
			return []byte(out), nil
		},
	}
	at := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	st := fuzzResume("", "src1")
	if err := f.loop(&st); err != nil {
		t.Fatal(err)
	}
	one := f.evidence(st, "tls", "abc", "src1", "h2", 8, "h2", at)
	want := "run: std/tls\nproperties: 2 (std/tls client reads hostile servers (task #2) | std/tls server reads hellos as crypto/tls (task #1))\n"
	if !strings.Contains(one, want) {
		t.Errorf("evidence lacks %q:\n%s", want, one)
	}
	if st := fuzzResume(one, "src1"); len(st.props) != 2 {
		t.Errorf("resume kept %d properties, want 2: %v", len(st.props), st.props)
	}
	// passed, but with no -v names (an xo that ignores -v): refused
	out = "ok: 2 passed, 0 failed, 0 skipped\n"
	st = fuzzResume("", "src1")
	if err := f.loop(&st); err == nil || !strings.Contains(err.Error(), "named no test") {
		t.Errorf("a seed that ran no named test: err = %v, want refused", err)
	}
	// a module's own harness writes no run: line
	g := fuzzRun{hs: []harness{{"TestXFuzz", "XO_XFUZZ"}}, cases: 5000, batch: 5000, backends: "arm64"}
	if e := g.evidence(fuzzResume("", "s"), "x", "abc", "s", "h", 8, "h", at); strings.Contains(e, "run: ") {
		t.Errorf("own harness row has a run: line:\n%s", e)
	}
}

// TestXoTestSeedNamesItsTests pins task #2003's bug: sharedRun("testing") is ""
// because that module's harness is the whole file, so xoTestSeed passed no -v
// and every seed's row failed with "named no test it ran" (task #2061) even
// though xo runs the file's 64 tests. -v must be passed when there is no --run
// text, and no --run= empty argument may be passed either.
func TestXoTestSeedNamesItsTests(t *testing.T) {
	saveCLI, saveMod := xoCLI, fuzzModule
	defer func() { xoCLI, fuzzModule = saveCLI, saveMod }()
	fuzzModule = "testing"
	if got := sharedRun("testing"); got != "" {
		t.Fatalf("sharedRun(testing) = %q, want the empty text this test is about", got)
	}
	var got []string
	xoCLI = func() (string, error) { return "/bin/echo", nil }
	orig := execCommand
	defer func() { execCommand = orig }()
	execCommand = func(name string, args ...string) *exec.Cmd {
		got = append([]string{name}, args...)
		return exec.Command("/bin/echo")
	}
	if _, err := xoTestSeed(harness{sharedHarness, ""}, 339, 5000, "arm64"); err != nil {
		t.Fatalf("xoTestSeed: %v", err)
	}
	if !slices.Contains(got, "-v") {
		t.Errorf("xo test ran without -v, so the row cannot name its properties: %v", got)
	}
	for _, a := range got {
		if a == "--run=" {
			t.Errorf("xo test ran with an empty --run=: %v", got)
		}
	}
}

// TestGuardsOffRefused (task #2078): stdproven refuses to run with
// XO_TEST_GUARDS set, to any value, so no evidence passes a scaling guard
// that testing.growth did not time; unset, it runs.
func TestGuardsOffRefused(t *testing.T) {
	for _, v := range []string{"off", "", "on"} {
		env := map[string]string{"XO_TEST_GUARDS": v}
		err := guardsOffErr(func(k string) (string, bool) { x, ok := env[k]; return x, ok })
		if err == nil || !strings.Contains(err.Error(), "XO_TEST_GUARDS") {
			t.Errorf("XO_TEST_GUARDS=%q: got %v, want a refusal", v, err)
		}
	}
	if err := guardsOffErr(func(string) (string, bool) { return "", false }); err != nil {
		t.Errorf("unset: %v", err)
	}
}

// TestHostRunsHere (task #2176, ds-3 2026-12-14 6:40am: a stress run with
// -host "linux/arm64 host 2" under plain heavy.sh ran 64 tasks on the
// Mac): a -host label naming another OS or arch than the one stdproven
// runs on is refused, naming stdproven-offload.sh; the same system, no
// label, or a label with no OS/ARCH first word runs.
func TestHostRunsHere(t *testing.T) {
	for _, c := range []struct {
		args       []string
		goos, arch string
		refuse     bool
	}{
		{[]string{"-host", "linux/arm64 host 2", "-minutes", "5", "m"}, "darwin", "arm64", true},
		{[]string{"-host=linux/arm64 host 3", "m"}, "darwin", "arm64", true},
		{[]string{"--host", "linux/amd64", "m"}, "linux", "arm64", true},
		{[]string{"-host", "linux/arm64 host 2", "m"}, "linux", "arm64", false},
		{[]string{"-host", "linux/amd64", "m"}, "linux", "amd64", false},
		{[]string{"-host", "darwin/arm64 Mac Studio", "m"}, "darwin", "arm64", false},
		{[]string{"-host", "linux", "m"}, "linux", "arm64", false},
		{[]string{"m"}, "darwin", "arm64", false},
		{[]string{"-host", "the lab box", "m"}, "darwin", "arm64", false},
		{[]string{"m", "--", "-host", "linux/arm64"}, "darwin", "arm64", false},
	} {
		err := hostRunsHere("stress", c.args, c.goos, c.arch)
		if (err != nil) != c.refuse {
			t.Errorf("%v on %s/%s: err %v, want refused %v", c.args, c.goos, c.arch, err, c.refuse)
			continue
		}
		if err != nil && !strings.Contains(err.Error(), "stdproven-offload.sh WORKTREE NAME -- stress") {
			t.Errorf("%v: the refusal does not name stdproven-offload.sh: %v", c.args, err)
		}
	}
}

// canonHostLabel: perf and serverperf rows name the amd64 host as stdcov's
// perfHostWhy expects ("linux/amd64 host"), whether -host was left out or
// given as the bare system (task #2408).
func TestCanonHostLabel(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"linux/amd64", "linux/amd64 host"},
		{"linux/amd64 host", "linux/amd64 host"},
		{"linux/arm64 host 2", "linux/arm64 host 2"},
		{"linux/arm64", "linux/arm64"},
		{"darwin/arm64", "darwin/arm64"},
	} {
		if got := canonHostLabel(c.in); got != c.want {
			t.Errorf("canonHostLabel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
