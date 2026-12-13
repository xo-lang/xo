package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// debugProg is xo debug's golden program: sum's loop inlined into main,
// a struct argument, four turns of the loop.
const debugProg = `struct Point {
  x: Int
  y: Int
}

fn sum(p: Point, n: Int) -> Int {
  var total = 0
  for i in 0..n {
    total += p.x * i + p.y
  }
  total
}

fn main(os: Os) {
  let n = os.env.args().len() + 4
  let p = Point{x: n * 2, y: 7}
  let t = sum(p, n)
  os.stdio.println("sum ${t}")
}
`

// debugFact is stage 3's: a call that is not inlined (recursion).
const debugFact = `fn fact(n: Int) -> Int {
  if n <= 1 {
    return 1
  }
  let r = fact(n - 1)
  n * r
}

fn main(os: Os) {
  let n = os.env.args().len() + 3
  let f = fact(n)
  os.stdio.println("fact ${f}")
}
`

// debugBatch builds src as main.xo with the arm64 backend and runs it
// under xo debug --batch with cmds: its standard output, skipping the
// test when this xo cannot control a process.
func debugBatch(t *testing.T, src string, cmds []string) string {
	t.Helper()
	return debugBatchOn(t, debugBackend(), src, cmds)
}

// debugBatchOn is debugBatch with the backend be.
func debugBatchOn(t *testing.T, be, src string, cmds []string) string {
	t.Helper()
	return debugBatchFlags(t, be, src, nil, cmds)
}

// debugBatchFlags is debugBatchOn with more build flags; with flags
// "src", xo debug is given the program's directory and builds it itself.
func debugBatchFlags(t *testing.T, be, src string, flags []string, cmds []string) string {
	t.Helper()
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	dir := writeFiles(t, map[string]string{"main.xo": src})
	prog := dir
	if len(flags) != 1 || flags[0] != "src" {
		res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: be, Out: filepath.Join(t.TempDir(), "prog"), Flags: flags}))
		if err != nil || res.Failed {
			t.Fatalf("build: %v %s", err, res.Output)
		}
		prog = res.Binaries[xotool.Host()]
	}
	var out, errb bytes.Buffer
	args := []string{"debug", "--batch"}
	for _, c := range cmds {
		args = append(args, "-c", c)
	}
	code := runXo(t, append(args, prog), &out, &errb)
	got := out.String()
	if strings.Contains(got+errb.String(), "task_for_pid") {
		// an xo built by a seed older than --entitlement (xotool
		// debuggerArgs) for a program without get-task-allow
		t.Skipf("this xo cannot control the program (entitlements, Developer Mode):\n%s%s", got, errb.String())
	}
	if code != 0 {
		t.Fatalf("xo debug: exit %d\n%s%s", code, got, errb.String())
	}
	return got
}

