# Callgrind charges inlined code to the function it was inlined next to

Status: Observed 2026-12-02 (task #1183)

## Symptom

Callgrind on pidigits (bench/perf/clbg, linux/arm64 in Docker) put 41%
of the instructions in std/native/big's `raw.zero_ints`. Replacing the
zeroing with `raw.ints_unset` gave no gain at all.

## Cause

Callgrind names a function from the symbol table. In an xo binary,
inlined code has no symbol of its own, so its instructions are charged to
the nearest symbol, which here was `zero_ints`. The real cost was the
loops of `parts` and `make` (the copy between a BigInt's key and its
limbs) and the word helpers' compares.

## Fix

Before acting on a callgrind function share, confirm it with XO_PROF,
which names inlined frames: `XO_PROF=cpu XO_PROF_HZ=1000
XO_PROF_OUT=FILE prog`, then `xo prof FILE` and `go tool pprof -top
FILE.cpu.pprof`. Use callgrind for instruction totals, and XO_PROF for
where the time goes.
