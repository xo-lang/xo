package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestCloneFile: clone_file on the real file system (task #2225). Where
// the temporary directory's file system clones (APFS on macOS; btrfs, xfs
// or bcachefs on Linux) the clone has the source's bytes and mode and is
// its own file; elsewhere (ext4, tmpfs) the error says the file system
// cannot clone, and nothing is left at the destination. An existing
// destination is Exists, a missing source NotFound, a directory IsDir,
// on every file system, and none of them leaves a file behind.
func TestCloneFile(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	t.Setenv("XO_CLONE_DIR", t.TempDir())
	var out, errb bytes.Buffer
	if code := run(t, []string{"run", "testdata/clone_file"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	got := out.String()
	rest := "exists: true\nmissing: true\ndir: true\ndst2 or dst3 made: false\n"
	cloned := "clone: true true\nindependent: true\n" + rest
	if got == cloned {
		return
	}
	first, after, _ := strings.Cut(got, "\n")
	if strings.HasPrefix(first, "clone: dst: clone_file: cannot clone here (") && strings.Contains(first, "fs.copy copies") && after == rest {
		t.Logf("this file system cannot clone: %s", first)
		return
	}
	t.Errorf("got:\n%swant a clone:\n%sor the cannot-clone error, then:\n%s", got, cloned, rest)
}
