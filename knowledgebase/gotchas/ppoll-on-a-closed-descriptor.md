# A kernel wait on a descriptor another task closes

Status: Observed 2026-11-22 (task #739).

## Symptom

std/pty's Linux read with no deadline, waiting in ppoll(2) instead of
on the poller, failed "close ends a read waiting in another task" 3 of
3 on linux/arm64 host 2: `Err(Io(msg: "read /dev/pts/0: bad file
descriptor"))` instead of `Ok(None)`.

## Cause

The close in the other task freed the poller record, which closed the
descriptor at once: the record's operation count (poll.pd_begin) was
not held, and the poller frees a closed record at its next round
whatever its operations. ppoll on the closed number answers POLLNVAL,
and the read after it got EBADF (or could read a file another task
opened under the same number).

## Fix

The kernel wait and the read after it count themselves in the pty
record (ptyos.xo PT_KW, kw_enter and kw_leave); close marks the count
closing and frees the poller record only when no reader is in it, else
the last reader frees it as it leaves (kw_close). Any new path that
blocks in the kernel on a poller-owned descriptor needs the same hold.
