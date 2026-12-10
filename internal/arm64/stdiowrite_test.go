package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestStdioWriteError: Stdio.write returns the write's error, as std/rt's
// realStdio returned os.Stdout's (task #1916, GitHub xo-lang/xo#6: with a
// read-only stdout it returned Ok on Windows, and on every native target,
// since it only buffered). testdata/stdiowrite prints a buffered text,
// then Stdio.writes a line and says on stderr what it returned (exit 1 on
// Err). A pipe gets both texts in order; a read-only handle is an Err.
func TestStdioWriteError(t *testing.T) {
	t.Parallel()
	be := ""
	switch {
	case native():
		be = "arm64"
	case runtime.GOARCH == "amd64" && (runtime.GOOS == "linux" || runtime.GOOS == "windows"):
		be = "amd64"
	default:
		t.Skip("the host is neither arm64 nor amd64 on linux or windows")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	res, err := xotool.Build([]string{filepath.Join("testdata", "stdiowrite")}, xotool.Options{Backend: be})
	if err != nil || res.Failed {
		t.Fatalf("build: %v %v", err, res)
	}
	bin := res.Binaries[xotool.Host()]

	var out, errb strings.Builder
	cmd := testtmp.Guard(exec.Command(bin))
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("writable stdout: %v\nstderr: %s", err, errb.String())
	}
	if out.String() != "buffered hello\n" || errb.String() != "Stdio.write returned Ok\n" {
		t.Fatalf("writable stdout: stdout %q, stderr %q", out.String(), errb.String())
	}

	ro, err := os.Open(filepath.Join("testdata", "stdiowrite", "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	var errb2 strings.Builder
	cmd = testtmp.Guard(exec.Command(bin))
	cmd.Stdout = ro
	cmd.Stderr = &errb2
	err = cmd.Run()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 1 {
		t.Fatalf("read-only stdout: want exit 1, got %v\nstderr: %s", err, errb2.String())
	}
	if !strings.HasPrefix(errb2.String(), "Stdio.write returned Err: write /dev/stdout: ") {
		t.Fatalf("read-only stdout: stderr %q", errb2.String())
	}
}
