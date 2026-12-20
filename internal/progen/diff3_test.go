package progen_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/progen"
	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// diff3Seeds returns the seed list for TestCrossBackendDiff:
//   - XO_DIFF3_SEED=S runs only seed S
//   - XO_DIFF3_SEEDS=N runs N seeds starting at XO_DIFF3_FIRST (default 1)
//   - default: 3 in -short, 12 otherwise
func diff3Seeds(t *testing.T, def int) []int64 {
	t.Helper()
	if v := os.Getenv("XO_DIFF3_SEED"); v != "" {
		s, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("XO_DIFF3_SEED=%q: %v", v, err)
		}
		return []int64{s}
	}
	n := def
	if v := os.Getenv("XO_DIFF3_SEEDS"); v != "" {
		k, err := strconv.Atoi(v)
		if err != nil || k < 1 {
			t.Fatalf("XO_DIFF3_SEEDS=%q: want a positive count", v)
		}
		n = k
	}
	first := int64(1)
	if v := os.Getenv("XO_DIFF3_FIRST"); v != "" {
		k, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("XO_DIFF3_FIRST=%q: %v", v, err)
		}
		first = k
	}
	out := make([]int64, n)
	for i := 0; i < n; i++ {
		out[i] = first + int64(i)
	}
	return out
}

// findWasmRunner returns the command prefix to execute a WASI preview1 .wasm
// binary: prefers `wasmtime`, falling back to `node compiler/wasm/run.mjs`.
func findWasmRunner(tb testing.TB) []string {
	tb.Helper()
	if p, err := exec.LookPath("wasmtime"); err == nil {
		return []string{p}
	}
	if node, err := exec.LookPath("node"); err == nil {
		runMjs, err := filepath.Abs(filepath.Join("..", "..", "compiler", "wasm", "run.mjs"))
		if err == nil {
			if _, statErr := os.Stat(runMjs); statErr == nil {
				return []string{node, runMjs}
			}
		}
	}
	return nil
}

// runWasmProp executes a compiled .wasm module under runner and returns the
// same normalized "exit N\n<stdout>--- stderr\n<stderr>" format as runProp.
func runWasmProp(t *testing.T, runner []string, wasmPath, dir string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := append(append([]string{}, runner[1:]...), wasmPath)
	cmd := testtmp.Guard(exec.CommandContext(ctx, runner[0], args...))
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run wasm %s: %v", wasmPath, err)
		}
		code = ee.ExitCode()
	}
	return fmt.Sprintf("exit %d\n%s--- stderr\n%s", code, stdout.String(), normStderr(stderr.String()))
}

// diff3Program picks the generator for (seed, variant):
//   - variant 0: progen.DiffProgram(seed) (contracts, loops, arith, floats, colls, ctrl)
//   - variant 1: progen.Arith(seed) (arithmetic edge cases)
//   - variant 2: progen.Coll(seed) (collections, slicing, aliasing)
func diff3Program(seed int64, variant uint8) string {
	switch variant % 3 {
	case 1:
		return progen.Arith(seed)
	case 2:
		return progen.Coll(seed)
	default:
		return progen.DiffProgram(seed)
	}
}

// runDiff3Seed builds and runs one generated program across all available
// backends (native arm64/amd64, llvm, and wasm) and verifies they agree
// identically on exit status, stdout, and normalized stderr.
func runDiff3Seed(t *testing.T, seed int64, variant uint8, native string, haveLLVM bool, wasmRunner []string, keep string) {
	t.Helper()
	src := diff3Program(seed, variant)
	files := map[string]string{
		"xo.mod":  fmt.Sprintf("module example.com/diff3_%d_%d\n", seed, variant),
		"main.xo": src,
	}
	out := t.TempDir()
	dir, err := xotool.TestProgramDir("diff3", files)
	if keep != "" || err != nil {
		dir = out
		if keep != "" {
			dir = filepath.Join(keep, fmt.Sprintf("seed_%d_v%d", seed, variant))
			_ = os.MkdirAll(dir, 0o755)
		}
		for name, text := range files {
			if werr := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); werr != nil {
				t.Fatalf("write %s: %v", name, werr)
			}
		}
	}

	var extraEnv []string
	if p := os.Getenv("XO_DIFF3_PASSES"); p != "" {
		extraEnv = append(extraEnv, "XO_PASSES="+p)
	}

	type result struct {
		backend string
		output  string
	}
	var results []result

	// 1. Native backend (arm64 / amd64)
	if native != "" && native != xotool.BackendLLVM {
		nres, nerr := xotool.Build([]string{dir}, xotool.Options{
			NoGC:    true,
			Backend: native,
			Out:     filepath.Join(out, "prog-native"),
			Env:     extraEnv,
		})
		if nerr != nil || nres.Failed {
			t.Fatalf("seed %d (v%d): native (%s) build failed: %v\n%s\n--- program\n%s",
				seed, variant, native, nerr, buildText(nres), numbered(src))
		}
		bin := nres.Binaries[xotool.Host()]
		results = append(results, result{backend: native, output: runProp(t, bin, out)})
	}

	// 2. LLVM backend
	if haveLLVM {
		lres, lerr := xotool.Build([]string{dir}, xotool.Options{
			NoGC:    true,
			Backend: xotool.BackendLLVM,
			Out:     filepath.Join(out, "prog-llvm"),
			Env:     extraEnv,
		})
		if lerr != nil || lres.Failed {
			t.Fatalf("seed %d (v%d): llvm build failed: %v\n%s\n--- program\n%s",
				seed, variant, lerr, buildText(lres), numbered(src))
		}
		bin := lres.Binaries[xotool.Host()]
		results = append(results, result{backend: xotool.BackendLLVM, output: runProp(t, bin, out)})
	}

	// 3. WASM backend (WASI preview1)
	if len(wasmRunner) > 0 {
		wasmOut := filepath.Join(out, "prog.wasm")
		wres, werr := xotool.Build([]string{dir}, xotool.Options{
			NoGC:    true,
			Backend: xotool.BackendWasm,
			Out:     wasmOut,
			Env:     extraEnv,
		})
		if werr != nil || wres.Failed {
			t.Fatalf("seed %d (v%d): wasm build failed: %v\n%s\n--- program\n%s",
				seed, variant, werr, buildText(wres), numbered(src))
		}
		wasmBin := wres.Binaries["wasip1/wasm"]
		if wasmBin == "" {
			wasmBin = wasmOut
		}
		results = append(results, result{backend: xotool.BackendWasm, output: runWasmProp(t, wasmRunner, wasmBin, out)})
	}

	if len(results) < 2 {
		t.Skip("need at least 2 backends (native, llvm, wasm) to run cross-backend differential check")
	}

	ref := results[0]
	for _, got := range results[1:] {
		if got.output != ref.output {
			t.Errorf("seed %d (v%d): backend divergence between %s and %s\n--- %s\n%s\n--- %s\n%s\n--- program\n%s",
				seed, variant, ref.backend, got.backend, ref.backend, ref.output, got.backend, got.output, numbered(src))
		}
	}
}

