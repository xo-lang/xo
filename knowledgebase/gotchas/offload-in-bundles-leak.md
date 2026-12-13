# Offload hosts fill /work/in with idle sp-*.bundle files

Status: Observed 2026-12-10 (task #1926)

## Symptom

Host 2 held 268 entries in /work/in (16 GB), 256 of them sp-*.bundle
files from stdproven-offload and fuzzrot idle over 6 hours. /work fell to
4 GB free; jobs failed with "no space left" (a re-cut arm64 leg) and
fuzzrot refused runs.

## Cause

Two gaps together:

- stdproven-offload removed its put (`offload.sh --rm`) only when a run
  failed. The host that ran the job removes its own copy once fetched,
  but when heavyd moved the lease to another host (#784, #786), the copy
  put on the first host stayed after a pass.
- offload-prune.sh removed idle /work/in entries only when /work was
  short of its target, and its cheap (watch) and dry-skip paths never
  reached them, so bundles piled up while the target was met.

- (found after the first fix, same day) the prune took only entries
  owned by the job user (`find -user $(id -u)`, xo), but offload.sh's
  puts land owned by root: 265 of host 2's 272 entries were root's, so
  the first fix pruned none of them.

## Fix

stdproven-offload removes its put at every end; stdproven-remote removes
the bundle when its fetch fails; offload-prune.sh prunes idle /work/in
entries, the job user's and root's, (6 h, OFF_PRUNE_IN_MIN) on every job, and the watch reaches them.
Tests: stdproven_offload_test.sh "a run that passed: its put is removed
too", offload-prune_test.sh cases 3e and 6c (a root-owned bundle, the prune run as another user).

## The opposite trap: a reused bundle pruned under a queued job (Observed, 2026-12-12, task #2107)

Symptom: l1-2080's repro bundle was gone from /work/in on hosts 3 and 2
between two leases of the same chain, and about 4 h of #1992 work was lost
(host prune.log: `in /work/in/l1-2080-...` at 01:40Z on host 3 and 03:04Z on
host 2).

Cause: "idle" meant no file accessed or modified for 6 h and no process
with its cwd inside. A bundle is read by `git clone`, never used as a cwd,
and under relatime a second read moves its atime at most once a day. So a
bundle put at the start of a long chain looked idle 6 h later, with leases
still queued to clone it.

Fix: offload.sh passes the prune OFF_PRUNE_IN_KEEP, the put files that a
live caller's puts ledger (~/xo-lead/locks/puts) names for that host
(`offload.sh --puts-keep ENV` prints the list). The prune never removes
those, and touches each one when a job starts. It also keeps a put file
(a plain file directly under /work/in) for OFF_PRUNE_IN_PUT_MIN (1440)
minutes from its mtime. Directories keep the 6 h rule. Tests:
offload-prune_test.sh 3d/3e (#2107 lines), offload_puts_keep_test.sh.
