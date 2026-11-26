//go:build unix

package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// TestReadRangesKeepsBounce: read_ranges on an unaligned range of a
// direct file does not fault its bounce pages in again every call (task
// #982, decision 0771). Each call used to map a fresh bounce buffer and
// unmap it, so every page read was a zero-fill fault: a program of
// thousands of small batches (xo-ai's expert reads) spent 7 to 8% more
// time in reads than a C shim that reused its buffer, with 2,519,477 page
// reclaims against the shim's 10,520 for 41.6 GB read. The program reads
// 2,000,001 bytes a call; 200 more calls must cost under 8 faults a call
// (before the fix: one a page, 123 a call with 16 KiB pages and 489 with
// 4 KiB ones). A directory with no direct open skips.
func TestReadRangesKeepsBounce(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	bin := filepath.Join(t.TempDir(), "bounce")
	var out, errb bytes.Buffer
	if code := run(t, []string{"build", "-o", bin, "testdata/read_ranges_bounce"}, &out, &errb); code != 0 {
		t.Fatalf("xo build: exit %d\n%s%s", code, out.String(), errb.String())
	}
	faults := func(calls string) int64 {
		cmd := exec.Command(bin, calls)
		cmd.Dir = t.TempDir()
		b, err := cmd.CombinedOutput()
		got := strings.TrimSpace(string(b))
		if strings.HasPrefix(got, "refused: ") {
			t.Skipf("no direct open here: %s", got)
		}
		m := regexp.MustCompile(`^calls ` + calls + ` sum (\d+) want (\d+)$`).FindStringSubmatch(got)
		if err != nil || m == nil || m[1] != m[2] {
			t.Fatalf("%s calls: %v, want the file's bytes:\n%s", calls, err, got)
		}
		ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
		if !ok {
			t.Skip("no resource usage of the child on this system")
		}
		return int64(ru.Minflt)
	}
	few, many := faults("10"), faults("210")
	if d := many - few; d > 200*8 {
		t.Errorf("200 more read_ranges calls cost %d page faults (%d a call; 10 calls %d, 210 calls %d): the bounce buffer is mapped anew each call, want it kept", d, d/200, few, many)
	}
}
