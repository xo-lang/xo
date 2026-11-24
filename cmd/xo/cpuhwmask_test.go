package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

// TestCPUHwMask: XO_CPU_HW_MASK reaches the runtime's start and takes its
// bits out of cpu.hw's word (decision 0758 stage 5, task #713: the way
// the loops kept for a CPU without SSE4.2 or AVX2 are run on the hardware
// at hand, internal/arm64 TestLoopVecSameOutput). std/native/llrt's
// process_test.xo has the check, which does nothing without the
// variable: here it runs with it, SSE4.2 and AVX2 (576) on x86-64 and AES
// (1) elsewhere. A CPU with none of the bits skips: the check would say
// nothing.
func TestCPUHwMask(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a std module's tests")
	}
	mask := "1"
	if runtime.GOARCH == "amd64" {
		mask = "576"
	}
	setenv(t, "XO_CPU_HW_MASK", mask)
	var out, errb bytes.Buffer
	code := run(t, []string{"test", "--std-module=native/llrt/process"}, &out, &errb)
	all := out.String() + errb.String()
	if strings.Contains(all, "expect(cpu.detected() & m) != 0") {
		t.Skipf("this CPU has none of the bits of %s", mask)
	}
	if code != 0 || !strings.Contains(out.String(), "ok: 1 passed") {
		t.Errorf("XO_CPU_HW_MASK=%s: want process_test.xo's test to pass, exit %d:\n%s", mask, code, all)
	}
}
