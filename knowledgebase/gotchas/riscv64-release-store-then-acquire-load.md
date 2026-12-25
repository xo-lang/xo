# riscv64: arm64's stlr and ldar order more than release and acquire

Anticipated, fixed 2026-12-25 (found by reading; no program was seen to
fail from it).

## Symptom

None observed. A thread that stores one atomic word and then loads another
(the runtime's wake and sleep handshakes; `Atomic` set, then get) could
have the load done first on riscv64, so two threads could each miss the
other's store.

## Cause

Xo's riscv64 code is translated from arm64 templates. arm64 keeps an `ldar`
behind an earlier `stlr`, so the pair serves for sequentially consistent
slot stores and loads. The translation used the RISC-V mapping of a C++
release store (`fence rw, w; sd`) and acquire load (`ld; fence r, rw`),
which lets the load pass the store.

## Fix

`compiler/arm64/rv.xo`: a word's `stlr` is followed by `fence rw, rw`, as
amd64's is an `xchg`. A trailing fence on the store also works with LLVM's
code, whose sequentially consistent loads have a leading one. The byte and
halfword forms are release only (decision 0817).

## Rule

A translation keeps what the arm64 instruction does, not what the operation
is called.
