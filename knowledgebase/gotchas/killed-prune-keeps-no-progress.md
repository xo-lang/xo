# The back-end cache grew to 540 GB under a 16 GiB cap

Status: Observed (2026-12-27)

## Symptom

The linux/amd64 host's disk (1 TB) filled overnight while random program
sweeps built 126,000 programs. `<user cache>/xo/backend/stdhalf` held
454 GB in 42,000 files. `prune-log` had `start` lines 10 minutes apart
with no `slice` line after them, `prune-cursor` named the same shard for
two hours, and `prune-sizes` said 16 GB for stdhalf.

## Cause

Three things together (compiler/prune, run_sliced):

- A sliced run stored its cursor and the sizes it measured when it ended,
  after its removals. On a cold disk one walked 23 to 50 of 5,100 shards
  in its minute, then removed for minutes. A run that was killed there
  (a prune does not outlive the job that started it on an offload host)
  left the next one to start at the same shard.
- Its lock then held the next run off for LOCK_STALE, 10 minutes.
- The cap applies to the sum of the ledger's sizes. stdhalf is one shard
  among 5,100 (its files lie at its top level), so its size was as old as
  the last rotation, and its bytes were not known to be over the cap.

A linux or windows link stores about 11 MB of std's half for the
program's next link, so programs built once are the worst case.

## Fix

A sliced run stores the cursor and the sizes after its walk, before any
removal (walk_slice). Every run walks the top level directories that hold
files of their own before its slice. A run at work marks its lock every
10 s, and a lock not marked for 2 minutes (LOCK_DEAD) is dead.
scripts/progen-props.sh gives a run of over 500 programs a back-end cache
of its own, capped, which goes with it (XO_PROPS_SHARED_CACHE=1: the
shared one).

To check a host: `tail prune-log` in the cache. A `start` with no `slice`
line is a run that was killed.
