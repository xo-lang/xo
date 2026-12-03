package testtmp

import (
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestRunTimed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sleep")
	}
	t.Setenv("XO_TEST_PROG_TIMEOUT", "300ms")
	if d := ProgTimeout(); d != 300*time.Millisecond {
		t.Fatalf("ProgTimeout = %v, want 300ms", d)
	}
	start := time.Now()
	timedOut, err := RunTimed(Guard(exec.Command("sleep", "30")))
	if !timedOut || err == nil {
		t.Fatalf("sleep 30: timedOut %v, err %v; want a stopped program", timedOut, err)
	}
	if el := time.Since(start); el > 15*time.Second {
		t.Fatalf("stopping took %v", el)
	}
	timedOut, err = RunTimed(Guard(exec.Command("true")))
	if timedOut || err != nil {
		t.Fatalf("true: timedOut %v, err %v", timedOut, err)
	}
	t.Setenv("XO_TEST_PROG_TIMEOUT", "bogus")
	if d := ProgTimeout(); d != DefaultProgTimeout {
		t.Fatalf("ProgTimeout with a bad value = %v, want %v", d, DefaultProgTimeout)
	}
}

// TestBuildRunTimeout: a command that builds and then runs its program
// gets ProgTimeout plus a build allowance, not ProgTimeout alone (task
// #1221: xo test goldens stopped at 2 minutes inside a cold LLVM build on
// a loaded host), and RunTimedFor stops a command at the limit it is given.
func TestBuildRunTimeout(t *testing.T) {
	t.Setenv("XO_TEST_PROG_TIMEOUT", "")
	t.Setenv("XO_TEST_BUILD_ALLOWANCE", "")
	if d := BuildRunTimeout(); d != DefaultProgTimeout+DefaultBuildAllowance {
		t.Fatalf("BuildRunTimeout = %v, want %v", d, DefaultProgTimeout+DefaultBuildAllowance)
	}
	if BuildRunTimeout() <= ProgTimeout() {
		t.Fatalf("BuildRunTimeout %v is not past ProgTimeout %v", BuildRunTimeout(), ProgTimeout())
	}
	t.Setenv("XO_TEST_PROG_TIMEOUT", "1m")
	t.Setenv("XO_TEST_BUILD_ALLOWANCE", "30s")
	if d := BuildRunTimeout(); d != 90*time.Second {
		t.Fatalf("BuildRunTimeout = %v, want 1m30s", d)
	}
	t.Setenv("XO_TEST_BUILD_ALLOWANCE", "bogus")
	if d := BuildRunTimeout(); d != time.Minute+DefaultBuildAllowance {
		t.Fatalf("BuildRunTimeout with a bad allowance = %v, want %v", d, time.Minute+DefaultBuildAllowance)
	}
	if runtime.GOOS == "windows" {
		return
	}
	start := time.Now()
	timedOut, err := RunTimedFor(Guard(exec.Command("sleep", "30")), 300*time.Millisecond)
	if !timedOut || err == nil {
		t.Fatalf("sleep 30: timedOut %v, err %v; want a stopped program", timedOut, err)
	}
	if el := time.Since(start); el > 15*time.Second {
		t.Fatalf("stopping took %v", el)
	}
	timedOut, err = RunTimedFor(Guard(exec.Command("sleep", "1")), 30*time.Second)
	if timedOut || err != nil {
		t.Fatalf("sleep 1 under 30s: timedOut %v, err %v", timedOut, err)
	}
}
