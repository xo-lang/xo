# Testing and gates

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Golden selection in a gate

- By binaries (decision 0657, off by default; `XO_GATE_BIN_SELECT=1`
  turns it on): the arm64 step builds every golden with the merge base's
  xo and yours (one std path each, caches off) and runs TestGoldenRun and
  variants only for goldens whose binaries differ (build-info id
  masked), that a side could not build, that use C, or whose directory
  changed (scripts/golden-bin-select.py). Log line `arm64 goldens:`;
  base build in `$XO_GATE_LOGS/bin-select-base.txt`. All goldens run for
  a change to the golden tests, internal/xotool, scripts/xobuild or the
  selector. A selection mode goes on by default only after a measured
  net win on its host. Traps: gotchas/binary-compare-build-id-and-paths.md.
- By inputs (`XO_GATE_IR_INPUTS=0` turns it off): the llvm step runs
  `xo build --list-inputs` on every golden. No golden reads a changed
  file: no IR built. At most `XO_GATE_IR_SCOPE_MAX` (300) do: base and
  HEAD IR for those alone (a std/csv.xo change selects in seconds). A
  compiler or removed std file change, or a larger scope, uses the IR
  manifests. std/rt (Go backend runtime) is no IR input, so a
  std/rt/http.go edit beside std/http.xo stays scoped.
- Sanitizer goldens (TestGoldenTasks, TestGoldenASan): the selection
  plus the touched area's (HTTP: network goldens; scheduler or race:
  concurrency goldens), all for a runtime, LLVM backend or driver change
  (`gate-areas.py --san`, log line `llvm sanitizer goldens:`).
- A gate that builds its base's whole manifest shares it into the
  host's `/work/in` under irman's name with a `.gate` mark (gate.sh
  `ir_share`) for the next gate on that base and host; the log says
  "(shared by irman.sh)" or "(shared by a gate)".

## Light push sets

`pushq.sh WT --needs` and the offload-gate planner ask only for:

