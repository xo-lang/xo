package repotest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSeedCutTestsPrivateCache: each go test of seed-cut.sh's step 2
// runs with XO_CACHE_HOME under the cut's WORKDIR, so the caches it
// exercises start empty: from the cutter's user cache, a module check
// entry written before 59acdc8c18 made the seed xo refuse
// std/native/log.xo:25 (XO1406) and stopped the 0.61.0 cut, 2026-12-13
// (task #2158).
func TestSeedCutTestsPrivateCache(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "scripts", "seed-cut.sh"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, `step "2. `)
	// steps 2 and 3 (the -short tests run in step 3 beside the fixed point
	// since 2026-12-16), up to step 4
	j := strings.Index(s, `step "4. `)
	if i < 0 || j < i {
		t.Fatal("scripts/seed-cut.sh: no step 2 before step 4")
	}
	n := 0
	for _, l := range strings.Split(s[i:j], "\n") {
		if !strings.Contains(l, "go test ") || strings.HasPrefix(strings.TrimSpace(l), "#") || strings.HasPrefix(l, "step ") {
			continue
		}
		n++
		if !strings.Contains(l, `XO_CACHE_HOME="$work/`) {
			t.Errorf("seed-cut.sh steps 2-3 run go test without XO_CACHE_HOME under WORKDIR:\n%s", l)
		}
	}
	if n == 0 {
		t.Error("seed-cut.sh steps 2-3 run no go test")
	}
}
