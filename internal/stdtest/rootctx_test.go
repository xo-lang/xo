package stdtest

// The root scheduler runs the root loop on main's thread with main's
// context current (task #2302): a fault main's fiber raised on a worker
// at the moment the loop's runtime code checked the thread's context was
// re-raised on the loop's stack with main's boundary on another stack,
// escaped task.isolate, and ended the test binary with fault: fault at ?.
// TestStdCorpora llvm/taskfuzz failed this way in ctier d5570dab15
// (2026-12-15); XO_DEFER_WAKE=0 makes workers wake at once and finds it
// in about every run of this loop.
//
//   XO_DEFER_WAKE=0  the program's main fiber runs on a worker after a
//                    join rather than staying on the root thread

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

func TestRootSchedulerFaultContext(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test binary")
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := testtmp.Dir("xo-rootctx-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	const prog = `use std/task

test "isolate fault after map_concurrent" {
  var i = 0
  while i < 200 {
    let rs = task.map_concurrent([1, 2, 3, 4], 2, fn(x: Int) -> Int ! Int { x + 1 })
    expect(rs.len()) == 4
    let r = task.isolate(fn() -> Int ! Never {
      let _ = task.semaphore(0)
      0
    })
    match r {
      Err(task.Isolated.Faulted(info)) => expect(info.msg.contains("semaphore")) == true
      _ => expect(false) == true
    }
    i += 1
  }
}
`
	if err := os.WriteFile(filepath.Join(dir, "rootctx_test.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, b := range corporaBackends() {
		for run := 1; run <= 3; run++ {
			cmd := testtmp.Guard(exec.Command(xo, "test", "--backend="+b, dir))
			cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "XO_THREADS=4", "XO_DEFER_WAKE=0")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s run %d: xo test: %v\n%s", b, run, err, out)
			}
		}
	}
}
