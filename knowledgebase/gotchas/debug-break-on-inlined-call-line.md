# A breakpoint on a line that is only an inlined call never stops

Status: Observed (2026-12-06, task #1649; cmd/xo TestDebugWaitsItsTimeout in
the 0.59.1 cut recheck on host 2).

Symptom: `xo debug -c 'break main.xo:3' -c run` printed the program's output
and "the program exited with status 0" without stopping, every run, but only
for a whole-program build (`XO_SEPCOMP=0`, which offload-gate.sh sets through
`XO_TEST_SEPCOMP=0`); the default build stopped every time. It looked
intermittent because only gate runs build that way.

Cause: in a whole-program build `stdio.println` is inlined into main. An
inlined body's line rows are the callee's own lines (decision 0239), so line
3 had no row where its code starts; its only row was the fast path's epilogue
(`ldp x29, x30; ret`). With output to a file, println took its slow path,
which tail-calls `stdio.out_slow` and never runs that epilogue. The debugger
resolved FILE:LINE from line rows alone.

Fix (compiler/debug/bpt.xo resolve): FILE:LINE also takes the entry of every
call inlined at that line (DW_AT_call_file/DW_AT_call_line), keyed to the
caller's scope, so the lowest address per function wins, as gdb does. Test:
compiler/debug core_test.xo "a line that is an inlined call stops at the
call's entry".

To find one: `objdump --dwarf=decodedline BIN | grep FILE` shows where the
line's rows are; a row on an epilogue or a branch target alone is this case.
