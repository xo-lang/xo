//go:build unix

package repotest

//pushq:owner TestOffloadGateLease

import (
	"os/exec"
	"syscall"
)

// offloadGateGroup starts cmd in its own process group and makes its
// cancel signal the whole group (TERM, then KILL after WaitDelay); its own
// copy of leadShellGroup, since a //pushq:owner file serves only its
// owner's files (task #1266).
func offloadGateGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
}

// offloadGateReap stops what the script left running in its group.
func offloadGateReap(cmd *exec.Cmd) {
	if cmd.Process != nil {
		syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
}
