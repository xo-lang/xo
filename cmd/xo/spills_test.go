package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// spillsProg plants two loops: planted keeps n Int accumulators live
// across every iteration (more than arm64's allocatable registers when n
// is 40), light keeps 3. Each accumulator depends on the last iteration
// and on i, so none folds away, and main prints their sum.
func spillsProg(n int) string {
	var b strings.Builder
	b.WriteString("fn planted(m: Int) -> Int {\n")
	for k := 0; k < n; k++ {
		fmt.Fprintf(&b, "  var a%d = %d\n", k, k+1)
	}
	b.WriteString("  for i in 0..m {\n")
	for k := 0; k < n; k++ {
		fmt.Fprintf(&b, "    a%d = a%d * %d + (i ^ a%d)\n", k, k, k%5+3, (k+1)%n)
	}
	b.WriteString("  }\n  ")
	for k := 0; k < n; k++ {
		if k > 0 {
			b.WriteString(" + ")
		}
		fmt.Fprintf(&b, "a%d", k)
	}
	b.WriteString("\n}\n\n")
	b.WriteString(`fn light(m: Int) -> Int {
  var x = 1
  var y = 2
  var z = 3
  for i in 0..m {
    x = x * 3 + (i ^ y)
    y = y * 5 + (i ^ z)
    z = z * 7 + (i ^ x)
  }
  x + y + z
}

fn main(os: Os) {
  let m = os.env.args().len() + 1000
  os.stdio.println("${planted(m)} ${light(m)}")
}
`)
	return b.String()
}

// TestDevSpillsPlanted: xo dev spills (task #392) on the arm64 assembly
// of a planted loop with 40 live values reports its stack stores and
// loads, and none for a loop with 3.
func TestDevSpillsPlanted(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program's assembly")
	}
	if runtime.GOARCH != "arm64" {
		t.Skip("the report reads arm64 assembly")
	}
	t.Parallel()
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(spillsProg(40)), 0o644); err != nil {
		t.Fatal(err)
	}
	var asm, errOut bytes.Buffer
	if code := run(t, []string{"asm", src}, &asm, &errOut); code != 0 {
		t.Fatalf("asm: exit %d: %s", code, errOut.String())
	}
	sfile := filepath.Join(dir, "a.s")
	if err := os.WriteFile(sfile, asm.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	// counts reads the one row of fn's innermost loop: spills, reloads
	counts := func(fn string) (int, int) {
		var out, se bytes.Buffer
		if code := run(t, []string{"dev", "spills", "--top=0", "--func=" + fn, sfile}, &out, &se); code != 0 {
			t.Fatalf("dev spills --func=%s: exit %d: %s", fn, code, se.String())
		}
		var rows []string
		for _, ln := range strings.Split(out.String(), "\n") {
			if f := strings.Fields(ln); len(f) == 8 && strings.HasSuffix(f[5], fn) {
				rows = append(rows, ln)
			}
		}
		if len(rows) != 1 {
			t.Fatalf("dev spills --func=%s: want one innermost loop, got:\n%s", fn, out.String())
		}
		var s, r int
		fmt.Sscan(rows[0], &s, &r)
		return s, r
	}
	if s, r := counts("planted"); s == 0 || r == 0 {
		t.Errorf("planted (40 live values): %d spills, %d reloads; want both > 0", s, r)
	}
	if s, r := counts("light"); s+r != 0 {
		t.Errorf("light (3 live values): %d spills, %d reloads; want none", s, r)
	}
}
