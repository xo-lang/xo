package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestF32ThreadKeepsRcOps: the Float32 round trip fold (ssa nonnan.xo
// thread_widen_edges) sends a fast edge past its join's branch block; a
// branch block that also held a reference count's release (no uses) had
// it skipped on that path, and the inlined module failed verification
// ("edge to b117 holds {v413:1}, another predecessor {}", golden
// binary_codecs under XO_INLINE_STRICT=1, task #1925, from #1872's third
// fold call past sink_jump_args). The golden builds verified.
func TestF32ThreadKeepsRcOps(t *testing.T) {
	t.Parallel()
	cli, err := xotool.Command()
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	src, err := filepath.Abs(filepath.Join("..", "llvm", "testdata", "golden", "binary_codecs"))
	if err != nil {
		t.Fatal(err)
	}
	args := append(append([]string{}, cli[1:]...), "build", "--backend=arm64", "-o", filepath.Join(dir, progExe), src)
	cmd := testtmp.Guard(exec.Command(cli[0], args...))
	cmd.Env = append(os.Environ(), "XO_INLINE_STRICT=1", "XO_BACKEND_CACHE=off")
	out, err := cmd.CombinedOutput()
	if err != nil || strings.Contains(string(out), "does not verify") {
		t.Fatalf("binary_codecs with XO_INLINE_STRICT=1: %v\n%s", err, out)
	}
}
