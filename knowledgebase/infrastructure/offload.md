# Offload hosts

Three identical local `linux/arm64` Visor sandboxes (`xo-host5`, `xo-host3`,
`xo-host4`) plus the `linux/amd64` WSL host and Windows hosts run gates,
tiers, fuzz/race/stress evidence, and `--ab` timings so the Mac's heavy
slots stay free. Physical hosts 1 (`offload.env` / lane `arm64`) and 2 were
decommissioned on 2026-12-20; `pass2`, `pass3`, and `pass4` now run on the
three Visor sandboxes with no Docker dependency:

| Lane | Env file | Visor sandbox | SSH port | Spec |
| --- | --- | --- | --- | --- |
| `pass2` | `offload-arm64b.env` | `xo-host5` | 2235 | 8 vCPU, 28 GiB sparse RAM, 250 GiB sparse `/work` |
| `pass3` | `offload-arm64c.env` | `xo-host3` | 2233 | 8 vCPU, 28 GiB sparse RAM, 250 GiB sparse `/work` |
| `pass4` | `offload-arm64d.env` | `xo-host4` | 2234 | 8 vCPU, 28 GiB sparse RAM, 250 GiB sparse `/work` |

Each sandbox is cloned from the saved Visor image `xo-host` and kept running
with `sshd` under `launchd` `KeepAlive` via `scripts/lead/visor-host-run.sh`
(`org.xolang.visor-host{3,4,5}.plist`, 2 slots per lane in
`~/xo-lead/heavyd-lanes.conf`). Visor's VirtIO-Balloon free page reporting
and `VIRTIO_BLK_F_DISCARD` (`fcntl(F_PUNCHHOLE)`) reclaim guest RAM and
`/work` APFS blocks automatically when jobs finish.

The repository names no address or password (decision 0249): they live in
`~/xo-lead/offload-*.env` (mode 600) as `OFF_HOST`, `OFF_PORT`, `OFF_USER`,
`OFF_PW`, `OFF_SEED`, `OFF_SLOTS`, and `OFF_PRUNE_TMP`.

Last verified: 2026-12-20

Any test, build or measurement may run on any offload host without asking
(owner, 2026-10-29: they exist to take load off the Mac). They replace the
EC2 CI (decision 0423).

## What runs there

`scripts/lead/tier.sh` sends the tier's commit as a git bundle to the
second arm64 host, or the first when that one does not answer (since
2026-11-01: a step on the first host holds back every `--ab`). The bundle
has the commits since `refs/offload-arm64b/sent` (`refs/offload/sent` on
the first host), all of them the first time; the host
has no access to the private repository, and the public one's hashes
differ, since publish.sh rewrites its history) and runs
`scripts/lead/offload-tier.sh` there in the background, beside the Mac's
steps, logging to `~/xo-lead/agents/lead-tierN-off-cmd.log`:

- moved off the Mac (they fail the tier): `gen` (the Go backend), `fuzz`,
  internal/selfhost's merge tier (the wasm goldens);
- Linux coverage the Mac cannot give (reported as `linux NAME: ...`, not
  failing the tier until their known failures are fixed): `llvm`, `cmd`.

A step's exit 5 means only a `linux` step failed: the host's last line
then reads `offload tier N: ok, linux steps FAILED: NAME`. `gate.sh`'s whole
output for a failed step is in `/tmp/xo-gate-tierN/NAME.txt` on that host.
`hourly.sh` runs main's fixed point on the second host only
(offload-tier.sh's `fp` step, logged to `hourly.log`): during a tier's
wait, and beside its own Mac slot, which runs -short and its listed tests
but no fixed point (#145, 2026-11-16: a check whose fixed point held the
Mac slot reported 2 h 40 min after its start, with -short timed out at
load 19.9). The verdict waits for the host at most HOURLY_FP_WAIT_MIN (20)
minutes past the Mac's steps (`fp=late`, the fixed point's own line
follows; a failure there is a `FAIL steps: fp` line), and a verdict more
than 60 minutes after the start ends `[STALE: started HH:MM, N min before
this result]`, which xw's main-check alert carries (hourly_fp_test.sh).
Last verified: 2026-11-16.

