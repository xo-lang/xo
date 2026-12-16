# arm64: a landing reached only through a dead check block had no code

Status: Observed 2026-12-16 (task #2367; found in the harness trial, run 4).

## Symptom

On arm64, `task.isolate(fn() -> Int ! () { boom(n) })` with `boom` a
small function that only faults with a constant message (`fault("boom")`)
did not catch the fault: the program ended with an uncaught fault
(`boom (main.xo:8) [inlined]`, exit 70) where LLVM printed the
`Faulted` value. The trial's version: a failed `expect(false)` in a test
whose run function was inlined into the test main was reported as an
uncaught fault.

## Cause

A call with a catching landing is followed by its check block (`v =
rt.unwinding`, `br v, landing, normal`); the call's values "land" on `v`,
and a fault there unwinds to the branch's first successor. Inlining a
callee that never returns (a raise and `unreachable`, no cleanup that
returns) removes the call's normal return, the check block's only
predecessor. The SSA keeps the check block and the landing, but the
backend's block order (isel.xo `rpo_of`) walked SSA edges from the entry
only, so neither got a machine block; `pad_label` found no block, the
raise was lowered with no landing, and the fault went to the function's
own fault exit. An interpolated message hides it: its cleanup landing
returns through `fault_continue`, which keeps the check block reachable.

## Fix

`rpo_of` appends, after the blocks reached from the entry, each check
block a reached value lands on and what it reaches. Test: golden
`isolate_inlined_no_return` (arm64 TestGoldenRun, LLVM TestGolden).
