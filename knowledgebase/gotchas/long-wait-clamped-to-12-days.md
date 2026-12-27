# A wait over 18.3 minutes became one of 12.4 days

Status: Observed (2026-12-27, the module host at v0.66.6; wrong since v0.12.0)

## Symptom

`xo mod sumdb serve --refresh=30m` on a quiet host made 2 passes in 5 hours
40 minutes, each pass under 6 minutes. One pass due at 10:26:28 UTC began at
10:30:53, one second after a health check reached the server. Watching it
hid the bug: a request every 30 seconds woke the loop on time.

## Cause

poll.xo's loops turn the next timer's distance (ns) into the milliseconds
epoll_wait, poll and the completion port take, at most 2^30 ms (12.4 days).
The check compared the ns with 2^40 (18.3 minutes) instead of 2^30 ms in ns,
so a longer wait became 2^30 ms and only another event ended it. kqueue
takes a timespec, so macOS and FreeBSD were right. `/proc/PID/task/*/syscall`
showed it at once: epoll_pwait with a timeout of 0x40000000.

## Fix

One function, `wait_ms`, for the four places, with its limit in the unit it
compares; poll_test.xo checks both sides of 18.3 minutes, a day and the limit.

Rule: a limit on a converted value is written in the unit it is compared in.
To check a long timer, read the wait the kernel was given instead of polling
the program, which wakes it.
