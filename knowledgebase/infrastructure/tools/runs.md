# Runs, hosts and waiting: heavy.sh, heavyd, offload

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Waiting

- Agents do not wait: start the job (a heavy.sh run,
  `pushq.sh WT --gated`, `offload-gate.sh WT STEPS`), take the next
  item, and act on the xw message its end brings. xw delivers job, gate
  and push ends, offload runs of 2 minutes or more (ab-host.sh --ab
  too) as `offload NAME: pass`, and stdproven-offload.sh runs of 2
  minutes or more as `stdproven NAME: pass`; not a lease hand-off (rc 5
  or 78 with `next=1`) nor its inner `offload stdproven-remote.sh` end.
  `xw notify [--since 1d]` counts deliveries by outcome.
- ccguard blocks a command that only waits (`heavy.sh`, `pushq.sh` or
  `offload-gate.sh --wait`, or a sleep), background too. Never poll with
  repeated status or log reads. The waits below are for scripts and the
  lead's tools: one blocking wait under `run_in_background`; each polls
  itself, prints a short result, exits with the job's status, 124 at its
  ceiling, 2 on a usage error or nothing recorded.

| Wait | Blocks until | Prints | Ceiling |
|---|---|---|---|
| `~/xo-lead/agents/heavy.sh --wait NAME [--max-min N]` | the newest run of heavy.sh job NAME ends (its log's last `cwd` line starts the run; a log not there yet is waited for) | exit, duration and peak, then on failure up to 20 distinct error lines (`--- FAIL`, `panic:`, errors; else its last lines), on success its last 3 lines | `HEAVY_WAIT_MAX_MIN`, 180 |
| `~/xo-lead/agents/pushq.sh --wait WORKTREE [--max-min N]` | the running push of WORKTREE ends (`$LEAD/pushq-run/BASENAME.run`); at once when none runs | `rc=N`, then that push's last 5 log lines (the pushed SHA, or the refusal) | `PUSHQ_WAIT_MAX_MIN`, 90 |
| `~/xo-lead/agents/offload-gate.sh --wait WORKTREE [--max-min N]` | the running offload gate of WORKTREE ends (its git directory's `offload-gate-run`, kept across reroutes); at once when none runs | `rc=N host=... HEAD=...`, the `pass PUSHQ_RAN=...` line or NOT PASSED with its log, and up to 20 failing test or step lines; a note when the verdict is for another HEAD | `OFFGATE_WAIT_MAX_MIN`, 240 |
| `~/xo-lead/agents/heavy.sh --show NAME [PATTERN]` | (no wait: one read of the newest run, the same rule as --wait; task #2376) | exit, duration, peak and log path, or `running since HH:MM:SS` or `gone (PID N)` and the path; then PATTERN's lines of that run (`grep -E`, at most 200), or with none --wait's summary (a running job's last 10 lines). Replaces the `heavyd logpath` then grep pair | exits with the job's status, 0 while it runs, 1 if its wrapper died without an exit line, 2 with no log |
| `~/xo-lead/agents/board.sh` | (no wait) | | |
| `~/xo-lead/xw/bin/xw` | (no wait: answers in under 0.1 s) | | |

- Job-end notices (xw, task #2374): a heavy.sh job's nonzero exit is
  announced as `exit N` (gates, pushes and offloads keep FAIL); a run
  whose exit is expected (a test before its fix) can skip the notice with
  `HEAVY_NOTIFY=0 heavy.sh NAME CMD...`. Last verified: 2026-12-17.
- A job started in the same command needs no wait: run it in the
  background itself. Waits are for a job another command started.
  Tested by scripts/lead/offload_gate_test.sh.
- One live run per NAME: heavy.sh refuses a live NAME (exit 66, log
  untouched) and moves an ended run's log to NAME-cmd.log.1 (a nested
  run under XO_HEAVY_SLOT and `HEAVY_NAME_REUSE=1` append;
  scripts/lead/heavy_name_test.sh). Last verified: 2026-11-15
- Stopping a chain frees its leases: a lease client checks its starting
  processes (up to the agent's claude process) every 10 s; when one is
  reparented, a waiting lease leaves the queue and a running one stops
  its job, exit 129, `ORPHAN lease NAME` in heavyd.log and the lead's
  bottleneck.log. To survive a harness restart, run `heavy.sh --detach
  NAME CMD...` at the top level. It starts the wrapper in its own session
  with `HEAVYD_DETACHED=1` for its leases, prints the PID and returns
  after preflight, not when the command ends. Check `heavy.sh --show NAME`
  or the xw notice for the result. Normal limits and cancellation apply.
  Last verified: 2026-12-19.

### Cancelling

- `~/xo-lead/agents/heavyd cancel [-why TEXT] NAME|PID|group:NAME` stops
  a running heavy.sh run or lane lease (TERM to group and tree, KILL
  after 10 s; a remote job stops with its ssh) or drops a queued one;
  the caller gets exit 130 (LeaseExitCancelled). Allowed: the target's
  agent, the lead (PID from `heavyd lead-agent` in
  `$LEAD/locks/lead-agent`), or no agent (owner's terminal); others get
  exit 3, no match exit 1; all logged in heavyd.log with who and why.
- `heavyd group NAME -- CMD...` sets HEAVY_GROUP=NAME for runs and
  leases under CMD; `heavyd cancel group:NAME` stops the tree and
  members and refuses the members and name for 12 h. tier.sh runs as
  `heavyd group lead-tierN` (TIER_NAME names it, TIER_NO_GROUP=1 skips).
- `xw job cancel TARGET [WHY]` does it for you, takes an `xw jobs` row
  id, and marks the row ("cancelled by agent N: WHY").
- A queued lease's printed cancel file (`$LEAD/locks/cancel/NAME` or
  `/PID`) drops or stops that one job (a heavy.sh run: rc 130, "CANCEL
  heavy.sh NAME" in its log; a no-lane run, OFF_NO_LANE=1 with "no-lane
  run NAME; to stop it", stops here and on the host, rc 143,
  offload_nolane_cancel_test.sh). Tests:
  scripts/lead/heavyd/cancel_test.go and cancel_run_test.go.
- stdproven-offload refuses an unsharded fuzz over SP_NOLANE_MAX_MIN
  (55) minutes (it would run outside the lane): shard with
  SP_SHARD_MIN=55 (SP_NOLANE_OK=1 is the lead's). Last verified:
  2026-12-12

## Heavy runs and offload hosts

Script list and details: scripts/lead/README.md.

### Mac classes and limits

- `~/xo-lead/agents/heavy.sh NAME CMD...`. Slot order: pushq's runs,
  gates, then `HEAVY_CLASS=bulk` (measurements, profiles, suites). While
  `~/xo-lead/merge-first` exists, gates are the bare minimum and other
  checks go to `~/xo-lead/notes/deferred.md` with their commands
  (CLAUDE.md "merges before testing").
- `HEAVY_CLASS=gate ~/xo-lead/agents/heavy.sh NAME CMD...`: no slot or
  queue; starts at 35% free memory (HEAVY_GATE_MIN_FREE), under 5 gates
  (HEAVY_GATE_MAX) and load 48 (HEAVY_GATE_MAX_LOAD). Slot runs take one
  of 3 slots (HEAVY_SLOTS), stopped past 32 GB (HEAVY_MAX_GB); sized for
  the 96 GB, 30-core Mac Studio. Last verified: 2026-11-09.
- An agent's gate-class job stops at 10 minutes
  (HEAVY_AGENT_GATE_MAX_MIN), the log naming where it belongs
  (offload-gate.sh, offload.sh, or `HEAVY_CLASS=bulk HEAVY_DARWIN=1`).
  Pushq's (HEAVY_PRIORITY=1 or a pushq- name), the lead's (lead-) and
  AI jobs (xo-ai-, ai-) keep 90 minutes (HEAVY_GATE_TIMEOUT).
- `HEAVY_CLASS=quick ~/xo-lead/agents/heavy.sh NAME CMD...` for seconds
  (one package's `xo test`, a vet, a short repro): starts at once past
  slot queue, gate cap, stagger, load rule and draining measurement;
  held only by a timed run's window, under 15% free
  (HEAVY_QUICK_MIN_FREE) or 6 quick runs (HEAVY_QUICK_MAX). Stopped past
  60 s (HEAVY_QUICK_SEC) or 4 GB (HEAVY_QUICK_MAX_GB). Without heavyd it
  runs as a gate.
- `HEAVY_CLASS=bulk` is refused (exit 64) without `HEAVY_DARWIN=1`
  (darwin tests, darwin measurement or footprint, release step). Other
  long runs go offload: `offload.sh SCRIPT` (linux/arm64),
  `OFFLOAD_ENV=offload-amd64.env offload.sh` (linux/amd64), `ab-host.sh`
  for `--ab` (offload.md). A slot run over 30 minutes old no longer
  holds others for a waiting measurement.
- A bulk run waits while its agent (the Claude session above it) has 2
  bulk slot runs (HEAVY_BULK_PER_AGENT, 0 off), not counted ahead of
  other waiters; `heavy.sh --status` shows "bulk: cap 2 per agent".
- A `# heavy: max_gb=N` line in the first 20 lines of the job's script
  (the command, or bash's script operand) sets HEAVY_MAX_GB=N and admits
  by N GB; N over HEAVY_SLOT_MAX_GB (32; the lead raises it only for an
  agent whose cap rule allows more) is refused, exit 2.
- A refusal is the last line of NAME-cmd.log, "heavy.sh: not queued
  (exit N): ...", and the job.end event's `reason=`. Last verified:
  2026-12-05.
- The cap and `peak` line count GPU wired memory: a tree holding a
  Metal client (ioreg's IOGPUDeviceUserClient) is charged the system's
  wired growth since its first client, split between such jobs ("(N MB
  of it wired for the GPU)"). Approximate: other wired growth (a VM
  starting) counts too (gotchas/metal-wired-invisible-to-rss.md).

### Mac memory and load holds

- A new slot run waits (never stopped) while swap is over 70%
  (HEAVY_SWAP_HOLD) at a pressure level that is not normal
  (kern.memorystatus_vm_pressure_level 2 or 4; any swap at 4; level 2
  only with under 35% free, HEAVY_SWAP_HOLD_FREE), or the 5 minute load
  is over 48 (HEAVY_LOAD5_HOLD). The admission load rule counts each
  running pass3/pass4 lease at its machine's cores (hosts 3 and 4 run in
  the Mac's Docker VM).
- A new bulk run waits (status `swap N GB, level L, F% free`), or with
  HEAVY_SWAP_NOWAIT=1 is refused (exit 75, reason in NAME-cmd.log),
  while swap in use is over 12 GB (HEAVY_SWAP_REFUSE_GB, 0 off) and
  memory is under pressure as macload reads it (critical, or not normal
  with free under HEAVY_SWAP_HOLD_FREE, 35%). Pushq's, the lead's and AI
  jobs are exempt; running jobs are never stopped. Tested by
  scripts/lead/heavyd TestAgentGateLimit and TestSwapRefusal. Last
  verified: 2026-12-07.
- A gate-class job whose name stem (name less run counters and hashes)
  ran 3 times or more with a p90 under 60 s skips the load wait; memory
  floor, gate cap, quiet windows and stagger still apply. History:
  ~/xo-lead/heavyd-runs.json (heavyd history.go).

### Offload gates

- `OFFGATE_AGENT=NAME ~/xo-lead/agents/offload-gate.sh WORKTREE
  [STEP...]` runs `scripts/gate.sh` on a pass/fail host for a committed
  worktree: bundles HEAD and origin/main (only commits the host lacks),
  takes a lease sized from the steps, sets origin/main on the host,
  streams gate.sh and each failed step's log, keeps output in
  `~/xo-lead/notes/NAME/gate-*.log` on failure, and ends with the
  PUSHQ_RAN value for pushq.sh --gated; exit status is the gate's.
  Steps needing the Mac (darwin output) run there. Last verified:
  2026-11-07.
- OFF_MAX_MIN overrides the lease; below the steps' formula is refused
  (exit 2: a cut lease reports no step); unset it or split steps
  (OFFGATE_SHORT_LEASE_OK=1 for a run meant to be cut).
- pushq --gated refuses a change whose last gate ended other than 0,
  except a cancel (rc 130) after a passing gate of the same change, so a
  redundant queued gate can be stopped.
- Lease first (decision 0732 step 2): a gate with no host named leases
  every host it may use: `env:offload-arm64b.env|env:offload-arm64c.env`
  for a plain gate; hosts 4, 2 and 3 for a memory gate (host 3 out only
  while `~/xo-lead/host3-memory-no` exists, then noted in a `GATE-NOTE=`
  header line); host 1 only with OFFGATE_NO_HOST1=0; reserved hosts out.
  No heavyd lane: host 2. A memory gate sent to host 3 by
  `OFFLOAD_ENV=offload-arm64c.env` alone, with no `llvm` or `devllvm`
  step, leases hosts 3 and 2; `OFF_PIN=1` or `OFF_LANE` keeps it on
  host 3. heavyd's queue and fit place it. The old pick settings
  (`OFFGATE_LEASE_FIRST`, `OFFGATE_PICK`, `OFFGATE_HOST4`) are gone.
- Bundle, race runtime and disk check run inside the lease; a host short
  of disk ends the gate rc 6. Lease minutes: the formula, or 1.3 x the
  p90 of runs on those hosts if more; warm when every host holds the
  tree's xo (`offload.sh --has-xo`, one ssh each), else plus
  OFFGATE_XOBUILD_MIN (20). `OFFGATE_PLAN=spec` prints the spec. A
  whole-lane gate (llvm, arm64, corpora-all, cmd, devllvm, or
  OFFGATE_MEM=1) prints which steps made it so. Last verified:
  2026-11-21.
- The host runs up to 3 steps at once (OFFGATE_CONCURRENT=3 default; 0
  serial) and prints its peak ("offload-gate: host memory peak N MB in
  use of T MB"). Use 2 if a gate's peak passes 80% of host memory.
- A failed step's whole log (the stream shows its last 60 lines) comes
  back as `~/xo-lead/agents/offgate-NAME-STEP.log.gz` (NAME: worktree
  and short HEAD); the host keeps /work/offgate-keep 3 days. NOT PASSED,
  the gate log and `offload-gate.sh --wait` name it ("failed step
  log(s): PATH"), or `HOST:/work/offgate-keep/...` if the copy failed
  (offload_gate_test.sh). Last verified: 2026-11-18.
- Failing Go tests stream as `offload-gate: FAIL-BLOCK STEP: LINE`: the
  FAIL line with its indented log (no -v), or from `=== RUN` with the
  parent's setup lines (-v); at most 10 blocks a step, 60 lines a block
  (OG_FAILBLOCK_MAX, OG_FAILBLOCK_LINES). They stay in the gate log and
  offload-gate-result (up to 120 lines) when the lease ends first, and
  in xw's verdict excerpt, so a bare
  `last: --- FAIL: TestDevGoldensArm64/native_mem (0.00s)` beat line is
  never the only trace. Last verified: 2026-12-10.
- When main moves, xw runs scripts/lead/xo-prewarm.sh: builds main's xo
  key on hosts 2 and 3 that lack it (gate.sh's `xo` step only, outside
  lanes, nice 19), so a change keeping main's key starts tests at once.
  Lease 40 minutes (the `xo` step's cold budget is 38); a host not
  answering `--has-xo` is skipped.
- A change's arm64 tests gate on arm64 (the Mac or that host); the
  linux/amd64 host skips them, an addition not a substitute
  (gotchas/amd64-gate-skips-arm64-tests.md).

### Lease scheduling

- `OFF_CONT=1` (heavyd -cont): next step of a run under way (tier.sh
  sets it on offload-tier.sh steps after prepare). The lane's oldest
  cont lease goes ahead of the plain queue, behind OFF_PRIORITY, at most
  one per lane; an earlier whole-lane (memory or exclusive) lease keeps
  its place (~/xo-lead/notes/xw-1/offmovable-callers.md).
- `OFF_MOVABLE=1` (script brings its own inputs, no prior `--put`): may
  start on pass3 or pass4 after 15 minutes (HEAVYD_MOVE_BEHIND_MIN;
  HEAVYD_MOVE_BEHIND_TO) on lanes held whole by an exclusive or memory
  lease, if Mac admission allows; offload.sh runs it on that host
  (HEAVY_LANE_ENV), heavyd logs "moved from SPEC to LANE".
- Overflow to host 1 (default on): a plain lease (not OFF_PIN=1, a tier
  step with OFF_CONT, exclusive, memory, half or -parent) waiting 2
  minutes (HEAVYD_OVERFLOW_MIN, 0 off) that pass2 takes and every
  taking lane leaves waiting (slots busy, one per live OFF_NO_LANE run
  on that host file, or host DOWN) may start on host 1's arm64 lane
  (offload.env): "overflow from SPEC to arm64". A gate with host 3 in
  its spec goes there while it has room. An exclusive or half lease
  running or waiting on host 1 (ab-host.sh) blocks overflow.
- Overflowed leases carry -max up to 60 (HEAVYD_OVERFLOW_MAX_MIN), so a
  timing waits at most 60 minutes; longer ones stay on pass2 ("no
  overflow: timing lane arm64 refuses -max N ..." in --status).
  offload-gate.sh runs a gate placed there (OFFGATE_IN_LEASE); host 1's
  disk caps hold. Over the cap, resubmit with
  OFFLOAD_ENV=offload.env OFF_LANE=arm64. HEAVYD_OVERFLOW_FROM and _TO
  set the lanes. Last verified: 2026-11-23
- offload.sh --put records files in a puts ledger
  (~/xo-lead/locks/puts/PGID-START: caller's process group and leader
  start time, kept a day). A run heavyd started on a host other than
  OFFLOAD_ENV first puts each recorded file there (last put per host
  path), bundles after a top-up of missing prerequisite commits
  (fetched into /work/priv as xo, `offload.sh --fetch-bundle`): "moved
  run: put ...". Keep put files until the run ends (a missing one stops
  it, exit 4). OFF_NO_LEDGER=1 for a put no run needs. A job needing
  other host 2 state (a commit checked with --has-commit and not
  bundled, files a job made there) sets OFF_PIN=1.
- `OFF_CARRY=LOCAL:REMOTE[,LOCAL:REMOTE...]` makes a job movable and
  puts each file to the leased host inside the lease (bundles thin
  against a base every pass host holds; exit 4 on a failed put).
  mainsmall.sh uses it when every pass host answers `--has-commit` for
  its rev or one base (MAINSMALL_MOVE=0 pins it). offload-tier.sh does
  not move (steps share /work/tierN on one host).
- Short runs first after an exclusive (decision 0610): when one ends,
  waiting leases with `OFF_MAX_MIN` (heavyd `-max`) of 15 or less start
  before the next exclusive, at most 3 in a row; the exclusive starts
  once the lane is empty, longer plain leases wait. Its wait line says
  `... start first, N started (#1199)`. Bounds:
  `HEAVYD_SHORT_FIRST_MAX_MIN` (15; 0 off), `HEAVYD_SHORT_FIRST_RUN`
  (3).

### Offload hosts

- linux/arm64 host: 2 jobs at once; timing or memory measurements set
  `OFF_EXCLUSIVE=1` (ab-host.sh does); jobs stop after `OFF_MAX_MIN`
  (default 180); at most 2 queued per agent (chain the rest).
- Host 1 (lane arm64's host file) refuses an exclusive over 30 minutes,
  exit 2: split into `OFF_MAX_MIN=30` leases so --ab runs interleave
  (ab-host.sh's own run passes; `OFF_LONG_EXCLUSIVE_OK=1` for an
  approved long run).
- linux/amd64 host (6 slots): only a timing takes every slot, with
  `OFF_TIMING=1` beside `OFF_EXCLUSIVE=1` (ab-host.sh, stdproven perf
  and serverperf kinds; any other timing script sets it too). Other
  `OFF_EXCLUSIVE=1` jobs become a 2-slot memory lease (`-mem=2`;
  `OFF_AMD64_MEM_SLOTS=N` or the job's `OFF_MEM_SLOTS` changes it),
  noted in one line.
- `OFF_MEM_FREE_MB=MB` (low priority job, predicted peak): starts once
  that much is free (smaller of MemAvailable and cgroup room), checking
  every 15 s for up to `OFF_MEM_FREE_WAIT_MIN` (10) minutes, then starts
  anyway, saying so; before the OFF_MAX_MIN clock. golden-trace.sh asks
  6000 MB, xo-prewarm.sh 10000 MB (`PREWARM_MEM_MB`), fuzzrot.sh 8000
  MB (`FUZZROT_MEM_MB`, provisional).
- Every ssh host job's resident memory is sampled every 15 s; the
  wrapper ends with `OFFLOAD-MEMPEAK PEAK SHARE` (MiB; SHARE is
  LEASE_PEAK_MB, the lease's slots' part of the smaller of MemTotal and
  the cgroup `memory.max`, unrounded: 7810 for a plain lease on host 2,
  where whole-GB LEASE_MEM_GB, which sizes builds, gives 7). Over its
  share: an xw `offload.overmem` event (heavyd passes `HEAVY_LEASE`) and
  an `overmem` alert to the lead and the lease's agent. xotool words a
  SIGKILLed build as "signal: killed (likely memory ...)"; fuzzrot.sh
  turns it into a SCHED-TRAP line.
- Hosts 3 and 4 share the Mac's Docker VM: `OFF_PARENT=1` (heavyd
  `lease -parent`) waits while the other container holds a lease and
  blocks new ones there while running (tier.sh sets it for llvm on host
  3 or 4); other lanes ignore it.
- `offload.sh --status` shows lanes and jobs, queueing nothing
  (`OFFLOAD_ENV=FILE` for one host).
- One Go test on another OS: `scripts/go-test-host.sh PKG RUNREGEX
  [FLAGS...]` runs `go test -count=1 -v -run RUNREGEX PKG` with the
  built xo as XO_CLI via script mode:
  `~/xo-lead/agents/amd64-run.sh REV NAME script scripts/go-test-host.sh
  ./cmd/xo '^TestName$'` (linux/amd64); `OFFLOAD_ENV=offload-win.env`
  for Windows (Git Bash); `OFFLOAD_ENV=offload-arm64b.env` for host 2
  (an env file without OFF_KIND is plain Linux). REV must be committed.
- `scripts/lead/sdk-stress.sh XO_DIR [big|limits|downstream...]` on host
  2 (offload.sh line in scripts/lead/README.md) builds the largest
  generated modules of the public xo-lang aws, azure and gcp repos
  under per-module wall and memory budgets, and runs the SDK tests that
  pin xo's output to Go's (JSON key order, Float32 text, wire formats).
  In the lead's full tier; run it on your build before pushing a change
  that may break a downstream repo. Repos test at main (printed);
  `SDK_REV="REPO=HASH ..."` pins one. Last verified: 2026-11-08.

### heavyd restarts

- Running and waiting work survives a restart within about 60 s:
  clients redial every 2 s for 60 s (heavyd client.go `reconnect`);
  running leases return as `lease-adopt` with lane, slot and start time
  (lanes.go, `handleLease`), heavy.sh runs as `adopt`; waiting ones keep
  their ticket (TestWaitingLeaseSurvivesRestart). heavyd grants no lane
  lease for 15 s after start (`AdoptGrace`,
  TestAdoptGraceAfterRestart).
- Past 60 s running jobs go unmanaged and waiting leases exit "the
  daemon went away and did not come back" (LeaseExitNoDaemon), to be
  restarted. So the lead restarts with
  `~/xo-lead/agents/heavyd-restart.sh` (bootout, bootstrap, one retry
  after 5 s since a first bootstrap can end rc 5), never leaving it
  stopped. Last verified: 2026-11-21.

## heavyd admission by policy (decision 0733)

- Thresholds are xw policy rows (scripts/lead/heavyd/admission.go).
  Read: `xw policy get admission default`, `xw policy list machine`,
  `xw policy log`. The lead sets with `xw policy set admission default
  FILE --why TEXT` (validated, new version) and undoes with
  `xw policy rollback admission default`.
- `refuse_load_per_core` holds new non-urgent Mac gates and slot runs,
  and leases on lanes under the Mac (pass3, pass4, docker), while the
  1-minute load exceeds it times mac's cores; `min_free_pct` likewise
  for free memory. A lease that can take another lane (pass2|pass3)
  goes there. Reason: `admission v2: load 62.10 over 1.5 x 30 cores
  (45)`. Both null (off) until owner question 240 is answered.
- With a CPU busy sample (iostat -n 0 -c 2 -w 2, every 10 s) the load
  rule (and HEAVY_GATE_MAX_LOAD, HEAVY_LOAD5_HOLD) waits on CPU: at
  least `cpu_busy_max_pct` (90; HEAVY_CPU_BUSY_MAX for gates) busy, or
  load over `load_cap_per_core` (6) x cores, since macOS counts disk
  waits (gotchas/macos-load-counts-disk-waits.md):
  `admission v3: CPU 95% busy (28.5 of 30 cores) over 90%`.
- heavyd reads rows every minute (tools token), keeps the last good copy
  an hour, else fails open to built-in rules; `HEAVYD_ADMISSION=0` stops
  reading.
- `"fit": true` (off by default) holds a new non-urgent Mac gate or slot
  run while admitted memory plus its need would pass mac's gb less
  reserve_gb. Need: the stem's p90 tree peak over its last 20 runs
  (`~/xo-lead/heavyd-peaks.json`, written at job end); running jobs
  count at the larger of that and their peak so far; stems under 3 runs
  are never held. Reason: `admission v3 fit: 61.0 GB admitted + 30.0 GB
  over 88 (mac 96 - reserve 8)`.
- Containers under the Mac (xo-host3, xo-host4: "xo-" plus the machine
  name) count at their use, read once a minute: cgroup memory.stat via
  `docker exec NAME cat /sys/fs/cgroup/memory.stat` (anon, shmem,
  kernel; never active_file page cache), else `docker stats`. A failed
  or 3-minute-old read counts 0; with fit off docker is not asked.
- A new pass3 or pass4 lease (not `-p`) also waits while its p90 peak
  (`lease NAME` in heavyd-peaks.json: container rise over its start
  use, recorded only when alone on the container) would pass the
  container's machine gb, docker-vm's gb (both containers) or the Mac's
  room; a container counts at the larger of its use and its leases' p90
  peaks. Last verified: 2026-11-21.
- `"need_gb": N` (decision 0732 step 2; off when null or absent): stems
  under 3 runs need N GB, or their HEAVY_MAX_GB cap if smaller. With fit
  on, the fit also counts measured use (gb x (100 - free%), when over
  the admitted MB, so non-heavyd memory like the Windows VM is seen),
  and HEAVY_GATE_MIN_FREE, HEAVY_GATE_SMALL_MIN_FREE and HEAVY_MIN_FREE
  (second slot) give way to it; min_free_pct stays the floor. Reason:
  `admission v4 fit: 81.6 GB in use (15% free) + 8.0 GB over 88 (mac 96
  - reserve 8)`. Undo: `xw policy rollback admission default`.
- History is keyed by name stem (trailing counters dropped); HEAVY_STEM
  names it when the counter is inside the name (tier.sh's tier_heavy
  and tier-mac.sh set lead-tier-STEP for lead-tierN-STEP). heavyd's
  "admission policy vN" line names need_gb. Last verified: 2026-11-21.
- Load-scaled limits on hosts 3 and 4 (off until owner question 240;
  HEAVYD_SCALE_LIMITS=1 enables): `-max` x load / the parent machine's
  cores (docker-vm, 20), rounded up, when over 1 (load 30: 12 minutes
  becomes 18). heavyd logs `lease NAME: limit N min, was M`, the lease
  prints `heavyd lease: limit N minutes`, and the job gets
  HEAVY_LEASE_MAX_MIN, offload.sh's OFF_MAX_MIN. Host 2 and a quiet Mac
  keep the asked limit. Last verified: 2026-11-21.

### Unreachable hosts

- A lane whose host does not answer TCP at its host file's OFF_HOST and
  OFF_PORT (default 22) grants no new lease; cached for
  HEAVYD_REACH_SEC (60; 0 off), refreshed in the background. A lease
  with another lane (`pass3|pass2`) goes there; one for the down lane
  alone waits, status `host ENV unreachable (REASON, probed N ago;
  #693)`. Running leases are untouched.
- A down lane is never a move target (`-move`, late spec, the reroutes
  of offload-gate.sh and stdproven-offload.sh). `heavy.sh --status`
  prints `    DOWN host ENV unreachable (...)` under it; offload-gate.sh's
  own reroute (a plain gate's 10 minute give-up, og_move) and its move
  and late lists skip hosts gatelib.sh gate_lanes_down marks. Last
  verified: 2026-11-22.
