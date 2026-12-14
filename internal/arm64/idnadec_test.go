package arm64

import (
	"bytes"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestIdnaDecodeCost guards std/idna's decode path (task #2215): to_unicode
// of the eight punycode names bench/perf/idna's dec case uses, 4,000
// rounds, checksum 508000. validate_from_puny built a rune List per label
// (prelude.str_runes) and decode grew its output List from empty; decoding
// with Bytes.decode_rune and preallocating the output took the Mac from
// 302,203,008 instructions to 283,435,718. The row's dec case went from
// 0.882 of Go to 0.794 on linux/amd64 (30 rounds; the old arm64 host 1
// row was 1.047). On darwin the ceiling is /usr/bin/time's instruction
// count, elsewhere user CPU time.
func TestIdnaDecodeCost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	res, err := sharedBuild("testdata/idnadec", xotool.Options{Backend: xotool.BackendArm64})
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
	if got, want := strings.TrimSpace(stdout.String()), "508000"; got != want {
		t.Fatalf("stdout %q, want %q", got, want)
	}
	const maxInsn = 295_000_000
	const maxUser = 200 * time.Millisecond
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
			t.Fatalf("%d instructions, want at most %d (std/idna's decode path allocating a rune list per label again?)", n, maxInsn)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > maxUser {
		t.Fatalf("user time %v, want at most %v", u, maxUser)
	}
}
