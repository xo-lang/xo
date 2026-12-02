package arm64

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestLoopVecSameOutput: test/codegen/loopvec, loopvecb and loopstore (decision 0758
// stage 3, task #713) print every List[Int] reduction (wrapping_add, xor
// over every range of lists of length 0 to 37, and, or, min, max) and
// every Bytes one (a checked sum and xor over every range of Bytes of
// length 0 to 99, and, or, min, max) the same with vec_loops (on by default)
// as without it, and the pass changes the program (its loops got vector
// loops). loopvecb run with "overflow" sums near Int.MAX until the
// checked add faults: the exit and stdout match too (the vector loop's
// guard leaves an overflowing sum to the scalar loop). loopstore prints
// every store loop (Int and Float expressions, a list stored and loaded
// at i) over every range of lists of length 0 to 29, and run with
// "bounds" stores past a list's end: the fault and stdout match. xo dev
// codegen checks the NEON patterns. On linux/amd64 (stage 4) it runs
// every case with --backend=amd64: the reductions and store loops get
// SSE2 loops.
func TestLoopVecSameOutput(t *testing.T) {
	t.Parallel()
	amd64 := runtime.GOOS == "linux" && runtime.GOARCH == "amd64"
	if !native() && !amd64 {
		t.Skip("arm64 hosts and linux/amd64 only")
	}
	if testing.Short() {
		t.Skip("builds a program twice")
	}
	cases := []struct {
		name string
		args [][]string
	}{
		{"loopvec", [][]string{nil}},
		{"loopvecb", [][]string{nil, {"overflow"}}},
		{"loopstore", [][]string{nil, {"bounds"}}},
		// stage 6, a checked Int sum (arm64): each "f" case ends in the
		// overflow fault of the scalar order
		{"loopsumc", [][]string{nil, {"f1"}, {"f2"}, {"f3"}, {"f4"}, {"f5"}}},
		// byte store loops with keys at i & (P - 1) (arm64): "short" and
		// "bounds" end in the scalar loop's fault
		{"loopstoreb", [][]string{nil, {"short"}, {"bounds"}}},
		// Float sums in order (arm64): the sums' bits are printed
		{"loopfsum", [][]string{nil, {"bounds"}}},
		// checked Int32 store loops: each "o" case ends in the overflow
		// fault at one place (a lane of a trip, a later trip, the tail)
		{"loopaddn", [][]string{nil, {"o0"}, {"o1"}, {"o2"}, {"o3"}, {"o4"}, {"o5"}, {"o6"}}},
		// the other narrow elements (Int8, Int16, UInt8 to UInt32): each
		// "b", "w" or "d" case ends in the overflow fault at one place
		{"loopaddw", [][]string{nil, {"b0"}, {"b1"}, {"b2"}, {"b3"}, {"b4"}, {"w0"}, {"w1"}, {"w2"}, {"w3"}, {"d0"}, {"d1"}}},
		// store loops over a grid row, B + j + c (arm64, task #1161):
		// "lo", "hi", "ovf" and "big" end in the scalar loop's fault
		{"loopgrid", [][]string{nil, {"lo"}, {"hi"}, {"ovf"}, {"big"}}},
	}
	backend := xotool.BackendArm64
	if amd64 {
		backend = "amd64"
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if amd64 && c.name == "loopgrid" {
				t.Skip("x86-64 keeps the scalar loop of a based index")
			}
			t.Parallel()
			dir := filepath.Join("..", "..", "test", "codegen", c.name)
			build := func(env ...string) ([]byte, string) {
				t.Helper()
				res, err := xotool.Build([]string{dir}, xotool.Options{Backend: backend, Env: append([]string{"XO_BACKEND_CACHE=off", "XO_BIN_CACHE=off"}, env...)})
				if err != nil {
					t.Fatalf("build %v: %v", env, err)
				}
				if res.Dir != "" {
					d := res.Dir
					t.Cleanup(func() { os.RemoveAll(d) })
				}
				if res.Failed {
					t.Fatalf("build %v failed:\n%s", env, res.Output)
				}
				bin := res.Binaries[xotool.Host()]
				b, err := os.ReadFile(bin)
				if err != nil {
					t.Fatal(err)
				}
				return b, bin
			}
			// run gives the exit code and stdout of bin with args
			run := func(bin string, args []string, env ...string) (int, string) {
				t.Helper()
				cmd := exec.Command(bin, args...)
				cmd.Env = append(os.Environ(), env...)
				out, err := cmd.Output()
				var ee *exec.ExitError
				if errors.As(err, &ee) {
					return ee.ExitCode(), string(out)
				} else if err != nil {
					t.Fatal(err)
				}
				return 0, string(out)
			}
			// the pass is on by default (2026-11-24): off is asked for
			offBin, off := build("XO_PASSES=-vec_loops")
			onBin, on := build()
			for _, a := range c.args {
				offCode, offOut := run(off, a)
				onCode, onOut := run(on, a)
				if amd64 {
					// stage 5's loops read cpu.hw's word: with SSE4.2 (512)
					// and AVX2 (64) cleared at start the program runs what
					// a CPU without them runs, the scalar min and max and
					// the SSE2 reductions, and gives the same
					mCode, mOut := run(on, a, "XO_CPU_HW_MASK=576")
					if mCode != offCode || mOut != offOut {
						t.Errorf("args %v: with XO_CPU_HW_MASK=576 exit %d printed\n%s\nwith the pass off exit %d\n%s", a, mCode, mOut, offCode, offOut)
					}
				}
				if onCode != offCode || onOut != offOut {
					t.Errorf("args %v: with vec_loops (the default) exit %d printed\n%s\nwithout it exit %d\n%s", a, onCode, onOut, offCode, offOut)
				}
				if a == nil && offCode != 0 {
					t.Errorf("exit %d without args", offCode)
				}
				if a != nil && offCode == 0 {
					t.Errorf("args %v: the program did not fault", a)
				}
			}
			if bytes.Equal(onBin, offBin) {
				t.Errorf("vec_loops left the program unchanged: no loop got a vector loop")
			}
		})
	}
}
