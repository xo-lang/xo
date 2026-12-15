# A gate's XO_GATE_* settings reach the shell tests it runs

Status: Observed (task #2268, 2026-12-15)

## Symptom

TestPushqFastSkip (internal/repotest) failed in every linux/arm64 step of
the continuous tier (ctier) from 76154aaa3a on, with one case wrong:
"gate repo_skip: a std module change skips as pushq does" got an empty
skip list (every test runs). It passed on the Mac and on host 2. The
automatic bisect replayed it on host 2: 0 of 3 failed at 76154aaa3a and 0
of 3 at its parent, so it reported a load flake, and the lead read it as
linux-only.

## Cause

ctier's gates export `XO_GATE_REPO_ALL=1` (and other `XO_GATE_*`
settings) since 564df9ec25 (task #2199), so the main tier skips no repo
test. go test passes the environment to the test binary, the test runs
`scripts/lead/pushq_fast_skip_test.sh`, and that script calls gate.sh's
`repo_skip`, which reads `XO_GATE_REPO_ALL` and returned "run all". The
cause was the environment, not the OS or the load: the commit before had
no ctier run with that setting. The bisect and the hand reruns ran
without the failing run's environment, so the failure could not
reproduce there, and a test that fails nowhere it is replayed looks like
a flake.

## Fix

- A shell test that sources or calls gate or pushq functions unsets the
  settings those functions read before its cases (pushq_fast_skip_test.sh:
  `unset XO_GATE_REPO_ALL XO_GATE_BASE`). Its Go driver runs it with the
  main tier's values set (TestPushqFastSkip sets `XO_GATE_REPO_ALL=1
  XO_GATE_BASE=HEAD`), so a leak fails on every host, not only in ctier.
- ctier passes its gate settings to the bisect (`MB_GATE_ENV=$genv`), and
  mainbisect-remote.sh exports their `XO_GATE_*` words (all but
  `XO_GATE_GOLDEN_PASS_*`) for every run, printing
  `MAINBISECT-GATE-ENV ...` in the bisect log.
- To reproduce a tier failure by hand, run with the step's settings:
  ctier.sh's `genv` line (and the shard variable of the step).
