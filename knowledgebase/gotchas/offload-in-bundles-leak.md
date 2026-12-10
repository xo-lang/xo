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

## Fix

stdproven-offload removes its put at every end; stdproven-remote removes
the bundle when its fetch fails; offload-prune.sh prunes idle /work/in
entries (6 h, OFF_PRUNE_IN_MIN) on every job, and the watch reaches them.
Tests: stdproven_offload_test.sh "a run that passed: its put is removed
too", offload-prune_test.sh case 3e.
