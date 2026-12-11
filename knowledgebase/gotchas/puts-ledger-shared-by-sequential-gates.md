# Sequential gates from one shell shared a puts ledger

Status: Observed (2026-12-05, task #1531; 2026-12-06, task #1622; 2026-12-09, task #1900)

Symptom: a gate rerouted to another host failed rc 4 before any step ran,
with "offload.sh: moved run: ... which the caller put to ... is gone"
naming another gate's bundle (A/B gates l2-1520-sf, then l2-1520-c4, run
one after the other in one background shell loop).

Cause: offload.sh keys its puts ledger (#786) by the caller's process
group. Every gate started from one shell shares that group, so a moved
later gate replayed the earlier gate's put, whose bundle the earlier gate
had already removed (#1209 refuses a gone file).

Fix: offload-gate.sh exports `OFF_PUTS_PG=gate-NAME-RUNID`, so each run
has its own ledger, and removes that ledger file when it ends. Test:
scripts/lead/offload_gate_test.sh "1531" cases. A hand-written caller
that puts files and runs jobs in a loop should set its own
`OFF_PUTS_PG` per iteration for the same reason.

Observed again 2026-12-06 (task #1622): fuzzrot's uniclass and url runs
(stdproven-offload.sh, one module after another from one script) ended
rc 4 when heavyd moved them, naming the earlier ui run's
sp-fuzzrot-ui.bundle, which that run had removed at its end. Fix:
`offload.sh --forget LOCAL` drops a file from the caller's ledger, and
stdproven-offload.sh calls it before removing its bundle. Any caller that
removes a put file once its run ended should do the same. Test:
scripts/lead/offload_overflow_test.sh "forgotten put" cases.

Observed again 2026-12-09 (task #1900, xo-lang-1's l1-1872-dump2): a
put and its run in one Bash call, which heavyd moved, replayed
golden-trace.sh's goldtrace.bundle from an earlier, unrelated caller and
stopped rc 4. The two callers had the same process group id: the system
had reused it, and the earlier ledger file (kept a day) was still there.
Fix: the ledger key is the group id plus its leader's start time
(`puts_pg`, `PGID-START`), so a reused id gets a new ledger. Test:
scripts/lead/offload_overflow_test.sh "reused group id" cases.

2026-12-11 (task #2010): amd64-run.sh still removed its bundle right after the put, so a run heavyd moved stopped "which the caller put to ... is gone" (xo-lang-1; workaround OFF_PIN=1). It now keeps the bundle until the run ends, then calls `offload.sh --forget` and removes it (amd64_run_test.sh). A new caller of `offload.sh --put` follows the same pattern.