Each Mac-side step of `hourly.sh` runs under `step_limit` (#512,
2026-11-20: one xo build in docker-llvm-smoke ran 25+ min and mainwatch
ran 2h+): past its limit the step's process group is stopped, its output
ends `hourly: NAME FAILED: timed out after N min`, which the `FAIL steps:`
line names, and the step's status is 124. Limits, in minutes:
HOURLY_BUILD_MAX_MIN (60, xobuild plus memory guard and codegen),
HOURLY_DOCKER_MAX_MIN (20), HOURLY_RSS_MAX_MIN (10), HOURLY_VET_MAX_MIN
(15), HOURLY_AMD64_MAX_MIN (30), HOURLY_GATETIME_MAX_MIN (15); the -short
step keeps HOURLY_SHORT_MAX_MIN (120) through offload-gate.sh
(hourly_step_test.sh). A Docker step runs with XO_DOCKER_NAME
(hourly-smoke-PID-T0, hourly-rss-PID-T0), which docker-linux.sh gives its
container; a stop removes that one container by name (`docker rm -f`,
never a pattern; #514), and the timeout line ends `container NAME
removed`. Last verified: 2026-11-20.

When no host answers, tier.sh runs every step on the Mac as
before. The Mac keeps `short`, `arm64`, `llvm`, `cmd` and `corpora-all`
(darwin coverage), the newest Go and sepcomp Docker steps.

## Tools

- `scripts/lead/offload.sh SCRIPT|- [ARG...]` runs a bash script on the
  host as user `xo` under `flock /work/offload.lock` (one job at a time)
  and exits with its status; `--put LOCAL REMOTE` copies a file (mode
  644, owned by the host's ssh user: copy it before chmod in a job). REMOTE's
  directory must exist: a missing one fails with scp's message and a hint
  (scripts/lead/offload_test.sh; Last verified: 2026-11-02). It needs
  no heavy.sh slot (only ssh runs on the Mac). Exit 3: no offload.env;
  exit 4: no answer. On the arm64 host a job is stopped after
  `OFF_MAX_MIN` minutes holding the lock (default 180, exit 124, with a
  message; tier.sh's job 300), so a hung run cannot hold the one slot
  while the queue grows (lead, 2026-10-30: 9 jobs queued behind one run).
  `offload.sh --status` answers locally (#172, 2026-11-16): it prints the
  host lanes and their jobs from `heavy.sh --status`, queues nothing and
  needs no host file; `OFFLOAD_ENV=FILE` narrows it to that host
  (scripts/lead/offload_status_test.sh).
  A job's output reaches the caller through a perl filter that drops
  carriage returns, heartbeat lines and password prompts; it reads 64 KiB
  at a time and passes a line longer than that in pieces, so a job printing
  a long line with no newline (or a stream of \r) no longer grows it
  without bound (#390, 2026-11-18: 20 GB on the Mac under perl -ne;
  `offload.sh --out-filter`, scripts/lead/offload_filter_test.sh).
  Before each arm64 job, offload.sh runs scripts/lead/offload-prune.sh
  (2026-11-13, owner go on Lang 2's cache cap design; it replaced the age
  prune of 2026-10-30 to 2026-11-07). It deletes the least recently used
  files (the later of atime and mtime) until /work has OFF_FREE_TARGET GB
  free (30; 25 on host 1, whose disk is 89 GB), cheapest to lose first:
  ~/.cache/xo build, testcc and testbin, this user's /tmp `Test*`,
  `xo-*` and `go-build*` dirs and `prog-*.o` objects idle 3 hours, backend, gocache, checkout entries (idle 12
  hours, or past the newest 8), Go's build cache, then this user's
  `/work/in` entries (bundles, put files, a job's scratch tree) idle 6
  hours that no process works in (every entry since 2026-11-16: two
  scratch trees a killed job left held 36.6 GB of host 1's 89). Then each cache is held under a cap (gocache 8 GB,
  backend 4, testbin 2, testcc 4, build 1, go-build 3; testcc was
  uncapped until 2026-11-16, when it held 16 and 12 GB on hosts 3 and 4).
  Those caps remove only files idle 60 minutes, and xo marks an entry
  used by its mtime: on host 2 on 2026-12-10 backend held 16.3 GB (xo's
  own 16 GB cap) and testbin 7.4 GB, every file used within the hour. So
  the prune also runs xo's own `xo dev prune-backend` (always: xo runs it
  detached beside builds, keeps entries used within 2 minutes, and a
  build reads a removed segment as a miss; host 2 was never idle at a
  prune) and `prune-bins` (only when no live process runs another
  /tmp/off.* job body) with backend 4 and testbin 2 GB
  (OFF_PRUNE_XO_CAPS; the newest /work/seed xo, or OFF_PRUNE_XO), logged
  as `xoprune` lines in prune.log (task #1934). Last verified: 2026-12-10.
  Every job's prune also removes top-level /tmp entries of the job's
  user idle 24 hours, of any name (`tmp_old`; kept: one a live process
  holds open, works in or names, lock files), and, when no other job is
  live, runs `git gc --prune=now` on ~/xo-ci/priv and /work/priv under
  the repository's lockdir, at most once a day (`priv_gc`; logged as
  `tmpold` and `privgc` lines). Host 2's container layer, 2026-12-10:
  /tmp 1.8 GB (1.7 GB over a day old), ~/xo-ci/priv/.git 3.6 GB.
  On hosts 3 and 4 (containers on the Mac) ~/.cache/xo and /tmp live in
  the container's writable layer, on the same Docker VM disk as /work, so
  /work's free space counts them: `docker system df` showed 73.5 and
  68.7 GB of container layers (2026-11-16, ~/.cache/xo 37 and 36 GB, /opt/llvm 12 GB each). Nothing touched in the last
  60 minutes goes (an age prune of hour old files during a long sweep broke
  its later builds, 2026-11-02), and empty directories go only when as old
  (gotchas/empty-dir-prune-removes-live-build-dir.md). While the job runs
  a watcher checks /work every 60 s and, under 8 GB free, runs the cheap
  passes (build, testcc, testbin, /tmp, backend) to 12 GB with a 20 minute
  floor; it logs to /work/offload-prune.log. Why: measured 2026-11-13, the
  caches churn (host 2 wrote 11 GB of gocache and 4.5 GB of testbin in one
  hour, with under 20% of either read back), so an age prune before the
  job found nothing old while one gate filled the disk. Other /work
  directories: see the #845 and #1227 passes below. Tests: scripts/lead/offload-prune_test.sh
  (a tmpfs tree in a local Linux container). /work/in entries idle 6 h
  (OFF_PRUNE_IN_MIN) go on every job, except a put file under 24 h old
  (OFF_PRUNE_IN_PUT_MIN, by mtime) and the put files a live caller's puts
  ledger names for the host (OFF_PRUNE_IN_KEEP, from `offload.sh
  --puts-keep ENV`), which are also touched when a job starts (task #2107,
  2026-12-12; gotchas/offload-in-bundles-leak.md). A full walk that leaves /work
  under its target and frees under 1 GB writes `~/.cache/xo/.prune-dry`;
  for the next 60 minutes (OFF_PRUNE_DRY_MIN) jobs skip the walk unless
  free space fell by 1 GB (OFF_PRUNE_DRY_MB) since, and only files it
  removed count toward a pass's goal
  (gotchas/offload-prune-unreachable-target-walks-every-job.md). Since
  2026-11-24 (#845) every walk, before the dry check and however much is
  free, first removes this user's /work/gate* trees and /work/ab*.out
  outputs nothing wrote into for 2 days (OFF_PRUNE_STALE_MIN) that no
  process works in, and /tmp/xo-* and /tmp/go-build* nothing wrote into
  for a day (OFF_PRUNE_STALE_TMP_MIN); mtimes only. Since 2026-12-03
  (#1227) every walk also removes any other top-level /work directory of
  this user idle 48 hours (OFF_PRUNE_TOP_MIN: no file read or written,
  nothing changed) unless a process works in it or holds a file of it
  open, a running job names it (a process's arguments, or a job body
  `$OFFLOAD_JOB_TMP/off.*`), or it is priv, seed, tools, in, riscv64,
  offgate-keep, golden-trace, golden-pass, race, sdk-daily, cache,
  home, tmp (OFF_PRUNE_TOP_KEEP; a new store a lead script keeps across
  runs at /work's top level goes on that list); logged as
  `topdir`. Last verified: 2026-12-03. offload.sh writes each
  job's OFFLOAD-FREE-MB to `$LEAD/locks/hostfree/ENV` (gates too), and an
  offload-gate.sh lease carries `-disk=OFFGATE_MIN_FREE_GB` (12): heavyd
  skips a lane whose host's record is under it and at most 60 minutes old
  (HEAVYD_DISK_FRESH_MIN), and the lease's why names the host's free
  space (scripts/lead/heavyd/disk.go, TestDiskSkipsShortHost).
  `offload.sh --has-free GB` compares megabytes
  (gotchas/df-bg-rounds-up-free-space.md). Last verified: 2026-11-24.
  Since 2026-11-23 (#809) no pass removes a file of a cache entry
  (`~/.cache/xo/NAME/ENTRY`, `~/.cache/NAME/ENTRY`) a running process
  works in or holds open, nor of a build entry where anything changed
  within the floor, and every removed path is logged as `TIME PASS PATH`
  in `~/.cache/xo/prune.log` (OFF_PRUNE_LOG; trimmed past 20,000 lines)
  (gotchas/go-cache-trim-races-builds.md). The test runs without Docker on
  a Linux host with `PRUNE_TEST_UNSHARE=1` (a user and mount namespace;
  case 6 skipped).
  Last verified: 2026-11-16.
  The arm64 container runs 2 jobs at once (OFF_SLOTS=2 in offload.env;
  owner, 2026-10-30): slot 1 is `/work/offload.lock`, slot 2
  `/work/offload.lock.2`. A job that measures time or memory sets
  `OFF_EXCLUSIVE=1` and waits for both slots, so it runs alone
  (ab-host.sh sets it; its remote half then waits, at most
  AB_QUIET_MAX seconds (300), for the 1 minute load average to fall below
  AB_QUIET_LOAD (1), since an exclusive lease that starts as a long
  benchmark ends inherits its load: 8.03 on 12 CPUs on 2026-11-02, Last
  verified: 2026-11-02). It takes both at once or neither, so a plain job
  never holds a slot while it waits. A job that needs much of the host's memory
  (an LLVM golden run with clang, a big Go test) sets `OFF_MEM=1` (heavyd
  `lease -mem`; Xo Lang 2, 2026-11-07, after host 2 OOM killed clang in
  LLVM goldens and a Go test while several leases ran at once): it starts
  only when no other lease runs on its lane, and no lease starts beside it
  while it runs, as an exclusive one, but it does not wait for the host's
  no-lane runs (soaks), and the remote side takes one slot lock, not all;
  `heavyd status` shows it as `memory`. Gate aging (lead, 2026-11-08
  bottleneck review: gates waited 36 to 60+ minutes behind exclusive runs
  on host 2): once a memory lease (offload-gate.sh's gates) has waited
  HEAVYD_GATE_AGE_MIN (20; 0 off), no waiting exclusive lease starts on
  that lane before it, and the exclusive one says why in `heavyd status`;
  a running exclusive lease is not stopped (heavyd lanes.go GateAge,
  TestLaneDecide; Last verified: 2026-11-08). An exclusive lease that is
  also a memory lease is never its own aged gate, and a waiting exclusive
  lease holds the plain leases behind it (backfill aside) also while it
  defers to an aged gate, for at most HEAVYD_EXCL_HOLD_MIN (120; 0 for
  good) of waiting, and only with the starve rule below off; past that,
  plain runs start beside its wait (lead,
  2026-11-10: host 1's exclusive release-vs-go-http.sh waited from 05:41
  while its status named itself as the aged gate and plain steps started;
  heavyd lanes.go ExclHold, TestLaneDecide,
  TestLaneExclusiveHoldsPlainStream). Runs with no lane (OFF_NO_LANE=1)
  hold one host slot each (the host wrapper queues them like any run),
  so heavyd grants a lane's plain leases at most its slots minus the
  live no-lane runs on its host file (task #824, 2026-11-23: with 3 on
  host 2 it granted pass2's 3 slots and a prewarm waited at the host,
  silent, until its 50-minute bound; TestLaneDecideNoLaneHoldsSlots).
  They start outside heavyd, so an exclusive lease waiting for them could wait
  for good while new ones kept starting (task #321, 2026-11-18: Lang 2's
  timings waited 2h07m+ on the amd64 machine): an exclusive lease waits
  for the no-lane runs of every host file on its machine (the same
  OFF_HOST: amd64 and win), and once it has waited
  HEAVYD_EXCL_STARVE_MIN (20; 0 off), offload.sh starts no new no-lane
  run on that machine (`heavyd nolane ENV` exits 1 with the reason; the
  run waits, saying so once, with the cancel files that drop it:
  `~/xo-lead/locks/cancel/PID` or `/NAME`, as for a waiting lease, exit
  130; task #333, 2026-11-18, offload_nolane_cancel_test.sh; a file
  older than the run is for an earlier run with that name or PID and is
  removed, not read, here and in heavyd: task #440, 2026-11-19) and, once the no-lane runs end, the plain
  leases behind it in its lane drain, until it starts: the hold never runs out while the starve rule
  fires (#321 follow-up, 2026-11-18: at 120 minutes the hold let a plain
  run.sh start beside an exclusive waiting since 02:41) (heavyd
  lanes.go ExclStarve, NoLaneOK, TestExclStarveNoLane,
  TestExclStarveDrainsMachine, TestExclStarveOutlastsHold; Last
  verified: 2026-11-18). Past HEAVYD_EXCL_STARVE_MIN the lane drains
  for it (task #374, lead 2026-11-18): no new plain lease starts there,
  short, bounded, -long or ending by the latest running limit, whether
  it waits for slots or for a no-lane run; the leases running finish
  (TestExclStarveDrainsLane). The two exceptions it replaced (plain
  leases beside a wait for a no-lane run, and a -max that ended by the
  latest running limit) kept pass2 and amd64 busy while 30 s to 2 min
  timings waited 1 to 5 h (pass2 over 24 h: 559 of 1530 waiting minutes
  were 4 exclusive timings; plain leases waited 0). A gate that came after it no longer goes first by
  HEAVYD_GATE_AGE_MIN: gates go first until the exclusive has waited 20
  minutes, then it waits only for the runs already going (lead,
  2026-11-18, #317: amd64 perf runs waited 29 to 82 min while each x86
  gate sample started 0 s after the last; TestExclStarveStopsBackfill).
  A timing lane (HEAVYD_TIMING_LANES, default arm64 and amd64: host 1
  and the linux/amd64 host) takes a plain (non-exclusive) lease only
  with a -max of HEAVYD_TIMING_PLAIN_MAX_MIN (45) or less (task #379,
  2026-11-18: a 2h9m stdproven lease on amd64 held two exclusive
  timings for 2 hours). A longer one, or one with no -max, is refused
  with exit 79 and the reason (split it with SP_SHARD_MIN, or run it on
  hosts 2 to 4); a spec of several lanes (`arm64|pass2`) is refused only
  when every lane refuses, and runs in one that takes it. offload.sh
  defaults OFF_MAX_MIN to 45 for a plain job on those two hosts, and
  stdproven-offload.sh never places fuzz, race or stress evidence on
  the amd64 host or host 1 (lead, 2026-11-18: a websocket stress went to
  amd64): an unpinned run picks among hosts 2 to 4, and a run pinned to
  a timing host exits 2 with the reason; SP_TIMING_HOST=1 (the lead's
  OK only) lifts that, and amd64 then still takes only OFF_MAX_MIN of 45
  or less (TestScenarioTimingLaneCap, stdproven_offload_test.sh). Exclusive leases and leases back after a
  heavyd restart are not capped. Last verified: 2026-11-18.
  Half timings (task #347, 2026-11-19): a timing on the amd64 host
  (OFF_TIMING=1 with OFF_EXCLUSIVE=1) asks heavyd for `-half`. On a lane
  named in HEAVYD_HALF_LANES (default none; the lead sets `amd64` once
  heavyd runs it) heavyd gives it the lower or upper half of the lane's
  slots (1-3 or 4-6) and owns the lane against every other lease but one
  more half timing, so two timings run at once and no plain, memory or
  whole-lane lease starts beside either; a whole-lane timing waiting
  ahead keeps a later half timing behind it. The job takes only its
  slots' host locks and runs under `taskset` on its half of the CPUs
  (OFF_LANE_CPUS: 0-13 or 14-27; the halves are 7 whole cores each, no
  SMT pair split, and share the one 32 MiB L3). OFF_TIMING_WHOLE=1 asks
  for the whole host as before (a timing that reports absolute times
  rather than B/A, or one that uses more than half of the CPUs); on a
  lane not in HEAVYD_HALF_LANES `-half` is a whole-lane exclusive.
  stdproven perf and serverperf rows always ask for the whole host
  (stdproven-offload.sh sets OFF_TIMING_WHOLE=1; task #2251, 2026-12-14):
  Xo / Go times two programs, and a half lease moved brotli chunkall
  from 0.933 to 0.935 (all 28 CPUs) to 1.007 to 1.033 alone on 14 CPUs
  and 1.032 to 1.068 beside a timing on the other half
  (gotchas/perf-ratio-depends-on-cpus.md). The amd64 host's label is
  `linux/amd64 host`: `stdproven` writes it even when `-host` is bare
  `linux/amd64` or left out, and `stdproven-offload.sh` rewrites a bare
  label too (task #2408, 2026-12-17). Last verified: 2026-12-17.
  Evidence: two pinned null --ab runs, one per half, changed each other
  by at most 0.99% with three cache-resident workloads (null7: chacha
  seal and open, netip) and 1.29% with brotli enc11 and a 576 MB triad
  (null8), the paired spread at most 1.3x the solo one; beside a
  pass/fail job a timing drifts 20 to 30% (notes/xw-1/347/verdict.md).
  Both --ab sides already run from a tmpfs copy (#382): null6 found a cp
  copy of a binary on ext4 ran about 9% slower than the tar copy, and
  tmpfs removed it (TestHalfLanes, offload_wsl_job_test.sh). Last
  verified: 2026-11-19.
  A stdproven perf or serverperf timing on host 2 offers heavyd a move
  to the amd64 lane after SP_MOVE_MIN (5) minutes in pass2's queue (ADR
  0712 takes either host), relabelled there (`-host`, `-backends`) so
  the evidence names the host and arch it ran on; SP_ARCH_PIN=1 (a
  timing for an arm64 claim) or a perf part without `-host` stays put
  (#374, stdproven_offload_test.sh). After heavyd starts (a restart, an
  install), it grants no lane lease for 15 s (AdoptGrace), so the runs
  still going from before re-adopt their slots first (lead, 2026-11-07: a
  new lease took pass2's slot 1 in the same second an adopted run came
  back to it). A lane only: the amd64 and win
  lanes share one machine, so OFF_MEM=1 there does not hold the other
  side. Last verified: 2026-11-07. Jobs start in arrival order: each
  takes a ticket in `/work/offload.q`, and only the oldest live ticket may
  take a slot (one free slot for a plain job, every slot for an exclusive
  one), so a job behind an exclusive one waits for it (2026-10-30: nine
  jobs waited 33 to 92 minutes while slots went out of order and a
  waiting timing job held one idle). One exception, backfill (owner,
  2026-10-30): while the head ticket is an exclusive job and a long job
  (OFF_MAX_MIN over 180, the full tier's 300, or at 180 and already 20
  minutes in, since 2026-10-31) holds a slot, the oldest
  plain job takes the free slot, since the exclusive one cannot start
  before the long job ends (tier 31 held a slot about two hours while
  twelve jobs waited behind an exclusive --ab). heavyd's lanes backfill
  only a job that is not long itself (lead, 2026-11-03, writer
  preference): a backfilled long job kept backfill open after the jobs
  the exclusive one waited for had ended, so a chain of them could hold
  it off for good (scripts/lead/heavyd TestLaneExclusiveNotStarved;
  offload.sh's own ticket queue, used with OFF_NO_LANE=1, still
  backfills any plain job; Last verified: 2026-11-03). At most 2 arm64 jobs
  per agent, waiting or running: offload.sh counts the jobs of its
  Claude session and refuses a third with exit 5 (OFF_MAX_QUEUED,
  0 turns it off; lead, 2026-10-31: one agent had five --ab runs
  queued). A job whose process tree uses no CPU and starts no process
  for OFF_IDLE_MIN minutes (default 15, 0 off) is stopped with exit 125
  (lead, 2026-10-31: a bisect hung on stdin for 73 minutes). Every job's stdin is /dev/null on every host kind (ssh, WSL, Windows), so a job script needs no `exec </dev/null` of its own (#173, 2026-11-16; scripts/lead/offload_test.sh "a job reads an empty stdin"). Only arm64 jobs count (each records its pid in
  ~/xo-lead/locks/offq; since 2026-10-31 amd64 jobs no longer use up
  the cap). A job whose ssh connection drops (its Mac side stopped) ends
  on the host too, within about 15 s, and its ticket goes with it.
  Stopping a run (2026-11-02, after a stopped run went on on the amd64
  host and its cleanup deleted the next run's directories): each run has
  an id, and the host records the run's shell and its job (started with
  setsid) in /work/offload.runs/ID (ssh host) or ~/xo-ci/runs/ID (WSL and
  Git Bash). A TERM, INT or HUP to offload.sh (a TaskStop of the caller)
  stops the local ssh and then, through a second ssh, every process of the
  run on the host: the recorded PIDs and their descendants by /proc parent
  links, the job's process group, and on Linux the job's session, which
  also holds `timeout`'s own groups and orphans; TERM, then KILL after
  3 s; by PID and group, never by name. That second ssh runs in a
  process group of its own, since a TaskStop kills the caller's whole
  group a moment after its TERM. Output now streams line by line (perl,
  not tr and grep, which held it in a pipe buffer until the job ended).
  Tested 2026-11-02 with a TaskStop of a sleeping job on the first arm64
  host, the amd64 WSL host and Windows (nothing left, records removed),
  and in scripts/lead/offload_test.sh. A kill -9 of offload.sh, which
  runs no trap, ends its local ssh within 5 s (a watcher), and the ssh
  host's wrapper then stops the job as above; the WSL and Windows kinds
  have no such wrapper, so stop their callers with TERM. Last verified:
  2026-11-02.
  Since 2026-10-31 (decision 0451 stage 2) the queue, the exclusive and
  backfill rules and the cap live in heavyd's lanes: offload.sh waits in
  the lane for its host (`arm64` for the ssh host, `amd64` for the WSL
  one, or OFF_LANE in the host file) with `heavyd lease`, then runs the
  job as before; `~/xo-lead/agents/heavy.sh --status` lists every lane,
  who holds it and why each job waits. The cap is the lane's
  (`~/xo-lead/heavyd-lanes.conf`, `NAME SLOTS CAP`; 2 per agent on
  arm64), still exit 5. The host's own queue stays as a safety net and
  for jobs sent while no daemon answers (offload.sh then queues there as
  before); OFF_NO_LANE=1 skips the lane. offload-gate.sh (task #166,
  2026-11-16) makes OFF_LANE and OFFLOAD_ENV name one host before it
  bundles: OFF_LANE alone runs the gate on its lanes' host file (lanes of
  several hosts are refused), a lane of another host than OFFLOAD_ENV is
  refused (exit 2), and OFF_NO_LANE is refused for a gate
  (OFFGATE_NO_LANE_OK=1 for a deliberate one); `OFFGATE_PLAN=1` prints
  the host it chose. The arm64 host runs 3 jobs at
  once since 2026-10-31 (owner: OFF_SLOTS=3 in offload.env, `arm64 3 2
  offload.env` in heavyd-lanes.conf; an exclusive run still takes the
  whole host). A lane's slots in heavyd-lanes.conf and its host file's
  OFF_SLOTS must be equal: heavyd starts SLOTS leases and offload.sh runs
  OFF_SLOTS at once, so the rest hang on the host's lock until their
  -max (2026-11-18: amd64 6 against OFF_SLOTS=2 hung 4 of 6 jobs).
  heavyd writes `SLOTS drift lane ...` to heavyd.log at start and
  `heavy.sh --status` shows `SLOTS DRIFT` under the lane (SlotDrift,
  TestSlotDrift; Last verified: 2026-11-18). OFF_PRIORITY=1 puts a job ahead of every waiting job
  without it, exclusive ones included (it never stops a running one):
  for a run that confirms a fix to main or unblocks another agent, not
  for measurements (owner, 2026-10-31). A job that names no host file
  is routed to the first free lane of its kind (`arm64*`, `amd64*`), so
  adding a host is its env file plus one heavyd-lanes.conf line
  (`arm64-2 2 2 offload-2.env`); a job that names one (OFFLOAD_ENV, as
  ab-host.sh, tier.sh and amd64-run.sh do around their `--put`) stays on
  that host. Last verified: 2026-10-31.
- `bench/perf/jitter/alloc-split.sh MODE SPECS NAME ROUNDS` (Lang 3, 2026-11-02, the Lead's bottleneck
  review: host 1's exclusive lease held the builds of every revision): the builds of a /alloc comparison run on
  the second host (`alloc-build-remote.sh`, lane pass2, not exclusive: the revisions' bundle, one xobuild and
  one jitter server per spec, the base server from `$OFF_SEED`, the loadgen; MODE `last` builds every server
  from the last revision's `bench/perf/jitter/xo`, `own` from each revision's own tree), the tar of binaries
  (`bin/`, `env-pK`, `revs.txt`) goes second host, Mac (`offload.sh --get`, 43ca0e3d7), first host `/work/in`,
  and `alloc-measure-remote.sh` holds the exclusive lease for the quiet wait and the rounds only (servers on
  CPUs 0-5, loadgen 6-11). Default build place since 2026-11-02 (the Lead: a build waited 36 min for pass2 while
  host 1 sat idle): the Mac, `alloc-build-mac.sh` as a `HEAVY_CLASS=gate` job cross-building linux/arm64 with the
  darwin v0.35.0 xo (`XO_MAC_SEED`, default `~/xo-seed-0.35.0-21620368/xo/bin/xo`); `ALLOC_BUILD=host2` keeps the
  second host. SPECS are `REV[+VAR=VALUE...]`: the VARs apply to that server's xo build and run
  (`XO_ARM64_PAD=2`, `XO_DATA_SHIFT=64`). Measured on a two revision test: 33 s of build work off host 1 (warm
  caches); a cold compiler build per revision is minutes. Both hosts' `$OFF_SEED` must be the same version
  (v0.35.0 on 2026-11-02), since the base ratio is against it. Last verified: 2026-11-02.
  Since 2026-11-03 (Lead) every spec and the base release are built at each pad of `ALLOC_PADS` (default
  `0 1 2 3`) and `pads.py` judges each against the base by its median over pads (bench/perf/jitter/README.md).
- `scripts/lead/ab-host.sh BASE NEW NAME [--rounds=N] [--warmup=N] --
  self|self=a|edit PROG [FLAG...]|PROG [ARG...]` (`self=a`: BASE's
  compiler/xo as the self build's program, for a NEW whose compiler calls
  a std function BASE's std lacks; 2026-10-30) (lead, 2026-10-30: a wall `--ab` whose claim is not
  darwin specific runs here, so the Mac's measure windows serve only
  darwin claims and footprints): `xo bench --ab` of two committed
  revisions. One bundle of the commits the host lacks (since
  `refs/offload/sent`, which tier.sh shares and which a run advances
  only to a revision on main; `refs/offload-amd64/sent`
  with `OFFLOAD_ENV=offload-amd64.env`), then `ab-host-remote.sh` there:
  two detached worktrees under the priv lock, xo built at each with
  `OFF_SEED` (the host's cache when it has the build), caches off, and
  the self build (`self`: each side's xo builds NEW's compiler/xo with
  its own std, `--keep-loaded`), the warm rebuild of a program (`edit
  PROG [FLAG...]`: the front end and std half from warm caches in a
  private HOME and a backend cache per side, bin and run caches off so
  every round links, each side filling the std cache and building twice
  first, one copy of the program for both sides since its path lands in
  the debug strings; `FLAG...` are `xo build` flags, a `--targets=` among
  them the std cache's target too and the sides then build separately
  with `XO_SEPCOMP=1` from stdcache's store and facts (a cross build
  gets none by default), for a cross link's claim; 5 warmups
  by default) or a program directory built by each side and run
  with `ARG...`; 4 rounds by default (owner 2026-11-18, #163; decision 0340). The table
  streams back; the host keeps only the logs in `abNAME.out` (the two
  worktrees, the built xo and binaries, and the edit loop's caches go
  when the run ends, however it ends: 1.1 GB per run filled the disk,
  2026-10-30). No heavy.sh slot.
- `scripts/lead/offload-tier.sh SHA N SEED [BUNDLE]` (run through
  offload.sh): fetches the bundle into `/work/priv`, checks SHA out into
  `/work/tierN`, builds xo (`go run ./scripts/xobuild` with `XO_SEED`, or
  the host's cached xo of an ancestor commit; never the seed chain), then
  the steps above; logs in `/work/tierN.*.txt` (the checkout itself
  goes when the run ends).
- The lock on `/work/priv` (task #174; 2026-11-02 a fetch outside it
  died in index-pack while ab-host-remote.sh cleaned tmp packs): the
  directory `/work/priv.lockdir` holding "PID BOOTID", broken by a waiter
  when the holder is dead or from another boot. ab-host-remote.sh,
  stdproven-remote.sh, offload-amd64.sh and offload-tier.sh take it. A
  hand-written job writes `priv_lock` before its fetch, worktree add or
  prune (freed on exit, or early with `priv_unlock`), and offload.sh puts
  scripts/lead/privlock.sh before the body. offload.sh refuses (exit 2) a
  body that changes /work/priv (git fetch, worktree, checkout, reset,
  clean, gc, prune, pull, or rm) without the lock; `OFF_PRIV_OK=1` for a
  deliberate one; `offload.sh --priv-check FILE|-` shows the body as it
  would run, or the refusal, with no host. A lock directory with no holder
  file for over `OFF_PRIV_EMPTY_S` (60 s) is broken as dead, in privlock.sh
  and the remote scripts' copies (task #1548: a run stopped between its
  mkdir and the holder write hung every ab-host on host 1, 2026-12-05).
  Test: scripts/lead/privlock_test.sh.
  Last verified: 2026-11-16.
- A bundle for a host names local branches (`git branch -f tmp-X
  origin/main`, bundle tmp-X, delete it): `git clone X.bundle` copies only
  branch and tag refs, so a bundle of `origin/main` clones with no commits
  ("unable to read tree", 2026-11-07). `offload.sh --put` refuses (exit 2,
  before connecting) a bundle with a head under refs/remotes/ (task #175;
  OFF_BUNDLE_OK=1 for a deliberate one; `offload.sh --bundle-check FILE`
  answers locally). Test: scripts/lead/bundlerefs_test.sh.

  The amd64 host (OFF_KIND=wsl) gets a smaller prune in its job file's
  first lines, which write no file so they run on a full disk (2026-11-19,
  #404: its WSL disk reached 100%, 956 of 1007 GB, mostly ~/xo-ci/run*.out
  older than a day): under 100 GB free on /, each job deletes
  ~/xo-ci/run*.out and /tmp/off.* older than 24 hours, then prints
  OFFLOAD-FREE-MB for xw's host-disk-low (#135). A job body the host
  cannot write fails the job with OFFLOAD-RC=98 (a full disk had run the
  empty body as OFFLOAD-RC=0). A watcher beside each amd64 job writes a
heartbeat line every 30 s; once the write fails (the ssh is gone: WSL's
relay notices within about 2 minutes) or the job is past OFF_MAX_MIN plus
5 minutes, it stops the job's session and process tree (TERM, KILL after
10 s) and logs why in ~/xo-ci/runs/stopped.log. Each job's prune flags a
run still going whose job shell is gone (OFFLOAD-ORPHAN) or 10 minutes
past its OFF_MAX_MIN (OFFLOAD-OVERDUE); offload.sh logs these in
notes/offload-stalls.log. The stop (`JOB --stop`) is piped and writes no
file. Test: scripts/lead/offload_wsl_job_test.sh. Gotcha:
wsl-job-outlives-its-ssh.md.
  Last verified: 2026-11-19.

## Host keys and moving addresses (task #1409, 2026-12-04)

Host 2 is a laptop that moves between a dock's Ethernet and another
link, with a MAC address that may rotate, so its DHCP address changes.
offload.sh sources offload-resolve.sh after it reads the host's env file:

- Every ssh and scp checks the key pinned under the env file's name
  (`-o HostKeyAlias=offload-arm64b -o UserKnownHostsFile=$L/offload-known_hosts
  -o StrictHostKeyChecking=yes`): never a new key. The pin file
  (`~/xo-lead/offload-known_hosts`, mode 600, outside any repository) is
  written once per host from `~/.ssh/known_hosts` (where accept-new put
  the keys), else from the keys the host shows at its first resolve.
- An address verified in the last OFF_RESOLVE_TTL_S (900 s) is used with
  no probe; otherwise one `ssh-keyscan -t TYPE` of a pinned key type
  checks it (one unauthenticated connection: OpenSSH 10's
  PerSourcePenalties counts them against the Mac, see
  gotchas/sshd-penalties-mac-one-source.md).
- When OFF_HOST does not answer, or answers with keys that are not
  pinned, it tries the env file's `OFF_HOSTS` (known addresses,
  spaces or commas), then `OFF_MDNS` (NAME.local), then, only for a host
  whose env file sets `OFF_MOVES=1` (host 2), a /24 scan of the
  Mac's IPv4 networks on OFF_PORT (64 probes at once, 3 s each; macOS's
  nc needs `-G` for that bound: with `-w` alone one scan took 11 min, 27 s
  after). It takes only an address whose ssh-keyscan shows a pinned key,
  rewrites OFF_HOST in the env file (mode 600; the old address kept in
  OFF_HOSTS) and sends a `host.addr` event to xw (how=known, mdns, scan or
  mismatch). xw alerts the lead on how=scan (host-moved) and how=mismatch
  (host-key-mismatch); known and mDNS finds raise nothing.
- Nothing found: offload.sh exits 4, "unreachable: no address answers
  with its pinned ssh key". A container host (OFF_DOCKER) is never
  searched for: when its probe fails, offload.sh starts its sshd through
  `docker exec` if it is not running, then probes once more (this
  replaced the banner read before every call).
- Reattach (OFF_REATTACH_MIN, default 10, 0 turns it off): on the arm64
  hosts the wrapper writes all the job prints to
  /work/offload.runs/RUNID.out and a tail streams it to the ssh. When the
  ssh drops after the job started, the job runs on for OFF_REATTACH_MIN
  minutes. offload.sh finds the host again (one forced probe) and
  reattaches every 15 s, the stream resuming after the last line it had.
  The verdict is the job's own status. A job not reattached in time is
  stopped as before ("ssh went"). The .out and .rc files stay after the
  run for a late reattach, and the next wrapper prunes those an hour
  old. An ssh that never started the job ends at once with exit 4, as
  before.
- heavyd's reach probe (#693) starts the same search in the background
  when a host with `OFF_MOVES=1` is DOWN (never for a fixed host or the
  stopped winarm VM), at most once in HEAVYD_RESOLVE_SEC (300 s) per host
  file; the next probe reads the rewritten file.
- offload-gate.sh, ab-host.sh and amd64-run.sh reach hosts only through
  offload.sh, so each of their calls resolves the address.
- Addresses never go to tracked files or the scripts' output (the host's
  env name only); they are in the env file and xw's host.addr events.
- A host whose key really changed (a rebuilt container): check the new
  key out of band, then remove its lines from offload-known_hosts; the
  next run pins again from known_hosts.

Observed 2026-12-04 (evening): host 2 did not answer at its recorded
address; the scan found it by its pinned key elsewhere on the LAN, and
less than an hour later it answered at the recorded address again.
Tests: scripts/lead/offload_resolve_test.sh (fake nc, ssh-keyscan,
ssh-keygen and xw), offload_probe_test.sh (probe connections per call,
fake tools), heavyd TestUnreachableLaneResolves, and offload_test.sh's
reattach cases on host 2 (`OFFTEST_ONLY=reattach`; OFF_TEST_DROP_S
closes the first ssh mid-job).
Last verified: 2026-12-04.

## The host's setup

A plain `golang:1.26.1-trixie` container (Go 1.26.1, since 2026-11-13 go1.26.11 in
`/usr/local/go` with the image's tree kept as `/usr/local/go.go1.26.1`; Debian trixie, 12
CPUs, 39 GB) with ssh on a mapped port and password login, set up by hand
on 2026-10-29. Recreated by the owner on 2026-10-30 after its ext4 /work
went emergency read only (at 60% of 453 GB, a filesystem error, not a
full disk): now with `--init` (docker-init as PID 1 reaps orphans; the old
`sleep infinity` PID 1 had piled up 42,652 zombies) and an 89 GB disk, so
clean up /work after each job. Recreated again the same day (owner,
2026-10-30 afternoon) with `--security-opt seccomp=unconfined` for perf;
/work survived (a volume), the system did not, so the lead reran the setup
(perf, tini, the second slot's lock, /work/in, the public 0.35.0 seed as
OFF_SEED). perf runs, but the VM exposes no hardware counters (no
armv8_pmuv3 under /sys/bus/event_source/devices; instructions and cycles
are `<not supported>`), so instruction sweeps (bench/perf/sweep.py) run on
the Mac (Last verified: 2026-10-30). Its /dev/shm is Docker's default,
tmpfs with noexec (2 GB), it has no other exec tmpfs, and jobs run as uid
1000 with no capabilities, so nothing in it can stage a program for
`xo bench --ab`: since task #382 a staged --ab there exits 2 naming
XO_BENCH_STAGE (before, every round failed with "permission denied").
Staged timing on host 1 needs the container created with `--tmpfs
/dev/shm:rw,exec,nosuid,size=8g` (an owner recreate; /work is a volume
and survives); until then `--in-place` runs, with the #347 bias of up to
9% between files written differently (Last verified: 2026-11-18). The lead reinstalled the list below
(openssh-server first: `apt-get install openssh-server`, `mkdir -p
/run/sshd`, PermitRootLogin and PasswordAuthentication in
/etc/ssh/sshd_config.d/, `/usr/sbin/sshd`, which a container restart does
not restart; the Mac's known_hosts entry changes with the host key):

- upstream LLVM 23.1.3 in `/opt/llvm` (the CI runners' version and
  SHA-256), `clang.cfg` with `-fuse-ld=lld` and `-mcpu=native`;
  `/etc/profile.d/xo.sh` puts `/opt/llvm/bin` and Go on PATH and sets
  `XO_CC=xo-cc` (`/usr/local/bin/xo-cc`, clang with `-mcpu=native`);
- nodejs, make, gcc, python3, time, flock;
- valgrind 3.24.0 (host 1; installed 2026-12-10 with the owner's OK,
  as root through host-setup/rootrun.sh; arm64-host-setup.sh's apt line
  has it, so a rebuilt host keeps it). Last verified: 2026-12-10;
- the user `xo` (tests run as non-root: as root, the permission goldens
  such as fs_ops_edges print other output);
- the seeds: each private seed in `/work/seed/xo-SEED-linux-arm64`
  (newest 0.52.0-38164047 on hosts 1 to 4; last verified: 2026-11-15);
  a gate's remote builds with the newest seed there that is an ancestor
  of its commit (by the commit in the directory's name: the host's
  repository has no tags), and `OFF_SEED` (0.52.0 on the arm64 hosts
  since 2026-11-15) is the one jobs name. seed-upload.sh unpacks each new
  seed on every host and points `OFF_SEED` at it
  (scripts/lead/seed-place.sh; toolchain.md "Cutting a seed" step 3b). The base of a
  comparison does not follow the seed (2026-11-03): `alloc-split.sh`'s
  base server is built by `ALLOC_BASE_XO` (the Mac build: a darwin xo,
  default `XO_MAC_SEED`, v0.35.0; `ALLOC_BUILD=host2`: required) and
  release-vs-go.sh's http section by `HTTP_BASE_XO` (required), each the
  release compared against.
- `/work/azure1-specs` (the second host; owner Xo Azure 1, 2026-11-07):
  the Azure port's spec cache, the azure repo's `codegen/.specs` (a
  pinned commit's folders and its `.store` partial clone, about 1 GB),
  kept between the Azure differential batches. Each batch job sends only
  the files changed since its last run and points its run's
  `codegen/.specs` at it; the job's trap removes its own run directory
  and leaves this one. Delete it to free the space; the next batch sends
  it whole again.

### WebAssembly tools (owner-approved 2026-10-30, decisions 0405 and 0447)

Installed under /work/tools (it survives container recreates), pinned:
wasmtime 50.0.1, wasm-tools 1.263.0, TinyGo 0.44.0 (go1.26.1, LLVM 22.1.4),
Rust 1.99.1 (rustup, minimal profile) with the wasm32-wasip2 target. A job
uses them with

```
export RUSTUP_HOME=/work/tools/rustup CARGO_HOME=/work/tools/cargo PATH=/work/tools/bin:$PATH
```

The Rust homes belong to the job user xo, so cargo can fetch crates; the
rest is root-owned and read-only to jobs. About 2.0 GB. To upgrade, unpack
the new release beside the old one and move the symlink in /work/tools/bin.
Last verified: 2026-10-30.

## Findings (2026-10-29)

- internal/llvm takes 30 minutes there against 46 to 56 on the loaded Mac.
- clang's generic armv8 target rejects `eor3` (SHA-3) and, before
  1b0a7dcb9, `crc32x`: `-mcpu=native` in clang.cfg.
- Ten internal/llvm tests fail only on Linux arm64 (the list in the lead's
  notes, `offload/linux-arm64-llvm-fails-2026-10-29.md`), assigned to
  Xo Lang 3.

## The second linux/arm64 host

The owner's second machine (2026-11-01): the same container setup on an M5
Pro Mac, at a private address in `~/xo-lead/offload-arm64b.env` (18 CPUs, 23
GB VM, 3 slots since 2026-11-02, at most 2 per agent), lane `pass2`.
A full `internal/llvm` run there takes the whole host (`OFF_EXCLUSIVE=1`):
beside other jobs clang is `Killed` at the container's memory limit, which
reads as a failed golden (2026-11-02). The first host runs on an M4 Pro. The second
has `--cap-add=SYS_NICE` and `--ulimit rtprio=99`, which the first host lacks.
A job uses them with `OFF_RTPRIO=1` (offload.sh starts it as xo through
setpriv instead of `su - xo`): su's pam_limits sets rtprio to 0 whatever
limits.d says, so a plain job's `chrt -f` fails (Last verified: 2026-11-02). Same packages, LLVM, seed and WebAssembly tools as
above. Use it for pass/fail runs, with `OFFLOAD_ENV=offload-arm64b.env` on
both `--put` and the job, and a whole bundle the first time (a bare
`offload.sh` job stays on the first host, since agents' jobs lean on files
there). Its commits sent are in `refs/offload-arm64b/sent`. Memory-heavy runs
(the tier's selfhost and llvm steps) stay on the first host.

Timing on host 2 (xo-4c, task #429; Last verified: 2026-11-20): the
container runs in a Linux VM on Apple silicon with 18 vCPUs and no
hardware performance counters (`perf stat` gives `<not supported>` for
cycles and cache events; `perf record` samples the software clock and
`perf annotate` prints nothing), so instruction counts come from
callgrind, and time from wall clocks. A short CPU loop is bimodal from
run to run even in an exclusive lease at load 0.04: the gobridge `none`
loop takes about 5 or about 8 ms, Go's own twin as much as Xo (300
interleaved rounds: 60 of Go's and 87 of Xo's over 7.5 ms). Pinning to
one core (`taskset -c 2`) and GOMAXPROCS=1 do not remove the slow mode,
so it is the VM, not thread migration in the program. A 5 to 20 round
median can land in either mode (20 rounds gave Xo / Go 1.04, 300 rounds
1.15); decision 0726 proposes how perf evidence reads such rows.

Host 2 also runs a search over data in the first 64-byte line of a page
4 to 8 times slower (xo-4c, task #429; Last verified: 2026-11-20): Go's
strings.Index on a 32-byte text, 2,000,000 calls, one process per page
offset, took 20.0 ms at offset 0 (and 4096, 8192), 33.6 ms at offsets 1
to 63, and 4.2 to 4.5 ms at every other line of the page; the Mac shows
no such effect (3.7 to 6.4 ms throughout). Source:
~/xo-lead/notes/xo-4c/429-bytes-gap-2026-11-20.md "Placement sweep"
(s726/off/h2e.out, h2f.out, mac-a.out). A timing on host 2 that moves
between builds with the same hot code can be its data's page offset;
check where the data lands before blaming the change (see also
gotchas/go-string-literal-alignment.md). Two binaries of identical code
can also keep different speeds within one lease (a whole-binary
effect), so compare builds interleaved in one lease, never across
leases.

riscv64 tools on host 2 (decision 0645, Lang 1; Last verified: 2026-11-15):
/opt/llvm/bin has clang, llvm-mc, llvm-readelf and llvm-objdump 23.1.3 with
the riscv64 target. Its clang.cfg forces `-mcpu=generic`, which riscv64
rejects, so pass `--no-default-config` (gotchas/riscv64-host-tools.md).
qemu is not installed and the job has no sudo. `apt-get download qemu-user
libc6-riscv64-cross` plus `dpkg-deb -x` unpack it under /work/rvtools/root,
and `qemu-riscv64 -L /work/rvtools/root/usr/riscv64-linux-gnu PROG` runs a
glibc program. The script is the lead notes' `lang1/rv/qemu2-remote.sh`.

h2spec on host 2 (owner-built, 2026-11-17): `/home/xo/h2spec/bin/h2spec`,
built from tag v2.6.0, commit 70ac2294010887f48b18e2d64f5cccd48421fad1. Its
`--version` prints "2.0.0 (Unknown)" because the version comes from build
ldflags; the commit is what identifies it. std/http's HTTP/2 row runs it
against an Xo server on the host (spec/std.md HTTP/2, std-coverage.md).
Last verified: 2026-11-17.

**`--ab` stays on the first host.** The lane's name is outside `arm64*` so
`ab-host.sh` does not pick it, because of these controls: identical compiler
and std on both sides (8fe1f704b and d1cd6520c, a script-only commit), self
build, 3 rounds, sides swapped between runs:

| host | wall B/A | CPU B/A | max RSS B/A |
|---|---|---|---|
| second (M5 Pro) | 0.957, 0.980, 1.040 | 0.930, 0.996, 1.048 | 0.999, 0.999, 0.994 |
| first (M4 Pro) | 1.004, 1.001 | 1.007, 1.002 | 1.007, 1.006 |

The verdict column called three of the second host's wall readings "better"
or "worse" and one of the first host's "worse" with identical code, so a
verdict at 3 rounds is not proof: read a small ratio against this table. On
the first host a wall ratio beyond about 1% is real; RSS read 0.6% higher on
side B whichever revision it was, so an RSS ratio within about 1% is not a
claim. The owner was using the second host's Mac during these runs (owner,
2026-11-01), which Linux's load guard cannot see, so that use is the likely
cause. Three more controls in the same conditions read wall 0.994, 0.987, 1.059.
Rerun the controls with that Mac idle before routing `--ab` there; timing runs
are only valid while it is idle. Last verified: 2026-11-01.

### linux/riscv64 under qemu-user (lead-approved 2026-11-08, decision 0571)

Hosts with it: 2 (2026-11-08), 4 (2026-12-02, #1173) and 3 (2026-12-14,
#2182: qemu-riscv64 10.0.13); host 1 has none. offload-gate.sh leases a
riscv64 step on hosts 3, 4 and 2 only, host 3 first, with OFF_PIN=1.
Last verified: 2026-12-14.

`scripts/riscv64-toolchain.sh` installs, under /work/riscv64 only (no
root, no system packages, no binfmt registration), the static qemu-user
for the host's architecture (trixie's qemu-user, which is static since
qemu 10; qemu-user-static is a transitional package there with no
binaries, and the script takes whichever holds qemu-riscv64) and a
riscv64 glibc sysroot: libc6,
libc6-dev, linux-libc-dev, libgcc-s1, libgcc-14-dev and libstdc++6 from
Debian trixie. Everything comes from deb.debian.org and is checked:
Release by its detached signature (Release.gpg) against the host's
debian-archive-keyring with sqv (the host has no gpgv: trixie's apt
verifies with Sequoia's sqv; the script takes gpgv where sqv is
missing), the Packages indexes by their SHA256 in Release, each .deb by
its SHA256 in the index; `dpkg-deb -x` unpacks them, so no maintainer script runs.
Run it through offload.sh with a lease, as job user xo:

```
OFFLOAD_ENV=offload-arm64b.env OFF_LANE=pass2 ~/xo-lead/agents/offload.sh scripts/riscv64-toolchain.sh /work/riscv64
```

A job then builds with `XO_LINUXSYSROOT=/work/riscv64/sysroot xo build
--backend=llvm --targets=linux/riscv64` and runs the binary by naming
qemu: `/work/riscv64/qemu/usr/bin/qemu-riscv64 BINARY` (the script
prints the path), with `-L /work/riscv64/sysroot` for a binary
that is not static. Rerunning the script rebuilds the directory from
scratch (it unpacks into /work/riscv64.new, then renames it).
sqv is the host's own /usr/bin/sqv, already installed before this setup
(a diagnostic run on 2026-11-08 found it there and no gpgv); the script
installs no system package and fetches no verifier, so the chain of trust
is the host's Debian install (its sqv and debian-archive-keyring).
Installed on host 4 on 2026-12-02 (qemu-user 1:10.0.13+ds-0+deb13u1, task
#1173, while host 2 was out). Installed on host 2 on 2026-11-08: Debian 13.7's qemu-user
1:10.0.13+ds-0+deb13u1, libc6 2.41-12+deb13u4, linux-libc-dev
6.12.94-1, libgcc 14.2.0-19.
Last verified: 2026-11-08.

### Kept directories on host 2

- `/work/conf` (452 MB, rebuilt 2026-11-08; Last verified: 2026-11-08): Google's protobuf v29.3 `conformance_test_runner` and
  `protoc` (cmake build tree with abseil 20240116.0 and jsoncpp 1.9.6 as modules), plus `run/` with `set.bin` (FileDescriptorSet of
  test_messages_proto3.proto, test_messages_proto2.proto and editions/golden's two editions files, `protoc -I src/src -I src --include_imports`). It is a tool, not scratch:
  do not delete it in a cleanup. Rebuild (about 10 minutes, plain lease on host 2): unpack the Kitware cmake 3.31.6 linux-aarch64
  tarball into `/work/conf/cmake`, extract protobuf-29.3.tar.gz into `src` (strip 1), `git clone --depth 1` jsoncpp 1.9.6 and abseil-cpp
  20240116.0 into `src/third_party`, then `cmake -S src -B build -DCMAKE_BUILD_TYPE=Release -Dprotobuf_BUILD_CONFORMANCE=ON
  -Dprotobuf_BUILD_TESTS=OFF -Dprotobuf_ABSL_PROVIDER=module -Dprotobuf_JSONCPP_PROVIDER=module` and `cmake --build build --target
  conformance_test_runner protoc -j10`. Run: see test/protoconf/README.md; `offload.sh --put` files are root owned, so copy the
  testee before chmod +x.

## The linux/amd64 host

The owner's second machine (2026-10-29): a 16-core x86-64 box running
Windows with OpenSSH (password login, user `xo`, no administrator) and a
WSL2 Ubuntu 24.04 distribution for that user (28 CPUs; the machine has
96 GB, of which its `.wslconfig` gives WSL 62 GB: MemTotal 65,843,224 kB,
last verified 2026-11-17; raising the cap is the owner's, on Windows). Its values live in `~/xo-lead/offload-amd64.env` (mode
600) with `OFF_KIND=wsl` and `OFF_SEED` the WSL path of the 0.37.0
linux-amd64 seed (`~/xo-ci/seed-0.37.0/xo/bin/xo`; Windows itself uses
`~/xo-ci/seed-0.37.0/xo/bin/xo.exe`; the private seeds in `~/xo-ci/seed-SEED`, newest 0.52.0-38164047 in WSL and Windows, last verified: 2026-11-15); WSL has clang 18, lld,
llvm, build-essential, expect and Go 1.26.11 in `~/go-sdk/go` (since 2026-11-13, 1.26.0 kept as
`~/go-sdk/go.go1.26.0`; last verified: 2026-11-13; on PATH from
`~/.profile`). Windows' own shell is cmd.exe, so offload.sh sends a job
there as a file: scp (`-O`, the legacy protocol, which both hosts take)
to `%USERPROFILE%\xo-ci\off`, then `wsl -e bash -l` on it under
`flock ~/xo-ci/offload.lock`.

Not for HTTP throughput (Xo Lang 2, 2026-11-02): loopback HTTP inside WSL2
there runs about 20 times below the linux/arm64 hosts for Go and Xo alike
(bench/perf/jitter /alloc at 32 connections: Go 3,600 req/s at 870 to 920 us
CPU a request, Xo 8,100 to 8,600 req/s at 630 to 660 us), so the host's
network stack, not the program, sets the number
(gotchas/wsl2-loopback-http-throughput.md). Use it for amd64 correctness and
CPU-bound timings; HTTP throughput needs bare Linux. Last verified: 2026-11-02

- `scripts/lead/amd64-run.sh REV NAME [GOLDEN|all|sample|passes ...]` sends REV
  as a bundle (the commits since `refs/offload-amd64/sent`) and runs
  `scripts/lead/offload-amd64.sh` there: xo built natively at REV with the
  seed, then `scripts/linux-goldens.sh` with `--backend=amd64` and no C
  toolchain (as scripts/docker-goldens.sh). The default `sample` is
  scripts/docker-amd64-sample.txt. Logs stay in `~/xo-ci/runNAME.out` in
  WSL. Unlike the Docker run on the Mac, nothing is emulated (no Rosetta)
  and xo is the native backend's, not a Go backend cross build.
- `scripts/lead/amd64-run.sh REV NAME script PATH [ARG...]` (Xo Lang 2,
  2026-11-07, the lead's bottleneck review: host 1 had 44 lease waits of
  3 minutes or more in 3 hours while this host sat idle) runs any script
  of REV's tree instead of the goldens, for pass/fail jobs: the same
  bundle, priv lock and detached worktree, xo built with the host's seed,
  then `bash PATH ARG...` from the tree's top with `XO_CLI` set to that
  xo and its `bin` first on PATH. The output streams back and stays in
  `~/xo-ci/runNAME.out/script.txt`; the exit status is the script's; the
  tree is removed when the run ends, however it ends. Last verified:
  2026-11-07.
- `passes` (with or without goldens: `all passes`, which tier.sh runs
  every 8 hours) is the x86 counterpart of internal/arm64's
  TestGoldenPassesOff (2026-11-02): the pass hunt's goldens (`pass_*`,
  `slp_*`, `rc_empty_*`) built with `--backend=amd64` and each x86 only
  optional pass of compiler/arm64/passes.xo off alone (`XO_PASSES=-x86_...`,
  which also bypasses the backend and function caches), then with every
  optional pass off, each against its want.txt. A failure prints
  `FAIL NAME with XO_PASSES=-PASS` (or `BUILD ...`), which tier.sh's
  summary picks up; outputs in `~/xo-ci/runNAME.out/passes-PASS`.
- First runs (2026-10-29, main aa9c8794d): xo built natively in 222 s
  (1 s when the host's cache has it); the 48 goldens of the sample in
  33 s, against about 15 minutes in Docker on the Mac; `all` (433, less
  the `use_c_*` goldens, which need clang) in 183 s, which found
  http_wire and http_stream red on every backend.
- Windows itself (`~/xo-lead/offload-win.env`, `OFF_KIND=win`): Git Bash
  from PortableGit 2.56.0 in `%USERPROFILE%\tools\git` runs the job, Go
  1.26.11 in `tools\go` (since 2026-11-13; 1.26.0 kept as `tools\go.go1.26.0`; last verified: 2026-11-13), the 0.34.0 windows-amd64 seed in
  `C:\Users\xo\xo-ci\seed\xo`. `OFFLOAD_ENV=offload-win.env
  scripts/lead/amd64-run.sh REV NAME [sample|all|GOLDEN...]` builds xo
  natively on Windows (229 s cold, 14 s cached) and runs the goldens
  there (windows/amd64; `want_windows.txt` where a golden has one,
  scripts/golden-run.sh); commits sent are `refs/offload-win/sent`. The
  priv repository sets `core.autocrlf false` (Git for Windows' default
  CRLF checkout broke go.mod). Git Bash has no flock: locks are
  directories (`~/xo-ci/offload.lockdir.N`, stale when its shell is gone).
- clang on Windows (owner, 2026-11-21, xw decision #256, task #633): LLVM
  23.1.6, the official `clang+llvm-23.1.6-x86_64-pc-windows-msvc.tar.xz`
  (sha256 16af05919cf36958dfb4ddaa4fc4d9d4ff577f5daeb76bc112ea49cd8ced82b2)
  unpacked in `C:\Users\xo\tools\llvm-23.1.6` (4.0 GB), its `bin` on PATH
  in `~/.bash_profile` (Git Bash `-l`, so every offload job) and in the user
  Path. TestDevEdgesOwnStd and TestLSPUseCNative run and pass with it
  (1abba25a4e). clang finds MSVC's C library and the Windows SDK itself
  (owner, 2026-11-21, xw decision #258): Visual Studio Build Tools 2026
  18.12.1 (18.12.12412.261) in `C:\Program Files (x86)\Microsoft Visual
  Studio\18\BuildTools`, MSVC 14.52.37025, Windows SDK 10.0.26100.0 in
  `C:\Program Files (x86)\Windows Kits\10`, installed quietly from
  Microsoft's bootstrapper (`https://aka.ms/vs/18/stable/vs_buildtools.exe`,
  Authenticode Microsoft Corporation, `--quiet --wait --norestart --add
  Microsoft.VisualStudio.Workload.VCTools --includeRecommended`). With it
  native_sqlite and native_sqlite_file build and pass (1abba25a4e), and
  offload-amd64.sh's goldens on Windows use this clang (goldclang,
  baf0cd69e2; `all` then keeps the use_c_* goldens). Last verified: 2026-11-21.
