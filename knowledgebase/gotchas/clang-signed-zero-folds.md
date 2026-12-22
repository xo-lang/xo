# clang folds that give the wrong sign of zero

Observed 2026-12-22 (progen.Float, seeds 40364, 40481, 1000040 and 1370167 on
`--backend=llvm`).

## Symptom

A program built with the LLVM backend printed `0.0` where the arm64 and
wasm backends, `--opt=O0` or Go gave `-0.0`, or the reverse.

## Cause

Three folds of clang, none of them allowed without `nsz`, which Xo never
sets (decision 0287). The first two come out wrong in C too:

- `-fma(x, y, z)` becomes one arm64 `fnmadd`, which computes
  `-(x * y) - z`: `0.0` where the negated sum is `-0.0`. Apple clang 21.0.0
  and clang 23.1.7, `-O0` too.
- `x < 0.0 ? x : 0.0` becomes `fminnm`, which gives `-0.0` for an x of
  `-0.0`. Apple clang 21.0.0 from `-O1`; clang 23.1.7 is right.
- The pair of compares of the total order (`fcmp ult` and `fcmp ord`,
  decision 0053) around a widened Float32 and a zero constant becomes
  `fcmp ole` in InstCombine: `x.max(Float32(0.0))` gave `0.0` for `-0.0`.
  Both versions. One plain `fcmp olt` is folded correctly.

## Fix

`compiler/llvm/func.xo`: in a module that calls `Float.fma`, what `-x`,
`-0.0 - x`, `x * -1.0` and `x / -1.0` negate goes through
`llvm.arithmetic.fence` (`unfused`). Guarding only a negation written
directly on an fma was not enough (seed 1370167): clang drops a `+ -0.0`
between them, sees through a branch and an inlined call, and makes a
negation of the other three forms. A fence on each fma's result would cover
all of it, but clang then does not vectorize a loop of fmas; `freeze` does
not stop clang 23. A constant gets no fence: a `-0.0` behind one is folded
late, and clang 23 then got `Float32.max` with it, and a NaN times it,
wrong (seeds 1400753, 1401066 and 1401325). `float_order` compares with the least value
above or below zero in place of a zero constant (`x < 0.0` is `x <=
-tiny`), so the compare and the select no longer share an operand. A
Float32 is compared as a `float`: LLVM does not narrow a compare with a
subnormal value, and a loop over a List[Float32] took half the lanes and
twice the instructions. Golden `float_zero_folds`.

Not covered: a zero that reaches the compare only when clang inlines a
call or propagates a constant. `fn low(c: Float, x: Float) -> Float {
c.min(x) }` called with `c` 0.0 and `x` -0.0 still gives `-0.0` with
Apple clang 21.0.0, and `0.0` with clang 23.1.7. 5 to 8 of 400
zero-heavy progen.Float programs (seeds from 1370000) met it with Apple
clang. A Float32 zero that clang computes (`Float32(0.0) *
Float32(0.0)`) in a max over a list is wrong with clang 23 too (seed
1500332, 1 of 3,500). A `clamp(x, 0.0, 1.0)` called in a loop is right with
both.
