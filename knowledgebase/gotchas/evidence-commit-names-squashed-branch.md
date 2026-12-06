# Evidence `commit:` named a branch commit the push squashed away

Status: Observed 2026-12-06 (task #1620)

## Symptom

`stdcov -release` called evidence stale ("own code changed since
b988a6822") on a clone that lacked the commit, and on 2026-12-06 276 of 683
evidence files named a commit main never held (grpc's interop:
b988a6822). Five named commits no clone had, even the Mac's.

## Cause

stdproven wrote `commit:` as the HEAD it ran at, a branch commit. The push
squashes and rebases the branch, so main gets a different commit; only
clones that once held the branch object (worktrees on the Mac) could diff
from it. stdcov's changedSince treated a failed `git diff` as a change.

## Fix

- stdproven records the main commit whose files equal HEAD's on the
  module's whole closure and evidence programs (usually the merge base
  of an evidence-only branch); HEAD only when none does.
- `go run ./scripts/stdproven landed [-n] [FILE...]` rewrites a branch
  commit to the main commit equal to it on the module's closure (the
  backfill of 2026-12-06: 255 rewritten, 21 left, the stdcov -release
  rows unchanged). Run it after pushing evidence that names a branch
  commit.
- stdcov reports a commit the clone lacks as `ERROR commit X is not in this
  clone`, not as a code change.

Matching only the files the branch changed is unsound: a runtime file
main changed before the branch landed would be hidden.
