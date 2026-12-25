# The deadlock check read its counts at different moments

Observed, fixed 2026-12-25 (progen.Tasks, seeds 913058, 922505, 931009,
936535 on linux/riscv64 under qemu).

## Symptom

A program with `spawn_pinned` tasks ended with `XO-F001: deadlock: every
task is blocked` in 8 of 3,600 runs on emulated riscv64, with Xo's backend
and with LLVM, at 1, 2 and 4 threads, and in none of 300 on arm64. It
looked like a riscv64 memory order bug or a qemu one. It was neither.

## Cause

`dl_check` (std/native/llrt/pool.xo) read the blocked roots, then the idle
workers. A worker still running between the two reads could wake a pinned
task's thread (blocked count down), find no more work, and enter the
network poller, which raises its count without the pool's lock. The check
had seen every root blocked, then saw every worker idle, and the woken
thread had not run yet, so no queue held anything.

## Fix

`dl_quiet` reads the roots and the blocked count again, after the workers
and before the second read of the poller's exit count. Between those two
no worker runs, so all blocked there is one moment.

## Rule

A verdict over several counters needs one moment at which all of them
held. To test such a race, put a busy wait of a few microseconds between
the two reads in a copy of std (`XO_STD`): with 20 us here, 1 to 3% of runs
failed on arm64 at `XO_THREADS=2`, and none with the fix. 100 us hid it (the
woken thread had time to run). Same check, earlier:
[deadline-wait-reported-deadlock.md](deadline-wait-reported-deadlock.md).
