# A Go test that runs `xo test --std-module` under load needs `--timeout`

Status: Observed 2026-12-05 (task #1466)

## Symptom

`TestFrontCacheAcrossPrograms` (internal/arm64) fails while its three
subtests order0, order1 and order2 pass. The parent's only output is
`fcache_test.go:796: first pass: std:brotli: exit status 1`, then the std
test's own line: `the test did not finish within 1m0s of real time`. It
failed this way in ctier at 238af20bb2 on host 3 (2026-12-04) and twice
in the three weeks before.

## Cause

`xo test` stops a test after 60 s of real time by default. The test's
first pass runs 8 builds at once, std modules' tests among them, next to
the rest of the arm64 package. On a loaded host, slow std tests such as
brotli's quality 0 to 11 sweep and png's TestWriteRGBA pass 60 s there,
though they take seconds on an idle host.

## Fix

A Go test that runs `xo test` as one of many concurrent jobs passes
`--timeout=10m`. That is long enough under load and still ends a real
hang. TestFrontCacheAcrossPrograms does this since task #1466.

The gate's stdwasm step had the same 60 s limit under Node, several
times slower than native: std/brotli's quality and window sweep took 3+
minutes and failed stdwasm on host 3 (2026-12-05, task #1517). gate.sh's
stdwasm_one now passes `--timeout=10m` (test:
scripts/lead/gate_stdwasm_timeout_test.sh).
