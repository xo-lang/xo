// Command testinggotests writes the corpus that runs Go's testing/fstest
// table test through std/testing (task #1744): the file path and Go's
// answer through internal/goref/testing. The corpus is
// internal/stdtest/testdata/corpus/testinggotests, which TestStdCorpora
// runs on every backend.
//
//	go run ./scripts/testinggotests          # print the corpus
//	go run ./scripts/testinggotests -write   # write it
//
// The table ported here is TestMapFSFileInfoName: a MapFS entry's
// FileInfo.Name is the base name. std/testing.MemFs is std's equivalent.
// The rest of the module's tests are Go's testing.T/B framework, the race
// detector, or synctest, whose std equivalents the header names one by
// one.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// row is one corpus case.
type row struct {
	cite, kind, arg string
}

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	rows := []row{
		// fstest's TestMapFSFileInfoName: Name is the base name
		{cite: "TestMapFSFileInfoName", kind: "mapfsname", arg: "path/to/b.txt"},
	}
	ref, err := buildRef(root)
	check(err)
	args := make([]string, len(rows))
	for i, r := range rows {
		args[i] = r.kind + "\n" + r.arg
	}
	answers, err := ask(ref, args)
	check(err)
	out := corpus(rows, answers)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "testinggotests", "testinggotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "testinggotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// cited is the reason for each test the corpus does not run, naming the
// std equivalent (or the Go-only framework piece).
var cited = []struct {
	why   string
	tests []string
}{
	{
		"no T.Cleanup: defer runs at scope exit, and MemFs.create_temp makes the temp dir (TestTempDirInCleanup's)",
		[]string{"TestCleanup", "TestConcurrentCleanup", "TestCleanupCalledEvenAfterGoexit",
			"TestRunCleanup", "TestNestedCleanup", "TestCleanupParallelSubtests",
			"TestRunningTestsInCleanup", "TestCallRunInCleanupHelper", "TestTempDirInCleanup"},
	},
	{
		"no T.Setenv: testing.FakeEnv's set and only run code under a fake environment",
		[]string{"TestSetenv", "TestSetenvWithParallelAfter", "TestSetenvWithParallelBefore",
			"TestSetenvWithParallelParentBefore", "TestSetenvWithParallelGrandParentBefore"},
	},
	{
		"no T.Chdir or process chdir inside a test: MemFs.cwd and MemFs.sub move a code's view of the tree",
		[]string{"TestChdir", "TestChdirWithParallelAfter", "TestChdirWithParallelBefore",
			"TestChdirWithParallelParentBefore", "TestChdirWithParallelGrandParentBefore"},
	},
	{
		"no benchmarks: std/evidence measures a program's time, not b.N loops; MemFs.create_temp is the temp dir",
		[]string{"TestTempDirInBenchmark"},
	},
	{
		"no T.Run or T.Parallel: a scope with s.spawn and await is the structured form, and a failure is a fault value",
		[]string{"TestRunParallel", "TestRunParallelFail", "TestRunParallelFatal",
			"TestRunParallelSkipNow", "TestTBHelperParallel", "TestConcurrentRun", "TestParentRun"},
	},
	{
		"no benchmark API: std/evidence times programs; the b.Loop and b.N tables, AllocsPerRun's counts and BenchmarkResult's String are Go's framework (TestAllocsPerRun has no allocation counter)",
		[]string{"TestBenchmark", "TestBenchmarkContext", "TestBenchmarkBLoop",
			"TestBenchmarkBLoopAllocs", "TestBenchmarkBLoopBreak",
			"TestBenchmarkBLoopCheapEarlyTerminate", "TestBenchmarkBLoopError",
			"TestBenchmarkBLoopStop", "TestBenchmarkOutput", "TestBenchmarkStartsFrom1",
			"TestBenchmarkReadMemStatsBeforeFirstRun", "TestBenchmarkRace",
			"TestBenchmarkRaceBLoop", "TestBenchmarkSubRace",
			"TestBenchmarkBLoopIterationCorrect", "TestBenchmarkBNIterationCorrect"},
	},
	{
		"no t.Log capture: testing.FakeStdio's output and errors are the test's captured streams",
		[]string{"TestOutputAfterComplete", "TestOutputWriteAfterComplete",
			"TestOutputEscape1", "TestOutputEscape2", "TestRacyOutput", "TestLogAfterComplete"},
	},
	{
		"the race detector is Go's: the std fuzzers and xo test --explore cover schedules; there is no T object to race on",
		[]string{"TestRaceName", "TestRaceInCleanup", "TestRaceDuringParallelFailsAllSubtests",
			"TestRaceBeforeParallel"},
	},
	{
		"no T.Attr or T.ArtifactDir: a test's attributes and artifacts are the report's, not a Go T",
		[]string{"TestAttrExample", "TestAttrSet", "TestAttrInvalid",
			"TestArtifactDirLongTestNameExample", "TestArtifactDirWithLongTestName"},
	},
	{
		"Go framework internals: TestAllocsPerRun counts allocations, TestTesting reads testing.Testing, TestContext reads t.Context (task.with_timeout and a scope's cancel are std's), and TestMain's body is testing.run_main",
		[]string{"TestAllocsPerRun", "TestTesting", "TestContext", "TestMain", "TestResultString"},
	},
	{
		"Go runtime panic and Goexit: std faults are values, raised with fault and caught with isolate",
		[]string{"TestPanicHelper", "TestGoexitInCleanupAfterPanicHelper"},
	},
	{
		"no httptest.Server to close or hijack: testing.FakeNet.handle and handle_tls serve requests until the test ends, and tests reach no real network (example.com)",
		[]string{"TestServerZeroValueClose", "TestCloseHijackedConnection", "TestClientExampleCom"},
	},
	{
		"no quick.Check or CheckEqual: testing.Gen (int, bytes, str, pick) and testing.expect(kind, input, answer) are the generated-input tools",
		[]string{"TestCheckEqual", "TestCheckProperty"},
	},
	{
		"no synctest.Wait: testing.FakeClock's advance, sleep and sleeps make the waits deterministic instead",
		[]string{"TestWait"},
	},
}

