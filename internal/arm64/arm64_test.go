// Package arm64 holds the tests of the arm64 backend (compiler/arm64)
// through the xo binary (internal/xotool): since decision 0215 the Go
// emitter is gone and this package has no Go code of its own.
package arm64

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
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

var update = flag.Bool("update", false, "rewrite the golden assembly files")

func TestMain(m *testing.M) {
	flag.Parse()
	// a -run that names no test fails (decision 0437)
	testtmp.RequireRunMatch(m)
	// identical builds reuse one binary, within and across runs
	xotool.EnableTestBinCache()
	dir, err := testtmp.Dir("xo-arm64-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("XO_BUILD_DIR", filepath.Join(dir, "build"))
	// each xotool.Build in a directory of its own, removed after it
	// (gotchas/property-tests-fill-build-dir.md)
	os.Setenv("XO_TEST_BUILD_SCRATCH", "1")
	// the cache tests build one program twice and read the front end and
	// module caches on the second build; a whole-build hit (decision 0360,
	// default on) would skip them
	os.Setenv("XO_WHOLE_BUILD", "off")
	// the faulting test programs' crash bundles go with the test's
	// directory, not into the user's cache (100 are kept there)
	os.MkdirAll(filepath.Join(dir, "crash"), 0o755)
	os.Setenv("XO_CRASH_DIR", filepath.Join(dir, "crash"))
	code := m.Run()
	xotool.CleanupTemp() // the builds without an output path (xotool.TempDir)
	os.RemoveAll(dir)
	os.Exit(code)
}

// noBundle is a faulting program's standard error without the line that
// names its crash bundle (`crash bundle: PATH`, toolchain 11.2; llrt
// crashbundle.xo): the path has the time in it. The TestTraceback tests
// compared the whole text and failed on main from 4345e67cc5 (task #738
// stage 1, which made every native fault write a bundle) until this.
func noBundle(s string) string {
	var keep []string
	for _, l := range strings.SplitAfter(s, "\n") {
		if !strings.HasPrefix(l, "crash bundle: ") {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "")
}

// native reports whether binaries of the arm64 backend run here.
func native() bool {
	return runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux")
}

// asm is the arm64 assembly xo emits for dir and goos (`xo asm`).
func asm(t *testing.T, dir, goos string) string {
	t.Helper()
	out, err := xotool.Asm(dir, xotool.BackendArm64, goos+"/arm64")
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

var benchDir = filepath.Join("..", "..", "bench", "perf", "llvm", "xo")

// asmDir holds the two programs TestGoldenAsm compiles: the test's own
// copies of the fib and sieve benchmarks as they were at v0.55.0. They
// were read from bench/perf/llvm/xo, and a change to the benchmarks
// (1ed49a3e3f gave each a repeat count and a work function, task #686)
// left the four goldens stale: the test failed at the 0.55.1 candidate
// with no change to the compiler (task #698). TestGoldenAsmOwnsInputs
// (internal/repotest) keeps the test off the benchmarks.
var asmDir = filepath.Join("testdata", "asm")

// TestGoldenAsm compares the assembly of fib's and sieve's own functions
// (ownFuncs: not the std runtime linked with them), for Darwin and Linux,
// with testdata/*.s (-update rewrites them). On a host with clang the
// whole Linux text is also assembled as ELF.
func TestGoldenAsm(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"fib", "sieve"} {
		for _, goos := range []string{"darwin", "linux"} {
			// the four asm runs in parallel (lead, 2026-10-26: TestGoldenAsm
			// runs in every arm64 and x86 isel or emitter gate)
			t.Run(name+"/"+goos, func(t *testing.T) {
				t.Parallel()
				full := asm(t, filepath.Join(asmDir, name), goos)
				got := ownFuncs(full)
				path := filepath.Join("testdata", name+"."+goos+".s")
				if *update {
					if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("missing golden file (run with -update): %v", err)
				}
				if string(want) != got {
					t.Errorf("%s: assembly differs from the golden file (run with -update and review the diff)", path)
				}
				if goos == "linux" {
					whole := filepath.Join(t.TempDir(), name+".s")
					if err := os.WriteFile(whole, []byte(full), 0o644); err != nil {
						t.Fatal(err)
					}
					assembleELF(t, whole)
				}
			})
		}
	}
}

// ownFuncs is the first line of an assembly file (what made it) and the
// functions of the program's main module: the `// func NAME` blocks
// whose NAME has no module prefix, each up to the blank line after it.
// The runtime's functions (std/native modules, `// func mod.name`) are
// left out, so a runtime change does not rewrite the goldens; the
// program output goldens and the fixed point cover the runtime.
func ownFuncs(text string) string {
	lines := strings.SplitAfter(text, "\n")
	var b strings.Builder
	if len(lines) > 0 {
		b.WriteString(lines[0])
	}
	keep := false
	for _, l := range lines[1:] {
		if name, ok := strings.CutPrefix(l, "// func "); ok {
			keep = !strings.Contains(name, ".")
		}
		if keep {
			b.WriteString(l)
			if l == "\n" {
				keep = false
			}
		}
	}
	return b.String()
}

// assembleELF assembles a Linux assembly file with clang's integrated
// assembler, when clang is installed, for generic ARMv8.0
// (-march=armv8-a), as a stock cc assumes: a recent clang's default CPU
// takes the SHA-3 instructions without the file's .arch_extension sha3,
// which clang 19 and GNU as reject (task #1255).
func assembleELF(t *testing.T, path string) {
	t.Helper()
	clang, err := exec.LookPath("clang")
	if err != nil {
		return
	}
	obj := filepath.Join(t.TempDir(), "prog.o")
	out, err := exec.Command(clang, "-target", "aarch64-unknown-linux-gnu", "-march=armv8-a", "-c", "-o", obj, path).CombinedOutput()
	if err != nil {
		t.Errorf("assembling %s as ELF: %v\n%s", path, err, out)
	}
}

type runResult struct {
	exit           int
	stdout, stderr string
}

func (r runResult) String() string {
	return fmt.Sprintf("exit %d\n--- stdout\n%s--- stderr\n%s", r.exit, r.stdout, r.stderr)
}

var timeRE = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?Z`)

// stableStderr drops the lines of stderr that depend on the backend, as
// internal/llvm's golden test does, and log times.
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

// progArgs are the command line arguments of the golden program in dir
// (the fields of its args.txt) and progEnv its extra environment (the
// NAME=VALUE lines of its env.txt), as internal/llvm's golden test passes
// them.
func progArgs(dir string) []string { return fileFields(filepath.Join(dir, "args.txt")) }
func progEnv(dir string) []string  { return fileFields(filepath.Join(dir, "env.txt")) }

// goldenCheckEnv: the memory checks a golden program runs with,
// XO_LEAKCHECK=1 always and, when XO_GOLDEN_FREE_CHECK is 1, the free
// check too (decision 0638's --check=free; task #350, class guard 1): with
// TestGoldenRunHeapGuard's XO_HEAP_GUARD=1 build that is every golden
// under --check=free,guard. The program alone gets it, not the xo that
// builds it.
func goldenCheckEnv(freeCheck string) []string {
	if freeCheck == "1" {
		return []string{"XO_LEAKCHECK=1", "XO_FREE_CHECK=1"}
	}
	return []string{"XO_LEAKCHECK=1"}
}

// progStdin is the standard input of the golden program in dir: its
// stdin.txt, or nothing.
func progStdin(dir string) io.Reader {
	data, err := os.ReadFile(filepath.Join(dir, "stdin.txt"))
	if err != nil {
		return nil
	}
	return bytes.NewReader(data)
}

func fileFields(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Fields(string(data))
}

var leakRE = regexp.MustCompile(`xo leakcheck: (\d+) live of (\d+) allocations`)

// buildRun builds dir with the arm64 backend and runs it with the leak
// check on.
func buildRun(t *testing.T, dir string) (runResult, error) {
	t.Helper()
	return buildRunOpts(t, dir, false)
}

func buildRunOpts(t *testing.T, dir string, probes bool) (runResult, error) {
	t.Helper()
	return buildRunWith(t, dir, xotool.Options{Backend: xotool.BackendArm64})
}

// sharedBuilds holds the builds of this test binary by sharedKey: the
// full tier built every golden twice the same way, in TestGoldenRun and
// in TestDebugInfoSameCode's build with debug information (lead,
// 2026-10-26, the full tier's 83 minutes), with every cache off.
var sharedBuilds sync.Map

type sharedEntry struct {
	once sync.Once
	res  *xotool.Result
	err  error
}

// sharedKey names a build: the directory, the options and every XO_
// variable of the environment the xo process inherits, so a test that
// sets one (t.Setenv) gets a build of its own.
func sharedKey(dir string, opts xotool.Options) string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "XO_") {
			env = append(env, kv)
		}
	}
	sort.Strings(env)
	return fmt.Sprintf("%s\x00%#v\x00%s", dir, opts, strings.Join(env, "\x00"))
}

// sharedBuild is xotool.Build of dir, once per key for the whole test
// binary. The result is shared: its binary is only read, and its
// directory is removed by TestMain (xotool.CleanupTemp), never by a test.
func sharedBuild(dir string, opts xotool.Options) (*xotool.Result, error) {
	// a golden build with no variables of its own uses the run cache
	// (decision 0360) that TestMain turns off for the cache tests: its
	// key holds xo's identity, so a new xo's first build of each golden
	// is a real build and only a repeat by the same xo hits (lead,
	// 2026-11-15). A build that sets variables (the cache tests among
	// them) keeps it off.
	if len(opts.Env) == 0 {
		opts.Env = []string{"XO_WHOLE_BUILD=on"}
	}
	v, _ := sharedBuilds.LoadOrStore(sharedKey(dir, opts), &sharedEntry{})
	e := v.(*sharedEntry)
	e.once.Do(func() { e.res, e.err = xotool.Build([]string{dir}, opts) })
	return e.res, e.err
}

// buildRunWith builds dir with opts (sharedBuild) and runs it with
// XO_LEAKCHECK=1.
func buildRunWith(t *testing.T, dir string, opts xotool.Options) (runResult, error) {
	t.Helper()
	res, err := sharedBuild(dir, opts)
	if err != nil {
		return runResult{}, err
	}
	if res.Failed {
		t.Fatalf("build failed:\n%s", res.Output)
	}
	return runBinary(t, dir, res.Binaries[xotool.Host()]), nil
}

// runBinary runs the golden program of dir built as bin with
// XO_LEAKCHECK=1 (its args.txt, env.txt and stdin.txt), and fails t on a
// timeout or an allocation live at exit.
func runBinary(t *testing.T, dir, bin string) runResult {
	t.Helper()
	cmd := testtmp.Guard(exec.Command(bin, progArgs(dir)...))
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), progEnv(dir)...), goldenCheckEnv(os.Getenv("XO_GOLDEN_FREE_CHECK"))...)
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
	if code == 0 {
		m := leakRE.FindStringSubmatch(stderr.String())
		if m == nil {
			t.Errorf("no leak check line in stderr:\n%s", stderr.String())
		} else if m[1] != "0" {
			t.Errorf("%s allocations still live at exit (of %s)", m[1], m[2])
		}
	}
	return runResult{exit: code, stdout: stdout.String(), stderr: stableStderr(stderr.String())}
}

// goldenDirs returns every program of internal/llvm/testdata/golden.
func goldenDirs(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join("..", "llvm", "testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no golden programs: %v", err)
	}
	return dirs
}

// TestGoldenRun builds every golden program of internal/llvm (read only)
// with the arm64 backend and requires their want.txt: the same exit
// status, stdout, and fault messages as the Go and LLVM backends, and no
// allocation live at exit.
func TestGoldenRun(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	for _, dir := range goldenDirs(t) {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			skipUnselectedArm64(t, dir)
			t.Parallel()
			// decision 0657/0737, task #1836: skip the build too when its
			// inputs are those of the run that passed
			skip, input := xotool.OpenGoldenPass().CheckInputs(t, dir, xotool.BackendArm64, "free="+os.Getenv("XO_GOLDEN_FREE_CHECK"))
			if skip != "" {
				t.Skip(skip)
			}
			res, err := sharedBuild(dir, xotool.Options{Backend: xotool.BackendArm64})
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			if res.Failed {
				t.Fatalf("build failed:\n%s", res.Output)
			}
			bin := res.Binaries[xotool.Host()]
			// decision 0737 step 2: skip a binary identical to the one
			// that passed last time
			if xotool.OpenGoldenPass().Check(t, input, bin, dir, "free="+os.Getenv("XO_GOLDEN_FREE_CHECK")) {
				t.Skip("golden pass: the binary is identical to the one that passed last time (XO_GOLDEN_PASS_SKIP=1)")
			}
			got := runBinary(t, dir, bin)
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != got.String() {
				if timingGoldens[filepath.Base(dir)] {
					// a loaded runner delays a wake once; starvation, which
					// the golden is for, delays it on every run
					again := runBinary(t, dir, bin)
					if string(want) == again.String() {
						t.Logf("the first run differed from want.txt, the second matched (a timing golden under load):\n%s", got)
						return
					}
					got = again
				}
				t.Errorf("output differs from want.txt\n--- want\n%s\n--- got\n%s", want, got)
			}
		})
	}
}

// timingGoldens print whether a time bound held, so a difference counts
// only when it repeats (public CI run 51315945211: fair_pairs' "median wake
// under 300 ms late: false" on a 4 vCPU runner beside other goldens; task
// #2122's rule in internal/llvm matchesOnRerun). Every other golden must
// match on its first run: a rerun would hide a race.
var timingGoldens = map[string]bool{"fair_pairs": true}

// TestRun builds the programs of testdata/run with the arm64 backend
// and requires the Go backend's exit status, stdout, and fault messages
// (recorded in testdata/runwant by the Go xo of the go-compiler-final
// tag, decision 0215) and no allocation live at exit.
func TestRun(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	dirs, err := filepath.Glob(filepath.Join("testdata", "run", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no programs: %v", err)
	}
	for _, dir := range dirs {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			got, err := buildRun(t, dir)
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			want := goRun(t, dir)
			if want != got.String() {
				t.Errorf("arm64 differs from the Go backend\n--- go\n%s\n--- arm64\n%s", want, got)
			}
		})
	}
}

// goRun is the recorded run of testdata/run/<dir> with the Go backend
// (testdata/runwant/<name>.txt).
func goRun(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "runwant", filepath.Base(dir)+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// benchWant is the output of the benchmark programs (the same with the
// Go, LLVM, and arm64 backends).
var benchWant = map[string]string{
	"fib":     "fib 102334155\n",
	"sieve":   "sieve 3322895\n",
	"nbody":   "nbody -169075163 -169083133\n",
	"sort":    "sort 860218\n",
	"interp":  "interp 999799003\n",
	"collatz": "collatz 428343355 559\n",
	"strings": "strings 12958000\n",
}

// TestBench builds and runs every program of bench/perf/llvm/xo with the
// arm64 backend.
func TestBench(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("runs the benchmark programs")
	}
	for name, want := range benchWant {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := buildRun(t, filepath.Join(benchDir, name))
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			if got.exit != 0 || got.stdout != want {
				t.Errorf("got %s\nwant stdout %q", got, want)
			}
		})
	}
}

// TestLinuxEmit emits fib for linux/arm64 and assembles it as ELF.
func TestLinuxEmit(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "fib.s")
	if err := os.WriteFile(path, []byte(asm(t, filepath.Join(benchDir, "fib"), "linux")), 0o644); err != nil {
		t.Fatal(err)
	}
	assembleELF(t, path)
}

// TestLinuxEmitCRC emits a program that uses the CRC-32 instructions
// (golden crc32_vectors) for linux/arm64 and assembles it as ELF for the
// generic ARMv8.0 target, as GNU as and clang do through a stock cc: the
// file header must enable the extensions the code runs after its CPU check
// (`.arch_extension crc`; 0.34.0 shipped without it and a Debian arm64
// build through cc failed on `crc32x`).
func TestLinuxEmitCRC(t *testing.T) {
	t.Parallel()
	text := asm(t, filepath.Join("..", "llvm", "testdata", "golden", "crc32_vectors"), "linux")
	if !strings.Contains(text, "crc32x") {
		t.Fatal("the emitted assembly has no crc32x: the test no longer covers the CRC instructions")
	}
	path := filepath.Join(t.TempDir(), "crc.s")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	assembleELF(t, path)
}

// TestLinuxEmitSHA3 emits programs that use the SHA-3 and SHA-512
// instructions (goldens sha3_vectors: bcax, eor3; cpu_sha512: sha512h) for
// linux/arm64 and assembles them for generic ARMv8.0: the file header must
// enable sha3 (task #1255: the public CI's seed build of compiler/xo failed
// in GNU as, "selected processor does not support `bcax ...'", and in
// clang 19, "instruction requires: sha3"; clang 23 took it).
func TestLinuxEmitSHA3(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ golden, insn string }{
		{"sha3_vectors", "bcax"},
		{"cpu_sha512", "sha512h"},
	} {
		text := asm(t, filepath.Join("..", "llvm", "testdata", "golden", c.golden), "linux")
		if !strings.Contains(text, c.insn) {
			t.Fatalf("%s: the emitted assembly has no %s: the test no longer covers it", c.golden, c.insn)
		}
		path := filepath.Join(t.TempDir(), c.golden+".s")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		assembleELF(t, path)
	}
}

// lseRE matches the ARMv8.1 LSE atomics the arm64 backend emits (rt.slot_*
// and Atomic[T]: cas, swp, ldadd with their a, l and al orderings), which
// run only after the CPU check finds LSE.
var lseRE = regexp.MustCompile(`(?m)^\s*(cas|swp|ldadd|ldclr|ldset|ldeor)(a|l|al)?\s`)

// TestLinuxEmitLSE emits a program that uses the LSE atomics (golden
// atomic_ops) for linux/arm64 and assembles it for generic ARMv8.0: the
// file header must enable lse (task #2155: public CI run 49176275830's
// GNU as rejected `swpl x11,x10,[x12]` with "selected processor does not
// support" once xo-setup's -Wa,-march=armv8.2-a+sha3 wrapper, which had
// enabled LSE too, was dropped; every release since decision 0200's
// inline atomics, 2026-10-13, emits them). The program is built without
// the C library, a Linux program's default (decision 0243), whose atomics
// are the inline LSE ones; xotool's assembly links the C library unless
// XO_NOLIBC is set.
func TestLinuxEmitLSE(t *testing.T) {
	t.Setenv("XO_NOLIBC", "1")
	text := asm(t, filepath.Join("..", "llvm", "testdata", "golden", "atomic_ops"), "linux")
	if !lseRE.MatchString(text) {
		t.Fatal("the emitted assembly has no LSE atomic: the test no longer covers them")
	}
	path := filepath.Join(t.TempDir(), "lse.s")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	assembleELF(t, path)
	// GNU as, CI's assembler, on a linux/arm64 host
	if gas, err := exec.LookPath("as"); err == nil && runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
		out, err := exec.Command(gas, "-march=armv8-a", "-o", filepath.Join(t.TempDir(), "lse.o"), path).CombinedOutput()
		if err != nil {
			t.Errorf("GNU as: %v\n%.2000s", err, out)
		} else {
			t.Logf("GNU as (%s) assembled it for armv8-a", gas)
		}
	}
}

