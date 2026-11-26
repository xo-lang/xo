package main

import (
	"bytes"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestOpenDirectReads: open_direct succeeds on this system and an
// unaligned range read through it is the file's bytes (decision 0771,
// task #977): macOS's F_NOCACHE and Linux's O_DIRECT, the second of which
// refuses any read that is not block aligned, so the range can only
// arrive through read_ranges' aligned span. The golden use_c_read_ranges
// cannot show this: it falls back to fs.open where a direct open is
// refused. A Linux directory whose file system has no O_DIRECT (tmpfs,
// some overlay mounts) skips, with the system's message.
func TestOpenDirectReads(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skipf("open_direct is an error on %s for now", runtime.GOOS)
	}
	var out, errb bytes.Buffer
	code := run(t, []string{"run", "testdata/open_direct_read"}, &out, &errb)
	got := strings.TrimSpace(out.String())
	if strings.HasPrefix(got, "refused: ") {
		if runtime.GOOS == "linux" && strings.Contains(got, "invalid argument") {
			t.Skipf("this directory's file system has no O_DIRECT: %s", got)
		}
		t.Fatalf("open_direct was refused: %s", got)
	}
	m := regexp.MustCompile(`^direct ok (\d+) want (\d+) aligned (\d+) want (\d+)$`).FindStringSubmatch(got)
	if code != 0 || m == nil || m[1] != m[2] || m[3] != m[4] {
		t.Errorf("exit %d, want the file's bytes through a direct open:\n%s%s", code, out.String(), errb.String())
	}
}
