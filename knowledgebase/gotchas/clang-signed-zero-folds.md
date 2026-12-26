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

A zero that clang computes from constants counts too (`float_known`, since
2026-12-24: arithmetic, `Float(0)`, rounding, `min` and `max`): the SSA
passes fold none of them, clang does, and then folds the compare as above.
`x.max(Float(0))` was wrong with Apple clang. The `-1.0` of a negation is
found the same way: `(y).fma(0.0, x) * (5e-324 + -1.0)` was wrong with both
(seed 1790050). `x.max(Float32(0.0) + Float32(0.0))` over a
list was wrong with both clangs, and `Float(x).max(((-0.0) *
(-0.0)).sqrt())` with Apple clang (seeds 1370156, 1370268, 1500332, 1780616
and 1780958).

riscv64 (clang 23.1.3 and 23.1.7, `-O0` too, 2026-12-24, seeds 1907509 and
1909510): the backend makes any such compare and select one `fmin.d` or
`fmax.d`, which take `-0.0` as less than `0.0` where Xo keeps the first of a
tie, and it then drops the `+ 0.0` of `(x + 0.0).min(1.5)` as if the sign of
a zero did not matter there. `ordered` puts each operand of an ordering
compare that is no constant behind a fence on riscv64 only, so the select
reads another value than the compare. That also covers a zero found after
inlining, and costs no vectorized loop: rv64gc and rva22u64 have no vectors.

arm64 (Apple clang 21.0.0, 2026-12-25, seeds 1409809 and 1413803): the
`fminnm` comes from instruction selection, so a zero that clang finds only by
inlining a call or propagating a constant counts too: `if x < c { x } else {
c }` in a helper called with 0.0, a struct field, a result, a capture, or the
start of a running minimum gave `-0.0` for an x of `-0.0`. `compiler/llvm/
zeros.xo` marks, over the whole module, the values clang may find to be a
constant zero, and `ordered` puts a fence on those in the compare, not in the
select. A fence on a value that does not change in a loop is moved out of it,
and the loop still vectorizes. The half of the compare that looks for a NaN
reads the value without the fence, so clang drops it for a constant. Forms
that did not help: an integer select, a mask, `freeze`, the compare turned
around, a compare of the difference with zero. Handling equal values first is
right but took twice the time in a running minimum. Golden
`float_zero_inlined`.

Not covered: on arm64, a zero that clang finds by reading a list's element
(marking those would keep every loop over lists from vectorizing), or in a
closure's parameter, which only its indirect calls set. `x.max(c)` in a loop
where x is a value that may be a zero and changes in the loop
(`xs[i].max(0.0).min(ys[i])` through a helper) has the fence inside the loop,
which does not vectorize. amd64 has no such fence: its min and max keep the
second operand of a tie, and no generated program was wrong there.