// TestArm64HeaderExtensions checks that the linux/arm64 and windows/arm64
// assembly headers enable the same extensions, lse among them (task
// #2155): an extension the encoder uses and one header lacks fails only
// through an assembler for plain ARMv8.0, which the hosts' clang is not.
func TestArm64HeaderExtensions(t *testing.T) {
	t.Parallel()
	ext := func(goos string) map[string]bool {
		text := asm(t, filepath.Join(benchDir, "fib"), goos)
		m := map[string]bool{}
		for _, l := range strings.Split(text, "\n") {
			if e, ok := strings.CutPrefix(strings.TrimSpace(l), ".arch_extension "); ok {
				m[strings.TrimSpace(e)] = true
			}
		}
		return m
	}
	lin, win := ext("linux"), ext("windows")
	for _, e := range []string{"crypto", "aes", "sha2", "sha3", "crc", "lse"} {
		if !lin[e] {
			t.Errorf("linux/arm64 assembly does not enable %s", e)
		}
		if !win[e] {
			t.Errorf("windows/arm64 assembly does not enable %s", e)
		}
	}
	for e := range lin {
		if !win[e] {
			t.Errorf("linux/arm64 enables %s and windows/arm64 does not", e)
		}
	}
}

// TestLinuxEmitDecidedExit emits golden loop_exit_decided for linux/arm64:
// `while true` is a branch the backend decides, and its exit carries the
// loop's values; the jump kept the exit only as a reachability target,
// without the edge's moves, so the register check failed with "reads
// virtual register N before it is written" (2026-10-30: llrt
// proc.wait_exit's linux/arm64 build; the darwin build passed).
func TestLinuxEmitDecidedExit(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "exit.s")
	if err := os.WriteFile(path, []byte(asm(t, filepath.Join("..", "llvm", "testdata", "golden", "loop_exit_decided"), "linux")), 0o644); err != nil {
		t.Fatal(err)
	}
	assembleELF(t, path)
}

