package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
)

// heapProfProg allocates in main and in 8 spawned tasks, which the
// worker threads run, so more than one thread samples (each thread's
// first sample claims its own profiler record).
const heapProfProg = `fn keep(n: Int) -> List[Str] {
  var xs: List[Str] = []
  for i in 0..n {
    xs.push("k".repeat(100) + "${i}")
  }
  xs
}

fn main(os: Os) {
  let done = Chan[Int].new()
  var t = 0
  var u = 0
  scope s {
    for _ in 0..8 {
      s.spawn(fn() {
        let ys = keep(20000)
        done.send(ys.len())
      })
    }
    let xs = keep(2000)
    t = xs.len()
    for _ in 0..8 {
      u += done.recv() ?? -1
    }
  }
  os.stdio.println("task ${u}")
  os.stdio.println("main ${t}")
}
`

// TestHeapProfileRuns: a program built as usual runs under XO_PROF=heap
// at rate 1 (every allocation a sample), exits 0 with its own output and
// writes the raw profile, with 4 worker threads. Task #1137: on windows/amd64 every program
// under XO_PROF=heap died with an access violation (0xC0000005), found
// by #571's TestHeapProfileRegionBuild there.
func TestHeapProfileRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	switch runtime.GOOS {
	case "darwin", "linux", "windows":
	default:
		t.Skip("XO_PROF=heap is darwin, linux and windows (prof.xo start_heap)")
	}
	t.Parallel()
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(heapProfProg), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "a")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "-o", bin, src}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d: %s", code, errOut.String())
	}
	for _, rate := range []string{"1", "4096"} {
		raw := filepath.Join(dir, "p"+rate+".xoraw")
		var so, se bytes.Buffer
		cmd := testtmp.Guard(exec.Command(bin))
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "XO_THREADS=4", "XO_PROF=heap", "XO_PROF_HEAP_RATE="+rate, "XO_PROF_OUT="+raw)
		cmd.Stdout = &so
		cmd.Stderr = &se
		err := cmd.Run()
		if err != nil || !strings.Contains(so.String(), "main 2000\n") || !strings.Contains(so.String(), "task 160000\n") {
			t.Fatalf("XO_PROF=heap XO_PROF_HEAP_RATE=%s: %v\nstdout:\n%s\nstderr:\n%s", rate, err, so.String(), se.String())
		}
		if fi, err := os.Stat(raw); err != nil || fi.Size() == 0 {
			t.Fatalf("XO_PROF_HEAP_RATE=%s: no raw profile: %v\nstderr:\n%s", rate, err, se.String())
		}
	}
}
