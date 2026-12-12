# The fuzz corpus folders are tracked: never delete them to clear a replay

Status: Observed (2026-12-11, task #2017)

## Symptom

After clearing a failing run's saved case with `rm -rf testdata/fuzz` (and
`std/testdata/fuzz`), `git status` showed tracked corpus files deleted:
hpack, protobuf, log and metrics replays other properties rely on.

## Cause

`testdata/fuzz/PROPERTY/HASH` (at the repository root and under std/) holds
both the cases a failing run just saved and the committed corpus, which
plain `xo test` replays on every run. Deleting the folder deletes both.

## Fix

Remove only the file the run named ("saved to testdata/fuzz/NAME/HASH"),
or one property's folder (`rm -rf std/testdata/fuzz/a_drawn_postgres*`).
Restore a slip with `git checkout -- testdata/fuzz std/testdata/fuzz`.
