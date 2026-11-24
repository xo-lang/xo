package stdtest

import (
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// Shared by the generated-corpus harnesses (moved from jsonfuzz_test.go
// when std/json's harness became a property test, task #816).

// jfPick is a random element of xs.
func jfPick(r *rand.Rand, xs []string) string { return xs[r.Intn(len(xs))] }

// runFuzzDir writes a generated test file of a public std module's cases
// into a temp directory and runs it with xo test on each backend, as
// TestStdCorpora runs a corpus: every generated test must pass.
// extra goes to xo test before the directory (--real for a program that uses net or clock).
func runFuzzDir(t *testing.T, file, content string, backends []string, cases int, extra ...string) {
	t.Helper()
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-fuzzdir-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	tests := testBlocks(content)
	if err := os.WriteFile(filepath.Join(work, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, b := range backends {
		args := append(append([]string{"test", "--backend=" + b}, extra...), work)
		cmd := testtmp.Guard(exec.Command(xo, args...))
		cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"))
		out, err := cmd.CombinedOutput()
		passed, failed, ok := probeSummary(string(out))
		if err != nil || !ok || failed != 0 || passed != tests {
			t.Fatalf("xo test --backend=%s: %v; %d passed, %d failed; the generated file holds %d tests (%d generated cases)\n%s", b, err, passed, failed, tests, cases, out)
		}
		t.Logf("%s: %d passed of %d tests (%d generated cases)", b, passed, tests, cases)
	}
}

// jfFieldsText is a record of a Time, a Bytes and a Duration field, each
// valid text a Go value prints, or that text changed the way a hostile
// body would (a byte replaced, deleted, inserted, cut), or null, or left
