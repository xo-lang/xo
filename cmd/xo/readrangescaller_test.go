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
// with the caller reading, it does about one range's work in the
// two-range call, as much as in the one-range call; asleep in the join,
// none. The test counts that work, the calling thread's own processor
// time summed over three rounds of each, and wants the two-range call's
// at least 0.35 of the one-range call's (task #1599: it compared wall
// times, two within 1.6 times of one, and failed a gate on a loaded host,
// where a helper can wait for a processor). One processor cannot show it
// and skips.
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
	m := regexp.MustCompile(`^one (\d+) two (\d+) cpu1 (-?\d+) cpu2 (-?\d+)$`).FindStringSubmatch(got)
	if err != nil || m == nil {
		t.Fatalf("%v, want the times:\n%s", err, got)
	}
	one, _ := strconv.Atoi(m[1])
	two, _ := strconv.Atoi(m[2])
	cpu1, _ := strconv.Atoi(m[3])
	cpu2, _ := strconv.Atoi(m[4])
	if cpu1 < 0 || cpu2 < 0 {
		t.Skipf("no thread processor clock: %s", got)
	}
	if cpu1 < 20000 {
		t.Skipf("the calling thread read one range of %d MiB in %d us of processor time: too little to compare", n>>20, cpu1)
	}
	if float64(cpu2) < 0.35*float64(cpu1) {
		t.Errorf("the calling thread did %d us of work in the two-range calls and %d us in the one-range calls (%.2f): it is not reading with its helper", cpu2, cpu1, float64(cpu2)/float64(cpu1))
	}
	t.Logf("calling thread %d us of work for one range, %d us for two (%.2f); wall %d us and %d us", cpu1, cpu2, float64(cpu2)/float64(cpu1), one, two)
}
