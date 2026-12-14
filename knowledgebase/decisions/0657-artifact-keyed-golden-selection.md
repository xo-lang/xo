# 0657: select gate goldens by their built binaries

Status: Accepted (owner, 2026-11-17, on the lead's recommendation: off by default, turned on per host only after a measured net gate-time win). Proposed by Xo Lang 2, 2026-11-15

## Context

The gate's golden selection followed the LLVM IR (llvm_goldens:
TestGoldenIRManifest, a manifest of every golden's IR hash at the merge
base and at HEAD) and, for the arm64 tests, reused that list unless the
change touched the native backend, when every golden ran. A compiler
change alters the IR of nearly every golden (647 to 719 of about 720 in
host 3's cached manifests, bench/results/gate-time-2026-11-14.md), so a
compiler change ran every golden, and making the manifests cost 1,000 to
2,200 s a gate.

Xo's builds are deterministic, and the binaries move far less than the
IR. Building every golden for linux/arm64 with the parent's and the
change's xo (~/xo-lead/notes/lang2/artifact-keyed-tests.md, 2026-11-15):

- Lang 1's E (f25c27369, compiler/ssa and compiler/arm64): 14 of 743
  binaries differ, each a real code change in the Str-view goldens it
  targets;
- Lang 3's openenum (2e71c2211..27fee28f2, compiler, 50 std and std/rt
  files): 8 of 742 differ, all goldens that link C.

Builds with the same xo twice, with caches on (cold and warm) or off, and
with the golden's directory moved were identical. What changes a binary
without a code change: the build-info id (compiler/xo/binfo.xo: a hash
of every source file's digest and the runtime's files, written twice into
.rodata, so any std edit changes it everywhere), the std path (in the
debug information and strings), and the C step's path in C-linked
goldens.

## Decision

