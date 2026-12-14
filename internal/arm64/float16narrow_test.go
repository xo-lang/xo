package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// float16NarrowProg narrows 4,000,000 Float32s through float16.half_list
// and float16.bf16_list, as bench/perf/float16's half_narrow and
// bf16_narrow do.
const float16NarrowProg = `use std/float16

fn main(os: Os) {
  let n = 4000000
  var xs: List[Float32] = List.with_capacity(n)
  for i in 0..n {
    xs.push(Float32(Float((i % 200003) - 100000) * 0.0137))
  }
  var sum = 0
  for b in float16.half_list(xs) {
    sum += Int(b) % 1000
  }
  for b in float16.bf16_list(xs) {
    sum += Int(b) % 1000
  }
  os.stdio.println("${sum}")
}
`

// TestFloat16NarrowCost guards the list forms' narrowing (task #2171):
// each element is rounded on its binary32 bits, as Go's x448/float16
// does, where it was widened to a Float and its 64 bit pattern narrowed
// (the perf row at 1.052 and 1.054 of Go on the amd64 host). The ceiling
// sits between the two counts on the Mac (2026-12-14: 497M instructions
// before, 457M after, the setup included). On darwin the ceiling is
// /usr/bin/time's instruction count, elsewhere user CPU time.
func TestFloat16NarrowCost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module float16narrow\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(float16NarrowProg), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := sharedBuild(dir, xotool.Options{Backend: xotool.BackendArm64})
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed {
		t.Fatalf("build failed:\n%s", res.Output)
	}
	bin := res.Binaries[xotool.Host()]
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/time", "-l", bin)
	} else {
		cmd = exec.Command(bin)
	}
	cmd = testtmp.Guard(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	if got, want := strings.TrimSpace(stdout.String()), "3670384321"; got != want {
		t.Fatalf("stdout %q, want %q", got, want)
	}
	const maxInsn = 477_000_000
	const maxUser = 400 * time.Millisecond
	if runtime.GOOS == "darwin" {
		m := instrRE.FindStringSubmatch(stderr.String())
		if m == nil {
			t.Skipf("no instruction count in /usr/bin/time's output:\n%s", stderr.String())
		}
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		if n > maxInsn {
			t.Fatalf("%d instructions, want at most %d (float16's list forms narrowing through a Float again?)", n, maxInsn)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > maxUser {
		t.Fatalf("user time %v, want at most %v", u, maxUser)
	}
}
