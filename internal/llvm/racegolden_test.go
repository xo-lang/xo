package llvm

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// raceGolden are the concurrent golden programs TestGoldenRace builds
// with --race: testdata/golden NAME, or testdata/testgolden NAME (an
// `xo test` program) for the test_ ones.
var raceGolden = []string{"scope_tasks", "scope_failure", "channels", "mutex_atomic", "task_std", "cancellation", "map_value_semantics", "list_value_semantics", "arena_escape", "arena_holes", "test_shutdown", "test_serve_race", "test_world_race", "test_fs_files", "test_signal_after", "chan_loops", "test_once", "test_map_until", "test_explore", "test_deadlock", "deadlock_real", "mutex_read", "test_mutex_read", "http_real", "http_router", "iface_var_tasks"}

// TestGoldenRace runs the concurrent golden programs built with --race
// (ThreadSanitizer, decision 0273) on the arm64 backend and expects the
// stdout of their want.txt and no ThreadSanitizer report. internal/gen's
// TestGoldenRace did this with Go's race detector until the Go backend
// was removed (decision 0746 stage 4).
func TestGoldenRace(t *testing.T) {
	if testing.Short() {
		t.Skip("race builds are slow")
	}
	if runtime.GOOS != "darwin" || !xotool.Arm64Host() {
		t.Skip("xo build --race links here on darwin/arm64 (decision 0273 part 3)")
	}
	if why := sanitizerRuns("-fsanitize=thread"); why != "" {
		t.Skipf("ThreadSanitizer does not run here: %s", why)
	}
	var env []string
	if os.Getenv("XO_RACE_RUNTIME") == "" {
		cl, err := xotool.Clang()
		if err != nil {
			t.Skip("clang not found")
		}
		out, err := exec.Command(cl, "-print-file-name=lib/darwin/libclang_rt.tsan_osx_dynamic.dylib").Output()
		if err != nil {
			t.Skipf("no ThreadSanitizer runtime: %v", err)
		}
		env = append(env, "XO_RACE_RUNTIME="+strings.TrimSpace(string(out)))
	}
	for _, name := range raceGolden {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join("testdata", "golden", name)
			mode := xotool.ModeBuild
			if strings.HasPrefix(name, "test_") {
				dir = filepath.Join("testdata", "testgolden", name)
				mode = xotool.ModeTest
			}
			if mode == xotool.ModeTest {
				// a --race test binary runs one test per process, by
				// index, which `xo test --race` drives; the reference is
				// the same `xo test` without --race (a --explore golden's
				// seeds are this backend's)
				got, stderr := xoTestRun(t, dir, env, true)
				if strings.Contains(stderr, "ThreadSanitizer") {
					t.Fatalf("ThreadSanitizer report:\n%s", stderr)
				}
				if want, _ := xoTestRun(t, dir, env, false); got != want {
					t.Errorf("stdout differs under --race\n--- race\n%s--- without\n%s", got, want)
				}
				return
			}
			bin := filepath.Join(t.TempDir(), "prog")
			r, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64, Race: true, Out: bin, Env: env})
			if err != nil {
				t.Fatal(err)
			}
			if r.Failed {
				t.Fatalf("xo build --race failed:\n%s", r.Output)
			}
			cmd := testtmp.Guard(exec.Command(r.Binaries[xotool.Host()], progArgs(dir)...))
			cmd.Env = append(append(os.Environ(), progEnv(dir)...), tsanOptions())
			cmd.Dir = dir
			cmd.Stdin = progStdin(dir)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			testtmp.Lifeline(t, cmd, 2*time.Minute)
			cmd.Run()
			if strings.Contains(stderr.String(), "ThreadSanitizer") {
				t.Fatalf("ThreadSanitizer report:\n%s", stderr.String())
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(want), "--- stdout\n"+stdout.String()+"--- stderr") {
				t.Errorf("stdout differs under --race:\n%s\nwant.txt:\n%s", stdout.String(), want)
			}
		})
	}
}

// TestRaceIfaceVarLLVM runs golden iface_var_tasks built with --race on
// the LLVM backend, whose test of an interface value's count (EnvUnique)
// was a plain load, a report for a program with no race.
func TestRaceIfaceVarLLVM(t *testing.T) {
	cmd := testtmp.Guard(exec.Command(raceBuild(t, filepath.Join("golden", "iface_var_tasks"), xotool.BackendLLVM)))
	cmd.Env = append(os.Environ(), tsanOptions())
	testtmp.Lifeline(t, cmd, 2*time.Minute)
	out, err := cmd.CombinedOutput()
	if err != nil || strings.Contains(string(out), "ThreadSanitizer") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// xoTestRun runs `xo test --backend=arm64` (with --race when race) in
// the golden directory dir with its args.txt, env.txt and stdin, and
// returns its stdout and stderr.
func xoTestRun(t *testing.T, dir string, env []string, race bool) (string, string) {
	t.Helper()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"test", "--backend=arm64"}
	if race {
		args = append(args, "--race")
	}
	cmd := testtmp.Guard(exec.Command(xo, append(append(args, progArgs(dir)...), ".")...))
	cmd.Env = append(append(append(os.Environ(), env...), progEnv(dir)...), tsanOptions())
	cmd.Dir = dir
	cmd.Stdin = progStdin(dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	testtmp.Lifeline(t, cmd, 2*time.Minute)
	cmd.Run()
	return stdout.String(), stderr.String()
}
