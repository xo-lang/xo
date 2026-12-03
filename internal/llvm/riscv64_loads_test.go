package llvm

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/xotool"
)

// riscv64LoadBudget is the most guest instructions one repeat of each
// testdata/riscv64_loads workload may take under qemu (task #1181). The
// workloads read words at byte offsets; LLVM splits a misaligned word
// load into bytes on riscv64, and #1173's address test plus two half
// loads took more than the byte loads it replaced (bench/perf text
// zone_load 1.164, digest pbkdf2 1.058). Measured counts and the budgets'
// sources: the comments beside each.
var riscv64LoadBudget = map[string]int{
	// zone_load's byte-offset reads: 44,628 a repeat before #1173
	// (c2c6acd299), 58,926 with its address test (a69a071de5), 41,171
	// with the test kept to 8-byte loads (host 4, qemu 2026-12-03,
	// t1181/rv8b.log); 48,000 fails a69a071de5 and leaves w8 16% room
	"zone": 48000,
	// pbkdf2 at 2,000 iterations: 20,230,777 before #1173, 19,477,855
	// at a69a071de5, 19,477,744 after (same run); this workload did not
	// regress, so its budget guards the gain: 5% over the fix
	"pbkdf2": 20450000,
}

// TestRiscv64LoadBudget builds testdata/riscv64_loads for linux/riscv64
// with the LLVM backend and counts each workload's instructions under
// qemu (-one-insn-per-tb -d exec,nochain: one Trace line an instruction)
// at 1 and 21 repeats; the difference over 20 must be within its budget.
// Needs the riscv64 test toolchain (TestRiscv64Level); skipped elsewhere.
func TestRiscv64LoadBudget(t *testing.T) {
	tools := os.Getenv("XO_RISCV64_TOOLS")
	if tools == "" {
		tools = "/work/riscv64"
	}
	qemu := filepath.Join(tools, "qemu/usr/bin/qemu-riscv64")
	sysroot := filepath.Join(tools, "sysroot")
	if _, err := os.Stat(qemu); err != nil {
		t.Skipf("no riscv64 toolchain at %s (scripts/riscv64-toolchain.sh)", tools)
	}
	res, err := xotool.Build([]string{filepath.Join("testdata", "riscv64_loads")}, xotool.Options{
		Backend: xotool.BackendLLVM,
		Targets: "linux/riscv64",
		Out:     filepath.Join(t.TempDir(), "prog"),
		Env:     []string{"XO_LINUXSYSROOT=" + sysroot},
	})
	if err != nil || res.Failed {
		t.Fatalf("build: %v (failed %v)\n%s", err, res.Failed, res.Output)
	}
	bin := ""
	for _, b := range res.Binaries {
		bin = b
	}
	if bin == "" {
		t.Fatalf("build: no binary: %v\n%s", res.Binaries, res.Output)
	}
	count := func(w string, n int) int {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, qemu, "-L", sysroot, "-one-insn-per-tb", "-d", "exec,nochain", bin, w, strconv.Itoa(n))
		var out bytes.Buffer
		cmd.Stdout = &out
		trace, err := cmd.StderrPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		insns := 0
		sc := bufio.NewScanner(trace)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			if bytes.HasPrefix(sc.Bytes(), []byte("Trace ")) {
				insns++
			}
		}
		if err := cmd.Wait(); err != nil {
			t.Fatalf("qemu %s %s %d: %v\n%s", bin, w, n, err, out.String())
		}
		if !bytes.HasPrefix(out.Bytes(), []byte(w+" ")) {
			t.Fatalf("%s %d: output %q", w, n, out.String())
		}
		return insns
	}
	// repeats a workload runs past its first: pbkdf2's 21 traced runs took
	// over 5 minutes on a loaded host 4 (task #1181 prove1, qemu killed)
	reps := map[string]int{"zone": 20, "pbkdf2": 5}
	for _, w := range []string{"zone", "pbkdf2"} {
		per := (count(w, reps[w]+1) - count(w, 1)) / reps[w]
		t.Logf("%s: %d instructions a repeat (budget %d)", w, per, riscv64LoadBudget[w])
		if per > riscv64LoadBudget[w] {
			t.Errorf("%s: %d instructions a repeat, over its budget of %d (task #1181: a misaligned word load on riscv64 costs more again?)", w, per, riscv64LoadBudget[w])
		}
	}
}