// wantAll reports each of wants missing from got.
func wantAll(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

// TestDebugBatch runs a native program under `xo debug --batch` (decision
// 0253 stage 2, macOS arm64): a breakpoint in a loop, its locals, a field,
// the backtrace through the inlined frame, each of the four stops with the
// loop's values, then the program's exit.
// debugLaunches: whether xo debug starts programs on this machine
// (decision 0253: macOS arm64 at stage 2, Linux arm64 and amd64 at
// stage 6, FreeBSD arm64 and amd64 with task #640).
func debugLaunches() bool {
	if runtime.GOOS == "linux" {
		return runtime.GOARCH == "arm64" || runtime.GOARCH == "amd64"
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "freebsd" {
		return runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"
	}
	return runtime.GOOS == "darwin" && (runtime.GOARCH == "arm64" || runtime.GOARCH == "amd64")
}

// debugBackend: the native backend of this machine's programs (xo
// build --backend: arm64, or amd64 on x86_64 Linux and Windows).
func debugBackend() string {
	if runtime.GOARCH == "amd64" {
		return "amd64"
	}
	return xotool.BackendArm64
}

func TestDebugBatch(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugProg, []string{"b main.xo:9", "run", "locals", "p p.x", "bt", "c", "p total", "p i", "c", "c", "c", "threads"})
	for _, want := range []string{
		"breakpoint 1: 0x",
		"(xo) run\nstopped at breakpoint 1: 0x",
		" sum [inlined] at main.xo:9\n(xo) locals\np = Point{x: 8, y: 7}\nn = 4\ntotal = 0\ni = 0\n",
		"(xo) p p.x\np.x = 8\n",
		" main at main.xo:17\n",
		"(xo) p total\ntotal = 7\n(xo) p i\ni = 1\n",
		"(xo) c\nthe program exited with status 0\n",
		"(xo) threads\nno threads (the program is not stopped)\n",
		"sum 76\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if n := strings.Count(got, "stopped at breakpoint 1:"); n != 4 {
		t.Errorf("%d stops at the breakpoint, want 4 (one a turn of the loop):\n%s", n, got)
	}
}

// debugStrProg has a literal, a heap Str and a view of it (task #546).
const debugStrProg = `fn main(os: Os) {
  let lit = if os.env.args().len() > 5 { "many" } else { "a \"literal\"" }
  let heap = "n=${os.env.args().len() + 4}"
  let part = heap[0..2]
  os.stdio.println("${lit} ${heap} ${part}")
}
`

// debugConstStrProg binds string literals (task #754): their words are
// made again at each use, so no register or slot holds them.
const debugConstStrProg = `fn show(os: Os, s: Str) {
  os.stdio.println(s)
}

fn main(os: Os) {
  let k = "const text"
  let n = 41
  show(os, k)
  show(os, "${n} ${k}")
}
`

// tracebackConstStrProg faults in main with k, a string literal local,
// live at the fault.
const tracebackConstStrProg = `fn main(os: Os) {
  let k = "const text"
  let xs = [1, 2]
  let i = os.env.args().len() + 2
  os.stdio.println(k)
  os.stdio.println("${xs[i]}")
}
`

// TestTracebackConstStr checks that XO_TRACEBACK=locals shows a string
// literal local as its text on the arm64 and LLVM backends of the default
// (separately compiled) darwin build (task #548, decision 0751): it showed
// <unavailable>, the literal's address undescribed there.
func TestTracebackConstStr(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("macOS arm64: where the default build describes no data address")
	}
	for _, be := range []string{debugBackend(), xotool.BackendLLVM} {
		t.Run(be, func(t *testing.T) {
			setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
			dir := writeFiles(t, map[string]string{"main.xo": tracebackConstStrProg})
			res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: be, Out: filepath.Join(t.TempDir(), "prog")}))
			if err != nil || res.Failed {
				t.Fatalf("build: %v %s", err, res.Output)
			}
			cmd := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()]))
			cmd.Env = append(os.Environ(), "XO_TRACEBACK=locals")
			var errb bytes.Buffer
			cmd.Stderr = &errb
			_ = cmd.Run()
			wantAll(t, errb.String(), "fault: index 2 out of range", `k = "const text"`)
		})
	}
}

// TestDebugConstStr checks that a local bound to a string literal prints
// as its text on the arm64 and LLVM backends (task #754): it printed
// <optimized out>, the literal having no DWARF location.
func TestDebugConstStr(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	for _, be := range []string{debugBackend(), xotool.BackendLLVM} {
		t.Run(be, func(t *testing.T) {
			got := debugBatchOn(t, be, debugConstStrProg, []string{"b main.xo:9", "run", "p k", "p n", "c"})
			for _, want := range []string{
				"(xo) p k\nk = \"const text\"\n",
				"(xo) p n\nn = 41\n",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("no %q in:\n%s", want, got)
				}
			}
		})
	}
}

// TestDebugStr checks that xo debug shows a Str as its quoted text, not
// its fields (Str{obj: 0x..., len: 3}; task #546, the owner's 0.51.1
// evaluation): a literal in rodata, a heap string, and a view (decision
// 0330's len | off << 32).
func TestDebugStr(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugStrProg, []string{"b main.xo:5", "run", "p lit", "p heap", "p part", "c"})
	for _, want := range []string{
		"(xo) p lit\nlit = \"a \\\"literal\\\"\"\n",
		"(xo) p heap\nheap = \"n=4\"\n",
		"(xo) p part\npart = \"n=\"\n",
		"a \"literal\" n=4 n=\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

// debugFaultProg faults (an index out of range) in work, two calls below
// main, with locals live at the fault.
const debugFaultProg = `fn work(n: Int, label: Str) -> Int {
  let xs = [1, 2, 3]
  let doubled = n * 2
  let v = xs[n]
  "${label}${doubled + v}".len()
}

fn main(os: Os) {
  let n = os.env.args().len() + 6
  let r = work(n, "lbl")
  os.stdio.println("r ${r}")
}
`

// TestDebugFault checks that a fault no task.isolate catches stops the
// program under xo debug where it was raised, with its message and the
// faulting frame selected, before the runtime prints it and exits with
// status 70 (task #245, the owner's v0.51.1 evaluation: the program
// printed its traceback and exited, so its locals were gone); continue
// then lets it exit as it would have.
func TestDebugFault(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugFaultProg, []string{"run", "p n", "p label", "p xs", "bt", "c"})
	wantAll(t, got,
		"stopped at a fault: ",
		" at main.xo:4:",
		" work at main.xo:4\n",
		"(xo) p n\nn = 6\n",
		"(xo) p label\nlabel = \"lbl\"\n",
		"(xo) p xs\nxs = [1, 2, 3]\n",
		"the program exited with status 70",
	)
}

