# 0757: Hot std call sites inlined from the std store (profile guided)

Status: Proposed (Xo Lang 1, 2026-11-23, task #712; the owner asked for
it on 2026-11-22). A stub: the design and its measurements are being
written. Nothing in the default build changes until the owner accepts
it.

## Context

The default build compiles std apart (decision 0388) and inlines no std
function into a program: the facts std exports have a place for a
function's body (compiler/ssa stdfacts.xo `StdFact.inline`) that
nothing fills. The whole program build shows what that costs on loops
that call a small std function each turn
(bench/results/native-vs-llvm-2026-11-20.md: portable checked 3.036 on
arm64 against 1.038 whole, atomic add 1.687 against 0.719, text
cut_prefix on x86-64 1.611 against 0.762, native over LLVM).

A layout profile (decision 0403) already says which calls are hot:
`xo prof FILE.xoraw --layout=` writes `edge CALLER CALLEE WEIGHT` lines.

## Decision

To be written: std's store keeps the bodies of functions small enough
to copy, and a program's build inlines one at a call site whose edge
the layout file weights, under a size limit of its own; opt in first.

## Consequences

To be written, with the measurements (the share of the gap to the
whole program build that closes, the build time and the size cost, one
`xo bench --ab` on host 1).

## Alternatives

To be written.
