package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestLoopVecSameOutput: test/codegen/loopvec (decision 0758 stage 3, task
// #713) prints every List[Int] reduction (wrapping_add, xor over every
// range of lists of length 0 to 37, and, or, min, max) the same with
// XO_PASSES=+vec_loops as without it, and the pass changes the program
// (its loops got vector loops). xo dev codegen checks the NEON patterns.
func TestLoopVecSameOutput(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("arm64 hosts only")
	}
	if testing.Short() {
		t.Skip("builds a program twice")
	}
	dir := filepath.Join("..", "..", "test", "codegen", "loopvec")
	build := func(env ...string) ([]byte, string) {
		t.Helper()
		res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64, Env: append([]string{"XO_BACKEND_CACHE=off", "XO_BIN_CACHE=off"}, env...)})
		if err != nil {
			t.Fatalf("build %v: %v", env, err)
		}
		if res.Dir != "" {
			d := res.Dir
			t.Cleanup(func() { os.RemoveAll(d) })
		}
		if res.Failed {
			t.Fatalf("build %v failed:\n%s", env, res.Output)
		}
		bin := res.Binaries[xotool.Host()]
		b, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bin).CombinedOutput()
		if err != nil {
			t.Fatalf("run %v: %v\n%s", env, err, out)
		}
		return b, string(out)
	}
	offBin, off := build()
	onBin, on := build("XO_PASSES=+vec_loops")
	if on != off {
		t.Errorf("with XO_PASSES=+vec_loops printed\n%s\nwithout it\n%s", on, off)
	}
	if bytes.Equal(onBin, offBin) {
		t.Errorf("XO_PASSES=+vec_loops left the program unchanged: no loop got a vector loop")
	}
}
