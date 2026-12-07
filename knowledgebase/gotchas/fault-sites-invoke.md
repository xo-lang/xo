# Counting LLVM IR checks by `call` misses every invoke

Status: Observed (2026-12-07)

**Symptom.** ADR 0793's first breakdown (task #1653) read xo's LLVM IR
for the text benchmark as 1,622 overflow checks and dwline.parse as 0,
and concluded the LLVM emitter's ranges proved 770 checks on httpparse
that native keeps. The IR held 2,248; dwline.parse 29.

**Cause.** A function with a landing pad (a personality) raises a fault
through `invoke ... @xo_x_fault_raise_overflow(...) to label ... unwind
label ...`, not `call`. A grep for `call [^@]*@xo_x_fault_raise_...`
skips each one, and they are concentrated in functions that clean up
on unwind, so the error looked like a per-function proof gap.

**Fix.** Count with `go run ./scripts/faultsites FILE.ll` (counts call
and invoke; TestCountIRCountsInvoke). Before reading a per-function
count of 0 as a proof, look at the function's IR.
