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

// itoaTextProg interpolates 2,000,000 Ints alone ("${n}", most of them 9
// or 10 digits, a fifth negative), as bench/perf/strconv itoa does.
const itoaTextProg = `fn main(os: Os) {
  var seed = 7
  var sum = 0
  for _ in 0..2000000 {
    seed = (seed * 1103515245 + 12345) % 2147483648
    var n = seed
    if seed % 5 == 0 {
      n = 0 - n
    }
    sum += "${n}".len()
  }
  os.stdio.println("${sum}")
}
`

// TestItoaTextCost guards the cost of an Int's text alone (task #1546).
// On the Mac (2026-12-05) the program retired 580M instructions when
// "${n}" appended to the empty literal (rs_push_word(s)'s generic path, a
// fresh 64-byte string) and 425M with num.int_text, which sizes the
// string once (bench/perf/strconv itoa 1.20 of Go before, 1.11 after).
// The ceiling sits between them. On darwin the ceiling is /usr/bin/time's
// instruction count, elsewhere user CPU time.
func TestItoaTextCost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module itoatext\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(itoaTextProg), 0o644); err != nil {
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
	if got, want := strings.TrimSpace(stdout.String()), "19366556"; got != want {
		t.Fatalf("stdout %q, want %q", got, want)
	}
	const maxInsn = 500_000_000
	const maxUser = 150 * time.Millisecond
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
			t.Fatalf("%d instructions, want at most %d (an Int's text alone left int_text's one sized string?)", n, maxInsn)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > maxUser {
		t.Fatalf("user time %v, want at most %v", u, maxUser)
	}
}
