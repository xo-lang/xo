# A changed golden or a new test in an existing std module skips pushq's wasm checks

Status: Observed (2026-12-16, task #2372)

## Symptom

Two wasm failures sat on main (reported at 044c82b0a6, confirmed at
d97272e006 on host 2) with no push refused:

- internal/selfhost TestSelfhostWasm: `golden mutbytes_alloc_lazy became
  unsupported for wasm (... the wasm backend does not support processes
  (proc.run): WASI preview1 has none)`.
- TestWasmStdTests/native_prelude: `--- FAIL: MutBytes.alloc: host page
  aligned, zero when reused` with `fault: MutBytes.alloc on wasm, where no
  MutBytes exists` (72 passed, 1 failed).

## Cause

pushq.sh runs a golden on wasm only when the golden directory is new
(`comm -13` of origin/main's and HEAD's golden directories); d2ad14493
changed the existing golden mutbytes_alloc_lazy to run a child process.
The gate's `wasm` step (scripts/gate.sh `prove_wasm`) runs touched goldens
but pushq requires it only for std/native, llrt and rt*.xo changes.
`stdwasmnew` runs only new std test modules; 5d59c66134 added a test to
the existing std/native/prelude_test.xo. Both surface only in the main
check's wasm sample and the tier.

## Fix

A golden that now uses processes, sockets or C gets its line in
internal/selfhost/testdata/wasm_unsupported.txt (and loses a
want_wasm.txt it can no longer reach); a native-only test in an existing
std module gets a `wasm_test_skip` reason in compiler/xo/wasmskip.xo and a
`skip` count in TestWasmStdTests' table. Before pushing such a change, run
`go test ./internal/selfhost -run '^(TestSelfhostWasm|TestWasmStdTests)$/^(GOLDEN|MODULE_)$'`
on an offload host (`amd64-run.sh REV NAME script scripts/go-test-host.sh`
with `OFFLOAD_ENV=offload-arm64b.env`). Note the `-run` form: Go splits
the pattern at `/` before its alternation, so `^(A/x|B/y)$` runs nothing.

## Closed by task #2387 (2026-12-16)

pushq.sh's goldens check now runs every golden the push touches
(`pq_wasm_goldens`: a new golden, a changed or removed file in a golden's
directory, a golden whose wasm_unsupported.txt line changed) on wasm and
arm64, up to PUSHQ_WASM_GOLDENS_MAX (40; past it the main check's full set
runs them). The gate's `stdwasmnew` step is required for a changed std test
file as well as a new one (gatelib `gate_changed_std_tests`). Tests:
scripts/lead/pushq_wasm_goldens_test.sh and gatesteps_test.sh's stdwasmnew
cases. A removed golden still changes no wasm run, though it can leave a
target arm unreached: TestTargetBranchesExercised (gate step targetbr)
catches that (task #2389).

A use_c golden (use_c_*) is listed in wasm_unsupported.txt, so
TestSelfhostWasm skips it even when pushq names it; TestWasmUseCGoldens is
what builds its C for wasm32 and runs it. The 7 MutBytes use_c goldens
failed on wasm from their first commit (2026-12-12) and only the race/long
rotation saw it four days later (#2426). Since task #2441 pushq also runs
TestWasmUseCGoldens for the touched use_c goldens (pq_usec_goldens).
