# Agent workflow (xo-lang team machines)

The one page to read before your first task in a session: how agents on
the team's machines take, build, test, gate, and push work, and which
tool answers which symptom. The repository-wide rules are in
`CLAUDE.md`; the detail behind each tool is in the topic files that
[agent-tools.md](agent-tools.md) indexes. Your queue, your scope, and the
agents you work beside are in your resume note and xw, not here.

Last verified: 2026-12-20.

## Safety on the team's machines

- Private values live in untracked `CLAUDE.local.md` and `~/xo-lead/*.env`;
  print env files as key names only.
- The owner decides releases, publishing, system installs, IAM, and seed
  versions; fixes need no go-ahead.
- No subagents or forks. Prompts written for another agent repeat the
  safety rules.
- The OCI host is hosting only: never tests, gates, or benchmarks there.
- Output that can be large (a check, test, or log of a whole tree) goes to a
  file first; read it with `head`, `grep`, or `wc`. A 4.9 MB `xo check` report
  read whole ended an agent's session past its context (2026-12-19);
  `xo check` now prints the first 200 diagnostics unless `--all`.

## Each task

1. Start: `XW_AS=NAME ~/xo-lead/xw/bin/xw queue NAME`. Ack each task and
   decision in the same tool round (`xw task ack ID`, `xw ack ID`). Your
   top task is next; a task marked OFF-CHARTER needs the lead's OK.
2. Worktree: `git worktree add -b NAME ~/xo-wt/NAME origin/main`, a new
   one per task (a running gate reads its tree). Never under /tmp, which
   a reboot wipes. Never edit a script while it runs.
3. Find code with `xo def NAME`, `xo refs NAME`, `xo type FILE:LINE:COL`,
   `xo doc NAME`, `xo symbols`, `xo query` before grep. Diagnose with the
   tool "Symptom to first tool" below names; say in your report when a
   tool falls short.
4. Build with `go run ./scripts/xobuild` (a compiler edit's type errors
   without a build: `scripts/xocheck`). Run every build, test, benchmark,
   or repro through heavy.sh: `HEAVY_CLASS=gate ~/xo-lead/agents/heavy.sh
   NAME CMD...` (stopped at 10 minutes; a new NAME per run). When it ends
   it prints `exit N`, its log's path and the log's last 20 lines: read
   that. Never pipe a heavy.sh run (ccguard refuses it). To read a job's
   log, first `heavy.sh --show NAME [PATTERN]` (decision #949): one
   non-blocking read of the newest run, its exit, duration and log path
   (or "running since", or "gone (PID N)" if the wrapper died), then
   PATTERN's lines (`grep -E`) or a summary;
   `heavy.sh --show NAME PATTERN | head` is allowed. Open the log
   (`~/xo-lead/logs/YYYY-MM/NAME-cmd.log`) only past that. A long job: start it
   with the harness's background run or, to survive a harness restart,
   `heavy.sh --detach NAME CMD...` (also while queued). Act on the xw
   message its end brings, or use `heavy.sh --wait NAME`. Longer pass/fail
   runs go to an offload host; `HEAVY_CLASS=bulk HEAVY_DARWIN=1` only for
   darwin-only work.
5. Prove a bug fix's test fails before the fix with a build of the old
   code (`XO_CLI_STALE_OK=1`, a private `XO_BACKEND_CACHE_DIR` and
   `XO_CACHE_HOME`), and run it on every backend the change reaches.
   Before the fix, list every place the same bug can occur (every caller
   of the faulty helper, every writer of the same format, every backend
   and target with the same code path), check each, and fix or name each
   in the commit message (owner decision #957: the #2413 header sweep
   found a second injection this way).
6. Gate: `~/xo-lead/agents/pushq.sh WT --needs` lists the steps. If it
   lists `targetbr`, run the local sweep it prints on stderr under
   heavy.sh before offloading. Keep `XO_TARGETBR_SWEEP=1` and the
   worktree's `XO_CLI`: without the sweep flag both tests skip. Run
   `go test -run TestStdChecks ./cmd/xo` and `go test ./internal/repotest`
   locally first (both fail fast on the host), then the steps with
   `OFFGATE_AGENT=NAME ~/xo-lead/agents/offload-gate.sh WT STEP...` plus
   the test that proves the change.
7. Push only with `pushq.sh WT --gated` and `PUSHQ_RAN` as the gate
   printed it (`--docs` for documentation only). Squash onto your own
   merge base (`git reset --soft "$(git merge-base HEAD origin/main)"`).
   Name the task with `XW_TASK=ID` on the first heavy.sh or gate run; the
   last push is `--done ID`, plus `--tool NAME` (or "none, WHY") for a
   bug or perf task.
8. Update the knowledgebase in the same change (a syntax or semantics
   change: spec/core.md and a line in spec/changes.md, decision 0830),
   update your resume note
   (branches, worktrees, running jobs, next item), and take the next
   task. `xw task block ID REASON` when blocked; `xw task done ID` for a
   task that ends without a push.

While a gate or long run goes, work the next task in another worktree.
An empty queue: tell the lead. Your xw mode overrides this: `single`
stops after the current task, `paused` stops now.

## Symptom to first tool

Reach for the row's tool first; a hand made diagnostic (a DIAG build,
ad hoc counters, println) only when it falls short, and say which tool
you used and, if none, why. A missing tool is an xw task.
`xw task start ID --kind memory|perf|hang|miscompile|flaky|evidence`
prints the rows for a kind. Each row's next step:
[tools/symptoms.md](tools/symptoms.md).

