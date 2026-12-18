package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestCrashReport: a hardware fault (decision 0343) is reported on
// standard error by the runtime's crash handler (std/native/llrt
// crash.xo): the signal, the address, the registers, and the frames
// named from the program's DWARF, the faulting Xo frame's line first
// after the C function's; then the signal's default action ends the
// program, so its status is the signal's as before. XO_CRASH_REPORT=0
// leaves the old behavior: no report, the same signal. It runs on
// arm64 (darwin, linux) and on linux/amd64 with the amd64 backend, where
// the handler's flags and register layout differ (2026-11-12: it ran on
// arm64 only, and the SA_RESETHAND fix was checked on amd64 by hand).
func TestCrashReport(t *testing.T) {
	t.Parallel()
	if !native() && !crashAmd64() {
		t.Skip("the host is neither arm64 nor linux/amd64")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	for _, be := range crashBackends(t) {
		t.Run(be, func(t *testing.T) { testCrashReport(t, be) })
	}
}

// crashAmd64 reports a linux/amd64 host, where TestCrashReport builds
// with the amd64 backend.
func crashAmd64() bool {
	return runtime.GOARCH == "amd64" && runtime.GOOS == "linux"
}

// crashBackends are TestCrashReport's backends: tracebackBackends on
// arm64, amd64 and LLVM (when clang is there) on linux/amd64.
func crashBackends(t *testing.T) []string {
	if !crashAmd64() {
		return tracebackBackends(t)
	}
	bes := []string{"amd64"}
	if _, err := xotool.Clang(); err == nil {
		bes = append(bes, xotool.BackendLLVM)
	}
	return bes
}

func testCrashReport(t *testing.T, be string) {
	res, err := xotool.Build([]string{filepath.Join("testdata", "crash")}, xotool.Options{Backend: be})
	if err != nil || res.Failed {
		t.Fatalf("build: %v %v", err, res)
	}
	bin := res.Binaries[xotool.Host()]
	run := func(env ...string) (string, string, syscall.Signal) {
		cmd := testtmp.Guard(exec.Command(bin))
		cmd.Env = append(os.Environ(), env...)
		var outb, errb strings.Builder
		cmd.Stdout, cmd.Stderr = &outb, &errb
		_ = cmd.Run()
		ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
		if !ok || !ws.Signaled() {
			t.Fatalf("%v: want a signal, got %v\n%s", env, cmd.ProcessState, errb.String())
		}
		return outb.String(), errb.String(), ws.Signal()
	}
	out, got, sig := run("XO_CRASH_KIND=segv")
	if out != "before\n" || sig != syscall.SIGSEGV {
		t.Fatalf("segv: stdout %q, signal %v\n%s", out, sig, got)
	}
	for _, want := range []string{
		"fatal error: SIGSEGV: segmentation violation (code ",
		") at address 0x10\n",
		"\nregisters:\n",
		"\nframes: 0x",
		"\ntraceback:\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("segv: the report lacks %q:\n%s", want, got)
		}
	}
	// the C function (LLVM names it with its module's prefix; its file
	// and line from the C unit's debug information, decision 0446), then
	// poke at its call (the arm's line), the recursion, main
	// (an LLVM build keeps the adapter's xo_c_ thunk as a frame of its
	// own, with its line, between the C function and poke; Linux's LTO
	// inlines it into poke and the frame says [inlined])
	const loc = `( \([^)]*\))?`
	const thunk = `(  xo_c_\S+` + loc + `( \[inlined\])?\n)?`
	frames := regexp.MustCompile(`(?m)^  \S*crashc_write` + loc + `\n` + thunk + `  poke \(main\.xo:18\)\n  poke \(main\.xo:10\)\n  poke \(main\.xo:10\)\n  main \(main\.xo:59\)$`)
	if !frames.MatchString(got) {
		t.Errorf("segv: the traceback lacks the frames:\n%s", got)
	}
	if strings.Contains(got, "crash report faulted") {
		t.Errorf("segv: the handler ran twice:\n%s", got)
	}
	// the build information's line (decision 0354 stage 2)
	if !regexp.MustCompile(`\nbuild: xo \S+, \w+, \w+/\w+, id [0-9a-f]{24}, debug \(debug-contracts=on dbg=on error-args=on debug-info=\w+ profile-support=on trace-support=on( opt=O\d)?\)\npc 0x`).MatchString(got) {
		t.Errorf("segv: the report lacks the build line:\n%s", got)
	}
	if !strings.HasPrefix(got, "fatal error: SIGSEGV") {
		t.Errorf("segv: the report does not start with its first line:\n%s", got)
	}
	// xo dev symbolize (stage 3): the same traceback from the report's
	// frames and the binary alone
	symbolize(t, bin, got)
	// a C function the link may inline into poke (crashc_write_inl has no
	// noinline): with the C unit's debug information (decision 0446) the
	// report shows it either as its own frame with its file and line, or
	// as an inlined frame of poke; a Linux LLVM link's full LTO inlines
	// it (gotchas/linux-lto-inlines-c-frames.md), so there the inlined
	// form is required
	_, got, sig = run("XO_CRASH_KIND=inl")
	inl := regexp.MustCompile(`(?m)^  \S*crashc_write_inl \(crashc\.c:\d+\)( \[inlined\])?\n` + thunk + `  poke \(main\.xo:17\)\n  poke \(main\.xo:10\)$`)
	if sig != syscall.SIGSEGV || !inl.MatchString(got) {
		t.Errorf("inl: signal %v, the traceback lacks the C frame with its line:\n%s", sig, got)
	}
	if runtime.GOOS == "linux" && be == "llvm" && !strings.Contains(got, "[inlined]") {
		t.Errorf("inl: the Linux LLVM link inlines crashc_write_inl, want it as an inlined frame:\n%s", got)
	}
	// the trap instruction: brk on arm64 (SIGTRAP), ud2 on amd64 (SIGILL)
	_, got, sig = run("XO_CRASH_KIND=trap")
	trapSig, trapLine := syscall.SIGTRAP, "fatal error: SIGTRAP: trace trap (code "
	if runtime.GOARCH == "amd64" {
		trapSig, trapLine = syscall.SIGILL, "fatal error: SIGILL: illegal instruction (code "
	}
	if sig != trapSig || !strings.HasPrefix(got, trapLine) || strings.Contains(got, "crash report faulted") || !regexp.MustCompile(`crashc_trap(\.cold)?`+loc+`\n`+thunk+`  poke \(main\.xo:15\)\n`).MatchString(got) {
		t.Errorf("trap: signal %v\n%s", sig, got)
	}
	// a stack overflow in C: reported on the alternate signal stack, named
	// a stack overflow before the signal's line (a guard page hit is
	// SIGBUS on macOS, SIGSEGV on Linux)
	_, got, sig = run("XO_CRASH_KIND=overflow")
	if (sig != syscall.SIGSEGV && sig != syscall.SIGBUS) || !strings.HasPrefix(got, "fatal error: stack overflow\nfatal error: SIG") || !strings.Contains(got, "crashc_deep") {
		t.Errorf("overflow: signal %v\n%s", sig, got)
	}
	// unbounded Xo recursion on main's stack and on a task's
	for _, k := range []string{"xdeep", "xdeep_task"} {
		_, got, sig = run("XO_CRASH_KIND=" + k)
		if (sig != syscall.SIGSEGV && sig != syscall.SIGBUS) || !strings.HasPrefix(got, "fatal error: stack overflow\nfatal error: SIG") || !strings.Contains(got, "xdeep (main.xo:") {
			t.Errorf("%s: signal %v\n%s", k, sig, got)
		}
	}
	// a fault that is not on a guard page is not a stack overflow
	if _, got, _ = run("XO_CRASH_KIND=segv"); strings.Contains(got, "stack overflow") {
		t.Errorf("segv: reported as a stack overflow:\n%s", got)
	}
	// a fault in a task (a worker's fiber): its own frames
	_, got, sig = run("XO_CRASH_KIND=task")
	if sig != syscall.SIGSEGV || !strings.HasPrefix(got, "fatal error: SIGSEGV") || !regexp.MustCompile(`crashc_write`+loc+`\n`+thunk+`  poke \(main\.xo:18\)\n  poke \(main\.xo:10\)\n  poke \(main\.xo:10\)\n`).MatchString(got) {
		t.Errorf("task: signal %v\n%s", sig, got)
	}
	// faults in four tasks at once: one report with its frames, the
	// handler never run twice (SA_RESETHAND let a second thread's fault
	// end the process before the frames, 2026-11-12); five runs, as the
	// faults race
	for i := 0; i < 5; i++ {
		_, got, sig = run("XO_CRASH_KIND=tasks")
		if sig != syscall.SIGSEGV || strings.Count(got, "fatal error: SIGSEGV") != 1 || !strings.Contains(got, "\nframes: 0x") || !strings.Contains(got, "\ntraceback:\n") || strings.Contains(got, "crash report faulted") {
			t.Fatalf("tasks (run %d): signal %v\n%s", i, sig, got)
		}
	}
	// XO_CRASH_SLEEP=1: the process names its pid and holds a second after
	// phase 1 (for vmmap), then ends with the same signal; unset, it does not
	_, got, sig = run("XO_CRASH_KIND=segv", "XO_CRASH_SLEEP=1")
	if sig != syscall.SIGSEGV || !regexp.MustCompile(`(?m)^crash: holding for 1 s, pid [0-9]+$`).MatchString(got) {
		t.Errorf("XO_CRASH_SLEEP=1: signal %v, stderr:\n%s", sig, got)
	}
	// Without the hold, phase 2 follows phase 1 at once; with it, a second
	// passes between them. The pause is read from stderr's arrival times
	// (phase 1 ends with the frames line and a blank line, flushed; the
	// held run's "crash: holding" line comes next): the time from the last
	// byte of phase 1 (or of that line) to the first byte after it. Whole
	// run times measured it before: a 2 s run's noise on a loaded GitHub
	// arm64 runner exceeded the bound even as the best of three, a gap of
	// 620 ms where the hold was 1 s (task #2438, public CI run 50179551052;
	// earlier #2129, #2184). Each pair is measured alternately, the best of
	// three each.
	gapOf := func(env ...string) (time.Duration, string) {
		cmd := testtmp.Guard(exec.Command(bin))
		cmd.Env = append(os.Environ(), env...)
		w := &arrivals{}
		cmd.Stderr = w
		_ = cmd.Run()
		end := time.Now()
		return w.pauseAfter(crashPhase1End(w.String()), end), w.String()
	}
	var best, bestHeld time.Duration
	for try := 0; try < 3; try++ {
		took, errUnheld := gapOf("XO_CRASH_KIND=segv")
		tookHeld, _ := gapOf("XO_CRASH_KIND=segv", "XO_CRASH_SLEEP=1")
		// the unheld run's own stderr: the held run's holds by design, so
		// testing that one would always report "an unheld run held"
		if strings.Contains(errUnheld, "crash: holding") {
			t.Errorf("an unheld run held, stderr:\n%s", errUnheld)
			break
		}
		if try == 0 || took < best {
			best = took
		}
		if try == 0 || tookHeld < bestHeld {
			bestHeld = tookHeld
		}
	}
	// three quarters of the 1 s hold: a hold that ran anyway (with or
	// without its line) puts the same pause in both runs
	//
	// The check still has to catch a missing hold, so it is stated as its
	// own condition over a pair rather than inline: a hold granted to the
	// unheld run (the hook: XO_CRASH_SLEEP=1 on both sides) must make it
	// true.
	crashHoldsTooLong := func(unheld, held time.Duration) bool {
		return held-unheld < 750*time.Millisecond
	}
	t.Logf("phase 1 to phase 2: %v unheld, %v held (best of three each)", best, bestHeld)
	if crashHoldsTooLong(best, bestHeld) {
		t.Errorf("no XO_CRASH_SLEEP: phase 2 came %v after phase 1 unheld against %v held, a gap of %v, want at least 750ms", best, bestHeld, bestHeld-best)
	}
	// the hook: a 1 s hold on both sides is what a hold applied anyway looks
	// like, and it must be reported as holding, not pass
	var hooked, hookedHeld time.Duration
	for try := 0; try < 3; try++ {
		if d, _ := gapOf("XO_CRASH_KIND=segv", "XO_CRASH_SLEEP=1"); try == 0 || d < hooked {
			hooked = d
		}
		if d, _ := gapOf("XO_CRASH_KIND=segv", "XO_CRASH_SLEEP=1"); try == 0 || d < hookedHeld {
			hookedHeld = d
		}
	}
	if !crashHoldsTooLong(hooked, hookedHeld) {
		t.Errorf("the bound does not catch a hold applied anyway: both runs held, %v against %v, a gap of %v", hooked, hookedHeld, hookedHeld-hooked)
	}
	// XO_CRASH_FILE (decision 0520): the same report appended to the file
	// as well, both phases; a second crash appends to it
	cf := filepath.Join(t.TempDir(), "crash.txt")
	_, got, sig = run("XO_CRASH_KIND=segv", "XO_CRASH_FILE="+cf)
	if b, err := os.ReadFile(cf); err != nil || sig != syscall.SIGSEGV || string(b) != got || !strings.Contains(got, "\ntraceback:\n") {
		t.Errorf("XO_CRASH_FILE: signal %v, %v; the file:\n%s\nstderr:\n%s", sig, err, b, got)
	}
	_, got2, _ := run("XO_CRASH_KIND=trap", "XO_CRASH_FILE="+cf)
	if b, _ := os.ReadFile(cf); string(b) != got+got2 {
		t.Errorf("XO_CRASH_FILE: a second report is not appended:\n%s", b)
	}
	// off: no report, the same signal
	_, got, sig = run("XO_CRASH_KIND=segv", "XO_CRASH_REPORT=0")
	if got != "" || sig != syscall.SIGSEGV {
		t.Errorf("XO_CRASH_REPORT=0: signal %v, stderr:\n%s", sig, got)
	}
}

