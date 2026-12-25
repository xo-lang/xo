package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestStdPartsEvicted: a darwin std store that lost one of its part
// objects (the cache's prune takes files one at a time) counts as missing
// and is built again, and a whole one is reused. The store alone was
// checked, so every separately compiled program linked without a working
// debug map until std's key changed (2026-12-25: 14 of 100 parts gone,
// TestDebugLineInlined and three others failed on one machine).
func TestStdPartsEvicted(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds std's store")
	}
	if !native() || runtime.GOOS != "darwin" {
		t.Skip("only a darwin store has part objects")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdparts-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	stdcache := func() string {
		cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
		cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"))
		out, err := stdRun(cmd.Output)
		if err != nil {
			t.Fatalf("xo dev stdcache: %v", err)
		}
		lines := strings.Fields(string(out))
		if len(lines) != 2 {
			t.Fatalf("xo dev stdcache printed %q, want the store and the facts", out)
		}
		return lines[0]
	}
	objects := func(store string) []string {
		found, err := filepath.Glob(store + ".parts/*.o")
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	store := stdcache()
	all := objects(store)
	if len(all) < 2 {
		t.Fatalf("the store has %d part objects, want several", len(all))
	}
	built, err := os.Stat(store)
	if err != nil {
		t.Fatal(err)
	}
	stdcache()
	again, err := os.Stat(store)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(built, again) {
		t.Error("a store with all its parts was built again")
	}
	for _, gone := range [][]string{all[:1], all} {
		for _, f := range gone {
			if err := os.Remove(f); err != nil {
				t.Fatal(err)
			}
		}
		stdcache()
		if got := objects(store); len(got) != len(all) {
			t.Errorf("after %d of %d part objects were removed, the next build left %d, want all", len(gone), len(all), len(got))
		}
	}
}
