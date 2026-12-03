package devgoldens

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// regionGrowthBudgetMB is the most the heap region's resident memory may
// grow from a build-each worker's 2nd LLVM build to its 10th (task
// #1179). The region (decision 0633) holds the checker's allocations; a
// build whose checker lives to its end (the LLVM backend's) never
// released it, so each build carved new region chunks: 1,122 of 1,682
// MiB resident after 40 LLVM goldens on host 2 (2026-12-02). The budget's
// source: the comment beside it.
const regionGrowthBudgetMB = 100 // host 3, abs_fault: +168 MiB at 1eaf968d0c (52.0 to 220.0), +51.4 with the fixes (8.3 to 59.7)

var regionOwnerRE = regexp.MustCompile(`(?m)^\s*region\s+\d+\s+[\d.]+ MiB\s+([\d.]+) MiB`)

// regionResidentMB runs one build-each worker over n builds of dir with
// the LLVM backend and returns the region's resident MiB at exit
// (XO_HEAPSTATS=maps' owner table; 0 when it has no region line).
func regionResidentMB(t *testing.T, xo, root, dir string, n int) float64 {
	t.Helper()
	tmp := t.TempDir()
	var in strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&in, "%s\t%s\n", filepath.Join(tmp, "bin"+strconv.Itoa(i)), dir)
	}
	cmd := testtmp.Guard(exec.Command(xo, "dev", "build-each", "--stdin", "--backend=llvm"))
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(in.String())
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root,
		"XO_HEAPSTATS=maps", "XO_BUILD_DIR="+filepath.Join(tmp, "build"),
		"XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(t.TempDir(), "bc"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("build-each x%d: %v\n%s\n%s", n, err, stdout.String(), stderr.String())
	}
	if got := strings.Count(stdout.String(), "== built "); got != n {
		t.Fatalf("build-each x%d: %d built\n%s", n, got, stdout.String())
	}
	m := regionOwnerRE.FindSubmatch(stderr.Bytes())
	if m == nil {
		return 0
	}
	mb, err := strconv.ParseFloat(string(m[1]), 64)
	if err != nil {
		t.Fatal(err)
	}
	return mb
}

// TestBuildEachRegionReleased builds one LLVM golden 2 and 10 times in a
// build-each worker: the region's resident memory may grow by at most
// regionGrowthBudgetMB between them (it grew by every build's checker
// before task #1179).
func TestBuildEachRegionReleased(t *testing.T) {
	if testing.Short() {
		t.Skip("10 LLVM builds")
	}
	if _, err := xotool.Clang(); err != nil {
		t.Skip(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "internal", "llvm", "testdata", "golden", "abs_fault")
	r2 := regionResidentMB(t, xo, root, dir, 2)
	r10 := regionResidentMB(t, xo, root, dir, 10)
	t.Logf("region resident: %.1f MiB after 2 builds, %.1f after 10 (budget +%d)", r2, r10, regionGrowthBudgetMB)
	if r10-r2 > regionGrowthBudgetMB {
		t.Errorf("region resident grew %.1f MiB from build 2 to 10, over its budget of %d (task #1179: build-each releases the region after each build)", r10-r2, regionGrowthBudgetMB)
	}
}

// regionCarveBudgetMB is the most the heap region's carved memory may grow
// from the 4th to the 16th build of a build-each worker that builds 16
// different LLVM goldens (task #1179). Each program parses std modules the
// ones before it did not; the parses stay in the worker's parse_cache, and
// when they were made in the region they pinned its units, so the worker
// carved about 30 MB more each build. The budget's source: the comment
// beside it.
const regionCarveBudgetMB = 250 // host 3: +144 MB with the fixes (40 to 184); +420 MB (136 to 556) with the parse_cached and prefetch pauses reverted

var carvedRE = regexp.MustCompile(`xo heap region: build-each release .*carved (\d+) MB`)

// TestBuildEachRegionCarveFlat builds 16 different LLVM goldens in one
// build-each worker: the region's carved memory may grow by at most
// regionCarveBudgetMB from the 4th build to the 16th.
func TestBuildEachRegionCarveFlat(t *testing.T) {
	if testing.Short() {
		t.Skip("16 LLVM builds")
	}
	if _, err := xotool.Clang(); err != nil {
		t.Skip(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	g := filepath.Join(root, "internal", "llvm", "testdata", "golden")
	ents, err := os.ReadDir(g)
	if err != nil {
		t.Fatal(err)
	}
	const n = 16
	tmp := t.TempDir()
	var in strings.Builder
	k := 0
	for _, e := range ents {
		if !e.IsDir() || k == n {
			continue
		}
		fmt.Fprintf(&in, "%s\t%s\n", filepath.Join(tmp, "bin"+strconv.Itoa(k)), filepath.Join(g, e.Name()))
		k++
	}
	cmd := testtmp.Guard(exec.Command(xo, "dev", "build-each", "--stdin", "--backend=llvm"))
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(in.String())
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root,
		"XO_HEAP_REGION_STATS=1", "XO_BUILD_DIR="+filepath.Join(tmp, "build"),
		"XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+filepath.Join(t.TempDir(), "bc"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("build-each: %v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	ms := carvedRE.FindAllSubmatch(stderr.Bytes(), -1)
	if len(ms) != n {
		t.Fatalf("%d release lines, want %d\n%s", len(ms), n, stderr.String())
	}
	at := func(i int) int {
		v, err := strconv.Atoi(string(ms[i-1][1]))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	c4, c16 := at(4), at(n)
	t.Logf("region carved: %d MB after build 4, %d after build %d (budget +%d)", c4, c16, n, regionCarveBudgetMB)
	if c16-c4 > regionCarveBudgetMB {
		t.Errorf("region carved grew %d MB from build 4 to %d, over its budget of %d (task #1179: parse_cache's std parses are made outside the region)", c16-c4, n, regionCarveBudgetMB)
	}
}
