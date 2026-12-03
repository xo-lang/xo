package devgoldens

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestBuildEachRiscv64Continues builds two goldens in one build-each
// worker with the native riscv64 backend: both must be built. The riscv64
// link exited the process after its first program, so a build-each over
// the goldens built one per worker and stopped with exit 0 (task #1175:
// a run over 1,010 goldens built 4).
func TestBuildEachRiscv64Continues(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	g := filepath.Join(root, "internal", "llvm", "testdata", "golden")
	names := []string{"abs_fault", "addr_keep_cross"}
	args := []string{"dev", "build-each", "--backend=riscv64", "--targets=linux/riscv64", "--"}
	for _, n := range names {
		args = append(args, filepath.Join(tmp, "bin", n), filepath.Join(g, n))
	}
	if err := os.MkdirAll(filepath.Join(tmp, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, args...))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root,
		"XO_BUILD_DIR="+filepath.Join(tmp, "build"),
		"XO_BACKEND_CACHE=off", "XO_BACKEND_CACHE_DIR="+filepath.Join(tmp, "bc"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("build-each: %v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	if n := strings.Count(stdout.String(), "== built "); n != len(names) {
		t.Errorf("build-each built %d of %d programs:\n%s\n%s", n, len(names), stdout.String(), stderr.String())
	}
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(tmp, "bin", n)); err != nil {
			t.Errorf("%s: no binary: %v", n, err)
		}
	}
}
