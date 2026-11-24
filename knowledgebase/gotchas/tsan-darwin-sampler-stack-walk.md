# The darwin CPU sampler's stack walk is a race under the runtime's race tests

Status: Observed (xw-1, 2026-11-24, task #880). Fixed: the walk's reads are
ignored by ThreadSanitizer.

## Symptom

internal/llvm TestGoldenTasks/native_prof_rate on darwin/arm64 printed
`child exit 134` for XO_THREADS 1, 2 and "" (Lang 1's trees l869, l844,
l842; a plain LLVM build passed). The golden printed only the exit code,
so the cause was hidden; with the child's stderr printed it was:

    WARNING: ThreadSanitizer: data race
      Read of size 8 by thread T1: x.unwind.step
      Previous write of size 8 by thread T3: x.entry.run_main_fiber
      As if synchronized via sleep: usleep, xo_x_prof_sampler

The parent of the first suspect (7e5ada645b, #787) failed the same way,
so the commit that last touched the golden was not the cause.

## Cause

TestGoldenTasks builds the runtime instrumented too (decision 0273 mode
1). On macOS the sampler thread suspends a worker (thread_suspend) and
walks its stack (prof.xo mac_walk, unwind.step), reading memory the
worker wrote with no order ThreadSanitizer can see. The golden runs
itself again with XO_PROF=cpu, the child halts on the report (exit 134),
and the parent sees only the exit code.

## Fix

prof.xo mac_sample wraps mac_walk in `sanhook.ignore_racy_reads`. The
race is benign: the walk runs only between thread_suspend and
thread_resume, after thread_get_state, which in XNU (thread_stop) returns
only once the target thread is off its CPU. The kernel's context switch
orders every store the thread made before the sampler's reads, and the
thread makes no new stores until it is resumed. ThreadSanitizer does not
model a Mach suspend, so it sees no order.
The golden prints the child's stderr when the child fails. Linux samples
in the thread's own SIGPROF handler, so it does not have this race.
