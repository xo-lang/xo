package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// tupleHeapBudget is the most heap, in bytes per (Int, Int) entry of a
// const table, that the front end may hold at the end of check.dirs over a
// program without the table (task #1509). std/charset's 90,000 such
// entries held 189 MB in the parser's pair lists alone: each pair's
// List[Expr] kept four 360 byte slots (an Expr carried FnLit's 44 words
// inline). With FnLit boxed (184 byte Exprs) and List.with_capacity(2)
// exact for every element size, an entry measured 1,325 bytes on the Mac
// (2026-12-05, 116 MB less 63 MB for 40,000 entries) against 2,650 at
// origin/main 490966c386, both with the table's checker state. With
// ScopeExpr's body boxed too (128 byte Exprs) an entry measured 1,150
// (three runs, 109 MB less 63 MB).
const tupleHeapBudget = 1400

// TestConstTupleTableHeap guards the front end's memory for a large const
// table of tuples (task #1509): the heap_mb of check.dirs in --phase-times
// for a program with tupleN entries, less that of the same program with
// none, per entry, is at most tupleHeapBudget.
func TestConstTupleTableHeap(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two programs")
	}
	const tupleN = 40000
	heap := func(n int) int {
		tmp := t.TempDir()
		setenv(t, "XO_BUILD_DIR", filepath.Join(tmp, "build"))
		setenv(t, "XO_BIN_CACHE", "off")
		setenv(t, "XO_BACKEND_CACHE", "off")
		setenv(t, "XO_WHOLE_BUILD", "off")
		dir := filepath.Join(tmp, "prog")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		b.WriteString("const T: List[(Int, Int)] = [\n")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "  (%d, %d),\n", 0x8140+i, 0x3000+i)
		}
		b.WriteString("]\n\nfn main(os: Os) {\n  os.stdio.println(\"${T.len()}\")\n}\n")
		for name, text := range map[string]string{
			"xo.mod":  "module tupleheap\n",
			"main.xo": b.String(),
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		chdir(t, dir)
		var so, se bytes.Buffer
		if code := run(t, []string{"build", "--phase-times", "-o", filepath.Join(tmp, "prog.bin"), "."}, &so, &se); code != 0 {
			t.Fatalf("build with %d entries: exit %d\n%s%s", n, code, so.String(), se.String())
		}
		m := regexp.MustCompile(`(?m)^phase check\.dirs \S+ ms heap_mb=([0-9]+) `).FindStringSubmatch(se.String())
		if m == nil {
			t.Fatalf("build with %d entries: no check.dirs phase line\n%s", n, se.String())
		}
		mb, _ := strconv.Atoi(m[1])
		return mb
	}
	base, big := heap(0), heap(tupleN)
	per := (big - base) * 1000 * 1000 / tupleN
	t.Logf("check.dirs heap: %d MB without the table, %d MB with %d entries: %d bytes an entry", base, big, tupleN, per)
	if per > tupleHeapBudget {
		t.Errorf("a const table's (Int, Int) entry holds %d bytes at check.dirs, over the budget of %d (task #1509: each pair's list of Exprs)", per, tupleHeapBudget)
	}
}
