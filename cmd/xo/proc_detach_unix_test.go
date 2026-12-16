//go:build !windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
	"testing"
)

// TestProcDetachLeader (task #2340): setsid from a process that is
// already a process group leader is EPERM, which Proc.detach treats as
// success (the process is already detached as asked).
func TestProcDetachLeader(t *testing.T) {
	t.Parallel()
	bin := buildDetachProg(t)
	cmd := exec.Command(bin)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run as group leader: %v\n%s", err, out)
	}
	s := string(out)
	if !strings.Contains(s, "detach ok\n") {
		t.Fatalf("EPERM from setsid is not success: %s", s)
	}
	if strings.Contains(s, "detach err") {
		t.Fatalf("a group leader's EPERM from setsid must be success: %s", s)
	}
}
