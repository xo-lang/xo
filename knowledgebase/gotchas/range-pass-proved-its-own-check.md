# The range pass used a check's result to remove that check

Observed 2026-12-22, fixed the same day (arm64 TestRun/fault_bounds,
TestRun/fault_sub_loop and TestGoldenRun/fault_audit failed on main at
52f2a5f072).

Symptom: `x - 1` at the smallest Int gave 9223372036854775807 instead of
the fault `integer overflow`, on every backend; `XO_PASSES=-range_checks`
gave the fault.

Cause: compiler/ssa/range.xo (#2532) records `v <= x - c` for `v = x - c`,
true because v's check passed. query_range also read it from right to
left, `x >= v + c`, with v at its full range: `x >= MIN + c`, which is
what v's own check tests. So the check of every such subtraction went.

Fix: such a bound is marked `checked` and limits x only where a fact
about v shows that v has run (a branch on it, or an earlier instruction
of the block). Golden `sub_const_overflow`, and a case in range_test.xo.

How to avoid: a fact that holds because an instruction did not fault may
be used only after that instruction. A pass that removes checks needs a
test of each removed kind whose check must fire, run through the whole
compiler: the unit tests of #2532 had none for `x - c` with x unknown.