// The tests of the Go emitter's internals (TestUnsupported on a module
// built by hand, TestInlineVerifies on internal/ssa modules, the layout
// and share probe options of the Go build package) went with decision
// 0215; compiler/arm64 has its own Xo tests (TestSelfhostArm64 compares
// its assembly with the recording).

// TestByRefFieldHome: an inlined `var` helper's field argument (take's
// c.s, golden byref_field_home) is passed at its address in the frame home
// of the local it is a field of, not copied in and out of a home of the
// field's own type at every call (compiler/arm64 byref.xo slot_mems,
// 2026-10-21: frame homes are by type, and another call's field argument
// made one for the field's type). Measured in main's loop (the smallest
// region from a label to a branch back to it that holds the call of bump;
// the longest region, which this test used until 2026-10-23, was the whole
// function once a landing pad branched back to its start, and changed with
// the std's fault pads): at most 225 loads and stores (234 before) and no
// 32 byte block copy (`ldp q30, q31`) where there were 24 in the longest
// region before; the loop ran 36% faster (20M iterations, 0.48 s to 0.30 s).
func TestByRefFieldHome(t *testing.T) {
	t.Parallel()
	const maxCopies, maxOps = 0, 225
	got := ownFuncs(asm(t, filepath.Join("..", "llvm", "testdata", "golden", "byref_field_home"), "darwin"))
	main := got
	if i := strings.Index(got, "// func main"); i >= 0 {
		main = got[i:]
		if j := strings.Index(main[1:], "// func "); j >= 0 {
			main = main[:j+1]
		}
	}
	lines := strings.Split(main, "\n")
	at := map[string]int{}
	for k, l := range lines {
		if strings.HasSuffix(l, ":") && !strings.HasPrefix(l, "\t") {
			at[strings.TrimSuffix(l, ":")] = k
		}
	}
	lo, hi := -1, -1
	for k, l := range lines {
		f := strings.Fields(l)
		if len(f) < 2 || !(f[0] == "b" || strings.HasPrefix(f[0], "b.") || f[0] == "cbz" || f[0] == "cbnz" || f[0] == "tbz" || f[0] == "tbnz") {
			continue
		}
		p, ok := at[f[len(f)-1]]
		if !ok || p >= k || (lo >= 0 && k-p >= hi-lo) {
			continue
		}
		for _, l := range lines[p:k] {
			if strings.Contains(l, "_xo_f_bump") {
				lo, hi = p, k
				break
			}
		}
	}
	if lo < 0 {
		t.Fatalf("no loop in main:\n%s", main)
	}
	copies, ops := 0, 0
	for _, l := range lines[lo:hi] {
		f := strings.Fields(l)
		if strings.Contains(l, "q30, q31") {
			copies++
		}
		if len(f) > 0 && (f[0] == "ldr" || f[0] == "str" || f[0] == "ldp" || f[0] == "stp") {
			ops++
		}
	}
	if copies > maxCopies || ops > maxOps {
		t.Errorf("main's loop has %d block copies (want at most %d) and %d loads and stores (want at most %d)", copies, maxCopies, ops, maxOps)
	}
}

