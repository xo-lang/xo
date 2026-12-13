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

**Again on host 3 (Observed 2026-12-13, task #2133).** fuzzrot's xo build
(seed check and fallback) ended "signal: killed" twice on host 3 while a
plain lease beside it ran 56 concurrent xo builds: the xo-host3
container's `memory.max` is 33285996544 (31 GiB) of the Docker VM's 56 GB,
`memory.peak` was at the limit, `memory.events` oom_kill 191. Worse,
`lease_env` sized every share from the VM's 56 GB MemTotal, so the
shares added up to more than the container may use. Now `lease_env` takes
the smaller of MemTotal and `memory.max` (lease_share_test.sh), the
wrapper reports each job's peak against its share and xw alerts past it
(`overmem`, offload_overmem_test.sh), and a SIGKILLed build says "likely
memory" instead of reading as a broken seed.

A memory lease (`OFF_MEM=1`, heavyd `-mem`) runs alone on its lane, so its
peak is checked against the lane's whole memory (`LEASE_LANE_MEM_GB`), while
its cores and `LEASE_MEM_GB` stay one slot's. Before, #2130's 6-copy repro
on host 3 (18710 MB, the lane's only job) was reported over an 11000 MB
share (2026-12-13).
