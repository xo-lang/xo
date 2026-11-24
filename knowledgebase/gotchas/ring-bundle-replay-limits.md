# A --ring crash bundle replays only when it holds every effect

Status: Observed 2026-11-24 (task #844)

## Symptom

A server built with `xo build --ring` and run with `XO_RING=N` crashes
in main; `xo replay` of its bundle stops at once with "effects 6 to 8
of this run are in the ring of another connection". Before the refusal
was added, the replay diverged at the first missing effect ("the program
calls clock.mono() ... the trace recorded net.dial(...)"), which read
like a recorder bug.

A second trap found in the same work: `fxrec.clock_now`, `mono_ns` and
`rand_bytes` call `add` behind `recording()`, which is det only, so a
ring binary kept none of clock.now, clock.mono and rand.bytes until they
moved to `keeping()`.

## Cause

Effect numbers are global, but each accepted connection's effects go to
that connection's ring (fxring.xo, hserve.xo hc_ring); a bundle carries
main's ring and the failing task's. The replay is a deterministic build
that runs every task, so it needs every effect, including other
connections'. A ring smaller than the run drops the first effects the
same way.

## Fix

fxtrace.read refuses, with status 3, a ring trace whose numbers skip or
whose header says `dropped`. A ring bundle is a readable record of the
last effects; to replay any run, record it whole (`xo run --record`).
Every site that adds an effect asks `keeping()`, not `recording()`; a
new site inside fxrec.xo itself is not found by the std/native scan of
`fxrec.recording()` calls, so check fxrec.xo by hand.
