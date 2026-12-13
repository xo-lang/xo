package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestTestTimeoutCPU: xo test's --timeout is CPU time (task #2153, ds-1's
// #2131 proposal): a test that waits past the limit in real time while
// using no CPU passes (a starved test on a loaded host is not killed; it
// was killed at the limit of real time before), a test that burns more
// than the limit of CPU fails and says CPU time, a run's CPU counts from
// its own start in a batched process, and a test that only waits is
// ended at the wall cap (10 times the limit). The tests use the real
// clock (uses clock, --real): on a test's virtual clock a sleep returns at
// once and a loop on it never ends.
func TestTestTimeoutCPU(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	src := t.TempDir()
	burn := func(name, d string) string {
		return "test \"" + name + "\" uses clock {\n  let start = os.clock.now()\n  var n = 0\n  while os.clock.since(start) < " + d + " {\n    n += 1\n  }\n  expect(n > 0) == true\n}\n"
	}
	for name, body := range map[string]string{
		"main.xo": "fn main(os: Os) {\n}\n",
		"main_test.xo": "test \"waits past the limit\" uses clock {\n  os.clock.sleep(3s)\n  expect(1) == 1\n}\n" +
			"test \"waits forever\" uses clock {\n  os.clock.sleep(15s)\n  expect(1) == 1\n}\n" +
			burn("burns forever", "60s") + burn("burns a little a", "600ms") + burn("burns a little b", "600ms"),
	} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	xoTest := func(runPat string) (int, string, time.Duration) {
		var out, errOut bytes.Buffer
		t0 := time.Now()
		code := run(t, []string{"test", "--real", "--timeout=1s", "--run=" + runPat, src}, &out, &errOut)
		return code, out.String() + errOut.String(), time.Since(t0)
	}
	if code, got, _ := xoTest("waits past"); code != 0 {
		t.Errorf("a test that waits 3 s with a 1 s limit of CPU time failed: exit %d\n%s", code, got)
	}
	if code, got, _ := xoTest("burns a little"); code != 0 || !strings.Contains(got, "2 passed") {
		t.Errorf("two tests of 0.6 s of CPU each, in one process with a 1 s limit, did not both pass (each run's CPU counts from its start): exit %d\n%s", code, got)
	}
	code, got, took := xoTest("burns forever")
	if code == 0 || !strings.Contains(got, "the test did not finish within 1s of CPU time") {
		t.Errorf("a test burning CPU was not ended at 1 s of CPU time: exit %d\n%s", code, got)
	}
	if took > 9*time.Second {
		t.Errorf("the CPU burning test took %v to end, past the wall cap: was it judged by CPU?", took)
	}
	code, got, took = xoTest("waits forever")
	if code == 0 || !strings.Contains(got, "the test did not finish within 10s of real time (10 times the 1s limit)") {
		t.Errorf("a test that only waits was not ended at the wall cap: exit %d\n%s", code, got)
	}
	if took < 10*time.Second {
		t.Errorf("the waiting test ended after %v, before the 10 s wall cap", took)
	}
}
