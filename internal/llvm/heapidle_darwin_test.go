package llvm

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"path/filepath"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// footprintKiB is the footprint of process pid (macOS footprint(1): the
// memory the system charges it, which MADV_FREE_REUSABLE pages leave).
func footprintKiB(t *testing.T, pid int) int {
	t.Helper()
	out, err := exec.Command("footprint", "-f", "bytes", "--noCategories", strconv.Itoa(pid)).Output()
	if err != nil {
		t.Fatalf("footprint %d: %v\n%s", pid, err, out)
	}
	m := regexp.MustCompile(`Footprint: (\d+) B`).FindStringSubmatch(string(out))
	if m == nil {
		t.Fatalf("footprint %d: no total:\n%s", pid, out)
	}
	n, _ := strconv.Atoi(m[1])
	return n / 1024
}

// TestRuntimeHeapIdleDarwin runs testdata/rt/heapidlefp (decision 0676 on
// darwin, task #2495): about 64 MB of small blocks made and freed, then
// three age pass periods idle; the footprint must come back to within 12
// MB of its value before the burst, and count the pages again while a
// second burst holds them (MADV_FREE_REUSE). Before the port the sweep
// ran on Linux only and the free lists kept the whole burst.
func TestRuntimeHeapIdleDarwin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS footprint")
	}
	if _, err := exec.LookPath("footprint"); err != nil {
		t.Skip("no footprint(1)")
	}
	dir := filepath.Join("testdata", "rt", "heapidlefp")
	for _, be := range []string{xotool.BackendArm64, xotool.BackendLLVM} {
		be := be
		t.Run(be, func(t *testing.T) {
			if be == xotool.BackendArm64 && runtime.GOARCH != "arm64" {
				t.Skip("the arm64 backend runs on arm64 hosts")
			}
			t.Parallel()
			res, err := xotool.Build([]string{dir}, xotool.Options{Backend: be, Env: libcEnv()})
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			if res.Dir != "" {
				defer os.RemoveAll(res.Dir)
			}
			if res.Failed {
				t.Fatalf("build failed:\n%s", res.Output)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			cmd := testtmp.Guard(exec.CommandContext(ctx, res.Binaries[xotool.Host()]))
			cmd.Env = os.Environ()
			in, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			outp, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer cmd.Wait()
			defer in.Close()
			r := bufio.NewReader(outp)
			// at each phase the program waits for a line: the footprint then
			fp := map[string]int{}
			var last string
			for _, phase := range []string{"before", "peak", "after", "held"} {
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						t.Fatalf("waiting for %q: %v (last line %q)", phase, err, last)
					}
					last = strings.TrimSpace(line)
					if last == phase {
						break
					}
				}
				fp[phase] = footprintKiB(t, cmd.Process.Pid)
				if _, err := io.WriteString(in, "\n"); err != nil {
					t.Fatal(err)
				}
			}
			rest, _ := io.ReadAll(r)
			t.Logf("footprint before %d KiB, peak %d KiB, after %d KiB, held again %d KiB", fp["before"], fp["peak"], fp["after"], fp["held"])
			if !regexp.MustCompile(`(?m)^reuse ok$`).Match(rest) {
				t.Errorf("the second burst, on the pages given back, read wrong:\n%s", rest)
			}
			if fp["peak"]-fp["before"] < 32*1024 {
				t.Fatalf("the burst added only %d KiB: it no longer measures the free lists", fp["peak"]-fp["before"])
			}
			if fp["after"]-fp["before"] > 12*1024 {
				t.Errorf("after three idle periods the footprint is %d KiB over its value before the burst (want at most 12288): the free lists kept the burst", fp["after"]-fp["before"])
			}
			if fp["held"]-fp["before"] < 32*1024 {
				t.Errorf("while the second burst holds the reused pages the footprint is only %d KiB over its value before (want at least 32768): reused pages are not counted (MADV_FREE_REUSE)", fp["held"]-fp["before"])
			}
		})
	}
}
