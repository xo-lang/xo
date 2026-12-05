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

// TestRuntimeHeapBumpTail runs testdata/rt/heapbumptail (task #1208): the
// program carves blocks from a pooled run until the bump moves on to the
// next run, sweeps (internal.heap_region(37)) so the units the moves freed
// elsewhere go first, frees the first run's blocks and sweeps again. The
// second sweep must give back the whole run: the
// run's bump tail, never carved, goes to a free list when the bump moves
// (heapos.bump_retire). Before, the tail sat on no list, its unit was
// never whole free and never pooled again, and xo dev build-each's worker
// held thousands of such units (the sweep gave back 0 of 1). Linux only,
// as the sweep.
func TestRuntimeHeapBumpTail(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the sweep runs on Linux only")
	}
	dir := filepath.Join("testdata", "rt", "heapbumptail")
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
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			out, err := testtmp.Guard(exec.CommandContext(ctx, res.Binaries[xotool.Host()])).CombinedOutput()
			if err != nil {
				t.Fatalf("run: %v\n%s", err, out)
			}
			get := func(k string) int {
				m := regexp.MustCompile(`(?m)^` + k + ` (\d+)$`).FindStringSubmatch(string(out))
				if m == nil {
					t.Fatalf("no %q line:\n%s", k, out)
				}
				n, _ := strconv.Atoi(m[1])
				return n
			}
			run, swept := get("run"), get("swept")
			t.Logf("%s", out)
			if run == 0 {
				t.Fatalf("the bump took no pooled run: the program no longer measures the tail\n%s", out)
			}
			if swept != run {
				t.Errorf("the sweep gave back %d of the run's %d units (task #1208: the bump's tail must go to a free list when the bump moves, or its unit is never whole free)", swept, run)
			}
		})
	}
}