// TestGoldenRunPoison runs goldens that keep values in frame slots,
// frame homes, and memory areas, built with XO_POISON_FRAMES=1 (each
// frame's words filled with 0xdeadbeefdeadbeef in the prologue): a correct
// program never reads a word it did not write, so the output is the same,
// and a read before any write shows as the poison (2026-10-18: a frame
// home that one loop entry left unwritten read old return addresses).
func TestGoldenRunPoison(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	names := []string{"byref_home_loop", "byref_field_home", "byref_held", "byref_struct", "byref_enum", "var_alias", "value_semantics", "structs", "closures", "maps", "conc_scopes", "fault_unwind", "json_text", "tls_nistec", "http_server", "arg_slots"}
	for _, name := range names {
		dir := filepath.Join("..", "llvm", "testdata", "golden", name)
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := buildRunWith(t, dir, xotool.Options{Backend: xotool.BackendArm64, Env: []string{"XO_POISON_FRAMES=1", "XO_BACKEND_CACHE=off"}})
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != got.String() {
				t.Errorf("output differs from want.txt with XO_POISON_FRAMES=1\n--- want\n%s\n--- got\n%s", want, got)
			}
		})
	}
}

// TestMapBranch builds the Map goldens with XO_MAP_LOG=1, decision 0291's
// hybrid without branching (the default branches since 2026-10-22: a
// lists Map of 1024 or more entries written while shared forks its
// lists, and a fork its only holder writes 64 times goes back to them,
// which TestGoldenRun covers); map_branch exercises both forms, with
// removes, nested forks, the base written after its branches, Str keys
// and Sets.
func TestMapBranch(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	for _, name := range []string{"map_branch", "maps", "map_log_model", "map_log_sets", "map_log_iter", "map_inplace_copies", "set_hofs"} {
		dir := filepath.Join("..", "llvm", "testdata", "golden", name)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := buildRunWith(t, dir, xotool.Options{Backend: xotool.BackendArm64, Env: []string{"XO_MAP_LOG=1"}})
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != got.String() {
				t.Errorf("output differs from want.txt with XO_MAP_LOG=1\n--- want\n%s\n--- got\n%s", want, got)
			}
		})
	}
}

