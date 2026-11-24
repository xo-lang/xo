# stdcov -release on an offload host counts without the evidence commits

Status: Observed 2026-11-24 (xw-1, task #840).

## Symptom

`go run ./scripts/stdcov -release` run on host 2, in a worktree of a
commit sent up as a thin bundle (fetched into /work/priv), printed its
per-module reason lists as "(0 lines)" where the same commit on the Mac
listed the changed files and api-diff results. The short count it gave
did not match the Mac's (87 short at the #840 commit).

## Cause

stdcov -release compares each evidence file's `commit:` with HEAD
(`xo api-diff std/M COMMIT HEAD` and a git diff of the module's files).
A thin bundle carries only the commits after a base the host already
has, and the host repo does not have every older commit that an evidence
file names, so those comparisons have nothing to diff against and report
no lines instead of failing.

## Fix

Run stdcov -release where the full history is: the Mac's worktree
(`HEAVY_CLASS=bulk HEAVY_DARWIN=1` for a long run, or gate class when it
fits in about 2 minutes). On a host, check first that every evidence
commit is present (`git cat-file -e COMMIT^{commit}` for each `commit:`
in std/evidence) and fetch a full bundle if any is missing. Treat a
"(0 lines)" reason list from a host as a missing commit, not as a clean
module.
