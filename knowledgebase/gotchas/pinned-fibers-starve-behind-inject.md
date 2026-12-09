# Preempted fibers waited behind tasks that yield

Status: Observed (2026-12-09, task #1862, from ds-1's std/mmap stress under #1852).

Symptom: std/mmap's stress program (64 tasks mapping, checking and closing a 1 MiB file) faulted
`XO-F005: a shielded defer ran for 1m24s` at its `defer m.close()` on linux/arm64 host 2, 16 to 130 s
into a run (passes with `XO_PREEMPT=0` or `XO_THREADS=64`); the close itself is fast. On the Mac with
`XO_THREADS=4`, a CPU bound task among 32 channel ping-pong pairs waited 7.9 s of an 8 s run.

Cause, two parts:
1. A fiber SIGURG preempts (decision 0318) goes on its worker's pin list, which only that worker runs,
   and find_work took the list only once the ring and the inject queue were empty, and not in its
   once-a-slice fairness step either (the step a pair of direct-switching fibers returns to). Tasks that
   yield or park and wake (channel pairs, polls) keep those queues full, so pinned fibers waited without
   bound.
2. A task looping in runtime code (file syscalls, mmap and munmap, Bytes compares) is never preempted:
   SIGURG is declined while the pc is in runtime code (27,717 declines against 8 preemptions in 10 s of
   64 file-reading tasks, instrumented async_signal), and async-preemption targets have no loop polls.
   Such a task holds its worker until it parks.

Fix: part 1 (task #1862): find_work takes a pinned fiber first every other round and first in its
fairness step. Test: golden pinned_fair (XO_THREADS=4, 32 pairs and 8 spinners, no spinner waits 1 s;
fails 3 of 3 at the base on the Mac, a 1.5 to 3.9 s wait). Part 2 is the owner's choice (xw ask #820:
loop polls in loops that call, return address hijacking, or polls in the long runtime loops), measured
behind a flag; until then a runtime-bound loop can still hold its worker.

## Second trap in the fix (2026-12-09)

The first part A served the pinned list first in the fairness step every
slice. A pair handing off through direct switches returns to find_work
only at that step, so the ring was then never reached: 7 of 8 freshly
spawned spinners ran no round in 4 s on the Mac while the first spinner
ran 109,000. pinned_fair did not see it, because each spinner's clock
started at its own first round. Fix: the fairness step alternates (a bit
of its clock reading) between the pinned list first and the ring first,
and pinned_fair counts every wait from the program's start. All 8 spinners
then ran 12,900 to 15,900 rounds with worst waits of 156 to 323 ms.
Lesson: a starvation test must time from a shared start, or a task that
never ran looks fine.

## Rejected alternatives: loop polls back on (2026-12-09)

Two further changes were measured and turned down (owner, xw ask #820 and
decision #821: neither, ADR 0318 stands); do not retry them for this
fault:

- B, keeping the loop poll in loops that make a call under async
  preemption (an `XO_PASSES=+call_polls` prototype): host 1 `xo bench
  --ab` on top of the fix cost sort 1.037 (1.026 to 1.049), words 1.039,
  trees 1.031, over ADR 0318's 2% bar.
- C, explicit polls in the runtime's file and mmap loops: first judged not
  needed, wrongly. The find_work fix alone (30d2e406a7) ran the 64-task
  std/mmap stress clean for 2 runs of 3 minutes on host 2, but stdproven's
  10-minute run at that commit faulted XO-F005 ("a shielded defer ran for
  1m48.7s", ds-2, 2026-12-09, task #1876). See the next section.

## Third trap: a hog in runtime code never reaches find_work (2026-12-09)

Symptom: XO-F005 again, with the find_work fix in, on a longer run.

Cause: the find_work fix only changes what a worker takes next; a worker
whose task never returns to find_work serves nothing. The stress task's
loop is stat, open, mmap, close, a 1 MiB compare and munmap: direct
syscalls and runtime code, none of which parks on a regular file. SIGURG
is declined whenever the pc is in runtime code (async_pc_ok), so the
monitor's request is served only when the signal lands in the loop's few
instructions of its own code: rarely on a loaded host, never for minutes
at a time. Short runs passed by chance.

Fix (task #1876): prelude fs_check calls pool.preempt(), so every file
operation serves a request SIGURG had to decline (one thread-local load
when none is out). The test is golden file_op_hog: two workers, two tasks
reading a file in a loop, a third task's deferred work within 300 ms (the
base waits 584 to 3,004 ms). A 3-minute clean run proves nothing about a
10-minute one: judge a starvation fix by a test that fails at the base,
not by the stress program passing.
