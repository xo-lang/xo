# A refused stdproven lease left the old evidence, which read as a pass

Status: Observed (2026-12-08, task #1558).

## Symptom

A batch script for std evidence (race and stress on host 3, fuzz on host
2) printed, for each module, its exit status and the evidence file's
`result:` line:

    timego race+stress rc=5 race: result: pass stress: result: pass

The race and stress runs never happened. Both evidence files were the
ones already committed, from older commits (10b428ec2 and 224654253),
and the module still showed as stale evidence.

## Cause

heavyd allows each agent at most 2 leases on a lane's hosts. With two
already queued or running (another batch and a gate), stdproven-offload.sh
was refused at once:

    heavyd lease: this session already has 2 env:offload-arm64c.env leases queued or running (the cap is 2 per agent); queue it when one ends

The refusal is an exit status of 5, not a queued job, and it writes
nothing under `std/evidence/`. The script's summary read the files that
were already there, so a run that never started looked like a pass.

## Fix

- Print the evidence file's `commit:` line beside its `result:` line,
  and check that the commit is the worktree's HEAD before counting a
  pass (~/xo-lead/scratch/l2-1558-timego-rs.sh does).
- Treat any exit status other than 0 as "not run" until the log says
  otherwise; rc 5 is a refused lease.
- Count your leases before starting a batch (`heavy.sh --status`, the
  lines naming your worktrees): gates count toward the same cap.
