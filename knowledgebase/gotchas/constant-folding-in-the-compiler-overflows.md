# Arithmetic on a program's constants can overflow in the compiler

Observed and fixed 2026-12-23 (progen.Checked seeds 4870 and 4875).

## Symptom

`for i in (-9223372036854775806)..9 { ... }` stops the build with
`fault: integer overflow: 9 - -9223372036854775806 does not fit Int at
ssa/unroll.xo` and a crash bundle. The program is right: a range may be
wider than Int, and the loop may leave early.

## Cause

The compiler is an Xo program, so its own `+`, `-` and `*` fault on
overflow. The unroller computed the trip count as `k - c0` from two
constants of the program.

## Fix

`trips(c0, k)` (compiler/ssa/unroll.xo) compares first and subtracts with
`wrapping_sub`. A pass that computes with constants of the program uses
the wrapping methods and tests the result, or the saturating helpers
(compiler/arm64 sat_mul, mul_ok). Golden: `range_wider_than_int`.
