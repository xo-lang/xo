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

// splitAbsentProg splits 2,000,000 texts at a separator none of them holds
// (a two byte "§"), as bench/perf/strsplit split_absent does.
const splitAbsentProg = `const TEXTS: List[Str] = ["the,quick,brown,fox", "1,2,3,4", "a b c", ""]

fn main(os: Os) {
  var sum = 0
  for i in 0..2000000 {
    for p in TEXTS[i % TEXTS.len()].split("§") {
      sum += p.len() + 1
    }
  }
  os.stdio.println("${sum}")
}
`

// TestSplitAbsentCost guards the cost of a split whose separator is absent
// (task #1553): one piece, s whole, in a list sized once, where an empty
// list grew on its push. The ceiling sits between the two counts on the
// Mac (2026-12-05: 737M instructions before, 564M after). On darwin the
// ceiling is /usr/bin/time's instruction count, elsewhere user CPU time.
func TestSplitAbsentCost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module splitabsent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(splitAbsentProg), 0o644); err != nil {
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
	if got, want := strings.TrimSpace(stdout.String()), "17500000"; got != want {
		t.Fatalf("stdout %q, want %q", got, want)
	}
	const maxInsn = 650_000_000
	const maxUser = 300 * time.Millisecond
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
			t.Fatalf("%d instructions, want at most %d (a split with an absent separator grew an empty list again?)", n, maxInsn)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > maxUser {
		t.Fatalf("user time %v, want at most %v", u, maxUser)
	}
}
