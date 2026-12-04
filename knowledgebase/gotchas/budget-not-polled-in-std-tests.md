# A budget never stops a loop in a std module's own tests

Status: Observed 2026-12-04 (task #1325)

## Symptom

In `std/task_test.xo`, `task.with_budget(os.clock, task.budget(steps:
10000), fn() { spin() })` over a `while true` loop never returned: `xo test
--std-module=std/task` stopped the test after 1m0s of real time. The same
test in a user module (`xo test ./dir`) passes, and so does the program
under `xo run` (internal/llvm golden `task_budget`).

## Cause

The compiler adds the budget poll (`rt.tick` and an unwinding check at each
loop iteration and function entry) only to the code of the program's own
modules (compiler/ssa/budget.xo, `poll`), never to std code. A std
module's test file is std code, so a loop written there never polls the
budget, for the steps, cpu and alloc ceilings alike.

## Fix

Test a budget that must stop a running loop from a user module or a
golden (`internal/llvm/testdata/golden/task_budget`). A std module's test
can still check a budgeted call that finishes within its budget, one
without ceilings, and one that fails.
