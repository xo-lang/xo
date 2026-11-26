package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestReadRangesTestWorld: read_ranges, start_ranges and open_direct in a
// test world (decision 0771, tasks #977 and #980). A test's fs is a
// MemFs, which the three reach as a file method does (compiler/ssa
// testmode.xo mem_free_call): a range of a MemFs file lands in the
// window, a started read's error comes at its join, and open_direct
// opens the MemFs file. Before #977's fix open_direct opened the path on
// the real file system from inside a test world, and read_ranges
// answered "bad file descriptor"; until #980 both were an error naming
// the limit.
func TestReadRangesTestWorld(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a module's tests")
	}
	var out, errb bytes.Buffer
	code := run(t, []string{"test", "testdata/read_ranges_testworld"}, &out, &errb)
	if code != 0 || !strings.Contains(out.String(), "ok: 3 passed") {
		t.Errorf("want the three tests to pass, exit %d:\n%s%s", code, out.String(), errb.String())
	}
}
