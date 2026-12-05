# A text rewrite of the LLVM IR matched a string constant

Status: Observed 2026-12-05 (task #1525).

## Symptom

`xo test --race --backend=llvm compiler/cli/dev` failed in clang:
`constant expression type mismatch: got type '[102 x i8]' but expected
'[163 x i8]'` on an `@.rs.N` string constant. Plain llvm and arm64
passed.

## Cause

`with_target_attrs` (compiler/xo/clang.xo) added the target CPU and
features to the attribute groups #1 and #4 by splitting the whole IR text
on the first `attributes #1 = { uwtable }`. A test's string literal held
that text, and string constants come before the groups in the IR, so the
attributes went into the constant's bytes (past its `[N x i8]` length)
and the real group kept none.

## Fix

The rewrite compares whole lines (a constant is one line beginning with
`@`, its newlines written `\0A`), as the riscv64 path already did. Test:
compiler/xo clang_test.xo. Any rewrite of IR text matches whole lines or
anchored prefixes, never a substring of the module.

Why only `--race` failed: a race build's group #1 is `{ uwtable
sanitize_thread }`, so the literal was the only exact match; in a plain
build the real group line came first. The exact match also meant race
builds never got the target CPU and features; since task #1526 the
groups are matched by number, whatever they hold.
