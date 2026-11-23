# A deterministic run's idle root missed its ready list

Status: Observed (2026-10-23, decision 0350 stage 2)

## Symptom

Under `xo test --seed`, every test that waits on the test world's fake
clock (sleeps, deadlines, grace periods) hit the 60 s real time limit.
A sample of the test binary showed the root thread on a futex in
root_main and no other thread.

## Cause

A det build runs every fiber on one thread and keeps ready fibers in
det.xo's ready list, not in the run rings. The idle path's deadlock
check kicks the virtual clock, which wakes the sleeper onto that list,
then asks pool.xo any_work whether to park; any_work looked only at the
rings and the inject queue, so the root parked with work ready.

## Fix

any_work returns 1 when det.built() and det.ready() > 0. Any new
"is there work" test in pool.xo must count the ready list too
(TestTestSeedFakeClock).

## Second case: an item from another thread (Observed 2026-11-22, task #759)

A deterministic run that ran short commands hung about once in a few
thousand commands (5 of 96 runs of 400 `Cmd.output` calls, eight runs
at a time on the Mac; `xo dump`: "main: blocked in network I/O" at the
command). push, rq_put and inject_add put the item on the ready list
and returned: "the root runs every item, so nothing is woken". But the
root sleeps when it has none, on its futex when the poll token is the
poller thread's, and an item that thread added then woke nobody.

Fix: pool.xo det_wake, called after each det.add: a caller that is not
a worker takes the root off the idle list and wakes its futex, or
breaks its wait in the poller (TestRunSeedNativeCommands: 64 runs of
400 commands, fails on the runtime before with 2 hung). A new way onto
the ready list must end in det_wake too.
