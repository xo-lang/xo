package llvm

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestErrorTracesNative runs the goldens whose main fails with error
// frames (decisions 0092, 0104; the golden tests drop indented lines) on
// LLVM and, on an arm64 host, arm64, and requires the whole standard
// error, frame lines included, to be the directory's frames.txt (the
// LLVM run; -golden-update writes it) on both: only a fault's traceback
// block and the crash bundle line are left out. Before decision 0746
// stage 4 the reference was the Go backend's run.
func TestErrorTracesNative(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds every listed program on each native backend")
	}
	backends := []string{xotool.BackendLLVM}
	if runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux") {
		backends = append(backends, xotool.BackendArm64)
	}
	for _, name := range []string{"error_conversion", "error_frames", "error_frames_borrow", "error_frames_capture", "main_custom_err", "scope_failure", "arena_frames", "error_frames_closures", "os_tasks"} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join("testdata", "golden", name)
			path := filepath.Join(dir, "frames.txt")
			if *updateGolden {
				if err := os.WriteFile(path, []byte(fullRun(t, dir, xotool.BackendLLVM)), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("missing frames.txt (run with -golden-update): %v", err)
			}
			for _, be := range backends {
				if got := fullRun(t, dir, be); got != string(want) {
					t.Errorf("%s differs from frames.txt\n--- want\n%s\n--- %s\n%s", be, want, be, got)
				}
			}
		})
	}
}

// fullRun builds and runs dir on backend be: exit status, stdout, and
// stderr without crash bundle lines.
func fullRun(t *testing.T, dir, be string) string {
	t.Helper()
	return fullRunOpts(t, dir, xotool.Options{Backend: be})
}

// fullRunOpts is fullRun with the build options opts.
func fullRunOpts(t *testing.T, dir string, opts xotool.Options) string {
	t.Helper()
	res, err := xotool.Build([]string{dir}, opts)
	if err != nil || res.Failed {
		t.Fatalf("build (%s): %v", opts.Backend, err)
	}
	cmd := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()]))
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run: %v", err)
		}
		code = ee.ExitCode()
	}
	// a fault's frames (on by default since 2026-10-22, XO_TRACEBACK)
	// hold addresses and differ by backend: the block is left out
	var keep []string
	inTrace := false
	for _, l := range strings.Split(stderr.String(), "\n") {
		if l == "traceback:" {
			inTrace = true
			continue
		}
		if inTrace && strings.HasPrefix(l, " ") {
			continue
		}
		inTrace = false
		if !strings.HasPrefix(l, "crash bundle:") {
			keep = append(keep, l)
		}
	}
	return fmt.Sprintf("exit %d\n--- stdout\n%s--- stderr\n%s", code, stdout.String(), strings.Join(keep, "\n"))
}
