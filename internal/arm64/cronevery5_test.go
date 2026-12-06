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

// cronEvery5Prog takes 100,000 fire times in a row of "*/5 * * * *", each
// from the one before, as bench/perf/cron every5 does.
const cronEvery5Prog = `use std/cron

fn main(os: Os) {
  let s = cron.parse("*/5 * * * *").ok() ?? fault("parse")
  var t = Time.from_unix(1700000000)
  var sum = 0
  for _ in 0..100000 {
    t = s.next(t) ?? fault("none")
    sum += t.unix() % 1000000000
  }
  os.stdio.println("${sum}")
}
`

// TestCronEvery5Cost guards Schedule.next's minute and second loops (task
// #1557): each step reads its one field from t plus the zone's offset,
// where it built a whole civil date a step (59 a call for a schedule
// firing on the minute). The ceiling sits between the two counts on the
// Mac (2026-12-05: 1,711M instructions before, 768M after). On darwin
// the ceiling is /usr/bin/time's instruction count, elsewhere user CPU
// time.
func TestCronEvery5Cost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module cronevery5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(cronEvery5Prog), 0o644); err != nil {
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
	if got, want := strings.TrimSpace(stdout.String()), "71499995000000"; got != want {
		t.Fatalf("stdout %q, want %q", got, want)
	}
	const maxInsn = 1_200_000_000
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
			t.Fatalf("%d instructions, want at most %d (cron's minute and second loops back to a civil date a step?)", n, maxInsn)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > maxUser {
		t.Fatalf("user time %v, want at most %v", u, maxUser)
	}
}
