//go:build unix

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestReadRangesCallerReads: the thread that calls read_ranges reads with
// its helpers (task #982, decision 0771). It used to start width - 1
// helpers and sleep in their join, so a batch of N ranges had N - 1
// readers and, where a batch was small (xo-ai's Maya-XS runs: 4 or 5
// ranges, under a millisecond of work), no byte was read until a thread
// had started: 12 to 19% more time in reads than a C shim whose caller is
// one of its workers, and the GPU's own time a run up by a quarter. The
// program reads one range, then two in one call, of /dev/urandom (the
// kernel's generator: processor work that two threads do at once, no
// disk; a sparse file's zeros were too fast to tell, 3 ms for 128 MiB):
// with the caller reading, two take about as long as one; with it asleep,
// the one helper read both, twice as long. The test allows 1.6 times, the
// best of three rounds each. One processor cannot show it and skips.
func TestReadRangesCallerReads(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	if runtime.NumCPU() < 2 {
		t.Skip("one processor: two ranges cannot be read at once")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "caller")
	var out, errb bytes.Buffer
	if code := run(t, []string{"build", "-o", bin, "testdata/read_ranges_caller"}, &out, &errb); code != 0 {
		t.Fatalf("xo build: exit %d\n%s%s", code, out.String(), errb.String())
	}
	const n = 64 << 20
	if _, err := os.Stat("/dev/urandom"); err != nil {
		t.Skipf("no /dev/urandom: %v", err)
	}
	b, err := exec.Command(bin, "/dev/urandom", strconv.Itoa(n), "3").CombinedOutput()
	got := strings.TrimSpace(string(b))
	m := regexp.MustCompile(`^one (\d+) two (\d+)$`).FindStringSubmatch(got)
	if err != nil || m == nil {
		t.Fatalf("%v, want the two times:\n%s", err, got)
	}
	one, _ := strconv.Atoi(m[1])
	two, _ := strconv.Atoi(m[2])
	if one < 20000 {
		t.Skipf("one range of %d MiB took %d us: too short to compare", n>>20, one)
	}
	if float64(two) > 1.6*float64(one) {
		t.Errorf("two ranges in one call took %d us and one took %d us (%.2f times): the calling thread is not reading with its helper", two, one, float64(two)/float64(one))
	}
	t.Logf("one range %d us, two ranges %d us (%.2f times)", one, two, float64(two)/float64(one))
}
