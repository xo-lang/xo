package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestStdStoreBuilds builds std's store from scratch (xo dev stdcache,
// one variant) in a private cache: the full check of every std body,
// which a whole-program build does lazily. Not skipped under -short, so
// the hourly check sees a std edit that only the store rejects
// (2026-10-29: std/native/http.xo's moved value hid every separately
// compiled build for hours behind a silent whole-program fallback).
func TestStdStoreBuilds(t *testing.T) {
	t.Parallel()
	// not in -short (owner 2026-11-22, xw decision #313, task #749): 78 s
	// of CPU, over half of this package's 147 in -short on a 12 core host
	// (it builds std's store several times); main's tier runs the package
	// in full (scripts/lead/ctier.sh, the arm64 step), and the gate's
	// stdobj step builds the store for a push that changes std (`xo dev
	// stdobj`, gotchas/std-store-build-use-c-module.md)
	if testing.Short() {
		t.Skip("std's store builds run in main's tier (the arm64 step), not in -short")
	}
	if !native() {
		t.Skip("the host is not arm64")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdstore-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	// the paths on standard output; the build's lines (and a failure's
	// diagnostic) on standard error
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("std's store does not build: %v\n%s", err, stderr.String())
	}
	lines := strings.Fields(string(out))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", out)
	}
	for _, p := range lines {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}
