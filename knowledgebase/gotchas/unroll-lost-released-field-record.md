# A small loop that sets two fields turned inlining off

Observed and fixed 2026-12-23 (progen.Aggregate seeds 257 and 1000310; also
in v0.65.2).

## Symptom

`xo build` warned `the inlined native module does not verify (...: vN
consumes vM.0, which is not held), so it is built without inlining`. The
program was right but slower. A loop of at most 8 constant trips that sets a
field and then a field holding a list or an enum is enough:
`for _ in 0..3 { s.a = n; s.e = E.V(p: s.xs) }`.

## Cause

The rc pass records by value number which fields of a setfield hold nothing
(`Func.holes`) and which payloads take their enum (`Func.moved`), for
verify. `compiler/ssa/unroll.xo` copied the values, not the records.

## Fix

`copy_marks` in both unrollers. Every pass that copies a value after the rc
pass must do it (inline.xo and version.xo do). Golden:
`unroll_released_field`. Program sweeps set `XO_INLINE_STRICT=1`: a sweep
that compares only output misses this.
