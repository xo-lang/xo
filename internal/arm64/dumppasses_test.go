package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestDumpAsmReadsPasses: `xo dev dump asm` runs the optional passes as a
// build does, so $XO_PASSES changes what it prints (task #1023). It read
// none: with a pass turned off to find a miscompile (task #1022,
// thread_const) the dumped code was byte for byte the default's, and the
// difference had to be read from a disassembled binary. A wrong name
// fails as it does in a build.
func TestDumpAsmReadsPasses(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs xo dev dump")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-dumppasses-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	src := `fn twice(n: Int) -> Int {
  n + n
}

fn main(os: Os) uses (stdio, env) {
  var t = 0
  for i in 0..(os.env.get("N") ?? "").len() + 3 {
    t += twice(i)
  }
  os.stdio.println("${t}")
}
`
	if err := os.WriteFile(filepath.Join(work, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	dump := func(passes string) ([]byte, error) {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "dump", "asm", "--fn=main", "--ssa=inline", "."))
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "XO_PASSES="+passes)
		return cmd.CombinedOutput()
	}
	all, err := dump("")
	if err != nil {
		t.Fatalf("xo dev dump asm: %v\n%s", err, all)
	}
	// with the inliner on, main's dump has no call of twice
	if bytes.Contains(all, []byte("call twice")) {
		t.Fatalf("the default dump still calls twice:\n%s", all)
	}
	off, err := dump("-inline")
	if err != nil {
		t.Fatalf("XO_PASSES=-inline xo dev dump asm: %v\n%s", err, off)
	}
	if !bytes.Contains(off, []byte("call twice")) {
		t.Errorf("XO_PASSES=-inline: main's dump has no call of twice (the dump did not read XO_PASSES):\n%s", off)
	}
	bad, err := dump("-nosuchpass")
	if err == nil || !strings.Contains(string(bad), "no pass nosuchpass") {
		t.Errorf("XO_PASSES=-nosuchpass: want a failure naming the pass, got %v:\n%s", err, bad)
	}
}

// TestDumpAsmTestFn: `xo dev dump asm --fn=test.N --test DIR` prints the
// code a test build makes for a test block (task #1023). Without --test
// a module with no main has nothing to print, and the build's own code of
// a test (the one --fn prints, not the dump's pipeline) could only be
// read from the test binary.
func TestDumpAsmTestFn(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs xo dev dump")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-dumptest-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	files := map[string]string{
		"lib.xo":      "fn twice(n: Int) -> Int {\n  n + n\n}\n",
		"lib_test.xo": "test \"twice\" {\n  expect(twice(21)) == 42\n}\n\ntest \"twice again\" {\n  expect(twice(4)) == 8\n}\n",
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(work, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dump := func(args ...string) string {
		cmd := testtmp.Guard(exec.Command(xo, append([]string{"dev", "dump", "asm"}, args...)...))
		cmd.Dir = work
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	got := dump("--fn=test.1", "--test", ".")
	if !strings.Contains(got, "// func test.1") || !strings.Contains(got, "xo_f_test_2e1:") {
		t.Errorf("--fn=test.1 --test: no code of test.1:\n%s", got)
	}
	if strings.Contains(got, "// func test.0") {
		t.Errorf("--fn=test.1 --test printed test.0 too:\n%s", got)
	}
	if none := dump("--fn=test.1", "."); !strings.Contains(none, "no `main` function") {
		t.Errorf("without --test: want the no main error, got:\n%s", none)
	}
}
