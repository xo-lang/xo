# A built program run by `xo test --real` inherited XO_TEST and lost its signal handlers

Status: Observed 2026-12-16, fixed (task #2338).

**Symptom**: a built Xo program spawned by a test under `xo test --real`
(Crosswalk's pty hosts) dropped its `os.proc.notify([Signal.Interrupt,
Signal.Terminate])` subscription and ended on SIGTERM with the default
action (exit 143, nothing logged). The same binary from a clean environment
exited 0 on SIGTERM; `XO_TEST=4` alone reproduced it, `XO_TEST_REAL` alone
did not.

**Cause**: `entry.start` (std/native/llrt/entry.xo) read the environment
variable `XO_TEST` to tell a test binary from a program, to choose between
the test world's signals (`ignore_sigpipe`, `test_quit`) and `signals()`
(SIGINT/SIGTERM handlers for `Proc.notify`). `xo test` exports XO_TEST,
XO_TEST_REAL and XO_TEST_SEED to the test binary, and every child it
spawns inherited them, so a built child ran the test path. `dump.xo` read
XO_TEST the same way for its root name, and `poolsetup.xo` read
XO_TEST_SEED for the deterministic scheduler's seed.

**Fix**: `concflag.test_binary()` (std/native/llrt/concflag.xo), folded by
the SSA builder to `Builder.tests`, true only in a test binary
(compiler/ssa/expr.xo target_test). entry.xo, dump.xo and poolsetup.xo
use it instead of the environment; a built program ignores the test
variables. Test: cmd/xo TestRealChildIgnoresXoTest.
