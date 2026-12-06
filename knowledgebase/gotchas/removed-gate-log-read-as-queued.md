# A removed gate log stayed in xw gates as an rc-none "queued" log

Observed and fixed 2026-12-06 (task #1598).

## Symptom

Live `xw gates --since 24h` counted 133 of 158 rc-none logs as "queued"
(after an earlier 450 November logs dated 2026-12-05 by their copies'
arrival), and only 19 passes. None of the "queued" logs existed on the Mac.

## Cause

offload-gate.sh removed a gate's log when it passed (and on a reroute or a
bundle retry). xw's runner mirrors gate logs to the server while they are
written, so it had sent a copy while the gate waited or ran (holding only
`OFFLOAD-ENV=`), and the server never learned the file went. The copy was
read as a gate that ended without a status, and every pass vanished from
the counts along with its step times.

## Fix

- offload-gate.sh trims instead of removing (`og_trim`): the header,
  step, OFFLOAD-* and GATE-* lines stay, the test output goes, at most
  OFFGATE_TRIM_LINES (4000) lines; a pass ends `OFFLOAD-RC=0`, a retry or
  move `GATE-CAUSE=retried|rerouted`; each ends `GATE-TRIMMED=1`. Trimmed
  logs older than OFFGATE_KEEP_DAYS (30) are pruned when a gate starts; a
  failed gate's whole log is never pruned. Test: offload_gate_test.sh
  "#1598" cases.
- xw (workstream 9d064e8): the runner posts `mirror.gone` for a sent gate
  log the Mac no longer has, so the server drops the copy and its rows;
  2c95800's db_test reads a trimmed pass as rc 0 with its steps.

## How to avoid

A file another system mirrors while it is written needs an end state the
mirror can see: trim or mark it, never remove it silently.
