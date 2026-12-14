package devgoldens

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// accProg counts the matches of a loop in an accumulator that an `if`
// adds 1 to: the join of h + 1 and h passes it back to the loop's header,
// the shape of bench/perf/atomic's cas loop (task #2216).
const accProg = `fn hits(n: Int, b: Bytes) -> Int {
  var h = 0
  for i in 0..n {
    if b[i % b.len()] == 7 {
      h += 1
    }
  }
  h
}

fn main(os: Os) {
  os.stdio.println("${hits(os.env.args().len() * 1000, b"\x07ab")}")
}
`

// TestRiscv64AccRangeDefault: on linux/riscv64 the native backend runs
// decision 0577's acc_range pass by default (owner 2026-12-14, xw
// decision #890: no overflow flag there, so a checked add's test is
// three instructions), so a loop accumulator bounded by its trips loses
// its overflow test, also through an if's join: the default build's
// .text is smaller than the build with XO_PASSES=-acc_range. Before, the
// pass was off unless XO_PASSES=+acc_range, and its accumulator steps
// stopped at a join, so the two were the same size.
func TestRiscv64AccRangeDefault(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "acc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(accProg), 0o644); err != nil {
		t.Fatal(err)
	}
	text := func(name string, env ...string) uint64 {
		t.Helper()
		out := filepath.Join(tmp, name)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=riscv64", "--targets=linux/riscv64", "-o", out, "."))
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), "XO_STD="+filepath.Join(root, "std"),
			"XO_BUILD_DIR="+filepath.Join(tmp, "build-"+name), "XO_CACHE_HOME="+filepath.Join(tmp, "cache-"+name),
			"XO_BACKEND_CACHE=off", "XO_BIN_CACHE=off", "XO_BACKEND_CACHE_DIR="+filepath.Join(tmp, "bc-"+name)), env...)
		var log bytes.Buffer
		cmd.Stdout = &log
		cmd.Stderr = &log
		if err := cmd.Run(); err != nil {
			t.Fatalf("xo build %v: %v\n%s", env, err, log.String())
		}
		f, err := elf.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		s := f.Section(".text")
		if s == nil {
			t.Fatalf("%s has no .text", out)
		}
		return s.Size
	}
	on := text("default")
	off := text("off", "XO_PASSES=-acc_range")
	if on >= off {
		t.Fatalf("riscv64 .text with acc_range by default is %d bytes, with -acc_range %d: the accumulator's overflow test was not dropped", on, off)
	}
	t.Logf("riscv64 .text: %d bytes by default, %d with -acc_range", on, off)
}
