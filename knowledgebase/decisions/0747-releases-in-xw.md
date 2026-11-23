# 0747: Releases in xw: release steps as plugin job types on the 0735 runner

Status: Accepted (owner, 2026-11-22, xw decision #291; task #728, xw decision #290). The owner's two answers: notarization is its own step (a release.sh flag that skips signing), and darwin/amd64 verify is a `hand` step until the owner's laptop has a runner (a runner there is a system install, the owner's call later).

Extends [0658](0658-agent-work-system.md). Builds on
[0732](0732-one-scheduler.md) (a generic core, Xo as its first plugin),
[0733](0733-workstream-planner.md) (planning a batch) and
[0735](0735-workstream-control-plane.md) (the runner, results, detail).

## Context

A release today is a chain the lead drives by hand from the runbook in
toolchain.md "Versions and releases" (steps 1 to 7):

1. the version commit and tag; `publish.sh prepare` (into ../xo-publish);
   the browser-memory row amended into the version commit
   (gotchas/release-kit-ordering.md);
2. the cold build, rel-final: `scripts/release.sh VERSION` in
   ../xo-publish on the Mac (heavy.sh bulk, 20 GB cap, Docker up,
   release-win.env sourced);
3. signing and notarization of the darwin archives
   (scripts/sign-macos.sh);
4. `scripts/release-verify.sh ARCHIVE` on each of the six platforms
   (darwin/arm64, darwin/amd64, linux/arm64, linux/amd64, windows/amd64,
   windows/arm64);
5. the release notes, checked by scripts/release-notes-check.py;
6. the site batch (the release pages, sync-content.py, the site checks);
7. the owner's steps: `publish.sh push`, `scripts/release-publish.sh TAG
   DIST NOTES.md`, the site push; then the lead's `seed-hosts.sh` and the
   release-vs-go comparison.

Each step is started by hand, its log read by hand, and a failure found
late reruns steps whose inputs did not change. 0.55.1 shows the cost:
prepare 1 ran 1,542 s of filter-repo and about 29 more minutes of checks
before it failed its tag check (task #727), and nothing recorded which
later steps that failure invalidated. xw already runs batches (0733) on
runners (0735) and keeps their verdicts and detail; a release is one
more batch.

Decision #290 (owner via the lead, 2026-11-22): build it as plugin job
types on the 0735 runner, not as new core code.

## Decision

### The release is a batch of the Xo plugin

The Xo plugin gains a `release` batch. Each step is a job type, as gate
and tier steps are (0732: command template, needs, shard, machine kind,
result parser, detail globs). The scripts stay as they are; a job type
wraps one.

| Step | Job type wraps | Runs on | Needs | Output kept |
|---|---|---|---|---|
| prepare | version checks (the three VERSION files, the CHANGELOG section, the browser-memory ok row), the tag, `publish.sh prepare` | the Mac | the version commit | published HEAD, last-prepare.txt |
| build | `release.sh VERSION` in the published tree (rel-final, cold) | the Mac (darwin, 20 GB, Docker) | prepare | dist/ and SHA256SUMS |
| notarize | `sign-macos.sh` on the darwin archives | the Mac | build | the notarized archives, the submission ids |
| verify | `release-verify.sh ARCHIVE`, sharded by platform (6) | each platform's machine kind; the archive sent with run-job --put | notarize (darwin), build (the others) | each shard's verdict and detail |
| notes | `release-notes-check.py NOTES VERSION PREV` | the Mac | prepare | the checked notes |
| site | the site batch for VERSION | an offload host (sync-content is a long job) | notes, verify | the site branch revision |
| push, publish, site-push | `publish.sh push`, `release-publish.sh`, the site push | **never run by xw** (owner steps) | every step above | detected, below |
| after | `seed-hosts.sh`, release-vs-go | the lead's hosts | publish | their results files |

### Commands

`xw release` is an alias the plugin declares for its batch, so the core
has no release command:

- `xw release plan VERSION`: every step with its state (done, stale,
  runnable, waiting on a step, owner), its predicted time from history
  (0733), its machine, and the next runnable steps. Read only.
- `xw release run STEP` (or `run` alone: every runnable agent step):
  starts the step's jobs as any batch does, returns a run id at once,
  and sends the xw message at the end (verdict, failing lines, next
  action).
- `xw release status [VERSION]`: one table, as `xw tier show` gives for
  a tier: each step's verdict, time, peak, host, run id and log, and for
  the owner steps the one-line command to run.

### Inputs decide what is stale

Each step's result is stored with the key of its inputs (the version
commit, the published HEAD, the SHA256SUMS of dist, the notes file's
hash), as the golden pass keys of 0737 do. A step whose inputs changed
is `stale` and runs again; a step whose key matches its last pass is
done and is not rerun. A failed prepare therefore invalidates build,
notarize and verify, and a notes fix invalidates only notes and site.

### Owner steps

The owner decides publishing (CLAUDE.md safety rules), and publish.sh
push and release-publish.sh refuse to run without a terminal. xw never
runs them: the step shows its command, one line, in `plan` and
`status`, and the plugin's check marks it done from what it can see
(the tag on xo-lang/xo by `git ls-remote`, the GitHub Release by `gh
release view`, the site's commit), so the owner never types an xw
command. Once they are done, the `after` steps become runnable for the
lead.

### What the core gains

Two generic pieces, both data that the second plugin sketch of 0732
needs too (a "deploy after approval" step, and "rebuild only when the
image's inputs changed"):

- a step kind `hand`: shown, never run, done when its check passes;
- a per step input key, kept with its result.

Nothing in the core names a release, a tag, xo-publish or a platform.

## As built

Slice 1 (task #728, 2026-11-22), workstream release.xo:

- The commands are `xw rel plan VERSION` and `xw rel status VERSION`:
  `xw release ID` already ends a push hold (pushq.sh names it), and a
  command cannot take both an argument and subcommands. Both are read
  only and need no server.
- The step table is data: `~/xo-lead/xw-release-steps.txt` when it
  exists, else the built-in one, one step a line, `STEP KIND NEEDS
  MACHINE | COMMAND` (KIND agent, hand or owner; NEEDS a comma list,
  `-`, or a prefix ending in `*`; `{V}` the version). Built in: bmem
  (browser-memory.sh --record), prepare, final, notarize, six verify
  steps (darwin-amd64 hand), notes, site, then push, publish and
  site-push (owner: their command is shown, never run). The after steps
  come in slice 3.
- A step's state comes from its heavy.sh log, named
  `agents/lead-relVV-STEP-cmd.log` with VV the version's digits (0.55.1:
  `lead-rel0551-final-cmd.log`, as its final and notarize jobs were
  named). Until slice 2 runs the steps, a job outside that name is not
  seen: 0.55.1's prepare and verify jobs were named otherwise.
- Stale is by time until the input keys of slice 2: a pass is stale when
  a step it needs passed again after it started, or is stale itself.
- The predicted time is the newest earlier release's pass of the same
  step (another VV's log).

Slice 2 (task #728, 2026-11-22, workstream 9a3b618), release.xo and main.xo:

- `xw rel run VERSION [STEP...] [--dry] [--force]` starts agent steps
  detached under heavy.sh (bulk, darwin) as `lead-relVV-STEP`, so slice
  1's status reads them and heavy.sh's end brings the usual xw job
  message; it returns at once. With no STEP it starts every agent step
  that is runnable, or stale with its needs done. A named owner or hand
  step is refused with its command, a running one with its log, and one
  whose needs are not done unless `--force`. Exit 0 all started, 1 one
  refused, 2 usage.
- Each step runs with bash in the release dir,
  `~/xo-lead/notes/xo-publish/release-VERSION`, where the lead keeps the
  release's scripts; the built-in table runs `bash STEP.sh` there for
  every agent and hand step, so a release is its dir of step scripts.
  The table line gains `[in=SPEC;SPEC...] [HEAVY_X=V...]` before the
  `|`, and `{D}` is the release dir.
- Input keys: `in=` names `file:PATH` (its sha256) or `git:DIR@REF` (the
  commit); `xw rel run` writes them to `{D}/.xw/STEP.key` when the step
  starts, and plan and status mark a pass stale ("input SPEC") when a
  value changed since. Built in: bmem and prepare key the `v{V}` tag,
  final and notarize `public-tag.txt`, verify `dist/SHA256SUMS`, notes
  and site `NOTES.md`. Stale by time stays for the needs.
- Bug fix: heavy.sh appends a rerun to the same log, and the state was
  read from the first run in it; it now reads the last start line on
  (test "release rows read the newest run ...").

Slice 3 (task #728, 2026-11-22, workstream bf7fb5a), release.xo and main.xo:

- Owner and hand steps carry a read-only check, `| check: COMMAND` after
  the command, run with bash in the release dir; exit 0 marks the step
  done, so the owner never types an xw command. Built in: push checks the
  tag on xo-lang/xo (`git ls-remote --exit-code`), publish the GitHub
  Release (`gh release view`), site-push the version on
  xolang.dev/releases/, and verify-darwin-amd64 (the laptop) a line
  `verify: PASS` in `{D}/verify-darwin-amd64.txt`, the verdict copied
  back from the laptop.
- A check runs in plan, status and run only once the step's needs are
  done. A pass is kept in `{D}/.xw/STEP.checked` and never run again; a
  failure in `.xw/STEP.tried`, tried again after an hour, so GitHub is
  asked at most once an hour a step. `--recheck` checks now.
- The after steps: after-seed (mac) and after-vs-go (offload), agent
  steps that need site-push, run as `bash after-seed.sh` and `bash
  after-vs-go.sh` in the release dir (seed-hosts.sh, release-vs-go).
  With them the table covers the runbook; its manual commands retire
  once 0.56 has run through `xw rel`.

## Consequences

- The lead stops driving releases by hand. The runbook in toolchain.md
  becomes the plugin's step table, and the runbook stays as the
  description of what each step checks.
- release.sh's notarization moves to its own step (a flag on release.sh
  that skips signing), so a notarization failure does not rebuild
  (owner, xw decision #291).
- Verify needs a runner on every platform's machine: today linux/arm64,
  linux/amd64 and the Windows lanes. darwin/amd64 is the owner's laptop,
  so its shard is a `hand` step until that machine has a runner (owner,
  xw decision #291; a runner there is a system install, the owner's
  call).
- The 0.55.1 publish is not changed: the SQLite window (0734) and #600
  come first (decision #290), and this ADR's slices follow them.
- Migration in three slices: (1) `plan` and `status`, read only, built
  from the existing heavy.sh logs and results; (2) the agent steps run
  through xw; (3) the hand steps' checks and the `after` steps, after
  which the runbook's manual commands are retired.

## Alternatives

- **One release script that runs every step.** No placement on the
  verify hosts, no resume after a failure, and no record of what a
  failure invalidated; it repeats what 0733's batches already do.
- **A release module in the core.** Rejected by decision #290 and by
  0732's boundary test: a release field on jobs, or a tag in core code,
  is the misplaced boundary 0732 names.
- **GitHub Actions or another CI.** CI is retired (decision 0423), the
  builds need the Mac's signing identity and Docker, and the private
  checkout must not leave our hosts.
- **xw running the owner steps with stored keys.** The owner decides
  publishing; a key held by xw would let an agent publish.