gate.sh's arm64 step selects its golden tests (TestGoldenRun,
TestGoldenRunSpill, TestGoldenRunHeapGuard, TestGoldenPassesOff,
TestDebugInfoSameCode) by the binaries themselves (bin_select): the merge
base's xo is built in a worktree; every golden is built by it with the
base's std and by the branch's xo with the branch's std, each std copied
to one path in turn, the branch's golden sources at one path, both sides
to one output path (a Mach-O's signature and UUID take it), every cache
off; scripts/golden-bin-select.py then names

- the goldens whose binaries differ with the build-info id masked;
- those a side could not build (compile-error goldens, new goldens);
- those that use C (always: the C step's path differs from build to
  build);
- and gate.sh adds those whose own directory the branch changes.

The package's other tests run while the selection is made. Every golden
runs when the change touches the golden tests (internal/arm64 or
internal/llvm top-level files), internal/xotool, scripts/xobuild, the
selector, or go.mod/go.sum, when the base's xo does not build, with
XO_GATE_LLVM=all or XO_GATE_TESTS=all, and with XO_GATE_BIN_SELECT=0 (the
escape hatch; `force` skips the touched-files check, for proving the
selection on a branch that changes it). The continuous tier on main
(scripts/lead/ctier.sh) runs every golden, so a selection miss shows
there within a tier run (about 2 hours).

Addendum 2026-11-15 (lead): measured on E on host 2 (18 CPUs), the
arm64 step took 1,006 s with the selection (its package tests 1,000 s
beside 801 s of selection builds; the 20 selected goldens 5 s) and 912 s
without it: the arm64 goldens are not that step's critical path, and the
1,486 builds compete with the other tests for CPU. The selection is
therefore off by default (`XO_GATE_BIN_SELECT=1` turns it on), and a
selection mode turns on by default only when the same change, measured
with it on and off on the host it runs on, shows a net gate-time win.

Stage 2, after this one is measured: the llvm step keyed the same way on
llvm-backend binaries, replacing TestGoldenIRManifest.

Addendum 2026-11-19 (xw-1, task #425): stage 2 is built
(XO_GATE_BIN_SELECT=1 or force: the llvm goldens keyed by their llvm
binaries, the selection's builds reused by TestGolden) and measured on
one change ((private commit), a compiler-wide change) on host 2 (offload-arm64b),
on against off, from notes/gate-times:

| llvm step | selected | select s | package s | step s |
|---|---|---|---|---|
| off (IR scope) | 149 of 842 | 1,506 | 1,600 | 3,112 |
| on (binaries) | 156 of 842 | 3,441 (3,391 builds) | 3,058 | 6,514 |

The binaries select no fewer goldens than the IR scope (156 against 149:
a compiler change changes the same programs either way) and the builds
compete with the package's tests, so the step took twice as long. A
rerun on host 3 gave 7,025 s with the selection on (3,289 s of builds).
The llvm selection by binaries therefore stays off by default, under the
rule above; TestGoldenIRManifest's IR scope stays the llvm selection.
The sanitizer goldens run in full either way (TestGoldenASan 5,160 s and
TestGoldenTasks 13,024 s of subtest time on host 3), so they, not the
selection, are where the llvm step's time is.

Addendum 2026-12-05 (xo-lang-2, task #1451, lead approved): the
sanitizer goldens already followed the IR selection since 6d0371f43d
(2026-11-14) except under gate.sh's area trigger, which ran all 339 in
19 of 41 recent llvm gates (about 1,000 to 2,400 s of step wall there; a
selected gate spends a median 19%, about 230 s, of a 1,204 s step on
them; ~/xo-lead/notes/xo-lang-2/l1451-sanitizer-goldens-20261205.md).
The trigger now runs the touched area's goldens: an HTTP path the network
goldens, a scheduler or race path the concurrency goldens; every one only
for the runtime's core, other runtime paths, the LLVM backend and the
driver. ctier's rotating llvm shards still run every one (each golden in
exactly one of shards 1 to 4; a rotation is 5 runs, about 60 hours at
ctier's two runs a day since 2026-12-02).

Addendum 2026-12-14 (xo-lang-2, task #2199, lead #1346 and #1350):
selective reruns for the repo step. Over 7 days of agent gates (440
with step times, ctier left out;
~/xo-lead/notes/xo-lang-2/0657-pick-2026-12-14.md) the golden steps
were the critical path of 16 gates (llvm 10, every one a GATE-EXTRA
full suite, its wall llvmpre's tests outside the selection; arm64 6),
and internal/repotest of 220: 423 minutes that a week, 80 s at the p50
over the next package. Its slowest tests: TestEvidenceStdModulesResolve
p50 152 s, TestSeedPlace 86 s, TestHTTPBenchTargets 30 s,
TestHTTPBenchServerLog 21 s. So the repo step comes first:

- TestSeedPlace, TestHTTPBenchTargets and TestHTTPBenchServerLog join
  pushq.sh's pq_fast_slow table (#1540), which gate.sh's repo_skip
  reads: each runs only when the change touches a file it reads
  (seed-place.sh and its test, which builds its own fixture repository;
  bench/perf/http/, its script and go.mod/go.sum, Go's version through
  them; neither uses a built xo: a stub stands for it). Its own _test.go
  and every shared repotest file run it, as for every table entry;
  scripts/lead/pushq_fast_skip_test.sh checks that each input runs it
  and a std, compiler, other script or docs change skips it. The gate
  prints the skipped tests and why; ctier sets XO_GATE_REPO_ALL=1, so
  the main tier never skips.
- TestEvidenceStdModulesResolve is not skipped (its input is the whole
  std tree and xo's module resolution): it asks xo with `--since=HEAD`
  instead of `--count=1`, so xo resolves the name while it reads its
  options and, on a tree with no change, runs no test (152 s to 13 s on
  the Mac); a canary (std/testing, ambiguous) fails it if that call stops
  reporting an ambiguous name.

The saving is measured from xw gates a day after it lands (repo's p50
and its critical-path share).

Addendum 2026-12-14 (xo-lang-2, task #2207, lead #1391): the llvm step's
critical path, TestSepcompLLVM, builds std's LLVM objects twice in
std_objects_reproducible to compare them. The two builds now run
concurrently, each with its own XO_BACKEND_CACHE_DIR and XO_BUILD_DIR,
so they share no result and the check still compares two independent
builds; opt_level stays serial. On host 2 (18 CPUs, alone): the test
went from 1432 s to 631 s, and the job's peak memory from 3515 MB to
6666 MB (1.9x), under the 7509 MB slot share offload.sh reports
(OFFLOAD-MEMPEAK lines in ~/xo-lead/scratch/l2-sep/sep.log and sep2.log).

## Consequences

- A compiler change no longer runs every arm64 golden: E's gate runs its
  14 plus the always-run classes where it ran all 743.
- The selection costs one base xo build (about 2 minutes on a host with
  the seed) and two builds of every golden (743 arm64 builds took 173 to
  384 s a side at half of host 3's CPUs).
- The variants (spill, heap guard, passes off) are keyed by the plain
  build, not their own: a change visible only in a variant's code path
  (a pass that runs only with the others off) is missed until the tier
  runs. Measured misses would make the variants build their own keys.
- A flake in a golden the selection leaves out is not seen per push; the
  tier sees it.

## Alternatives

- The LLVM IR selection as before: sound, but compiler changes select
  nearly everything, and the manifests cost more than the builds.
- A result store keyed on the binary's hash (Go's test cache; ADR 0439
  does this for xo test): replays across branches and pushes, not only
  against the merge base; more machinery (a shared store per host class,
  expiry), and this decision's per-gate comparison gets most of the
  saving first.
- `--binfo-stable` builds instead of masking: it drops the source digests
  but not the runtime files' sums, so a std/rt edit still changed every
  binary (openenum: 742 of 742).
