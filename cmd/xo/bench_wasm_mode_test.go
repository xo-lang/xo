package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestBenchWasmMode (task #2443, decision 0835): xo bench --ab runs
// wasm modules with --targets=wasip1/wasm or wasip2/wasm under
// --runtime=node or wasmtime, reads the module's timing JSON line, and
// refuses --runtime without a wasm target with XO1534.
func TestBenchWasmMode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds wasm modules and runs a timing")
	}
	// a module that prints its own timing as the last JSON line
	src := `fn main(os: Os) uses stdio, clock {
  let t0 = os.clock.now()
  var x = 0
  for i in 0..300000 {
    x = (x * 31 + i) % 1000003
  }
  let us = Float(os.clock.since(t0).nanos()) / 1000.0
  os.stdio.println("{\"ops\": 300000, \"work_us\": ${us}, \"x\": ${x}}")
}
`
	dir := t.TempDir()
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod":  "module example.com/bencht\nedition preview\n",
		"main.xo": src,
	})
	runner := filepath.Join(repoRoot, "compiler", "wasm", "run.mjs")
	if _, err := os.Stat(runner); err != nil {
		t.Fatalf("no wasm runner: %v", err)
	}
	setenv(t, "XO_WASM_RUNNER", runner)

	// --runtime without a wasm target is XO1534
	for _, args := range [][]string{
		{"bench", "--ab", "--runtime=node", "a", "b"},
		{"bench", "--ab", "--targets=linux/arm64", "a", "b"},
		{"bench", "--ab", "--targets=wasip2/wasm", "--runtime=node", "a", "b"},
	} {
		r := xo(t, args...)
		if r.code != 2 || !strings.Contains(r.err, "XO1534") {
			t.Errorf("%v: exit %d, want 2 with XO1534\nstderr:\n%s", args, r.code, r.err)
		}
	}

	if _, err := exec.LookPath("node"); err == nil {
		t.Run("wasip1/node", func(t *testing.T) {
			mod := filepath.Join(dir, "a.wasm")
			xo(t, "build", "--targets=wasip1/wasm", "-o", mod, dir).want(0)
			r := xo(t, "bench", "--ab", "--no-guard", "--in-place", "--rounds=1", "--warmup=0",
				"--metrics=work_us,ops", "--targets=wasip1/wasm", "--runtime=node", mod, mod)
			if r.code != 0 || !strings.Contains(r.out, "work_us") || !strings.Contains(r.out, "ops") {
				t.Errorf("xo bench --runtime=node: exit %d\nstdout:\n%s\nstderr:\n%s", r.code, r.out, r.err)
			}
		})
	} else {
		t.Log("node not on PATH: wasip1/node skipped")
	}
	if _, err := exec.LookPath("wasmtime"); err == nil {
		t.Run("wasip2/wasmtime", func(t *testing.T) {
			comp := filepath.Join(dir, "c.wasm")
			xo(t, "build", "--targets=wasip2/wasm", "-o", comp, dir).want(0)
			r := xo(t, "bench", "--ab", "--no-guard", "--in-place", "--rounds=1", "--warmup=0",
				"--metrics=work_us", "--targets=wasip2/wasm", comp, comp)
			if r.code != 0 || !strings.Contains(r.out, "work_us") {
				t.Errorf("xo bench --targets=wasip2/wasm: exit %d\nstdout:\n%s\nstderr:\n%s", r.code, r.out, r.err)
			}
		})
	} else {
		t.Log("wasmtime not on PATH: wasip2/wasmtime skipped")
	}
}
