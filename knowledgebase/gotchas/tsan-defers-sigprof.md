# ThreadSanitizer defers SIGPROF, so a --race CPU profile on Linux is thin

Status: Observed 2026-12-01 (task #1056)

## Symptom

`internal/llvm` TestGoldenTasks/native_prof_rate failed on every run on
linux/arm64 hosts 2 and 3 (15 of 15 at b4fdd04666, 5 of 5 at 7e5ada645b):
`rate 0.13: 5 samples for 386 ms of CPU`, where the golden wants 0.5 to
1.5 samples per 10 ms of CPU. TestGolden (the same program without TSan)
passes there, and TestGoldenTasks passes it on macOS. Host load and steal
time were not the cause (host 3 at load 4.8, steal 0).

## Cause

Outside macOS, `XO_PROF=cpu` samples on SIGPROF from ITIMER_PROF
(std/native/llrt/prof.xo). ThreadSanitizer's signal handler does not run
the program's handler when an asynchronous signal lands in instrumented
code: it marks the signal pending and runs the handler when the thread
next enters an intercepted call, keeping one pending per signal number.
The golden's child spends its CPU in fib, which calls nothing, so the
ticks of a whole run collapse into the few that land near a call (start,
exit, the sleeping task's wakes). macOS samples from a thread of its own
(mac_sampler) with thread_get_state, which TSan does not intercept.

So `xo run --race --profile=cpu` on Linux (and FreeBSD once it profiles)
shows far fewer samples than CPU, weighted toward code that makes calls.

## Fix

TestGoldenTasks skips native_prof_rate where the sampler is SIGPROF
(`tsanSignalSkip` in internal/llvm/threads_test.go, with
TestTsanSignalSkip); TestGolden still checks the rate on every target.
Profile without `--race` on Linux.
