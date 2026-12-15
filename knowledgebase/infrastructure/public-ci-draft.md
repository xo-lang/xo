# Public CI draft (ADR 0774 item 5)

Status: the gate landed (owner, 2026-12-03, decision #628 on ask #565,
task #1229): `.github/workflows/gate.yml` and the `xo-setup` action it
uses are on main, `.github/workflows/ci.yml` is removed, and the gate is
measured for a week (runs, minutes, flakes) once the owner turns Actions
on for xo-lang/xo (they were off on 2026-12-03); the week's results go to
the lead on 2026-12-10. postsubmit, racelong and fuzzrot below stay on
branch l1109 (b179139ba7), not landed. ADR 0774 item 5: public CI
(GitHub Actions on the public repository, xo-lang/xo) carries item 2's
scheduled checks; that record supersedes 0423 (CI retired).

Triggers (lead, 2026-12-03, #1229): xo-lang/xo is a mirror of the private
main with no pull requests, so gate.yml runs on a pull request, on each
push to main (the mirror's sync; the change is the pushed range,
`github.event.before` to the head, or the parent for a new branch) and by
`workflow_dispatch` (input `base`, default the parent). The jobs run
only on xo-lang/xo (`if: github.repository == 'xo-lang/xo'`): the private
repository, where agents push, has Actions on and billed, and pushq.sh
already gates those pushes.

## Files

| File | What it is |
|---|---|
| `.github/actions/xo-setup/action.yml` | Go from go.mod, clang 19 and lld on linux, the seed xo from the public release, optionally xo's race runtime (cached) |
| `.github/workflows/gate.yml` | a pull request's gate: the `pushq.sh WT --needs` steps through `scripts/gate.sh`; on a failure it prints each failing test's own lines (`scripts/gate-failed-tests.py`) and uploads gate.log with every step's .txt and .err (task #1813) |
| `.github/workflows/full.yml` | ctier's full suites by hand (decision #731, task #1559, 2026-12-05): `sha` and `seed` inputs, 16 jobs on ubuntu-24.04-arm (arm64 in six since task #1845: TestModuleCheckAuto's programs in two with `XO_CHKAUTO_SHARD=K/2`, the package's other tests in four with `XO_GATE_ARM64_PART=rest-K/4`, dealt by weight from `scripts/gatelib/arm64-test-times.txt` (refresh: `scripts/lead/arm64-times-refresh.sh RUN_ID`; repotest TestArm64TimesCovered wants a row for every internal/arm64 test; since task #1892 gate.sh writes each test's own wall interval as a `wall` GATE-TIME row, from its start after any wait for a parallel slot, and the refresh weighs a test by it, four times for a serial test, because run 48415869396's parts took 66.8, 49.3, 46.4 and 19.4 min on summed Elapsed weights; since task #2070 TestFrontCacheAcrossPrograms is not dealt but runs in all four, each with a quarter of its programs (`XO_FCACHE_SHARD=K/4`, which gate.sh sets; `ARM64_SPREAD` names such tests): whole, it spanned 46 of rest part 3's 57 test minutes in run 48966459043), after run 48204627415's single arm64 job passed go test's 2 h timeout on the 4-core runner and three round-robin parts took 85.8, 54.5 and 33.9 min in run 48364104857; llvm shards 0 to 4 of 4, cmd, corpora-all, devllvm 1 to 3 of 3) with ctier's gate.sh settings and every llvm shard; each job's summary row gives wall time, result, FAIL lines, peak child RSS and kernel OOM lines, and `report` gathers them. Run: `gh workflow run full.yml -R xo-lang/xo -f sha=SHA` |
| `.github/workflows/repro.yml` | one command many times at once, by hand (owner decision #862, lead #792, 2026-12-12, for task #1992): `runs` jobs (10, at most 20) at `sha`, each with XO_WARMSEQ_KEEP; `unit` (`XO_GATE_ARM64_PART=rest`, every arm64 test but TestModuleCheckAuto, the FrontCache programs whole) through gate.sh's arm64 step with XO_GATE_TIMEOUT=280m (gate.sh's 120m ended 16 of 20 whole-rest copies in run 49176415129: TestFrontCacheAcrossPrograms takes 1200 to 2500 s an order on the 4 vCPU runner; task #2157), or `run`, a `go test ./internal/arm64 -run` pattern; uploads each run's log, and both builds (`repro-keep-N`) when a warm and cold build differed. No seed pin (xo-setup's default) |
| `.github/workflows/windows.yml` | Windows trial (owner, task #2002, 2026-12-11), not a gate: by hand (`sha`, `seed`, `modules` inputs) and every 12 hours (04:23 and 16:23 UTC). A ubuntu-24.04-arm job cross-builds xo.exe for windows/amd64; a windows-2025 job runs `scripts/ci/windows-trial.sh`: the net, file and process std modules with `--real`, and programs for GitHub xo-lang/xo#4, #10 and #13. Out of CI health until a week clean; its failures become xw tasks for xo-lang-1 (Windows). Last verified: 2026-12-11 |
| `.github/workflows/postsubmit.yml` (l1109 only) | mainsmall, mainwatch's -short half, mainwasm and maindarwin on main every 12 hours |
| `.github/workflows/racelong.yml` (l1109 only) | the race and long test rotation, one slice a platform every 6 hours |
| `.github/workflows/fuzzrot.yml` (l1109 only) | the std fuzz rotation, 4 modules a platform every 6 hours |

All four passed `actionlint` (2026-12-01); gate.yml with its triggers
again on 2026-12-03. The old `.github/workflows/ci.yml` (self-hosted EC2
runners, no runners since 0423) is removed (#1229).

## The 12-hourly mirror sync (task #1565)

Owner decisions #733 (sync every 12 hours) and #734 (the deploy key
`~/.ssh/xo-lang-publish` has no passphrase; main fast-forward only, after
publish.sh prepare passes every check; tags and GitHub Releases stay the
owner's step). `scripts/lead/mirrorsync.sh`, an xw schedule job, runs
`publish.sh prepare` and `publish.sh push --auto` under one run id
(XO_PUBLISH_RUN; push --auto refuses a summary of another run, one that
does not end "checks passed", a non-fast-forward of the mirror's main,
and any argument after `--auto`; it never pushes a tag; since 2026-12-06,
task #1631, publish.sh holds a lock, `DEST.lock`, from a run's prepare to
its push --auto, and a second prepare or push exits 75 with one "busy"
line naming the holder, or waits XO_PUBLISH_LOCK_WAIT_MIN; mirrorsync
counts 75 as a pass that does nothing), then dispatches
full.yml on the public main and records it in `$LEAD/notes/mirror/`
(runs.tsv; compare.tsv puts each finished run beside ctier's rc on the
same private commit). A run that ends in failure is recorded as ctier's
failed runs are (task #1563, with ctier.sh's helpers): the failed jobs'
logs (`gh run view --log-failed`) in keep/PRIVATE10/, FAIL-PRIVATE10.txt,
NEW-PRIVATE10.txt, a failures.txt line naming the last passing commit
(good) and the gh run, an xw event mirror.fail, and mainbisect.sh from
the good commit (MAINBISECT=0 turns it off). It runs a week beside host 4's ctier; an ADR then
decides whether host 4's run retires. publish.sh and its test
(publish_auto_test.sh) live in the untracked xo-publish-tools directory.
Last verified: 2026-12-05.

Since the sync pushes main and never a tag, a version cut reaches the
mirror before its tag: gate.yml sets `XO_GATE_NEED_RELEASE_TAG=prev`, so
TestStdChecks' deprecate-before-remove check compares with the newest
release tag HEAD descends from until the owner pushes the new one (task
#2290, gotchas/public-gate-version-cut-no-tag.md); private gates keep
`1` (gatelib `gate_release_tag_mode`). Last verified: 2026-12-15.

## How it works without our hosts

- **Seed, no bucket, no secret.** Seeds live in a private S3 bucket
  (decision 0249) that public CI must not reach. A job downloads the
  public release named by xo-setup's `seed` input (default v0.60.0 since
  2026-12-08, task #1803; full.yml's `seed` input the same), checks it
  against the release's SHA256SUMS, and sets `XO_SEED` to its `bin/xo`
  (the tarball holds `xo-vV-OS-ARCH/bin/xo`, checked 2026-12-01). The
  pin follows the newest public release, not the newest seed: 0.59.x had
  no public archives, and main moved to a 0.59 prelude (Proc.ignore)
  that v0.58.0 could not check, so gate.yml and full.yml were red from
  2026-12-06 to 2026-12-08. repotest TestPublicCISeedIsLatestRelease
  fails until both defaults name CHANGELOG.md's newest `## vX.Y.Z`
  heading, so the commit that records a release (the heading) bumps the
  pin with it. Last verified: 2026-12-08.
- **The push gate's steps.** `gate_required_steps` in
  `scripts/gatelib/gatelib.sh` reads only the changed paths and the tree
  (checked 2026-12-01 with an empty HOME: `compiler/ssa/opt.xo` and
  `std/json.xo` gave `selfbuild seedbuild`, README.md gave nothing), so the
  `needs` job runs the same rule pushq.sh uses, against the PR's base.
- **Rotations without a state file.** racelong.sh and fuzzrot.sh keep
  their place in `~/xo-lead/xw/sched/*.state`. A workflow has no state, so
  the run number picks the slice: units `[(run-1)*N, run*N)` modulo the
  list, and fuzz seeds from `1000000 + run*10000`. Two differences from
  the host scripts: a unit the budget skipped waits a full turn, and a
  fuzz run over 10000 seeds would overlap the next run's range.
- **Failures.** A failed job keeps its log as an artifact (7 to 14 days)
  and writes the failing units to the job summary. Nothing files an xw
  task yet (see Next steps).

## Runner minutes per run

Measured figures come from our hosts; runner figures are estimates
(unverified until a workflow runs). Host 2 has 18 CPUs (`stdproven
racelong-r1: 1f097d40b75, Linux aarch64, 18 CPUs`); a standard runner has
4 vCPUs (3 on macos-15), so CPU-bound parallel work is estimated at 3 to
4.5 times host 2's time, serial work at about the same. Each job also pays
about 6 minutes of setup (checkout, setup-go, apt clang, the seed, a cold
`xobuild`), estimated.

| Workflow job | Measured on our hosts | Estimate a run on a runner |
|---|---|---|
| gate: needs | under 1 s (gatelib) | 1 min |
| gate: repo only (scripts, docs) | repo 68 to 71 s (l1092, l1099, l1100 gate logs) | 8 to 12 min |
| gate: closure change | repo 70 s, selfbuild 31 to 44 s, smoke 12 to 15 s, seedbuild 45 to 57 s (same logs) | 15 to 25 min |
| postsubmit: small | mainsmall lease median 29.4 min, max 45.5 (xw jobs, 21 leases, 7 days to 2026-12-01) | 100 to 140 min |
| postsubmit: short | hourly lease median 50.9 min, max 72.9 (xw jobs, 17 leases, 7 days) | 160 to 240 min |
| postsubmit: wasm | not measured here (mainwasm, daily on host 2) | unmeasured; timeouts 80 + 60 min |
| postsubmit: darwin | maindarwin job median 2.4 min (xw jobs, 7 runs) | 8 to 12 min (macOS) |
| racelong: one slice | budget 40 min on host 2 (racelong.sh) | up to 186 min (180 min budget), plus 20 to 40 min for a race runtime build on a cache miss |
| fuzzrot: one platform | 15 min a module (fuzzrot.sh) | about 66 min (4 x 15 plus setup) |

Per day, at main's push rate (commits a day for the 7 days to 2026-12-01:
114, 14, 11, 26, 82, 101, 33; median 33):

| Workflow | Runs a day | Runner minutes a day (estimate) |
|---|---|---|
| gate | one a pull request: 11 to 114 | 300 to 2,900 (at 20 min a closure gate, 10 for the rest) |
| postsubmit | 2 | about 600 to 800, of which 16 to 24 macOS |
| racelong | 4 x 4 platforms | up to 3,000, of which up to 750 macOS |
| fuzzrot | 4 x 2 platforms | about 530 |
| total | | about 4,400 to 7,200 |

Cost: standard GitHub-hosted runners (including ubuntu-24.04-arm and
macos-15) are free for public repositories, with a concurrency limit per
plan (about 20 jobs, 5 of them macOS, on the free organization plan) and a
6 hour job limit. Unverified: from GitHub's documentation as last read,
not checked against the xo-lang organization's plan; check
https://docs.github.com/en/actions/concepts/runners/github-hosted-runners
before this lands. The busiest moment (4 racelong slices, 2 fuzz jobs and
a few gates) stays under 20 jobs; macOS is 1 job at a time.

## What stays on our hosts

- **Timing.** `xo bench --ab` on host 1, callgrind instruction counts,
  identity checks, the amd64 sample: shared runners vary too much for a
  speed claim (decision 0340).
- **The full suites.** internal/llvm and internal/arm64 in full, cmd/xo,
  corpora-all, the full fixed point (hourly.sh's second half, about 3 GB
  of outputs a run) and the 12 hour full tier: a 4 CPU, 16 GB runner
  would need 2 to 4 hours a suite and OOM risk on the llvm goldens (#1094:
  clang peaks at 0.95 to 1.44 GB a golden).
- **Seeds and releases.** seed-cut.sh and seed-upload.sh (the private
  bucket), release builds, Windows code signing (Azure keys in the Mac's
  keychain), darwin signing.
- **The agents' push queue.** pushq.sh and offload-gate.sh stay the gate
  for direct pushes to main; gate.yml adds the same check for outside pull
  requests. Whether gate.yml becomes required for agents' pushes is the
  owner's call.
- **windows/arm64, FreeBSD, riscv64** (the VM and hosts), xo-ai model runs,
  stress runs and Proven evidence commits, the IR manifest cache, and xw
  (private repository).

## Open questions for the owner

1. Answered 2026-12-03 (#628): gate only, measured a week.
2. Answered 2026-12-03 (#628): ci.yml removed.
3. Do racelong and fuzzrot keep running on hosts 2 and 3 too, or move to
   the runners (the runners would then carry their own state, see Next
   steps)?
4. Seed pin: seed-cut.sh bumps xo-setup's `seed` input, or each seed cut
   comes with a public release?

## Next steps

1. With the owner's OK to push the branch to xo-lang/xo: run each
   workflow once by `workflow_dispatch` (`gh workflow run racelong.yml
   --ref l1109`), record the measured minutes here in place of the
   estimates.
2. Failures into xw: an xw schedule job that reads `gh run list
   --workflow racelong.yml --json conclusion,url` once a day and files a
   bug task per failed run (an xw-1 task).
3. Rotation state on the runners: keep the place in a small file in the
   Actions cache (`actions/cache` keyed by run number, restored by
   prefix) so a skipped unit goes first next time, as racelong.sh does.
4. Windows race units: a linux job that builds the windows-amd64 race
   runtime with MinGW-w64 (race-runtime.sh windows-amd64) and passes it to
   the windows job as an artifact.

Last verified: 2026-12-03.

## Watching the runs (task #2004, 2026-12-11)

The xw schedule job ciwatch (`scripts/lead/ciwatch.sh`, every 3 hours) reads the public runs of gate.yml, full.yml and windows.yml. For each failed run it files one xw bug task per distinct failing test, keyed `ci:WORKFLOW:JOB:TEST` and deduped against open tasks:

- windows.yml and the compiler and backend packages go to xo-lang-1;
- std and CI setup failures go to xo-lang-2, one task for many jobs failing with the same error;
- anything else goes to the lead.

A run dispatched at a commit the mirror does not have yet (checkout's "not our ref", or the check job's "is not on xo-lang/xo yet") files no task (task #2014); full.yml's and windows.yml's first job now refuses such a sha once, before any checkout (task #2013). It raises a sched-failed alert when full.yml has not passed in 24 hours. Each run's failed log is kept under `~/xo-lead/notes/ciwatch/`. Last verified: 2026-12-11.
