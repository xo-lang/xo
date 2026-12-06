package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// coverBlockProg: classify's `return "neg"` never runs, never() is never
// called, and the loop's body runs (task #1628).
const coverBlockProg = `fn classify(n: Int) -> Str {
  if n < 0 {
    return "neg"
  }
  if n == 0 {
    return "zero"
  }
  "pos"
}

fn never() -> Int {
  let a = 1
  a + 2
}

fn main(os: Os) uses stdio {
  var i = 0
  while i < 3 {
    os.stdio.println(classify(i))
    i += 1
  }
}
`

// TestCoverBlock: --cover=block writes Go's mode: set profile on every
// backend: each block of the program's own code once, with its
// statements and 0 or 1, std's code left out (task #1628).
func TestCoverBlock(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs native programs")
	}
	dir := writeFiles(t, map[string]string{"xo.mod": "module c\n", "main.xo": coverBlockProg})
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	setenv(t, "XO_COVER", "")
	setenv(t, "XO_COVERPROFILE", "")
	for _, be := range coverBackends() {
		t.Run(be, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "prog")
			if be == "wasm" {
				bin += ".wasm"
			} else if runtime.GOOS == "windows" {
				bin += ".exe"
			}
			var out bytes.Buffer
			if code := run(t, []string{"build", "--cover=block", "--backend=" + be, "-o", bin, dir}, &out, &out); code != 0 {
				t.Fatalf("xo build --cover=block --backend=%s: exit %d\n%s", be, code, out.String())
			}
			prof := filepath.Join(t.TempDir(), "block.out")
			cmd := exec.Command(bin)
			if be == "wasm" {
				runner, _ := filepath.Abs(filepath.Join("..", "..", "compiler", "wasm", "run.mjs"))
				cmd = exec.Command("node", "--no-warnings", runner, bin)
			}
			cmd.Env = append(os.Environ(), "XO_COVERPROFILE="+prof)
			if got, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("run: %v\n%s", err, got)
			}
			data, err := os.ReadFile(prof)
			if err != nil {
				t.Fatal(err)
			}
			checkBlockProfile(t, string(data))
		})
	}
}

// checkBlockProfile: the mode line, one line a block, and the counts of
// the blocks the program does and does not run.
func checkBlockProfile(t *testing.T, p string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(p, "\n"), "\n")
	if len(lines) < 2 || lines[0] != "mode: set" {
		t.Fatalf("profile does not start with mode: set:\n%s", p)
	}
	want := map[string]string{
		"main.xo:3.5,3.17 1":   "0", // return "neg"
		"main.xo:6.5,6.18 1":   "1", // return "zero"
		"main.xo:8.3,8.8 1":    "1", // "pos"
		"main.xo:12.3,13.8 2":  "0", // never's body
		"main.xo:19.5,19.34 1": "1", // the loop's println
	}
	seen := map[string]bool{}
	for _, l := range lines[1:] {
		sp := strings.LastIndex(l, " ")
		if sp < 0 || !(l[sp+1:] == "0" || l[sp+1:] == "1") {
			t.Fatalf("line %q is not BLOCK STMTS 0|1:\n%s", l, p)
		}
		k := l[:sp]
		if seen[k] {
			t.Fatalf("block %q twice:\n%s", k, p)
		}
		seen[k] = true
		if strings.HasPrefix(l, "std/") {
			t.Fatalf("std's code in the profile: %q", l)
		}
		if w, ok := want[k]; ok && l[sp+1:] != w {
			t.Errorf("%s: count %s, want %s", k, l[sp+1:], w)
		}
	}
	for k := range want {
		if !seen[k] {
			t.Errorf("no block %q in the profile:\n%s", k, p)
		}
	}
}

// TestCoverBlockXoTest: xo test --cover=block merges its processes into
// one mode: set profile and prints each directory's statement percent.
func TestCoverBlockXoTest(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test binary")
	}
	dir := writeFiles(t, map[string]string{
		"xo.mod":      "module c\n",
		"lib.xo":      "fn add(a: Int, b: Int) -> Int {\n  a + b\n}\n\nfn unused() -> Int {\n  7\n}\n",
		"lib_test.xo": "test \"add\" {\n  expect(add(1, 2)) == 3\n}\n",
	})
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	setenv(t, "XO_COVER", "")
	setenv(t, "XO_COVERPROFILE", "")
	prof := filepath.Join(t.TempDir(), "c.out")
	chdir(t, dir)
	var out bytes.Buffer
	if code := run(t, []string{"test", "--cover=block", "--coverprofile=" + prof, "."}, &out, &out); code != 0 {
		t.Fatalf("xo test: exit %d\n%s", code, out.String())
	}
	data, err := os.ReadFile(prof)
	if err != nil {
		t.Fatalf("no merged profile: %v\n%s", err, out.String())
	}
	p := string(data)
	if !strings.HasPrefix(p, "mode: set\n") || !strings.Contains(p, "\nlib.xo:2.3,2.8 1 1\n") || !strings.Contains(p, "\nlib.xo:6.3,6.4 1 0\n") {
		t.Fatalf("merged profile:\n%s\nxo test:\n%s", p, out.String())
	}
	if !strings.Contains(out.String(), ".: coverage: 50.0% of statements") {
		t.Fatalf("no 50.0%% line in xo test's output:\n%s\nprofile:\n%s", out.String(), p)
	}
}
