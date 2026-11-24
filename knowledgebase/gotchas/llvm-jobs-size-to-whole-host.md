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

Fix: since task #807 (2026-11-23) every lease exports `XO_LLVM_JOBS` for
its share when the job sets none: offload.sh's host wrapper and the amd64
host's job file call `lease_env HELD SLOTS` (cores and memory times
HELD/SLOTS, then (3/4 of the memory less 8 GB for xo's heap) / 3.5 GB,
at most the cores, at least 1), and the Mac's heavy.sh client does the
same from HEAVY_MAX_GB and HEAVY_SLOTS (heavyd client.go leaseEnv). The
share shows as `LEASE_MEM_GB` and `LEASE_CORES` in the job. Tests:
scripts/lead/lease_share_test.sh, scripts/lead/heavyd/lease_test.go. A job
that knows better sets `XO_LLVM_JOBS` itself; trace.sh still sets
`XO_LLVM_JOBS=${XO_TRACE_LLVM_JOBS:-2}` (scripts/lead/goldtrace_jobs_test.sh,
task #804; 1 until 2026-11-23, when an LLVM_JOBS=2 trial on host 2 at
1c1d4b7455 peaked at 5918 MB for the job tree, 8239 of 23993 MB host wide). An xo started outside a lease (by hand on a host) still sizes
to the whole host.

Observed 2026-11-23 (task #810): #807's install (17e217147c) put the
`lease_env` function after the Linux host wrapper's body, which calls it in
run(), so every Linux lease printed `/tmp/offw.XXXXXX: line 92: lease_env:
command not found` and ran with no share (xo's whole-host default again).
lease_share_test.sh extracted the function and the call separately, so it
passed. The wrapper now starts with the function, and the test checks that
the definition comes before the first call in both the wrapper and the amd64
job file (it fails on 17e217147c: defined at line 208, called at line 92).
A failed `lease_env` call now stops the job with exit 97 and the line
`offload: lease_env failed (rc N): the wrapper is broken, the job did not
run` instead of running it unsized (lead, 2026-11-23); the test runs each
call line with no function and expects 97.

Observed 2026-11-23 (task #812): the same misplaced function also hid
failures. The wrapper ended with `run "$@"`, so the function definition
after it was the wrapper's last command, and it exited 0. Two stdproven fuzz
runs ended with `exit status 1` and `OFFLOAD-RC=0`, and xw recorded them as
passes. The wrapper now ends with `run "$@"; exit $?` (lease_share_test.sh
checks the last line). stdproven-offload.sh now fails a run that returns rc
0 with no evidence file (every kind except hash writes one;
stdproven_offload_test.sh mode noev).

Observed 2026-11-24 (task #822): two more runs from that window passed
on the host's rc alone. Gate l738-an unpublished commit printed "repo: FAIL" and
FAIL-FAST and was recorded as a pass, and ev788fzrg-3 printed "stdproven
batch: rc=1 ... region" and was recorded as a pass too. #812's evidence
file check did not catch the second one, because the batch's other
modules returned their files. Both started before #812's install and
ended after the first audit, which skipped runs still going. Fix: a rc 0
run is also read for the failures its own lines name
(scripts/lead/verdict.sh). offload-gate.sh fails a gate with a `STEP:
FAIL`, FAIL-FAST or unknown step line before GATE-DONE, or with no
GATE-DONE at all, and stdproven-offload.sh fails a run with a nonzero
`stdproven batch|par: rc=` line. To audit, read every log from the
window by its end time, not its start time.
