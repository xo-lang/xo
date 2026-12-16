# A test helper's stopGroup waited its full 10 s on every server

Status: Observed 2026-12-16, fixed (task #2319).

**Symptom**: every cmd/xo test that started `xo mod proxy serve` or
`xo mod sumdb serve` through `startHTTPServe` (TestChecksumLog, its Ops,
Refresh, FillRetry, RefreshBackoff, CopyStall, LookupWait, Warm, and
TestProxyFill) took 10 s longer per server, in a release verify 22 to 43 s
each. TestGitStalledRemote (181 s, three git commands at
`http.lowSpeedTime=60`) and the queue behind them made the package slow.

**Cause**: `stopGroup` (cmd/xo/stopgroup_unix_test.go) sent SIGKILL to the
test server's process group and then polled `kill(-g, 0)` until ESRCH. The
leader was not reaped yet (`cmd.Wait` ran after stopGroup), and a zombie
stays a member of its process group, so `kill(-g, 0)` answered 0 until the
10 s timeout on every call.

**Fix**: `stopGroup` takes the `*exec.Cmd`, kills the group, reaps the
leader with `cmd.Wait()` before polling, and then polls for any remaining
members still dying (the git children it was written for). The other waits:
`XO_GIT_LOW_SPEED_TIME` (seconds, default 60) is the test knob for git's
`http.lowSpeedTime` (TestGitStalledRemote sets 1: 6 s instead of 182 s),
and `XO_SUMDB_REFRESH_MIN` (a duration, default 1s) lowers `xo mod sumdb
serve --refresh`'s minimum so TestChecksumLogRefreshBackoff, Refresh and
FillRetry check the refresh loop and its 2^n tick backoff in 10 ms ticks
(about 6 s each). Documented in knowledgebase/infrastructure/toolchain.md;
no user default changes.
