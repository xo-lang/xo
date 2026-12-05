# A dirty xo input makes every gate case rebuild xo

Status: Observed (2026-12-03, ds-1, task #1266)

## Symptom

`go test ./internal/repotest` passed go test's 10-minute default on the
Mac: TestLeadShell/gate_failfast stopped at its limit while still
passing cases (#1167's guard), and the parallel TestOffloadGateLease
was cut by the package panic 28 s after it started, which looked like a
hang. The same commit took about 3 minutes in a clean tree.

## Cause

gate.sh deletes bin/xo and runs `go run ./scripts/xobuild` first, and
xobuild serves a cached xo only for a tree with no uncommitted change to
xo's inputs (internal/xotool: the shared entry carries the clean tree's
provenance stamps; gotchas/cached-xo-stamped-dirty.md). ds-1 ran the
package with std/netip.xo (in xo's closure) edited and uncommitted, so
each of gate_failfast_test.sh's 15 gate.sh cases built xo from scratch:
91 to 104 s a case on the Mac, 5.2 GB peak (two timed cases), against 1
to 14 s with the cache.

A second cost hid behind the first: `XO_GATE_BASE=HEAD` keeps the
branch's commits out of the proving checks, but gate.sh's checks by
path (after_steps) also read `git status --porcelain`, so the
uncommitted std/netip.xo ran stdstore (14 s) and stdmods (54 s) in each
case: a two-step selftest case took 73 s dirty against 6 s clean
(bash -x trace with timestamps, 2026-12-04). Skipping the build alone
left the script at 762 s.

## Fix

Task #1266: gate.sh takes `XO_GATE_SELFTEST_NOBUILD=1` (only with
`XO_GATE_SELFTEST=1`, `XO_GATE_BASE=HEAD` and selftest steps), which
skips the xo build, the darwin race runtime, the xoclicheck and the
checks by path; every
gate_failfast case but `unk` sets it (`unk` has no time bound, and the
switch would refuse its unknown step before gate.sh names it; the
first try built in `conc`, whose 45 s bound a 40 s dirty build broke).
With both skipped the script took 184 s in the same dirty tree (756 s
before; peak 2.0 GB against 5.1 GB; 2026-12-04, Mac). The package still
takes about 470 s clean on the Mac, so give it
`go test -timeout 20m ./internal/repotest` when the Mac is loaded. TestOffloadGateLease runs its
script under the test binary's deadline less 30 s (leadScriptRun), so a
real hang fails by the script's name. Before running a package that
runs gate.sh in a dirty tree, commit first, or expect a build per gate.

Observed again 2026-12-05 (task #1545): with NOBUILD on every timed case,
gate_failfast still took 363 s on the Mac in a tree with an uncommitted
compiler/ change (535 s of go test ./internal/repotest at load). Two cases
still built xo cold: `unk` (130 s; the one case meant to build) and the
untimed `ref` case, whose "is a test step" refusal came after xobuild
(about 120 s), plus 60 s of `beat` sleeping through selftest-sleep. Fix:
gate.sh refuses a selftest step without XO_GATE_SELFTEST=1 before the
build, `beat` sets XO_GATE_SELFTEST_SLEEP_S=14, and `unk` is skipped by
name when `git status` shows a change under compiler/, std/ or
scripts/xobuild. Now 89 s dirty and 91 s clean. A new case that runs
gate.sh without XO_GATE_SELFTEST_NOBUILD=1 builds xo: give it a reason.
