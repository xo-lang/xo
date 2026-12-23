# A `--race` program can hang in the runtime's signal handler

Status: Observed 2026-12-23 (public CI run 51315945211, then 16 of 1,712 runs
on linux/arm64). Fixed: `--race` checks nothing in the runtime's signal handlers.

## Symptom

`internal/llvm` ended with "the package failed with no failing test" after
3 h 20 min: TestGoldenTasks/signal_notify had run for 125 minutes on
linux/arm64, its program alive and silent. The test gave its programs no
time limit.

## Cause

On Linux the runtime installs its handler of SIGINT, SIGTERM and the
signals of `Proc.notify` with the system call, so ThreadSanitizer does not
know of it and cannot hold the signal back while its own code runs. The
handler (poll.xo `on_signal`) counts the signal with an atomic add, and
LLVM's ThreadSanitizer pass instruments atomics in every function, one
without `sanitize_thread` too. A signal that lands while the thread is inside
ThreadSanitizer, holding one of its locks, then waits in the handler for the
lock its own thread holds. At a hang /proc shows it: the thread sleeps in a
futex with the signal in its SigBlk, so it is inside the handler.

## Fix

compiler/llvm func.xo `race_handler`: the handlers and their C entries are not
`sanitize_thread`, and each access in them, atomics included, is
`!nosanitize`, in `--race` and in the checked runtime's builds
(`XO_TSAN_RUNTIME=1`). TestRaceSignalHandlersUnchecked reads the IR.
TestGoldenTasks stops a program after `testtmp.ProgTimeout` and names it.

The native backend instruments nothing in std/native/llrt.

## Avoid

- Installing the handler through ThreadSanitizer (as SIGPROF's is,
  [tsan-cpu-profile-stall.md](tsan-cpu-profile-stall.md)) is wrong here: it then
  runs at the thread's next intercepted call, and a worker asleep in the
  runtime's own futex wait makes none, so Ctrl-C could be lost.
- A new handler installed by the system call goes into `race_handler`.
