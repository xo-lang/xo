package repotest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// knownBinaries are tracked executables the check allows. Empty: the two
// older ones (bench/perf/llvm/go/llperfgo, scripts/lead/heavyd/heavyd)
// were build outputs, removed by task #1539 (lead, 2026-12-05).
var knownBinaries = map[string]bool{}

// TestNoTrackedBinaries fails when a tracked file outside testdata is a
// Mach-O, ELF or PE executable: a `go build` at the root committed with
// `git add -A` (17e51c39fc added a 4.8 MB stdproven, removed by task
// #1539).
func TestNoTrackedBinaries(t *testing.T) {
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Skipf("git ls-files: %v", err)
	}
	magic := [][]byte{{0xcf, 0xfa, 0xed, 0xfe}, {0x7f, 'E', 'L', 'F'}, {'M', 'Z'}}
	var bad []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" || knownBinaries[p] || strings.Contains(p, "testdata/") {
			continue
		}
		f, err := os.Open(filepath.Join(root, p))
		if err != nil {
			continue
		}
		h := make([]byte, 4)
		n, _ := f.Read(h)
		f.Close()
		for _, m := range magic {
			if n >= len(m) && bytes.Equal(h[:len(m)], m) {
				bad = append(bad, p)
				break
			}
		}
	}
	if len(bad) > 0 {
		t.Errorf("tracked executables (git rm --cached them and add them to .gitignore): %s", strings.Join(bad, ", "))
	}
}
