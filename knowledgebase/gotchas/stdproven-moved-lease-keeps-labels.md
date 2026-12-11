# A moved stdproven lease kept its host and arch labels

Status: Observed (2026-12-11, ds-2 task #1989; fixed by task #1999).

## Symptom

An http serverperf run sent to host 2 (`OFFLOAD_ENV=offload-arm64b.env`,
`-host "linux/arm64 host 2"`, arm64 backends) failed on the amd64 host
with "Exec format error". `xw jobs --all` showed the lease "moved to
amd64". With `SP_ARCH_PIN=1` the same run passed on host 2.

## Cause

stdproven-offload.sh labels a run's arguments (sp_label: `-host`,
`-backend`, `-backends`) for the host it picks before it asks heavyd for
a lease. A move through rc 78 re-runs the script, which labels the
arguments again. But heavyd can also move a lease in place (OFF_MOVE
taken at once, or an overflow). Then the job ran on another host with
the first host's labels.

## Fix

stdproven-remote.sh, on the host that runs the job, fits the arguments
to the host's own architecture (scripts/lead/sp-arch.sh, `uname -m`):

- On the amd64 host, an arm64 label becomes "linux/amd64 host" and arm64
  backends become amd64, with a stderr line naming the relabel.
- On an arm64 host, an amd64 label cannot name the host number, so the
  run is refused (exit 2).

Tests: scripts/lead/sp_arch_test.sh (TestStdprovenArchFit). A perf row
whose host matters stays pinned with `SP_ARCH_PIN=1`.
