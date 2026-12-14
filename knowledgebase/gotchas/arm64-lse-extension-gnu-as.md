# linux/arm64 LSE atomics need `.arch_extension lse` for GNU as and clang 19

Status: Observed (2026-12-13, task #2155)

## Symptom

Public CI run 49176275830 (arm64-3, gcc's GNU as as `cc`'s assembler)
failed TestBuildDirBelowCwdSameBinary: `prog-linux.0.s:2967: Error:
selected processor does not support 'swpl x11,x10,[x12]'`, and the same
for `casa`, `casal`, `swpa` and `ldadd`. clang for plain ARMv8.0 says
`instruction requires: lse`.

## Cause

The arm64 backend's inline atomics (decision 0200, 2026-10-13; every
release since, v0.60.1 included) emit the ARMv8.1 LSE instructions,
run only after the CPU check finds LSE. The Linux and windows/arm64
assembly headers enabled crypto, aes, sha2, sha3 and crc, not lse. The
team's assemblers (clang 23's default CPU, Apple's) take them anyway;
GNU as and clang 19 assemble for ARMv8.0 and reject them. CI had passed
because xo-setup's `XO_CC` wrapper added `-Wa,-march=armv8.2-a+sha3`,
which enables LSE too; 7220f41b06 (2026-12-13) dropped the wrapper.

task #1255's TestLinuxEmitSHA3 assembles for `-march=armv8-a`, but
xotool's assembly links the C library (XO_NOLIBC=0), whose programs do
not take the inline LSE path, so no test assembled an LSE instruction.

## Fix

Both headers name `.arch_extension lse` (compiler/arm64/gen.xo).
internal/arm64 TestLinuxEmitLSE builds golden atomic_ops without the C
library (a Linux program's default) and assembles it for ARMv8.0 with
clang and, on a linux/arm64 host, GNU as; TestArm64HeaderExtensions
checks both headers name the same extensions, lse among them.

To avoid it: a new instruction family in the encoder gets its
`.arch_extension` in both headers and an assembly test built with
XO_NOLIBC=1 when the instruction is on the no-libc path.
