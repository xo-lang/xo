# xw: status, work queue, claims, ccguard

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## xw basics

- Since 2026-12-23 xw is a new program (repository xo-lang/xw) on a hosted
  server ([0838](../../decisions/0838-xw-is-its-own-program.md)); the
  first one (ADR 0658, xo-lang/workstream) is stopped. Run
  `XW_AS=NAME ~/xo-lead/xw/bin/xw ...`; the token is
  `~/.config/xw/tokens/NAME` (never print it). `xw --help` and
  `xw COMMAND --help` name every command.
- `bin/xw` is a script around the program (`bin/xw-new`) that keeps older
  command forms working and answers what this machine's scripts ask. It
  goes live only through `~/xo-lead/xw/switch/install.sh`.
- Gone, nothing used them: `xw plan`, `window`, `rel`, `host`, `runs`,
  `run`, `result`, `digest`, `releases`, `activity`, `tier`, `restart`,
  `restarts`, `snooze`, `std`, `task kind`, `task shipped`, `msg wait`.
- A down xw never fails heavy.sh, pushq or offload-gate. Last verified:
  2026-12-23.

## Tasks

- `xw queue [NAME]`: open tasks in order. `xw task add AGENT TITLE`,
  `show ID`, `title ID TEXT`, `move`, `goal`, `ack|start|gate|push|done ID`,
  `block ID REASON`, `drop ID`, `park ID`, `queue ID` (back to the queue);
  leads also `assign` and `ok` (a task outside its agent's goals).
- Agents call only `xw task ack` and `xw task block` (and `done` with no
  push); the tools mark the rest, detached (xwhook.sh xw_task_bind,
  xw_task_of, xw_task_mark, xw_task_push; xwhook_test.sh,
  pushq_prelane_test.sh):
  - `XW_TASK=ID` on heavy.sh or offload-gate.sh binds the task to the
    worktree (git dir's xw-task file) and marks it started;
    offload-gate.sh then marks gate.
  - `PUSHQ_TASK=ID` (or the bound task) records the push; one part of a
    longer task (`PUSHQ_PARTIAL=1`) leaves the task as it is.
  - `pushq.sh WT --gated --done ID` (or `--docs --done ID`) marks push
    then done. A bug or perf task needs `--tool NAME` or
    `PUSHQ_TOOL=NAME` ("none, WHY" if none helped), else exit 2
    (pushq_done_tool_test.sh).
- Blocked on the owner: ask with `xw ask --task ID ...`; a task blocked on
  an open question raises no alert.
- `xw isdone TERM...` before assigning: 21 days of main commits, tasks,
  decisions, questions and knowledgebase decisions holding every term.
  Last verified: 2026-12-23.

## Sessions, decisions, questions

- `xw register NAME` makes a session an agent's, once; messages, new
  tasks, decisions and job ends then come to it by themselves (`xw inbox`
  shows them all). `xw sessions` lists the sessions.
- `xw ack ID` each decision the round you read it. Leads decide with
  `xw decide`; `xw decisions` lists them.
- Questions only via xw, never SendMessage or notes:
  `xw ask --options "A | B | C" --recommend N [--for owner|lead] TEXT`;
  `xw asks` lists open ones; `xw answer ID N` or `xw answer ID TEXT`
  (`--from-owner` for the owner's words).
- `xw search WORDS`: tasks, decisions and questions holding every word.
  Knowledgebase files and notes are not in it: use `git grep`.
  Last verified: 2026-12-23.

## Reports

- `xw status`, `xw goal list`, `xw agent list` (what each agent is for).
- `xw jobs [NAME] --since 2h` (or `xw job list`): what ran, waited and
  ended; `xw job show NAME`; `xw pushes --since 24h`.
- `xw gates [NAME] --since 24h` (or `xw job steps`): steps and tests with
  time, memory and what failed; `--test NAME` for one test.
- `xw job usual WORK`: how long the newest runs of the same work took.
  heavy.sh and offload.sh ask it as `xw builds --predict`.
- `xw policy list [KIND]`, `get`, `log`: settings that programs read, such
  as heavyd's admission limits. Last verified: 2026-12-23.

## Alerts

- `xw alerts`: what is wrong now; an alert ends when its problem does.
  `xw alert resolve ID WHY` (leads) hides one, for a week if it returns.
- xw itself raises `untaken`, `unconfirmed`, `blocked`, `off-charter`,
  `idle`, `job-failed`, `job-waiting`, `no-runner`, `broken-check`.
- `~/xo-lead/xw/switch/watch` (launchd org.xolang.xw-watch, each minute)
  adds this team's: main and tier failures, bisect results, public CI,
  hangs, low disks, host keys, retry storms (one lease name failing over 5
  times in 30 min) and hook spool.
- Hangs: hangcheck.sh's GATE or SLOT "log quiet", unless the job's log or
  output changed lately.
- RUNAWAY: over 16 GB outside a heavy job's tree or its max_gb.
  `heavyd owner PID` prints "NAME CAPGB LIMITMIN AGEMIN" (limit 0 for
  none); a report names the job and cap, or says unknown. SPIN: over
  half a core past 20 min (45 for xo test temp binaries, 3 h for .test)
  unless a heavy job within its time limit holds it; past the limit the
  line names the job, age and limit. Last verified:
  2026-12-05.
- heavyd stops a job's leftover process group when its leader exits
  (except prefixes in ~/xo-lead/runaway-ok.txt and HEAVY_KEEP_GROUP=1),
  and when a client drops with heavy.sh's PID gone within 10 s (TERM,
  KILL; heavyd.log "client and heavy.sh pid N gone with the job
  running"); a live heavy.sh keeps it. The job log names what was kept
  and stopped. Last verified: 2026-12-02.
- [agent-rules.md](../agent-rules.md) lists each rule's home, enforcement,
  test (TestAgentRulesRegistry, internal/repotest) and schedules. New
  rules add their row in the same change. Last verified: 2026-12-23.

## Job ends, polls, log reads

- xw sends heavy.sh, gate and push ends to the session of the agent that
  started them (ADR 0702), shown at its next prompt.
- ccguard refuses a repeated status-only command within 10 minutes
  (`--status` of heavy.sh, pushq.sh or offload-gate.sh,
  `xw status|jobs|sessions`, tail/cat/head of .log, .out, .output,
  .result) and names the `--wait` forms; backgrounded ones are waits
  (scripts/lead/ccguard rules.ts checkRepeatStatus;
  ~/xo-lead/notes/ccguard-polls/SESSION.json). With
  `~/xo-lead/ccguard-retire-waits` it also refuses a bare wait (`--wait`
  or sleep); wait-then-gate chains run. Last verified: 2026-11-17.
- ccguard refuses reading a job's NAME-cmd.log (agents/ or
  logs/YYYY-MM/) before its last `=== ` line is `exit N`; read the tail
  once after the xw message. Last verified: 2026-12-05.

## Main checks

- hourly.sh's failed `go test -short` packages rerun alone
  (scripts/lead/short-rerun.sh, `-short -count=1`, 30 min, at most
  XO_SHORT_RERUN_MAX=6; not build failures). Passing alone logs
  `note: -short PKG: passes alone in DUR (full run: FIRST)` and the step
  passes; `hourly-short-HHMM.log` holds the rerun,
  `hourly-short-HHMM-full.log` the full run. One failing alone keeps
  the step red and the summary and bisect read the rerun
  (gotchas/hourly-short-red-under-load.md). Last verified: 2026-11-17.
- No host slot (rc 77): up to HOURLY_SHORT_TRIES=3 tries (`note:`), then
  `NOT RUN (-short: no host slot ...)`: no PASS or FAIL, no alert,
  hourly-last-good stays. After
  HOURLY_NOSLOT_MAX_SEC (3 h since $LEAD/hourly-last-short) it is
  `short (first: hourly: -short not run for N h: no host slot ...)`
  (hourly_noslot_test.sh). Last verified: 2026-11-24.
- A failing hourly or ctier test starts
  `mainbisect.sh --from-log LOG GOOD BAD` detached, bisecting the first
  failed top-level test over the first-parent line on host 2
  (mainbisect-remote.sh; MB_MAX points, default 9, MB_MAX_MIN, default
  120, one lease). ctier replays XO_GATE_* via MB_GATE_ENV (all but the
  golden pass ones;
  gotchas/gate-env-leaks-into-shell-tests.md). Markers:
  - MB_CONFIRM reruns (default 3) at the commit and parent: flaky is
    `MAINBISECT-FLAKE` (`error=load flake`); a package-level fail only
    is `MAINBISECT-ORDER` (`error=passes alone: order dependence or load`).
    MB_CONFIRM=0 skips confirmation.
  - A subtest not run at GOOD is pinned with XO_SELFHOST_TIER=full
    (`MAINBISECT-PINNED`, `note=not run at GOOD: sample shift...`), else
    `error=not run at GOOD`.
  - Build failures: `MAINBISECT-NOBUILD-LOG SHA` (20 lines prefixed
    `  | `; WORK/mbNAME.logs/SHA.log), never a bound;
    `MAINBISECT-SKIPPED-BETWEEN` gives a range;
    `MAINBISECT-GOOD-NOBUILD` is an `error=` event.
  - If main moved past BAD it retests there: `fixed=SHA` (no alert,
    "passes on main again from SHA") or `MAINBISECT-STILL-FAILS`
    (NAME.log.fix); MB_FIXCHECK=0 skips.
  - `bisect.done` becomes a `bisect` alert to the bad commit's owner (by
    its push, else its task) or the lead with a narrowed range. By hand: `mainbisect.sh GOOD BAD ./PKG TestName`;
    MAINBISECT=0 disables; logs in $LEAD/notes/bisect/. Last verified:
    2026-11-22.

## Push holds

- Lead: `xw hold "PATHS" REASON` (a file, `dir/`, a `*` pattern, or
  `closure`: compiler/ but macho and wasm, std/native, std/llrt and
  scripts/gatelib/xo-closure.txt's std files, as gatelib.sh
  `gate_closure_files` lists them; `_test.xo` files never count),
  `xw release ID`, `xw holds [--all]`. pushq.sh runs `xw hold-check` on
  its commits' files and refuses a held one (exit 4,
  `refused: held by xw hold #ID`). Only the lead
  passes `PUSHQ_HOLD_OK=ID[,ID]` (logged); `PUSHQ_HOLDS=0` skips; a down
  xw only adds a pushq.log note (scripts/lead/pushq_hold_test.sh). Last
  verified: 2026-11-15.