// symbolize checks that `xo dev symbolize BIN` names report's frames as
// the report's own traceback does.
func symbolize(t *testing.T, bin, report string) {
	t.Helper()
	i := strings.Index(report, "traceback:\n")
	if i < 0 {
		t.Errorf("symbolize: the report has no traceback:\n%s", report)
		return
	}
	want := report[i:]
	// the report without its traceback: what phase 1 alone leaves
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, "dev", "symbolize", bin))
	cmd.Stdin = strings.NewReader(report[:i])
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != want {
		t.Errorf("xo dev symbolize: %v\n%s\nwant:\n%s", err, out, want)
	}
}

// TestCrashFileFault: XO_CRASH_FILE (decision 0520) also takes the
// report of a fault nothing caught (fault.xo exit): the "fault:" line
// standard error gets, and with XO_TRACEBACK=1 its frames. Unset, no
// file is made.
func TestCrashFileFault(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	res, err := xotool.Build([]string{filepath.Join("..", "llvm", "testdata", "golden", "abs_fault")}, xotool.Options{Backend: "arm64"})
	if err != nil || res.Failed {
		t.Fatalf("build: %v %v", err, res)
	}
	bin := res.Binaries[xotool.Host()]
	dir := t.TempDir()
	run := func(env ...string) string {
		cmd := testtmp.Guard(exec.Command(bin))
		cmd.Env = append(os.Environ(), env...)
		var errb strings.Builder
		cmd.Stderr = &errb
		err := cmd.Run()
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 70 {
			t.Fatalf("%v: want exit 70, got %v\n%s", env, err, errb.String())
		}
		return errb.String()
	}
	cf := filepath.Join(dir, "fault.txt")
	got := run("XO_CRASH_FILE="+cf, "XO_TRACEBACK=1")
	b, err := os.ReadFile(cf)
	// (standard error also names the crash bundle, which the file does not)
	if err != nil || string(b) != noBundle(got) || !strings.HasPrefix(got, "fault: integer overflow: abs(") || !strings.Contains(got, "main (main.xo:") {
		t.Errorf("XO_CRASH_FILE: %v; the file:\n%s\nstderr:\n%s", err, b, got)
	}
	// XO_CRASH_DIR names where the crash bundle goes (toolchain 11.2), and
	// XO_CRASH_DIR=off writes none and prints no line (task #738 follow-up:
	// a bundle per fault is the default, so there is a way to turn it off)
	bd := t.TempDir()
	got = run("XO_CRASH_DIR=" + bd)
	if m, _ := filepath.Glob(filepath.Join(bd, "*.xocrash")); len(m) != 1 || !strings.Contains(got, "crash bundle: "+m[0]+"\n") {
		t.Errorf("XO_CRASH_DIR=%s: bundles %v, stderr:\n%s", bd, m, got)
	}
	got = run("XO_CRASH_DIR=off")
	if strings.Contains(got, "crash bundle:") {
		t.Errorf("XO_CRASH_DIR=off: stderr names a bundle:\n%s", got)
	}
	if m, _ := filepath.Glob(filepath.Join(bd, "*.xocrash")); len(m) != 1 {
		t.Errorf("XO_CRASH_DIR=off: a bundle was written: %v", m)
	}
	_ = run()
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Errorf("unset XO_CRASH_FILE made a file: %v", ents)
	}
}

