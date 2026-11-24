package llvm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestGoldenRelease: the programs under testdata/release show what a
// release build changes (core 8): contracts marked `requires(debug)` or
// `ensures(debug)` are compiled out, and error frames drop parameter
// values only on request (decision 0092). Each want.VARIANT.txt is the
// whole run (fullRunOpts: a fault's traceback block and the crash bundle
// line left out) on LLVM (-golden-update writes it) and, on an arm64
// host, arm64. internal/gen ran these on the Go backend until it was
// removed (decision 0746 stage 4).
func TestGoldenRelease(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds every release program three ways on each native backend")
	}
	dirs, err := filepath.Glob(filepath.Join("testdata", "release", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no release programs")
	}
	variants := []struct {
		want string
		opts xotool.Options
	}{
		{"want.debug.txt", xotool.Options{}},
		{"want.release.txt", xotool.Options{Release: true}},
		{"want.release_noargs.txt", xotool.Options{Release: true, NoErrorArgs: true}},
	}
	for _, dir := range dirs {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			for _, v := range variants {
				wantPath := filepath.Join(dir, v.want)
				want, err := os.ReadFile(wantPath)
				if os.IsNotExist(err) {
					// -golden-update rewrites existing files only
					continue
				}
				if *updateGolden {
					o := v.opts
					o.Backend = xotool.BackendLLVM
					if err := os.WriteFile(wantPath, []byte(fullRunOpts(t, dir, o)), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				for _, be := range nativeBackends() {
					o := v.opts
					o.Backend = be
					if got := fullRunOpts(t, dir, o); got != string(want) {
						t.Errorf("%s on %s differs\n--- want\n%s\n--- %s\n%s", v.want, be, want, be, got)
					}
				}
			}
		})
	}
}
