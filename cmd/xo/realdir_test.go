package main

import (
	"os"
	"strings"
	"testing"
)

// TestRealTestsOwnBuildDir: a test binary built with --real holds the
// tests that declare effects, one built without leaves them out, so the
// two are built in directories of their own (task #1591). They shared
// one: a plain `xo test` that linked there between a --real run's link
// and its run left the --real run a binary without its effect tests, and
// the test that uses clock failed "no test with this index" (std/brotli
// and std/multipart in gates on a shared host, 2026-12-05). With a
// private XO_BUILD_DIR, the plain run and the --real run leave two
// directories, and each run still reports its own tests.
func TestRealTestsOwnBuildDir(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	bd := t.TempDir()
	setenv(t, "XO_BUILD_DIR", bd)
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module realdir\n",
		"main_test.xo": "test \"plain\" {\n  expect(1 + 1) == 2\n}\n\n" +
			"test \"clock\" uses clock {\n  let t0 = os.clock.now()\n  expect(os.clock.since(t0) >= 0s) == true\n}\n",
	})
	code, out := xoTest(t, "--count=1", dir)
	if code != 0 || !strings.Contains(out, "1 passed, 0 failed, 1 skipped") {
		t.Fatalf("plain: exit %d, want 0 and 1 skipped\n%s", code, out)
	}
	code, out = xoTest(t, "--count=1", "--real", dir)
	if code != 0 || !strings.Contains(out, "2 passed, 0 failed, 0 skipped") {
		t.Fatalf("--real: exit %d, want 0 and 2 passed\n%s", code, out)
	}
	ents, err := os.ReadDir(bd)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range ents {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) != 2 {
		t.Errorf("XO_BUILD_DIR holds %d build directories %q after a plain and a --real test run, want 2 (one each)", len(dirs), dirs)
	}
}
