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
