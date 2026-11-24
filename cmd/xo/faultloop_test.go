package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A program with tasks (a scope and a spawn make the build a concurrent
// one) that ends in a fault.
const faultLoopProg = `fn main(os: Os) {
  var total = 0
  scope s {
    let t = s.spawn(fn() -> Int { 2 })
    total += t.await
  }
  let xs: List[Int] = []
  os.stdio.println("${xs[total + 1]}")
}
`

// TestFaultExitsWithTracebackOff (task #738 follow-up): a native program
// with tasks that ends in a fault exits with status 70 and one fault line
// when XO_TRACEBACK=0. With 2026-11-23's crash bundles it printed the
// fault line without end and never exited: fault.xo's exit wrote the
// bundle with the context still marked as unwinding (only the traceback
// printer cleared the marks), so the bundle's code handed the fault back
// to exit at its first check after a call. Built before the fix, the
// program wrote 13,388 fault lines in 10 seconds.
func TestFaultExitsWithTracebackOff(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("native crash bundles are written on Linux and macOS")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	t.Parallel()
	dir := writeFiles(t, map[string]string{"p/main.xo": faultLoopProg})
	exe := filepath.Join(dir, "p.bin")
	xo(t, "build", "-o", exe, filepath.Join(dir, "p")).want(0)
	for _, env := range [][]string{{"XO_TRACEBACK=0"}, {"XO_TRACEBACK=0", "XO_CRASH_DIR=off"}, {"XO_TRACEBACK=1"}} {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, exe)
		cmd.Env = append(append(os.Environ(), "XO_CRASH_DIR="+t.TempDir()), env...)
		var errb bytes.Buffer
		cmd.Stderr = &errb
		err := cmd.Run()
		timedOut := ctx.Err() != nil
		cancel()
		ee, _ := err.(*exec.ExitError)
		if timedOut || ee == nil || ee.ExitCode() != 70 {
			t.Fatalf("%v: want exit 70, got %v (timed out: %v); %d fault lines", env, err, timedOut, strings.Count(errb.String(), "fault: "))
		}
		if n := strings.Count(errb.String(), "fault: index 3 out of range for List of length 0"); n != 1 {
			t.Errorf("%v: the fault line %d times:\n%.400s", env, n, errb.String())
		}
	}
}
