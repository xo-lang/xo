# stdcov -since missed test-only corpora

Status: Observed 2026-11-23 (task #788)

## Symptom

pushq's stdcov step on a std/safetensors change reported every public
declaration of safetensors and region as having "no resolved call from a
corpus or golden", although internal/stdtest/testdata/corpus/safetensors
calls most of them.

## Cause

The edited-module check (`go run ./scripts/stdcoverage -since=BASE`)
sweeps only the program directories that reach an edited module, found
with `xo build --list-inputs`. That listing leaves out `_test.xo` files,
so a corpus made only of tests (most std corpora) never matched and was
never swept.

## Fix

`ProgramsReaching` (internal/stdcoverage/edited.go) also counts a
directory whose `_test.xo` files have a `use std/M` line for an edited
module M (test TestProgramsReachingTestOnly). A module a test reaches only
through another module is still found by the full sweep in the tier, not
by `-since`.
