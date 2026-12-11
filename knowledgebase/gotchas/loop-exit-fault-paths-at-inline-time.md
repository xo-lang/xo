# A counted loop has fault exits at inline time that the final IR folds away

Observed 2026-12-10 (task #1952).

## Symptom

A new loop pass (compiler/ssa pushreserve.xo) that required the loop's
test to be its only way out never fired on bench/perf/region's fill loop,
`for i in 0..SIZE { b.write_byte(UInt8(...)) }`, though the loop in an
`XO_DUMP_FN` dump had one exit plus landing checks, and a hand built copy
of that loop in a unit test passed.

## Cause

`XO_DUMP_FN` shows the function after every pass. At the backend inline
stage (compiler/arm64 inline.xo inline_body), where such passes run, the
`UInt8(x)` conversion still had its range check: a branch on
`(x >> 8) != 0` to a block that releases the loop's values, builds the
fault message ("main.xo:21:18", num.append_int, str.concat across about
nine blocks) and faults. A later pass proved the check false and folded
it, so the dump showed a plain jump.

## Fix

Accept an exit as a fault when every way on from it ends in `Op.Fault`
or `Op.Unreachable` (pushreserve.xo faults_at, a bounded search), as well
as a branch on `rt.landing`. To find which check rejects a loop at that
stage, return a reason string from the check (reserve_push_whys) and, for
one function, put the reason into a value the dump prints (a call's name)
for one build; the dump of the stage you need is not available.
