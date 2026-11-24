package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestTestMutexOverflowPoisons runs the test_mutex_overflow golden with the
// host's default backend (task #869, b52): on x86-64 an integer overflow in a
// Mutex.with closure that makes no call left the mutex held under xo test
// (XO-F004 on the next use, also after reset) where it must be poisoned
// (XO-F010, core 5.4). TestGoldenXoTest runs the golden on LLVM and arm64.
func TestTestMutexOverflowPoisons(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test program")
	}
	t.Parallel()
	dir := filepath.Join("..", "..", "internal", "llvm", "testdata", "testgolden", "test_mutex_overflow")
	r := xo(t, "test", dir)
	if r.code != 0 || !strings.Contains(r.out, "ok: 1 passed, 0 failed, 0 skipped") {
		t.Fatalf("exit %d\n%s\n%s", r.code, r.out, r.err)
	}
}
