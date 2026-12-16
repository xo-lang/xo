package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestTestReal checks core 9.2: a test that names effects (`test "..."
// uses env`) is skipped by `xo test` and runs with real capabilities
// under `xo test --real`, where `os.env` reads the real environment.
func TestTestReal(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds Go")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := filepath.Join(t.TempDir(), "realcap")
	modtest.WriteFiles(t, dir, map[string]string{
		"lib.xo": "pub fn twice(n: Int) -> Int { n * 2 }\n",
		"lib_test.xo": "test \"pure\" { expect(twice(2)) == 4 }\n\n" +
			"test \"reads the real environment\" uses env {\n  expect(os.env.get(\"XO_AUDIT_REAL\")) == Some(\"yes\")\n}\n",
	})
	setenv(t, "XO_AUDIT_REAL", "yes")
	r := xo(t, "test", "-v", dir).want(0)
	if !strings.Contains(r.out+r.err, "reads the real environment") || !strings.Contains(r.out+r.err, "--real") {
		t.Errorf("without --real the test is not reported as skipped:\n%s\n%s", r.out, r.err)
	}
	r = xo(t, "test", "--real", "-v", "--json", dir).want(0)
	if !strings.Contains(r.out, "reads the real environment") || strings.Contains(r.out, `"skip"`) {
		t.Errorf("--real did not run the test:\n%s\n%s", r.out, r.err)
	}
	// it really reads the environment: another value fails it
	setenv(t, "XO_AUDIT_REAL", "no")
	r = xo(t, "test", "--real", dir).want(1)
	if !strings.Contains(r.out+r.err, "reads the real environment") {
		t.Errorf("failing real test:\n%s\n%s", r.out, r.err)
	}
}

// TestTestRealPropertyCases checks that a property test with real
// capabilities runs every case --cases asks for (task #1562): under
// --real it ran one case, so a --cases=3000 run took 0.05 s and read as
// a cached replay. Each case appends a line to a file the test names.
func TestTestRealPropertyCases(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds Go")
	}
	setenv(t, "XO_NO_SERVE", "1")
	setenv(t, "XO_TEST_CACHE", "off")
	dir := filepath.Join(t.TempDir(), "realprop")
	log := filepath.Join(t.TempDir(), "cases.log")
	setenv(t, "XO_CASES_LOG", log)
	modtest.WriteFiles(t, dir, map[string]string{
		"lib.xo": "pub fn twice(n: Int) -> Int { n * 2 }\n",
		"lib_test.xo": "test \"counts its cases\" for g: testing.Gen uses (env, fs) {\n" +
			"  let n = g.int() % 10\n" +
			"  let p = os.env.get(\"XO_CASES_LOG\") ?? fault(\"no XO_CASES_LOG\")\n" +
			"  let old = os.fs.read(p).ok() ?? b\"\"\n" +
			"  os.fs.write(p, old + \"c\\n\".bytes()).ok() ?? fault(\"write\")\n" +
			"  expect(twice(n) % 2) == 0\n}\n",
	})
	for _, cases := range []int{1, 40} {
		if err := os.WriteFile(log, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		r := xo(t, "test", "--real", "--seed=1", fmt.Sprintf("--cases=%d", cases), dir).want(0)
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(b), "c\n"); got != cases {
			t.Errorf("--real --cases=%d ran %d cases:\n%s\n%s", cases, got, r.out, r.err)
		}
	}
}

// TestTestRealListenFirst checks a `xo test --real` test whose first
// network call is a listen (GitHub xo-lang/xo#13, task #1987): on Windows
// a test binary skips signals(), whose poller starts Winsock, so
// getaddrinfo failed with WSANOTINITIALISED ("listen tcp 127.0.0.1:0:
// server misbehaving") until resolve started Winsock itself (c3682ee8cf).
func TestTestRealListenFirst(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a test binary")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := filepath.Join(t.TempDir(), "listenfirst")
	modtest.WriteFiles(t, dir, map[string]string{
		"lib.xo": "pub fn one() -> Int { 1 }\n",
		"lib_test.xo": "test \"real listen\" uses net {\n  let listener = os.net.listen(\"127.0.0.1:0\")?\n" +
			"  defer { listener.close() }\n  expect(listener.addr().starts_with(\"127.0.0.1:\")) == true\n}\n",
	})
	r := xo(t, "test", "--real", "--fail-empty", "--count=1", "--json", dir)
	if r.code != 0 || !strings.Contains(r.out, `"pass"`) {
		t.Errorf("xo test --real of a first listen: exit %d\n%s\n%s", r.code, r.out, r.err)
	}
}

// TestRealChildIgnoresXoTest (task #2338): a built Xo program that a `xo
// test --real` test runs inherits XO_TEST, XO_TEST_REAL and XO_TEST_SEED,
// and must still behave as the built program: its Proc.notify
// subscription receives SIGTERM and it ends with status 0. Before, the
// runtime's entry read XO_TEST to tell a test binary and took the test
// world's signals (no SIGTERM handler and notify register), so SIGTERM
// ended the built child with its default action (status 143).
func TestRealChildIgnoresXoTest(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS == "windows" {
		t.Skip("SIGTERM and sh")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := t.TempDir()
	trapDir := filepath.Join(dir, "trap")
	bin := filepath.Join(dir, "trapbin")
	modtest.WriteFiles(t, trapDir, map[string]string{
		"xo.mod": "module example.com/lptrap\nedition preview\n",
		"main.xo": `fn main(os: Os) {
  let sigs = os.proc.notify([Signal.Interrupt, Signal.Terminate])
  os.stdio.println("armed")
  os.proc.run("sh", ["-c", "kill -TERM $PPID"]).or_fault("kill")
  match sigs.recv() {
    Some(Signal.Terminate) => os.stdio.println("got terminate")
    Some(_) => os.stdio.println("got another signal")
    None => os.stdio.println("closed")
  }
}
`,
	})
	if r := xo(t, "build", "-o", bin, trapDir); r.code != 0 {
		t.Fatalf("xo build: exit %d\n%s\n%s", r.code, r.out, r.err)
	}
	testDir := filepath.Join(dir, "t")
	modtest.WriteFiles(t, testDir, map[string]string{
		"xo.mod":       "module example.com/lpreal\nedition preview\n",
		"trap_test.xo": fmt.Sprintf("test \"built child traps SIGTERM\" uses proc {\n  let r = os.proc.run(%q, [])?\n  expect(\"${r.code} ${r.stdout.to_str_lossy()}\") == \"0 armed\\ngot terminate\\n\"\n}\n", bin),
	})
	if r := xo(t, "test", "--real", testDir); r.code != 0 {
		t.Fatalf("xo test --real: exit %d\n%s\n%s", r.code, r.out, r.err)
	}
}
