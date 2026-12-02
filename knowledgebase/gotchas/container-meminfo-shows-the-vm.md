# A container's /proc/meminfo and NumCPU are its VM's, not its limits

Status: Observed and fixed 2026-12-02 (task #1165).

## Symptom

The 12-hour tier's devllvm step on host 4 (a Docker container, `--cpus 8
--memory 24g`) ran 96 minutes at 84d90b6007 with 24 golden builds
"timed out after 480 s" and 2 killed by signal 9, and hit its 90-minute
lease at cb9bebaea7 (reported as a hang: devllvm.json stays at 4 lines
for the whole step on every host, since TestDevGoldensLLVM reports its
subtests only at the end).

## Cause

internal/devgoldens sized the LLVM goldens' workers by
`runtime.NumCPU()` (20 in the container) and by MemAvailable from
/proc/meminfo (51 GB, the VM's), so task #731's memory cap (3,500 MB a
worker) never cut: 8 workers ran in 24 GB. In the container,
/sys/fs/cgroup/memory.max said 25769803776 and cpu.max `800000 100000`;
Go's GOMAXPROCS (Go 1.25 and later) was 8.

## Fix

devgoldens_test.go: `availMB` takes the smaller of MemAvailable and the
cgroup's memory.max less memory.current, and the worker count starts at
GOMAXPROCS. Test: TestAvailMBFollowsCgroup (host 4's values give 5
workers).

## Avoid

Size work in a container by the cgroup (memory.max, cpu.max) or
GOMAXPROCS, never by /proc/meminfo or NumCPU alone.
