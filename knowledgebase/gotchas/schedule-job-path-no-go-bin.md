# A schedule job's PATH has no ~/go/bin

Status: Observed (2026-12-06 and 2026-12-07, task #1663)

## Symptom

Three mirrorsync runs in a row (runs.tsv rc 1) ended with
`publish.sh: line 243: gitleaks: command not found` and
`FAILED: gitleaks`. Each one failed only after the leftovers scan, which
took 9,855 s in one of them, so every run cost hours and pushed nothing.

## Cause

gitleaks is installed with `go install` in `~/go/bin`. An interactive
shell has that directory on PATH; an xw schedule job (launchd) does not.
publish.sh only looked for the tool when it reached the gitleaks step.

## Fix

publish.sh now looks for gitleaks on PATH, then in `$GOBIN`,
`$(go env GOPATH)/bin` and `$HOME/go/bin`, at the start of prepare, and
stops there with an install hint when it finds none. A script that a
schedule job runs should look up its tools first, before any long step,
and name every directory it falls back to.
