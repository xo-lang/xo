package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestGoldenFilesNotShared: a golden program runs with its source directory
// as the working directory, and internal/arm64's TestGoldenRun, its
// TestWarmBuildSequence and internal/llvm's TestGolden can run the same
// program at once. native_sqlite_file wrote xo_sqlite_file_wal.db and
// xo_sqlite_file_del.db there by fixed names, so two runs removed each
// other's journal: "disk I/O error (SQLSTATE SQLITE_IOERR_DELETE_NOENT)"
// in the main check of 2026-11-27 06:05 (alert #217574), and an
// interrupted run left both files tracked in git (07b7a7d21e). Several
// copies run together here must each match want.txt.
func TestGoldenFilesNotShared(t *testing.T) {
	if !native() {
		t.Skip("the host is not arm64")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "llvm", "testdata", "golden", "native_sqlite_file"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := testtmp.Dir("xo-golden-cwd-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(out) })
	bin := filepath.Join(out, "prog")
	build := testtmp.Guard(exec.Command(xo, "build", "--backend=arm64", "-o", bin, "."))
	build.Dir = dir
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, b)
	}
	want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(want), "--- stdout\n")
	wantOut, _, _ := strings.Cut(rest, "--- stderr")
	const copies, rounds = 6, 3
	for r := 0; r < rounds; r++ {
		var wg sync.WaitGroup
		errs := make([]string, copies)
		for i := 0; i < copies; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				cmd := testtmp.Guard(exec.Command(bin))
				cmd.Dir = dir
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Run(); err != nil || stdout.String() != wantOut {
					errs[i] = "exit " + func() string {
						if err != nil {
							return err.Error()
						}
						return "0"
					}() + ": " + strings.TrimSpace(stderr.String()) + " stdout " + stdout.String()
				}
			}(i)
		}
		wg.Wait()
		for i, e := range errs {
			if e != "" {
				t.Errorf("round %d copy %d: %s", r, i, e)
			}
		}
	}
	for _, f := range []string{"xo_sqlite_file_wal.db", "xo_sqlite_file_del.db"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s is left in the source directory", f)
		}
	}
}
