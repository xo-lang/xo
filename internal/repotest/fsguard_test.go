package repotest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// fsGuardCall is a call a std test makes to reach the real file system
// below the test world: the test world's flags (twflags.fake), the
// runtime's file layer (sysio.layer, can_map, fs_*). The checker sees no
// fs effect in them, so a test without `uses fs` runs with the file
// system faked even under --real: its guard is false and its body never
// runs, and the runner reports it passed (task #1883: two header slot
// tests and heapos' mapped_obj test, which failed once it ran).
var fsGuardCall = regexp.MustCompile(`twflags\.fake\(|sysio\.layer\(\)|sysio\.can_map\(|sysio\.fs_[a-z_]+\(`)

// testHead is a test's first line: its name and what follows it up to
// the brace that opens its body (`uses (fs, clock)`).
var testHead = regexp.MustCompile(`(?m)^test "((?:[^"\\]|\\.)*)"([^{\n]*)\{`)

var usesFs = regexp.MustCompile(`\bfs\b`)

// TestStdTestFsGuardsDeclareFs fails for a std test that calls into the
// real file system's layer without `uses fs`: a test that can never run
// its body must not pass.
func TestStdTestFsGuardsDeclareFs(t *testing.T) {
	err := filepath.WalkDir(filepath.Join(root, "std"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "_test.xo") {
			return err
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(src)
		for _, m := range testHead.FindAllStringSubmatchIndex(s, -1) {
			body := s[m[1]:testBodyEnd(s, m[1])]
			call := fsGuardCall.FindString(body)
			if call == "" || usesFs.MatchString(s[m[4]:m[5]]) {
				continue
			}
			rel, _ := filepath.Rel(root, p)
			line := strings.Count(s[:m[0]], "\n") + 1
			t.Errorf("%s:%d: test %q calls %s without `uses fs`: the test world fakes the file system, so its guard is false and the body never runs; add `uses fs` (task #1883)", rel, line, s[m[2]:m[3]], call)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// testBodyEnd is the index past the brace that closes the body opened
// just before i (braces counted; a test body's strings rarely hold one,
// and a miscount only widens the text searched).
func testBodyEnd(s string, i int) int {
	depth := 1
	for ; i < len(s) && depth > 0; i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
		}
	}
	return i
}
