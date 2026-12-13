# Linger 0 still sent a FIN: close shut the socket down first

Status: Observed 2026-12-13, fixed (task #2144).

Symptom: after `ServerConn.set_linger(Some(0s))` and `close()`, the
dialer's read sometimes returned the end of the stream instead of an
error (2 of 10 runs on arm64, 1 of 10 on llvm, darwin), where Go's
TestNotTemporaryRead wants an error every time.

Cause: poll.pd_close calls fd_shut, which does `shutdown(SHUT_RDWR)`
before `close` (to wake waiters, and on Linux after unregistering from
epoll). The shutdown sends a FIN; close's reset (SO_LINGER 0) comes
after it, and a peer that reads in between sees the FIN. Go closes a
linger 0 socket with no shutdown.

Fix: netconn records linger 0 (C_ABORT) and its close and free call
poll.pd_close_abort, which shuts down only the receiving side
(SHUT_RD sends nothing), so the reset is the first thing the peer gets.
The golden conn_set_linger runs the closed and the dropped case.

## Which end to reset (measured 2026-12-13, darwin)

The end whose FIN goes first (a close_write, or the first close) ends in
TIME_WAIT once the other end's FIN comes back, and on darwin its own
linger 0 close does not clear a socket already in TIME_WAIT (a test's
client after close_write: 1990 of 2000 cases left one). Set linger 0 on
the OTHER end, the one that closes last, after its last read: its reset
replaces the FIN back and ends the first end's FIN_WAIT_2. The reset is
reported after the data before it (BSD and Linux), so the peer still
reads what was written. std/testing_test.xo's tls peer properties: 2664
new TIME_WAITs per 2000 cases before, 1 after (#1519); 520 before, 3
after (#1602).
