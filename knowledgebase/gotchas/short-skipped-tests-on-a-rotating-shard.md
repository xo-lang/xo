# A test skipped under -short ran only in a rotating tier shard

Status: Observed (2026-12-07, task #1697).

## Symptom

TestCABIDiff/arm64 failed on main from 4f23f2021d (2026-12-06 22:30) and
no main check raised an alert: the 0.59.1 release verify found it (#1683).
In the same days cmd/xo's TestDebugConstStr failed on Windows LLVM from
e7f30a7a4d (2026-12-05) and only the release verify saw it (#1682).

## Cause

- TestCABIDiff skipped itself under `-short` ("builds three programs",
  about 8 s). mainsmall and mainwatch run `-short`, so they never ran it,
  and neither does any push gate.
- In ctier it lived in internal/llvm's shard 0 (the package's tests that
  are not goldens), and since #716 a ctier run took one llvm shard,
  `runs.tsv` rows mod 5. ctier.sh's comment counted on 12 runs a day and
  on the 8-hour tier keeping the full set, but ctier runs twice a day
  since 2026-11-22 and the full tier is paused (#294): shard 0 ran about
  every 2.5 days. 116 internal/llvm tests skip under `-short`; 109 of
  them (all but the TestGolden* suites) were in that position.
- cmd/xo's TestDebug on windows/amd64 (win-debug.sh, #683) ran only in
  the 8-hour tier, so nothing ran it after the tier paused.

## Fix

- ctier runs llvm shard 0 on every run and rotates the golden shards 1
  to 4 (`run mod 4 + 1`); ctier_split_test.sh checks it.
- TestCABIDiff no longer skips under `-short`.
- xw schedule job windebugsched (scripts/lead/windebugsched.sh, every 12
  hours) runs cmd/xo TestDebug* at origin/main on the Windows box and
  traps with the good and bad revs.
- When a tier is paused or slowed, list what only that tier ran
  (`-short` skips, Windows and darwin jobs) and give each a schedule job
  or a cheaper home; the per-test times of the 109 are in the task's
  note for moving the cheap ones out of `-short`.

Follow-up (task #1706, 2026-12-08): the 31 internal/llvm tests that passed in under 5 s on host 2 (~/xo-lead/notes/xo-lang-1/t1697-short-skipped-times.md, run at f3fd0ec378) no longer skip under -short, so mainsmall and mainwatch run them every 12 hours; on the Mac they add 140 s to the -short run (27 pass, the 4 TestRuntimeHeapIdle* tests skip off Linux). The slower ones still run only in ctier shard 0.
