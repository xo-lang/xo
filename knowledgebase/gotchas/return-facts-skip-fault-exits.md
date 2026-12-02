# A fact about every return of a function must leave out its fault exits

Status: Observed 2026-12-02 (task #1184)

## Symptom

The new summary "every List this function returns has length 256"
(compiler/ssa listlen.xo `ret_list_len`) found nothing for revcomp's
`complement_table`, which builds `List.filled(256, 0)` and returns it on
its one path. The caller's index check on the table stayed, and the
instruction count did not move (0.70G before and after).

## Cause

A function with a faulting operation (here a byte index into a Str) gets
a fault exit block from the SSA builder: `call rt.fault_continue`, then
`ret` of a placeholder value (`rt.rl_empty` for a List). That return has
length 0, so "the same length on every return" failed.

## Fix

Leave out a Return whose block calls `rt.fault_continue`: callers never
read a fault exit's results (ssa uniqvar.xo `fault_exit`, which the
uniqueness facts already use). With that, revcomp's count fell to 0.58G
(Go: 0.47G). Any new "what every return gives" summary should skip them
the same way.
