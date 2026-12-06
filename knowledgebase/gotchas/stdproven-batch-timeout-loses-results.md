# A stdproven batch past OFF_MAX_MIN loses every result, finished ones too

Status: Observed (2026-11-14, Xo Lang 3); fixed 2026-12-06 (task #1596)

## Symptom

`stdproven-offload.sh WT NAME -- batch fuzz ... + stress ... + race ...`
on host 2 ended with `OFFLOAD-RC=124` and `offload.sh: the job ran past
OFF_MAX_MIN=180 minutes and was stopped`. Three fuzz steps had passed
(`stdproven batch: rc=0`), yet no evidence file reached the worktree.

## Cause

The batch copies its evidence back only when the whole job ends; a stop
at OFF_MAX_MIN (default 180) ends it first. One fuzz step can take 70
minutes (url), stress 30 and race about 20, so ten steps pass 180.

## Fix

Size each batch under the limit from those times, or set OFF_MAX_MIN
for it (the non-exclusive lane passes it through to offload.sh). To
recover finished steps of a stopped batch, fetch them from the host:
`OFFLOAD_ENV=offload-arm64b.env ~/xo-lead/agents/offload.sh --get
/work/sp<NAME>/std/evidence/MOD/KIND.md LOCAL` (the run directory is
named after the batch; check its commit and source lines against the
module's current hash before committing).

The run directory is not always there to fetch from: after round 2
(`l3-round2`, stopped at 180 minutes the same day) `/work/spl3-round2`
was gone from host 2, so its two passed uuid steps were lost and reran.
Treat `--get` as a chance, not a plan: keep each batch inside its limit.

Observed again 2026-11-14 (Xo Lang 2, `l2stress` on host 3): a five
module stress batch (each module about 65 minutes: the 30 minute arm64
run, the 30 minute LLVM run, the 5 minute --check=all run) stopped at
OFF_MAX_MIN=240 inside its fourth module; three passed modules were lost
and `/work/spl2stress` was already gone. Run stress one module a job.

## Fixed (2026-12-06, task #1596)

A batch now prints each run's evidence file as that run ends
(stdproven-remote.sh), and stdproven-offload.sh writes every complete
block it has received, on a normal end, an OFF_MAX_MIN stop, or a local
stop (TERM or INT: a TaskStop of the caller). Only the module under way
is lost. Seen again before the fix: `l2-1558b-sr2` on host 4, stopped at
the lead's request at 07:04Z with embed's stress and race passed, wrote
nothing. stdproven_offload_test.sh covers both sides (a stop mid-batch,
a remote batch printing a run's file before the next run starts).
