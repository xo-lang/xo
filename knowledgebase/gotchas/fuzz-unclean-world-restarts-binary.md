# A fuzz case that leaves the test world unclean restarts the served binary

Status: Observed (2026-12-13, task #2144)

## Symptom

A `--real` network property row under `xo test --fuzz` runs out of
ephemeral ports (EADDRNOTAVAIL, "address already in use") on the Mac
after some thousands of cases, although `testing.peer_listen` reuses one
port per row (task #2034). netstat shows one TIME_WAIT per case, each on
a new port.

## Cause

`--fuzz` serves the cases from one test binary (compiler/xo/test.xo
run_fuzz, serve_fields). A run that leaves the world unclean (twrun.xo
between(): a pending timer, a listener, a cancellation) ends that
binary, and the harness starts a new one for the next case. Process wide
state such as peer_listen's port (peerport.xo) starts at 0 again, so
every case bound 127.0.0.1:0. Nothing reports the restarts (task #2149).

std/http's hostile server row left it unclean every case: the peer closed
first while the client kept its connection idle. 1000 cases ran in 34
binaries (PIDs sampled every 50 ms) before the fix and in 1 after.

Every dialing case was unclean too (task #2149): netconn.xo dial_race
waits with a 300 ms dual stack fallback deadline, and when the connect
wins pd_wait_ctx only disarms the timer, which stays in the poll heap
until due or until the connection's timers are freed; between() counted
any queued timer. 20 cases of listen, dial and close ran in 10 binaries.

## Fix

End each case's connections inside the case. The http row's peer now
ends as Go's reference does (close_write, read to the client's EOF,
close), and its client keeps no idle connection
(`with_max_idle_per_host(-1)`). Since task #2149 between() counts only
live timers (poll.xo timer_live) and `xo test -v --fuzz` prints how many
binaries served the cases: more than one names the cause. Draining in testing.peer_serve for every
user is no fix: grpc's clients keep their connections, and its row went
from 4 s to 330 s.
