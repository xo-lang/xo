# offload.sh wrapper placeholder replaced once per line

Status: Observed 2026-12-13 (task #2137).

**Symptom.** Every offload.sh wrapper printed `[: @IDLEMIN@: integer
expression expected` once a minute, and the `OFF_IDLE_MIN` stuck-job stop
never fired.

**Cause.** offload.sh fills the host wrapper's `@NAME@` placeholders with
`sed -e "s/@NAME@/VALUE/"`, which replaces only the first match on each
line. Task #2133 made the idle check `[ @IDLEMIN@ -gt 0 ] && [ "$same" -ge
@IDLEMIN@ ]`, two on one line, so the second stayed literal.

**Fix.** Every substitution in that sed ends in `/g`;
scripts/lead/lease_share_test.sh fails if any `@NAME@` is left in a
generated wrapper. A new placeholder needs no other step: the test reads
the wrapper, not a list.
