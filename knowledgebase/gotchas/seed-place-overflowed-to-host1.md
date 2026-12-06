# A host-bound offload job overflowed to host 1 and reported success

Status: Observed 2026-12-06 (task #1611)

## Symptom

seed-place.sh printed `seed-place: offload-arm64b.env: xo 0.59.0
linux/arm64` at 09:26 EST, yet 13 minutes later host 2 had no
`/work/seed/xo-0.59.0-5f527e62-linux-arm64`, and a gate there stopped with
SEED-MISSING. It looked as if something on host 2 removed the directory.

## Cause

Nothing removed it: host 2 never got it. heavyd's lease records (`xw jobs
--all --kind lease --json`) show the seed-place lease for
offload-arm64b.env queued at 14:23:49Z, waited 121 s, and started on slot
`arm64` (host 1), not `pass2`. A plain lease that waits may overflow to host
1 (offload.sh #786, heavyd overflow.go). offload.sh then copies the
caller's `--put` files to the new host and runs the job there. Host 1
already had the seed, so the unpack and `xo version` succeeded, and the
output still named the host file the caller asked for.

## Fix

seed-place.sh runs each placement job with `OFF_PIN=1`, which heavyd never
overflows (overflow.go skips `x.pin`); seed_place_test.sh checks every job
lease is pinned. Any job whose purpose is to change one particular host
(placing files, cleaning, a host check) needs `OFF_PIN=1` too. To see
where a lease really ran, read its `slot` in `xw jobs --kind lease --json`,
not the caller's log.
