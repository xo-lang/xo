package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPropertyFuzzServedBinaries: `xo test -v --fuzz` says how many
// binaries served the cases, and a case that dials keeps its binary (task
// #2149). Every dial leaves its 300 ms dual stack fallback timer queued
// though disarmed, and the test world counted it as outliving the test, so
// each dialing case ended its binary and the next started a new process:
// std/http's hostile server row lost peer_listen's port that way, every
// case, and ran the Mac out of ephemeral ports (task #2144) with nothing
// saying so.
func TestPropertyFuzzServedBinaries(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	be := nativeBackends(t)[0]
	dir := filepath.Join(t.TempDir(), "propserved")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "propserved"))); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"clean", "dial"} {
		code, out := xoTest(t, "--backend="+be, "-v", "--real", "--fuzz=served "+name, "--cases=20", dir)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, code, out)
		}
		line := ""
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "fuzz: 20 cases in ") {
				line = l
			}
		}
		if !strings.HasSuffix(line, ", 1 served binary") {
			t.Errorf("%s: fuzz line %q, want 1 served binary, in\n%s", name, line, out)
		}
	}
}
