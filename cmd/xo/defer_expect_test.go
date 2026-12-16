package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestFailedExpectRunsDefers (task #2339): a failed expect ends the test
// like a fault, so the test's defer blocks run (core 3 defer: on errors,
// faults and cancellation). Before, expect called testworld.fail, which
// wrote XO-TEST-FAIL and exited the process at once, skipping the defers;
// fault() unwound and ran them. The deferred log record is the evidence on
// each backend (the harness prints a failed test's logs).
func TestFailedExpectRunsDefers(t *testing.T) {
	if testing.Short() {
		t.Skip("builds test binaries")
	}
	src := `use std/log

test "expect failure runs its defer" {
  defer { log.info("defer ran on expect") }
  expect(1) == 2
}

test "fault runs its defer" {
  defer { log.info("defer ran on fault") }
  fault("boom")
}
`
	dir := t.TempDir()
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod":        "module example.com/lpdefer\nedition preview\n",
		"defer_test.xo": src,
	})
	backends := []string{"arm64", "llvm"}
	runner := ""
	if _, err := exec.LookPath("node"); err == nil {
		if root, err := xotool.Root(); err == nil {
			p := filepath.Join(root, "compiler", "wasm", "run.mjs")
			if _, err := os.Stat(p); err == nil {
				runner = p
				backends = append(backends, "wasm")
			}
		}
	}
	for _, be := range backends {
		t.Run(be, func(t *testing.T) {
			if be == "wasm" {
				setenv(t, "XO_TEST_EXEC", "node --no-warnings "+runner)
			}
			r := xo(t, "test", "--count=1", "--backend="+be, dir)
			out := r.out + r.err
			if r.code != 1 {
				t.Fatalf("xo test --backend=%s: exit %d, want 1\n%s", be, r.code, out)
			}
			for _, want := range []string{"expect failed: expect(1) == 2", "fault: boom", "defer ran on expect", "defer ran on fault"} {
				if !strings.Contains(out, want) {
					t.Errorf("xo test --backend=%s output lacks %q:\n%s", be, want, out)
				}
			}
		})
	}
}
