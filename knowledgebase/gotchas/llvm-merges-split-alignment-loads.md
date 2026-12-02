# LLVM merges an aligned and an align 1 load of the same address

Status: Observed (2026-12-02, task #1173, clang 23.1.3 on host 2)

## Symptom

An address test meant to give riscv64 one `ld` when the address is
aligned (`and p, 7`, branch, `load i64, ptr p, align 8` in one arm and
`load i64, ptr p, align 1` in the other) compiled to the plain byte
sequence (8 `lbu`, 7 shifts, 7 ors) with no test at all. A `<8 x i8>`
load bitcast to i64 in the slow arm merged the same way.

## Cause

SimplifyCFG hoists or sinks a load that both arms of a branch make from the
same pointer into one load, keeping the smaller alignment, and then the
branch is empty and goes too. riscv64 (rv64gc) expands an align 1 load
into bytes.

## Fix

Make the slow arm differ in shape: two half-width align 1 loads (two
`load i32`) combined with `zext`, `shl` and `or`. LLVM keeps both arms; the
aligned arm is `addi, andi, bnez, ld`. compiler/llvm/func.xo `load_any` and
`store_any` do this; test/codegen/rvalign checks the arms are in the IR.
An out-of-line helper for the slow arm also kept the arms apart but made
every caller save `ra` (and callee-saved registers, unless the helper is
`preserve_mostcc`) on the fast path too. The prototype IR and its riscv64
output are in task #1173's notes.
