# A new line on standard error breaks tests that compare the whole text, in suites a push's gate does not run

Status: Observed 2026-11-24 (task #738's follow-up, found by task #713's gate)

## Symptom

internal/arm64's TestTraceback, TestTracebackContract, TestTracebackInlined,
TestTracebackNoSymbols, TestTracebackSeparate, TestTracebackLocalsTypes and
TestCrashFileFault failed on main for a day: each got one more line,
`crash bundle: PATH`, after the traceback it compares.

## Cause

38e69ee63c (native crash bundles, stage 1) made every native program that
ends in a fault write a bundle and name it on standard error. Its gate was
selfbuild, seedbuild and its own tests (the Std Proven push rule); the
arm64 suite, where the tests that compare a fault's whole standard error
live, runs on main every 12 hours and in a gate only for a changed
default. The same programs also filled the user's cache with bundles (100
are kept).

## Fix and how to avoid it

The tests drop the line (`noBundle`, internal/arm64/arm64_test.go), and
the package's TestMain points `XO_CRASH_DIR` at its own directory. Before
a push that adds or changes a line every faulting (or every) program
prints, grep the Go tests for comparisons of whole standard error
(`errb.String() != want`, `HasSuffix(errb.String()`) and run those tests:
`git grep -n -E 'Stderr = &|errb\.String\(\)' -- 'internal/*/*_test.go'`.

Follow-up 2026-11-30 (#1056): the first fix missed TestStdDebugMap and TestStdHalfTools, which compare two tracebacks and skip under -short and off darwin/arm64, so only the full arm64 tier on the Mac ran them. Grep every test that compares stderr (`grep -rn "traceback:" internal/*/*_test.go`), not only the ones the gate ran.
Also cmd/xo TestReleaseTracebackDebugInfo (2026-11-30, #1056), which ran its program with no XO_CRASH_DIR: the bundle went to the user cache and its line into the compared stderr; it now sets XO_CRASH_DIR=off.

Check since 2026-11-30 (#1066): a change to std/native/llrt/crashbundle.xo
or fault.xo, or a stderr or traceback line added in the other llrt
writers, makes pushq --needs ask for the gate step `tracebacks`
(scripts/lead/gate-needs.txt, gate.sh prove_tracebacks), which runs these
tests. A new test that compares a fault's whole stderr goes into
prove_tracebacks' -run pattern.