// debugIsolateProg faults in work under task.isolate, which catches it:
// the program goes on and ends with status 0.
const debugIsolateProg = `use std/task

fn work(n: Int) -> Int {
  let xs = [1, 2, 3]
  xs[n]
}

fn main(os: Os) {
  let n = os.env.args().len() + 6
  let r = task.isolate(fn() -> Int ! () { work(n) })
  os.stdio.println("caught ${r.is_err()}")
}
`

// TestDebugFaultCaught checks that a fault task.isolate catches does not
// stop the program (task #245): the raise trap runs past it.
func TestDebugFaultCaught(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugIsolateProg, []string{"run"})
	wantAll(t, got, "caught true", "the program exited with status 0")
	if strings.Contains(got, "stopped at a fault") {
		t.Errorf("a caught fault stopped the program:\n%s", got)
	}
}

// debugFloatProg keeps two Float locals in vector registers at line 4
// and a Float literal's binding (half) in main.
const debugFloatProg = `fn scale(x: Float, k: Float) -> Float {
  let y = x * k
  let z = y + 0.25
  z * y
}

fn main(os: Os) {
  let n = Float(os.env.args().len())
  let half = 0.5
  let r = scale(n + 1.25, n + 2.0) * half
  os.stdio.println("r ${r} ${half}")
}
`

// TestDebugFloatLocals checks that a Float in a vector register prints
// (task #245: every one was "<unreadable: register N>", since the
// debugger read only the general registers).
func TestDebugFloatLocals(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugFloatProg, []string{"b main.xo:4", "run", "p y", "p z", "b main.xo:11", "c", "p half", "c"})
	wantAll(t, got, "(xo) p y\ny = 2.5\n", "(xo) p z\nz = 2.75\n", "(xo) p half\nhalf = 0.5\n", "r 3.4375 0.5")
}

// debugSplitInlineProg's total is inlined into main with its code split
// (main's own code scheduled between its rows), so a breakpoint at line
// 18 has addresses in more than one inlined_subroutine entry of the call.
const debugSplitInlineProg = `struct Order {
  id: Int
  qty: Int
  price: Float
  name: Str
}

fn total(orders: List[Order], tax: Float) -> Float {
  var sum = 0.0
  var count = 0
  for o in orders {
    let line = Float(o.qty) * o.price
    sum = sum + line
    count += 1
  }
  let taxed = sum * (1.0 + tax)
  let label = "n=${count}"
  let rounded = Float(Int(taxed * 100.0)) / 100.0
  rounded + Float(label.len()) * 0.0
}

fn main(os: Os) {
  let base = os.env.args().len()
  let orders = [Order{id: 1, qty: 2 + base, price: 1.5, name: "a"}, Order{id: 2, qty: 3, price: 2.25, name: "bb"}]
  let tax = 0.08
  let t = total(orders, tax)
  let msg = "total ${t}"
  os.stdio.println(msg)
  os.stdio.println("${orders.len()} ${base}")
}
`

// TestDebugSplitInline checks that a pc in a later entry of a split
// inlined call sees the callee's variables (task #245: the second stop at
// line 18 printed "no variables", since only the first entry held them).
// Both builds: std compiled apart (decision 0388, the default when std's
// variant is cached) and the whole program (XO_SEPCOMP=0, what a cache
// miss builds; task #1149: there label's length word lived only in its
// zero-extended copy after Str.len, so it showed len: <optimized out>).
func TestDebugSplitInline(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	for _, sep := range []string{"1", "0"} {
		t.Run("sepcomp="+sep, func(t *testing.T) {
			setenv(t, "XO_SEPCOMP", sep)
			got := debugBatch(t, debugSplitInlineProg, []string{"b main.xo:18", "run", "p label", "c", "p label", "locals", "c"})
			if n := strings.Count(got, "(xo) p label\nlabel = \"n=2\"\n"); n != 2 {
				t.Errorf("label printed %d times, want 2 (one per stop at line 18):\n%s", n, got)
			}
			if strings.Contains(got, "no variables") {
				t.Errorf("a stop in the inlined call found no variables:\n%s", got)
			}
			wantAll(t, got, "total 10.53")
		})
	}
}

