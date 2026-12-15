# An idle connection parked after the server's resumer had ended

Status: Observed (2026-11-22, xo-4c found it as task #666, Xo Lang 1 fixed it as task #671).

Symptom: a program with an http server in a background task, a request
from a client in the same scope, then the scope's end, was sometimes
still running long after its output: `twincheck -time 5` of
bench/perf/grpcreflect called it a hang (4 of 4 rounds on linux/arm64
host 1), and a minimal h2c server stalled in 1 run of 450 to 2 of 92
there, never on a loaded host. Every worker slept on its futex, the
poller thread in epoll_wait, `xo debug tasks` showed the server's task
`blocked in serve (canceled)`, and one connection's sockets were still
open. It looked like a lost wakeup, and a signal seemed to end it.

Cause: not a lost wakeup. When serve's scope is canceled, serve waits
for its connections to end for at most 30 s (hserve.xo srv_wait), and
the program ended by itself after that. The first check of the "hang"
waited 20 s, attached a debugger, then ran `xo dump` with a 10 s
timeout: past 30 s, so the dump's signal got the credit. The
connection that stayed open had parked as idle (decision 0449: no task
holds it, the resumer task resumes or closes it). On the cancel the
resumer ends in drain, which closes what is parked then; this
connection had read "not canceled" just before and parked after the
drain and before stop_at marked the server stopping. hc_park already
refused a park after a stop, for the same reason, but not after the
drain. An HTTP/2 connection parks the moment its response is sent
(HTTP/1.1 lingers 20 ms first), which is when the client's scope ends.

Fix: drain marks the server (SR_NORESUME) under the lock hc_park
holds; a park after it is refused, and one that the drain passed
between its listing and its pd_park takes itself back. The connection
reads on, finds the cancel, and ends.

How to avoid: a "hang" with a server in it: time it with no signal
and no debugger before reading the scheduler (30 s is srv_wait). To
prove an ordering a run hits once in hundreds, hold the two steps
apart in a scratch build (here a spin of 60 ms before the park and of
400 ms before the stop: 31 s every run before the fix, 1 s after). A
record with no task of its own needs an owner on every path that ends
the owner it had.

## A second window: a connection fired after the drain (task #710, 2026-11-22)

Observed with a scratch delay (a 100 ms spin at the start of hserve.xo
cont_fire): 30 s in 3 of 3 runs before the fix, 0.15 s after, with a
program that sends its next request on a kept-alive connection as the
server's scope ends.

The fix above stopped a connection from parking after the drain. The
other order was still open: a connection parked before the drain that
the poller takes from its descriptor (readiness or a close) just then.
The drain's pd_unpark fails for it, the drain sweeps the ready list and
ends, and the poller's cont_fire then puts the record on that list and
wakes a resumer that is gone. cont_fire now tests the drain's mark
(SR_NORESUME) under the lock the drain sets it under and ends the
record itself.

The rule, said once more for both windows: a hand-off to a service
needs the service's "I have ended" mark tested on the handing side,
under the lock that sets it. The audit that found this read every park
of the runtime; the fiber parks (channels, select, mutex, await, scope
join, timers, descriptor waits, HTTP/2 streams) latch a signal and
publish under the condition's lock, and none had the gap
(~/xo-lead/notes/xo-lang-1/p710/inventory.md at the time).

## A third window: a stop that waited on itself (task #2292, 2026-12-15)

Observed in hxo (0.62.1, darwin/arm64), which stops its server's
Stopper and then cancels the server's scope on exit: with idle
kept-alive connections open it sometimes never exited. A stack sample
showed the stopper in hserve.xo stop_at, inside poll.pd_close, inside
hc_free, waiting for hconn.lock; the connection tasks waited for the
same lock.

The drain's mark from task #710 made cont_fire free a record it is
handed after the drain: freeing the resume function can drop the
connection's last reference, and hc_free unregisters the connection
under the server's lock (SR_MU). stop_at and srv_close close
connections under that lock, and a parked connection's close fires its
continuation synchronously (pd_close calls cont_fire). When the stop
ran while the drain had marked the server but not yet taken that
connection back, the stop freed the connection under its own lock and
waited for ever. Shown with a 100 ms scratch delay after the drain's
mark: hung on the first of 5 rounds before the fix, 5 rounds in 1 s
after.

Fix: under the lock the close takes the continuation off the
descriptor without firing it (poll.pd_close_cont, hserve.xo
close_conn_held), and the caller hands it off after the unlock.

How to avoid: never drop a reference, or call anything that may
(a hand-off, a close that fires a callback), under a lock that the
object's free function takes. Taking a reference under the lock is no
way out either: a record whose count already reached 0 may sit in the
list while its free waits for the lock.
