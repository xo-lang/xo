package repotest

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestGateStepsShared: scripts/gate.sh and scripts/lead/pushq.sh decide
// pushq's proving checks (codegen, wasm, cross, selfbuild) through one
// set of functions, scripts/gatelib/gatelib.sh's gate_required_steps,
// gate_plan and gate_missing, and a check a gate names runs beside the
// ones the paths require (lead, 2026-11-08: a gate named `cross codegen`,
// ran neither, and pushq then refused the push for cross).
// scripts/lead/gatesteps_test.sh holds the cases.
func TestGateStepsShared(t *testing.T) {
	needLeadScripts(t)
	t.Parallel() // its script works in directories of its own (task #735: the package ran its slow tests one after another, 152 s)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gatesteps_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gatesteps_test.sh: %v\n%s", err, out)
	}
}

// TestGateLLVMTouchAll: scripts/gate.sh's llvm_touch_all, the check that
// makes the llvm step run every golden, answers false under
// XO_GATE_BIN_SELECT=force, as bin_select's own check does (decision 0657
// stage 2), and leaves out the driver files no golden reaches
// (scripts/golden-unreached.txt, _test.xo), with a new golden selected by
// its directory alone (task #1195). scripts/lead/gate_llvm_touch_test.sh
// holds the cases.
func TestGateLLVMTouchAll(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_llvm_touch_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_llvm_touch_test.sh: %v\n%s", err, out)
	}
}

// TestGateChkcacheSlow: scripts/gate.sh's chkcache_slow_files, the check
// that makes the chkcache step build its slow goldens (native_sqlite) for
// std/sqlite, C build and link, and module check cache changes (task
// #854). scripts/lead/gate_chkcache_slow_test.sh holds the cases.
func TestGateChkcacheSlow(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_chkcache_slow_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_chkcache_slow_test.sh: %v\n%s", err, out)
	}
}

// TestGateGoldenTrace: scripts/gate.sh's golden_trace_select picks the
// goldens of the changed compiler functions from a stand-in trace and
// selects all whenever the trace cannot answer (decision 0737 step 3,
// task #678). scripts/lead/gate_golden_trace_test.sh holds the cases.
func TestGateGoldenTrace(t *testing.T) {
	needLeadScripts(t)
	for _, p := range []string{"bash", "git", "python3"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skip("no " + p)
		}
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_golden_trace_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_golden_trace_test.sh: %v\n%s", err, out)
	}
}

// TestGateDevllvmSelect: scripts/gate.sh's devllvm_select runs a shard of
// devllvm-shards.txt under XO_GATE_DEVLLVM_SHARD and the golden trace's
// programs under XO_GATE_GOLDEN_TRACE (task #1170).
// scripts/lead/gate_devllvm_select_test.sh holds the cases.
func TestGateDevllvmSelect(t *testing.T) {
	needLeadScripts(t)
	for _, p := range []string{"bash", "git"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skip("no " + p)
		}
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_devllvm_select_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_devllvm_select_test.sh: %v\n%s", err, out)
	}
}

// TestGateArm64Rest: scripts/gate.sh's arm64_rest_shard splits
// internal/arm64's tests other than TestModuleCheckAuto into shards for
// XO_GATE_ARM64_PART=rest-K/N (task #1845, public CI's 4-core runners).
// scripts/lead/gate_arm64_rest_test.sh holds the cases.
func TestGateArm64Rest(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_arm64_rest_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_arm64_rest_test.sh: %v\n%s", err, out)
	}
}

// TestGateArm64Own: scripts/gate.sh's arm64_own runs the tests a caller
// names in XO_GATE_ARM64_OWN with no area skip and with XO_TEST_SEPCOMP=1,
// and scripts/gatelib/test_list.py lists each step's tests, skips with
// their reasons (task #2132). scripts/lead/gate_arm64_own_test.sh holds
// the cases.
func TestGateArm64Own(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_arm64_own_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_arm64_own_test.sh: %v\n%s", err, out)
	}
}

// TestGoldselNames: scripts/goldsel/names.py names each coverage guard of
// the golden trace's instrumented xo by its text symbol, on Mach-O and ELF
// (decision 0737 step 3, task #678). scripts/lead/goldsel_names_test.sh
// holds the cases.
func TestGoldselNames(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "goldsel_names_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("goldsel_names_test.sh: %v\n%s", err, out)
	}
}

// TestGateIRShare: scripts/gate.sh's ir_share shares the base manifest a
// gate built for the next gate on the same base and host, and ir_source
// names who made a shared one (decision #87, task #275).
// scripts/lead/gate_ir_share_test.sh holds the cases.
func TestGateIRShare(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gate_ir_share_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gate_ir_share_test.sh: %v\n%s", err, out)
	}
}

// TestGateStepCanaries: every gate step of scripts/gatelib/gate-needs.txt has
// a planted bad input that its canary (scripts/lead/gatesteps-canary.sh,
// scheduled on a host) gives it, and each plant applies to this checkout
// (task #360: a step that skipped its tests still printed its pass line,
// b62292196). scripts/lead/gatesteps_canary_test.sh holds the cases.
func TestGateStepCanaries(t *testing.T) {
	needLeadScripts(t)
	t.Parallel() // its script works in directories of its own (task #735: the package ran its slow tests one after another, 152 s)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "gatesteps_canary_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("gatesteps_canary_test.sh: %v\n%s", err, out)
	}
}

// TestPushqStrayCheck: pushq refuses a squash by soft reset onto a moved
// origin/main, which sets back the paths main changed since the branch
// began (task #360; f0f5440f3 reverted 17 files, 55ac2cd33 restored them).
// scripts/lead/straycheck_test.sh holds the cases.
func TestPushqStrayCheck(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "straycheck_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("straycheck_test.sh: %v\n%s", err, out)
	}
}

// TestCgcheck runs scripts/lead/cgcheck_test.sh: the scheduled callgrind
// check's comparison (+3% regresses) and its base (the last green
// ancestor run), task #364.
func TestCgcheck(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "cgcheck_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("cgcheck_test.sh: %v\n%s", err, out)
	}
}

// TestGateStepMemUpdate: scripts/gatelib/step-mem-update.sh raises
// step-mem.txt's expected peaks to what gates measured (xw gates' step
// peaks plus 10%), adds missing steps and never lowers a line (task #2233,
// alert 620831: after's line said 100 MB, it peaked at 4022 MB, and the
// admission let three jobs pass the lease's share).
// scripts/lead/step_mem_update_test.sh holds the cases.
func TestGateStepMemUpdate(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", filepath.Join(root, "scripts", "lead", "step_mem_update_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("step_mem_update_test.sh: %v\n%s", err, out)
	}
}
