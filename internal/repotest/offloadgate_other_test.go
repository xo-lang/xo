//go:build !unix

package repotest

//pushq:owner TestOffloadGateLease

import "os/exec"

func offloadGateGroup(cmd *exec.Cmd) {}

func offloadGateReap(cmd *exec.Cmd) {}
