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

// isProfileOutput is a profile a `xo --profile` run left at the repository
// root: a pprof profile, or the summary xo writes beside it (1aff9e6b85
// committed both, task #1579). Only the root: a testdata corpus may hold
// one on purpose.
func isProfileOutput(p string) bool {
	if strings.Contains(p, "/") {
		return false
	}
	return strings.HasSuffix(p, ".pprof") || p == "xo-cpu.txt"
}

// TestNoTrackedBinaries fails when a tracked file outside testdata is a
// Mach-O, ELF or PE executable: a `go build` at the root committed with
// `git add -A` (17e51c39fc added a 4.8 MB stdproven, removed by task
// #1539). A tracked profile output at the root fails it too (task #1579).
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
	var bad, profiles []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" || knownBinaries[p] || strings.Contains(p, "testdata/") {
			continue
		}
		if isProfileOutput(p) {
			profiles = append(profiles, p)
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
	if len(profiles) > 0 {
		t.Errorf("tracked profile outputs at the repository root (git rm --cached them and add them to .gitignore): %s", strings.Join(profiles, ", "))
	}
}
