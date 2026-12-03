package llvm

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestGoldenXoTest runs the `xo test` goldens under testdata/testgolden
// (internal/gen's test_* goldens before the Go backend was removed,
// decision 0746 stage 4) natively: each directory's test binary, built
// with `xo test` by the LLVM backend and, on an arm64 host, the arm64
// backend, run with the directory's args.txt, env.txt and stdin.txt, must
// print want.txt (exit status, stdout, the stable lines of stderr).
// -golden-update writes want.txt from the LLVM run.
func TestGoldenXoTest(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds and runs every xo test golden")
	}
	dirs, err := filepath.Glob(filepath.Join("testdata", "testgolden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no xo test goldens: %v", err)
	}
	backends := []string{xotool.BackendLLVM}
	if runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux") {
		backends = append(backends, xotool.BackendArm64)
	}
	for _, dir := range dirs {
		dir := dir
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			continue
		}
		// one subtest per directory with the backends under it, so a
		// "--- PASS: TestGoldenXoTest/NAME" line names the golden (the
		// gate's staleref waits for it; "NAME/llvm" in one level printed
		// none, task #821 gate 2026-11-24)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			skipUnselected(t, dir)
			t.Parallel()
			for _, be := range backends {
				be := be
				t.Run(be, func(t *testing.T) {
					t.Parallel()
					res := xoTestGolden(t, dir, be)
					wantPath := filepath.Join(dir, "want.txt")
					if *updateGolden {
						if be == xotool.BackendLLVM {
							if err := os.WriteFile(wantPath, []byte(res.String()), 0o644); err != nil {
								t.Fatal(err)
							}
						}
						return
					}
					want, err := os.ReadFile(wantPath)
					if err != nil {
						t.Fatalf("missing want.txt (run with -golden-update): %v", err)
					}
					if string(want) != res.String() {
						t.Errorf("output differs from want.txt\n--- want\n%s\n--- got\n%s", want, res)
					}
				})
			}
		})
	}
}

// xoTestGolden runs `xo test --backend=be ARGS .` in dir, with dir's
// env.txt and stdin.txt: a native test binary runs one test per process
// by index (XO_TEST), which `xo test` drives, so the binary is not run
// on its own (internal/gen's Go test binaries ran every test in one
// process). It runs in a copy of dir, since `xo test` writes shrunk
// contract fuzz failures to the module's regressions_test.xo (core 9.2)
// and the arm64 and LLVM runs go at once; the copy's path is "." in the
// output. Stdout drops the frames under "traceback:" (they differ by
// backend: arm64 marks inlined frames); stderr keeps its stable lines
// (stableStderr).
func xoTestGolden(t *testing.T, dir, be string) runResult {
	t.Helper()
	if why := xotool.Arm64Skip(be); why != "" {
		t.Skip(why)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	args := append(append([]string{"test", "--backend=" + be}, progArgs(dir)...), ".")
	work := filepath.Join(t.TempDir(), filepath.Base(dir))
	if err := os.CopyFS(work, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, args...))
	cmd.Dir = work
	cmd.Env = append(os.Environ(), progEnv(dir)...)
	cmd.Stdin = progStdin(dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// xo test builds the test binary before running it: the limit is the
	// program's plus a build allowance, or a cold LLVM build on a loaded
	// host was stopped at 2 minutes (task #1221)
	limit := testtmp.BuildRunTimeout()
	timedOut, err := testtmp.RunTimedFor(cmd, limit)
	if timedOut {
		t.Fatalf("%s: xo test (build and run) still running after %v, stopped (XO_TEST_PROG_TIMEOUT plus XO_TEST_BUILD_ALLOWANCE set the limit); stdout so far:\n%s\nstderr so far:\n%s", filepath.Base(dir), limit, stdout.String(), stderr.String())
	}
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("xo test: %v", err)
	}
	out := stdout.String()
	// macOS's temporary directory is under /var, a link to /private/var
	if real, err := filepath.EvalSymlinks(work); err == nil {
		out = strings.ReplaceAll(out, real+string(filepath.Separator), "")
	}
	out = strings.ReplaceAll(out, work+string(filepath.Separator), "")
	return runResult{exit: code, stdout: dropFrames(out), stderr: stableStderr(stderr.String())}
}

// dropFrames removes the lines indented past each "traceback:" line
// that follow it.
func dropFrames(s string) string {
	var out []string
	in := -1
	for _, l := range strings.Split(s, "\n") {
		ind := len(l) - len(strings.TrimLeft(l, " "))
		if in >= 0 && l != "" && ind > in {
			continue
		}
		in = -1
		if strings.TrimSpace(l) == "traceback:" {
			in = ind
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}
