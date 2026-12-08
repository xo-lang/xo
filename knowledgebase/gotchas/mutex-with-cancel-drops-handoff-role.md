# A canceled task can lose a role it holds when it calls Mutex.with

Status: Observed (2026-12-08, task #1724)

## Symptom

ADR 0803's shared HTTP/2 client connections passed their tests, then under
`xo test --race` (slower timing) the request after a stress run of 65
streams, some of them canceled by `scope.cancel()`, timed out after 10 s:
the connection was stuck, every new stream waiting for an I/O owner that
was gone.

## Cause

`Mutex.with` waits for the mutex, and waiting is a cancellation point
(spec/std.md 2.7). A canceled task that held a role recorded in the
mutex's value (here the I/O owner's stream id, and its stream's entry in
the table) and called `with` to give the role up was unwound at that wait:
the closure never ran, so the role stayed taken and no one was woken.
Any hand-off protocol whose release step is a `with` has this hole.

## Fix

Take the state under a lock that is no cancellation point, then call
`try_with`, which never waits (it is not a cancellation point, and with the
outer lock held it always gets the mutex): std/native/llrt/http1.xo
`sh_with` takes hclient's `P_SMU` lock word (`pool.lock`) around
`m.try_with(f)`. Waits a canceled task must survive are written as calls
that return a result (`poll.park_wait_until` gives CANCELED), not as
unwinding waits. Test: std/native/http_test.xo "many concurrent HTTP/2
streams with timeouts and cancellations share connections correctly",
run with `--race`.
