package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// stdWallBudgets is TestStdChecks' wall budget step (task #1976): a std
// test asserts no fixed wall or CPU budget, which a slow build (--race,
// --check=free,guard) or a loaded host passes many times over. A scaling
// guard measures with testing.growth, its time at n against n / 8. A
// budget that is the point of its test (a blocked call ends promptly, a
// speed guard at one size, with_budget's own test) carries `// wall budget:
// REASON` on its line or the line before.
func stdWallBudgets(t *testing.T, root string) {
	t.Helper()
	std := filepath.Join(root, "std")
	err := filepath.WalkDir(std, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if e.Name() == "testdata" || e.Name() == ".xo" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.xo") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		for _, line := range wallBudgetLines(string(b)) {
			t.Errorf("%s:%d: a fixed wall or CPU budget in a test: measure a scaling guard with testing.growth (its time at n against n / 8), or mark a budget that is the test's point with `// wall budget: REASON` (task #1976)", filepath.ToSlash(rel), line)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// wallBudgetRE matches a budget assertion: task.budget(cpu: ...), or an
// expect or same of a duration (now() - start, took) under a literal.
var wallBudgetRE = regexp.MustCompile(`budget\(cpu:|(?:expect|same)\(.*(?:now\(\) - \w+|\b\w+) < [0-9_]+(?:ns|us|ms|s|m|h)\b`)

// wallBudgetLines gives the 1-based lines of src with an unmarked budget.
func wallBudgetLines(src string) []int {
	var out []int
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		s := strings.TrimSpace(l)
		if strings.HasPrefix(s, "//") || !wallBudgetRE.MatchString(l) {
			continue
		}
		if strings.Contains(l, "// wall budget:") || (i > 0 && strings.Contains(lines[i-1], "// wall budget:")) {
			continue
		}
		out = append(out, i+1)
	}
	return out
}

func TestWallBudgetLines(t *testing.T) {
	src := `test "a" uses clock {
  let start = os.clock.now()
  let r = task.with_budget(os.clock, task.budget(cpu: 2s), fn() -> Int ! Str { Ok(1) })
  expect(os.clock.now() - start < 2s) == true
  expect(took < 100ms) == true
  same(os.clock.now() - start < 2s, "under 2 s")
  // wall budget: a blocked read ends promptly
  expect(os.clock.now() - t0 < 5s)
  expect(os.clock.now() - t0 < 5s) // wall budget: the same, on the line
  expect(big < floor * 15) == true
  let floor = if small < 10ms { 10ms } else { small }
  // expect(took < 1s) in a comment
  expect(testing.growth(1000, fn(n: Int) -> Int ! Str { Ok(n) }).or_fault("growth")) < 24.0
}`
	got := wallBudgetLines(src)
	want := []int{3, 4, 5, 6}
	if len(got) != len(want) {
		t.Fatalf("got lines %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got lines %v, want %v", got, want)
		}
	}
}