- Wrong output or a miscompile: `xo dev bisect-pass DIR` (`--backend=llvm`), `XO_PASSES=-name`, `XO_LOWER=-name`; inside xo itself `scripts/bisect-pass-self.sh`.
- A fault that skips a `defer` or misses a landing: `xo dev dump ssa --stage=build|unwind|landings|cleanup|rc FILE` (the SSA after each unwind stage), `xo dev dump asm --ssa=inline FILE` (after inlining), `XO_INLINE_REPORT=PREFIX` (what was inlined and why not).
- Fails on main, worked before: `scripts/bisect.sh`.
- Fails on one host only: observe it on that host first ([debugging](tools/debugging.md)).
- Flaky golden or nondeterministic build: `xo dev repeat DIR`; a rare failure: `stdproven stress` and `race` on the offload hosts.
- Hang or deadlock: `xo debug -p PID --batch -c tasks`.
- A native program died on a hardware fault: its crash report, `xo dev symbolize`.
- A leak at exit, a use after free, an overrun: `xo run --check=all .`, `xo test --check=all ./...`.
- Resident size larger than the heap explains: `XO_HEAPSTATS=maps PROGRAM`.
- Memory grows: `xo prof http://HOST/debug/heap`, else `XO_PROF=heap` snapshots and `go tool pprof -base`.
- Too slow: `XO_PROF=cpu`, callgrind; only `xo bench --ab` proves a speedup.
- A slow build: `xo build --phase-times`; a hot loop slower than its code: `xo dev spills`.
- Where a linux run's time goes: `go run ./scripts/proctime -- CMD`; slow on one linux host: `perf record` there.
- Metal engine slower than another: `XO_METAL_CBLOG=1`.
- Leftover or stuck processes on the Mac: `python3 scripts/lead/rogueproc.py` (reports only).

## Reporting

- Reports to the lead: at most 5 lines (result, block, or decision),
  details in a file under `~/xo-lead/notes/NAME/`. No status messages:
  xw records jobs, gates, and pushes.
- No polling, no sleeps, no waits: start a job, work on, and act on the
  xw message its end brings.
- Decisions, owner questions, and new work go through xw (`xw decide`,
  `xw ask`, `xw task add`), not only a message or a note.
- Before saying a tool missed something, rerun it and count its whole
  output (`| wc -l`).

## Gates and pushes

- A push outside xo's closure (what `xo build --list-inputs` names for
  compiler/xo) gates on the module's own tests and stdchecks.
- A push inside the closure (compiler/ except macho, wasm, and
  `_test.xo`; std/native; std/llrt) adds `selfbuild` and `seedbuild`.
- pushq adds the rest and refuses without them: `codegen` for
  compiler/ssa, arm64, llvm; `wasm` for std/native/llrt and rt*.xo;
  `darwin` (`HEAVY_CLASS=gate heavy.sh NAME bash WT/scripts/gatelib/darwin-step.sh WT`,
  then `PUSHQ_RAN_HAND='darwin: NAME'`) for any std/native .xo file,
  compiler/macho; `amd64` (`~/xo-lead/agents/amd64-run.sh REV NAME all`,
  then `PUSHQ_RAN_HAND='amd64: NAME'`) for compiler/arm64/x86*.xo, the
  x86 emitter (task #2440). C compiler flags: the amd64 sample.
- No rerun after a rebase unless the incoming commits touch what the
  change depends on, or a conflict changed code. A conflict that changes
  the patch id needs a new gate.
- The full suites run on main every 12 hours. The lead bisects a failure
  to its commit; that commit's author fixes forward within the hour. A
  failure on main that isn't yours: tell the lead the error and the good
  and bad commits.
- `--ab` speed runs go on an exclusive lease on `pass2`/`pass3`/`pass4`
  (default `offload-arm64b.env`; darwin-specific: the Mac).

## Where things run

- The Mac: gates under heavy.sh, darwin-only work.
- Offload hosts ([offload.md](offload.md)): physical hosts 1 (`offload.env` /
  `arm64`) and 2 were decommissioned on 2026-12-20; `pass2`
  (`offload-arm64b.env`, `xo-host5`, port 2235), `pass3`
  (`offload-arm64c.env`, `xo-host3`, port 2233), and `pass4`
  (`offload-arm64d.env`, `xo-host4`, port 2234) are 3 identical Visor
  sandboxes on the Mac (8 vCPU / 28 GiB sparse RAM / 250 GiB sparse `/work`
  each, saved Visor image `xo-host`, kept alive by `launchd` `KeepAlive` via
  `visor-host-run.sh`, no Docker). Also linux/amd64 (`amd64-run.sh`,
  `offload-amd64.env`) and Windows (`offload-win.env`, `offload-winarm.env`).
  Any test may run there without asking.
- Test on arm64. An x86 or Windows-only bug gets one targeted job on that
  arch, not a full tier.
- Seeds are cut by the lead and live in the private bucket named by
  `$XO_SEED_BUCKET`.
