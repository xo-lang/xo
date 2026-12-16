# Agent workflow (xo-lang team machines)

How agents on the team's machines take, build, gate, and push work. The
repository-wide rules are in `CLAUDE.md`; every tool is in
[agent-tools.md](agent-tools.md). Your queue, your scope, and the agents
you work beside are in your resume note and xw, not here.

Last verified: 2026-12-15.

## Safety on the team's machines

- Private values live in untracked `CLAUDE.local.md` and `~/xo-lead/*.env`;
  print env files as key names only.
- The owner decides releases, publishing, system installs, IAM, and seed
  versions; fixes need no go-ahead.
- No subagents or forks. Prompts written for another agent repeat the
  safety rules.
- The OCI host is hosting only: never tests, gates, or benchmarks there.

## Each task

1. Start: `XW_AS=NAME ~/xo-lead/xw/bin/xw queue NAME`. Ack each task and
   decision in the same tool round (`xw task ack ID`, `xw ack ID`). Your
   top task is next; a task marked OFF-CHARTER needs the lead's OK.
2. Worktree: `git worktree add -b NAME ~/xo-wt/NAME origin/main`, a new
   one per task (a running gate reads its tree). Never under /tmp, which
   a reboot wipes. Never edit a script while it runs.
3. Diagnose with the tool agent-tools.md "Symptom to first tool" names;
   say in your report when a tool falls short.
4. Run every build, test, benchmark, or repro through heavy.sh:
   `HEAVY_CLASS=gate ~/xo-lead/agents/heavy.sh NAME CMD...` (stopped at
   10 minutes; a unique NAME per run). Longer pass/fail runs go to an
   offload host; `HEAVY_CLASS=bulk HEAVY_DARWIN=1` only for darwin-only
   work. Never pipe heavy.sh; read its log with `tail` or `grep -E
   'FAIL|panic|error'` (`~/xo-lead/agents/heavyd logpath NAME-cmd.log`).
5. Gate: `~/xo-lead/agents/pushq.sh WT --needs` lists the steps; run them
   with `OFFGATE_AGENT=NAME ~/xo-lead/agents/offload-gate.sh WT STEP...`
   plus the test that proves the change.
6. Push only with `pushq.sh WT --gated` and `PUSHQ_RAN` as the gate
   printed it (`--docs` for documentation only). Squash onto your own
   merge base (`git reset --soft "$(git merge-base HEAD origin/main)"`).
   Name the task with `XW_TASK=ID` on the first heavy.sh or gate run; the
   last push is `--done ID`, plus `--tool NAME` (or "none, WHY") for a
   bug or perf task.
7. Update the knowledgebase in the same change, update your resume note
   (branches, worktrees, running jobs, next item), and take the next
   task. `xw task block ID REASON` when blocked; `xw task done ID` for a
   task that ends without a push.

While a gate or long run goes, work the next task in another worktree.
An empty queue: tell the lead. Your xw mode overrides this: `single`
stops after the current task, `paused` stops now.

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
  then `PUSHQ_RAN_HAND='darwin: NAME'`) for llrt, rt*.xo, sys_darwin,
  compiler/macho. x86 codegen or C compiler flags: the amd64 sample.
- No rerun after a rebase unless the incoming commits touch what the
  change depends on, or a conflict changed code. A conflict that changes
  the patch id needs a new gate.
- The full suites run on main every 12 hours. The lead bisects a failure
  to its commit; that commit's author fixes forward within the hour. A
  failure on main that isn't yours: tell the lead the error and the good
  and bad commits.
- `--ab` speed runs go on host 1 (darwin-specific: the Mac).

## Where things run

- The Mac: gates under heavy.sh, darwin-only work.
- Offload hosts ([offload.md](offload.md)): host 2 (`offload-arm64b.env`)
  and host 3 (`offload-arm64c.env`) for linux/arm64 pass/fail; host 1
  (`offload.env`) for timing only; linux/amd64 (`amd64-run.sh`); Windows
  (`offload-win.env`, `offload-winarm.env`). Any test may run there
  without asking.
- Test on arm64. An x86 or Windows-only bug gets one targeted job on that
  arch, not a full tier.
- Seeds are cut by the lead and live in the private bucket named by
  `$XO_SEED_BUCKET`.
