package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestPropertyCorpus checks decision 0764 stage B on testdata/propcorpus:
// plain `xo test` replays each file of a property test's corpus directory
// (testdata/fuzz/NAME) as a case before its generated ones and names the
// file in a failure's report; files with more or fewer choices than the
// body draws, or a stored `want` line, replay; a file that is not
// `xo fuzz v1` fails the test. The same on the Go backend and every
// native one.
func TestPropertyCorpus(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	dir := filepath.Join("testdata", "propcorpus")
	wants := []string{
		"--- FAIL: corpus hit (main.xo:5:1, seed 1)\n    property failed on testdata/fuzz/corpus_hit/a1 with\n" +
			"    g = testing.Gen\n    (1 choices drawn)\n    fault: hit 777777 at main.xo:8:5\n",
		"--- FAIL: corpus bad-header (main.xo:21:1, seed 1)\n" +
			"    corpus file testdata/fuzz/corpus_bad_header/x: the first line is not `xo fuzz v1`\n",
		"FAIL: 1 passed, 2 failed, 0 skipped\n",
	}
	check := func(name string, code int, out string) {
		t.Helper()
		if code != 1 {
			t.Errorf("%s: exit %d, want 1\n%s", name, code, out)
		}
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in\n%s", name, w, out)
			}
		}
		if strings.Contains(out, "FAIL: corpus pass") {
			t.Errorf("%s: corpus pass failed\n%s", name, out)
		}
	}
	code, out := xoTest(t, "--backend=go", dir)
	check("go", code, out)
	for _, be := range nativeBackends(t) {
		code, out := xoTest(t, "--backend="+be, dir)
		check(be, code, out)
	}
}
