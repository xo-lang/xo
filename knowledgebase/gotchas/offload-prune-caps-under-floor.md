# The offload prune's cache caps do not hold while a job writes faster than the floor

Status: Observed (host 2, 2026-12-03, task #1223)

## Symptom

Host 2 had 11 GB free of 141 on /work. The prune reported "the last prune
freed nothing it could reach, skipped", yet ~/.cache/xo/build held 16 GB
(cap 1), backend 11 GB (cap 4), testbin 4.1 GB (cap 2) and /tmp 8.1 GB.

## Cause

Three separate things, found with a read-only walk of host 2 that used the
prune's own functions (notes/xo-lang-2/l1223-diag*.log):

- The caches were not stale: every build and testbin file, and all but
  100 MB of backend, was written (birth, mtime and atime alike) within the
  last 6 hours, 14 GB of build in the last hour, by the main-commit test run
  on the host. The 60 minute floor (and the "build entry changed within the
  floor" rule) keeps exactly those files, by design: removing them broke
  running builds before (gotchas/empty-dir-prune-removes-live-build-dir.md,
  #809). A cap is a limit on idle bytes, not on a running job's.
- /tmp: `tmp_dirs` matched `prog-*.o` but not clang's `prog-*.ll`
  temporaries (6.9 GB in 105 files, up to 92 hours old), and it removed
  `/tmp/Test*` trees with a plain `rm -rf`, which fails on a Go test's
  read-only module cache ("Permission denied"), leaving the tree.
- The dry skip (`.prune-dry`, gotchas/offload-prune-unreachable-target-walks-every-job.md)
  exited before `caps`, so while the stamp was renewed no cap ran at all.

## Fix

`tmp_dirs` matches `prog-*.ll` and makes a tree writable (`chmod -R u+w`)
before removing it; a dry skip still runs `caps`. Tests:
scripts/lead/offload-prune_test.sh cases 3 (prog .ll), 5b and 6b (3 FAIL
before the fix, 66 ok after). The floor stays: when a cache is over its cap
with everything in it under an hour old, look for the job writing it (a
tier run writes about 14 GB of build entries an hour), not at the prune.
