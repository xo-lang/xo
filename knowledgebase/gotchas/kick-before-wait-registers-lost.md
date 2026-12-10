# A kick that wakes only a registered waiter is lost when the waiter read its state first

Status: Observed (2026-12-09, task #1880)

## Symptom

std/grpc's test "a client stream of many small messages stays linear"
did not finish on the public CI gate (run 48363556964, v0.60.1 on a
4-core runner), about 1 run in 9,200 on linux/arm64 host 2 and 1 in 400
on a loaded host 3. With 6 busy loops pinned to the test's 4 CPUs it
hung 1 run in 96. `xo debug -p` on the hung test: the client's HTTP/2
connection owner waited to read its socket (h2_sh_loop, h2_read, fill),
main waited for the response head after close_send, the body's feeder
task had ended, and the server's stream handler waited in body_next for
more body. Both ends waited to read; nobody wrote.

## Cause

The owner, with nothing of the body queued, arms the body source and
reads. The feeder that queues the next piece wakes it with
hclient.h2_wake_rec: the connection's deadline word to 1 (a kick), then
poll.pd_kick on the descriptor. fill_plain reads the deadline word and
then calls pd_wait, which registers the waiter under the descriptor's
lock. Since 1536c013a1 (2026-10-30, v0.36.0) pd_kick wakes only a
registered waiter and keeps nothing (a kept readiness cost a later wait
a recv that found nothing). A kick between fill_plain's read of the word
and its registration therefore woke no one, and the wait went on with
the word it had read: no deadline, forever. The window is a few
instructions, so the OS preempting the owner's worker there (busy CPUs)
is what makes it show.

## Fix

poll.pd_kick_kept: wakes a registered waiter or, with none, keeps a
readiness for the next wait, which returns at once; the caller's loop
reads again (EAGAIN), reads the word (now 1), and ends the read as a
kick. h2_wake_rec uses it. netconn.set_deadline keeps pd_kick: its
reads re-read the deadline per wait too, so the same window exists
there, but a lost deadline change there delays a timeout rather than
hanging a call that has its own deadline.

Test: std/native/llrt/hclient_test.xo `a kick between the deadline's
read and the wait ends the wait` (the kick, then the wait, in that
order: TIMEOUT at the base, READY with the fix).

## Avoiding it

A wake that is a word store plus a kick must leave something the
waiter's lock-held check sees (a readiness, a flag read under the same
lock), or the waiter must read the word under that lock. Passing the
word's value into the wait by value, read before the lock, is the trap.