// corpus renders the generated Xo test file.
func corpus(rows []row, want []string) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/testinggotests from Go's testing/fstest test\n")
	b.WriteString("// (go1.26.11; Go's tests are Copyright 2009 The Go Authors, BSD-style\n")
	b.WriteString("// license; task #1744): the operands and Go's answer through\n")
	b.WriteString("// internal/goref/testing, against std/testing. Each case carries its Go\n")
	b.WriteString("// test: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with the Xo equivalent that replaces each (the rest of the\n")
	b.WriteString("// module's tests are Go's testing.T/B framework, the race detector,\n")
	b.WriteString("// or synctest):\n")
	for _, c := range cited {
		for _, line := range wrap("//   ", "//     ", strings.Join(c.tests, ", ")+":", 78) {
			b.WriteString(line + "\n")
		}
		for _, line := range wrap("//     ", "//     ", c.why, 78) {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("// Do not edit: regenerate with go run ./scripts/testinggotests -write\n")
	b.WriteString("\n")
	b.WriteString("/// (the Go test, the kind, the operand, Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for i, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(want[i]))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: build the MapFS equivalent and ask for the
// name.
const machinery = `fn tgt_answer(fs: Fs, kind: Str, arg: Str) -> Str {
  match kind {
    _ => {
      // fstest.MapFS is the test's MemFs: one file, then its FileInfo
      fs.write(arg, b"") ?? e => fault(e.display())
      let info = fs.stat(arg) ?? e => fault(e.display())
      match info {
        Some(i) => i.name
        None => "none"
      }
    }
  }
}

test "std/testing answers Go's fstest table test as Go does (task #1744)" {
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in CASES {
    let got = tgt_answer(os.fs, kind, arg)
    if got != want {
      bad.push("go: ${gtest}: ${kind} ${arg}: got ${got} want ${want}")
    }
    // the negative control: a want with a byte appended must not match
    if want + "!" == got {
      bad.push("go: ${gtest}: ${kind} ${arg}: a corrupted answer passed")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
  }
}
`

// wrap splits s into lines no wider than width, with first and cont as
// each line's prefix (cont for the lines after the first).
func wrap(first, cont, s string, width int) []string {
	var out []string
	prefix := first
	line := prefix
	for _, w := range strings.Fields(s) {
		if len(line)+1+len(w) > width && len(line) > len(prefix) {
			out = append(out, line)
			prefix = cont
			line = prefix
		}
		if len(line) > len(prefix) {
			line += " "
		}
		line += w
	}
	out = append(out, line)
	return out
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "testinggotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/testing and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "testinggotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-testing")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "testing")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/testing: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref over the requests, returning each answer line.
func ask(ref string, args []string) ([]string, error) {
	var in strings.Builder
	for i, a := range args {
		kind, arg, _ := strings.Cut(a, "\n")
		fmt.Fprintf(&in, "%d %s %s\n", i, kind, hex.EncodeToString([]byte(arg)))
	}
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader(in.String())
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("goref/testing: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/testing: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/testing: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/testing: bad hex %q", f[1])
		}
		ans[id] = strings.TrimSuffix(string(b), "\n")
	}
	return ans, sc.Err()
}

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString("\\n")
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
