package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestReadRangesTestWorld: read_ranges, start_ranges and open_direct in a
// test world (decision 0771, task #977). A test's fs is a MemFs, which
// these calls do not read yet: each answers with an error naming the
// limit. Before the fix this test came with, open_direct opened the path
// on the real file system from inside a test world, and read_ranges
// answered "bad file descriptor".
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