- `stdfast`, per changed module, for a std module outside xo's closure
  (`scripts/gatelib/xo-closure.txt`, the std files `xo build
  --list-inputs compiler/xo` reads; refresh with `go test
  ./internal/repotest -run TestXoClosureCurrent -update-closure`), a
  closure module's own `.xo` or `_test.xo`, or a closure module's
  `std/native/M_test.xo` (http, json, time, tls, x509, crypto, archive);
  a nested module (`std/term/vt.xo` beside `std/term.xo`, check's
  std_module_path) is its own M, `term/vt`, its log files named with a
  dash (`stdfast-term-vt.txt`; task #2407):
  - `xo test --std-module=M` (if it has `_test.xo` files), and
    `xo test --std-module=native/M` when `std/native/M_test.xo` exists
    (`std/M` does not run those);
  - the same under `--check=free,guard` on arm64 and amd64 hosts
    (gatelib `gate_stdfast_check`; `XO_GATE_STDFAST_CHECK=0` skips);
  - corpora (`TestStdCorpora/*/M` and `M*`, every backend);
  - `xo vet --cost --std-module=M` (1 to 3 s a module): a XO0913,
    XO0914 or XO0915 note not in cmd/xo/testdata/vetcost-std-allow.txt
    fails (TestVetCostStd, gatelib `gate_vetcost_new`);
  - TestStdChecks (decision 0746).
- `stdwasmnew`, for a new or changed std test file (std/**/*_test.xo;
  any push; changed ones since task #2387): runs its module once with `xo test
  --backend=wasm --count=1 --std-module=M` (Node's WASI, needs node);
  fails unless the summary is `ok:` (gatelib `gate_changed_std_tests`,
  gate.sh `stdwasm_one`; gotchas/new-std-test-module-needs-wasm-skip.md).
- `staleref`, for a std module change (std/M.xo, std/M/,
  std/native/M.xo; not _test.xo) that 1 to 24 internal/llvm goldens
  `use std/M` for: those goldens on llvm and arm64 (gatelib
  `gate_module_hits`, `GATE_MODULE_GOLDENS_MAX`). Larger sets (std/http
  138, std/json 62) are run by mainsmall on main (gate_module_goldens),
  and staleref runs `xo check` on each of them (seconds: 27 sql goldens
  in about 4 s; task #2388, 6c7ac536c7 broke golden sql_prepare unseen). Every
  test/release-eval program using the module is `xo check`ed too, at any
  count (gatelib `gate_module_evals`; lead #2418: #2356's SqlErr change
  broke 35-sql-more, found only by the 0.64.1 release eval).
- `staleref`, for a std change (std/**/*.xo, std/rt/*.go) removing a
  string literal a golden's want.txt expects: those goldens on each
  backend (llvm `TestGolden/NAME` and arm64 `TestGoldenRun/NAME` for
  internal/llvm, gen `TestGolden/NAME` for internal/gen; gatelib
  `gate_stale_goldens`; `GATE_STALE_WHY=1` names the string). Only
  pieces of two or more words count (cut at `${...}`, `%v` and escapes)
  that no added line keeps.
- `selfbuild` and `seedbuild`, plus one or two proving tests you name,
  for a closure change (compiler/, std/native, llrt, closure modules).
- `wasm` (targeted TestSelfhostWasm) for a std/native/llrt or
  std/native/rt*.xo change; `codegen` for compiler/arm64, llvm, ssa.
- No arm64, llvm, cmd or cross suites per push (fast repo checks stay).
  `GATE_FULL_SET=1` restores the full sets.
- golden-freecheck: the arm64 goldens run under `--check=free,guard`
  every 12 hours, `scripts/lead/golden-freecheck.sh` on host 2
  (xw-schedule.conf's OFFLOAD_ENV), a two-slot memory lease that starts
  once 8000 MB are free, at most 120 minutes; a trapped golden is a
  sched-failed alert. Last verified: 2026-12-13.

## Continuous tier (ctier)

- `scripts/lead/ctier.sh` (run_in_background) gates the newest
  origin/main on host 4 (else 3) with every golden, Go parity
  (`XO_GATE_GO_PARITY=1`), no fail fast. Runs in
  `~/xo-lead/notes/ctier/runs.tsv`; a failure in `failures.txt` with the
  bad and last good commit (the lead names the bisect owner). `touch
  ~/xo-lead/notes/ctier/stop` ends it after the current run.
- `sepcomp` step: internal/arm64 tests behind a whole-program guard
  (`skipWholeTier`, `xotool.WholeOnly()`, `sepDarwinEnv`), listed in
  `scripts/gatelib/sepcomp-tests.txt` (TestSepcompTestsListed), backend
  cache on. Gates skip them (gate.sh sets `XO_BACKEND_CACHE=off`, hosts
  `XO_TEST_SEPCOMP=0`). hourly.sh runs the darwin ones (`sep=`), tier.sh
  the whole list.
- `riscv64` step: `scripts/lead/riscv64-tier.sh` under qemu-user,
  std/native's test modules (LLVM) and `scripts/riscv64-sample.txt`'s
  goldens with `--backend=llvm` and `--backend=riscv64`. Needs
  `/work/riscv64` (hosts 2 and 4 only).
- hourly.sh runs cmd/xo on the Mac (`dcmd=`): `go test -short ./cmd/xo`
  (about 150 s), then `scripts/lead/darwin-cmd-tests.txt` (about 15 s).
  Failure: a "FAIL steps: dcmd" main-check alert. Last verified:
  2026-12-14.
- LLVM goldens: a fifth a run, all in 5 runs; sanitizer goldens a
  quarter a run (`llvmsan:K/4`, `XO_GATE_LLVM_SAN_SHARD`).
- llvm step: `CTIER_LLVM_SHARDS` + 1 leases (4: shard 0 runs
  internal/llvm tests outside the golden selection, shards 1 to 4 a
  CRC-32 share of goldens; gate.sh `XO_GATE_LLVM_SHARD=K/N` with
  `XO_GATE_LLVM=all`), `CTIER_SHARD_MIN` (120) minutes each;
  `CTIER_LLVM_SHARDS=0` is one lease. A run takes one shard: the run's
  number (rows of runs.tsv before it) mod `CTIER_LLVM_SHARDS` + 1, so 12
  runs a day cover every golden twice. `CTIER_LLVM_SAMPLE=0` runs every
  shard, as a release run always does. A ctier "good" commit has passed
  only its run's shard. gate.sh `XO_GATE_LLVM_PART=J/P` splits shard 0
  into P parts by `scripts/llvm-test-times.txt` (the last part runs the
  rest); tier-mac.sh's host 3 llvm uses 2 (`TIER_HOST3_LLVM_PARTS`).
- devllvm: `CTIER_DEVLLVM_SHARDS` leases (3; 0: one) of
  `CTIER_DEVLLVM_SHARD_MIN` (95) minutes, shard K = line K of
  `internal/devgoldens/testdata/devllvm-shards.txt` (gate.sh
  `XO_GATE_DEVLLVM_SHARD=K/N`; TestDevLLVMShards checks all 1,037
  programs once), even shards on `CTIER_DEVLLVM_ENV2`
  (offload-arm64c.env, host 3). devllvm.json reports nothing until xo
  dev goldens ends. A gate with `XO_GATE_GOLDEN_TRACE` runs only the
  programs the trace names (`$logs/devllvm-select.txt`). Last verified:
  2026-11-22.
- A step on host 4 or 3 whose lease waits `CTIER_MOVE_MIN` (30; 0 off)
  minutes for the Mac's memory is rerun on host 2's lane pass2, taking
  the whole lane (`CTIER_MOVE_STEPS`: arm64, cmd, corpora-all; never llvm
  or devllvm, which run host 2 out of memory).
- Release run, `CTIER_RELEASE=1`: steps and shards in parallel lanes
  (LLVM on hosts 3 and 4, one lane each; others in 2 lanes on host 2,
  longest first), ahead of queued gates only with
  `CTIER_RELEASE_URGENT=1` (a real release; a dry run must not starve
  gates). `CTIER_NOTES=DIR` keeps a dry run's records apart. Skips no
  golden; heavyd keeps its lanes between steps and holds leases over 30
  minutes off the pass lanes (offload.md). Last verified: 2026-12-09.

### Golden pass keys, input keys, trace

- Pass keys (decision 0737): ctier sets
  `XO_GATE_GOLDEN_PASS_DIR=/work/golden-pass XO_GATE_GOLDEN_PASS_SKIP=1`
  (`CTIER_GOLDEN_PASS_DIR=` off): an llvm `TestGolden` or arm64
  `TestGoldenRun` subtest whose binary (id masked), non-.xo golden files
  and run settings match its last pass on that host is skipped; a
  failure drops the key. The 12-hourly tier (offload-tier.sh) records,
  never skips. gate.sh merges records (`go run ./scripts/goldenpass
  DIR`, `NAME.pass.txt`). Saves the run, never the build. Last verified:
  2026-11-22.
- Input keys: a subtest whose build inputs (xo's binary, `xo build
  --list-inputs`, golden files, C compiler and version, XO_* settings)
  match its last pass is skipped before the build (`cached pass: inputs
  identical to run R at SHA`). `XO_GOLDEN_NOCACHE=1` runs every golden
  (for a bisect). Last verified: 2026-12-08.
- Trace: offload-gate.sh passes `XO_GATE_GOLDEN_TRACE=/work/golden-trace`
  (`OFFGATE_GOLDEN_TRACE=` off), so a compiler change's llvm step selects
  goldens whose compile reached a changed function (gate.sh
  `golden_trace_select`, `(sel-trace)` row of times.tsv, errors in
  `llvm-trace.txt`); all when there is no trace or it cannot answer
  (decision 0737). `scripts/lead/golden-trace.sh [HOST_ENV...]` builds
  it on hosts 4 and 2 (plain lease); `scripts/goldsel/trace.sh OUT` in a
  checkout with bin/xo. xo's largest function stays under 4,000 IR
  blocks. Last verified: 2026-12-01.

### Loops under launchd

- `launchd-install.sh ctier|mainwatch` (install.sh installs it) runs
  `~/xo-lead/agents/NAME.sh` as `org.xolang.NAME` from a login zsh,
  restarted only after a failure exit, output in
  `~/xo-lead/logs/NAME.log`; `uninstall` removes it. Stop a session's
  copy first (mainwatch2.sh; ctier via its stop file) so two never run.
- `mainwatch.sh`: mainwatch2.sh's loop (2-hourly hourly.sh) that keeps
  going after a failing check. A check waits up to 30 minutes for the
  Mac's 1-minute load under 20, then runs; the verdict ends `[Mac load L
  at the start, ...]`, plus `(over 20: a timeout may be the load)`
  (`MAINWATCH_LOAD_MAX`, `_WAIT`, `_POLL`).
- At every wake and every 30 minutes of a wait it runs diskguard.sh
  (Go build cache trimmed by age under 200 GB free, xw `disk.low` under
  100; notes/lead/diskguard.log). scripts/lead/diskcap.sh caps each
  pile: xw runs it `--real` every 2 hours in heavy.sh's bulk class as
  `diskcap-EPOCH`, from origin/main; idle worktrees are listed to owners,
  never removed.
- Each loop writes a heartbeat (`~/xo-lead/xw/beat/NAME`: due epoch,
  what it waits on); xw raises `loop-stale` when overdue.

## scripts/gate.sh

- `scripts/gate.sh WORKTREE STEP...`: named steps. llvm runs only the
  touched LLVM goldens (toolchain.md "A gate's goldens"); llvm, arm64 and
  cmd skip slow tests scripts/gate-areas.txt scopes to untouched areas
  (toolchain.md "Gate test areas"; a new test of a minute or more gets a
  line there).
- Proving steps (PUSHQ_RAN words): `codegen`, `wasm`, `cross`,
  `selfbuild`, `seedbuild` (offload hosts only), and
  - `fieldgen`: TestFieldGeneratorsInSync with the push's xo; required
    by scripts/gen/, the test, or a file holding a generated block;
  - `checkall` (scripts/checkall.sh): `xo check` over test/,
    cmd/xo/testdata, internal/*/testdata and each tested std module
    (e.g. std/sql), with the change's and the base's xo, failing on an
    error only the change reports (scripts/checkall-diff.sh: a file and
    code reported more often than at the base; a message reworded at the
    same file and code is printed as reworded, not new, task #2383);
    about a minute a side; required by a compiler/check .xo change and
    by a std change to an interface's methods (gatelib
    `gate_std_iface_changed`: a `fn` line of an `interface` block added,
    removed or changed, or the interface removed; task #2388), since
    the base's xo reads the std beside it and the change's xo the
    change's, so a program implementing the interface fails only on the
    change's side;
  - `xounit` (`xo test --count=1 compiler/...`): any compiler/ .xo
    change in the full set;
  - `xounitoff` (`xo test --count=1` of compiler/macho or compiler/wasm,
    whichever is touched; outside the closure).
  They run after the other steps, each once; PUSHQ_RAN names those that
  passed.
- gate.sh and pushq.sh share scripts/gatelib/gatelib.sh
  gate_required_steps, so a gate named `cross codegen` runs both;
  scripts/lead/gatesteps_test.sh (TestGateStepsShared) tests it. Last
  verified: 2026-11-08. offload-gate.sh refuses a gate with no steps when
  pushq --needs names none (exit 2, no lease).
- `releaseeval`: scripts/release-eval.sh before a tag (release-eval.md;
  OFF_MAX_MIN=240), never a push gate.
- `warmseq` (decision 0631; `XO_GATE_WARMSEQ=0` skips): a compiler/
  change runs internal/arm64 `TestWarmBuildSequence` (std goldens built
  through caches other programs filled, each byte-equal to its cold
  build; about 50 s). `XO_WARMSEQ=modules` (about 3 min, the 2-hourly
  check) or `all` widen it; `XO_WARMSEQ_SEED` reruns a shuffle; known
  non-replaying entries go in `knownNoReplay`. Last verified: 2026-11-14
- Go parity: `llvm` sets XO_TEST_GO_PARITY=1, and `corpora` runs the Go
  backend's corpora and internal/llvm's `Diff$` tests when the change
  touches compiler/gen, std/rt, or a module std/rt also implements
  (`std_twin`: std/MOD.xo, std/native/MOD.xo, rtMOD.xo or a _test.xo
  with std/rt/MOD.go or std_gen_MOD.go; llrt files named after one,
  jsontext for json, http1 for http). Gate a native std fix with
  `scripts/gate.sh WT llvm corpora`.

### Fail fast, pre-check, exit codes

- The first failing step stops the gate: running steps stop (output in
  `$XO_GATE_LOGS/STEP.stopped.txt`), the rest skip, and `FAIL-FAST: STEP
  failed ...; stopped while running: ...; not run: ...` precedes exit 1.
  `XO_GATE_FAILFAST=0` runs every step (a tier, a sweep).
- Pre-check after repo (`gate.sh: pre-check: ...`): free disk
  (HOSTCHECK-FAIL under `XO_GATE_MIN_FREE_GB`, 10), and as paths need,
  stdgen -check, TestCLIHelp, TestStdChecks (`XO_GATE_PRECHECK=0` runs
  them after the steps).
- Exit codes: 1 failure, 2 refused, 3 stalled xobuild (offload.md
  "Stalled builds and the seed").
- Every `XO_GATE_*` exported where offload-gate.sh runs reaches the
  host's gate.sh (header `from the Mac's environment:`; OFFGATE_GATE_ENV
  wins). A test's own variable (XO_ARM64_GOLDENS) does not: for
  `TestGoldenRun/pin_main` alone, export `XO_GATE_ARM64_PART=own
  XO_GATE_ARM64_OWN=TestGoldenRun XO_GATE_ARM64_GOLDENS=pin_main` and
  name the `arm64` step.
- A step runner change runs `scripts/lead/gate_failfast_test.sh
  WORKTREE` through heavy.sh (about 20 s idle, 153 s loaded; also in
  TestLeadShell); a logs or scratch change runs
  `scripts/lead/gate_output_test.sh WORKTREE` (about 25 s: logs or a
  TMPDIR inside the worktree exit 2; scratch `$TMPDIR/xo-gate-run.*` is
  deleted at the end, TERM too).

### Heartbeats and stalls

- Concurrent steps beat every `XO_GATE_HEARTBEAT_S` (600; 0 off):
  `gate.sh: STEP running (N s ...); STEP.txt N lines; last: --- PASS:
  ...`, plus `no new lines since the last beat` when the log did not
  grow (a hung test).
- A whole-lane lease (memory gate, exclusive) silent for twice its
  STALLED mark (`HEAVYD_STALL_STOP_MIN`, 90 minutes for llvm; 0 never;
  heavyd's STALLED mark is 45 minutes) is stopped with rc 131 and
  `STALLED-STOP`.
- On a host, beats reach the Mac's log as `offload-gate: beat: ...`
  (offload-gate-remote.sh og_progress). A beat with no line, no CPU (by
  process tree) and no process start or end ends `; idle: no CPU and no
  new process since the last beat` and is not forwarded, so the Mac log
  goes quiet only when every job is idle (decision 0735). Last verified:
  2026-11-21.

### Concurrent steps and memory

- `XO_GATE_CONCURRENT=1 scripts/gate.sh WORKTREE STEP...` (opt in):
  steps at once, at most `XO_GATE_JOBS` (default 3), each logging and
  ending with `gate.sh: STEP done in N s`. corpora and corpora-all share
  a job, post-step checks are one job, codegen, wasm, cross, fieldgen one
  each; selfbuild and seedbuild run last. Every gate prints `gate.sh:
  steps took N s`; heavy.sh and heavyd log `peak N MB of the job's tree`.
  Last verified: 2026-11-10.
- Memory admission: the next job starts only while expected peaks fit
  `XO_GATE_MEM_MB`, else the lease's `LEASE_PEAK_MB` (0 or unset: no
  limit, as on the Mac). Peaks: `scripts/gatelib/step-mem.txt` (`KEY
  MB`; `XO_GATE_MEM_TABLE` overrides; unlisted `XO_GATE_MEM_DEFAULT_MB`,
  2000); a job over the budget, or with no line, runs alone. A held job
  prints `gate.sh: KEY waits for memory: its N MB beside the running
  jobs' would pass B MB`. Each job records `KEY (peak) MB mem` in
  times.tsv and `gate.sh: KEY peak N MB resident`; remeasure with
  `XO_GATE_JOBS=1`. A concurrent gate admits `llvm` first when arm64
  uses its golden selection or `XO_GATE_IR_FIRST=1` makes other steps
  wait for it. Otherwise a waiting reader could hold the only slot or
  memory the writer needs (#2498). Last verified: 2026-12-19.
- `scripts/lead/stepmemsched.sh` raises the table daily (`stepmem 1d
  agents/stepmemsched.sh`; pushed with `pushq.sh --docs`) via `xw old gates
  --since 7d | bash scripts/gatelib/step-mem-update.sh` (7 day max plus
  10%, never lowered).
- Go test parallelism: a step-mem.txt line with a per-test cost (`STEP
  MB [since YYYYMMDD-HHMM] test PER [base BASE]`) makes gate.sh's
  `go_par` export `GOFLAGS='-parallel=N -p=1'`, N = (line, capped at the
  budget, minus BASE) / PER, at least 1 (gatelib.sh `gate_go_parallel`);
  `XO_GATE_GO_PARALLEL=N` sets N everywhere. `-p 1` because `-parallel`
  limits one package only. corpora: 1400 MB plus 1300 MB a test, so 4
  in host 2's 7509 MB share.
- `XO_GATE_CORPORA_PARALLEL=N` caps corpora-all's `go test -parallel`;
  tier Mac gates set 12 (`TIER_CORPORA_PARALLEL`, empty: go's default).

### A step hangs or is slow

- Run the same step at main as a control with go test `-timeout` a few
  times its usual length, so a hang prints every goroutine's stack. A
  control that hangs too is a regression on main: message the lead with
  both (it names one bisect owner). gate.sh's diffs step has `-timeout
  20m`. Last verified: 2026-11-07.
- `python3 scripts/serial-hold.py $logs/STEP.json` lists a step's serial
  top-level tests and concurrency per 100 s; serial tests run alone
  (gotchas/go-serial-tests-hold-parallel.md), so add t.Parallel to tests
  without process-wide state.

## Tier

- `tier.sh`: a linux offload step (llvm, cmd) with no slot in 20 minutes
  retries once at the end with OFF_WAIT_MIN=45, else `SKIPPED after
  retry`.
- The 12-hour tier runs the full fixed point (offload-tier.sh fp, its
  own lease) and the Docker LLVM smoke (scripts/docker-llvm-smoke.sh,
  job lead-tierN-llvmsmoke, at most TIER_DOCKER_SMOKE_MAX_MIN=30
  minutes); hourly.sh only with HOURLY_FP=1 and HOURLY_DOCKER_SMOKE=1.
  Last verified: 2026-11-22.
- `tier-check.py N` (decision 0730): before a tag, each step of tier N
  on the candidate is PASS, FAIL or NO-RESULT (counts as failing); exit
  0 only when all pass. The lead records it in OWNER-TAG.md.

## What to test for a change

- A changed default (e.g. `--trimpath`, a default-on pass) runs its full
  suites on the exact tree pushed, after its last commit. An inliner or
  cost-model change runs the full native-vs-LLVM instruction sweep
  before its quiet --ab.
- A change to std/native/llrt pool, tasks, mutex, sched, or allocator,
  scheduler or sync code (alloc, heapos, cabi, heapprof, obj) runs
  ThreadSanitizer tests, `go test ./internal/llvm -run
  'TestRuntime|TestRace' -count=1` (or `go test -short -count=1 -run
  'TestRuntimeThreads|TestRuntimeEventLoop|TestRuntimeAlloc|TestRuntimeRealtime'
  ./internal/llvm`), more than once. gate.sh's llvm step runs for
  std/native/llrt files, but a bare minimum gate runs only what you name.
  A plain store to a word every worker writes is a data race under
  --race: use relaxed atomics (rt.slot_load, rt.slot_store);
  gotchas/page-table-link-with-pages-off.md.
- A new rt intrinsic landing before its first std caller
  (gotchas/seed-older-than-intrinsics.md) lands with a test building a
  caller on every lowering backend, e.g. a `_test.xo` run with `xo test
  --std-module=MODULE --backend=arm64` and `--backend=llvm`.
- A changed printed text: before pushing, `git grep -l -F 'OLD TEXT' --
  '*want*.txt' '*_test.go' '*_test.xo'` and run or update each hit; for
  a text built at run time (`${...}`), grep the printed form.
- A change to an xo command's flags, `-h` help or output: `go test
  ./cmd/xo -run '^TestCLIHelp$' -update-help`, review the diff, then the
  full `go test ./cmd/xo` (about 4 minutes). A `-run` matching nothing
  passes as "ok" (e.g. `-run 'TestHelp'`): check the count ran.
- A fix touching only the failing tests' own code reruns just those
  (`go test ./PKG -run 'TestA$|TestB$'`); the suite only when shared
  code changed.
- A server's stop path: copy internal/llvm/testdata/golden/http_stop_keepalive
  (one process, since `os.proc.request_stop()` happens once): kept-alive
  connections that just answered (each closed), a slow client with half
  a request head (answered with Connection: close, or closed), a request
  in flight (answered with Connection: close). `os.proc.set_grace(2s)`
  turns a regression into "canceled by the grace period: true" or
  missing lines, never a hang. A new protocol, connection state or TLS
  adds its state to a copy run on arm64, LLVM and Go
  (TestGoldenGoParity); gotchas/park-after-stop-check-then-act.md.

## Special golden suites

- `TestSepcompGoldens` (internal/arm64, not -short): std's variants in a
  private cache, then scripts/docker-sepcomp-sample.txt's goldens plus
  sepcompGoldens built against them. A fault seen only with variants
  cached goes in sepcompGoldens.
- `TestGoldenRunIslands` (internal/arm64, not -short): goldens with
  `XO_BRANCH_REACH=262144` (islands and veneers for a far `bl`, which
  clobber x16 and x17, in a small program; real ones only past 128 MB of
  text), plain and with XO_ARM64_REGS=4. Run it for arm64 call sequence,
  thunk, stub or island changes; huge-binary faults go in its list
  (gotchas/veneer-clobbers-x16-thunk.md).
- `pass_*` goldens in internal/llvm/testdata/golden target each optional
  native pass's assumptions; `TestGoldenPassesOff` (internal/arm64, not
  -short) builds each with all passes off and each targeted pass off
  (passHuntTargets) against the same want.txt. A new pass adds one, with
  equal and unequal indexes where it moves memory; confirm with
  `XO_PASSES=-PASS` and `otool -t` that the pass changes the code.
- Runtime faults: one program per case in
  internal/stdtest/testdata/faults/AREA/NAME/ main.xo, want.txt holding
  exit status, stdout and the `fault: ` line. TestSliceFaults runs them
  on go, arm64, llvm outside -short (about 40 s). `go run
  ./scripts/stdcorpus` writes them (scripts/stdcorpus/faults.go); `go
  test ./internal/stdtest -run TestSliceFaults -fault-update` records
  want.txt from the Go backend, the oracle. Slice cases: spec/core.md
  3.6.

## Running goldens and tests

- internal/llvm needs 46+ minutes, past go test's 10 minute default (a
  bare `go test ./internal/llvm` fails at 600s; the binary stops at once
  with advice, internal/llvm/golden_timeout_test.go). Run one golden with
  `-run 'TestGolden/NAME$'` (XO_TEST_GO_PARITY=1 adds Go) or the package
  with `-timeout 90m`; -short is unaffected.
- `-run 'TEST/NAME$'` builds only NAME on every golden driver
  (internal/llvm TestGolden, TestGoldenGoParity, internal/arm64
  TestGoldenRun, internal/gen TestGolden; TestSelfhostWasm
  (XO_SELFHOST_TIER=merge) and internal/devgoldens TestDevGoldensArm64,
  LLVM, Go, ELF via internal/runfilter). A test name with no subtest
  runs all.
- `xo test --std-module=MODULE` runs a module's `_test.xo` files with
  private access (decision 0262); internal/stdtest runs every tested
  module. Only `_test.xo` files hold tests under std/ and compiler/
  (`find std -name '*_test.xo'`); untested modules (std/time,
  std/strings) rely on TestStdCorpora and goldens. `--std-module`
  implies `--fail-empty` (decision 0437; a `--std-module=time` "ok: 0
  passed" is no pass), takes a bare name (`base64` is `native/base64`),
  and exits 2 with the nearest tested modules for an unknown or untested
  name; `xo test PATH` in std exits 2 naming the `--std-module`. "xo
  test: no tests in ..." otherwise exits 0.
- No silent success (decision 0437): the summary names skips (`ok: 1
  passed, 0 failed, 1 skipped (1 uses fs: run with --real)`); XO_DUMP_FN,
  XO_INLINE_REPORT, XO_CACHE_STATS, XO_FE_STATS, XO_PARSE_STATS, XO_PROF
  and XO_PROF_SELF turn the run cache off; `xo query` outside a module
  exits 2 naming --dir; a `go test -run` naming no test exits 1 in
  internal/arm64, internal/llvm, internal/gen and cmd/xo
  (testtmp.RequireRunMatch; gotchas/go-run-matches-nothing.md).
- `xo test --since=REV DIR` and `xo test --std-module=M --since=REV`
  run only tests a change since REV reaches; an unchanged fakes-only
  `--std-module` run replays in about 50 ms (decision 0701).
- `xo test --watch DIR` reruns tests an edit reaches (`a` and Enter: all);
  `xo run --watch DIR` restarts only when the binary changed (SIGTERM,
  `--grace`, SIGKILL). `--json`: a line a cycle and `last.json` under
  `<user cache>/xo/watch/HASH` (decision 0267).
- Programs started by Go tests get their own process group, stopped
  TERM then KILL at test end (testtmp.Guard).
- xotool.Build and asm run xo via `xotool.RunWatched`: after
  `XO_BUILD_LIMIT` (Go duration, default 20m, `0` none) a child gets
  `xo dump PID`, `lsof -p PID` and (macOS) a 3 second `sample` in its
  output, then SIGKILL; the build fails. Last verified: 2026-10-23.
- `--phase-times` on a run cache miss prints `cache run miss: <why>`
  (no entry, binary gone, or the first input that changed: `file
  changed: PATH`, `directory listing changed`, `tree changed`, `probe
  changed` with values, `environment changed: NAME`) and `cache run key
  HASH12 TEXT` per key part. A miss every build: compare two builds' key
  parts and reasons first.

## Building and checking compiler and std edits

- A std, std/native or llrt edit (e.g. std/native/llrt/hserve.xo)
  needs no new xo: `XO_STD=WT/std XO/bin/xo build ...` (or
  `--std=WT/std`). xobuild only for a new runtime intrinsic the compiler
  lowers (gotchas/seed-older-than-intrinsics.md) or a file compiler/xo
  is built from.
- `go run ./scripts/xobuild` builds with the newest clean ancestor build
  (warm caches), first building HEAD in a temporary worktree after a
  far pull. Commit or build clean before an edit run; then each edit
  takes about 10 to 15 s (bench/results/edit-loop-2026-11-05.md,
  gotchas/xobuild-edit-rebuilds-cold.md). `XO_SEED=...` overrides the
  builder, no HEAD build. `XO_XOBUILD_TIMES=1 go run ./scripts/xobuild`
  prints step times, --phase-times and cache stats.
- `go run ./scripts/xocheck [--no-gc] DIR...` (or `go run
  ./scripts/xocheck DIR`) runs `xo check` with an xo matching a fresh
  build (the tree's bin/xo, else a cached build whose checker sources,
  internal/xotool CheckerDirs, match; --no-gc adds compiler/ssa) and the
  tree's std; builds only for edits to compiler/check, compiler/parser,
  .... Never use an older worktree's bin/xo. A std directory is refused
  (`xocheck std/native/llrt` gives thousands of module-not-found errors):
  check a program that uses the module.
- `XO_CLI` pinned to a worktree's bin/xo goes stale on rebase (pushq
  rebases): tests fail at once with `xotool: XO_CLI=... is stale`.
  Rebuild (`go run ./scripts/xobuild`) or set `XO_CLI_STALE_OK=1` for a
  deliberate cross version run. Logs start `xotool: xo PATH (key ...,
  commit ...); tree key ...`: check it when failures look unrelated.
- Output identity: `go run ./scripts/identity [-targets T,...] [-backend
  B] [-step N] [-std DIR] [-out DIR] BASE NEW [DIR...]`. BASE and NEW
  are xo binaries or revisions (built in a temporary worktree; base is
  the change's parent, not main). Every -step-th golden and compiler/xo,
  one std, same output names, caches off, a private backend cache per
  xo; differing pairs kept in OUT/keep; Mach-O by disassembly, ELF byte
  for byte. Exit 1 on a difference or build failure. Run with
  `HEAVY_CLASS=bulk heavy.sh`. Last verified: 2026-10-21.

## heavy.sh exits and lease prediction

- `heavy.sh NAME CMD...` prints NAME-cmd.log's last 20 lines (ending
  `=== ... exit N`) and exits with the job's status (`HEAVY_QUIET=1`:
  silent). Read the `exit N` line, never a piped `$?`. A NAME with a '/'
  exits 2.
- 65, "not queued: a stale xo" (`go run ./scripts/xoclicheck [PATH]`):
  only an xo inside the job's worktree (`XO_CLI` or the command) is
  judged against its source key; other xos pass, except under `go test`
  an `XO_CLI` of another key is refused anywhere. `XO_CLI_STALE_OK=1`
  skips. gate.sh checks its bin/xo too (`XOBUILD-STALE`);
  offload-gate.sh refuses a worktree with uncommitted tracked changes
  (the host builds HEAD). Last verified: 2026-11-08.
- 67, "not queued: a fuzz sweep in the gate class": `stdproven fuzz`
  (or sp-par.sh) under `HEAVY_CLASS=gate` unsharded or `-minutes` 2+;
  shard it to a host or use `HEAVY_CLASS=bulk HEAVY_DARWIN=1`
  (scripts/lead/heavy_fuzz_test.sh).
- 68, "not queued: this run's shape ran past 2 min in the gate class
  before": the median of the newest 10 gate-class runs of the shape in
  14 days (`xw builds --predict SHAPE`; kind:target:flags from xwhook.sh
  xw_job_shape, +short and +run for -short and -run) is over 2 min with
  3+ runs. Use offload-gate.sh, offload.sh, or `HEAVY_CLASS=bulk
  HEAVY_DARWIN=1` for the Mac; `HEAVY_DARWIN=1` in the gate class or an
  xw silent for 5 s runs it (scripts/lead/heavy_predict_test.sh). New
  scripts have no history. Last verified: 2026-11-24.
- offload.sh runs `xw builds --predict NAME --lease` (OFF_NAME or the
  script's) before heavyd queues: newest 10 ended leases of the name in
  14 days. Median over 60 min with 3+ runs: `-plong`, one such lease per
  lane at a time. Newest 3 all rc 124: "not run (exit 2)"; split the
  work or set OFF_MAX_MIN above the median. Names with a commit (ctier
  legs) have no history (scripts/lead/offload_plong_test.sh, heavyd
  TestLaneDecidePredictedLong). Last verified: 2026-11-24.

## Job logs

- NAME-cmd.log (heavy.sh, heavyd), pushq-STEP.PID.log, offgate-*.log.gz
  and lead-tierN-*-cmd.log live in `~/xo-lead/logs/YYYY-MM/` (start
  month); pushq.log in `~/xo-lead/logs/`; none in `~/xo-lead/agents/`
  (`internal/repotest` TestAgentsDirScriptsOnly).
- `~/xo-lead/agents/heavyd logpath NAME-cmd.log` finds a log (newest
  month, then agents/, then gzipped); `-new` gives a new job's path.
- `~/xo-lead/agents/heavy.sh --show NAME [PATTERN]` reads a job's newest
  run in one step: its exit line and log path, then PATTERN's lines
  (`grep -E`) or --wait's summary; use it in place of logpath then grep
  (task #2376; tools/runs.md).
- heavyd gzips logs idle 7 days, hourly (never a held job's).
  `heavyd logprune -dry|-run -cite PATH...` lists or deletes logs idle
  60 days, keeping any named in a text file under a -cite (cite
  ~/xo-lead/notes, knowledgebase/ and an `xw queue --json` dump; about
  40 s). `scripts/lead/logprune.sh` runs daily (`logprune 1d
  agents/logprune.sh`), deleting nothing past 5,000 logs or 2 GB (a
  SCHED-TRAP line; the lead runs that batch by hand). Last verified:
  2026-12-13.

## Bisecting

- `scripts/bisect.sh [--pkg=PKG] [--timeout=D] [--keep] [--skip-verify]
  TEST GOOD BAD` finds the first failing commit and its author. TEST: a
  go test -run pattern (package found at BAD) or a shell command (has a
  space) run with that step's XO_CLI. Each xo uses this checkout's seed
  choice, caches private and deleted. GOOD failing or BAD passing stops
  it (exit 3); `--skip-verify` skips that. After editing it run
  `scripts/bisect_test.sh`.
- Only once the lead names you bisect owner (CLAUDE.md): `HEAVY_CLASS=bulk
  ~/xo-lead/agents/heavy.sh NAME scripts/bisect.sh ...`.
- On a host: `amd64-run.sh REV NAME script scripts/bisect.sh TEST GOOD
  BAD` (one lease, at most 45 minutes), REV a local commit adding the
  repro; TEST like `bash "$XO_BISECT_ROOT/scripts/repro.sh"`
  (XO_BISECT_ROOT is the invoking checkout; exit 0 good, 1 bad, 125
  skip); steps use XO_BISECT_SEED (set by offload-amd64.sh).
- A possibly intermittent failure (fault, signal, race, timeout): rerun
  on BAD about 10 times first; bisect only if it always fails, else a
  repro loop.

## Guards, fuzzers and other scripts

- `scripts/progen-batches.sh`, the amd64 progen runner, TestArithOracle.
- `scripts/progen-props.sh FIRST COUNT [KIND...]`: the thirteen generators
  below on one machine, both seed ranges, for an offload host
  (`amd64-run.sh REV NAME script scripts/progen-props.sh 1 300`; the amd64
  lane takes at most 45 minutes: OFF_MAX_MIN=40). Last verified: 2026-12-23
  `--backend riscv64` (or `llvm-riscv64`) builds linux/riscv64 programs and
  runs them under qemu, on an offload host with `/work/riscv64`:
  `OFFLOAD_ENV=offload-arm64c.env amd64-run.sh REV NAME script
  scripts/progen-props.sh --release --backend riscv64 1 100 cleanup`.
- `internal/progen` TestSharedCacheProperty: programs of all five
  generators built into one back-end cache, each run against its model and
  built again with XO_BACKEND_CACHE=verify. It finds a cache key that leaves
  something out: v0.65.2 fails on
  `XO_SHC_LIST=flow/10906,flow/12993` (gotcha
  cln-cache-key-left-out-borrowed-captures.md). XO_SHC_SEEDS (of each kind)
  and XO_SHC_FIRST choose others. Run some hundred seeds after a change to a
  cache key. Last verified: 2026-12-23
- `internal/progen` TestCheckedProperty (progen.Checked): programs of
  checked arithmetic on Int and the sized integers, with conversions,
  list reads and slices under branches and loops, called with values at
  the ends of the types; the generator's own model gives the wanted
  output, fault messages included. Seeds from 1000000 (CheckedLoops)
  add reductions and element stores over lists of up to 70 elements,
  which the native backends unroll and vectorize. XO_CHK_SEEDS,
  XO_CHK_FIRST and XO_CHK_BACKENDS as for TestAggregateProperty below. Found three missing
  checks and a compiler fault in its first 3,000 seeds. Last verified:
  2026-12-22
- `internal/progen` TestCleanupProperty (progen.Cleanup): closures and
  deferred code. Blocks defer changes of Int, Str, List and struct
  variables and are left by their end, `break`, `continue` (labeled too),
  `return`, `?` and errors; closures capture those variables and are
  stored, returned, composed and passed on. Seeds from 1000000
  (CleanupFaults) fault too, in bodies, closures and deferred code, under
  `task.isolate`; a call that faults leaves its `var` argument as it was.
  Seeds from 2000000 (CleanupRepeats) also fault in sized integers and in
  small inlined functions, and often repeat an expression in the deferred
  code.
  XO_CLE_SEEDS, XO_CLE_FIRST and XO_CLE_BACKENDS as below. No compiler
  bug in its first 7,500 seeds without faults (arm64, amd64, wasm). Last
  verified: 2026-12-24
- `internal/progen` TestFlowProperty (progen.Flow): interface values with
  `var self` methods that are copied, nested, stored, passed as `var`,
  captured by closures and tasks and sent on channels, with contracts,
  errors and defers in the methods. XO_FLW_SEEDS, XO_FLW_FIRST and
  XO_FLW_BACKENDS. Last verified: 2026-12-22
- `internal/progen` TestFloatProperty (progen.Float): expressions,
  comparisons and loops over Float and Float32 with infinities, NaN and
  negative zero, compared bit by bit (NaN aside) with Go's float64.
  Seeds from 1000000 (FloatZeros) take most values from the zeros and
  ones; on LLVM with Apple clang 21 some still differ (gotcha
  clang-signed-zero-folds.md).
  XO_FLT_SEEDS, XO_FLT_FIRST and XO_FLT_BACKENDS. Last verified:
  2026-12-22
- `internal/progen` TestTextProperty (progen.Text): programs over Str and
  List[Str] that keep slices, split pieces and trimmed text (views of
  their source) in variables, lists, struct fields and `var` parameters
  while the source changes, with Go's strings package as the model.
  XO_TXT_SEEDS, XO_TXT_FIRST and XO_TXT_BACKENDS. Last verified:
  2026-12-22
- `internal/progen` TestAggregateProperty (progen.Aggregate): programs
  over random nested structs, enums, lists and generics, each compared
  with the output the generator's own model of value semantics gives, so
  one backend is enough and a bug that all backends share shows.
  `XO_AGG_SEEDS=N XO_AGG_FIRST=S XO_AGG_BACKENDS=arm64,llvm go test -run
  TestAggregateProperty ./internal/progen`; about 20 programs a second
  on the Mac. On the xo before 7acef24211 its first 1,200 seeds hit
  xo-lang/xo#14 twice (seeds 189 and 681). Seeds from 1,000,000
  (AggregateWide) also use maps, closures, tuples, if expressions and
  `?`; the test takes half its seeds from there. After a change to the
  generator, or to how the native backends pass structs, run some
  thousand seeds of each kind. Last verified: 2026-12-22.
- `internal/progen` TestTypePerturbProperty (`progen.TypePerturb`,
  `XO_TYPEPERTURB_PROPS=N`, `XO_TYPEPERTURB_SEED=S`) and `cmd/xo`
  `TestPreludeGenericsCheckToBackendMatrix`: enforce the invariant
  `xo check == ok ==> xo build (native + llvm) != ICE` across prelude
  generic types and methods. Any future intrinsic or lowering in
  `compiler/ssa/` or `std/native/` that restricts element types must add
  the checker constraint (or interface bound) and a negative `xo check`
  test in the same commit (`gotchas/ssa-generic-element-constraints.md`).
- `scripts/lead/objverify.sh XO OUT [NAME...]` (object and debug info
  guard): goldens built with --dsym (darwin, whole program and
  XO_SEPCOMP=1) or --debug-info=split (linux), then `dwarfdump --verify`
  (or llvm-dwarfdump), `readelf -W -a` warnings, and an lldb breakpoint
  on xo_f_main that must stop on main's line table row. Last verified:
  2026-11-18.
- `scripts/pass-fuzz.sh XO BACKEND OUT SEED ROUNDS [NAME...]`
  (miscompile guard): the amd64 sample and pass hunt goldens with a
  random third of passes off (`XO_PASSES`, from SEED and round) and
  `XO_POISON_FRAMES=1`; a failure reruns with all passes on: `FAIL`
  (with its XO_PASSES) or `BASE`. Linux only: `amd64-run.sh REV NAME
  script scripts/pass-fuzz.sh - amd64 pf SEED ROUNDS` (`-` is the host's
  xo).
- `scripts/codesize.py BINARY`: where a darwin/arm64 `__text` goes
  (functions, modules, generic copies, instruction kinds, value word
  copies, release runs, constant addresses); a split link's `_ptext` is
  not in it (sizebreak counts both);
  bench/results/xo-code-size-2026-10-18.md.
- Linux checks on the Mac run in Visor (`scripts/visor-linux.sh`), not
  Docker Desktop (retired, task #2596).
- `scripts/arm64-identity.sh`, `scripts/intel-goldens.sh XO HOST
  REMOTE_DIR WORK` (Intel laptop: one new directory, nothing deleted),
  `scripts/macho-link-compare.sh` (`scripts/macho-symview.py code|data
  EXE` prints code or data by symbol).
- `scripts/gate-http.sh OUTDIR [STEP...]`, `scripts/fuzz-http.sh OUTDIR
  [SECONDS]`.
