# A lease's memory share is not a limit: a neighbor's use kills it

Status: Observed (2026-11-24, task #920, alert 178326)

**Symptom.** The scheduled golden trace on host 2 died with rc 137 and
"Killed" on scripts/goldsel/trace.sh's instrumented build, 16 minutes in,
with an OFF_MAX_MIN of 90. OFFLOAD-FREE-MB=52094 in the output is the
disk's free space, not memory.

**Cause.** Host 2 runs all leases in one container with a 22 GB memory
limit (`/sys/fs/cgroup/memory.max` 23622320128, `memory.peak` at the
limit, `memory.events` oom_kill 972 in 23 days of uptime). heavyd's 3
slots and offload.sh's `lease_env` (LEASE_MEM_GB, 8 GB a slot) only size
the jobs that read them. The trace's build stayed under its share (5918 MB
job tree peak, 2026-11-23 trial), but mainsmall-remote.sh's `go test`
(whole host parallelism) and golden-freecheck ran beside it, both started
by the scheduler within 7 minutes. The kernel killed the largest process
in the container, the trace's build.

**Fix.** golden-trace.sh runs a host's trace once more in a new lease
after rc 137 (GOLDTRACE_OOM_RETRIES, 1), and golden-trace-remote.sh sizes
its golden workers to LEASE_MEM_GB / 2, not the whole host
(scripts/lead/golden_trace_oom_test.sh). Low priority jobs also wait on
the host until their predicted peak is free (offload.sh
`OFF_MEM_FREE_MB`: golden-trace.sh 6000 MB, xo-prewarm.sh 10000 MB; up to
10 minutes, then they start anyway; offload_mem_wait_test.sh), and
offload-gate.sh's gate.end names OFFGATE_AGENT so xw-1's prewarm gate is
not reported unowned (alert 178572, gate_owner_test.sh). The wait is not
a limit either: a job that starts after it can still meet a neighbor
that grows. To diagnose another rc 137 on a
host, read the container's `memory.events` (oom_kill grows) with a short
offload.sh probe before blaming the job's own size.
