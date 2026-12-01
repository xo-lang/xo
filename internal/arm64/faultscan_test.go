package arm64

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// faultScanProg is bench/perf/fault's defer row with k calls that never
// run (n is never -1) in the faulting function: each adds an entry to
// its call site table ahead of its landing pad's call of
// xo_fault_continue.
func faultScanProg(k int) string {
	var b strings.Builder
	b.WriteString(`use std/task

fn g(n: Int) -> Int {
  if n <= 0 {
    return 0
  }
  g(n - 1) + 1
}

fn deferred(n: Int, a: Atomic[Int], xs: List[Int]) -> Int {
  defer {
    let _ = a.add(1)
  }
  var x = 0
  if n == -1 {
`)
	for i := 0; i < k; i++ {
		fmt.Fprintf(&b, "    x += g(%d)\n", i%7)
	}
	b.WriteString(`  }
  if n == 0 {
    return xs[n + 5]
  }
  deferred(n - 1, a, xs) + x
}

fn count(r: Result[Int, task.Isolated[Never]]) -> Int {
  match r {
    Ok(v) => v
    Err(task.Isolated.Faulted(_)) => 1
    Err(task.Isolated.Failed(_)) => 2
  }
}

fn main(os: Os) {
  let xs = [1, 2, 3]
  let a = Atomic[Int].new(0)
  var sum = 0
  for _ in 0..20000 {
    sum += count(task.isolate(fn() -> Int ! Never { deferred(8, a, xs) }))
  }
  os.stdio.println("${sum + a.get()}")
}
`)
	return b.String()
}

// TestFaultUnwindScanOnce raises 20,000 faults through 8 frames with a
// defer each, in a function with 200 more call sites and in one without
// them: the instructions differ by under 15%. Each frame's landing pad
// raises again from the same call site, and the personality scanned the
// call site table to it once per frame and fault until the frame cache
// kept the frame's landing pad (task #511, 2026-12-01: a whole program
// build inlined Atomic.add's overflow message three times into
// bench/perf/fault's deferred, 24 more entries, and the row ran 1,398M
// instructions against 973M with the cache). darwin only:
// /usr/bin/time's instruction count.
func TestFaultUnwindScanOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs two programs")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("counts instructions with /usr/bin/time -l (darwin)")
	}
	count := func(k int) int64 {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module faultscan\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(faultScanProg(k)), 0o644); err != nil {
			t.Fatal(err)
		}
		res, err := sharedBuild(dir, xotool.Options{Backend: xotool.BackendArm64})
		if err != nil {
			t.Fatal(err)
		}
		if res.Failed {
			t.Fatalf("build (k=%d) failed:\n%s", k, res.Output)
		}
		cmd := testtmp.Guard(exec.Command("/usr/bin/time", "-l", res.Binaries[xotool.Host()]))
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("run (k=%d): %v\n%s", k, err, stderr.String())
		}
		// 20,000 faults, each caught, and 9 defers run per fault
		if got := strings.TrimSpace(stdout.String()); got != "200000" {
			t.Fatalf("k=%d: stdout %q, want 200000", k, got)
		}
		m := instrRE.FindStringSubmatch(stderr.String())
		if m == nil {
			t.Skipf("no instruction count from /usr/bin/time -l:\n%s", stderr.String())
		}
		n, _ := strconv.ParseInt(m[1], 10, 64)
		return n
	}
	base, more := count(0), count(200)
	t.Logf("instructions: %d with no extra call sites, %d with 200", base, more)
	if float64(more) > 1.15*float64(base) {
		t.Errorf("%d instructions with 200 more call sites against %d without (%.2fx, over 1.15x): the unwind scans the call site table once per frame again", more, base, float64(more)/float64(base))
	}
}
