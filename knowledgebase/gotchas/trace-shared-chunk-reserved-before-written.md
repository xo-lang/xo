# The trace's shared chunk was read while a late event was being written

Status: Observed 2026-12-06 (task #1657)

## Symptom

The TSan tier's TestGoldenTasks/native_trace_raw failed now and then
(ctier 3b1a9457de: `child exit 66`, `events false`; on host 2 3 of 70
runs alone, 5 of 40 four at a time at load 16 to 19). The golden printed
only the child's exit code, so the report was lost; with the child's
stderr printed it reads: a data race, the main thread's x.trace.finish
reading 8 bytes a poll or defer_wake thread's x.tracerec.ev wrote.

## Cause

A thread outside the worker pool (the poller, a deferred wake's thread)
records into the shared chunk: tracerec.ev reserves the slot with an
atomic add on R_SHARED_USED and then writes the event's four words with
plain stores. finish read R_SHARED_USED and then the chunk in place,
so a slot reserved but not yet written was read (and written to the
file) while its writer stored into it: the faulting addresses were the
kind words of the last shared events. TSan's report exits the child 66
before its trace is complete, hence `events false`. A worker's own
chunk was safe: its C_USED is stored with release after the event.

## Fix

ev stores the shared event's kind word last, with release (a kind is
never 0 and the chunk's pages start zeroed); finish copies the shared
chunk's events out through an acquire load of each kind word
(shared_events), waits a bounded while for a slot still unpublished, and
counts one that stays unpublished as lost. The golden prints the
child's stderr when the child fails.

## Avoid

A slot reserved by an atomic counter is not a published value: publish
each record (a flag or a word stored last with release) before a reader
that walks up to the counter reads it. A golden that runs a child
should print the child's stderr when the child fails.
