# x86-64 assembler: VEX integer ops named with xmm registers encode 256 bit

Status: Observed (2026-12-12, xo-lang-1, task #2076).

## Symptom

`vpaddq %xmm13, %xmm15, %xmm15` and `vpshufd $0xee, %xmm15, %xmm13` in a
template assembled without an error, and objdump showed them as
`vpaddq %ymm13, %ymm15, %ymm15` and `vpshufd $0xee, %ymm15, %ymm13`.

## Cause

compiler/macho/enc_amd64.xo's VEX integer forms (`vpaddd`, `vpaddq`,
`vpsubb`, `vpcmpeqb`, `vpsadbw`, `vpshufd`, `vpxor` and the rest of that
list) are written for AVX2's 256 bit form only: they always set VEX.L
and take the register number, not its width, so an xmm name is read as
the ymm of the same number. A 128 bit VEX op (which zeroes the upper
lane) is not available.

## Fix

Name ymm in templates, so the text says what runs, and make sure the
upper lane's result is harmless (cpu.count_eq_run32's reduction reads
only the low quadword). Where a 128 bit result with a zeroed upper lane
matters, use `vextracti128` (it writes an xmm and zeroes the upper
lane), or add a VEX.128 form to the encoder with a width check on the
operands.
