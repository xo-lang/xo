//go:build linux || freebsd

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestKillOnParentExit (task #2340, decision 0829): a child started with
// Cmd.kill_on_parent_exit() gets SIGKILL when the parent thread exits
// (PR_SET_PDEATHSIG on Linux, procctl PROC_PDEATHSIG_CTL on FreeBSD).
func TestKillOnParentExit(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	if _, err := exec.LookPath("/bin/sleep"); err != nil {
		t.Skip("no /bin/sleep")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let ch = os.proc.cmd("/bin/sleep", ["60"]).kill_on_parent_exit().spawn()?
  os.stdio.println("${ch.pid()}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "killparent")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "-o", bin, src}, &out, &errOut); code != 0 {
		t.Fatalf("xo build: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	cmd := exec.Command(bin)
	out.Reset()
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("run parent: %v\n%s", err, out.String())
	}
	pid, err := strconv.Atoi(strings.TrimSpace(out.String()))
	if err != nil || pid <= 0 {
		t.Fatalf("parent printed %q, want the child pid", out.String())
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if err == syscall.ESRCH {
			return
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("child %d still exists %v after the parent exited", pid, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
