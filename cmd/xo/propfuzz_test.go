package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPropertyFuzz checks decision 0764 stage C on testdata/propfuzz:
// `xo test --fuzz=PATTERN --cases=N` runs only the property tests the
// pattern matches, shrinks the first failure and saves its choices as
// testdata/fuzz/NAME/<16 hex digits of their sha256>, which a plain
// `xo test` then replays first. The same on the Go backend and every
// native one.
func TestPropertyFuzz(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	sum := sha256.Sum256([]byte("50000"))
	rel := "testdata/fuzz/fuzz_big/" + hex.EncodeToString(sum[:])[:16]
	// (the Go backend, the first of these until decision 0746 removed it, is gone)
	for _, be := range nativeBackends(t) {
		dir := filepath.Join(t.TempDir(), "propfuzz")
		if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "propfuzz"))); err != nil {
			t.Fatal(err)
		}
		code, out := xoTest(t, "--backend="+be, "--fuzz=big", "--cases=100000", dir)
		if code != 1 {
			t.Errorf("%s: exit %d, want 1\n%s", be, code, out)
		}
		for _, w := range []string{"--- FAIL: fuzz big (main.xo:3:1, seed 1)\n    property failed on case ", "    g = testing.Gen\n    (1 choices drawn)\n    fault: big 50000 at main.xo:6:5\n", // a traceback follows the fault
			"    saved to " + rel + ": plain `xo test` replays it\n", "FAIL: 0 passed, 1 failed, 0 skipped\n"} {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in\n%s", be, w, out)
			}
		}
		if strings.Contains(out, "fuzz other") || strings.Contains(out, "FAIL: plain") {
			t.Errorf("%s: --fuzz=big ran another test\n%s", be, out)
		}
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || string(b) != "xo fuzz v1\n50000\n" {
			t.Errorf("%s: %s: %q, %v", be, rel, b, err)
		}
		code, out = xoTest(t, "--backend="+be, "--run=big", dir)
		if w := "property failed on " + rel + " with\n"; code != 1 || !strings.Contains(out, w) {
			t.Errorf("%s: plain run: exit %d, no %q in\n%s", be, code, w, out)
		}
	}
}
