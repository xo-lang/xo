# An empty priv lock directory was waited on for ever

Status: Observed (2026-12-05, task #1548)

Symptom: every ab-host run on host 1 waited at the priv lock with no
end; the lock directory /work/priv.lockdir existed with no holder file.

Cause: the lock is a mkdir followed by writing "PID BOOTID" to its
holder file. A run stopped between the two left an empty directory. The
waiters broke a lock only when they could read a holder that was dead or
from another boot; with no holder they read it as "starting" and waited.

Fix: a waiter also breaks a lock directory with no holder that is older
than OFF_PRIV_EMPTY_S (60 s), in scripts/lead/privlock.sh and the same
loop in ab-host-remote.sh, mainbisect-remote.sh, offload-amd64.sh,
offload-gate-remote.sh and stdproven-remote.sh. A copied lock loop gets
the change in every copy: privlock_test.sh checks each.