- pushq clears every gate-only setting (`OFF_*`, `OFFGATE_*`,
  `OFFLOAD_*`, `GATE_*`) at start and logs "cleared gate-only settings:
  ..." (gotchas/gate-env-leaks-into-push.md;
  scripts/lead/pushq_env_test.sh). Last verified: 2026-11-16.

## Web view

- The Work panel in Hxo shows the board. The first xw's web pages
  (127.0.0.1:7480) are gone. Last verified: 2026-12-23.

## Number claims

- `~/xo-lead/agents/adr-claim.sh SLUG WHO` (decision number),
  `~/xo-lead/agents/code-claim.sh PREFIX WHO [WHAT]` (diagnostic code;
  PREFIX `XO09`, `XO13`): read origin/main (and the read-only
  ~/xo-lead/adr-claims.txt, code-claims.txt), record the next free one
  as an xw claim (`xw claim`; `xw claims adr|code`) and print it. Last
  verified: 2026-11-20.
- Claim before writing the code into a branch; a claimed code is never
  reissued, even if its branch is dropped (toolchain 10). A code used twice
  on main fails -short (internal/repotest explainCodes,
  TestSpecListsEveryCode).

## xw preflight

`xw preflight offload|gate|batch [--jobs N] [--host HOST.env|mac] [--quiet]`
prints each check with its fix:

