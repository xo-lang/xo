# xw: status, work queue, claims, ccguard

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## xw basics

- Status and work queue (ADR 0658): server org.xolang.xw on
  127.0.0.1:7480, repo xo-lang/workstream. Run
  `XW_AS=NAME ~/xo-lead/xw/bin/xw ...` (token XW_TOKEN_NAME in
  ~/xo-lead/xw.env; never print it). Every `--since` takes days too
  (2d, 1d12h).
- A down xw never fails heavy.sh, pushq or offload-gate (events spool
  under ~/xo-lead/xw/spool). If xw cannot run (missing, exit 127),
  xwhook.sh spools to ~/xo-lead/xw/hookspool with `at=`, the next
  working hook replays it, and `hook-spool` alerts the lead after 10
  minutes. Last verified: 2026-11-18.
- board.sh stays for claims and a one-line NOW until it wraps xw.
  Last verified: 2026-11-15.

## Tasks

- `xw queue NAME`: your ordered tasks with goals; OFF-CHARTER: ask the
  lead before working it.
- `xw task ack|start|gate|done ID`, `xw task push ID SHA [--partial]`
  (one part of a longer task, no task-pushed alert),
  `xw task block ID REASON`, `xw task drop ID [--dup OF] [REASON]`
  (duplicate or unwanted), `xw task add NAME TITLE --goal RANK` (own
  queue; others': the lead; warns on a near title), `xw task title ID
  TEXT`. `xw task add NAME TITLE --parked` or `xw task park|unpark ID`
  keeps an idea out of work and idle checks; `--after JOB` alerts
  task-after when that job or lease ends.
- Agents call only `xw task ack` and `xw task block` (and `done` with no
  push); the tools mark the rest, detached (xwhook.sh xw_task_bind,
  xw_task_of, xw_task_mark, scripts/lead/xwhook.sh xw_task_push;
  xwhook_test.sh, pushq_prelane_test.sh):
  - `XW_TASK=ID` on heavy.sh or offload-gate.sh binds the task to the
    worktree (git dir's xw-task file) and marks it started;
    offload-gate.sh then marks gate.
  - `PUSHQ_TASK=ID` (or the bound task) records the push
    (`xw task push ID SHA --auto`, partial when the title names two or
    more std modules; `PUSHQ_PARTIAL=1` forces `--partial`).
  - `pushq.sh WT --gated --done ID` (or `--docs --done ID`) marks push
    then done. A bug or perf task (`symptom (perf)` in `xw task show`,
    else a title word per xw's symptom_of) needs `--tool NAME` or
    `PUSHQ_TOOL=NAME` ("none, WHY" if none helped), sent as "tool:
    NAME", else exit 2 (pushq_done_tool_test.sh). Last verified:
    2026-12-10.
- Bugs: `--bug` (or `xw task kind ID bug`); `xw check` flags one pushed
  or done whose commit changed no test file (`_test` files, test
  scripts, goldens, corpora, test/, testdata/). Proven by an existing
  test: `--test NAME` (`PUSHQ_TEST`) or
  `xw task done ID "tool: X; test: NAME"` ("test: none" does not quiet
  the check). Shipped bugs:
  `xw task shipped ID vX.Y.Z --found user|tier|agent` (or `--shipped`,
  `--found` on add); the version is the first published release
  (`gh release list --repo xo-lang/xo`) holding the bad commit, never an
  unpublished seed (v0.38.0, v0.54.0). `xw releases [--json]` counts
  bugs per release by finder (from v0.52.0).
- Blocked on the owner: `xw task block ID --ask N REASON` or `--ask new`;
  naming the owner without --ask is refused. No task-blocked alert while
  the ask is open; `xw digest` lists it under "Waiting on the owner".
  Last verified: 2026-11-24.
- `xw isdone TERM...` before assigning: 21 days of main commits, tasks,
  xw and knowledgebase decisions, std change logs, spec/std.md holding
  every term (case-insensitive). Last verified: 2026-11-15.

## Sessions, decisions, questions

- `xw sessions [--transcripts|--json]`: each agent's session (peer name
  for SendMessage, session id, crosswalk id, busy/idle/gone), then
  unclaimed ones. The first `XW_AS=NAME xw` call claims a session
  (CLAUDE_CODE_SESSION_ID); xw writes
  `~/xo-lead/xw/agent-transcripts.txt` (idlewatch2.sh's format); never
  edit it by hand. Last verified: 2026-11-15.
- Lead: `xw restart AGENT [--note TEXT] [--resume PATH]` writes
  `~/xo-lead/notes/lead/brief-AGENT-DATE.md` from the newest resume note
  (notes/AGENT/resume*.md, notes/NAME-resume*.md, resume-NAME-*.md),
  queue, decisions and session, records the handover, and prints the
  line to send, "Read and follow PATH"; crosswalk steps stay the lead's.
  `xw restarts [AGENT]` shows each handover's old and new session, or
  "not yet".
- `xw ack ID` each decision (`xw decisions --open --agent NAME`) the
  round you read it. The hook (scripts/lead/xw-cc-hook.sh,
  `xw cc-inbox`) prints new decisions and tasks at the next prompt or
  Stop; act on them. `xw check` raises `unacked-idle` (5 min: wake the
  session) and `no-token` (`xw token set NAME`).
- Questions only via xw, never SendMessage or notes:
  `xw ask --options "A | B | C" --recommend N [--decider owner|lead] TEXT`
  (or `xw ask TEXT`). Owner's: `xw decisions --owner [--all]`, shown in
  `xw status` as "needs you (owner)"; lead's: `xw decisions --lead`, an
  `ask` alert until answered. `xw answer ID N`, `xw answer ID TEXT` or
  `xw answer ID --by owner TEXT` records it and sends it to the asker to
  ack.
- `xw search WORDS`: tasks, decisions, alerts, failed gate tests, holds,
  main's commits, knowledgebase decisions and gotchas, ~/xo-lead/notes
  *.md (3 levels), as FILE:LINE (index every 2 minutes); on
  http://127.0.0.1:7480/search a hit links `/file?p=...#LN`. Last
  verified: 2026-11-15.

## Reports

- `xw priority`, `xw charter NAME`, `xw status [NAME]`, `xw check`
  (off-charter, idle with work, DONE without restart, unacked items).
- `xw jobs --since 2h`: wait vs run; `--tests` adds gate step times and
  the 10 slowest tests and subtest groups; `--test PAT` sums matching
  tests (`xw jobs --since 7d --test TestGoldenASan`). Source
  notes/gate-times (`# job job NAME` under heavy.sh, `# job lease NAME`
  from offload-gate.sh; gate_failfast_test.sh, offload_gate_test.sh).
- `xw gates [NAME] --since 24h`: offload gates by rc, step totals, p50,
  max, slowest and failing tests.
- `xw pushes [NAME] --since 24h`: pushes by rc, wall p50 and max, per
  step `pre.STEP`, `queue.wait`, `lane.STEP` (push.end
  steps=PHASE.STEP:SECS).
- `xw builds [NAME] --since 24h`: heavy.sh jobs by kind, costliest first;
  kind= and target= from xwhook.sh `xw_job_kind` (go-test PKG, xo-build
  DIR, xobuild, script NAME.sh, else the program).
- `xw digest [--since 8h] [--local] [--json]` or
  http://127.0.0.1:7480/digest (8h, 12h, 24h, 3d): pushes, tasks, ADR
  changes (knowledgebase/decisions), seeds (scripts/seed-chain.txt), std
  marks, alerts and how each ended; long-wait and lease-blocked fold to
  one line each. Last verified: 2026-11-16.

## xw std

- `xw std [MODULE] [--since 14d]`: decision 0461's axes over time
  (Proven/Solid/Early counts, marks moved up or DOWN, new modules).
  `xw std MODULE` ends with what each axis below Proven lacks (stdcov
  -json missing lists: Go rows, map.txt gaps, race/stress/fuzz/review
  evidence, a perf row over 1.05 or no Go twin) and its open tasks; /std
  shows the same for all, worst first, plus modules no task names
  (daily `std-uncovered` alert from 07:00). A title credits std/MODULE,
  three or more bare names ("brotli cbor grpc") or a slash list
  ("amqp/grpc"), not a lone or paired word.
- Snapshots in ~/xo-lead/notes/stdcov, taken when main moves, at most
  hourly (scripts/lead/stdcov-snap.sh, quick job `xw-stdsnap-SHA-*`); a
  falling axis is an `xw alerts` std-fall. By hand:
  `HEAVY_CLASS=quick heavy.sh NAME scripts/lead/stdcov-snap.sh [REV...]`
  (about 15 s; `--site WEBSITE_DIR` for site history).
- `xw std --next`: modules lacking only race, stress or fuzz evidence,
  fewest first, then cheapest (stress, race, fuzz). `evidence-stall`
  names those unchanged 6 h while pass2, pass3 or pass4 has a free slot.
  Last verified: 2026-11-16.

## Alerts

- `xw alerts` (lead): `xw check` problems, a wait over 30 minutes, 6
  pushq refusals in 3 hours, a worktree refused twice running, a BLOCKED
  memory lease, a failed hourly.log or ctier run. `xw alerts --wait`
  under run_in_background wakes per new alert (prints the next
  `--wait --after SEQ`); `xw snooze ID [--for 2h]`. `xw alerts --all`
  includes digest-only kinds. Last verified: 2026-11-15.
- Waits: long-wait under 90 min and lease-blocked go to the digest only;
  wait-rising when a lane's hourly median rises three hours running past
  15 min. long-wait, waiting and hang need an avoidable wait (another
  lane, pass2 to pass4, has a free slot); queued is not a hang; one
  wait raises one alert.
- host-disk-low: offload /work under 15 GB after prune
  (OFFLOAD-FREE-MB, xwhook.sh's xw_host_disk). retry-storm: one lease
  name (not a .sh default) failing over 5 times in 30 min; passing or
  unended starts never count (`offload.sh -c` shares "-c"). Last
  verified: 2026-12-03.
- Step history (decision 0733): offload.sh sends each
  `NAME: ok|FAIL in S s, host memory peak P of T MB` line as step.end
  (`moved` or `linux` prefix in kind; xwhook.sh xw_steps) for `xw plan`.
- `wrong-class`: a Mac gate class heavy.sh job past 10 minutes (class
  is for under 2 minutes; `pushq-*` exempt), shown once a session in
  the hook inbox. Rerun as bulk on an
  offload host (offload.sh, offload-gate.sh), or
  `HEAVY_CLASS=bulk HEAVY_DARWIN=1` for darwin-only work. Last
  verified: 2026-11-16.
- Hangs: hangcheck.sh's GATE or SLOT "log quiet" is dropped when
  NAME-cmd.log or any stdout/stderr file of the tree (lsof) changed in
  15 minutes or a launchd beat covers it (`hourly`, `ctier-*`); else it
  names the last gate.sh heartbeat and its file, or none seen. Last
  verified: 2026-11-16.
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
- [agent-rules.md](agent-rules.md) lists each rule's home, enforcement,
  test (TestAgentRulesRegistry, internal/repotest) and schedules.
  `rule-gap`: an alert kind 3 times in 7 days with no listed rule;
  `schedule-missed`: evidence older than twice the period. New rules add
  their row in the same change. Last verified: 2026-11-16.

## Job ends, polls, log reads

- xw sends heavy.sh, gate and push ends to your session (ADR 0702;
  XW_NOTIFY=1 in xw.env; failures summarized by `claude -p`); the hook
  inbox shows them at the next prompt. A failure superseded by a later
  pass of the same job or worktree is dropped.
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
  `refused: held by xw hold #ID`; a push-held alert). Only the lead
  passes `PUSHQ_HOLD_OK=ID[,ID]` (logged); `PUSHQ_HOLDS=0` skips; a down
  xw only adds a pushq.log note (scripts/lead/pushq_hold_test.sh). Last
  verified: 2026-11-15.
- pushq clears every gate-only setting (`OFF_*`, `OFFGATE_*`,
  `OFFLOAD_*`, `GATE_*`) at start and logs "cleared gate-only settings:
  ..." (gotchas/gate-env-leaks-into-push.md;
  scripts/lead/pushq_env_test.sh). Last verified: 2026-11-16.

