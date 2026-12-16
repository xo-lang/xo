package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestRecordReplayCLI drives `xo run --record` and `xo replay` (core
// 11.3) on a program that returns an error from main: the replay prints
// the same output and error offline, the crash bundle of the error replays
// too, and a changed source is reported.
func TestRecordReplayCLI(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds Go")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("a native recording is written on Linux and macOS (TestRecordRefusedElsewhere)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	crash := filepath.Join(dir, "crash")
	os.MkdirAll(crash, 0o755)
	setenv(t, "XO_CRASH_DIR", crash)
	src := filepath.Join(dir, "app")
	os.MkdirAll(src, 0o755)
	prog := `fn main(os: Os) ! {
  let n = os.rand.int(0, 1000000)
  os.stdio.println("args ${os.env.args().join(",")} rand ${n} now ${os.clock.now()}")
  let text = os.fs.read_text("missing-${n}.txt")?
  os.stdio.println(text)
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "run.xotrace")
	var out, errOut bytes.Buffer
	// the default (native) backend: a recording is native on linux and
	// darwin (decision 0350 stage 5); it was the Go backend's until that
	// backend was removed (decision 0746 stage 4)
	if code := run(t, []string{"run", "--record=" + trace, src, "--", "a", "b"}, &out, &errOut); code != 1 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	recOut, recErr := out.String(), errOut.String()
	if !strings.HasPrefix(recOut, "args a,b rand ") || !strings.Contains(recErr, "error: missing-") || !strings.Contains(recErr, "xo run: recorded "+filepath.ToSlash(trace)) {
		t.Fatalf("recording:\n%s\n%s", recOut, recErr)
	}
	m := regexp.MustCompile(`(?m)^crash bundle: (.*)$`).FindStringSubmatch(recErr)
	if m == nil {
		t.Fatalf("no crash bundle for the error from main:\n%s", recErr)
	}
	var b struct {
		Kind   string   `json:"kind"`
		Error  string   `json:"error"`
		Frames []string `json:"frames"`
		Trace  []any    `json:"trace"`
	}
	data, _ := os.ReadFile(m[1])
	if err := json.Unmarshal(data, &b); err != nil || b.Kind != "error" || !strings.Contains(b.Error, "no such file or directory") || len(b.Frames) == 0 {
		t.Fatalf("bundle %v:\n%s", err, data)
	}

	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 1 || out.String() != recOut || !strings.Contains(errOut.String(), "xo replay: identical run: error: missing-") {
		t.Fatalf("replay: exit %d\n%s\nrecorded:\n%s\nstderr:\n%s", code, out.String(), recOut, errOut.String())
	}
	// a native crash bundle holds no effect trace and is not replayed
	// yet (task #738 stage 2); the Go backend's was, until that backend
	// was removed (decision 0746 stage 4)

	// a changed source: reported, and the effects still match
	changed := strings.Replace(prog, "args ${", "argv ${", 1)
	os.WriteFile(filepath.Join(src, "main.xo"), []byte(changed), 0o644)
	out.Reset()
	errOut.Reset()
	code := run(t, []string{"replay", trace}, &out, &errOut)
	if code != 1 || !strings.Contains(errOut.String(), "xo replay: warning: the sources changed since the recording") || !strings.Contains(errOut.String(), "main.xo (changed)") || !strings.HasPrefix(out.String(), "argv a,b") {
		t.Fatalf("replay of a changed program: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", filepath.Join(src, "main.xo")}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "is not an Xo trace") {
		t.Fatalf("replay of a non trace: exit %d %s", code, errOut.String())
	}
}

// TestRecordReplayStamp: `--stamp` values are part of the build
// information (toolchain 10.1, decision 0165), so `xo replay` of a run built
// with a stamp rebuilds the stamped program, not the declared default.
func TestRecordReplayStamp(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds Go")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("a native recording is written on Linux and macOS (TestRecordRefusedElsewhere)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "app")
	os.MkdirAll(src, 0o755)
	prog := `const VERSION: Str = "dev"

fn main(os: Os) {
  os.stdio.println("version ${VERSION} rand ${os.rand.int(0, 1000000)}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "run.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--stamp", "VERSION=1.4.0", "--record=" + trace, src}, &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "version 1.4.0 rand ") {
		t.Fatalf("run --stamp --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	recOut := out.String()
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != recOut {
		t.Fatalf("replay: exit %d\n%s\nrecorded:\n%s\nstderr:\n%s", code, out.String(), recOut, errOut.String())
	}
}

// TestRecordRefusedElsewhere (task #1136): on a host whose programs
// write no recording (Windows, FreeBSD), xo run --record is a usage
// error naming the hosts that record; it ran the program and wrote no
// trace without a word before.
func TestRecordRefusedElsewhere(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		t.Skip("records here (TestRecordReplayCLI)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "app")
	os.MkdirAll(src, 0o755)
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"ran\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "run.xotrace")
	var out, errOut bytes.Buffer
	code := run(t, []string{"run", "--record=" + trace, src}, &out, &errOut)
	if code != 2 || out.String() != "" || !strings.Contains(errOut.String(), "--record records on Linux and macOS only") {
		t.Fatalf("run --record on %s: exit %d\n%s\n%s", runtime.GOOS, code, out.String(), errOut.String())
	}
}

// TestCrashBundleTraceCap (task #738 follow-up): a crash bundle is
// bounded. A recorded run's effect trace over 1 MiB is left out of the
// bundle with a note (the recording's own file holds it), so the bundle
// directory, which keeps 100, cannot grow with the programs' runs.
func TestCrashBundleTraceCap(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native crash bundles are written on Linux and macOS")
	}
	dir := t.TempDir()
	crash := filepath.Join(dir, "crash")
	os.MkdirAll(crash, 0o755)
	src := filepath.Join(dir, "app")
	os.MkdirAll(src, 0o755)
	// 60,000 recorded effects, then an error from main
	prog := `fn main(os: Os) ! {
  var sum = 0
  for _ in 0..60000 {
    sum += os.rand.int(0, 1000000)
  }
  os.stdio.println("sum ${sum > 0}")
  let text = os.fs.read_text("missing.txt")?
  os.stdio.println(text)
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "app.bin")
	xo(t, "build", "--seed=1", "-o", exe, src).want(0)
	trace := filepath.Join(dir, "run.xotrace")
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "XO_CRASH_DIR="+crash, "XO_RECORD="+trace)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	_ = cmd.Run()
	m := regexp.MustCompile(`(?m)^crash bundle: (.*)$`).FindStringSubmatch(errb.String())
	if m == nil {
		t.Fatalf("no crash bundle:\n%s", errb.String())
	}
	data, err := os.ReadFile(m[1])
	if err != nil {
		t.Fatal(err)
	}
	var b struct {
		Kind    string `json:"kind"`
		Trace   []any  `json:"trace"`
		Omitted string `json:"trace_omitted"`
	}
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatalf("bundle is not JSON: %v\n%.300s", err, data)
	}
	st, _ := os.Stat(trace)
	if st == nil || st.Size() < 1<<20 {
		t.Fatalf("the recording is under 1 MiB (%v): the test's program records too little", st)
	}
	if b.Kind != "error" || len(b.Trace) != 0 || !strings.Contains(b.Omitted, "over the bundle's 1048576 byte limit") || len(data) > 1<<20 {
		t.Fatalf("bundle of %d bytes: kind %q, %d trace lines, omitted %q", len(data), b.Kind, len(b.Trace), b.Omitted)
	}
}
