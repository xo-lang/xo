# install.sh from an older tree rolls the lead tools back

Status: Observed (2026-12-04, task #1282)

## Symptom

xw's mac-overload alert fired twice on 2026-12-04 (#382966, #383435) with
"free memory ?%" while `memory_pressure` showed 32 to 34% free, the
pressure level was 2 (warn), swap was 7.0 GB and the load 6 to 10.
macload's own output (`~/xo-lead/xw/sched/macload.out`) read `over (swap
87%)`, a rule main had dropped.

## Cause

`scripts/lead/install.sh` copies whatever tree it runs in. At 12:54am on
2026-12-04 it ran from a checkout at 81fbc9832a, before 6ef5e99e8a (#1220,
12:37pm on 2026-12-03), and put back the older macload.sh: it fires on
swap over 80% of the swap file (macOS grows the file on demand, so 87% of
7.0 GB is 6.1 GB) and sends no `free=` field, so the alert's
`COALESCE(fields->>'free', '?')` printed `?`. Every other script the
install wrote came from the same older tree.

## Fix

install.sh fetches origin main and refuses when its tree does not contain
origin/main, naming both commits (`INSTALL_OLDER=1` installs anyway, for
a deliberate rollback). Test: scripts/lead/install_stale_test.sh. To
recover, rerun install.sh from a worktree of origin/main.
