package llvm

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

var updateGolden = flag.Bool("golden-update", false, "rewrite want.txt of the golden programs")

// testDir is the temporary directory TestMain makes and removes.
var testDir string

func TestMain(m *testing.M) {
	if os.Getenv("XO_TEST_EXITING_SERVER") == "1" {
		exitingServer()
	}
	flag.Parse()
	// a -run that names no test fails (decision 0437)
	testtmp.RequireRunMatch(m)
	// a run that would die at go test's 10 minute timeout says so at once,
	// with the command that runs it instead (golden_timeout_test.go)
	exitOnGoldenTimeout()
	// identical builds reuse one binary, within and across runs
	xotool.EnableTestBinCache()
	// identical C compiles (the sanitized drivers) reuse one binary too
	xotool.EnableTestCCache()
	// and xo's own clang runs (IR to an object or a linked program) whose
	// IR did not change: most changes leave the LLVM backend's IR alone
	clangDone, err := xotool.EnableTestClangCache()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dir, err := testtmp.Dir("xo-llvm-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	testDir = dir
	// the http-diff driver used its own directory before it moved into testDir
	testtmp.Sweep("xo-http-diff-")
	os.Setenv("XO_BUILD_DIR", filepath.Join(dir, "build"))
	// each xotool.Build in a directory of its own, removed after it
	// (gotchas/property-tests-fill-build-dir.md)
	os.Setenv("XO_TEST_BUILD_SCRATCH", "1")
	os.Setenv("XO_CRASH_DIR", filepath.Join(dir, "crash"))
	os.MkdirAll(filepath.Join(dir, "crash"), 0o755)
	code := m.Run()
	xotool.CleanupTemp() // the builds without an output path (xotool.TempDir)
	os.RemoveAll(dir)
	clangDone()
	os.Exit(code)
}

// runResult is the observable behavior of a program run.
type runResult struct {
	exit   int
	stdout string
	stderr string
}

func (r runResult) String() string {
	return fmt.Sprintf("exit %d\n--- stdout\n%s--- stderr\n%s", r.exit, r.stdout, r.stderr)
}

var timeRE = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?Z`)

// stableStderr keeps the lines of stderr that do not depend on the
// backend or the machine, as internal/gen's golden test does: the Go
// backend's stack frames (indented lines) and crash bundle paths are
// dropped; fault messages with their positions are kept.
func stableStderr(s string) string {
	s = timeRE.ReplaceAllString(s, "<time>")
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l == "" || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "crash bundle:") || l == "traceback:" || strings.HasPrefix(l, "xo leakcheck:") {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

func buildAndRun(t *testing.T, dir string, opts xotool.Options) runResult {
	t.Helper()
	r, _ := buildRun(t, dir, opts)
	return r
}

// buildRun builds and runs the program in dir and also returns the build
// result.
func buildRun(t *testing.T, dir string, opts xotool.Options) (runResult, *xotool.Result) {
	t.Helper()
	return buildRunEnv(t, dir, opts, false)
}

// buildRunLeak is buildRun with XO_LEAKCHECK=1 on the one run: a program
// that exits 0 must free every allocation (leakCheck's check, without a
// second run; lead, 2026-10-26: TestGolden and TestGoldenSplit ran every
// passing golden twice). The leak line is not part of the result.
func buildRunLeak(t *testing.T, dir string, opts xotool.Options) (runResult, *xotool.Result) {
	t.Helper()
	return buildRunEnv(t, dir, opts, true)
}

func buildRunEnv(t *testing.T, dir string, opts xotool.Options, leak bool) (runResult, *xotool.Result) {
	t.Helper()
	return buildRunPass(t, dir, opts, leak, false)
}

// buildRunPass is buildRunEnv; with pass, the run is skipped when the
// binary is identical to the one that passed last time
// (xotool.OpenGoldenPass, decision 0737 step 2).
func buildRunPass(t *testing.T, dir string, opts xotool.Options, leak, pass bool) (runResult, *xotool.Result) {
	t.Helper()
	if why := xotool.Arm64Skip(opts.Backend); why != "" {
		// every arm64 subtest of the diff tests (TestCABIDiff,
		// TestTZDiff, ...) comes through here
		t.Skip(why)
	}
	res, err := xotool.Build([]string{dir}, opts)
	if err != nil {
		t.Fatalf("build (%s): %v", opts.Backend, err)
	}
	if res.Failed {
		if strings.Contains(res.Output, "XO1201") {
			// a construct xo's native emitters do not lower yet: before
			// decision 0215 xo1 handed such a program back to the Go
			// driver (XO1_FALLBACK), which built it; now it is a gap of
			// xo (decision 0215, "Gaps the deletion exposed")
			t.Skipf("xo gap (decision 0215): the %s backend does not build it yet (XO1201):\n%s", opts.Backend, res.Output)
		}
		t.Fatalf("build (%s) failed:\n%s", opts.Backend, res.Output)
	}
	if pass && xotool.OpenGoldenPass().Check(t, res.Binaries[xotool.Host()], dir, fmt.Sprintf("leak=%v", leak)) {
		t.Skip("golden pass: the binary is identical to the one that passed last time (XO_GOLDEN_PASS_SKIP=1)")
	}
	cmd := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()], progArgs(dir)...))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), progEnv(dir)...)
	if leak {
		cmd.Env = append(cmd.Env, "XO_LEAKCHECK=1")
	}
	cmd.Stdin = progStdin(dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	timedOut, err := testtmp.RunTimed(cmd)
	if timedOut {
		t.Fatalf("%s: still running after %v, stopped (XO_TEST_PROG_TIMEOUT sets the limit); stdout so far:\n%s\nstderr so far:\n%s", filepath.Base(dir), testtmp.ProgTimeout(), stdout.String(), stderr.String())
	}
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run: %v", err)
	}
	if leak && code == 0 {
		if m := leakRE.FindStringSubmatch(stderr.String()); m == nil {
			t.Errorf("no leak check line in stderr:\n%s", stderr.String())
		} else if m[1] != "0" {
			t.Errorf("%s allocations still live at exit (of %s)", m[1], m[2])
		}
	}
	return runResult{exit: code, stdout: stdout.String(), stderr: stableStderr(stderr.String())}, res
}

// leakCheck runs bin with XO_LEAKCHECK=1 and requires every allocation
// freed at exit.
func leakCheck(t *testing.T, bin, dir string) string {
	t.Helper()
	cmd := testtmp.Guard(exec.Command(bin, progArgs(dir)...))
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), progEnv(dir)...), "XO_LEAKCHECK=1")
	cmd.Stdin = progStdin(dir)
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = io.Discard, &stderr
	if timedOut, err := testtmp.RunTimed(cmd); timedOut {
		t.Fatalf("%s: leak check run still running after %v, stopped (XO_TEST_PROG_TIMEOUT sets the limit)\n%s", filepath.Base(dir), testtmp.ProgTimeout(), stderr.String())
	} else if err != nil {
		t.Fatalf("leak check run: %v\n%s", err, stderr.String())
	}
	m := leakRE.FindStringSubmatch(stderr.String())
	if m == nil {
		t.Fatalf("no leak check line in stderr:\n%s", stderr.String())
	}
	if m[1] != "0" {
		t.Errorf("%s allocations still live at exit (of %s)", m[1], m[2])
	}
	return m[0]
}

// progArgs are the command line arguments of the program in dir: the
// fields of its args.txt, as internal/gen's golden test passes them.
func progArgs(dir string) []string {
	data, err := os.ReadFile(filepath.Join(dir, "args.txt"))
	if err != nil {
		return nil
	}
	return strings.Fields(string(data))
}

// progEnv are the environment variables a golden program in dir runs
// with besides the test's: the NAME=VALUE lines of its env.txt.
func progEnv(dir string) []string {
	data, err := os.ReadFile(filepath.Join(dir, "env.txt"))
	if err != nil {
		return nil
	}
	return strings.Fields(string(data))
}

// progStdin is the standard input of a golden program in dir: its
// stdin.txt, or nothing.
func progStdin(dir string) io.Reader {
	data, err := os.ReadFile(filepath.Join(dir, "stdin.txt"))
	if err != nil {
		return nil
	}
	return bytes.NewReader(data)
}

// wantFile is a golden program's expected run on this host: see
// wantFileFor.
func wantFile(dir string) string {
	return wantFileFor(dir, runtime.GOOS, runtime.GOARCH)
}

// wantFileFor is a golden program's expected run on goos/goarch:
// want_<goos>_<goarch>.txt when its output depends on the CPU (f32_bits'
// NaN payloads on riscv64, which never propagates one), else
// want_<goos>.txt when it depends on the OS (TestGoldenWant), else
// want.txt.
func wantFileFor(dir, goos, goarch string) string {
	for _, name := range []string{"want_" + goos + "_" + goarch + ".txt", "want_" + goos + ".txt"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(dir, "want.txt")
}

// exe is the path of a binary the tests compile themselves: with .exe on
// Windows, where exec finds a program by its extension (decision 0197).
func exe(p string) string {
	if runtime.GOOS == "windows" {
		return p + ".exe"
	}
	return p
}

var leakRE = regexp.MustCompile(`xo leakcheck: (\d+) live of (\d+) allocations`)

// TestGolden builds every program under testdata/golden with the LLVM
// backend and requires want.txt's exit status, stdout, and fault
// messages; with -golden-update it builds each with the Go backend too,
// requires the same, and writes that as want.txt (2026-10-18: building
// the Go reference on every run cost a Go backend build a program while
// want.txt pins the output already). Programs that exit normally run
// again with XO_LEAKCHECK=1 and must free every allocation. Programs
// build at -O1 with no LTO (goldenEnv) but for o2Goldens.
// shortGoldens are the golden programs TestGolden runs under -short too
// (about a second each): native parity checked on every commit for the
// cases with no Go backend golden of their own.
var shortGoldens = map[string]bool{"crypto_prims": true, "tls_x509": true, "fault_defer_chain": true, "request_eq": true}

// o2Goldens are the golden programs TestGolden and TestGoldenSplit build
// at -O2, a release build's level (decision 0220): shortGoldens and
// crypto, JSON, and TLS programs, whose loops the optimizer changes
// most. The rest build at -O1 (2026-10-18: clang at -O2 with LTO was
// most of internal/llvm's 50 minute run), which still runs the passes
// that rely on the IR's attributes and metadata. fault_task_exit and
// fault_tasks fault through main's fiber, whose boundary frame clang at
// -O2 tail-called away in split builds (gotcha boundary-frame-tail-call).
var o2Goldens = map[string]bool{"crypto_prims": true, "tls_x509": true, "fault_defer_chain": true, "request_eq": true,
	"crypto_mlkem": true, "native_crypto": true, "native_json": true, "json_text": true, "tls13_rfc8448": true, "tls_nistec": true, "cpu_sha256": true, "http_tls": true,
	"fault_task_exit": true, "fault_tasks": true}

// goldenOpt is the XO_LLVM_OPT setting of golden program dir (o2Goldens);
// XO_TEST_LLVM_OPT (O0 to O3) sets every golden program's level, as
// XO_TEST_LLVM_OPT=O2 for a change to what clang's optimizer sees.
func goldenOpt(dir string) string {
	if o := os.Getenv("XO_TEST_LLVM_OPT"); o != "" {
		return "XO_LLVM_OPT=" + o
	}
	if o2Goldens[filepath.Base(dir)] {
		return "XO_LLVM_OPT=O2"
	}
	return "XO_LLVM_OPT=O1"
}

// goldenEnv is the environment of a single module build of golden
// program dir: goldenOpt's level, and no LTO at -O1 (the link's whole
// program pass was most of an -O1 build's clang time; o2Goldens keep the
// release build's full LTO, and TestGoldenSplit's shortGoldens ThinLTO).
func goldenEnv(dir string) []string {
	o := goldenOpt(dir)
	if o == "XO_LLVM_OPT=O1" {
		return []string{o, "XO_LLVM_LTO=none"}
	}
	return []string{o}
}

func TestGolden(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	dirs, err := filepath.Glob(filepath.Join("testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no golden programs: %v", err)
	}
	for _, dir := range dirs {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			if testing.Short() && !shortGoldens[filepath.Base(dir)] {
				t.Skip("builds every golden program twice: -short runs shortGoldens")
			}
			skipUnselected(t, dir)
			t.Parallel()
			llRes, _ := buildRunPass(t, dir, xotool.Options{Backend: xotool.BackendLLVM, Env: goldenEnv(dir)}, true, !*updateGolden)
			wantPath := filepath.Join(dir, "want.txt")
			if *updateGolden {
				if _, err := os.Stat(filepath.Join(dir, "want_go.txt")); err == nil {
					// a known Go backend gap: want.txt is the native
					// output, want_go.txt the Go backend's
					if err := os.WriteFile(wantPath, []byte(llRes.String()), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				goRes := buildAndRun(t, dir, xotool.Options{Backend: xotool.BackendGo})
				if goRes.String() != llRes.String() {
					t.Errorf("LLVM backend differs from the Go backend\n--- go\n%s\n--- llvm\n%s", goRes, llRes)
				}
				if err := os.WriteFile(wantPath, []byte(goRes.String()), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(wantPath)
			if err != nil {
				t.Fatalf("missing want.txt (run with -golden-update): %v", err)
			}
			if string(want) != llRes.String() {
				t.Errorf("output differs from want.txt\n--- want\n%s\n--- got\n%s", want, llRes)
			}
		})
	}
}

// TestGoldenGoParity builds every program under testdata/golden with the
// Go backend and requires want.txt (want_go.txt when a golden has one: a
// known gap of the Go backend, such as decision 0278's Postgres driver):
// for most of them (157 of 179 on
// 2026-10-18) the only check that the Go backend still builds and runs
// them, since TestGolden no longer builds the Go reference. Skipped
// unless XO_TEST_GO_PARITY=1: scripts/gate.sh's llvm step sets it for a
// change to compiler/gen or std/rt, and the batch full tier always.
// goParitySkip names the goldens TestGoldenGoParity leaves out, with the
// reason. fair_pairs: 96M channel round trips that test xo's native
// scheduler (decision 0394), not Go's; the Go backend takes 42.6 s alone
// on host 3 (LLVM 2.2 s) and passed the 2 minute program limit inside the
// tier's llvm suite (ctier 77354814f, 2026-11-15). Fewer rounds would stop
// the golden catching the starvation it was written for.
var goParitySkip = map[string]string{
	"native_prof_rate":   "it tests the native CPU sampler (XO_PROF=cpu, decision 0238); the Go backend has no XO_PROF (its profile is XO_CPUPROFILE, Go's pprof), so the child prints no sample count and the rate reads 0 on every run (task #674)",
	"native_trace_raw":   "it tests the native recorder's raw XO_TRACE file (decision 0240); the Go backend's XO_TRACE writes Go's runtime/trace, not the XORAW header the golden checks (task #674)",
	"fair_pairs":         "the Go backend runs its 96M channel round trips in 40 s or more, past the program limit under a loaded suite; it tests xo's native scheduler (decision 0394)",
	"fault_isolate_leak": "it tests the native runtime's fault records (a leaked block a fault, task #199) by peak RSS under 2 MiB over 100,000 faults; on the Go backend the peak follows Go's GC pacing (a 4 MB minimum heap goal) and passed 2 MiB in the tier (2212 KiB, ctier c36c812d6, task #276)",
}

func TestGoldenGoParity(t *testing.T) {
	if os.Getenv("XO_TEST_GO_PARITY") != "1" {
		t.Skip("XO_TEST_GO_PARITY=1 runs it (scripts/gate.sh for compiler/gen, std/rt)")
	}
	dirs, err := filepath.Glob(filepath.Join("testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no golden programs: %v", err)
	}
	// XO_GO_PARITY_SAMPLE=N also runs every Nth golden (sorted), beside
	// XO_LLVM_GOLDENS: the gate's selection follows the LLVM IR, which a
	// Go backend change does not touch, so it named none (2026-11-06)
	sample, _ := strconv.Atoi(os.Getenv("XO_GO_PARITY_SAMPLE"))
	// a run with no golden built passes while checking nothing: it fails
	// instead, unless -run names no golden at all
	var ran, matched atomic.Int64
	t.Cleanup(func() {
		if matched.Load() > 0 && ran.Load() == 0 {
			t.Errorf("TestGoldenGoParity ran no golden program on the Go backend (%d matched, every one skipped: XO_LLVM_GOLDENS=%q, XO_GO_PARITY_SAMPLE=%q)", matched.Load(), os.Getenv("XO_LLVM_GOLDENS"), os.Getenv("XO_GO_PARITY_SAMPLE"))
		}
	})
	for i, dir := range dirs {
		dir := dir
		inSample := sample > 0 && i%sample == 0
		t.Run(filepath.Base(dir), func(t *testing.T) {
			matched.Add(1)
			if why, ok := goParitySkip[filepath.Base(dir)]; ok {
				t.Skip(why)
			}
			if !inSample {
				skipUnselected(t, dir)
			}
			t.Parallel()
			res := buildAndRun(t, dir, xotool.Options{Backend: xotool.BackendGo})
			ran.Add(1)
			name := "want_go.txt"
			want, err := os.ReadFile(filepath.Join(dir, name))
			if os.IsNotExist(err) {
				name = "want.txt"
				want, err = os.ReadFile(filepath.Join(dir, name))
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != res.String() {
				t.Errorf("Go backend differs from %s\n--- want\n%s\n--- got\n%s", name, want, res)
			}
		})
	}
}

// TestGoParitySkipNamed: every golden goParitySkip leaves out of
// TestGoldenGoParity exists and gives its reason, so a renamed or removed
// golden does not leave a stale entry, and an entry cannot drop one
// silently.
func TestGoParitySkipNamed(t *testing.T) {
	for name, why := range goParitySkip {
		if _, err := os.Stat(filepath.Join("testdata", "golden", name, "main.xo")); err != nil {
			t.Errorf("goParitySkip names %s, which is not a golden program: %v", name, err)
		}
		if len(why) < 20 {
			t.Errorf("goParitySkip[%s]: the reason %q is too short to say why", name, why)
		}
	}
}

// TestGoldenSplit builds every golden program with its IR split into
// three modules compiled separately (decision 0168), with no LTO, and
// shortGoldens with ThinLTO too (2026-10-18: ThinLTO for every other
// program cost clang time and covered no more of xo's split), and
// requires want.txt and no allocation live at exit.
func TestGoldenSplit(t *testing.T) {
	// not in -short (owner 2026-11-22, xw decision #313, task #749): its
	// short set alone was 75 s of CPU of the short run's 1,480 on a 12
	// core host (the split build's -O2 links); main's tier runs the
	// package in full (scripts/lead/ctier.sh, the llvm step), and
	// TestGolden's short set still builds the LLVM backend in every -short
	if testing.Short() {
		t.Skip("the split build's goldens run in main's tier (the llvm step), not in -short")
	}
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	dirs, err := filepath.Glob(filepath.Join("testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no golden programs: %v", err)
	}
	type run struct{ dir, lto string }
	var runs []run
	for _, dir := range dirs {
		runs = append(runs, run{dir, "none"})
		if shortGoldens[filepath.Base(dir)] {
			runs = append(runs, run{dir, "thin"})
		}
	}
	for _, r := range runs {
		dir, lto := r.dir, r.lto
		t.Run(filepath.Base(dir)+"/"+lto, func(t *testing.T) {
			if testing.Short() && !shortGoldens[filepath.Base(dir)] {
				t.Skip("builds every golden program: -short runs shortGoldens")
			}
			skipUnselected(t, dir)
			t.Parallel()
			res, _ := buildRunLeak(t, dir, xotool.Options{Backend: xotool.BackendLLVM, Env: []string{"XO_LLVM_SPLIT=3", "XO_LLVM_JOBS=3", "XO_LLVM_LTO=" + lto, goldenOpt(dir)}})
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != res.String() {
				t.Errorf("split build differs from want.txt\n--- want\n%s\n--- got\n%s", want, res)
			}
		})
	}
}

// TestUnsupported and TestBuildErrors checked the errors of the Go LLVM
// emitter and of the Go build options; they went with decision 0215
// (xo's own messages are covered by cmd/xo's tests).

// TestLeakCheck builds each benchmark program (bench/perf/llvm/xo) with
// the LLVM backend and requires the expected output and that
// every allocation is freed by exit (the runtime's allocation counter,
// XO_LEAKCHECK=1).
func TestLeakCheck(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("runs the benchmark programs")
	}
	dirs, err := filepath.Glob(filepath.Join("..", "..", "bench", "perf", "llvm", "xo", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no bench programs: %v", err)
	}
	for _, dir := range dirs {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			r, b := buildRun(t, dir, xotool.Options{Backend: xotool.BackendLLVM})
			if r.exit != 0 || !strings.HasPrefix(r.stdout, filepath.Base(dir)+" ") {
				t.Fatalf("run: %s", r)
			}
			t.Log(strings.TrimSpace(r.stdout), "; ", leakCheck(t, b.Binaries[xotool.Host()], dir))
		})
	}
}

// leakExitProg ends with os.proc.exit, which skips the leak report.
const leakExitProg = `fn main(os: Os) {
  os.stdio.println("bye")
  os.proc.exit(3)
}
`

// TestLeakCheckExit: XO_LEAKCHECK=1 on a program that ends with
// os.proc.exit prints that the report was skipped (it runs only when
// main returns), and nothing without XO_LEAKCHECK.
func TestLeakCheckExit(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(leakExitProg), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, be := range []string{xotool.BackendArm64, xotool.BackendLLVM} {
		t.Run(be, func(t *testing.T) {
			r, b := buildRun(t, dir, xotool.Options{Backend: be})
			if r.exit != 3 || r.stdout != "bye\n" || strings.Contains(r.stderr, "xo leakcheck") {
				t.Fatalf("run without XO_LEAKCHECK: %s", r)
			}
			cmd := testtmp.Guard(exec.Command(b.Binaries[xotool.Host()]))
			cmd.Env = append(os.Environ(), "XO_LEAKCHECK=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			var ee *exec.ExitError
			if !errors.As(err, &ee) || ee.ExitCode() != 3 {
				t.Fatalf("exit: %v", err)
			}
			if stdout.String() != "bye\n" || stderr.String() != "xo leakcheck: skipped (os.proc.exit)\n" {
				t.Fatalf("stdout %q, stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}

// TestNoBareLibcExportsInLibcBuild: the C library functions of
// cabi_libc.xo are exported under their C names only in an XO_NOLIBC
// build (decision 0230); in a build that links the system's C library
// a bare malloc of Xo's would silently replace the system's. A program
// built with each native backend defines none of them.
func TestNoBareLibcExportsInLibcBuild(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds a program")
	}
	nm, err := exec.LookPath("nm")
	if err != nil {
		t.Skip("no nm")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(leakExitProg), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, be := range []string{xotool.BackendArm64, xotool.BackendLLVM} {
		t.Run(be, func(t *testing.T) {
			_, b := buildRun(t, dir, xotool.Options{Backend: be, Env: libcEnv()})
			out, err := exec.Command(nm, "-g", b.Binaries[xotool.Host()]).Output()
			if err != nil {
				t.Fatalf("nm: %v", err)
			}
			for _, line := range strings.Split(string(out), "\n") {
				f := strings.Fields(line)
				if len(f) != 3 || f[1] != "T" {
					continue
				}
				switch strings.TrimPrefix(f[2], "_") {
				case "malloc", "free", "calloc", "realloc":
					t.Errorf("the program defines %s (cabi_libc.xo exported in a libc build)", f[2])
				}
			}
		})
	}
}