// TestDebugTimeout checks --timeout: a program that never stops is ended
// at the bound and the session goes on, so a batch run cannot hang
// (decision 0253; a session at a killed program's end once waited forever,
// gotchas/ptrace-leader-reaped-last.md).
func TestDebugTimeout(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	dir := writeFiles(t, map[string]string{"main.xo": "fn main(os: Os) {\n  os.clock.sleep(1h)\n}\n"})
	res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: debugBackend(), Out: filepath.Join(t.TempDir(), "prog")}))
	if err != nil || res.Failed {
		t.Fatalf("build: %v %s", err, res.Output)
	}
	prog := res.Binaries[xotool.Host()]
	var out, errb bytes.Buffer
	start := time.Now()
	code := runXo(t, []string{"debug", "--batch", "--timeout=1s", "-c", "run", "-c", "threads", prog}, &out, &errb)
	got := out.String()
	if strings.Contains(got+errb.String(), "task_for_pid") {
		t.Skipf("this xo cannot control the program (entitlements, Developer Mode):\n%s%s", got, errb.String())
	}
	if code != 0 {
		t.Fatalf("xo debug: exit %d\n%s%s", code, got, errb.String())
	}
	wantAll(t, got,
		"(xo) run\nno stop within 1000 ms (--timeout): the program was ended\n",
		"(xo) threads\nno threads (the program is not stopped)\n",
	)
	if d := time.Since(start); d > 30*time.Second {
		t.Errorf("the session took %v with --timeout=1s", d)
	}
	var e2 bytes.Buffer
	if code := runXo(t, []string{"debug", "--batch", "--timeout=soon", "-c", "run", prog}, &out, &e2); code != 2 || !strings.Contains(e2.String(), "--timeout takes a duration") {
		t.Errorf("--timeout=soon: exit %d, %s", code, e2.String())
	}
}

// TestDebugStep is stage 3 (decision 0253): next over an inlined call
// and by lines (and stopped by a breakpoint in the call it runs over),
// step into an inlined call and a real one, finish out of
// an inlined call (its caller's frame selected, the result in a local)
// and out of each recursive call, the stack pointer telling the frames
// apart.
func TestDebugStep(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs native programs")
	}
	got := debugBatch(t, debugProg, []string{"b main.xo:15", "run", "n", "n", "d 1", "b main.xo:9", "c", "s", "s", "p total", "finish", "locals", "c"})
	wantAll(t, got,
		"(xo) n\n0x", " main at main.xo:16\n(xo) n\n0x", " main at main.xo:17\n(xo) d 1\n",
		"(xo) s\n0x", " sum [inlined] at main.xo:8\n(xo) s\n0x", " sum [inlined] at main.xo:9\n(xo) p total\ntotal = 7\n",
		"(xo) finish\n0x", " main at main.xo:18\n(xo) locals\n", "t = 76\n",
		"the program exited with status 0\n", "sum 76\n")
	got = debugBatch(t, debugFact, []string{"b main.xo:11", "run", "s", "p n", "n", "d 1", "b fact", "n", "p n", "c", "p n", "d 2", "finish", "p n", "locals", "finish", "p n", "finish", "c"})
	wantAll(t, got,
		"(xo) s\n0x", " fact at main.xo:2\n(xo) p n\nn = 3\n(xo) n\n0x", " fact at main.xo:5\n",
		// a breakpoint in the call next runs over stops it
		"(xo) n\nstopped at breakpoint 2: 0x", " fact at main.xo:2\n(xo) p n\nn = 2\n",
		"(xo) p n\nn = 1\n(xo) d 2\n",
		"(xo) finish\n0x", " fact at main.xo:6\n(xo) p n\nn = 2\n(xo) locals\nn = 2\nr = 1\n",
		" fact at main.xo:6\n(xo) p n\nn = 3\n(xo) finish\n0x", " main at main.xo:11\n",
		"the program exited with status 0\n", "fact 6\n")
	// the last finish, in order: its stop is main, the caller, even when
	// the return address is the first instruction of the call inlined
	// after fact (FreeBSD amd64 named prelude.llrt_concat_int there,
	// task #1133; compiler/debug finish_test.xo tests the choice); the
	// line is the call's (arm64) or, when the return address starts the
	// next line's code, that line (linux/amd64: main.xo:12)
	if !regexp.MustCompile(`n = 3\n\(xo\) finish\n0x[0-9a-f]+ main at main\.xo:1[12]\n`).MatchString(got) {
		t.Errorf("the last finish does not stop in main:\n%s", got)
	}
}

