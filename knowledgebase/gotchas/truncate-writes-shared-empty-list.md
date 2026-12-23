# clear() or truncate() of an empty list was a bus error on arm64

Observed and fixed 2026-12-23 (progen.Collections, 8 of 2,000 programs;
in every release since v0.62.0).

## Symptom

`var xs: List[Int] = []` and then `xs.clear()` stops with `fatal error:
SIGBUS` on arm64, in debug and release builds. Any list that is empty at
the call does it (`xs.filter(...)` with no match, a list popped to its
end by a copy) when its elements hold no counted memory. LLVM ran it.

## Cause

The update op `list.trunc` (decision 0823) stored the length without
asking whether it changes. On arm64 the empty list is a constant in the
function's own code (compiler/arm64/emit.xo, local_empty), which cannot
be written.

## Fix

compiler/ssa/call.xo branches: the op runs only for a list longer than n,
which is never the shared empty one. An op that writes a list's header
needs a non-empty list or an allocation before it. Golden:
`list_truncate_empty`.
