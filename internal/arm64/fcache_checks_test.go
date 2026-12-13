package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestFrontCacheReplayRenamesCheckCallees: a body replayed from another
// program's front end cache entry numbers its closures as this build does,
// and its unwinding checks must name them so too. sql.date_time's closures
// are fn16 and fn17 when sql_conv records its entry and fn10 and fn11 in
// native_sql; the checks after its calls of the first kept fn16, which
// names no function in native_sql, so prune_unwind took that closure for
// one that cannot fault and dropped the landings after two of its calls
// (task #2080, issue #1992: date_time 3812 bytes warm, 3796 cold, and
// chain_pads' pads after it moved). native_sql built into the cache
// sql_conv filled must be the file it is built with the cache off.
func TestFrontCacheReplayRenamesCheckCallees(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fecheck-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	golden := filepath.Join("..", "llvm", "testdata", "golden")
	build := func(prog, out, cache string) []byte {
		t.Helper()
		// one file name for every build: a darwin binary's signature
		// names its file
		exe := filepath.Join(work, out, progExe)
		cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", exe, "."))
		cmd.Dir = filepath.Join(golden, prog)
		env := []string{"XO_BACKEND_CACHE=off"}
		if cache != "" {
			env = []string{"XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR=" + filepath.Join(work, cache)}
		}
		cmd.Env = append(os.Environ(), env...)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", prog, err, log)
		}
		b, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	cold := build("native_sql", "cold", "")
	build("sql_conv", "conv", "cache")
	warm := build("native_sql", "warm", "cache")
	if !bytes.Equal(cold, warm) {
		t.Errorf("native_sql built into the cache sql_conv filled differs from its cache-off build (%d and %d bytes): a replayed body's checks name the recorder's closures", len(warm), len(cold))
	}
}