- Cold Windows builds until the 0.37 seed (2026-11-03, decision 0318's
  2026-11-03 addendum): the 0.34.0 and 0.35.0 seeds cannot build main on
  Windows since the async stub change (their emitter defines no
  xo_async_stub, which xobuild's smoke build links). An xo of its first
  commit (built before the rebase that made it ffdfe7d76 on main) with its
  std is kept in
  `C:\Users\xo\xo-ci\seed\xo-7950290dbbb8` (`~/xo-ci/seed/xo-7950290dbbb8/bin/xo.exe`
  in Git Bash); pass it as the seed (`XO_SEED`, or a script's SEED
  argument) for a Windows build that has no cached ancestor build. Delete
  it once the 0.37 seed is on the host. Last verified: 2026-11-03.
- Windows privileges (owner, 2026-10-30): Developer Mode is on, so user
  xo creates symbolic links without elevation, and xo is an
  administrator with LocalAccountTokenFilterPolicy=1, so jobs on the box
  run elevated and `\\localhost\C$` (an admin share) works. With them
  fs_create_new, fs_files, fs_ops_edges, fs_walk_dir and fs_paths_os pass
  natively (main 4e39e0456); fs_symlink_info passes once a relative
  directory link is made a directory link (std/changes/prelude.md,
  2026-10-30). A golden that passes there may still fail for an
  unprivileged Windows user (no Developer Mode, no admin share).
  Last verified: 2026-10-30.
- The lead's full tier (tier.sh) runs the windows/amd64 sample here on
  every tier since 2026-10-30 (owner: no routine run covered native
  Windows), logging to `~/xo-lead/agents/lead-tierN-win-cmd.log`; a
  failure fails the tier. After the sample it runs cmd/xo `TestDebug*`
  there (task #683, 2026-11-22: 0.55.0's windows debugger regression,
  #681, was first seen at release verify): `scripts/lead/win-debug-run.sh`
  cross-builds xo.exe on the Mac (the box's own seed is not used; on
  2026-11-22 its 0.54.0 seed could not build main) and runs
  `scripts/lead/win-debug.sh` from the commit's tree there, logging to
  `lead-tierN-windbg-cmd.log`; tier-check.py's step `windows/amd64
  TestDebug` fails when a test fails or none passed.
- Slots: `OFF_SLOTS=2` in both of this machine's host files, so two jobs
  run at once per side (WSL and Windows), four in all; the arm64
  container stays at one (owner, 2026-10-29). The one repository's fetch
  and worktree change take turns (`~/xo-ci/priv.lockdir`).
- Goldens run `XO_GOLDEN_JOBS` at once (scripts/linux-goldens.sh; the
  offload job uses half the host's CPUs): all 433 on WSL in 20 s instead
  of 183. Under parallel load the host answers a dial to 192.0.2.1 with
  "Network is unreachable" instead of a timeout, so
  net_lookup_dial_timeout fails there until its output stops naming the
  error (Lang 2, 2026-10-30).

### FreeBSD VMs under QEMU (owner-approved 2026-11-08, decision 0573)

The amd64 host runs FreeBSD guests for what a cross build cannot prove
(the kernel's answers: syscalls, umtx, thr_new, kqueue, signals). The
owner set it up on 2026-11-08: the WSL user `xo` is in the `kvm` group
(`/dev/kvm` read-write from an offload job), and qemu-system-x86,
qemu-system-arm, qemu-efi-aarch64 and ovmf 8.2.2 are installed
(`/usr/share/ovmf/OVMF.fd`, `/usr/share/qemu-efi-aarch64/QEMU_EFI.fd`).
There is no dosfstools, mtools or ISO writer, so a guest's input is an
ISO 9660 image the Mac makes. Last verified: 2026-11-08

- Image: FreeBSD 14.5-RELEASE `BASIC-CLOUDINIT-ufs.qcow2` from
  download.freebsd.org VM-IMAGES (amd64, and arm64-aarch64 for a TCG
  guest), its sha256 checked against the directory's CHECKSUM.SHA256,
  cached unpacked in WSL's `/home/xo/xo-ci/l1fbvm/fbvm-cache` (WSL's own
  disk; the Windows home `/mnt/c/Users/xo` is slow for a VM disk). Each
  run boots a qcow2 overlay of it, removed after.
- Input: a NoCloud seed, an ISO 9660 image labeled `cidata`
  (`hdiutil makehybrid -iso -joliet -default-volume-name cidata` on the
  Mac) with `meta-data`, a `#!/bin/sh` `user-data` and the cross-built
  programs. FreeBSD's nuageinit finds it (`/dev/iso9660/CIDATA`, any
  case), runs the user-data late in boot, and has unmounted the seed by
  then, so the script mounts it again, copies the programs to /tmp, runs
  `run.sh`, prints between `XO-FB-BEGIN` and `XO-FB-END` on
  `/dev/console`, and powers off (`-nographic -no-reboot`: the serial
  console is QEMU's stdout).
- Run: `qemu-system-x86_64 -enable-kvm -cpu host -m 4096 -smp 4`, the
  overlay and the seed as virtio disks, user networking. A boot to the
  user-data takes about a minute under KVM. `truss` is in the base
  system, so a failing program is rerun under it in the same boot.
- Tools (Xo Lang 1, not yet in scripts/lead): `fbvm-seed.sh PAYDIR
  OUT.iso` on the Mac, `fbvm-run.sh ARCH SEED.iso [TIMEOUT_S]`, which
  puts the seed and `fbvm-remote.sh` up through the Windows home's
  `xo-ci/l1fbvm` (offload.sh `--put` paths are relative to the Windows
  home) and runs it under the host's offload lock, in
  `~/xo-lead/notes/lang1/`.
- First result (2026-11-08, xo of main 739e256b6): a freebsd/amd64 hello
  maps memory and sets its FS base, then calls syscall 293 (Linux's
  `pipe2`) from the poller's start (std/native/llrt poll.xo ev_init) and
  dies with SIGSYS.

## The tier's host steps (lead, 2026-11-01)

`tier.sh` runs `offload-tier.sh` as one `offload.sh` call per step
(prepare, gen, fuzz, selfhost, llvm, cmd, finish), so each step is its own
lease and a waiting `--ab` runs between steps instead of waiting for the
whole tier (tier 34 held the lane 1h18m; `--ab` runs waited up to 1h16m).
A Mac tier step the memory cap stops (exit 143) runs once more at `GOFLAGS="-p=6 -parallel=8"` (`TIER_RERUN_GOFLAGS`); llvm reruns as 5 heavy.sh jobs one after another (`XO_GATE_LLVM_SHARD=K/4`, 16 GB each, named `lead-tierN-mac-llvm-sK`; `TIER_LLVM_SHARDS`, `TIER_SHARD_GB`; task #707). Last verified: 2026-11-22.
Last verified: 2026-11-01

- The offload host also runs the tier's `stdwasm` (every std test module
  on wasm, decision 0610) and `stdcov` steps, after selfhost and in the
  same lease (aws-43, lead approved 2026-11-12): on the Mac they ran
  beside arm64, llvm and cmd, and tier 69's Mac steps took 3 to 5 times
  as long (154 minute tier); on the arm64 host they take about 184 s and
  417 s and need node, wasmtime and wasm-tools in `/work/tools/bin`. With
  no offload host they still run on the Mac.
- `OFF_WAIT_MIN=N` (offload.sh, heavyd `lease -wait=N`): when no lane slot
  came in N minutes the job is not run and offload.sh exits 77. For
  coverage steps that should be skipped rather than waited for: the full
  tier's linux llvm and cmd steps use 20 and are named "SKIPPED" in the
  tier's offload line (lead, 2026-11-06 bottleneck review: tier 54's
  linux LLVM step waited 1h33m for every slot of the second host behind a
  6 hour soak and held the 0.41.0 gate). Last verified: 2026-11-06.
- Soaks and other runs of hours run outside the lane, with
  `OFF_NO_LANE=1` (offload.sh's own ticket queue, which backfills around
  an exclusive job): in a lane a plain long job holds its slot until it
  ends, and the exclusive jobs queued behind it (`--ab`, twin-tg.sh) wait
  the whole time (Xo Lang 2, 2026-11-06: a 6 hour soak in lane pass2
  held slot 2 from 13:26, and two exclusive jobs waited 48 minutes before
  the lead moved them to the first host). The same holds for any plain
  run expected past 30 minutes, such as a repro loop waiting for a rare
  hang (lead, 2026-11-06 bottleneck review: an amqp hang loop held the
  first host's lane 14:29 to 15:15 while three exclusive jobs and the
  tier's host step waited up to 1h32m behind it): send it with
  `OFF_NO_LANE=1`. Last verified: 2026-11-06.
- A plain job that carries its own inputs (no files only one host has;
  a branch goes as a bundle `--put` to both arm64 hosts, made from the
  commit both have: gotchas/offload-bundle-base.md, since a bundle inside
  the script passes Linux's 128 KB argument limit past a few commits)
  goes with `OFF_LANE='arm64|pass2'`, so heavyd starts
  it on whichever arm64 host frees first (`arm64*` alone never reaches
  the second host, whose lane `pass2` stays out of it for `--ab` runs;
  lead, 2026-11-07: Xo Lang 1's -O2 bisect waited on the first host with
  `arm64*` while the second had free slots); pin a host (`OFFLOAD_ENV=`) only when
  the job needs files already there, and do not chain plain work behind
  one's own exclusive job in a script pinned to one host (lead,
  2026-11-06 bottleneck review: pn-host.sh waited 53 minutes on the first
  host, ot1-host.sh 50 and pn-host.sh 49 on the second, each behind an
  exclusive A/B while the other host had free slots). Last verified:
  2026-11-06.
- A run with `OFF_NO_LANE=1` leaves a marker in `~/xo-lead/locks/nolane`
  (its PID, host file and name), and heavyd starts no exclusive lease on
  that host while it runs: the exclusive job shows "a run with no lane is
  on this host (NAME)", plain leases behind it go on, and a lease that
  matches another lane (`arm64*`, ab-host.sh) starts there. Send a
  timing job pinned to a host (`OFFLOAD_ENV=`) to the other host while a
  soak runs (lead, 2026-11-06: json32-ab.sh took the second host's
  exclusive lease 19:53 to 20:49 beside Xo Lang 2's 0533 soak, and the
  soak's p99 rose from 2 ms to 291 ms with its client sockets 95 to 204
  seven minutes later, so the soak did not clear 0533). Last verified:
  2026-11-06.

## The third linux/arm64 host

A container on the Mac Studio itself (owner, 2026-11-09), lane `pass3`,
settings in `~/xo-lead/offload-arm64c.env` (ssh to a local port). Docker
Desktop 4.99.0 (4.47.0 did not start on macOS 27.2) with 12 CPUs, 32 GB,
1 GB swap and a 250 GB disk (since 2026-11-15 the VM has 20 CPUs and 54.8 GB,
and the container is capped to 12 CPUs and 31 GB: next section); the container `xo-host3` runs
`golang:1.26.1-trixie` with `--init --restart unless-stopped --security-opt
seccomp=unconfined --cap-add=SYS_NICE --ulimit rtprio=99` and the named
volume `xo-host3-work` on /work. Same setup as the hosts above (openssh,
the user xo, LLVM 23.1.3 in /opt/llvm checked against the release's
SHA-256, clang.cfg, xo-cc, /etc/profile.d/xo.sh, tini, the 0.44.0 seed),
plus what offload.sh needs on a fresh /work: /work mode 1777 and
`offload.q`, `offload.runs` and `offload.lock*` owned by xo (without them
a job fails with "Permission denied" on /work/offload.runs). A lane for it
is one line in `heavyd-lanes.conf` (`pass3 3 2 offload-arm64c.env`); a job
asking for a lane no line names waits forever. First gate (selfbuild of
main): 35 s. Use it for pass/fail runs with `OFFLOAD_ENV=offload-arm64c.env`;
it shares the Mac's cores, so no timing runs. No WebAssembly tools yet.
Last verified: 2026-11-09.

## The fourth linux/arm64 host, and the drain (owner, 2026-11-15)

Docker Desktop's VM grew to 20 CPUs and 54.8 GB (owner, 2026-11-15), and
it now holds two hosts, each capped with `docker update`:

| Host | Container | Caps | ssh | Env | Lane |
|---|---|---|---|---|---|
| 3 | xo-host3 | `--cpus 12 --memory 31g --memory-swap 32g` (set live 2026-11-15) | 127.0.0.1:2223 | offload-arm64c.env | pass3 (3 slots, cap 2) |
| 4 | xo-host4 | `--cpus 8 --memory 24g --memory-swap 25g` | 127.0.0.1:2224 | offload-arm64d.env | pass4 (1 slot, cap 2) |

Host 4 is `golang:1.26.1-trixie` (its Go is go1.26.1, not host 3's go1.26.11: Go backend checks fail there, gotcha offload-host-go-version; last verified 2026-11-15) with host 3's options (`--init --restart
unless-stopped --security-opt seccomp=unconfined --cap-add=SYS_NICE
--ulimit rtprio=99`), the volume xo-host4-work on /work, and the command
`sh -c 'mkdir -p /run/sshd; [ -x /usr/sbin/sshd ] && /usr/sbin/sshd; exec
sleep infinity'`, so sshd starts with the container. Its setup was copied
from host 3, not committed from it (host 3's container layer is 81 GB, and
`docker commit` failed with "short write"): the packages openssh-server,
sudo, time, tini, xz-utils, zstd and nodejs; the user xo (uid 1000);
/opt/llvm (LLVM 23.1.3, 12 GB), /usr/local/bin/xo-cc, /etc/profile.d/xo.sh
and /etc/ssh/sshd_config.d/xo.conf by `docker cp xo-host3:PATH - | docker
cp - xo-host4:DIR`; the seeds 0.50.1-6d0a9dc7, 0.51.0 and 0.51.1-e391d9a4
under /work/seed; a root password of its own (in the env file only); and on
/work, mode 1777 with the directories offload.q and offload.runs and the
files offload.lock, offload.lock.2 and offload.lock.3, all owned by xo (a
file where a directory belongs fails a job with "Not a directory"); and
the gate directories /work/in (root), /work/out and /work/offgate-keep
(xo, 775) and the gate repository /work/priv, copied from host 3 (23 refs
on both, 2026-11-15). The first gate there failed with rc 2 before these
existed, though the probe had passed
([gotcha](../gotchas/host-probe-skips-bundle-path.md)). The
lane has one slot, so every lease there has the whole host: it is for
memory and exclusive runs. offload-gate.sh offers a memory gate (llvm,
arm64, corpora-all or cmd, or OFFGATE_MEM=1) with no OFFLOAD_ENV a lease
over host 4 and the other hosts it may use, and heavyd places it (lease
first, since 2026-11-22 the only path; before, it went to host 4 first);
a plain gate goes there only while hosts 2 and 3 are held whole. A container's `nproc` and `free` show the
whole VM; the cgroup holds the caps (`/sys/fs/cgroup/cpu.max` 800000
100000, `memory.max` 24 GB on host 4), and Go sizes GOMAXPROCS from it.

sshd after a restart: host 3's PID 1 is `sleep infinity`, so a Docker
Desktop restart left it without sshd (the lead started it by hand on
2026-11-15). Both env files carry `OFF_DOCKER=NAME`, and offload.sh, when
the port gives no `SSH-` banner (Docker Desktop's port forward accepts a
TCP connection with no sshd behind it), runs `docker exec NAME sh -c
'mkdir -p /run/sshd && /usr/sbin/sshd'` once before it connects.

The drain (heavyd, `HEAVYD_DRAIN_MIN`, default 3; lanes.go DrainAfter):
once a memory or exclusive lease has waited that long at the head of a
lane, no plain lease starts there unless its own `-max` ends before the
earliest limit of the leases running there, so the lane empties for it.
While it drains, this replaces both backfills (beside a long run, and the
fitting backfill against the latest limit). A memory gate's OFF_WAIT_MIN
defaults to none, so it no longer gives up after 10 minutes and bounces
(rc 77, then a reroute: 40 give-ups on hosts 2 and 3 on 2026-11-15, 4.8 h
of waiting); `-move` still takes it to another host's lane that starts it
at once. A plain gate keeps 10.
Short backfill (task #2169, 2026-12-14; `HEAVYD_SHORT_BACKFILL_MIN`, 10,
sets it, 0 turns it off): a plain lease with a `-max` of 10 minutes or
less, with or without a prediction of its own, starts on a free slot
ahead of a waiting whole-lane lease (memory or exclusive), in a drain or
before one, when its `-max` ends by the earliest predicted end of a run
held on the lane (heavyd.log: "short backfill on LANE ahead of a
whole-lane waiter"). The waiter waits for that run anyway. Before it, a
short lease beside a held run with no `-max` had no limit to fit under
and waited for the run to end.

Predicted backfill (task #2085, 2026-12-12; `HEAVYD_DRAIN_PRED=0` turns
it off): while a lane drains, a plain lease also starts in a free slot
when its predicted run (the p90 of its name's last runs that ended rc 0,
3 or more, kept as "lease NAME" in heavyd-runs.json) ends before every
running lease's predicted end, among the running leases that have one
(2026-12-13: until then one running lease with no prediction turned it
off for the whole drain, and since 15:31 on 2026-12-12, 32 of 71 starts
on pass2 and 20 of 37 on pass3 had none; the drained lease waits for
every held run, so ending before any one of them delays it by nothing;
the 7-day replay gave 20 backfills instead of 16, still with no delay).
With no running lease predicted, the `-max` rule alone. Since
2026-12-13 (lead msg 931) a backfill may also end by the LATEST predicted
end of those runs, the drained lease waiting for that run too, but only
one per drain may end after the earliest (heavyd.log: "the drain for X
has had its one backfill past the earliest predicted end"): the 7-day
replay gave 24 backfills and 357 waiting minutes saved with no delay to a
drained lease, where the latest end with no such limit gave one 12 minute
delay (ctier-deafb1c279-devllvm-1 on 2026-12-09). Running leases end long before their `-max`
(offload.sh's default is 180), so the `-max` rule let few runs fit: over
the 7 days to 2026-12-12, drains held 3270 slot-minutes free beside a
waiting plain lease (lead-hourly-413e4df189 on pass2: 51 of them, while
mainsmall-remote.sh waited 1h46m). A replay with predictions gave 15
backfills and 244 waiting minutes saved with no delay to the drained
lease; fitting predictions under the `-max` limits instead delayed drained
leases 1334 minutes. Its grant logs "predicted backfill in a drain".
Each waiting lease's decision in a drain is logged when it changes
(2026-12-13: 13 hours with no such line could not tell a rule that never
fired from one that fired silently): "lease NAME: backfill decision on
LANE, drain for LEASE: p90 P from KEY; held runs predicted to end HH:MM
(every one predicted: BOOL), earliest limit HH:MM; admitted: RULE" or
"waits: WHY" (no free slot, a starved exclusive, no prediction for it
or for a running lease, or its p90 ending after the held runs). A
heavyd-runs.json without its "seeded lease runs" mark has its lease
entries rebuilt once at start from heavyd.log's rc 0 "end lease" lines
of the last 7 days ("seeded N lease run times" in heavyd.log), then the
mark is saved, so later starts skip it (a first version keyed on no lease
entry and never seeded: heavyd had recorded 5 lease runs by then).
Last verified: 2026-12-12.
A memory lease that waits for an OFF_NO_LANE run on its host never
drains (task #843, 2026-11-24: on host 2 a gate waited 62 minutes for a
no-lane stdproven-remote.sh while the drain held five plain runs beside 2
free slots; the drain cannot end a run heavyd does not hold): plain runs
take the free slots, and once the memory lease has waited
`HEAVYD_EXCL_STARVE_MIN` (20) `heavyd nolane` refuses new no-lane runs on
that machine, as for a starved exclusive lease, so the no-lane runs end
and the drain then empties the lane for it (drain_nolane_test.go).
A partial memory lease (`-mem=N`, 1 < N < the lane's slots) never
drains the lane, so single-slot leases behind it took each slot as it
freed (task #1240, alert 377975, 2026-12-03: the tier's -mem=2
ctier-59c8b0d596-corpora-all waited 2h29m on pass4 behind remote5.sh
runs). Once it has waited `HEAVYD_PART_HOLD_MIN` (15; 0 off; lanes.go
PartHold) the lane's free slots are kept for it: no lease behind it starts
there, and it starts once N are free (TestPartHold). A memory lease on a
lane on the Mac (hosts 3 and 4) that waits for the Mac's free memory
(`HEAVY_MAC_MEM_LEASE_MIN_FREE`, 55%) rather than for slots holds the
same way past `HEAVYD_PART_HOLD_MIN`: no non-priority lease that arrived
after it starts on that lane, so the running ones end and the memory
comes back (task #1248: ctier devllvm-1 waited 1h51m on pass4 while
single-slot leases kept starting; TestMemLeaseHoldsLanePastPartHold).
The hold ends `HEAVYD_MEM_HOLD_MAX_MIN` (20; 0 never) minutes later: a
memory lease still waiting for the Mac's memory then neither holds its
lane nor keeps long runs behind it (#1454), and starts once the memory
is there (task #2211, 2026-12-14 11:12am to 11:54am: the lead's
lead-hourly-bd6d4b7d60 waited for 55% free with 45% on pass3 and held
two agents' gates until the owner cancelled it; TestMemHoldCap). The
hourly check's own -short lease drops itself when it is still queued
after `HOURLY_DROP_MIN` (15) minutes and origin/main has moved past its
commit (hourly.sh hourly_drop_watch: a cancel file for its name; the
verdict is NOT RUN, superseded, and the next check takes the newer
main; hourly_noslot_test.sh).
Last verified: 2026-12-14.

Early moves (heavyd, `HEAVYD_MOVE_IDLE`, default 1m, 0 off; xw-1,
2026-11-15): a `-move=MIN:SPEC` lease (offload-gate.sh's reroute, MIN 5
for a plain gate) that has waited HEAVYD_MOVE_IDLE moves at once to a lane
of SPEC with nothing held or waiting and no OFF_NO_LANE run on its host,
logged `MOVED early lease NAME` in heavyd.log; MIN still applies to a lane
that is busy but would start it. Before it, 32 leases a day waited the
whole 5 minutes on host 2 and then started on an idle host with no wait
(159 minutes a day; host 2's queue was `xw jobs`' top wait reason).
Last verified: 2026-11-15.

Late moves to host 4 (task #441, xw-1, 2026-11-19): `heavyd lease
-move-late=MIN:SPEC` (offload.sh `OFF_MOVE_LATE`) moves a waiting lease
to a lane of SPEC that starts it at once, only after MIN minutes and never
by the early idle move, logged `MOVED late lease NAME` in heavyd.log. A
plain gate on host 2 gets `OFFGATE_PASS4_MIN` (15; 0 off) for host 4, so
host 4 stays for whole-host runs until a plain gate has waited 15
minutes; not for a memory gate (which already starts on host 4 or moves
there at once), a gate on another host, OFFGATE_REROUTE=0, or a host 4
that is reserved or already tried. Before it, host 2's leases waited 458
minutes over 9 jobs on 2026-11-19 while host 4 sat mostly empty (alert
80418). A raw offload.sh run is not moved: its caller put files on the
host it named (stdproven's bundle, mainsmall's), so only a caller that
handles exit 78 may pass OFF_MOVE or OFF_MOVE_LATE. Last verified:
2026-11-19.

Disk and bundles (offload-gate.sh, task #125, 2026-11-16): before the
bundle goes up, offload-gate asks the host for OFFGATE_MIN_FREE_GB
(default 12, 0 skips) free on /work (`offload.sh --has-free GB`, a plain
ssh, exit 0 or 1). A host short of disk gets no bundle and the gate moves
to the next untried host of OFFGATE_HOSTS (rc 6 when none is left); a
HOSTCHECK-FAIL on disk also moves it instead of ending rc 1. A try that
ends other than 0 or 1 (a lease refused at the cap, rc 5; a cancel; a
signal) removes its bundle from /work/in on exit
(gotchas/offload-gate-refused-try-leaks-bundle.md). Last verified:
2026-11-16.

Lease history (offload-gate.sh): every gate that reaches its verdict (rc
0 or 1) appends a row to `$LEAD/notes/gate-history.tsv` (date, host, the
sorted steps, cold or warm xo, seconds from its lease's start in
heavyd.log to its end, rc). With 5 passing runs of the same steps and xo
state in 30 days, the lease is 1.3 times their p90 (at least 10 minutes)
instead of the step formula. On by default since the xobuild watchdog
(2026-11-15: the rc 124 review found stalled builds, not short ceilings);
rc 1 rows are kept but not counted (fail fast ends them early);
`OFFGATE_HIST=0` uses the formula alone.

Warm or cold (task #2139): a lease-first gate is warm when every host it
may land on holds the tree's xo (`offload.sh --has-xo`), else the lease
adds `OFFGATE_XOBUILD_MIN` (20). For a plain lease that list includes host
1, since heavyd may overflow a plain lease there (#784, #823); a memory or
pinned lease never overflows, so host 1 is not asked. Before, host 1 was
not asked, and l2-2138's gate was sized warm, placed on a cold host 1 and
refused its own 21-minute lease. Last verified: 2026-12-13.

Stalled builds and the seed (lead, 2026-11-15; the 2026-11 review found
18 gates at the ceiling with no xobuild line, 15 while the hosts' seeds
changed, where every finished xobuild took 302 s or less): gate.sh stops
an xobuild that prints nothing for `XO_GATE_XOBUILD_IDLE_MIN` minutes
(10) and exits 3 with `XOBUILD-STALL` (infrastructure, not the change:
rerun, or move it with OFFLOAD_ENV, and tell the lead the host).
offload-gate-remote.sh, before the build, uses the newest seed under
/work/seed whose commit is an ancestor of HEAD in place of an older
OFF_SEED (it prints `seed V ... in place of W`; `OFFGATE_SEED_PIN=1`
keeps OFF_SEED), and exits 2 with `SEED-MISSING` when the chosen seed
does not answer `xo version` in 30 s. The first gate with it chose 0.51.1
over 0.50.1 on host 2 (xobuild 93 s).
Last verified: 2026-11-15

## Host parity (lead, 2026-11-15)

scripts/lead/host-toolchain.txt names what every linux/arm64 offload host
must have: `go` (go1.26.11), `clang` (23.1.3, /opt/llvm), `node` (v20.19.2)
a `seed` under /work/seed (0.51.1-e391d9a4), and since 2026-11-20 (#560)
`wasm-tools` and `wasmtime` (looked up in /work/tools/bin first; tier 918
ran selfhost on host 4, which had neither, and TestWasmCommand* failed as
tests). scripts/lead/host-parity.sh checks it: offload-gate-remote.sh after
the checkout, before the seed choice and the build, and offload-tier.sh
before a tier's steps (it checked nothing before #560). A host that differs
is refused: exit 2 with `HOST-PARITY:` and every
difference (`go: go1.26.1 (want go1.26.11)`); `OFFGATE_PARITY=0` gates
anyway. A key the check does not know is a difference, so a new line
is never ignored. An upgrade is made on every host and in that file in one change.
Host 4 got go1.26.11 on 2026-11-15 the way host 3 has it (/usr/local/go,
the image's tree kept as /usr/local/go.go1.26.1;
[gotcha](../gotchas/host-setup-copy-misses-upgrades.md)).
Last verified: 2026-11-15 (hosts 3 and 4 pass; host 4 with go1.26.1 first
on PATH is refused)

### Go modules for the twins (2026-11-16)

A Go twin with `require` lines (twin.txt) or a `go/` module builds offline
(`GOPROXY=off`, scripts/twincheck), so every module it needs, and that
module's own requirements, must already be in user xo's Go module cache
(`/home/xo/go/pkg/mod`) on each linux/arm64 host and the linux/amd64
host (there since 2026-11-17, task #297: x/crypto v0.57.0 and v0.58.0, x/sys
v0.48.0 and v0.49.0, pgx v5.11.0, gorilla/websocket v1.5.3). Without them a twin does
not build and `stdproven perf` writes no row (host 1 lacked
golang.org/x/crypto v0.58.0, so std/crypto's blake2b twin did not build,
2026-11-16). x/crypto v0.57.0 (aead, chacha) and v0.58.0 (bcrypt, blake2b),
with the golang.org/x/sys versions they require (v0.48.0, v0.49.0), are on
all four hosts (host 4 since 2026-11-16 06:10, after its filesystem was read
only at 03:20). To add a version, run a job through offload.sh on each
host, as user xo (`OFFLOAD_ENV=offload.env`, `offload-arm64b.env`, `offload-arm64c.env`,
`offload-arm64d.env`): `go mod tidy` with the proxy in a probe module that
imports the twin's packages, then a build of it with `GOPROXY=off`, which
proves the offline build works.

The fuzz references that build a Go module with `GOPROXY=off` need theirs
the same way: github.com/jackc/pgx/v5 v5.11.0 (scripts/pgdiff/gopgx,
TestPgFuzz of stdproven fuzz:sql) and github.com/gorilla/websocket v1.5.3
(scripts/wsdiff/gorilla, TestWsFuzz of fuzz:websocket), with their own
requirements, are on all four hosts since 2026-11-16 (`go mod download all`
in a copy of the module, then a `GOPROXY=off` build of it, per host: the
fuzz:sql and fuzz:websocket runs before failed on host 2 for want of
them).
github.com/go-sql-driver/mysql v1.10.1 with filippo.io/edwards25519
v1.2.0 (scripts/mysqldiff/gomysql, TestMysqlFuzz of fuzz:sql) and
golang.org/x/net v0.62.0 (scripts/stdcorpus/httpproxyoracle,
TestHttpproxyFuzz) are on all four hosts since 2026-11-18 (the fuzz:sql
and fuzz:httpproxy runs before failed or skipped on host 2 for want of
them: "module lookup disabled by GOPROXY=off").
google.golang.org/grpc v1.79.2 with its requirements (the grpcref
reference of TestGrpcReflectFuzz, fuzz:grpcreflect) is on all four hosts
since 2026-11-18 (hosts 1 to 3 at 17:50, host 4 at 19:45; the fuzz run
before skipped on host 2 for want of it). Last verified: 2026-11-18.
github.com/mattn/go-sqlite3 v1.14.53 (scripts/stdcorpus/sqliteoracle,
TestSqliteFuzz of fuzz:sqlite; cgo, so the host's C compiler builds SQLite)
is on hosts 2 and 3 since 2026-11-18 (the first fuzz:sqlite run on host 3
failed at seed 2 for want of it); hosts 1 and 4 and the amd64 host lack it.
Last verified: 2026-11-18 (hosts 1 to 4: both x/crypto versions, pgx v5.11.0,
gorilla/websocket v1.5.3, the mysql and x/net references build offline); hosts 2 and 3: the sqlite oracle builds offline with CGO_ENABLED=1

## Sanitizer goldens in the llvm step (task #1451, lead 2026-12-05)

A gate's llvm step runs the sanitizer goldens of the IR selection plus
those of the area a change touches (network goldens for HTTP,
concurrency goldens for the scheduler or race), and every one only for a
runtime, LLVM backend or driver change; ctier's rotating llvm shards run
every one (toolchain.md, decision 0657's 2026-12-05 addendum). A failure
in an untouched area's sanitizer golden therefore shows on ctier, not in
the gate. Each ctier run adds one sanitizer-only quarter lease
(`ctier-SHA-llvmsan-K`, about 220 s of step on host 4), so ctier covers
all 339 in 4 runs (task #1452). Last verified: 2026-12-05.

## No long pass behind a whole-lane waiter (task #1454, lead 2026-12-05)

While a memory or exclusive lease waits for a lane (also while heavyd
holds it for the Mac's memory on hosts 3 and 4), a plain lease that
arrived after it starts there only with `-max` HEAVYD_PASS_MAX_MIN (15)
or less, or one that ends before the earliest running limit; backfill
beside a long run keeps its rule. An agent's gate (offload-gate.sh sets
OFF_GATE=1, heavyd `-gate`) is never held back by a background waiter
(OFF_BG=1 or a tier step's OFF_CONT, heavyd `-bg`, or a lease with no
agent session: ctier, tiers, main checks, soaks). Measured before: 37
whole-lane waits, 30.4 h in 48 h, half of it behind leases that started
after the waiter (~/xo-lead/notes/xo-lang-2/l1454-whole-lane-waiters-20261205.md).
HEAVYD_PASS_MAX_MIN=0 turns it off. Last verified: 2026-12-05.

## ctier's hosts (task #2221, 2026-12-14)

ctier.sh no longer pins its steps to host 4. A run with no `CTIER_ENV`
leases each step on the first of its eligible hosts to start it
(ctier_hosts, through offload-gate.sh's `OFFGATE_HOSTS`, never host 1):
the LLVM steps (llvm, llvmsan, devllvm) on hosts 4 and 3, never host 2
(#474); riscv64 on hosts 3, 4 and 2 (their /work/riscv64, #2182); the
rest on hosts 4, 3 and 2. offload-gate.sh's own host rules still apply,
and a failed step's kept logs come from the host it ran on (its
"heavyd placed the gate on" line). `CTIER_ENV=FILE` pins every step to
one host as before; `CTIER_SPREAD=0` turns the spread off. Measured
before, 3 days to 2026-12-14 12:51pm: ctier's leases waited 28.6 h on
pass4 against 21.4 h of run, and another lane had a free slot for 96% of
that wait (~/xo-lead/notes/xo-lang-2/host4-queue-2221-2026-12-14.md;
ctier_split_test.sh). Last verified: 2026-12-14.

## Exclusive jobs on the pass lanes (task #1446, lead 2026-12-04)

On a pass lane (hosts 2 to 4, `pass*` in heavyd-lanes.conf), offload.sh
turns `OFF_EXCLUSIVE=1` into a memory job of `OFF_PASS_MEM_SLOTS` (2)
slots, so one slot stays free for gates, and says so. It keeps the
whole lane for a timing (`OFF_TIMING=1`, with a warning that timings
belong on host 1, ab-host.sh), for an LLVM or clang heavy job (llvm in
OFF_NAME, OFF_STEP or the script's name, `OFF_LLVM=1`, or a script that
runs internal/llvm, TestGolden, clang or `--backend=...llvm`; host 2's
24 GB OOM-killed clang beside other leases, #474), and for a job with its
own memory claim (`OFF_MEM`, `OFF_MEM_SLOTS`). Tiers are unchanged.
Why: in the 48 h to 2026-12-05 02:32Z, 67 whole-lane leases held 23 h
and plain gates waited about 26 h behind them, 7.1 h of it exclusive
runs that were not timings
(~/xo-lead/notes/xo-lang-2/l1446-wait-causes-20261204.md).
Last verified: 2026-12-04.

## The Windows arm64 VM (owner, 2026-11-09)

Who starts and stops it (owner, 2026-12-04, xw decision #700, task
#1410): the lead, on demand; stopped is its normal state. The lead runs
`agents/winarm-vm.sh start|stop|status` (start waits for ssh; stop
refuses while heavyd holds a winarm lease, then stops the guest
softly). While the VM is stopped (`vmrun -T fusion list`), heavyd shows
the lane `stopped (on demand: the lead starts it ...)`, never DOWN, and
grants nothing there: a lease that only winarm can run waits and files
one request (xw event `vm.request`), which xw shows to the lead until
the VM runs; winarmsched files the same request and runs nothing. DOWN
means the VM runs but does not answer. After 30 minutes running with no
winarm lease (HEAVYD_VM_IDLE_MIN), heavyd records `vm.state
state=idle` and xw tells the lead to stop it (an alert, never an
automatic stop). heavyd knows a lane is a VM by `$LEAD/NAME-vm.env`
(VM_VMX) beside the lane's host file. Last verified: 2026-12-04.

Windows 11 Pro ARM (26100) in VMware Fusion 26H1 (free personal use) on
the Mac Studio: 8 CPUs, 16 GB, a 200 GB growable NVMe disk, NAT
networking (the Mac reaches it on Fusion's private vmnet8 address), UEFI
Secure Boot and a vTPM, so Fusion encrypts the VM's TPM files
(`vmx.encryptionType = partial`): `vmrun` needs `-vp PASSWORD`. Settings
are private: `~/xo-lead/offload-winarm.env` (the offload host, lane
`winarm`, `OFF_KIND=win`) and `~/xo-lead/winarm-vm.env` (the .vmx path and
the VM password, for `vmrun -T fusion -vp ... start VMX nogui`). The lead
logs in with the key `~/.ssh/xo_winarm` (in
`C:\ProgramData\ssh\administrators_authorized_keys`, since xo is an
administrator); offload.sh uses the password. Developer mode is on (git
symlinks without elevation). Installed: OpenSSH Server, PortableGit
2.56.0.4 arm64 in `%USERPROFILE%\tools\git`, Go 1.26.1 windows/arm64 in
`tools\go` (go1.26.11 since 2026-11-13, 1.26.1 kept as `tools\go.go1.26.1`) (both checked against their published SHA-256), `xo-ci\off`. Then (2026-11-09
evening): LLVM 23.1.3 aarch64-pc-windows-msvc (clang, lld-link, llvm-mc)
unpacked in `tools\llvm` (release SHA-256 checked); Visual Studio Build
Tools 2022 by winget (`--source winget` is required: the id is also in
msstore, and without it winget stops to ask) with MSVC 14.44.35207 for
arm64, arm64ec and x64 and the Windows 11 SDK 10.0.26100 (arm64 import
libraries in `Windows Kits\10\Lib\10.0.26100.0\um\arm64`); WinDbg
1.2611 by winget, whose package carries `arm64\cdb.exe` under
`C:\Program Files\WindowsApps\Microsoft.WinDbg_*` (the SDK's own
Debugging Tools feature was not installed: winget only upgrades an SDK
that is already present). Windows refuses to run that cdb.exe by its path
("Permission denied"), so its `arm64` directory is copied to
`~/tools/windbg-arm64` (cdb 10.0.29680.1004), which runs and which
scripts/ci/windows-sepcomp.sh finds (Last verified: 2026-11-12).
Git Bash's runtime is x64 under emulation (`uname -m` says x86_64); Go and
the jobs' programs run natively. No xo seed for windows/arm64 yet, so it
runs programs cross-built on the Mac. (Since 2026-11-12 it has seed
0.50.1-6d0a9dc7's windows-arm64 xo, OFF_SEED in offload-winarm.env.) Fusion's "vmware-vdiskmanager -x"
cannot grow a disk of an encrypted VM ("Failed to analyze snapshot
chain"); an empty disk was replaced with a new 200 GB one instead.
Last verified: 2026-11-09.
LLVM (aws-43, 2026-11-13): clang 23.1.3 aarch64-pc-windows-msvc, the
Linux hosts' and CI's version, is in `C:\Users\xo\tools\llvm\bin`
(clang, clang-cl, lld-link, ld.lld, llvm-mc, llvm-ar, llvm-lib), first
on the user's Path (the lead, owner's go, 2026-11-13; new logins see it),
so jobs need neither a PATH entry of their own nor XO_CLANG. `use c`
finds clang.exe through PATHEXT and the installed MSVC and Windows SDK
without XO_WINSYSROOT (a17e2430e). Not `C:\Program Files\LLVM`:
nothing is installed there. Last verified: 2026-11-13.

## Windows build hosts: Defender and indexing (2026-11-09)

On both Windows hosts (the windows/arm64 VM and the amd64 machine's Windows side),
Defender's real-time scan and the search indexer took much of the CPU during builds
(the VM showed MsMpEng and SearchIndexer at the top while a suite ran). With the owner's
go, the user profile (C:\Users\xo, which holds tools\, xo-ci\ and the work trees) and its
Temp are Defender path exclusions; the compilers and linkers (xo, go, clang, clang-cl,
lld-link, ld.lld, llvm-mc, link, cl, cdb), git, bash/sh and the WSL processes are process
exclusions; and the WSearch service is stopped and disabled. Check with
`(Get-MpPreference).ExclusionPath`, `(Get-MpPreference).ExclusionProcess` and
`Get-Service WSearch` in PowerShell. A new Windows host gets the same before its first run.
Last verified: 2026-11-09.

## FreeBSD VMs (Xo Lang 1, 2026-11-10, decision 0573)

`scripts/lead/freebsd-tier.sh XO_DIR amd64|arm64` cross builds every LLVM
golden on the Mac with XO_DIR/bin/xo for freebsd/ARCH, puts them in an ISO
9660 seed labeled cidata (NoCloud: FreeBSD's nuageinit runs its user-data)
and boots a FreeBSD 14.5-RELEASE BASIC-CLOUDINIT ufs image under QEMU with
`scripts/lead/freebsd-vm-remote.sh` (images from download.freebsd.org,
sha256 checked against its CHECKSUM.SHA256, cached in `fbvm-cache` of the
run directory).

- amd64: on the linux/amd64 host (offload-amd64.env, WSL2), under KVM, in
  ~/xo-ci/fbtier there. Last verified: 2026-11-10.
- arm64: on the Mac with QEMU -accel hvf (Homebrew qemu 11.1.3, installed
  by the lead on the owner's go, 2026-11-10; firmware
  /opt/homebrew/share/qemu/edk2-aarch64-code.fd), so the tier runs it
  under heavy.sh with `HEAVY_CLASS=bulk HEAVY_DARWIN=1`; images in
  `$FBVM_DIR` (default ~/xo-ci/fbtier). `FREEBSD_VM=amd64host` runs it on
  the amd64 host under TCG instead (slow). The linux/arm64 hosts have no
  /dev/kvm (host 3 is a container on the Mac Studio).
- Output: the counts, then one line per failure with the first differing
  stdout line and the stderr (1,500 bytes of a crash). The VM sends stdout
  base64 encoded (the amd64 serial console changed 4-byte UTF-8), so the
  compare with want.txt is exact. 2026-11-10: 642 of 642 on both arches.

`scripts/lead/freebsd-debug.sh XO_DIR amd64|arm64 OUT` (task #640,
decision 0253) boots the same VM on the same hosts to check `xo debug`:
the VM has no Go, so it runs `xo debug --batch` on cmd/xo/debug_test.go's
programs (the cases, commands and wanted lines are in
`scripts/lead/freebsd-debug-cases.py`), then attaches to a running
program. The console goes to OUT/console.txt and the result line is
`freebsd-debug: N passed, M failed` (exit 1 on a failure, 5 when the VM
run did not finish). A new debugger case adds a row there with lines its
output must contain, never addresses or thread ids.
2026-12-02: 13 of 13 on both arches (FreeBSD 14.5).

## A failed tier step's detail file (task #596, 2026-11-21)

tier.sh copies a failed step's detail file into
`~/xo-lead/notes/lead/tierN-fail/` before cleanup (scripts/lead/tier-keep.sh):
the Mac's `lead-tierN.STEP.txt` (selfhost, mca, dv, sep), and each
`/work/tierN.STEP.txt` or `/tmp/xo-gate-tierN/STEP.txt` a host's log names
on a FAIL line, fetched with `offload.sh --get` as
`HOST.DIR.FILE` (offload-arm64c.work.tier920.llvm.txt). Tier 920's 4 lldb
macho failures (#594) had no detail: the linux sepcomp sample wrote
`lead-tierN.sep.txt` over the Mac step's and the tier removed it; the
sample now writes `lead-tierN.sepl.txt`. Last verified: 2026-11-21.

## The tier's host split (task #592, 2026-11-21)

tier.sh splits a tier's linux offload steps over two arm64 hosts whenever
both answer its probes, odd tiers too: host 2 (offload-arm64b.env) runs gen,
fuzz, selfhost, stdwasm, linux cmd and riscv64; the second host
(`TIER_HOST2`, default host 3, offload-arm64c.env) runs linux llvm (the
whole host), stdcov and sdk-stress (`TIER_HOST2_STEPS`, default `llvm
stdcov`). `scripts/lead/tier-plan.sh` holds the layout and
tier-plan_test.sh tests it. `TIER_XW_PLAN=1` (off by default; task
#600, decision 0733 "Planning a batch") takes the two hosts' steps from
`xw plan tier --hosts FIRST,SECOND --steps ... --serial --list` instead
(each step's p50 seconds and peak per host from step.end events, one
step at a time per host as the tier runs them, within the machine rows'
gb; `xw plan` is gone since 2026-12-23, so leave it off); a step it leaves unplaced, or every step when
xw does not answer in 20 s, keeps the `TIER_HOST2_STEPS` rule, and the
tier log says "split from xw plan tier". linux llvm never runs on host 2: its 24 GB
OOM-kills clang (tier 920's peaked at 21,752 of 23,993 MB), so with host 2
as the only host the step is skipped and named in the log. Before, the
second host was host 4, which gave tier 920 no slot, and host 2 ran every
step alone for 12,510 s. `TIER_SPLIT_LLVM=0` still turns the split off;
`TIER_SPLIT_SWAP` is gone. The tier's extras, sdk-stress and riscv64,
run with `OFF_STEP=NAME`: offload.sh wraps any job so it prints
offload-tier.sh's step result line ("NAME: ok in S s, host memory peak P
of T MB"; none for exit 77, skipped), which xw_steps records as a
step.end event, so `xw gates` shows their times too
(offstep_test.sh; `offload.sh --step-check NAME FILE` prints the
wrapped body).
Last verified: 2026-11-21 (tests only; the first measured tier is pending).

## Reserving a host (#278, 2026-11-17)

A file `~/xo-lead/reserve/ENV` (for example `reserve/offload.env`) whose
first line is a holder's name takes that host out of the runs for everyone
else:
- offload.sh and offload-gate.sh refuse it (exit 2) unless the job sets
  `OFF_RESERVED_BY=` that holder;
- offload-gate.sh's reroutes skip it;
- tier.sh neither splits onto host 1 nor falls back to it.

`heavy.sh --status` prints a `reserved:` line for each. Remove the file to
free the host. The lead creates and removes it (owner, 2026-11-17: host 1
out of the runs during Lang 2's experiment).
Last verified: 2026-11-17.

## Host 1 is timing only (owner, 2026-11-17, #296)

offload-gate.sh never runs a gate on host 1 (offload.env, lane arm64): it
refuses OFFLOAD_ENV=offload.env and any OFF_LANE that matches host 1's
lane in heavyd-lanes.conf (arm64, arm64*, env:offload.env), and its
reroutes skip host 1, so heavyd never moves a gate there.
`OFFGATE_NO_HOST1=0` is the lead's override. Timing runs reach host 1
through ab-host.sh and `SP_EXCLUSIVE=1` stdproven perf runs (offload.sh
exclusive leases). Before this, the guard was opt-in (#265), and on
2026-11-17 a gate rerouted to host 1 as a memory lease held its 3 slots
for 1h15m while a `--ab` waited and host 3 had free slots.
Since #823 (owner 2026-11-23) heavyd may still place a plain gate (no
memory steps, -max 60 minutes or less: HEAVYD_OVERFLOW_MAX_MIN, #825)
on host 1 when every pass host that takes it is full and no timing runs
or waits there (agent-tools.md "Overflow to host 1"); offload-gate.sh
runs such a gate. A timing that arrives behind an overflowed lease
waits at most 60 minutes (was 45, the plain cap of #379, which still
holds for a plain lease named to host 1). Naming host 1 stays refused.
Last verified: 2026-11-23.

## Proven evidence on the amd64 host (ADR 0708, task #297, 2026-11-17)

stdproven-offload.sh picks from hosts 2, 3 and 4 and the amd64 host
(`SP_HOSTS` default, least loaded by heavyd's lanes). The amd64 host is
the perf host (ADR 0712) and perf takes it exclusive, so since 2026-11-18
(task #317; 431 min of waits over 10 amd64 jobs in 6 h, alert #23741) an
unpinned run takes it only when its lane has a free slot and no exclusive
lease waiting (`SP_IDLE_ONLY`, default `offload-amd64.env`; the owner,
2026-11-17: that host must not sit idle); otherwise hosts 2 to 4. Perf
for several modules goes as one exclusive lease (`batch perf A + perf B
...`). Last verified: 2026-11-18. That host has no
`/work`: `scripts/lead/offload-roots.sh` gives each host kind its roots
(ssh hosts `/work`, `/work/in`; wsl `~/xo-work` in the WSL home, or
`OFF_WORK` in the env file, and bundles in the Windows home's `xo-ci/off`,
seen by the job as `/mnt/c/Users/USER/xo-ci/off`). The wsl private
repository is `~/xo-ci/priv`, shared with offload-amd64.sh, since bundles
are cut thin against its `refs/offload-amd64/sent` (a fresh repository
under `~/xo-work` lacks their prerequisite commits). stdproven-remote.sh
makes the work root (and on ssh hosts the private repository) on the first run, and
race-rt.sh installs xo's linux-amd64 race runtime under `ROOT/race`
(race-rt-host.sh reads `XO_RACE_ROOT`). A run there is a lease in the
`amd64` lane (`OFF_MAX_MIN`, default 240), never outside it, since the lane
also takes timing runs exclusive. A run picked for (or pinned to) the amd64
host gets `-host "linux/amd64 host"` and amd64 for arm64 in `-backends`;
stdproven's backends default to the host's native backend and llvm.
`offload.sh --rm` is for ssh hosts only, so a failed run's bundle can stay
in `xo-ci/off` there (the remote side removes it once fetched).
Perf and serverperf runs (ADR 0712 as amended, 2fcd29484; xw decision
#117, task #301) go to the amd64 host by default as an exclusive lease
(`OFF_EXCLUSIVE=1`, the Go twin in the same job), or to host 2 when
`OFFLOAD_ENV=offload-arm64b.env`, still exclusive; stdproven-offload.sh
refuses them on hosts 1, 3 and 4 (3 and 4 are containers on the Mac Studio,
never quiet). stdcov counts perf evidence from the amd64 host and host 2,
and host 1 rows (or unlabelled `linux/arm64` ones) committed at or before
ADR 0712's commit (b4def461e, 2026-11-18T01:52:22Z; the evidence file's
commit time, since its date line is UTC: task #304); a row from any other
host is listed as missing performance.
Last verified: 2026-11-17.

## Scheduled jobs pinned to host 2 fall back when its lane is DOWN (task #1461, 2026-12-05)

From 7:30pm on 2026-12-04 host 2 was down (flapping); the jobs pinned to it
failed (hourly.sh's -short step at 11:48pm: "offload-gate: the bundle did
not copy"). Each keeps its pin unless heavyd marks the pin's lane DOWN
(`heavy.sh --status`), then takes gatelib.sh `gate_env_fallback`'s host:
the first other arm64 pass host (2, 4, 3) that is not DOWN and answers
the probe; the pin again when none does.

- hourly.sh -short: the pin is HOURLY_SHORT_LANE (pass2), checked each
  try; a try that lost its host (the bundle did not copy, lost connection,
  refused, timed out) is tried again within HOURLY_SHORT_TRIES (3).
- golden-freecheck.sh: its OFFLOAD_ENV.
- racelong.sh: the rotation's host; the rotation's list first.
- golden-trace.sh: a DOWN host is skipped with a note, not a failure;
  each host's trace stays its own (no other host builds it).

Tests: lanepick_test.sh (gate_env_fallback), hourly_noslot_test.sh,
racelong_test.sh.
Last verified: 2026-12-05.

## A gate whose host is lost mid-run is rerun once (task #1464, 2026-12-05)

From 7:30pm on 2026-12-04 host 2 flapped: 10 gates ended with no
OFFLOAD-RC (offload.sh "no exit status from the host (unreachable?)", rc
4), 12 of 17 gates in the 6 h to 1am, and their owners had to notice and
rerun. offload-gate.sh now treats rc 4 with that line as a lost host, not a
verdict: inside a lease-first lease the gate names the host in
offload-gate-hostlost and exits 7, and the lease is asked again once
without that host; a gate outside a lease moves to the next host once
(og_move, OFFGATE_LOST, no --rm on the lost host). A second loss is not
rerun: the gate ends rc 7 or 4 and says to rerun it. A real failure (rc 1)
is never rerun. Tests: offload_gate_test.sh (9 rows fail at the base).
Last verified: 2026-12-05.

Since task #1497 (2026-12-05, from #1492: the rerun was refused as a stale
base, and a fresh gate was placed on host 2 again while its ssh still timed
out): the gate reports the lost host with `heavyd hostlost ENV`, and heavyd
grants that host's lanes no new lease until a probe that does real work
passes (offload.sh --has-free 12 over ssh, at most every
HEAVYD_LOST_PROBE_SEC, 60; heavyd lost.go), where the TCP reach probe
alone (#693) had a cached "up". A gate inside its lease gates the commit
and base the outer run checked (OFFGATE_HEAD, OFFGATE_MAIN) and skips the
stale check the outer run made, so a rerun an hour later is not refused.
Tests: heavyd TestLostHostDownUntilProbe; offload_gate_test.sh "lost host"
rows (4 fail at the base). Last verified: 2026-12-05.

## A gate with the repo step checks repotest's fast tests before its lease (task #1604, 2026-12-06)

In the 24 h to 2026-12-06 12:40Z, 28 gates failed on their own change and
11 of them failed the repo step, all on 8 internal/repotest tests that run
under `-short` in 4.5 s (41 s with the package build on the Mac; the whole
`-short` repotest takes 352 s). offload-gate.sh now runs the tests
`internal/repotest/prelease.txt` lists on the Mac, through heavy.sh's gate
class, before any lease whenever its steps include `repo`. A failure ends
the gate with exit 1 and go test's failing-test lines prefixed `repo: `,
the lines the host would print; a run with no verdict (a build error)
gates anyway. `OFFGATE_PRECHECK=0` turns it off; a gate inside its lease
does not repeat it; `OFFGATE_PLAN` runs it only with `OFFGATE_PRECHECK=1`.
TestPreleaseListed checks that each listed test exists and does not read
`testing.Short()`. Add a test to the list when it fails gates and runs in
a few seconds without building xo. Last verified: 2026-12-06.

A gate with the stdfast step also runs `xo vet --std-module=std/M` on the
Mac before its lease, for each std module the change touches (gatelib
gate_stdfast_mods), seconds, with the tree's own xo only: the build
xobuild cached for the tree's source key (`go run ./scripts/xobuild
--key`); with none built, the check is skipped and the host decides. vet
reports a check error without its text, so a module with one runs `xo
test --std-module` for its `error XO` lines, printed as `stdfast M: ...`.
Three of the 10 own stdfast failures in that day were such compile errors;
the other 7 (the #1591 binary race, a guard-mode budget) need the host.

## A step beyond pushq --needs needs a reason (task #1609, 2026-12-06)

ds-1's #1594 gate ran short, arm64 and llvm (about 40 host minutes) where
`pushq.sh WT --needs` asked for repo alone. offload-gate.sh now refuses,
before any lease and with exit 2, a gate naming a step that --needs does
not list (repo and xo always run), printing the --needs list; with
`OFFGATE_EXTRA=REASON` it gates and writes `GATE-EXTRA=STEPS<TAB>REASON`
into its log, which xw gates counts as extra-step minutes. The lead's
tiers (`OFFGATE_AGENT=lead`: ctier, hourly, irman, tier-mac) run what they
name. Last verified: 2026-12-06.

## A waiting gate holds evidence runs off its home lane (task #1979, 2026-12-11)

An agent's gate (offload-gate.sh, a memory lease that waits for an empty
lane) waited 1h55m and 2h12m on hosts 2 to 4 on 2026-12-11: short
stdproven leases (`sp-*`) took each freed slot, so the lane never
emptied. Now heavyd gives each waiting gate one home lane (of the lanes
it takes, the one with the fewest busy slots when it first waits; kept
after that), and while it waits no new evidence lease (a name under
`HEAVYD_EVIDENCE_PREFIXES`, `sp-` by default) starts on that lane; the
running ones end and the gate starts. Evidence on the gate's other lanes
starts as before, and an evidence lease that has waited
`HEAVYD_GATE_FIRST_MAX_MIN` (90) starts anyway, so soaks are not starved;
0 turns the rule off. The held lease's reason names the gate. Baseline
for the 24 h measure: `~/xo-lead/notes/xo-lang-2/l2-1979-baseline-jobs-20261211-0650.json`
(`xw jobs --since 24h`: pass2 46%, pass3 53%, pass4 70% of lease time
waiting). Last verified: 2026-12-11.

## A memory lease on a Mac lane counts the Docker VM's growth (task #2252, 2026-12-14)

The 55% free a memory lease on a Mac lane (hosts 3 and 4, containers in
Docker's VM) waited for (task #1159) was unreachable while the VM was
grown: memory_pressure's free percentage is about 100 less wired and
compressor pages, and the VM's guest never hands freed memory back, so its
footprint (56 GB on 2026-12-14, limit 54.8 GB; host 4 capped at 24 GB,
host 3 at 31 GB) stays counted as used. The Mac sat at 43 to 49% free
and rvcmp-s4096 and prof2 waited 5h53m and 5h09m (7 days: pass4 leases
waited 259h52m over 319 leases, pass3 216h45m over 743).

A job in a container can add to the Mac only what the VM can still grow:
its limit (docker info's MemTotal) less its footprint (top's MEM for the
one com.apple.Virtualization.VirtualMachine process), read at most once a
minute (probe.go VMGrowMB). With that known, a memory lease starts when
the free percent less the growth (as a percent of the Mac) reaches 35
(MacMemLeaseVMBar, HEAVY_MAC_MEM_LEASE_VM_BAR): a grown VM starts at 43%,
a fresh VM that can still take 50 GB waits; unknown (no Docker, two VM
processes) keeps the 55% rule. The swap and pressure refusals stay the
backstop (admission_test.go TestMemLeaseVMGrowth). #1159's SIGKILLs were
inside the guest, which the Mac's free percent does not measure. Last
verified: 2026-12-14.

## An urgent lease keeps its lane at once (task #1763, 2026-12-08)

On 2026-12-08 the 0.60.0 candidate ctier's llvm-0 memory lease waited
1h50m on host 3 (alert 476038): the Mac sat at 36 to 38% free against the
55% a memory lease on a Mac lane waits for, stdproven evidence leases kept
starting on the lane, and the part-hold kept it only after about 80
minutes. Memory never reached 55%, since what held it was not the lane's.

heavyd now treats a lease as urgent when it is a priority lease
(`OFF_PRIORITY=1`, `heavyd lease -p`) or a memory or exclusive lease
whose name starts with a prefix in `HEAVYD_URGENT_PREFIXES` (default
`release-`). While an urgent lease waits, no other lease that is not
urgent starts on its lane, whenever it arrived (evidence runs, plain runs
and gates alike); running ones finish. On a Mac lane its memory need, its
p90 peak in heavyd-peaks.json, is checked against what remains once the
lane's running leases end (the Mac's free MB now plus their p90 peaks,
less the admission policy's reserve), not against the live 55% bar; with
no peak recorded it waits for the bar as before.

The peak is pooled across commits (2026-12-08 follow-up): a ctier step's
lease names its SHA (`ctier-5e82943648-llvm-0`), so its own stem has no
runs; under 3 runs of its own, heavyd takes the p90 of every stem that is
the same once commit hashes are removed (`lease ctier-llvm`), the llvm
step apart from devllvm. Before it, the release ctier's llvm-0 waited for
55% with OFF_PRIORITY=1 set. Test: `TestUrgentLeasePeakAcrossShas`.

A routine ctier is not urgent (agents' gates still go first, #1454). Run
a release candidate's tier with `OFF_PRIORITY=1`, or name its leases
`release-...`. Test: heavyd `TestUrgentLeaseKeepsLane` (three of its cases
fail at the base). Last verified: 2026-12-08.

## A release run keeps its lanes between steps and holds long leases off (task #1811, 2026-12-09)

The 0.60.1 release ctier (7708bdfaa4, 2026-12-09) waited 2h05m for
devllvm-3 on host 4 and over 2 hours for corpora-all on host 2, though
every leg was urgent: a release lane runs its steps one after another,
and an urgent lease keeps its lane only while it waits. In the seconds
between one step's end and the next step's arrival, a waiting stdproven
lease started (on host 2, 11 s before corpora-all queued) and held the
lane. Its other legs waited 31 to 58 minutes behind long leases that had
started before the run was queued.

- After an urgent lease ends, heavyd keeps its lane for
  `HEAVYD_URGENT_GRACE_S` (120; 0: off), until the same session's next
  lease (or any urgent one) waits there. Test: `TestUrgentLeaseLaneHold`.
- A `CTIER_RELEASE=1` run writes `~/xo-lead/locks/release-window` ("PID
  SHA") from its start until its last step ends. While the file names a
  live PID (and is under 8 hours old), a new lease on a pass lane
  (`HEAVYD_RELEASE_LANES`, prefix `pass`) whose own limit (`-max`,
  `OFF_MAX_MIN`) is over `HEAVYD_RELEASE_MAX_MIN` (30) waits, and says
  why; urgent leases and agents' gates start. Tests: `TestReleaseWindow`,
  ctier_split_test.sh.
- A release run skips no golden (lead, 2026-12-09): ctier sets no
  `XO_GATE_GOLDEN_PASS_SKIP` for it, so neither a cached pass (identical
  inputs, #1836) nor an identical binary is skipped; keys are still
  recorded. Gates and the 12-hour tier keep skipping.
- Runs with no lane too (task #1889, 2026-12-09: the 0.60.2 release
  ctier's arm64 and cmd whole-lane leases waited 1h47m and more on host
  2 behind ds-1's `OFF_NO_LANE=1` fuzz soak, 8-hour shards heavyd cannot
  see or move): while the window is open, a new `OFF_NO_LANE=1` run on a
  machine with a release lane waits before it starts (`heavyd nolane ENV
  MAX_MIN` says why; offload.sh passes `OFF_MAX_MIN`) unless its
  `OFF_MAX_MIN` is `HEAVYD_RELEASE_MAX_MIN` (30) or less. A soak chain
  therefore pauses at its next shard; a shard already running keeps
  going. Test: `TestNoLaneWaitsInRelease`.
- A release lease (urgent, or named `ctier-`) that has waited
  `HEAVYD_RELEASE_NOLANE_MIN` (20) on a lane whose machine has live
  no-lane runs is posted once as xw event `release.nolane` (subject the
  lease; lane, runs, waited, window), which xw raises as a
  `release-nolane` alert to the lead naming the runs and their agents.
  Test: `TestReleaseLeaseBesideNoLaneReported`.

Analysis: notes/xo-lang-1/t1811/ctier-0601-timing.md. Last verified:
2026-12-09.

## racelong's long compiler units take a memory lease (task #2366, 2026-12-16)

Alert 657508 (2026-12-16): racelong's lease
sp-units-long-internal-llvm-7-racelong-r59 on host 2 peaked at 18033 MB
against a 7509 MB slot share, in a plain one-slot lease beside other
leases that could have been OOM-killed. racelong.sh `lease_mem` now makes
any lease holding a long unit of internal/llvm, internal/arm64,
internal/selfhost or cmd/xo a memory lease (`OFF_MEM=1`: the lane alone,
its peak checked against the lane's memory), as offload-gate's
memory-heavy steps; std race units stay in a plain lease.

Test: racelong_test.sh (the "mem:" checks; the stub offload records
OFF_MEM). Last verified: 2026-12-16.