// debugTasks has, at the breakpoint in its third task, one task asleep
// inside a Mutex it holds and one blocked on that Mutex (the program of
// TestDump).
const debugTasks = `fn main(os: Os) {
  let m = Mutex[Int].new(0)
  let held = Chan[Int].new(cap: 1)
  scope s {
    s.spawn(fn() {
      m.with(fn(var v) {
        held.send(1)
        os.clock.sleep(1h)
        v += 1
      })
    })
    s.spawn(fn() {
      let _ = held.recv()
      m.with(fn(v) { v })
    })
    s.spawn(fn() {
      os.clock.sleep(200ms)
      os.stdio.println("mark")
    })
  }
}
`

// TestDebugTasks checks decision 0253 stage 4 on a live program: tasks
// lists the task tree from the runtime's records as xo dump does, task N
// selects a blocked task's frame in the program's code (its fiber's
// stack), and locals and print read it there.
func TestDebugTasks(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugTasks, []string{"break main.xo:18", "run", "tasks", "task 2", "print v", "task 3 bt", "task 4"})
	wantAll(t, got,
		"(xo) tasks\nmain (task 1): in scope\n  scope: waiting for its tasks\n    task 2 (spawned at main.xo:5): blocked in sleep at main.xo:8\n    task 3 (spawned at main.xo:12): blocked in Mutex.with at main.xo:14\n    task 4 (spawned at main.xo:16): running\n",
		"(xo) task 2\ntask 2 (spawned at main.xo:5): blocked in sleep at main.xo:8\n* #",
		"main.fn1.fn4 at main.xo:8\n(xo) print v\nv = 0\n",
		"mutex.lock_body at mutex.xo:",
		"main.fn2 at main.xo:14\n",
		// the running task: on the stopped thread, at the breakpoint
		"(xo) task 4\ntask 4 (spawned at main.xo:16): running\n* #0 0x",
		"main.fn3 at main.xo:18\n",
	)
}

// debugScopes: task 2 waits in receive in the body of a scope it opened, so
// the walk lists it "in scope" and the wait under the scope (task #1095)
const debugScopes = `fn main(os: Os) {
  let ch = Chan[Int].new(cap: 1)
  scope s {
    s.spawn(fn() {
      scope inner {
        inner.spawn(fn() {
          os.clock.sleep(200ms)
          os.stdio.println("mark")
        })
        let _ = ch.recv()
      }
    })
  }
}
`

// TestDebugTaskInScope checks task N bt of a task and of main "in scope"
// (task #1095): the stack is the deepest scope body's, where it waits. Before,
// both were "no stack of it can be read", and a hang inside a scope (#917's
// h2 pump) needed gdb.
func TestDebugTaskInScope(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugScopes, []string{"break main.xo:8", "run", "tasks", "task 2 bt", "task 1 bt"})
	wantAll(t, got,
		"    task 2 (spawned at main.xo:4): in scope\n      scope: blocked in receive at main.xo:10\n",
		"(xo) task 2 bt\ntask 2 (spawned at main.xo:4): in scope\n",
		" at main.xo:10\n",
		"(xo) task 1 bt\nmain (task 1): in scope\n",
		"main at main.xo:",
	)
	if strings.Contains(got, "no stack of it can be read") {
		t.Errorf("an in scope task's stack was not read:\n%s", got)
	}
}

