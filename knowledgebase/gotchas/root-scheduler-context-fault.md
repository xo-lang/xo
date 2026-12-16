# The root scheduler's loop shared main's context: a fault escaped task.isolate

Status: Observed (2026-12-15, task #2302)

Symptom: TestStdCorpora llvm/taskfuzz on linux/arm64 failed with
`fault: a semaphore ... at taskfuzz_test.xo:71` or `fault: fault at ?`
escaping `task.isolate`, exit status 70 (ctier 4d0136b643, host 4).
Reproduced in Docker on linux/arm64: 11 of 100 runs of taskfuzz on llvm
with XO_THREADS=4 (1 of 100 on arm64), and 352 of 500 runs of a
`map_concurrent` then `isolate` loop with XO_THREADS=4 XO_DEFER_WAKE=0
(0 of 500 of an isolate-only loop; 0 of 100 of taskfuzz llvm after the
fix).

Cause: `entry.run_main_fiber` made main's context (`ctx.cur()`) current
on the root thread, and `pool.fiber_run` restores that thread's context
after each fiber parks. While main's fiber ran on another worker and
raised a fault (`C_FAULTING` set on its context), generated code on the
root stack after a call (the test world's `twrun.kick` from `pool.kick`
in `root_idle`) called `fault_continue`, which read the thread's current
context, saw main's faulting flag, and re-raised the fault on the root
stack (`fault_raise_cur(0, 0)`). Main's `C_BOUNDARY` lay on its fiber
stack 1 GiB away, so the unwinder stopped at once and `fault.exit`
printed the cleared record as `fault: fault at ?`. Moving the root loop
to the process's main thread (14525c1a4d, task #2094) raised the rate;
the old separate root thread had the same race (10 in 100 with
deferred wakes off).

Fix: `ctx.scheduler()` makes a context for the loop (not a deadlock
root, not in `xo dump`'s roots), and `run_main_fiber` sets it as the
root thread's current context while main keeps its own context on
`main_fiber`. The same check on a worker thread's current context sees
0 or a separate root context, never a faulting fiber's.
`internal/stdtest` TestRootSchedulerFaultContext runs a
`map_concurrent` then `isolate` test loop under `XO_DEFER_WAKE=0` and
`XO_THREADS=4`; it failed with `fault: fault at ?` before the fix and
passes after.
