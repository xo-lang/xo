# IF_CLOB_MID lets a use sit in a clobbered register

Status: Observed 2026-11-24 (Xo Lang 1, task #713, ADR 0758 stage 4).

## Symptom

The first x86-64 `vec_loops` reduction template printed wrong `|` and
`&` results on linux/amd64 (internal/arm64 TestLoopVecSameOutput,
loopvec): an empty list's `or` gave 5001928, a heap address, where it
should give 0. Sums over an index range passed.

## Cause

The template had `fl: IF_X86 | IF_CLOB_MID | IF_EARLY` with clobbers r9,
r10 and xmm12 to xmm15. IF_CLOB_MID (compiler/arm64/mir.xo) does not
keep uses out of the clobbers: it narrows them to the template's middle,
so a use that dies at the template may take one. It is for templates that
read every operand before writing a clobber (x86_mul_pair, keccak). This
one reads `$u3` (init) at its end, after `leaq ..., %r10`. In `for x in
xs` the start and init were the same constant 0, both in %r10, so the
final `orq %r10, %r11` read the end address.

## Fix

Drop IF_CLOB_MID from a template that reads any operand after writing a
clobbered register; the plain clobbers keep every use and def out of
them. Check with `xo asm --backend=amd64 --targets=linux/amd64 --fn=F`
that no `$uN` register is one the template writes before its last read.
