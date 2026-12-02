//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// procPeakRSS is a finished process's peak resident set in bytes, as
// wait4's ru_maxrss reports it. On Linux that is not the child's own:
// os/exec starts a child with vfork and a shared address space, and exec
// saves the old (the test process's) high water mark into the child's
// maxrss, so a large go test process is a floor under every child's
// (#1150: 367 MB for TestGunzipPeakMemory's 256 MB and for every
// TestCheckWorkspaceSizeMemory command). The memory tests use
// peakRSSCommand, which measures the child alone.
func procPeakRSS(ps *os.ProcessState) int64 {
	rss := ps.SysUsage().(*syscall.Rusage).Maxrss
	if runtime.GOOS != "darwin" {
		rss *= 1024 // kilobytes on Linux
	}
	return rss
}

const hasProcPeakRSS = true

// The peak RSS wrapper's settings (runPeakRSSWrapper).
const (
	peakRSSOutEnv = "XO_TEST_PEAKRSS_OUT"
	peakRSSFDsEnv = "XO_TEST_PEAKRSS_FDS"
)

// peakRSSCommand prepares cmd (not yet started) and answers a function
// that gives its peak resident set in bytes once it has run. On Linux
// cmd runs under this test binary as a small wrapper (runPeakRSSWrapper),
// started fresh by exec, whose own high water mark (a few MB) is the
// only floor under the one it reports for cmd's program; elsewhere it
// is cmd's ru_maxrss (macOS starts a child in a new address space).
func peakRSSCommand(t testing.TB, cmd *exec.Cmd) func() int64 {
	t.Helper()
	if runtime.GOOS != "linux" {
		return func() int64 { return procPeakRSS(cmd.ProcessState) }
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("peak RSS wrapper: %v", err)
	}
	out := filepath.Join(t.TempDir(), "peakrss")
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	cmd.Env = append(cmd.Env, peakRSSOutEnv+"="+out, peakRSSFDsEnv+"="+strconv.Itoa(len(cmd.ExtraFiles)))
	cmd.Args = append([]string{self, cmd.Path}, cmd.Args[1:]...)
	cmd.Path = self
	return func() int64 {
		t.Helper()
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatalf("peak RSS wrapper wrote no result: %v", err)
		}
		kb, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		if err != nil {
			t.Fatalf("peak RSS wrapper: %q: %v", b, err)
		}
		return kb * 1024
	}
}

// runPeakRSSWrapper, first in TestMain: in a process peakRSSCommand
// started, runs os.Args[1:] with this process's stdio and extra files,
// writes its ru_maxrss (kilobytes) to the out file and exits with its
// status. A process it did not start returns.
func runPeakRSSWrapper() {
	out := os.Getenv(peakRSSOutEnv)
	if out == "" {
		return
	}
	nfd, _ := strconv.Atoi(os.Getenv(peakRSSFDsEnv))
	os.Unsetenv(peakRSSOutEnv)
	os.Unsetenv(peakRSSFDsEnv)
	if len(os.Args) < 2 {
		os.Stderr.WriteString("peak RSS wrapper: no command\n")
		os.Exit(2)
	}
	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	cmd.Args[0] = os.Args[1]
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	for i := 0; i < nfd; i++ {
		cmd.ExtraFiles = append(cmd.ExtraFiles, os.NewFile(uintptr(3+i), "extra"))
	}
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		os.Stderr.WriteString("peak RSS wrapper: " + err.Error() + "\n")
		os.Exit(2)
	}
	kb := cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss
	if err := os.WriteFile(out, []byte(strconv.FormatInt(kb, 10)+"\n"), 0o644); err != nil {
		os.Stderr.WriteString("peak RSS wrapper: " + err.Error() + "\n")
		os.Exit(2)
	}
	if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		os.Exit(128 + int(ws.Signal()))
	}
	os.Exit(cmd.ProcessState.ExitCode())
}

// TestPeakRSSChildAlone (#1150): a small program's peak resident set is
// its own while this test process holds 320 MB. On Linux wait4's
// ru_maxrss gave the test process's (ctier at 16187d9d98 on host 4:
// 367 MB for every command TestCheckWorkspaceSizeMemory ran).
func TestPeakRSSChildAlone(t *testing.T) {
	tru, err := exec.LookPath("true")
	if err != nil {
		t.Skip("no true program")
	}
	held := make([]byte, 320<<20)
	for i := 0; i < len(held); i += 4096 {
		held[i] = 1
	}
	cmd := exec.Command(tru)
	peak := peakRSSCommand(t, cmd)
	if err := cmd.Run(); err != nil {
		t.Fatalf("run %s: %v", tru, err)
	}
	runtime.KeepAlive(held)
	got := peak()
	t.Logf("peak of %s: %d MB (this process holds %d MB)", tru, got>>20, len(held)>>20)
	if got > 64<<20 {
		t.Errorf("peak resident set of %s is %d MB: the test process's %d MB is counted", tru, got>>20, len(held)>>20)
	}
}

// TestPeakRSSWrapperKeepsExit: the wrapper gives the program's exit
// status and output through.
func TestPeakRSSWrapperKeepsExit(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	cmd := exec.Command(sh, "-c", "echo out; echo err >&2; exit 3")
	peak := peakRSSCommand(t, cmd)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("err = %v, want exit status 3", err)
	}
	if s := string(out); !strings.Contains(s, "out\n") || !strings.Contains(s, "err\n") {
		t.Fatalf("output %q", s)
	}
	if p := peak(); p <= 0 {
		t.Fatalf("peak %d", p)
	}
}