// debugHung: two tasks hung in a read whose peer never writes, one with a
// deadline an hour away (its descriptor's timer) and one with none
// (task #1095)
const debugHung = `fn main(os: Os) {
  let clock = os.clock
  let l = os.net.listen("127.0.0.1:0") ?? _ => return
  let addr = l.addr()
  let a = os.net.dial(addr) ?? _ => return
  let b = os.net.dial(addr) ?? _ => return
  // held: the peers stay open and never write
  let sa = l.accept() ?? _ => return
  let sb = l.accept() ?? _ => return
  b.set_read_deadline(clock, Some(clock.now() + 1h))
  scope s {
    s.spawn(fn() {
      // hung: no deadline
      a.read(64).ignore_err("never ends")
    })
    s.spawn(fn() {
      b.read(64).ignore_err("never ends")
    })
    s.spawn(fn() {
      clock.sleep(300ms)
      os.stdio.println("mark")
    })
  }
  sa.close()
  sb.close()
}
`

// TestDebugPoller checks the poller command (task #1095): the timer heap,
// earliest first, with the task each timer's park wakes, and the tasks
// waiting on the network with their deadline or none, the view a hang in
// poll.pd_wait_ctx (#917) needed /proc and gdb for.
func TestDebugPoller(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugHung, []string{"break main.xo:21", "run", "poller"})
	wantAll(t, got,
		"(xo) poller\ntimers: ",
		", blocked in network I/O at main.xo:17\n",
		"network waiters: 2\n",
		", blocked in network I/O at main.xo:14: no deadline: only readiness, a kick or a cancel wakes it\n",
		", blocked in network I/O at main.xo:17: deadline +",
	)
}

// TestDebugAttach checks `xo debug -p PID PROG` (decision 0253 stage 4):
// attached to debugTasks running on its own (ASLR on: the slide is
// found from its threads), tasks and task read its records, and after
// the session the program runs on (detached, not killed).
func TestDebugAttach(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug attaches on macOS, Linux, FreeBSD and Windows (decision 0253 stages 4 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	dir := writeFiles(t, map[string]string{"main.xo": debugTasks})
	res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: debugBackend(), Out: filepath.Join(t.TempDir(), "prog")}))
	if err != nil || res.Failed {
		t.Fatalf("build: %v %s", err, res.Output)
	}
	prog := res.Binaries[xotool.Host()]
	p := exec.Command(prog)
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- p.Wait() }()
	defer func() {
		p.Process.Kill()
		<-exited
	}()
	// attached until both tasks are blocked (its output is buffered in a
	// pipe, so it cannot say when); each attach leaves it running
	var got string
	for try := 0; ; try++ {
		var stdout, stderr bytes.Buffer
		code := runXo(t, []string{"debug", "-p", strconv.Itoa(p.Process.Pid), "--batch", "-c", "tasks", "-c", "task 2", "-c", "print v", prog}, &stdout, &stderr)
		got = stdout.String()
		if strings.Contains(got+stderr.String(), "task_for_pid") || strings.Contains(got+stderr.String(), "ptrace_scope") {
			t.Skipf("this xo cannot control the program (entitlements, Developer Mode):\n%s%s", got, stderr.String())
		}
		if code == 0 && strings.Contains(got, "blocked in Mutex.with") {
			break
		}
		if try == 20 {
			t.Fatalf("xo debug -p: exit %d\n%s%s", code, got, stderr.String())
		}
		time.Sleep(250 * time.Millisecond)
	}
	wantAll(t, got,
		"(xo) attach "+strconv.Itoa(p.Process.Pid)+"\nattached to process "+strconv.Itoa(p.Process.Pid)+" (",
		"threads, every one stopped; slide 0x",
		"    task 2 (spawned at main.xo:5): blocked in sleep at main.xo:8\n    task 3 (spawned at main.xo:12): blocked in Mutex.with at main.xo:14\n",
		"main.fn1.fn4 at main.xo:8\n(xo) print v\nv = 0\n",
	)
	select {
	case err := <-exited:
		t.Errorf("the program did not survive the detach: %v", err)
		exited <- err
	default:
	}
}

// debugSpinInScope: main runs its own code in a scope while its child
// is parked (task #2127)
const debugSpinInScope = `fn spin(n: Int) -> Int {
  var x = 0
  for i in 0..n {
    x = (x * 31 + i) % 1000003
  }
  x
}

fn main(os: Os) {
  let ch = Chan[Int].new()
  scope s {
    s.spawn_background(fn() {
      let _ = ch.recv()
    })
    var t = 0
    while true {
      t += spin(1000000)
      if t < 0 {
        break
      }
    }
    os.stdio.println("${t}")
  }
}
`

