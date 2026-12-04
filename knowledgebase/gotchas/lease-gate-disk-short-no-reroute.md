# A lease-first gate short of disk stopped instead of moving

Status: Observed (2026-12-04, task #1309)

## Symptom

ds-2's gate for #1298 (about 3:50am 2026-12-04) ended rc 6:
"offload-arm64b has under 12 GB free on /work and no other host is left
to try (OFFGATE_HOSTS, OFFGATE_REROUTE)", while host 3 had 49 GB free.

## Cause

Every gate without a named host is lease first: heavyd places it, and
the gate inside the lease runs with `OFFGATE_REROUTE=0`, so `og_move`
returns at once. heavyd's `-disk=12` only skips a host whose
`locks/hostfree` record is under 60 minutes old and under 12 GB; host 2's
disk fell faster than its record (the LLVM work dirs of
[llvm-work-dirs-outrun-build-cap.md](llvm-work-dirs-outrun-build-cap.md)),
so heavyd placed the gate there and the `--has-free` check inside found
it short with nowhere to go.

## Fix

The gate inside a lease writes the short host to
`offload-gate-diskshort` in the worktree's git directory and exits 6;
the lease-first loop asks heavyd again without that host while one is
left (scripts/lead/offload-gate.sh). offload_gate_test.sh covers both
the move and the single-host rc 6.
