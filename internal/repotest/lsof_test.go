package repotest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// lsofCall matches a line that runs lsof: a shell command, or an argument
// list in Go or TypeScript.
var lsofCall = regexp.MustCompile(`(^|[\s($])lsof\s+-|"lsof",`)

// TestLsofSkipsMounts checks that every lsof call in the scripts and the Go
// test tools passes -b. Without it lsof stat()s every mount point at
// startup, an external drive under /Volumes included, and macOS asked the
// owner several times a day whether "xw" (whose runner starts hangcheck.sh)
// may access files on a removable volume (task #2138).
func TestLsofSkipsMounts(t *testing.T) {
	var calls int
	for _, dir := range []string{"scripts", "internal/xotool"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "node_modules" || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			switch filepath.Ext(p) {
			case ".sh", ".go", ".ts":
			default:
				return nil
			}
			if strings.HasSuffix(p, "_test.go") || strings.HasSuffix(p, "_test.sh") || strings.HasSuffix(p, ".test.ts") {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for i, l := range strings.Split(string(b), "\n") {
				s := strings.TrimSpace(l)
				if strings.HasPrefix(s, "#") || strings.HasPrefix(s, "//") || strings.HasPrefix(s, "*") || !lsofCall.MatchString(l) {
					continue
				}
				calls++
				if !strings.Contains(l, "-b") {
					rel, _ := filepath.Rel(root, p)
					t.Errorf("%s:%d runs lsof without -b (it would stat every mount, a removable drive included): %s", rel, i+1, s)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// five with scripts/lead/, one (xotool's watchdog) in the public tree,
	// which leaves scripts/lead/ out (scripts/publish-removed.txt)
	want := 5
	if _, err := os.Stat(filepath.Join(root, "scripts", "lead")); err != nil {
		want = 1
	}
	if calls < want {
		t.Errorf("found %d lsof calls, want at least %d: the scan no longer sees them", calls, want)
	}
}
