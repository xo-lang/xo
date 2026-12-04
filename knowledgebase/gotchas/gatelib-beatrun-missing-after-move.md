# corpuscheck reports drift in 0 s after gatelib.sh moved

Status: Observed (xo-lang-2, 2026-12-03, the 0.59 readiness tier at
48083a33ff, task #1262)

## Symptom

`scripts/gate.sh WT corpuscheck` ends in about a second with
`corpuscheck: FAIL: a corpus differs from its generator (...)` and an
empty corpuscheck.txt, on the Mac and on the offload hosts alike, while
`go run ./scripts/stdcorpus -check` in the same tree exits 0.

## Cause

17e1e4d07c (#1238) moved gatelib.sh to scripts/gatelib/ and left a link in
scripts/lead/, but beatrun.sh stayed in scripts/lead/. gate_corpus_run runs
beatrun.sh from beside the gatelib.sh it was sourced from: through the old
link that is scripts/lead/beatrun.sh (found), from gate.sh's new path it is
scripts/gatelib/beatrun.sh (missing, rc 127). The tests sourced the link,
so they passed.

## Fix

beatrun.sh lives in scripts/gatelib/ with a link in scripts/lead/
(install.sh's cp follows it), gate_corpus_run writes "beatrun.sh is
missing" to the log instead of reporting drift, and gatesteps_test.sh
sources gatelib.sh from scripts/gatelib/ as gate.sh does. A helper a moved
script runs from beside itself moves with it.
