package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestPropertyGen checks decision 0764 on testdata/propgen: a property
// test's parameter of type testing.Gen draws its input in the body, the
// draws shrink like generated values (to the shortlex smallest failing
// choices), and the report counts the choices drawn, for an expect
// failure and a fault alike, on the Go backend and every native one.
// Gen's draws stay in their ranges, and g.value[T]() generates a T (on
// the Go backend, a root of decision 0542's walk).
func TestPropertyGen(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	dir := filepath.Join("testdata", "propgen")
	wants := []string{
		"--- FAIL: gen expect (main.xo:4:1, seed 1)\n    property failed on case 6; shrunk in 7 steps to\n" +
			"    g = testing.Gen\n    (2 choices drawn)\n" +
			"    expect failed: expect(n * 1000 + xs.len()) < 500003 at main.xo:7:3\n" +
			"          left:  501000\n",
		"--- FAIL: gen fault (main.xo:11:1, seed 1)\n    property failed on case 6; shrunk in 3 steps to\n" +
			"    g = testing.Gen\n    (1 choices drawn)\n    fault: big 51 at main.xo:14:5\n",
		// a choice of 2^63 or more (int_in over every Int) shrinks as a
		// uint64: the native harness dropped it and did not shrink
		"--- FAIL: gen wide choice (main.xo:36:1, seed 1)\n    property failed on case 6; shrunk in 35 steps to\n" +
			"    g = testing.Gen\n    (2 choices drawn)\n    fault: a 0 b 5 at main.xo:40:5\n",
		"FAIL: 1 passed, 3 failed, 0 skipped\n",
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
		if strings.Contains(out, "FAIL: gen draws stay in range") {
			t.Errorf("%s: the range test failed\n%s", name, out)
		}
	}
	code, out := xoTest(t, "--backend=go", dir)
	check("go", code, out)
	for _, be := range nativeBackends(t) {
		code, out := xoTest(t, "--backend="+be, dir)
		check(be, code, out)
	}
}