// TestCrossBackendDiffChecks verifies that progen.DiffProgram generates valid,
// warning/error-free Xo programs across 100 seeds. Fast; runs under -short.
func TestCrossBackendDiffChecks(t *testing.T) {
	t.Parallel()
	seeds := diff3Seeds(t, 100)
	type prog struct {
		seed     int64
		dir, src string
	}
	var batches [][]prog
	for i, seed := range seeds {
		src := progen.DiffProgram(seed)
		dir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dir, "xo.mod"), []byte(fmt.Sprintf("module example.com/diffchk%d\n", seed)), 0o644)
		_ = os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644)
		if i%25 == 0 {
			batches = append(batches, nil)
		}
		batches[len(batches)-1] = append(batches[len(batches)-1], prog{seed, dir, src})
	}
	var wg sync.WaitGroup
	for _, b := range batches {
		b := b
		wg.Add(1)
		go func() {
			defer wg.Done()
			dirs := make([]string, len(b))
			for i, p := range b {
				dirs[i] = p.dir
			}
			if ds, err := xotool.Check(dirs); err == nil && len(ds) == 0 {
				return
			}
			for _, p := range b {
				ds, err := xotool.Check([]string{p.dir})
				if err != nil {
					t.Errorf("seed %d: check error: %v", p.seed, err)
				} else if len(ds) > 0 {
					t.Errorf("seed %d: program did not check:\n%s--- program\n%s",
						p.seed, diagText(&xotool.Result{Diagnostics: ds}), numbered(p.src))
				}
			}
		}()
	}
	wg.Wait()
}

// TestCrossBackendDiff is the 3-way cross-backend differential test across
// native (arm64/amd64), llvm, and wasm (task #2533). Every generated program
// must build and produce identical exit code, stdout, and stderr across all
// three backends.
func TestCrossBackendDiff(t *testing.T) {
	t.Parallel()
	defSeeds := 12
	if testing.Short() {
		defSeeds = 3
	}
	seeds := diff3Seeds(t, defSeeds)
	native := xotool.NativeBackend()
	_, clangErr := xotool.Clang()
	haveLLVM := clangErr == nil
	wasmRunner := findWasmRunner(t)
	if !haveLLVM && len(wasmRunner) == 0 {
		t.Skip("neither clang (llvm) nor wasmtime/node (wasm) available")
	}
	keep := os.Getenv("XO_DIFF3_KEEP")

	for _, seed := range seeds {
		seed := seed
		// Mix all 3 generators: mostly DiffProgram (v0), plus Arith (v1) and Coll (v2)
		var variant uint8
		switch seed % 6 {
		case 4:
			variant = 1
		case 5:
			variant = 2
		default:
			variant = 0
		}
		t.Run(fmt.Sprintf("seed_%d_v%d", seed, variant), func(t *testing.T) {
			t.Parallel()
			runDiff3Seed(t, seed, variant, native, haveLLVM, wasmRunner, keep)
		})
	}
}

// FuzzCrossBackendDiff is a native Go fuzz target for continuous 3-way
// differential fuzzing across native (arm64/amd64), llvm, and wasm:
//
//	go test -fuzz=FuzzCrossBackendDiff -fuzztime=5m ./internal/progen
func FuzzCrossBackendDiff(f *testing.F) {
	for _, s := range []int64{1, 2, 3, 4, 7, 13, 42, 99} {
		f.Add(s, uint8(0))
	}
	f.Add(int64(5), uint8(1))
	f.Add(int64(17), uint8(1))
	f.Add(int64(6), uint8(2))
	f.Add(int64(19), uint8(2))

	native := xotool.NativeBackend()
	_, clangErr := xotool.Clang()
	haveLLVM := clangErr == nil
	wasmRunner := findWasmRunner(f)

	f.Fuzz(func(t *testing.T, seed int64, variant uint8) {
		if !haveLLVM && len(wasmRunner) == 0 {
			t.Skip("neither clang (llvm) nor wasmtime/node (wasm) available")
		}
		// Keep seed non-negative for clean module naming
		if seed < 0 {
			seed = -(seed + 1)
		}
		runDiff3Seed(t, seed, variant%3, native, haveLLVM, wasmRunner, "")
	})
}
