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

// heapRegionChunkBudget and heapPageChunkBudget bound a build-each
// worker's growth from its 10th to its 40th build of 40 different LLVM
// goldens (task #1186): the region chunks and the page chunks it mapped.
// Region records carved new chunks while the blocks region_give had put on
// the main central lists sat unused, and the worker grew by each build
// until xo dev goldens recycled it every 10 builds (task #1179). The
// budgets' sources: the comments beside them (2026-12-03, flat1-base,
// flat4-base, flat1-fix, flat3, flat4-fix in task #1186's notes). Resident
// memory and main chunks are logged, not checked: at c34f7ce248 they still
// grow in some runs (least resident -29 to +468 MB, main chunks +7 to
// +144), not apart from the base (+203 and +386 MB, +51 to +121), which
// task #1208 measures and fixes, then gives them a budget.
const heapRegionChunkBudget = 20 // base +42, +65, +66, +71; fixed +0 to +6

const heapPageChunkBudget = 28 // base +32, +42, +43, +49; fixed +2 to +23

var releaseRE = regexp.MustCompile(`xo heap region: build-each release .* chunks rgn (\d+) main (\d+) page (\d+) resident (\d+) MB`)

// TestBuildEachHeapFlat builds 40 different LLVM goldens in one
// build-each worker: from the 10th build to the 40th its resident memory
// region chunks may grow by at most heapRegionChunkBudget and its page
// chunks by at most heapPageChunkBudget.
func TestBuildEachHeapFlat(t *testing.T) {
	if testing.Short() {
		t.Skip("40 LLVM builds")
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
	const n, from = 40, 10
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
	ms := releaseRE.FindAllSubmatch(stderr.Bytes(), -1)
	if len(ms) != n {
		t.Fatalf("%d release lines, want %d\n%s", len(ms), n, stderr.String())
	}
	at := func(i, f int) int {
		v, err := strconv.Atoi(string(ms[i-1][f]))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	var row strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&row, " %d:%d/%d/%d/%d", i, at(i, 4), at(i, 1), at(i, 2), at(i, 3))
	}
	t.Logf("build:resident MB/region/main/page chunks:%s", row.String())
	// the smallest resident in builds 11 to 20 and in 31 to 40: one build's
	// reading swings by hundreds of MB as the age pass gives units back
	// (host 2, 2026-12-03: 1,349 MB at build 22, 837 at build 30), so a
	// window's minimum is what the worker keeps
	low := func(lo, hi int) int {
		m := at(lo, 4)
		for i := lo + 1; i <= hi; i++ {
			m = min(m, at(i, 4))
		}
		return m
	}
	r0, r1 := low(from+1, from+10), low(n-9, n)
	p0, p1 := at(from, 3), at(n, 3)
	g0, g1 := at(from, 1), at(n, 1)
	t.Logf("least resident %d MB in builds %d to %d, %d in %d to %d; main chunks %d at build %d, %d at %d (not checked, task #1208); region chunks %d, %d (budget +%d); page chunks %d, %d (budget +%d)", r0, from+1, from+10, r1, n-9, n, at(from, 2), from, at(n, 2), n, g0, g1, heapRegionChunkBudget, p0, p1, heapPageChunkBudget)
	if g1-g0 > heapRegionChunkBudget {
		t.Errorf("%d new region chunks from build %d to %d, over the budget of %d (task #1186: region records borrow the main central's blocks before a new chunk)", g1-g0, from, n, heapRegionChunkBudget)
	}
	if p1-p0 > heapPageChunkBudget {
		t.Errorf("%d new page chunks from build %d to %d, over the budget of %d (task #1186)", p1-p0, from, n, heapPageChunkBudget)
	}
}

// TestBuildPruneOutsideRegion builds a program twice in one back-end
// cache under XO_LOCKCHECK=1, which stops a wait for a child process
// inside a heap region window (decision 0633). The second build's parse
// prefetch stores ast/ entries inside check_program's window, with a
// prune due (a cap of 8 bytes): the detached prune's spawn waited for
// /bin/sh there, and a fiber that resumed on another thread left the
// first in region mode, so the release was refused and a build-each
// worker's heap grew (task #1186, host 3 2026-12-03).
func TestBuildPruneOutsideRegion(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "internal", "llvm", "testdata", "golden", "aead_diff")
	tmp := t.TempDir()
	bc := filepath.Join(tmp, "bc")
	if err := os.MkdirAll(bc, 0o755); err != nil {
		t.Fatal(err)
	}
	// the cache's stamp: the first build's stores prune nothing (the
	// default cap), the second's first store prunes
	if err := os.WriteFile(filepath.Join(bc, "prune-stamp"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for i, max := range []string{"", "8"} {
		cmd := testtmp.Guard(exec.Command(xo, "build", "-o", filepath.Join(tmp, "out"+strconv.Itoa(i)), "."))
		cmd.Dir = src
		cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "XO_LOCKCHECK=1",
			"XO_BUILD_DIR="+filepath.Join(tmp, "build"), "XO_CACHE_HOME="+filepath.Join(tmp, "home"), "XO_BACKEND_CACHE=on", "XO_FE_CACHE=", "XO_IFC_CACHE=",
			"XO_BACKEND_CACHE_DIR="+bc, "XO_BACKEND_CACHE_MAX="+max, "XO_PRUNE_DETACH=", "XO_PRUNE_FORCE=")
		out, err := cmd.CombinedOutput()
		if err != nil || strings.Contains(string(out), "lockcheck") {
			t.Fatalf("build %d: %v (task #1186: the prune's child must start outside the region window)\n%s", i+1, err, out)
		}
	}
	// the second build stored ast/ entries and started a prune, or the
	// test proves nothing
	ents, _ := os.ReadDir(filepath.Join(bc, "ast"))
	if len(ents) == 0 {
		t.Fatal("no ast/ entries: the second build's parse prefetch stored nothing")
	}
	if _, err := os.Stat(filepath.Join(bc, "prune-spawned")); err != nil {
		t.Fatalf("no prune started: %v", err)
	}
}
