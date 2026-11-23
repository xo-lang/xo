# An LLVM build sizes its clang jobs to the whole host, not its lease

Status: Observed (2026-11-23, xw-1, task #804, alert 161121: the
scheduled golden trace on host 2).

Symptom: `scripts/goldsel/trace.sh` on the 24 GB host 2 died with rc 137
(`Killed`) in its LLVM build of compiler/xo, while the same run on host 1
passed and the plain xo build before it took 14 s.

Cause: with no `XO_LLVM_JOBS`, a split LLVM build runs
min(cores, (3/4 of physical memory less xo's heap) / 3.5 GB) clang
processes (compiler/xo/split.xo default_jobs). It reads the whole
machine's memory, so on a host that runs two leases at once it counts
memory the other lease holds: xo's heap near 8 GB plus two clangs near
4 GB each, beside another job, passed 24 GB and the kernel killed it.

Fix: a job that builds xo (or another large program) with the LLVM
backend on a shared offload host sets `XO_LLVM_JOBS` itself.
trace.sh uses `XO_LLVM_JOBS=${XO_TRACE_LLVM_JOBS:-1}`
(scripts/lead/goldtrace_jobs_test.sh). heavyd leases carry no memory
declaration (`# heavy: max_gb` is read only for heavy.sh jobs on the
Mac), so the cap has to be in the job.
