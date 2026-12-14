package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestWriteRangesTestWorld: write_ranges, start_write_ranges and
// clone_file in a test world (task #2225). A test's fs is a MemFs, which
// the three reach as read_ranges does (compiler/ssa testmode.xo
// mem_free_call): windows land in the MemFs file at their offsets, a
// started write's error comes at its join, and clone_file copies the
// MemFs file, an existing destination being Exists. Without the
// mem_free_call entries the three would write the real file system from
// inside a test.
func TestWriteRangesTestWorld(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a module's tests")
	}
	var out, errb bytes.Buffer
	code := run(t, []string{"test", "testdata/write_ranges_testworld"}, &out, &errb)
	if code != 0 || !strings.Contains(out.String(), "ok: 3 passed") {
		t.Errorf("want the three tests to pass, exit %d:\n%s%s", code, out.String(), errb.String())
	}
}