// TestDebugAttachRunningMain (task #2127): attached to a program whose
// main runs in a scope (a busy xo build, pid 21928, 2026-12-13), tasks
// listed main as "in scope" and task 1 said no stack could be read, which
// read as a hang at exit. Main is running, and task 1 bt gives the
// frames of the thread on its fiber.
func TestDebugAttachRunningMain(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug attaches on macOS, Linux, FreeBSD and Windows (decision 0253 stages 4 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	dir := writeFiles(t, map[string]string{"main.xo": debugSpinInScope})
	res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: debugBackend(), Out: filepath.Join(t.TempDir(), "prog")}))
	if err != nil || res.Failed {
		t.Fatalf("build: %v %s", err, res.Output)
	}
	prog := res.Binaries[xotool.Host()]
	p := exec.Command(prog)
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- p.Wait() }()
	defer func() {
		p.Process.Kill()
		<-exited
	}()
	var got string
	for try := 0; ; try++ {
		var stdout, stderr bytes.Buffer
		code := runXo(t, []string{"debug", "-p", strconv.Itoa(p.Process.Pid), "--batch", "-c", "tasks", "-c", "task 1 bt", prog}, &stdout, &stderr)
		got = stdout.String()
		if strings.Contains(got+stderr.String(), "task_for_pid") || strings.Contains(got+stderr.String(), "ptrace_scope") {
			t.Skipf("this xo cannot control the program (entitlements, Developer Mode):\n%s%s", got, stderr.String())
		}
		if code == 0 && strings.Contains(got, "blocked in receive") {
			break
		}
		if try == 20 {
			t.Fatalf("xo debug -p: exit %d\n%s%s", code, got, stderr.String())
		}
		time.Sleep(250 * time.Millisecond)
	}
	wantAll(t, got,
		"main (task 1): running (in a scope)\n  scope: running\n",
		"(xo) task 1 bt\nmain (task 1): running (in a scope)\n",
		"main at main.xo:",
	)
	if strings.Contains(got, "no stack of it can be read") {
		t.Errorf("a running main's stack was not read:\n%s", got)
	}
}

