# A stopped ab-host run can leave an empty priv lock on the host

Status: Observed 2026-12-05 (task #1546; cause unconfirmed).

Symptom: the next ab-host.sh run on host 1 printed
`/work/priv.lockdir/holder: No such file or directory` every second until
offload.sh's OFF_IDLE_MIN stopped it (rc 125), with no round measured.

Cause: the run before it had been stopped (TaskStop) while it took the
lock, apparently after `mkdir /work/priv.lockdir` and before its holder
file was written. scripts/lead/privlock.sh (and ab-host-remote.sh's copy)
breaks a lock whose holder is dead or from another boot, but a missing
holder reads as "starting", so the empty directory is waited on forever
by every later job that takes the lock.

Fix: do not stop an ab-host run while it is starting on the host; when
one was stopped, check the host for an empty /work/priv.lockdir before
the next run and tell the lead. Tool fix (open): treat a lock directory
with no holder for over a minute as dead.
