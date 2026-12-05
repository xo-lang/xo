package llvm

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// sweepNowChunkBudget bounds the chunks testdata/rt/heapsweepnow maps from
// its second round to its last with internal.heap_region(37) after each
// round; sweepNowControlFloor is the least the same rounds map without it,
// so the program still measures what the sweep fixes (task #1208).
const (
	sweepNowChunkBudget  = 4
	sweepNowControlFloor = 12
)

// TestRuntimeHeapSweepNow runs testdata/rt/heapsweepnow (task #1208):
// twelve rounds each make and free 8 MiB of one prefixed class, a larger
// one each round. A class's free blocks serve only that class, so without
// a sweep each round maps new chunks (xo dev build-each's worker grew
// about a chunk a build); with internal.heap_region(37) after each round
// the whole free units go to the central pool and the next round carves
// them. Linux only: the sweep's pool units are advised (heapos.sweep).
func TestRuntimeHeapSweepNow(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the sweep runs on Linux only")
	}
	dir := filepath.Join("testdata", "rt", "heapsweepnow")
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
			run := func(sweep string) (int, int) {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				defer cancel()
				cmd := testtmp.Guard(exec.CommandContext(ctx, res.Binaries[xotool.Host()]))
				cmd.Env = append(os.Environ(), "XO_SWEEP_NOW="+sweep)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("run (XO_SWEEP_NOW=%s): %v\n%s", sweep, err, out)
				}
				get := func(k string) int {
					m := regexp.MustCompile(`(?m)^` + k + ` (\d+)$`).FindStringSubmatch(string(out))
					if m == nil {
						t.Fatalf("no %q line:\n%s", k, out)
					}
					n, _ := strconv.Atoi(m[1])
					return n
				}
				return get("chunks"), get("swept")
			}
			c0, _ := run("0")
			c1, swept := run("1")
			t.Logf("chunks mapped in rounds 2 to 12: %d without the sweep, %d with it (%d units swept)", c0, c1, swept)
			if c0 < sweepNowControlFloor {
				t.Fatalf("without the sweep the rounds mapped only %d chunks (want at least %d): the program no longer measures the class-bound free blocks", c0, sweepNowControlFloor)
			}
			if c1 > sweepNowChunkBudget {
				t.Errorf("with internal.heap_region(37) after each round the rounds mapped %d chunks, over the budget of %d (task #1208: the main heap's whole free units go to the central pool)", c1, sweepNowChunkBudget)
			}
		})
	}
}
