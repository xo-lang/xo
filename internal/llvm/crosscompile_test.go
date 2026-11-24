package llvm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestCrossCompile builds a program for linux/amd64, darwin/arm64,
// windows/amd64, and wasip1/wasm (core 12.1) with the default (native)
// backend. internal/gen ran it on the Go backend until it was removed
// (decision 0746 stage 4).
func TestCrossCompile(t *testing.T) {
	if testing.Short() {
		t.Skip("cross builds are slow")
	}
	dir := filepath.Join("testdata", "golden", "scope_tasks")
	out := t.TempDir()
	targets := []string{"linux/amd64", "darwin/arm64", "windows/amd64", "wasi/wasm32"}
	res, err := xotool.Build([]string{dir}, xotool.Options{Targets: strings.Join(targets, ","), Out: out})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, tg := range targets {
		// xo names wasi/wasm32 wasip1/wasm (xotool.Target)
		bin := res.Binaries[xotool.Target(tg)]
		fi, err := os.Stat(bin)
		if err != nil || fi.Size() == 0 {
			t.Errorf("%s: no binary at %s", tg, bin)
		}
	}
	if len(res.Binaries) != 4 {
		t.Errorf("got %d binaries, want 4", len(res.Binaries))
	}
}
