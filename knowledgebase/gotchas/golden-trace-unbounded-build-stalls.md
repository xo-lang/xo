# A hung build stalled the golden trace, and gates selected every golden

Status: Observed (2026-12-09, task #1853)

Symptom: the scheduled golden-trace job on host 2 ended at its 90-minute
lease cap (rc 124) with only "goldtrace: xo built in 80 s" in its output
(~/xo-lead/xw/sched/golden-trace.out, alert 496111), run after run. A
proof run of a chkauto trace stopped at 351 of 1,037 goldens from minute
50 to minute 175 on host 3. With no new trace, gate selection falls back
to every golden, so the cost showed up as slower gates, not as a failure.

Cause: scripts/goldsel/trace.sh builds every golden through `xargs -P`
with no time bound, so builds that never end hold their workers for good,
and the script printed nothing until a whole phase ended: a stall and a
slow run looked the same. The grpc goldens build in 4 to 7 s on the Mac
with a plain xo; the hang came from the coverage xo under load and is
its own task (#1891).

Fix: each golden build runs under `timeout` (XO_TRACE_BUILD_SECS, 600 s);
one past the bound counts as reaching every function (its golden runs on
every change until the next trace). trace.sh prints a start line per
phase and `trace: B: timeouts N` with the names, and golden-trace.sh
raises SCHED-TRAP when N is above 0, with the trace still used.
scripts/lead/trace_bound_test.sh runs trace.sh against stubs with a
build that never ends. A long step that runs many child processes bounds
each child and prints progress, so a stall reads as a stall.
