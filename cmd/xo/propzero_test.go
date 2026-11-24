package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestPropertyGenZeroDraws checks task #848 on testdata/propzero: a
// testing.Gen body whose loop ends only on a nonzero draw fails, and
// shrinking it ends with the expect failure. A shrinking replay draws 0
// past its choices; before the fix such a candidate looped, recording
// each draw, until the test timed out or memory ran out.
func TestPropertyGenZeroDraws(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	dir := filepath.Join("testdata", "propzero")
	check := func(name string, code int, out string) {
		t.Helper()
		if code != 1 {
			t.Errorf("%s: exit %d, want 1\n%s", name, code, out)
		}
		for _, w := range []string{"property failed on case 1; shrunk in ", "expect failed: expect(n) < 5"} {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in\n%s", name, w, out)
			}
		}
		if strings.Contains(out, "timed out") || strings.Contains(out, "past its recording") {
			t.Errorf("%s: a replay ran away\n%s", name, out)
		}
	}
	code, out := xoTest(t, "--backend=go", "--timeout=10s", dir)
	check("go", code, out)
	for _, be := range nativeBackends(t) {
		code, out := xoTest(t, "--backend="+be, "--timeout=10s", dir)
		check(be, code, out)
	}
}
