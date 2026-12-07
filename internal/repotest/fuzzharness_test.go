package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestFuzzHarnessesExist: every fuzz test scripts/stdproven/main.go's
// harnesses name is still a func in internal/stdtest. Retiring a harness
// (decision 0764 item 7) deletes its *fuzz_test.go, and its harness line
// must go in the same push: #1505 retired the yaml, textproto and x509
// harnesses and left their lines, and stdproven's TestEveryFuzzHasHarness,
// which runs only in main's -short checks, failed there (task #1535,
// 2026-12-05). Here it runs in every push's fast checks.
func TestFuzzHarnessesExist(t *testing.T) {
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(root, "scripts", "stdproven", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`\{"(Test[A-Za-z0-9]+Fuzz)", "XO_`).FindAllSubmatch(src, -1)
	if len(named) == 0 {
		// task #1543 retired the last Go harness (pty): every harness is
		// a std test file now, so the table names .xo files only
		if !regexp.MustCompile(`\{"std/[a-z0-9_/]+_test\.xo", ""\}`).Match(src) {
			t.Fatal("scripts/stdproven/main.go names no fuzz harness: the pattern no longer matches its harnesses table")
		}
		return
	}
	files, err := filepath.Glob(filepath.Join(root, "internal", "stdtest", "*_test.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no internal/stdtest test files: %v", err)
	}
	fn := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9]+Fuzz)\(`)
	found := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fn.FindAllSubmatch(b, -1) {
			found[string(m[1])] = true
		}
	}
	for _, m := range named {
		if !found[string(m[1])] {
			t.Errorf("scripts/stdproven/main.go names harness test %s, which is in no internal/stdtest/*_test.go file: remove its harness line with the retired test", m[1])
		}
	}
}
