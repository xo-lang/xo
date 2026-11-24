# A heavyd lease that "started" waits silently at the host, or a free host stays idle

Status: Observed 2026-11-23 (tasks #824 and #825).

## Symptom

- A lease heavyd granted on pass2 prints no line for 30+ minutes, goes
  STALLED, and ends at its bound with rc 124 (xw-prewarm 04b0: 50
  minutes; f92f waited 30 minutes, then ran its usual 4.5).
- Host 1's arm64 lane sits empty while plain gates wait 2 to 7 minutes
  behind a full host 2 with host 3 DOWN, and `heavy.sh --status` names
  only host 3's DOWN as the reason.

## Cause

- OFF_NO_LANE runs (stdproven-remote.sh) start outside heavyd, but the
  host wrapper queues them for a slot like any run. heavyd counted them
  only against exclusive leases, so with three on host 2 it still
  granted pass2's three plain slots, and the extra job waited in the
  host's slot queue (offload.sh sends only heartbeats there, which go
  to the heartbeat file, not the log).
- The overflow to host 1 (#784, #823) applied host 1's 45-minute plain
  cap (#379) without saying so. offload-gate's cold-xo lease formula
  gives 49 to 52 minutes, so no cold gate could overflow.

## Fix

heavyd (lanes.go LaneDecide, overflow.go) counts one busy slot per live
no-lane run on a lane's own host file (`ls ~/xo-lead/locks/nolane`).
An overflowed lease may carry -max up to HEAVYD_OVERFLOW_MAX_MIN (60).
A lease over that cap gets "no overflow: ..." in its why. Tests:
TestLaneDecideNoLaneHoldsSlots, TestOverflowCountsNoLaneRuns,
TestOverflowCapSaysWhy, TestNoLaneSlotsPerHostFile.

To check a silent lease: compare `heavy.sh --status` with the live
files in `~/xo-lead/locks/nolane` (each holds "ENV NAME") for that
host.
