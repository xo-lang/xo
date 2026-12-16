# A wait on one pipe of a process starves the others

Symptom: `Cmd.output()` on a child that writes steadily to stdout while
stderr stays open and quiet took 180 ms for 1.2 MB (about 6.7 MB/s), or
about 10 ms per 64 KB refill, where the child itself finished in 16 ms.
Observed: 2026-12-16, task #2378 (git ls-files -z --cached); fixed in
the same task.

Cause: `collect` in std/native/llrt/proc.xo waited with
`poll.pd_wait(pds[first], false, deadline)` on the first open pipe only
(stderr), with a 10 ms step while another pipe was open. A chunk that
arrived on stdout was not seen until the step expired, so a busy stdout
paid up to 10 ms per refill.

Fix: `poll.pd_wait_any_read(pds, deadline)` puts the task's single park
in every descriptor record's read slot and returns the first ready one;
collect passes every open pipe and every watched process exit, and
records the exit that the wait consumed (the poller hands that readiness
to the wait, not to a later `pd_wait`).

Test: std/proctree_test.xo "Cmd.output reads a large stdout promptly
while stderr stays quiet" (a python3 child writes 40 chunks with 2 ms
pauses; before about 430 ms, after about 130 ms, budget 200 ms);
bench/perf/procoutput has the Go twin of the same child.
