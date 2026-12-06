# Two publish prepares raced on xo-publish main

Status: Observed 2026-12-06 (task #1631)

## Symptom

The lead's mirror-sync-5d run (a scratch script calling publish.sh
prepare, then push --auto) ran 82 minutes of checks, and its push --auto
refused: "xo-publish main is not what was prepared; run prepare again".

## Cause

Two things at once. The new `mirrorsync 12h@06:00,18:00` xw schedule job
started at 20:58Z, the minute xw first loaded it, not at a slot: a job
with start times that had never started counted as overdue. Its prepare
rewrote xo-publish main while 5d's prepare was finishing. publish.sh had
no lock, and mirrorsync.sh's own lock (notes/mirror/lock) does not see a
run that calls publish.sh directly.

## Fix

publish.sh holds a lock, `DEST.lock` (XO_PUBLISH_LOCK), from a prepare to
the same run's push --auto (XO_PUBLISH_RUN); a second prepare or push
exits 75 with one "busy" line naming the holder, or waits
XO_PUBLISH_LOCK_WAIT_MIN minutes; a holder whose process is gone, or a kept
run lock older than XO_PUBLISH_LOCK_HOLD_MIN (60), is taken over.
mirrorsync.sh counts 75 as a pass that does nothing. xw's schedule starts
a new job with start times at its first slot (workstream sched_last).
Tests: xo-publish-tools publish_lock_test.sh, mirrorsync_test.sh's busy
case, workstream xw_test.xo sched_last cases.
