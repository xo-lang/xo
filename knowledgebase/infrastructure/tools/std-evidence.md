# Std maturity evidence

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Std maturity evidence (decision 0616)

- A module reaches Proven with evidence files under
  `std/evidence/MODULE/` (race, stress, fuzz, review), each header
  naming its commit and the module's source hash. `go run
  ./scripts/stdproven hash MODULE` prints the hash and its files.
- The hash covers std modules, their std/native files, module specific
  llrt files and std/internal.xo, and stops at the runtime (decision
  0616 section 3). The prelude's hash is that runtime (std/prelude.xo,
  std/native/prelude.xo, rt.xo, llrt core); its perf evidence is the
  Str, Bytes, List and Map benches scripts/stdproven's perfOwners names.
- Security reviews follow
  [std-security-checklist.md](std-security-checklist.md). Last
  verified: 2026-11-14.

## Hostile inputs in fuzz harnesses

- A fuzz harness (`internal/stdtest/*fuzz_test.go`) puts package
  `internal/hostile` in a share of its cases, in place of its own edge
  values: `Ints`, `Uints`, `Lengths(width)`, `Digits`, `Hex`, `UTF8`,
  `CutUTF8(s)`, `Nest(open, close, n)` with `Depths`, `Pick(r, xs)`.
- A generator (`scripts/stdcorpus/NAME*.go`) imports `internal/hostile`;
  an own oracle module (`scripts/stdcorpus/NAMEoracle`) keeps a copy at
  `hostile/hostile.go` (`cp internal/hostile/hostile.go
  scripts/stdcorpus/NAMEoracle/hostile/`; repotest
  TestHostileCopiesCurrent checks it).
- repotest TestFuzzHarnessUsesHostile fails a harness when neither it
  nor its generator calls them; unconverted ones are in
  `internal/repotest/testdata/fuzz-hostile-todo.txt` (drop the line
  when converting).

## Scheduled rotations

### Fuzz rotation (fuzzrot)

- xw job `fuzzrot`: `~/xo-lead/agents/fuzzrot.sh` fuzzes the next
  FUZZROT_N modules (4) of `go run ./scripts/stdproven fuzzmods` for
  FUZZROT_MIN minutes each (15), hosts 2 and 3 in turn, each module a
  plain lane lease through stdproven-offload.sh. State
  (`~/xo-lead/xw/sched/fuzzrot.state`) keeps the next module, run count
  and each module's next seed (`-from`); evidence is not committed.
- A failing seed reruns for a minute, then files a bug task to
  xo-lang-2 (`FUZZROT_OWNER`) with test, seed, host and commit; another
  breakage keeps the seed. Between runs the worktree drops files left
  under std (such as std/testdata/fuzz), compiler, internal/stdtest and
  scripts/stdproven. fuzzrot_test.sh covers it. Last verified:
  2026-12-13.

### Race and long test rotation (racelong)

- ADR 0774 item 2; xw jobs `racelong` and `racelong-amd64`.
  `~/xo-lead/agents/racelong.sh` runs the next RACELONG_N units (8) of
  `go run ./scripts/stdproven racelong-units`: `race:std:MODULE`,
  `race:compiler:DIR` (xo test --race of compiler/DIR), `long:PKG:K` (go test -v
  without -short of a chunk of tests that skip under -short: at most
  six, at most 8 minutes by scripts/stdproven/testdata/longtimes.tsv,
  80 s if unmeasured; `go run ./scripts/stdproven longtimes LOG...`
  rebuilds it; a test still running at a timeout counts the timeout less
  the unit's finished tests, task #2369). A chunk over 8 minutes gets
  three times its time as its go test timeout, at most 50 minutes past
  RACELONG_TIMEOUT (task #1983).
- One plain lease, hosts 2 and 3 in turn, via `stdproven units`: no
  unit starts after RACELONG_MIN (40 minutes); RACELONG_TIMEOUT (25
  minutes) per command. `racelong.sh --amd64`: daily slice of 4 units,
  15 minutes, inside the amd64 host's 45 minute lease.
- A failing unit reruns at a fresh origin/main on the same host; a
  second failure (or no rerun) files a bug task (long:internal/llvm,
  arm64, selfhost, cmd/xo, race:compiler:* to xo-1; race:std:* to ds-1;
  RACELONG_OWNER_COMPILER and RACELONG_OWNER_STD override; the rest, and
  an owner `xw agent list` shows RETIRED or whose task add is refused,
  to the lead, task #2369; lead copied by xw msg; `RACELONG_OWNER_LEAD=1`
  sends all to the lead). A skipped unit runs first next time; state
  in `~/xo-lead/xw/sched/racelong.state`, `racelong-amd64.state`.
  Repro: `stdproven-offload.sh WT NAME -- units UNIT`.
- Each mode has its own worktree (`~/xo-wt/racelong`,
  `~/xo-wt/racelong-amd64`; RACELONG_WT overrides) and holds `WT.lock`;
  a live holder makes a run exit 0.
- `racelong.sh --release REV [--amd64]` races RACELONG_RELEASE_UNITS
  (std/http, std/grpc, tls, dns, udp, websocket, sql, sqlite) at REV,
  every unit, in its own tree (`~/xo-wt/racelong-rel`, `-rel-amd64`).
  ctier.sh runs it in release runs (CTIER_RELEASE=1;
  CTIER_RELEASE_RACE=0 skips); a failure fails the run.
- Results go to xw as `racelong.unit` events and `racelong.units`
  lists; `xw racecov` names units never run per arch. racelong_test.sh
  covers it. Last verified: 2026-12-16.

### Scheduled ctier stop rules

- A scheduled ctier run queues no further step when
  `~/xo-lead/locks/cancel/ctier-SHORT` exists (a step's lease is
  `ctier-SHORT-STEP`; cancel both to stop now), when runs.tsv has a
  pass at a commit containing this one, or when the commit is over
  CTIER_STALE_H (12; 0 off) hours old and origin/main moved. It logs
  `ctier: stopped before step U: WHY`, posts `ctier.stop` and ends rc
  75: no verdict, no bisect. Last verified: 2026-12-10.

## Go test tables (stdproven gotests)

- `go run ./scripts/stdproven gotests [-backends arm64,llvm] [-check]
  MODULE` (decision 0720) runs the Go _test.go tables listed in
  `std/evidence/MODULE/gotests/tables.txt` through a Go adapter
  (`gotests/go`) and an Xo one (`gotests/main.xo`), prints each
  MISMATCH, and writes `gotests.md` (`-check` writes nothing).
- FIELDS: `NAME:const` (a constant or `|` of them; `PKG.NAME` for
  another package, `otp.AlgorithmSHA1`, std/evidence/otp/gotests); `NAME=DEFAULT` for a missing
  or `nil` key (`Comma=0`, zlibTests' `dict=`); `NAME:bytes` keeps
  non-UTF-8 text (std/evidence/gif/gotests; an Xo main gets "" unless
  it keeps it, as std/evidence/compress/gotests/main.xo does with
  U+FFFF, `b64:`); `NAME:json` for nested string tables
  (`setCookies:json,queries:json`, std/evidence/cookiejar/gotests);
  `NAME@PATTERN` reads a file beside the test
  (`.@testdata/pngsuite/{}.png`, std/evidence/png/gotests; missing is
  skipped); `.` reads values of `[]int64{...}` as themselves.
- Literals: integer or rune slices join with commas; constant
  expressions fold; `[]byte("...")`, `strings.Repeat(LIT, N)` and
  `must...`/`Must...` calls (`mustIP("::1")`,
  `netip.MustParsePrefix(...)`, std/evidence/netip/gotests) read as the
  literal; `math.Float32frombits(LIT)` and `Float64frombits(LIT)` as
  bits (std/evidence/float16/gotests); `10 * time.Millisecond` and
  `time.Duration(N)` as nanoseconds (std/evidence/rate/gotests).
- `TestX.range` is the first `for ... := range []T{...}` literal of
  TestX (`TestX.range2` the second; std/evidence/big/gotests).
- A `gotests/go/go.mod` (with go.sum) makes the adapter its own module
  requiring the ported module (golang.org/x/net, x/text); the measure
  line names its version. An adapter result "" is an empty-line case.
  Last verified: 2026-11-19.

## Fuzz runs (stdproven fuzz)

- `go run ./scripts/stdproven fuzz [-cases N] [-hours H] [-batch N]
  [-backends B] [-host LABEL] MODULE` runs every harness naming the
  module with fresh seeds to 1,000,000 cases per backend or 8 hours,
  writing `fuzz.md`. A seed killed before its first case (`signal:
  killed; 0 passed, 0 failed`) reruns once; a mismatch or second kill
  fails.
- On the hosts: `~/xo-lead/agents/stdproven-offload.sh WORKTREE NAME
  -- fuzz -host "linux/arm64 host 2" MODULE`, from a commit on main.
  stdproven refuses a `-host` whose OS/ARCH differs from where it runs.
- A failure shows the last 20000 bytes; the whole output goes to
  `~/xo-lead/stdproven-out/NAME/LABEL.txt` ("the whole output of a
  failing run: ..."), or `stdproven-out/` for a local `go run
  ./scripts/stdproven`.

### Shards and host pick

- `SP_SHARD_MIN=55 stdproven-offload.sh WT NAME -- fuzz -host
  "linux/arm64 host 2" MODULE` runs `stdproven fuzz -minutes 55`
  shards, each a lane lease (OFF_MAX_MIN 75) named BASE-sN. Touch
  `~/xo-lead/locks/cancel/BASE` (or BASE-sN) to stop: no new shard,
  the running one stopped via `heavyd cancel`, exit 130, within
  SP_CANCEL_POLL seconds (60); an older cancel/BASE is removed.
- Each shard's xw end reads "stdproven NAME-sN: shard N of up to M,
  partial (S seeds, C cases so far), not the row's verdict" (M is
  `-hours`, 8, over SP_SHARD_MIN); only "pass at full depth" or a
  failure is a verdict. A shard starts no round its longest round
  would push past its minutes, and writes `result: partial` with
  `cases:`, `elapsed:`, `shards:`, committed in WT for the next shard,
  until `result: pass`. stdcov counts only `result: pass`.
- No OFFLOAD_ENV: the least-loaded of hosts 2, 3, 4 (first on a tie),
  the `-host "linux/arm64 host N"` label rewritten, chosen again per shard; a shard waiting 5 minutes
  (SP_MOVE_MIN) moves. OFFLOAD_ENV pins; SP_PICK=0 keeps host 2
  (stdproven_offload_test.sh). Last verified: 2026-11-16.
- Scaling runs are timings (ADR 0712): host 2 (or the amd64 host if
  OFFLOAD_ENV names it), pinned (OFF_PIN), hosts 3 and 4 refused (rc
  2). Last verified: 2026-12-11.

## Batches and leases

- `stdproven-offload.sh WT NAME -- batch fuzz -host "linux/arm64 host
  2" url + race url + stress url + fuzz html`: each group of a `batch`
  or `par N` is its own run, lease and host pick (N at once for `par
  N`, one xo build per group); a failing group stops none; rc 1 if any
  failed (stdproven_split_test.sh).
- Lease cap: OFF_MAX_MIN, else at least SP_GROUP_MIN (60) from the
  legs: stress `-minutes` (30) x 3 x backends (2; 1 with `-parallel`)
  + `-check-minutes` (5) + 25 (210 default); fuzz `-minutes` M + 40,
  else `-hours` (8) x 60 + 40; race `-stress-minutes` (10) x 2 + 40;
  racelong SP_MOD_MIN (140).
- Lease name sp-AGENT-KIND-MODULE-NAME (XW_AS or OFFGATE_AGENT;
  OFF_NAME kept): `touch ~/xo-lead/locks/cancel/NAME` stops that run.
- SP_ONE_LEASE=1: one job returning files at the end
  (gotchas/stdproven-batch-180-minute-cap.md); cap SP_MOD_MIN (140) a
  module, fuzz at least M + 40, `par N` N at once; a set OFF_MAX_MIN is
  kept; a single run keeps offload.sh's 180 (not a soak: SP_MOD_MIN).
- Lanes: fuzz and racelong (or a batch with one) are soaks outside the
  lane (OFF_NO_LANE=1); other kinds take a plain lane lease. A stopped
  batch keeps finished files
  (gotchas/stdproven-batch-timeout-loses-results.md). "commit first"
  ignores std/evidence, so one worktree serves many runs.

## Stress and race kinds

- `stdproven stress` (decision 0717) runs each backend until 2 runs
  pass the memory bar (median of minutes 15 to 17 against the last 3,
  under 10%), at most 3; each run is a `stress.md` line; any mismatch
  or fault fails.
- A module needing Go (std/go, or `use go "..."`, refused natively
  with XO1201) runs stress and fuzz on the Go backend alone unless
  `-backends` is given, without the `--check=all` run (`goOnly`,
  TestGoOnlyModule).
- Race runs the module's tests (std/MODULE_test.xo,
  std/native/MODULE_test.xo), corpora and stress program under --race;
  a module with neither tests nor corpus (websocket, dns) uses the
  stress program on loopback, noted in race.md (-stress-minutes 0
  then refuses).

## Many modules at once

- Phases stress, race, fuzz; one soak batch per host per phase
  (OFF_NO_LANE=1) with `stdproven-offload.sh ... -- par N KIND ARGS
  MODULE + ...` (64 task stress each): 4 wide on host 3, 3 on host 4,
  2 on host 2 (third slot for gates). `par N batch ...` reads as `par
  N ...`; a nested `batch` or `par` is refused.
- The xw preflight refuses past OFF_MAX_QUEUED=3 open runs or while the
  Mac (hosts 3 and 4 run on it) is over its memory or load bar; retry
  every 5 minutes. Race takes about 18 to 21 minutes a module.
- Mac fuzz: 30 minute shards, 4 modules through heavy.sh, waiting
  while load is over 48 or memory under 45% free. Push passes per phase
  with `PUSHQ_TASK=ID pushq.sh WT --docs` from a fresh worktree.

## Scaling, interop and invariants (decision 0769)

- `go run ./scripts/stdproven scaling MODULE` times each case of
  std/evidence/MODULE/scaling/main.xo at n and 10n; fails on an n run
  under 10 ms, memory over 15x, time over 15x without a twin, time over
  1.5x the Go twin's growth (std/evidence/MODULE/scaling/twin, medians
  of 3, same run), or a guard case without a `scaling guard: NAME`
  test.
- `stdproven interop MODULE` and `stdproven invariants MODULE` run
  std/evidence/MODULE/KIND/run.sh (exit 0 and a `measure: ...` line);
  `stdproven interop -na REASON MODULE` when nothing is ported.
  Protocols: decision 0769's Implementation section. Last verified:
  2026-12-09.
