# 0805: task.budget(cpu:) charges the thread's CPU time, not wall running time

Status: Accepted (owner, 2026-12-08, xw decision #799; xo-lang-1, task
#1765; found by #1764). Built: sysio.thread_cpu_ns, budget.mark and
charge, pool.yield_budgeted (the mark carried across a preemption or
yield); test golden task_budget_thread_cpu.

## Context

`task.with_budget(clock, task.budget(cpu: D), f)` (decision 0173, native
since 0175) stops f once its tasks have used D of "cpu". The spec
(spec/std.md "Resource budgets") defines that as running time: "time its
tasks spend outside blocking waits, measured on the real monotonic
clock". The native runtime does exactly that: std/native/llrt/budget.xo
`mark` stores `sysio.mono_ns()` when a context's stretch starts (a
resume, a task's start) and `charge` adds `mono_ns() - start` at every
QUANTUM (1024) polls and at every `pause` (a blocking wait), summed over
the budget's chain.

Monotonic time between two polls is the time the thread held the task
plus the time the operating system left the thread runnable but not
running. On an idle machine the two agree. On a loaded one they do not:
0173 already noted that running time "overcounts when goroutines are
descheduled by an oversubscribed machine".

Observed 2026-12-08 (task #1764): the 0.60.0 candidate's continuous tier
failed TestFrontCacheAcrossPrograms on host 4 because std/random's
scaling guard, `task.with_budget(os.clock, task.budget(cpu: 2s), ...)`
around a shuffle of 2,000,000 values, returned `Err(Exceeded("cpu"))`.
The whole std/random test module uses 0.19 s of CPU on the Mac Studio;
the guard ran in that test's first pass (8 builds and their tests at
once) inside a 3308 s arm64 step with the suite's other packages, on a
20-CPU container. Nothing in the window between the passing and failing
runs touched std/random, std/task, llrt or the compiler. 97 files under
std/ carry such a guard (`grep -rln 'budget(cpu: 2s)' std/`, 2026-12-08),
each "cpu: 2s" meant as CPU work.

What a cpu ceiling is for decides the clock:

- Denial of service by a dependency (0173's motivation): an attacker's
  input that makes a parser go quadratic burns CPU. CPU time measures
  that work; wall running time also charges the victim for every other
  process on the machine, so a loaded server cancels honest requests
  first, exactly when it has the least room to retry them.
- Latency bounds are a different tool: `task.with_timeout` and
  deadlines measure wall time already, waits included.

## Decision (proposed)

`cpu` is the CPU time the budget's tasks used: the time the operating
system ran their threads while they ran the tasks, user and system.

- `mark` and `charge` read the calling thread's CPU clock in place of
  `mono_ns()`: Linux and FreeBSD `clock_gettime(CLOCK_THREAD_CPUTIME_ID)`
  (the id prof.xo's `weight` already reads on Linux; a system call, no
  vDSO, about 0.2 us, once per 1024 polls and once per wait), macOS
  `clock_gettime_nsec_np(CLOCK_THREAD_CPUTIME_ID)`, Windows
  `QueryThreadCycleTime` scaled by the measured cycle rate or
  `GetThreadTimes` (its 15.6 ms tick is coarse: a ceiling under about
  50 ms is rounded on Windows, documented), wasm the monotonic clock as
  today (WASI has no per-thread CPU clock in the runtimes we test).
- Every stretch stays on one thread: a stretch starts after a task is
  placed on a thread (resume, start) and ends before it leaves it (a
  wait's pause, the budget's end). The implementation checks that a
  fiber switch inside a stretch (pool.yield_now, a preemption) ends and
  restarts it, so one task's stretch never charges another task's CPU
  time; where it does not today, that is fixed with this change (the
  same mistake already overcharges the wall clock).
- The spec's sentence changes to "the CPU time its tasks use (user and
  system, per thread; on wasm, running time on the monotonic clock)".
  `with_budget` keeps its `clock` effect: CPU time is observed, not
  deterministic. `steps` stays the deterministic unit.
- CHANGELOG and std/changes/task.md: a behavior change; budgets fire
  later, never earlier, than before for the same work.

## Consequences

- A loaded machine no longer cancels budgeted work that is within its
  ceiling: the std scaling guards stop failing under test load (#1764's
  cause), and a server's per-request budgets stop shedding honest
  requests when the host is busy.
- Work that is slow because it waits on memory or contended locks while
  running is still charged: that is CPU the task used.
- Time a task spends runnable in Xo's own run queue (no thread for it)
  is no longer charged; it was charged only when a thread had the task.
  Unchanged in effect.
- One more system call per 1024 polls on Linux and FreeBSD; the budget
  poll's cost under a budget grows by about 0.2 us per 1024 iterations.
  The cost without a budget is unchanged (no budget, no poll).
- Windows' coarse thread times make small cpu ceilings inexact there;
  the spec says so.
- #1764's first-pass skip of the guard cases stays useful: it keeps the
  fcache test independent of std's timing tests either way.

## Alternatives

- Keep wall running time (today) and raise every guard's ceiling: hides
  the problem in tests and leaves production budgets load-sensitive.
- Process CPU time (`CLOCK_PROCESS_CPUTIME_ID`): charges every other
  task's work to the budget; wrong for a budget that covers one call.
- Both clocks (a new `wall:` field for running time beside `cpu:`):
  more API for a case `with_timeout` covers.
- Count only `steps` in the std guards: deterministic, but a step limit
  does not bound a single slow call into code that is not polled (the
  guards' comment on std code), which is why they also check wall time.
