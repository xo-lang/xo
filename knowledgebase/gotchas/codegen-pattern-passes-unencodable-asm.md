# A codegen pattern passes on an instruction xo's assembler cannot encode

Status: Observed (2026-12-09, task #1871)

## Symptom

A new arm64 lowering of std/simd's blend (`fmul v30.4s, v30.4s, v29.s[0]`)
passed its `xo dev codegen` pattern test on linux/arm64, and every build
that used the kernel failed: `xo: assembler: line 12258: unsupported
instruction: fmul v30.4s, v30.4s, v29.s[0]`.

## Cause

`xo dev codegen` matches the assembly text the backend writes; it does not
assemble it. xo's own assembler (compiler/macho op.xo) encodes only the
forms someone added: fmul by element had the two-lane double form
(`vM.d[i]`, decision 0323) and not the four-lane single form.

## Fix

Add the encoding (op.xo simd_word, with rows checked against `as -arch
arm64` in macho_test.xo), and prove a new instruction form by building and
running a program that uses it, not by the pattern test alone.
