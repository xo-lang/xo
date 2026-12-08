# A pool lock word contended by many tasks sleeps worker threads and makes every unlock a system call

Status: Observed (2026-12-08, task #1724)

## Symptom

ADR 0803's shared HTTP/2 connection guards its state with a pool lock word
(hclient P_SMU, `pool.lock`), chosen because it is no cancellation point.
With 32 tasks sending small requests over one connection
(bench/perf/h2many), linux/arm64 took 207 ms where Go's Transport took
117 ms. A CPU profile on the host showed `pool.futex_wake` at 25% of the
samples, almost all from `sh_unlock`, and the Mac's showed 47% of samples
waiting in `pool.lock_slow`.

## Cause

`pool.lock` spins a little, then sleeps the worker thread on the word
(futex) and sets it to 2. Two costs follow under task contention:

- A sleeping worker thread runs none of its other tasks. The I/O owner
  task that would release the waiters may be among them, so the wait
  feeds itself.
- The word stays 2 while any thread may sleep (a woken thread takes it
  with a swap to 2), so every unlock makes a futex wake system call, also
  when no one sleeps any more.

`pool.lock` is meant for short runtime critical sections held by threads,
not for a lock many tasks take per request.

## Fix

`hclient.sh_lock` spins 64 rounds, then yields its task (`pool.yield_now`,
no cancellation point), up to SH_YIELDS (128) times, and only then falls
back to `pool.lock`'s sleep. The holder never waits inside a hold, so a
yield is safe. h2many at C=32 on host 1 went 147 ms (32 yields) to 124 ms
(128); 4096 yields measured the same as 128. A sleeper count beside the
word (an unlock wakes only while one sleeps) measured slower (169 ms) and
was not kept. Fewer lock holds per request (ADR 0803, "Contention") did
the rest.

For a new lock many tasks take: prefer task-level waiting (Mutex) when
cancellation is fine; else spin, then yield the task, before a thread
sleep.
