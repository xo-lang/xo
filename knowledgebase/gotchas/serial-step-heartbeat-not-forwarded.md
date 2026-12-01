# A serial gate step's own heartbeat never reached heavyd

Status: Observed 2026-12-01 (task #1079).

## Symptom

lead-hourly on a pass host was marked STALLED by heavyd ("no line in
gate-lead-hourly-...log for 30m0s") at 05:37 and 17:37 every day from
2026-11-27, though the gate was working. The local log showed the
`hourly-short: running HH:MM:SS` heartbeats, but all of them after the
STALLED line.

## Cause

offload-gate-remote.sh writes gate.sh's output to gate.out on the host and
streams back only two kinds of line while it runs (og_progress): "step
ended" lines from times.tsv and gate.sh's own concurrent-job beats
(`gate.sh: STEP running (`). The rest of gate.out is printed when the gate
ends. The `hourly` step runs scripts/lead/hourly-short.sh serially, outside
gate.sh's concurrent jobs, so it has no gate.sh beat; hourly-short.sh's own
5-minute heartbeat went to gate.out and stayed there. A 50-minute hourly
step was therefore silent to heavyd's lease watch for its whole run.

## Fix

og_progress also forwards a step's own `NAME: running HH:MM:SS` line
(scripts/lead/offload-gate-remote.sh; test in
scripts/lead/offload_gate_remote_test.sh). A new long serial step should
print that form every few minutes, or run as a concurrent job so gate.sh
beats for it.