1. seed: warns only when main's minor (compiler/cli/core/cli.xo VERSION)
   is above the seed's; commits behind and the build time never warn;
2. Docker answers (no open DOCKER-DEAD alert);
3. host disk (warn under 30 GB, a batch refused under 15 GB);
4. main's open failures; 5. tier leases on the evidence lanes;
6. your open offload runs against OFF_MAX_QUEUED (a gone offload.sh pid
   counts as ended);
7. Mac load and free memory for runs on hosts 3 or 4 or the Mac (heavyd's
   admission limits, `xw policy get admission default`).

offload.sh and offload-gate.sh only warn; stdproven-offload.sh refuses a
`batch` or `par` run (exit 2). `XW_PREFLIGHT_OK=REASON` runs it anyway
(a preflight.override event); `XW_PREFLIGHT=0` skips. xw down or hung
(5 s bound): the run goes on. Rows: agent-rules.md. Last verified:
2026-11-16.

## Origin claims (scripts/shipped-in.sh)

- `scripts/shipped-in.sh REV...` prints each revision's first release
  tag (v*, by version) or `unreleased`, with dates. Every origin claim
  ("Shipped in:" in std/changes, "since vX" or "first in vX" in
  CHANGELOG.md, reports, Known issues, messages to the lead) comes from
  its output, never memory.
