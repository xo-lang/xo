# A nonblocking send on Windows takes a whole large buffer

Status: Observed (2026-12-13, task #2148)

## Symptom

A test that writes one 8 MiB buffer to a peer that never reads, and expects
the write to end on its write deadline with "i/o timeout", passes on Linux
and macOS but gets `ok` on Windows (std/native/tls_test.xo's write deadline
test and its plain TCP control, Windows trial in public CI run
49152253546).

## Cause

Winsock's nonblocking send() accepts the whole buffer while the socket has
any send room, past SO_SNDBUF, so the first large write returns at once and
only a later write would block. Linux and macOS accept only what fits in
the send buffer, so the one write waits and meets the deadline. Xo's write
path (netconn.xo conn_write_real) waits on the deadline whenever a send
would block, on every OS: the runtime is right, the test's assumption was
not.

## Fix

Write until a write fails (with a cap), as Go's write timeout tests do,
rather than expecting one large write to block. A test that needs a write
to block on Windows needs more than one write.
