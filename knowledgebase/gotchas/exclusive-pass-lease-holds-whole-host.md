# An exclusive measure on a pass host holds every gate slot

Status: Observed (2026-12-03 to 2026-12-05, hosts 2 and 3, task #1446)

Symptom: gates queued on pass2 or pass3 for 20 to 60 minutes while the
lane showed one lease running and two slots idle. In 48 h, plain leases
waited about 26 h with exactly one lease on their lane.

Cause: OFF_EXCLUSIVE=1 asks heavyd for every slot (-x). Agents set it
for measures and long runs that were not timings (l2-1205 cold and warm,
l2-1207 on pass2: 4.9 h), and four whole-lane leases then timed out
(rc 124) after holding the lane 19 to 60 minutes.

Fix (2026-12-04): offload.sh runs OFF_EXCLUSIVE=1 on a pass lane as a
2-slot memory job unless it is a timing (OFF_TIMING=1, which also warns:
timings belong on host 1), an LLVM or clang heavy job, or its own memory
claim (offload.md "Exclusive jobs on the pass lanes";
offload_pass_excl_test.sh). Measure on host 1 with ab-host.sh.
