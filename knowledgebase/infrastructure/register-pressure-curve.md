# arm64 register pressure curve (task #394)

The third of the codegen-gap reports (#392 spills, #393 the type and
operation matrix, #394 this curve): how many stack stores (spills) and
loads (reloads) arm64 puts in a loop as the number of values live across
it grows, so a regression in the register allocator shows as spills
starting earlier, before a std port finds it (as brotli enc11 did, #381).

Last verified: 2026-12-02 (xo at 86b339b322, #392's `xo dev spills`).

## The programs

`internal/progen` `Pressure(kind, n, iters)` writes a program whose
function `hot` keeps n accumulators live across one loop (`for i in
0..m`): each step mixes an accumulator with its neighbor (Int: `(a ^ (b +
i)) & 0xFFFFF`, no overflow and so no fault path; Float: `a * 0.5 + b *
0.25 + 1.0`), and the sum after the loop uses them all. `PressureWant`
computes the printed line in Go (a Float's bits, with no fused multiply
add, decision 0287).

## What to expect

`compiler/arm64/regalloc.xo` allocates 26 general registers (16 caller
saved, x15 last, and x19 to x28; x16, x17 are the emitter's, x18 Apple's,
x29 and x30 the frame and link) and 29 d registers (d29 to d31 are the
emitter's). The task's "about 28" was an estimate; the allocator's lists
are the source.

- Int: n accumulators, the counter `i`, the bound `m` and one temporary
  per step, so the peak is n + 3: 26 at n = 23 (one reload, of the last
  step's neighbor) and over at n = 24 (the first spill).
- Float: n accumulators, the three constants (hoisted out of the loop,
  each a literal pool load) and two temporaries: n + 5, over 29 at n =
  25.

Both curves start where the register count says, and each further value
adds one spill and two reloads (it is written once and read twice per
iteration).

## The curve (spills / reloads in hot's loop, `xo dev spills --func=hot`)

n 2 to 19: none for either kind.

| n | Int | Float |
|---|---|---|
| 20 | 0 / 0 | 0 / 0 |
| 21 | 0 / 0 | 0 / 0 |
| 22 | 0 / 0 | 0 / 0 |
| 23 | 0 / 1 | 0 / 0 |
| 24 | 1 / 2 | 0 / 0 |
| 25 | 2 / 5 | 1 / 2 |
| 26 | 3 / 7 | 2 / 4 |
| 27 | 4 / 9 | 3 / 6 |
| 28 | 5 / 11 | 4 / 8 |
| 29 | 6 / 13 | 5 / 10 |
| 30 | 7 / 15 | 6 / 12 |
| 31 | 8 / 17 | 7 / 14 |
| 32 | 9 / 19 | 8 / 16 |
| 33 | 10 / 21 | 9 / 18 |
| 34 | 11 / 23 | 10 / 20 |
| 35 | 12 / 25 | 11 / 22 |
| 36 | 13 / 27 | 12 / 24 |

Every program printed `PressureWant`'s line (1000 iterations).

## The guard

`cmd/xo` `TestRegisterPressureCurve` (not -short, arm64 hosts) builds six
points (Int 8, 22, 26; Float 8, 24, 28), requires no stack access at the
first two of each kind and at most the table's spills plus reloads at the
third (10 and 12), with some of both (so the counter is not counting
nothing), and runs the spilling ones against `PressureWant`. Setting the
no-spill points one step later (Int 23, Float 25) fails it, so a curve
moved one value earlier is caught. A gain (spills starting later or
fewer) is recorded by lowering the row in `pressurePoints` and this
table.

## Gaps seen

- Float constants are never `fmov dN, #imm` (a 4 byte instruction for
  values like 0.5, 0.25, 1.0, 3.0): every one is a literal pool load. In
  this loop they are hoisted and cost three registers; with an immediate
  move they could be rematerialized in the loop instead, freeing up to
  three d registers before the first spill.
