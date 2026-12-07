# 0793: interprocedural range summaries for the native range analysis

Status: Proposed 2026-12-07 (xo-lang-1, task #1653 stage 2)

## Context

The native range analysis (compiler/arm64/ranges.xo; branch-aware since
task #1653 stage 1, e2707f0f06) is per function: an entry parameter's
interval is the whole Int range, and a call's result is bounded only by
retle's parameter relations. std's float formatting keeps checks LLVM
drops because num.layout (910 instructions, landing pads, one call site,
not inlined) knows nothing of nd = ndigits(dig), which is 1 to 18: a
guard standing in for that one fact takes layout's overflow checks 16 to
8 and its shift checks 6 to 2 on linux/arm64.

## Decision

To be filled in: result intervals (a function's Int result from its
returned values), and parameter intervals of a private function from its
call sites (private functions are module-local, so std compiled apart
still sees each original call site), carried in the facts and cache keys
the way retle's relations are.

## Consequences

To be filled in.

## Alternatives

To be filled in.
