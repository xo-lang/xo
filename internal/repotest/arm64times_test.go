package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestArm64TimesCovered: every top-level test in internal/arm64/*_test.go
// has a row in scripts/gatelib/arm64-test-times.txt (SECONDS NAME), the
// weights gate.sh's arm64_rest_shard deals full.yml's arm64 rest shards
// by (task #1845: round robin put the cache and sepcomp tests together
// and one shard took 85.8 min against 33.9). A new test adds its row in
// the same change (an estimate until scripts/lead/arm64-times-refresh.sh
// RUN_ID rewrites the file), so the table cannot go stale unseen; a row
// whose test is gone is refused too.
func TestArm64TimesCovered(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root, "scripts", "gatelib", "arm64-test-times.txt"))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]bool{}
	for i, l := range strings.Split(string(data), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Fields(l)
		if len(f) != 2 {
			t.Errorf("arm64-test-times.txt:%d: want SECONDS NAME, got %q", i+1, l)
			continue
		}
		if n, err := strconv.Atoi(f[0]); err != nil || n < 1 {
			t.Errorf("arm64-test-times.txt:%d: seconds %q is not a whole number of at least 1", i+1, f[0])
		}
		if rows[f[1]] {
			t.Errorf("arm64-test-times.txt:%d: %s has two rows", i+1, f[1])
		}
		rows[f[1]] = true
	}
	files, err := filepath.Glob(filepath.Join(root, "internal", "arm64", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]*)\(t \*testing\.T\)`)
	tests := map[string]bool{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			tests[m[1]] = true
		}
	}
	if len(tests) == 0 {
		t.Fatal("no Test functions found in internal/arm64")
	}
	var missing, gone []string
	for n := range tests {
		if !rows[n] {
			missing = append(missing, n)
		}
	}
	for n := range rows {
		if !tests[n] {
			gone = append(gone, n)
		}
	}
	sort.Strings(missing)
	sort.Strings(gone)
	if len(missing) > 0 {
		t.Errorf("internal/arm64 tests with no row in scripts/gatelib/arm64-test-times.txt (add SECONDS NAME, an estimate is fine, or run scripts/lead/arm64-times-refresh.sh RUN_ID): %s", strings.Join(missing, " "))
	}
	if len(gone) > 0 {
		t.Errorf("rows in scripts/gatelib/arm64-test-times.txt for tests internal/arm64 no longer has: %s", strings.Join(gone, " "))
	}
}
