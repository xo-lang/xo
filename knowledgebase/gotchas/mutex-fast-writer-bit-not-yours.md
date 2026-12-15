# A lock word's writer bit may be a fast holder's, not yours

Status: Observed 2026-12-14 (task #2258)

Symptom: the stress golden mutex_fast_mix (8 tasks writing a pair under
`Mutex.with`, readers and `try_with` beside them) segfaulted at a field
read inside `with` in 2 to 4 runs of 40, writers alone too; main's xo ran
it 20 of 20, and with the new fast acquire disabled the same build ran it
40 of 40.

Cause: Mutex's uncontended writer path (std/native/llrt/mutex.xo) takes m
with one compare and swap of the readers word from 0 to
`R_WRITER | R_FAST`, never touching m's fields lock. A writer on the locked
path set R_WRITER, then, to catch a fast release that cleared the word in
between, looped while the bit was clear. A fast release followed by a new
fast acquire set the bit again: the locked writer read the new holder's
R_WRITER as its own, and both held m.

Fix: claim the bit in one atomic step that also sees who set it
(`writer_claim`: compare and swap R_WRITER in only while R_FAST is clear,
else set R_PEND so the fast release wakes the waiters); a locked-path
reader takes its share the same way (`locked_share`), and `sync_writer`
runs after `wake` so readers it grants are counted before the bit drops.
Tests: std/native/llrt/mutex_test.xo and the golden mutex_fast_mix.

Rule: when two paths share a flag bit, a test of the bit says only that
someone holds it; take it with a compare and swap whose expected value
rules out the other path's marker.