// TestGoldenRunSpill builds golden programs whose code has long straight
// blocks, multi-operand templates (the adc chains of cpu_prims and P-256,
// add_with_flag's adds and cset), and faults with the register allocator
// limited to a few registers (XO_ARM64_REGS), so most operands spill:
// every template must still get a distinct register for each spilled
// operand (compiler/arm64 emit.xo scratch_reg; 2026-10-16, before which
// the fourth spilled use, or a second spilled result, shared a scratch
// register with no error).
func TestGoldenRunSpill(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	names := []string{"cpu_prims", "tls_nistec", "crypto_prims", "overflow_add", "neg_overflow", "fault_unwind", "conc_scopes", "json_text", "maps", "closures", "arg_slots", "chain_pads"}
	for _, regs := range []string{"2", "4"} {
		for _, name := range names {
			dir := filepath.Join("..", "llvm", "testdata", "golden", name)
			if _, err := os.Stat(dir); err != nil {
				continue
			}
			regs, dir := regs, dir
			t.Run(regs+"/"+name, func(t *testing.T) {
				skipUnselectedArm64(t, dir)
				t.Parallel()
				got, err := buildRunWith(t, dir, xotool.Options{Backend: xotool.BackendArm64, Env: []string{"XO_ARM64_REGS=" + regs, "XO_BACKEND_CACHE=off"}})
				if err != nil {
					t.Fatalf("build: %v", err)
				}
				want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
				if err != nil {
					t.Fatal(err)
				}
				if string(want) != got.String() {
					t.Errorf("output differs from want.txt with XO_ARM64_REGS=%s\n--- want\n%s\n--- got\n%s", regs, want, got)
				}
			})
		}
	}
}

