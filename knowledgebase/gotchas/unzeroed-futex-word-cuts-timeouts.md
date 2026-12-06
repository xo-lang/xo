# A futex word from raw.bytes_buf cut xo debug's timeout to 0.3 s

Observed and fixed 2026-12-06 (task #1608).

Symptom: TestDebugAssignedVarNotStale failed once in a gate on host 3
and 6 of 20 times there beside one busy loop per core (0 of 20 alone):
`xo debug --timeout=20s` printed "no stop within 20000 ms (--timeout):
the program was ended" from a test that ran 0.27 to 0.41 s.

Cause: the Linux and FreeBSD debugger waits (std/native/llrt dbglinux.xo
and dbgfreebsd.xo, wait and reap) polled with WNOHANG and napped 10 ms
between polls on a futex word, counting each nap as 10 ms. The word came
from `raw.bytes_buf(8)`, which does not zero its bytes; a word left
nonzero (a freed wait status) made every futex wait return at once
(EAGAIN: the word is not the expected 0), so the 2,000 "naps" of a 20 s
timeout passed in about 0.3 s. Alone the program reached its breakpoint
within that; starved by load it did not.

Fix: the word zeroed after bytes_buf, and every debugger wait's deadline
taken from the monotonic clock (sysio.mono_ns), so a nap cut short by a
signal or a nonzero word cannot shorten it. Test: cmd/xo
TestDebugWaitsItsTimeout, a program that sleeps 1.5 s before its
breakpoint.

Avoid: never use a `raw.bytes_buf` word as a futex word or as a
counter's start without writing it first; count timeouts by a clock,
never by loop iterations of a wait that can return early.
