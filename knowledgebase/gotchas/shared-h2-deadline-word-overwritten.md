# A stream that sets its shared HTTP/2 connection's deadline word erases the owner's kick

Status: Observed (2026-12-10, task #1935)

## Symptom

std/grpc's stress (std/evidence/grpc/stress) failed about 1 run in 30 on a
loaded linux/arm64 host 2 with `bidi: rpc error: code = DeadlineExceeded`
after 60 s, the client's timeout. Stall lines in the client's shared-stream
loop (h2_sh_loop) showed every stream of one connection parked for 59.8 s,
and the connection's I/O owner in `h2_read` for 59.8 s with `kicked=true`
and 463 bytes queued to send: a kick had come, and the read never saw it.

## Cause

A kick (`hclient.h2_wake_rec`) ends the owner's read by putting the
connection's deadline word (C_WHEN) at 1 and kicking the descriptor; the
owner's read (`fill_plain`) reads the word before each wait (task #1880
keeps a kick that comes between the two). But `hclient.set_deadline`, which
std/native/http.xo calls before each read of a streamed response body (its
idle limit, the client's timeout when the request sets none), wrote the
same word from the body reader's task, which is not the owner and holds no
lock. A body read that started after a kick put the word back at now + 60 s,
so the owner waited that long with frames other streams queued (`kicked`
stays true, so no stream kicks again), and those streams waited on it.

## Fix

On a shared connection `set_deadline` writes only the stream's own deadline
(X_DL), which h2_sh_loop waits with and `h2_own_deadline` puts in the word
when the stream owns the I/O. Test: std/native/llrt/hclient_test.xo "a
shared connection's stream sets its own deadline, not its owner's word".

## How to avoid

A shared connection's word belongs to its I/O owner: any other task that
writes it (directly, or through put_deadline or set_deadline) can erase a
kick. Grep for `when_st`, `put_deadline` and `set_deadline` callers when
adding a path that runs outside the owner's loop.