// TestGoldenRunIslands builds golden programs with the linker's branch
// reach made small (XO_BRANCH_REACH), so their calls go through branch
// island veneers (adrp x16, add x16, br x16) as a program past a bl's
// 128 MiB does, and runs them: code that hands a callee a value in x16
// or x17 (IP0, IP1, which a veneer may clobber) fails here. With
// XO_ARM64_REGS=4 too, so spilled objects are reloaded into x16 for a
// retain or release thunk's call (2026-11-07: `bl THUNK_x16` through a
// veneer released the veneer's address, a write into the code, in Azure
// 1's GCP compute/v0.alpha tests past 128 MB of text).
func TestGoldenRunIslands(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	names := []string{"closures", "maps", "json_text", "conc_scopes", "fault_unwind", "value_semantics", "structs", "str_ops_table", "http_server", "chain_pads"}
	for _, regs := range []string{"", "4"} {
		for _, name := range names {
			dir := filepath.Join("..", "llvm", "testdata", "golden", name)
			if _, err := os.Stat(dir); err != nil {
				continue
			}
			regs, dir := regs, dir
			reach := islandsReach
			if name == "http_server" {
				reach = islandsReachLarge
			}
			env := []string{"XO_BRANCH_REACH=" + reach, "XO_BACKEND_CACHE=off"}
			label := "reach/" + name
			if regs != "" {
				env = append(env, "XO_ARM64_REGS="+regs)
				label = "regs" + regs + "/" + name
			}
			t.Run(label, func(t *testing.T) {
				t.Parallel()
				got, err := buildRunWith(t, dir, xotool.Options{Backend: xotool.BackendArm64, Env: env})
				if err != nil {
					t.Fatalf("build: %v", err)
				}
				want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
				if err != nil {
					t.Fatal(err)
				}
				if string(want) != got.String() {
					t.Errorf("output differs from want.txt with %v\n--- want\n%s\n--- got\n%s", env, want, got)
				}
			})
		}
	}
}

