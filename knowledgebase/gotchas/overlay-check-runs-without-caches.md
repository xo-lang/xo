# An overlay check ran with the caches off (contract fuzz check)

Status: Observed (2026-12-05, task #1567)

## Symptom

`xo test` of a module with a contract fuzz target (a function with an
`ensures`, decision 0250) paid a second whole check on every edit. In an
outside workspace (xo 0.58.0) the second check read "cache parse 34/303
reused" and took 314 ms, where the first read 34/38 and took 165 ms.
`XO_CACHE_STATS=1` printed "cache stdx no entry" on every run.

## Cause

`fuzz_check` (compiler/xo/fuzzsrc.xo) checks the program again with the
generated tests as an overlay (`check_program_ov` with a non-empty `ov`).
It made a new `Opts`-driven checker without the first check's parses, so
std's files were parsed from source again. The cache setup in
`check_program_ov` (main.xo, the module check cache and std's
declaration record) was also skipped for any overlay. The second checker
is the one the build goes on with, and the build writes std's record
from it, so std's record (stdx) was never used and never written for a
test.

## Fix

The overlay check takes the first check's `parse_cache`, and an `xo test`
overlay takes the same cache setup as a plain test check. The overlay
only adds generated files to the module under test, never to std, and a
test build skips no module. Guard: cmd/xo TestFuzzCheckReusesParses (a
workspace like the report's; counts the second check's parses and wants
both checks' "cache stdx record loaded").

## Avoid

A second pass that builds a new checker must say which of the first
pass's caches it carries; an `ov.is_empty()` gate on a cache block is
also a gate on every overlay caller.
