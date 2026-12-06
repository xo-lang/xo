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

// csvFormatProg formats 20,000 rows of six fields (plain and quoted
// fields, a doubled quote, an empty field) 10 times, as bench/perf/csv
// format does.
const csvFormatProg = `use std/csv

fn main(os: Os) {
  var rows: List[List[Str]] = []
  for i in 0..20000 {
    rows.push(["${i}", "name${i % 97}", "quoted, field ${i}", "", "say \"hi\" ${i % 13}", "tail${i % 7}"])
  }
  var sum = 0
  for _ in 0..10 {
    sum += csv.format(rows).len()
  }
  os.stdio.println("${sum}")
}
`

// TestCsvFormatCost guards csv.format's quoting test (task #1557): one
// pass over a field's bytes for an ASCII sep, as Go's fieldNeedsQuotes,
// where four scans (the sep, then each special byte) ran. The ceiling sits
// between the two counts on the Mac (2026-12-05: 688M instructions
// before, 527M after). On darwin the ceiling
// is /usr/bin/time's instruction count, elsewhere user CPU time.
func TestCsvFormatCost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module csvformat\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(csvFormatProg), 0o644); err != nil {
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
	if got, want := strings.TrimSpace(stdout.String()), "11203240"; got != want {
		t.Fatalf("stdout %q, want %q", got, want)
	}
	const maxInsn = 590_000_000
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
			t.Fatalf("%d instructions, want at most %d (csv.format's quoting test back to four scans a field?)", n, maxInsn)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > maxUser {
		t.Fatalf("user time %v, want at most %v", u, maxUser)
	}
}
