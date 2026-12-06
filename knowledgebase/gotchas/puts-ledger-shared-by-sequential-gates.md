# Sequential gates from one shell shared a puts ledger

Status: Observed (2026-12-05, task #1531; 2026-12-06, task #1622)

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