// TestGoldenRunIslandsSplit is TestGoldenRunIslands through the default
// link, separately compiled: std's store linked with the program's own
// sections (_ptext on darwin, .text.xoprog on linux) past std's code,
// twice, so the second link starts from std's half (goldens outside the
// amd64 sample, which xotool builds whole). The program's far calls need islands of their own (2026-11-08:
// Azure 1's GCP compute/v0.alpha and aiplatform/v1 tests failed to link
// on darwin/arm64, `prog-darwin.0.o: branch out of range`, as only
// std's __text got islands).
func TestGoldenRunIslandsSplit(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	if xotool.WholeOnly() {
		t.Skip("every build is whole program (XO_TEST_SEPCOMP=0 or the backend cache off)")
	}
	for _, name := range []string{"structs", "value_semantics", "conc_scopes"} {
		dir := filepath.Join("..", "llvm", "testdata", "golden", name)
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			for _, round := range []string{"first", "from the half"} {
				// the round only keeps sharedBuild from reusing the first
				env := []string{"XO_BRANCH_REACH=" + islandsReach, "XO_TEST_ROUND=" + round}
				got, err := buildRunWith(t, dir, xotool.Options{Backend: xotool.BackendArm64, Env: env})
				if err != nil {
					t.Fatalf("%s build: %v", round, err)
				}
				if string(want) != got.String() {
					t.Errorf("%s: output differs from want.txt with %v\n--- want\n%s\n--- got\n%s", round, env, want, got)
				}
			}
		})
	}
}

