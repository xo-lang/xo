# A benchmark that never rests hides what a thread start and a sleeping caller cost

Status: Observed (2026-11-26, task #982)

**Symptom.** Three forms of `read_ranges` (helpers joined by a sleeping
caller, the caller reading with its helpers, the batch on the dispatch
queue) measured level on a bench of xo-ai's batch shapes: 2,535, 2,557
and 2,581 ms for 3,000 batches of 5 ranges. In xo-ai's model runs the
first was 12 to 19% slower in reads than the second and raised the GPU's
own time a run by a quarter.

**Cause.** The bench issued its batches back to back, so every core it
used stayed awake and the threads it started found warm cores. A model
run does a batch of under a millisecond, then waits on the GPU: the next
batch starts from rest, a new thread's first instruction is tens of
microseconds away, and a caller asleep in a join is one more wake before
the GPU's next commit. The cost is latency after idleness, which a
throughput loop does not have.

**Fix.** The winning form was chosen by xo-ai's paired rows in a quiet
window, not by the bench. A bench meant to stand for a call made between
other waits has to leave the same gaps (sleep or do the other work
between calls) or it measures a different thing; and when two forms
differ in who sleeps and who starts, the user's own workload is the
judge.
