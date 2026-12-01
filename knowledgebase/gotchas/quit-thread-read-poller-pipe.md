# A late SIGQUIT thread read the poller's self pipe and ate its wakes

Status: Observed (2026-12-01, task #917, std/native/llrt poll.xo)

Symptom: std/grpc `--real` tests hung under gate load, about 1 run in 40
on host 2 with XO_NETPOLL=0 ("a recv cancelled while it waits leaves the
stream's wake disarmed"). `xo debug` showed main blocked in a 5 ms
`clock.sleep` with its timer pending in the poller's heap, while the poller
sat in `epoll_pwait` with no deadline (timeout -1 in /proc's syscall line).
One more thread was always running (state R), with no task on it.

Cause: a test binary starts a thread for SIGQUIT dumps (quit_start, task
#363) on a pipe kept in the event record's EV_PIPE_R slot. The thread read
that slot when it first ran, not when it was started. Under load it could
first run after ev_init had put the event loop's self pipe (non-blocking)
in the same slot, so it spun on EAGAIN and read the bytes that wake the
poller when a new timer becomes the heap's first. With its wake eaten, the
poller kept waiting with no deadline, and the sleep never ended.

Fix: quit_spawn hands the thread its own record with the read end it was
given, and quit_loop returns on a read error instead of looping. Test:
std/native/llrt/poll_test.xo starts the event loop first, then the thread,
and checks the descriptor it reads (failed with the old read of
EV_PIPE_R).

Lesson: a thread argument is the only value a new thread can trust to be
what its starter meant; a shared slot read by the thread later can hold
something else by then. A background read loop never spins on an error.
