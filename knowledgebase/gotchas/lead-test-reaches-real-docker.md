# A scripts/lead test reaches the Mac's real Docker

Observed 2026-12-05 (tasks #1487, #1488).

Symptom: pushq-fast took 434 s for 659c6e9861; TestLeadShell/hangcheck_spin
alone took 253 s, hangcheck_fseventsd 59 s and hangcheck_runaway 47 s.

Cause: hangcheck.sh probes Docker Desktop (docker info, three tries 30 s
apart, and a docker stats per container). hangcheck_spin_test.sh's docker
stand-in exited 1, so each run "failed" and retried the live daemon twice;
the other tests had no stand-in and called the real docker. Hosts 3 and 4
are Docker containers on the Mac, so a test reaching docker is also a risk
to them, not only a cost.

Fix: d519c7df74 gives those tests a docker that answers at once (and an
empty ps -axo and top where the test is not about them). Since #1488,
internal/repotest's TestMain puts a guard docker first on every child's
PATH: a call no stand-in caught exits 97 and fails the package, naming the
call. Only `docker image inspect` passes, and `docker run --rm` for a
leadShellImage test (its own throwaway container). A new lead script test
that runs anything calling docker gives it a stand-in on its PATH.
