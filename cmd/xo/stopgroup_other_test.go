//go:build !unix

package main

import "os/exec"

// stopGroup stops cmd's process and the processes it started
// (stopgroup_unix_test.go; on Windows killTree's taskkill /T).
func stopGroup(cmd *exec.Cmd) {
	killTree(cmd.Process)
	cmd.Wait()
}
