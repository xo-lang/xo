package repotest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLeadXobuildDarwin (task #1827): a lead script that builds bin/xo
// (go run ./scripts/xobuild) in heavy.sh's gate class names
// HEAVY_DARWIN=1. Every xobuild call has one xw shape (xobuild:-:), whose
// gate-class median passed 2 min on 2026-12-08 (2m13s), and heavy.sh then
// refuses a gate-class run of it with exit 68 unless it needs this Mac:
// the scheduled Windows debugger check (win-debug-run.sh) failed every
// run, and pushq.sh's rebuild of a stale bin/xo would have refused the
// push. The build is of the worktree's own bin/xo, so it is darwin work.
func TestLeadXobuildDarwin(t *testing.T) {
	needLeadScripts(t)
	dir := filepath.Join(root, "scripts", "lead")
	var files []string
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !fi.IsDir() && strings.HasSuffix(p, ".sh") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "#") || !strings.Contains(l, "HEAVY_CLASS=gate") || !strings.Contains(l, "scripts/xobuild") {
				continue
			}
			n++
			if !strings.Contains(l, "HEAVY_DARWIN=1") {
				rel, _ := filepath.Rel(root, p)
				t.Errorf("%s:%d: a gate-class xobuild without HEAVY_DARWIN=1 (heavy.sh refuses it with exit 68 once xobuild's median passes 2 min): %s", rel, i+1, strings.TrimSpace(l))
			}
		}
	}
	if n == 0 {
		t.Fatal("no gate-class xobuild call found in scripts/lead: the test's pattern no longer matches pushq.sh's rebuild")
	}
}
