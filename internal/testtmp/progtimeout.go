package testtmp

import (
	"os"
	"os/exec"
	"sync/atomic"
	"time"
)

// DefaultProgTimeout is how long RunTimed lets a test program run.
const DefaultProgTimeout = 2 * time.Minute

// ProgTimeout is how long a golden or test program may run before
// RunTimed stops it: XO_TEST_PROG_TIMEOUT (a Go duration, such as 5m), else
// DefaultProgTimeout. A hung program then fails its own test with its
// name instead of holding the package to go test's -timeout (net_close_flush
// held tier 48's LLVM step about 40 minutes, 2026-11-04).
func ProgTimeout() time.Duration {
	if v := os.Getenv("XO_TEST_PROG_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return DefaultProgTimeout
}

// DefaultBuildAllowance is the time BuildRunTimeout adds to ProgTimeout
// for a command that builds its program before running it.
const DefaultBuildAllowance = 6 * time.Minute

// BuildRunTimeout is how long a command that builds a program and then
// runs it (`xo test`) may take: ProgTimeout plus XO_TEST_BUILD_ALLOWANCE (a
// Go duration), else DefaultBuildAllowance. ProgTimeout alone counted the
// cold LLVM build too: on a loaded shared host four xo test goldens that
// build in about 40 s idle were stopped at 2 minutes with no output (task
// #1221, gotchas/xo-test-golden-limit-counts-build.md).
func BuildRunTimeout() time.Duration {
	a := DefaultBuildAllowance
	if v := os.Getenv("XO_TEST_BUILD_ALLOWANCE"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= 0 {
			a = d
		}
	}
	return ProgTimeout() + a
}

// RunTimed runs cmd as cmd.Run does, stopping it after ProgTimeout: the
// program (and, behind Guard's lifeline wrapper, its whole process group)
// gets SIGKILL, and timedOut is true.
func RunTimed(cmd *exec.Cmd) (timedOut bool, err error) {
	return RunTimedFor(cmd, ProgTimeout())
}

// RunTimedFor is RunTimed with the limit d.
func RunTimedFor(cmd *exec.Cmd, d time.Duration) (timedOut bool, err error) {
	if cmd.WaitDelay == 0 {
		// a child it started that keeps stdout open does not hold Wait
		cmd.WaitDelay = 10 * time.Second
	}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	var fired atomic.Bool
	p := cmd.Process
	t := time.AfterFunc(d, func() {
		fired.Store(true)
		killTree(p)
	})
	err = cmd.Wait()
	t.Stop()
	return fired.Load(), err
}
