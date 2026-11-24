# A gate.sh selftest runs the branch's path steps for real

Status: Observed (2026-11-21 gate_failfast_test.sh, 2026-11-24 gate_output_test.sh)

## Symptom

`TestLeadShell/gate_output` (or `gate_failfast`) passes on main in under
30 s but runs until `go test`'s timeout on a branch. The goroutine dump
only shows the test waiting on a child; `bash -x scripts/gate.sh ...
selftest-tmp` shows `full chkcache ./internal/arm64 ...` (or warmseq,
stdstore, stdmods) running.

## Cause

gate.sh's `after_steps` add checks by path: the diff from
`git merge-base HEAD origin/main` (or `XO_GATE_BASE`) to HEAD plus the
worktree's changes. A selftest's `XO_GATE_SELFTEST=1` only allows the
`selftest-*` steps; it does not stop the path steps, so on a branch
changing compiler/check, compiler/ssa, compiler/xo or std/native each
selftest case runs those internal/arm64 suites for real.

## Fix

A script that runs gate.sh as a selftest passes `XO_GATE_BASE=HEAD`, so
the branch diff is empty (both lead shell tests do since task #838,
2026-11-24). An uncommitted edit under those paths still adds the steps,
so run the selftests on a clean tree.
