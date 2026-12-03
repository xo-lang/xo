# riscv64: a wide stack offset reload clobbers t6

Status: Observed (2026-12-03, task #1230)

## Symptom

On linux/riscv64 only, a comparison against a small constant is false when
it should be true, in a function with a large frame. x509_cert_pool failed
with "unknown authority": llrt x509verify's `build` saw `kind == ROOT` false
at kind 2 and never searched the root pool. Small copies of the function
(fewer locals, a frame under 2 KB) do not reproduce.

## Cause

`rv_emit_condbr` emits the compare's lines first, which may put an operand
(here the constant) in t5 or t6, then reloads a spilled operand with
`rv_mem_at`. Past the 12-bit immediate range `rv_mem_at` computes the
address in t6:

    li t6, 2
    li t6, 2112
    add t6, sp, t6
    ld t3, 0(t6)
    bne t3, t6, ...

so the branch compared the value with the slot's address.

## Fix

`rv_load_self` (compiler/arm64/rvemit.xo) computes a wide address in the
destination register itself and leaves t5 and t6 alone. Any new riscv64
template that loads after scratch registers are live must use it, not
`rv_mem_at`. To find such a bug: dump the riscv64 text of the failing
function and look for t5 or t6 written twice before a use.
