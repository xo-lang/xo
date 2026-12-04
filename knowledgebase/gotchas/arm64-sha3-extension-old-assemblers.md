# linux/arm64 SHA-3 instructions need `.arch_extension sha3` for gcc and clang 19

Status: Observed (2026-12-03, task #1255)

## Symptom

The public gate.yml (ubuntu-24.04-arm runner, apt clang-19, gcc 13 as
`cc`) failed XOBUILD-FAIL in under 3 minutes: the v0.58.0 seed's build of
compiler/xo stopped in the assembler.

- gcc's GNU as: `prog-linux.107.s:30696: Error: selected processor does
  not support 'bcax v7.16b,v29.16b,v9.16b,v4.16b'`
- clang 19 (`XO_CC=clang-19`): `error: instruction requires: sha3` on
  `sha512h` and `sha512h2`

The same tree and seed built on host 2 (clang 23.1.3) and on the Mac.

## Cause

The arm64 backend's Linux and FreeBSD assembly header enabled `crypto`,
`aes`, `sha2` and `crc`, but not `sha3`. The Keccak (`bcax`, `eor3`) and
SHA-512 (`sha512h`) instructions std runs after its CPU check need
`sha3`. clang 23's default AArch64 CPU accepts them without the
directive, so every machine the team builds on took the file; GNU as and
clang 19 assemble for plain ARMv8.0 and reject it. The windows/arm64
header already named `sha3`.

`internal/arm64`'s `assembleELF` used clang's default CPU, so
TestLinuxEmitCRC-style tests could not catch it.

## Fix

- compiler/arm64/gen.xo adds `.arch_extension sha3` to the Linux and
  FreeBSD header.
- `assembleELF` assembles with `-march=armv8-a`, and TestLinuxEmitSHA3
  (goldens sha3_vectors, cpu_sha512) fails without the directive.
- A seed cut before this fix (v0.58.0 and older) still emits the old
  header. The public CI's xo-setup gives it an `XO_CC` wrapper that
  enables sha3 for the assembler until gate.yml's seed carries the fix.

To check a header change against an old assembler, run gate.sh in an
`ubuntu:24.04` linux/arm64 container with `apt-get install clang-19 lld-19
llvm-19 build-essential`: a recent clang on the hosts hides the problem.