- For a behavior claim also run the commit that made the path reachable
  and use the later tag. Last verified: 2026-11-03.

## When xw is down: $LEAD/xw/DOWN

heavyd (launchd, independent of Docker) probes xw each minute
(`GET /health` only; a closed `XW_PG_PORT` is not down;
scripts/lead/heavyd/xwwatch.go). Two failed rounds write `$LEAD/xw/DOWN`
(`since=`, `why=`, `by=heavyd`), log `XW DOWN:` to heavyd.log and notify
the owner; the first pass removes it and logs `XW UP after`.
xw-cc-hook.sh prints `XW DOWN since HH:MM (...)` at prompt or
PostToolUse once per 10 minutes (`XW_DOWN_SECS`). Tell the lead; never
restart the xw server (the owner's call). `HEAVYD_XWWATCH=0` turns the
read-only watch off. Tools keep working: events spool and replay, pushq
notes the holds and `--tool` checks it skipped. Last verified:
2026-11-22.

## ccguard: the Claude Code hook

A PreToolUse hook (`scripts/lead/ccguard/`) shows "ccguard blocked
(RULE): WHY. Instead: COMMAND."; run that command, never a rewording.
It blocks:

- pkill, killall, kill by name (only `kill <PID>` you captured);
- `git stash` (commit, or `git pull --rebase --autostash`);
- heavy.sh piped or with `&` (output to /dev/null, read NAME-cmd.log,
  `heavyd logpath NAME-cmd.log`; run_in_background), or around
  offload.sh, offload-gate.sh, pushq.sh (run them directly);
- `git reset --hard` over uncommitted changes (commit, or `--soft`);
- an em-dash in a commit message, backticks in `git commit -m`
  (`git commit -F -` with a quoted heredoc);
- Edit or Write of a generated file (run its header's generator; a
  hand-written test goes in a new file);
- rm, rmdir, unlink or trash fed by `ls` (aliased `ls -F` adds `/` and
  `*`; `find DIR -maxdepth 1 -name 'PATTERN' -print`, check, `-delete`);
- git commit, amend, rebase, checkout, switch, reset, merge, pull or
  cherry-pick in a worktree with a live offload-gate.sh or pushq.sh run
  (not `--wait` or `--needs`) or heavyd gate lock (use a new worktree,
  or `--wait` under run_in_background);
- whole-file reads: Read with no `limit` of a text file over 400 lines,
  `cat` of one as the last output, `sed -n 'A,Bp' FILE` over 300 (use
  offset/limit up to 400, `sed -n` up to 300, `grep -n`, `xo def` /
  `xo doc` / `xo symbols`); images, PDFs, notebooks, piped or
  redirected output are exempt;
- the polls, waits and early log reads above.

It fails open on what it cannot parse, logs to
`~/xo-lead/notes/ccguard.log`, and runs once `~/xo-lead/ccguard-on`
exists and install.sh added it to the main checkout's
`.claude/settings.local.json` (sessions load it at their next start).
