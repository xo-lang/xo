# riscv64: a single in a float register must be NaN-boxed

Status: Observed (2026-12-03, task #1231)

## Symptom

On linux/riscv64 only, Float32 arithmetic gives NaN (`Float32(2.5) *
Float32(3)` reads as NaN, "cannot convert NaN to Int"), or 0.0 after a
round trip, and Float32 NaN payloads come back as the canonical NaN
(7fc00000). 11 Float32 goldens failed, plus conversions and pack_lists.

## Cause

The riscv64 backend translates arm64 instruction templates (rv.xo). arm64
writes a single precision op as `fadd $wd0, $wu0, $wu1` (s registers), and
the translator emitted `fadd.d` for it, as it did for `scvtf $wd0`. RISC-V
keeps a single in the low 32 bits of a float register with the upper 32
bits all ones (NaN-boxing): a .d op on a single, or a .s op on a value that
is not NaN-boxed (written by fmv.d.x), reads NaN.

Separately, RISC-V's fcvt.d.s and fcvt.s.d return the canonical NaN, while
arm64's fcvt keeps a NaN's sign and payload (quieted).
So does RISC-V's fmax.d of a NaN, which arm64's backend uses to widen a
Float32 (`fmax d, u, u` quiets a signaling NaN; calls.xo, task #1155):
f32_widen_exact printed the canonical NaN for every NaN input.

## Fix

rv_fw picks .s or .d from the destination operand's width for the
arithmetic, unary, fused and int-to-float forms. fcvt between widths goes
through rv_widen and rv_narrow, which read the single through its bits
(fmv.x.w, then fmv.w.x boxes it) and build a NaN's result from its bits.
An fmax or fmin of a double with itself becomes rv_quiet: the value moved
as is, and a NaN's quiet bit set in its bits.

## How to avoid

A new float template form on arm64 needs its single (w placeholder) case in
rv.xo too; rv_test.xo's "single precision" test lists the forms.
