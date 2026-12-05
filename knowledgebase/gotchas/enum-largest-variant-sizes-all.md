# One large enum variant sizes every value of the enum

Status: Observed 2026-12-05 (task #1509).

## Symptom

A build importing std/asn1 (which imports std/charset, 90,000 `(Int,
Int)` const table entries) held 427 MB in use at the end of parsing.
`parse_paren_or_tuple` alone held 189 MB, about 1.3 kB a pair.

## Cause

An enum value is as large as its largest variant: payloads are inline,
and only the field that closes a recursive cycle is boxed (decision
0052). `Expr.FnLit(f: FnLit)` carried FnLit's inline `Type?` (20 words)
and `ErrSpec?`, 44 words, so every `Expr` (an integer literal, too) was
360 bytes, and a `List[Expr]` of over 256 byte elements started at one
slot and grew to four. `List.with_capacity(n)` was exact only for
elements of 8 bytes or less (decision 0448), so pre sizing did not help
184 byte Exprs either.

## Fix

FnLit's payload is a one element `List[FnLit]` (a box), which halves
`Expr` to 184 bytes (and `Stmt` from 171 to 105 words), and
`List.with_capacity(n)` is exact for every element size. A pair now
costs 1,325 bytes at check.dirs against 2,650 (cmd/xo
TestConstTupleTableHeap). ScopeExpr then was the largest variant (span,
Ident and an inline Block, 22 words); its body is boxed the same way,
which leaves Expr at 16 words (128 bytes) and an entry at 1,150 bytes.

To find an enum's size: `xo dev dump llvm DIR` and read its
`%"e.NAME" = type { i64, [N x i64] }` line (a throwaway main under
compiler/ for the compiler's own types: the compiler is its own module).
Before adding a variant with a large struct payload to a hot enum, box
it the same way.
