package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPropertyRef checks decision 0764 item 8 on testdata/propref:
// `xo test --fuzz --ref` builds the test's reference program
// (internal/goref/hibits, named by testing.reference), sends it each
// batch's testing.Gen.expect calls, and fails the case it answers
// otherwise: shrunk with the reference asked on each step (to 00 ff: no
// shrink pass drops a byte and shortens the length at once), saved with Go's answer as a `want` line, which a plain `xo test`
// then compares with Xo's answer. The same on the Go backend and every
// native one.
func TestPropertyRef(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	sum := sha256.Sum256([]byte("2,0,255"))
	rel := "testdata/fuzz/ref_hibits/" + hex.EncodeToString(sum[:])[:16]
	// (the Go backend, the first of these until decision 0746 removed it, is gone)
	for _, be := range nativeBackends(t) {
		dir := filepath.Join(t.TempDir(), "propref")
		if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "propref"))); err != nil {
			t.Fatal(err)
		}
		// without --ref the expects are not checked
		if code, out := xoTest(t, "--backend="+be, "--fuzz", "--cases=3000", dir); code != 0 {
			t.Errorf("%s: no --ref: exit %d, want 0\n%s", be, code, out)
		}
		code, out := xoTest(t, "--backend="+be, "--fuzz", "--ref", "--cases=3000", dir)
		if code != 1 {
			t.Errorf("%s: exit %d, want 1\n%s", be, code, out)
		}
		for _, w := range []string{
			"--- FAIL: ref hibits (main.xo:15:1, seed 1)\n    property failed on case ",
			"    g = testing.Gen\n    (3 choices drawn)\n    expect hibits 00ff: Xo answered \"0\", Go answered \"1\"\n",
			"    saved to " + rel + ": plain `xo test` replays it\n",
		} {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in\n%s", be, w, out)
			}
		}
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || string(b) != "xo fuzz v1\n2,0,255\nwant hibits 00ff 1\n" {
			t.Errorf("%s: %s: %q, %v", be, rel, b, err)
		}
		code, out = xoTest(t, "--backend="+be, dir)
		if w := "property failed on " + rel + " with\n    g = testing.Gen\n    (3 choices drawn)\n    expect hibits 00ff: Xo answered \"0\", the corpus file stores \"1\"\n"; code != 1 || !strings.Contains(out, w) {
			t.Errorf("%s: plain run: exit %d, no %q in\n%s", be, code, w, out)
		}
	}
}
