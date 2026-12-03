# 0774: Continuous testing replaces Proven as the release bar

Status: Accepted (owner, 2026-12-01: "move away from the Proven
idea and do more of what Go does so we can continually test in public
GitHub"; confirmed "yes" to this record the same morning). Supersedes
0760. Amends 0616: its evidence kinds no longer gate anything. Item 3
superseded by 0783 (owner, 2026-12-02: no per-module std stability
marks; all of Xo is experimental until 1.0).

## Context

Decision 0760 made every std module a release ships Proven at the
release commit: each 0616 evidence kind (race, stress, fuzz, review,
perf) committed under `std/evidence/MODULE/` and current, meaning no
code of the module's own changed since the evidence. At the 0.56.0 cut
`go run ./scripts/stdcov -release` found 88 of 99 modules short (84
with their own code changed since their evidence, 4 only through a
module they use), and the owner shipped them named as experimental
(xw #546). Bringing them back to Proven was estimated at about 200 host
hours, about 50 hours of real time (task #548), mostly the fixed 4 x 30
minute stress per module. Every fix to a module dates its evidence, so
the bar grows with the rate of change and is never met at a cut.

Go does not certify packages. It tests continuously: pre-submit
TryBots, post-submit builders on every commit across targets, race and
longtest builders, fuzzing in OSS-Fuzz, and `stress` run by hand on a
suspected flake. A failure is fixed forward or reverted.

Measured 2026-12-01 on the Mac (default caches, five std modules),
`xo test --std-module` takes 0.8 to 3.4 s on a first run and 0.03 to
0.05 s cached, against `go test -count=1` 0.16 to 4.0 s and 0.09 to
0.14 s cached: test speed is not the bottleneck; the evidence policy is.

## Decision

1. **Proven no longer gates a release.** The release steps drop
   `stdcov -release` as a gate (toolchain.md release step 4); release
   notes no longer list modules as experimental for missing evidence.
   `stdcov` stays as a report.
2. **Continuous testing is the bar**, as Go's:
   - every push: the gate pushq asks for (unchanged);
   - post-submit: the scheduled suites on main (mainsmall, mainwatch,
     the full tier), which move to public CI (item 5);
   - race and longtest runs on a schedule across targets, not per
     module per release;
   - fuzzing as a continuous rotation over the std fuzz targets on
     idle host time, a crash filed as a bug with its input as a
     regression test;
   - stress by hand when a flake or concurrency bug is suspected, and
     for a new concurrency-heavy module, not as a fixed 4 x 30 minutes
     per module.
   A release ships when main is green on every target.
3. (Superseded by 0783, 2026-12-02: no per-module marks.) **Std
   stability is about the API, not evidence**: a module is
   stable or experimental by its API's maturity, decided per module by
   the owner (a later record says where it is shown).
4. **Existing evidence stays** under `std/evidence/` as history.
   `TestEvidenceProgramsBuild` (task #1072) stays: the stress and fuzz
   programs there are reused by item 2's runs. No new evidence batches
   are run to grade modules.
5. **Public CI** (GitHub Actions on the public repository) carries item
   2 once the repository question is settled (owner, 2026-12-01: the
   public repository as the main one); that record supersedes 0423.
   Addendum 2026-12-03 (owner, xw decision #628 on ask #565, task
   #1229): only the gate workflow lands (gate.yml and the xo-setup
   action), run on xo-lang/xo on pull requests, pushes to main and by
   hand, measured for a week; ci.yml is removed. The scheduled
   workflows wait on the measure (infrastructure/public-ci-draft.md).

## Consequences

- Task #548 (Proven evidence for the 88) is dropped. xo-lang-2 lets its
  running stress and race jobs finish and starts no new evidence
  batches (task #1072 ends with what is pushed).
- The site's std coverage page (task #1081) says how std is tested
  instead of a Proven count.
- CLAUDE.md "Std Proven push": the light push sets stay; they no longer
  end when std is Proven.
- A regression that Proven's stress would have found may now surface
  later, on a scheduled run or a user report. The fixed-forward rule and
  the regression-test rule (owner, 2026-11-15) handle it.

## Alternatives

- Keep Proven and run the 200 host hours per minor: rejected by the
  owner (too much for verification).
- Proven only for a few security-sensitive modules: possible later as a
  review policy, not an evidence gate.
