# A native test binary runs one test, the one XO_TEST names

Status: Observed 2026-11-30 (task #1064, found by #1056).

## Symptom

The 8 internal/selfhost TestSelfhost*XoTests failed with "no test with
this index" in every tier from 192ebf01a2 (2026-11-24) to 2026-11-30, on
the Mac and the Linux hosts alike, while `xo test` of the same
directories passed.

## Cause

runXoTests built the component's test binary and ran it itself. That
worked while ModeTest built a Go test binary, which ran every test. Since
the Go backend's removal (decision 0746 stage 4) the binary is native:
`xo test` starts it once per test (or batch) with XO_TEST=INDEX, and a
run without XO_TEST matches no test.

## Fix

runXoTests runs `xo test --count=1 .` in the component's directory and
checks its "ok: N passed, 0 failed," line. A Go test that needs Xo tests
run goes through `xo test`, never the test binary.