// TestDebugWindowsUnwindData: a windows/amd64 program built on any host
// has .pdata that xo debug's unwinder reads (decision 0253 stage 6: a PE
// has no .eh_frame): every RUNTIME_FUNCTION in order, its UNWIND_INFO's
// operations known and inside the prolog, and each function unwinding
// from the end of its prolog (xo dev debug --unwind-check), so a change
// to the x86 emitter's unwind codes fails on the Mac, not only on the
// Windows host.
func TestDebugWindowsUnwindData(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a windows/amd64 program")
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	dir := writeFiles(t, map[string]string{"main.xo": debugTasks})
	exe := filepath.Join(t.TempDir(), "prog")
	var stdout, stderr bytes.Buffer
	if code := run(t, []string{"build", "--targets=windows/amd64", "-o", exe, dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("xo build --targets=windows/amd64: exit %d\n%s%s", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code := runXo(t, []string{"dev", "debug", "--unwind-check", exe + ".exe"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("xo dev debug --unwind-check: exit %d\n%s%s", code, stdout.String(), stderr.String())
	}
	var n, problems int
	if _, err := fmt.Sscanf(stdout.String(), "%d functions, %d problems", &n, &problems); err != nil || n < 100 {
		t.Errorf("want at least 100 functions checked, got %q (%v)", stdout.String(), err)
	}
}

// A program that reaches its breakpoint only after a second stops there
// (task #1608): the Linux and FreeBSD waits napped 10 ms on a futex word
// bytes_buf left unzeroed and counted each nap as 10 ms, so a word left
// nonzero made every nap return at once and --timeout=20s ran out in
// about 0.3 s ("no stop within 20000 ms" from a run 0.27 s long). It
// failed TestDebugAssignedVarNotStale under load (host 3, 6 of 20 runs
// beside one busy loop per core), where the program took that long to
// reach its breakpoint; here the sleep makes it wait without load.
func TestDebugWaitsItsTimeout(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	// main's println is line 3
	dir := writeFiles(t, map[string]string{"main.xo": `fn main(os: Os) {
  os.clock.sleep(1500ms)
  os.stdio.println("late")
}
`})
	res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: debugBackend(), Out: filepath.Join(t.TempDir(), "prog")}))
	if err != nil || res.Failed {
		t.Fatalf("build: %v %s", err, res.Output)
	}
	prog := res.Binaries[xotool.Host()]
	var out, errb bytes.Buffer
	code := runXo(t, []string{"debug", "--batch", "--timeout=20s", "-c", "break main.xo:3", "-c", "run", "-c", "quit", prog}, &out, &errb)
	got := out.String()
	if strings.Contains(got+errb.String(), "task_for_pid") {
		t.Skipf("this xo cannot control the program (entitlements, Developer Mode):\n%s%s", got, errb.String())
	}
	if code != 0 || !strings.Contains(got, "stopped at breakpoint 1") {
		t.Fatalf("xo debug: exit %d, want the breakpoint after the program's 1.5 s sleep (--timeout=20s)\n%s%s", code, got, errb.String())
	}
}

// TestDebugAssignedVarNotStale (task #243, the owner's 0.51.1
// evaluation: "locals in a debug build"): `var t = 0` whose loop the
// compiler folded away kept one binding record, its first, a constant,
// which the native backends describe over the whole function: stopped
// after the loop, xo debug showed `t = 0` where t was 10. A variable
// assigned again shows its value or is optimized out, never its first
// value.
func TestDebugAssignedVarNotStale(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	// main's println is line 14
	dir := writeFiles(t, map[string]string{"main.xo": `fn add(a: Int, b: Int) -> Int {
  let c = a + b
  c * 2
}

fn main(os: Os) {
  let s = "abc"
  var t = 0
  for i in 0..3 {
    t += add(i, t)
  }
  let q = "x${t}"
  // t is 10 here
  os.stdio.println("${s} ${q}")
}
`})
	res, err := xotool.Build([]string{dir}, buildOpts(t, xotool.Options{Backend: debugBackend(), Out: filepath.Join(t.TempDir(), "prog")}))
	if err != nil || res.Failed {
		t.Fatalf("build: %v %s", err, res.Output)
	}
	prog := res.Binaries[xotool.Host()]
	var out, errb bytes.Buffer
	code := runXo(t, []string{"debug", "--batch", "--timeout=20s", "-c", "break main.xo:14", "-c", "run", "-c", "locals", "-c", "quit", prog}, &out, &errb)
	got := out.String()
	if strings.Contains(got+errb.String(), "task_for_pid") {
		t.Skipf("this xo cannot control the program (entitlements, Developer Mode):\n%s%s", got, errb.String())
	}
	if code != 0 || !strings.Contains(got, "stopped at breakpoint 1") {
		t.Fatalf("xo debug: exit %d\n%s%s", code, got, errb.String())
	}
	if strings.Contains(got, "\nt = 0\n") {
		t.Errorf("t shows its first value after the loop (it is 10):\n%s", got)
	}
	if !strings.Contains(got, "\nt = 10\n") && !strings.Contains(got, "\nt = <optimized out>\n") {
		t.Errorf("t is neither 10 nor optimized out:\n%s", got)
	}
}

// debugKeepProg's t is last read in the loop and sum at line 7, before
// the stop at line 8 (n is 4: no arguments).
const debugKeepProg = `fn work(n: Int) -> Int {
  let t = n * 3
  var sum = 0
  for i in 0..n {
    sum += i % 7 + t
  }
  let r = sum + 1
  r * 2
}

fn main(os: Os) {
  let n = os.env.args().len() + 4
  let x = work(n)
  os.stdio.println("x ${x}")
}
`

// TestDebugKeepLive checks ADR 0777: a build without --opt=O0 names the
// line a variable past its last use was last used at; --opt=O0 keeps it
// (and sum, last used at line 7) live to the return, and xo debug DIR
// builds the program with O0 itself.
func TestDebugKeepLive(t *testing.T) {
	if !debugLaunches() {
		t.Skip("xo debug's process control is macOS, Linux, FreeBSD and Windows so far (decision 0253 stages 2 and 6)")
	}
	if testing.Short() {
		t.Skip("builds and debugs a native program")
	}
	got := debugBatch(t, debugKeepProg, []string{"b main.xo:8", "run", "locals", "c"})
	// t's last read can be scheduled into the loop's test (line 4)
	wantAll(t, got, "t = <optimized out: last used at ", "sum = <optimized out: last used at 7>\n", "x 110")
	for _, flags := range [][]string{{"--opt=O0"}, {"src"}} {
		got := debugBatchFlags(t, debugBackend(), debugKeepProg, flags, []string{"b main.xo:8", "run", "p t", "p sum", "c"})
		wantAll(t, got, "(xo) p t\nt = 12\n", "(xo) p sum\nsum = 54\n", "x 110")
	}
}