## Web view

- http://127.0.0.1:7480/ (ADR 0658 stage 4, std/ui): `/` the board,
  `/status/`, `/tasks/`, `/alerts/`, `/gates/`, `/std/`, `/decisions/`,
  `/debug/` update live over a websocket; `/search`, `/task?id=N`, login
  and resolve are server pages (ADR 0670).
- The board: active goals, then each agent's queue with the current
  task, its run, held worktrees, last gate or push; parked and done in
  24 h behind toggles; row buttons move a task (`xw task move`,
  `assign`, logged web:USER).
- Users: `read -rs P; printf '%s\n' "$P" | xw user set NAME` (Argon2id;
  ends NAME's sessions), `xw user list`, `xw user rm NAME`. Last
  verified: 2026-11-15.

## Number claims

- `~/xo-lead/agents/adr-claim.sh SLUG WHO` (decision number),
  `~/xo-lead/agents/code-claim.sh PREFIX WHO [WHAT]` (diagnostic code;
  PREFIX `XO09`, `XO13`): read origin/main (and the read-only
  ~/xo-lead/adr-claims.txt, code-claims.txt), record the next free one
  as an xw claim (`xw claim`; `xw claims adr|code`) and print it. Last
  verified: 2026-11-20.
- Claim before writing the code into a branch; a claimed code is never
  reissued, even if its branch is dropped (core 10). A code used twice
  on main fails -short (internal/repotest explainCodes,
  TestSpecListsEveryCode).

## xw preflight

`xw preflight offload|gate|batch [--jobs N] [--host HOST.env|mac] [--quiet]`
prints each check with its fix:

1. seed: warns only when main's minor (compiler/cli/core/cli.xo VERSION)
   is above the seed's, opening one `xw ask` per seed version; commits
   behind and the p50 xo build (`xobuild` events) never warn;
2. Docker answers (no open DOCKER-DEAD alert);
3. host disk (warn under 30 GB, a batch refused under 15 GB);
4. main's open failures; 5. tier leases on the evidence lanes;
6. your open offload runs against OFF_MAX_QUEUED (a gone offload.sh pid
   counts as ended);
7. Mac load and free memory for runs on hosts 3 or 4 or the Mac (gate
   threshold: load 48, 55%).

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
restart Docker or xw (the owner's call). `HEAVYD_XWWATCH=0` turns the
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
