# A helper copied from a corpus into std/M_test.xo needs `uses rand`

Status: Observed 2026-12-03.

## Symptom

A helper copied from internal/stdtest/testdata/corpus/M/M_test.xo into
std/M_test.xo, where it builds an `hpke.new_sender` argument from a
struct whose Rand methods say `uses rand`, fails to compile inside std/:

    std/hpke_test.xo:208:4: error XO0701: `check_vector` is pure, but performs `rand`

The same function compiles in the corpus directory.

## Cause

Inside std/, a function must declare every effect it performs. The
`Rand` value's methods perform `rand` (the corpus's Fixed type declares
`fn (s: Fixed) bytes(n: Int) -> Bytes uses rand`), and the effect
reaches the caller through the `Rand` argument. The corpus copy does not
show it, so a straight copy looks portable when it is not.

## Fix

Add `uses rand` to the copied function (`xo fix` writes it). The test
block may perform `rand` as it is.

Related: effect-unify-unchecked.md, effect-param-not-inferred-from-closure-args.md.
