# Plain `xo test` does not ask a property's Go reference

Status: Observed 2026-12-11 (task #2017, batch 13, std/sql seeds 202 to 207).

## Symptom

A fuzz seed that failed on an offload host ("the reference answered X, Xo
answered Y") passes when rerun locally with `xo test --std-module=M
--seed=N`. The fix looks done, and the next host run fails the same seed.

## Cause

A property that compares with Go through `testing.reference` consults the
reference only under `xo test --fuzz --ref`. Plain `xo test` replays the
corpus and checks the stored `want` answers; with no stored answer for a
drawn case it checks nothing against Go. A local "it passes" without
`--fuzz --ref` says nothing about the reference comparison.

A failing `--fuzz --ref` run also saves the case under the repository
root's `testdata/fuzz/NAME/` with the answers of that run. An old saved
file keeps an old answer: delete stale ones before checking a fix.

## Fix

Check a reference property with the same flags the evidence run uses:
`xo test --std-module=M --fuzz --ref --real --cases=N --seed=S`
(scripts/stdproven main.go fuzzRun.run). Remove `testdata/fuzz/` files a
failing run saved once the fix is in.
