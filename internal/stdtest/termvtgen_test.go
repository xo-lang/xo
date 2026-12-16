package stdtest

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestTermVtClusterTables: the generated section of std/term/vt.xo (the
// uax29 and displaywidth tables vt v0.1.0 splits and measures clusters
// with, task #2335) is what bench/perf/termvt/govendor/vtgen makes of the
// vendored libraries, so a hand edit or a library bump without
// regenerating fails here.
func TestTermVtClusterTables(t *testing.T) {
	if testing.Short() {
		t.Skip("asks uax29 and displaywidth about every code point")
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "-mod=vendor", "./vtgen", "-check", filepath.Join(root, "std", "term", "vt.xo"))
	cmd.Dir = filepath.Join(root, "bench", "perf", "termvt", "govendor")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vtgen -check: %v\n%s(regenerate with: cd bench/perf/termvt/govendor && go run -mod=vendor ./vtgen ../../../../std/term/vt.xo)", err, out)
	}
}
