# Branch narrowing that recurses per lookup tripled the compiler's build

Status: Observed 2026-12-06 (task #1653)

## Symptom

The first version of the native range analysis' branch narrowing
(compiler/arm64/ranges.xo) built compiler/xo cold in 190 s where the base
xo took 64 s, with the same output size and only 2.4% fewer overflow
checks.

## Cause

Every operand lookup (range_get, called for each operand on every round
of ranges_fix's fixed point) walked up to 48 dominators, and at each one
evaluated the entry condition; a Bool block parameter (how `a || b` is
lowered) walked its incoming edges' source blocks again, recursing up to
10 levels. The work per lookup multiplied by the dominator depth at each
level.

## Fix

Facts are computed once a function, in block order (entry_conds): per
block the intervals and relations its one incoming Branch edge proves,
per edge the same, and a Bool parameter's join memoized (rjoin). A lookup
reads only the blocks with facts on its dominator chain (rjump), a short
list each. Cold builds of compiler/xo: 33 and 61 s base, 36 and 37 s
with the change (the Mac under other load).

## Avoid

A per-lookup analysis in ranges_fix runs nvalues x rounds times: keep it
a table read. Time a cold build of compiler/xo with private
XO_BACKEND_CACHE_DIR and XO_CACHE_HOME against the base before a gate;
a warm shared cache hides the cost (the base's 38 s build was a cache
hit).
