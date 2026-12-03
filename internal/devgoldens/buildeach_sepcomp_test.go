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

// TestBuildEachSepcompDefault builds one golden in a build-each worker
// with --phase-times and XO_SEPCOMP=0: the worker's build must go through
// sepcomp_default, as `xo build` does, which says the std variant is off.
// build-each called build_native alone, so XO_SEPCOMP_LLVM=1 never took
// effect in the LLVM goldens (task #1207, found in #1205).
func TestBuildEachSepcompDefault(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "abs_fault")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "build-each", "--phase-times", "--", filepath.Join(tmp, "bin"), dir))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root,
		"XO_SEPCOMP=0", "XO_BUILD_DIR="+filepath.Join(tmp, "build"),
		"XO_BACKEND_CACHE=off", "XO_BACKEND_CACHE_DIR="+filepath.Join(tmp, "bc"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("build-each: %v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "== built ") {
		t.Fatalf("build-each built nothing:\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "std variant: off") {
		t.Errorf("build-each's build did not go through sepcomp_default (no \"std variant: off\" line with XO_SEPCOMP=0):\n%s", stderr.String())
	}
}
