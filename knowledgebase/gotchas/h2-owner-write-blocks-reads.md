# A shared HTTP/2 connection's owner that only writes deadlocks with a peer that only writes

Status: Observed (2026-12-09, task #1854)

## Symptom

releaseeval 32-grpc-proto on v0.60.1: `grpc unix xo client -> xo server:
concurrent.64: go=ok=64 | xo-xo=ok=1`. 64 concurrent unary calls (0 to
63,000 bytes each) from an Xo client to an Xo server over a Unix socket:
one call ended, the rest waited until their deadline. grpc-go's client
against the Xo server and the Xo client against grpc-go's server passed,
and so did the same calls over TCP. Once the stall was fixed, about 1 run
in 4 lost one call to `GOAWAY ... ErrCode=FRAME_SIZE_ERROR`.

## Cause

Two problems:

1. The client's I/O owner (ADR 0803) wrote with a blocking send and did
   not read until the write ended. Xo's server reads and writes a
   connection in one task, so it stops reading while it writes its
   responses. Over a Unix socket (a few KiB of buffer) both sides blocked
   in writes. TCP's loopback buffers are large enough to hide it, and Go's
   peers read in a goroutine of their own.
2. A new stream kicks the owner out of its read by putting the
   connection's deadline word at 1 (`h2_kick`). The kick also ended a
   write that was waiting for room, partway through a frame. The owner's
   next write began a new frame, and the server read a length from the
   middle of one.

## Fix

`hclient.send_plain` with `drain` (every `h2_write`): a write that would
block reads what the peer sent into the connection's buffer, then waits
for room in 2 ms slices. A kick does not end it (the owner sees the kick
at its next read). A write that fails sets `P_WFAIL`: nothing more is
written on the connection and no new stream takes it.

## How to avoid

- Test concurrency over a Unix socket as well as TCP: small buffers show
  write and read ordering bugs that loopback TCP hides.
- A wake meant for a read must not end a write: a partial write leaves
  the stream undecodable.

## The TLS path (task #1858, 2026-12-09)

The fix above covered plain connections only. Over TLS, `tlsio.send_all_real`
had the same two faults (no read while it waited, a wake ending the
write), and a third: `tlsio.negotiated_of`, which every stream of a shared
connection calls (`hclient.tls_neg`, Response.TLS), loaded the handle's
boxed Conn without a reference while the owner's `save` released it
(SIGSEGV in `obj.h_free_n`). The handle keeps the handshake's Negotiated
in its third word now. Check both transports when fixing one: the
release check failed 1 run in 4 on TLS after the Unix fix landed.
