package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/progen"
)

// pressurePoints is the arm64 register pressure curve (task #394,
// knowledgebase/infrastructure/register-pressure-curve.md): for a loop of
// n live accumulators (progen.Pressure), the most stack stores plus loads
// `xo dev spills` may report in hot's loop. Int: 26 allocatable general
// registers hold n accumulators, the counter, the bound and one temporary
// until n = 23 (one reload) and n = 24 (the first spill). Float: 29 d
// registers hold n accumulators, three hoisted constants and two
// temporaries until n = 25. A point above its row (spills starting
// earlier, or more of them) is a regression to look at; a point below
// it is a gain to record here.
var pressurePoints = []struct {
	kind string
	n    int
	max  int
}{
	{"int", 8, 0},
	{"int", 22, 0},
	{"int", 26, 10},
	{"float", 8, 0},
	{"float", 24, 0},
	{"float", 28, 12},
}

// TestRegisterPressureCurve builds progen.Pressure loops at the points of
// pressurePoints and checks hot's spills and reloads (xo dev spills,
// task #392) against them, and that the spilling ones print what
// progen.PressureWant computes.
func TestRegisterPressureCurve(t *testing.T) {
	if testing.Short() {
		t.Skip("builds six programs' assembly")
	}
	if runtime.GOARCH != "arm64" {
		t.Skip("the curve is arm64's")
	}
	t.Parallel()
	const iters = 1000
	for _, p := range pressurePoints {
		t.Run(fmt.Sprintf("%s%d", p.kind, p.n), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			src := filepath.Join(dir, "src")
			if err := os.MkdirAll(src, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(progen.Pressure(p.kind, p.n, iters)), 0o644); err != nil {
				t.Fatal(err)
			}
			var asm, se bytes.Buffer
			if code := run(t, []string{"asm", src}, &asm, &se); code != 0 {
				t.Fatalf("asm: exit %d: %s", code, se.String())
			}
			sfile := filepath.Join(dir, "a.s")
			if err := os.WriteFile(sfile, asm.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			se.Reset()
			if code := run(t, []string{"dev", "spills", "--top=0", "--func=hot", sfile}, &out, &se); code != 0 {
				t.Fatalf("dev spills: exit %d: %s", code, se.String())
			}
			// with --top=0 a loop with no stack access has no row
			var rows []string
			for _, ln := range strings.Split(out.String(), "\n") {
				if f := strings.Fields(ln); len(f) == 8 && strings.HasSuffix(f[5], "hot") {
					rows = append(rows, ln)
				}
			}
			if len(rows) > 1 {
				t.Fatalf("dev spills --func=hot: want at most one innermost loop, got:\n%s", out.String())
			}
			var s, r int
			if len(rows) == 1 {
				fmt.Sscan(rows[0], &s, &r)
			}
			if s+r > p.max {
				t.Errorf("%d live %s accumulators: %d spills + %d reloads in hot's loop, want at most %d (the curve moved: spills start earlier)\n%s", p.n, p.kind, s, r, p.max, out.String())
			}
			if p.max == 0 {
				return
			}
			if s == 0 || r == 0 {
				t.Errorf("%d live %s accumulators: %d spills, %d reloads; want both > 0 (more live values than registers: the guard counts nothing)", p.n, p.kind, s, r)
			}
			var got bytes.Buffer
			se.Reset()
			if code := run(t, []string{"run", src}, &got, &se); code != 0 {
				t.Fatalf("run: exit %d: %s", code, se.String())
			}
			if want := progen.PressureWant(p.kind, p.n, iters); got.String() != want {
				t.Errorf("run printed %q, want %q", got.String(), want)
			}
		})
	}
}