// islandsReach is TestGoldenRunIslands' branch reach: under the goldens'
// code, so they get islands, and large enough that the islands of their
// far targets fit in the reach's eighth.
const islandsReach = "262144"

// islandsReachLarge is http_server's: its 2.2 MB of text (std/http with
// the TLS engine, ECH and std/hpke, 2026-11-15) needed 33096 bytes of
// islands at islandsReach, past the eighth (32768); at twice the reach it
// still gets islands everywhere past its first 512 KiB.
const islandsReachLarge = "524288"

// TestBinCacheLinkEnv: a link made under XO_BRANCH_REACH is not served
// to a build without it from the bin cache. The link's binary key held
// its flags and inputs but not the environment the linker reads
// (compiler/xo cache.xo link_env_key), and the islands' objects are the
// default build's, so TestGoldenRunIslands' islanded link was cached
// under the default link's key; TestDebugInfoSameCode's build with debug
// information then got it back, every program function calling through
// veneers (tiers 908 to 912, 2026-11-11: ten goldens, only in the full
// package run, after the islands subtests).
func TestBinCacheLinkEnv(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("arm64 hosts only")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	dir := filepath.Join("..", "llvm", "testdata", "golden", "value_semantics")
	cache := "XO_BIN_CACHE=" + t.TempDir()
	build := func(env ...string) []byte {
		t.Helper()
		res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64, Env: append([]string{cache, "XO_BACKEND_CACHE=off"}, env...)})
		if err != nil {
			t.Fatalf("build %v: %v", env, err)
		}
		if res.Dir != "" {
			d := res.Dir
			t.Cleanup(func() { os.RemoveAll(d) })
		}
		if res.Failed {
			t.Fatalf("build %v failed:\n%s", env, res.Output)
		}
		b, err := os.ReadFile(res.Binaries[xotool.Host()])
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	islands := build("XO_BRANCH_REACH=" + islandsReach)
	plain := build()
	if bytes.Equal(islands, plain) {
		t.Fatalf("the build without XO_BRANCH_REACH is the islanded link (%d bytes): the bin cache served it", len(plain))
	}
}

// TestNoPreemptPolls: with XO_PREEMPT_POLLS=off (`--no-preempt`, decision
// 0286 step 3's opt out for tight loop benchmarks) sieve's own loops have
// no preemption poll (no `_ppN` stub label, no xo_preempt_stub call);
// without it they have one.
// TestNoPreemptPolls: the native arm64 backend preempts by signal
// (decision 0318): no loop polls by default, and the unsafe range tables;
// XO_ASYNC_PREEMPT=0 brings the polls back (decision 0286 step 3), and
// XO_PREEMPT_POLLS=off removes them again.
func TestNoPreemptPolls(t *testing.T) {
	dir := filepath.Join(benchDir, "sieve")
	poll := regexp.MustCompile(`_pp[0-9]+\b`)
	full := asm(t, dir, "darwin")
	if def := ownFuncs(full); poll.MatchString(def) || strings.Contains(def, "xo_preempt_stub") {
		t.Fatalf("sieve's loops poll by default (decision 0318):\n%s", def)
	}
	if !strings.Contains(full, "_xo_unsafe_parts:") {
		t.Fatalf("no unsafe range tables by default (decision 0318)")
	}
	t.Setenv("XO_ASYNC_PREEMPT", "0")
	with := asm(t, dir, "darwin")
	if !poll.MatchString(ownFuncs(with)) {
		t.Fatalf("XO_ASYNC_PREEMPT=0: sieve's loops have no poll:\n%s", ownFuncs(with))
	}
	if strings.Contains(with, "_xo_unsafe_parts:") {
		t.Fatalf("XO_ASYNC_PREEMPT=0: the unsafe range tables are still there")
	}
	t.Setenv("XO_PREEMPT_POLLS", "off")
	without := ownFuncs(asm(t, dir, "darwin"))
	if poll.MatchString(without) || strings.Contains(without, "xo_preempt_stub") {
		t.Fatalf("XO_PREEMPT_POLLS=off: sieve's loops still poll:\n%s", without)
	}
}