// arrivals: a process's stderr with the time each read of it arrived.
type arrivals struct {
	mu   sync.Mutex
	b    []byte
	ends []int
	at   []time.Time
}

func (a *arrivals) Write(p []byte) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.b = append(a.b, p...)
	a.ends = append(a.ends, len(a.b))
	a.at = append(a.at, time.Now())
	return len(p), nil
}

func (a *arrivals) String() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return string(a.b)
}

// pauseAfter: from the arrival of byte off-1 to the arrival of the first
// byte at or past off (end when none came); 0 when off is not a boundary
// reached.
func (a *arrivals) pauseAfter(off int, end time.Time) time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if off <= 0 {
		return 0
	}
	for i, e := range a.ends {
		if e < off {
			continue
		}
		if e > off {
			// phase 2's first bytes came in the same read as phase 1's last
			return 0
		}
		if i+1 < len(a.at) {
			return a.at[i+1].Sub(a.at[i])
		}
		return end.Sub(a.at[i])
	}
	return 0
}

// crashPhase1End: the offset just past phase 1 of a crash report (its
// frames line and the blank line after it) and past a "crash: holding"
// line that follows; 0 when there is no frames line.
func crashPhase1End(s string) int {
	i := strings.Index(s, "\nframes:")
	if i < 0 {
		return 0
	}
	j := strings.Index(s[i:], "\n\n")
	if j < 0 {
		return 0
	}
	off := i + j + 2
	if strings.HasPrefix(s[off:], "crash: holding") {
		if k := strings.IndexByte(s[off:], '\n'); k >= 0 {
			off += k + 1
		}
	}
	return off
}
