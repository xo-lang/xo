package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestCmdTestsBuildForWindows (task #1056): cmd/xo's tests type check for
// windows/amd64. gunzip_peak_test.go (41e03b1bc4) read syscall.Rusage's
// Maxrss with no build constraint, which Windows does not have, so the
// package's tests did not build there and the tier's win-debug run
// (cmd/xo TestDebug* on Windows) ran no test from 2026-11-24 until it
// was found. A test that reads rusage goes behind `//go:build unix` or
// through procPeakRSS (peakrss_unix_test.go, peakrss_windows_test.go).
func TestCmdTestsBuildForWindows(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "vet", "./cmd/xo/")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("GOOS=windows go vet ./cmd/xo/: %v\n%s", err, out)
	}
}
