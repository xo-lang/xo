package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestFuzzCheckReusesParses (task #1567): `xo test` of a module with a
// contract fuzz target checks the program a second time with the
// generated tests (fuzz_check, decision 0250). That check takes the first
// one's parses: in a workspace (an xo.work, the module requiring a sibling)
// it parsed std's files from source again, 269 of 303 in an outside
// module's trace, 314 ms of an edit's xo test. The second check's parse
// note (XO_CACHE_STATS=1) counts what it parsed. Both checks also take
// std's declaration record (stdx): the second, with the overlay, neither
// used nor wrote it, and every edit's test declared std from source.
func TestFuzzCheckReusesParses(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs a test binary")
	}
	ws := t.TempDir()
	modtest.WriteFiles(t, ws, map[string]string{
		"xo.work":          "xo preview\nuse ./train\nuse ./engine\n",
		"engine/xo.mod":    "module example.com/engine\nedition preview\n",
		"engine/core/c.xo": "pub fn scale(n: Int) -> Int { n * 3 }\n",
		"train/xo.mod":     "module example.com/train\nedition preview\n",
		"train/t/t.xo": "use std/json\nuse example.com/engine/core\n\n" +
			"fn clamp(n: Int) -> Int\n  ensures result >= 0\n{\n  if n < 0 { 0 } else { n }\n}\n\n" +
			"pub fn run(n: Int) -> Str { json.encode_str(core.scale(clamp(n))) }\n",
		"train/t/t_test.xo": "test \"run\" {\n  expect(run(2)) == \"6\"\n}\n",
	})
	setenv(t, "XO_WORK", filepath.Join(ws, "xo.work"))
	setenv(t, "XO_NO_SERVE", "1")
	setenv(t, "XO_TEST_CACHE", "off")
	setenv(t, "XO_CACHE_STATS", "1")
	// std's declaration record whether or not std's test variant is built
	setenv(t, "XO_STD_EXPORT", "1")
	// the record lives in the backend cache: a private one, on, so the
	// first run writes it whatever the environment holds (scripts/gate.sh
	// exports XO_BACKEND_CACHE=off, which keeps the record from being
	// written or read: no stdx note at all on host 3's gate, 2026-12-06)
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", filepath.Join(t.TempDir(), "backend"))
	setenv(t, "XO_FE_CACHE", "")
	dir := filepath.Join(ws, "train", "t")
	note := regexp.MustCompile(`(?m)^cache parse (\d+)/(\d+) reused`)
	var r modRun
	// the third run: the second is the first with std's record, whose
	// parse list (another shape, parse_shape) the first run did not write
	for i := 0; i < 3; i++ {
		r = xo(t, "test", "--phase-times", dir).want(0)
	}
	m := note.FindAllStringSubmatch(r.err, -1)
	if len(m) < 2 {
		t.Fatalf("want two checks' parse notes (the contract fuzz check), got %d:\n%s", len(m), r.err)
	}
	// both checks declare std from its record, which the first run wrote
	sx := regexp.MustCompile(`(?m)^cache stdx ((?:record|no |header).*)$`).FindAllStringSubmatch(r.err, -1)
	if len(sx) < 2 {
		t.Errorf("want both checks' std record notes, got %d:\n%s", len(sx), r.err)
	}
	for _, x := range sx {
		if !strings.HasPrefix(x[1], "record loaded") {
			t.Errorf("a check of the second run did not load std's record (cache stdx %s):\n%s", x[1], r.err)
		}
	}
	if !regexp.MustCompile(`(?m)^cache stdx used`).MatchString(r.err) {
		t.Errorf("the build did not use std's record (want cache stdx used):\n%s", r.err)
	}
	for i, x := range m {
		h, _ := strconv.Atoi(x[1])
		a, _ := strconv.Atoi(x[2])
		if a-h > 8 {
			t.Errorf("check %d of the third run parsed %d files from source:\n%s", i+1, a-h, r.err)
		}
	}
	hits, _ := strconv.Atoi(m[1][1])
	all, _ := strconv.Atoi(m[1][2])
	if all-hits > 8 {
		t.Errorf("the contract fuzz check parsed %d files from source (want the generated tests' few: the first check's parses carried):\n%s", all-hits, r.err)
	}
}
