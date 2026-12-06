package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// internal/repotest/prelease.txt lists the fast tests offload-gate.sh runs
// on the Mac before a gate's lease when its steps include repo (task
// #1604): each named test must be a test of this package, so a rename
// cannot drop it from the check without notice, and none may skip under
// -short, since the check runs with -short.
func TestPreleaseListed(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "internal/repotest/prelease.txt"))
	if err != nil {
		t.Fatal(err)
	}
	srcs, err := filepath.Glob(filepath.Join(root, "internal/repotest/*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	bodies := map[string]string{}
	head := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(t \*testing\.T\) \{$`)
	for _, f := range srcs {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(src)
		ms := head.FindAllStringSubmatchIndex(s, -1)
		for i, m := range ms {
			end := len(s)
			if i+1 < len(ms) {
				end = ms[i+1][0]
			}
			bodies[s[m[2]:m[3]]] = s[m[0]:end]
		}
	}
	n := 0
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		n++
		body, ok := bodies[line]
		if !ok {
			t.Errorf("prelease.txt names %s, which is not a test of internal/repotest", line)
			continue
		}
		if strings.Contains(body, "testing.Short()") {
			t.Errorf("prelease.txt names %s, which reads testing.Short(): the pre-lease check runs -short, so it may skip there", line)
		}
	}
	if n == 0 {
		t.Error("prelease.txt names no test")
	}
}
