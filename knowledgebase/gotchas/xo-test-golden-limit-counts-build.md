# xo test goldens stopped at the program limit inside their own build

Status: Observed (2026-12-03), fixed (2026-12-03, task #1221).

Symptom: the lead's hourly check at 739e0d90b4 (2026-12-03 12:28pm)
failed TestGoldenXoTest in internal/llvm. Four LLVM goldens failed:
test_websocket_features, test_websocket_fakenet, test_fakes and
test_fakenet_tls. Each reported "xo test still running after 2m0s,
stopped" at 120.1 s with empty stdout and stderr. The failure did not
come back in 14 runs of the same tree on host 2: per golden, the full
test, cold and warm caches, and the hourly's own go test line with
XO_INLINE_STRICT=1. In a cold run on an idle host 2 these goldens took
at most 42 s.

Cause: xoTestGolden ran the whole `xo test` command through
testtmp.RunTimed, whose limit (ProgTimeout, 2 minutes) is meant for a
program's run. `xo test` builds the test binary first, so a cold LLVM
build counted against that limit. The red run was rerouted to host 3, a
container on the Mac. At its start the Mac was at load 17 with 39% of
memory free, and a tier job held host 4 on the same machine. The four
goldens ran in go test's parallel -short pass beside internal/arm64
(640 s) and cmd/xo, and their builds ran past 2 minutes. A hung test is
still caught inside: native `xo test` stops each test process at its
--timeout (60 s by default).

Fix: testtmp.BuildRunTimeout gives a command that builds and then runs
its program the program limit plus a build allowance: 6 minutes by
default, set by XO_TEST_BUILD_ALLOWANCE. testtmp.RunTimedFor takes that
limit, and TestGoldenXoTest uses it. TestBuildRunTimeout checks the
limit and that RunTimedFor stops a command at the limit it is given.
Running a build under a time limit meant for the program is the same
trap as harness-timeout-includes-xo-build.md.
