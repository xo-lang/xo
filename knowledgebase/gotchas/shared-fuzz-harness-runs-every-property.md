# A module's fuzz on the shared harness ran every property in it

Status: Observed and fixed 2026-12-09 (task #1893, reported by ds-1).

## Symptom

A std fuzz evidence run for url, time, multipart, json, mime and the
other modules whose harness is std/testing_test.xo failed on darwin after
about 80 minutes with `connect: can't assign requested address`; about
16,000 sockets sat in TIME_WAIT.

## Cause

`scripts/stdproven` ran `xo test --std-module=std/testing --fuzz` for the
module, which runs all 64 tests of std/testing_test.xo. Among them are
std/tls's hostile-hello properties: each 5000-case seed opened about
10,000 real loopback connections (`--real`), on every module's run.

## Fix

The fuzz run passes `--run=TEXT` for the shared harness: `std/M` for
module M (its properties are named "std/M ..."), `derive Xml` for
xmlcodec, none for testing itself (sharedRun in scripts/stdproven). A url
seed now runs 2 tests instead of 64. TestSharedHarnessRunsOnlyItsModule
checks that each such module's text picks at least one test and none that
opens connections (std/tls's own excepted). A new property in that file
for module M must keep "std/M" in its name to be fuzzed with M.
