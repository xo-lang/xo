# Pushing: pushq, gate scripts, conflicts

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## pushq

- `~/xo-lead/agents/pushq.sh WORKTREE [--base SHA] [-- GATE...]`.
  Pushes wait in heavyd's `merge` lane (decision 0451);
  `~/xo-lead/agents/heavy.sh --status` shows the queue (no daemon: pushq
  queues on its own lock).
- `pushq.sh WORKTREE --needs` prints the checks a gated push will ask
  for (from the merge base; queues nothing): gate those from the start.

### Gate record and PUSHQ_RAN

- scripts/gate.sh runs internal/repotest first (pushq's fast repo
  checks, about 20 s). A passing gate (gate.sh on the Mac or
  offload-gate.sh) writes `pushq-ran`, the steps it ran (a second gate
  of the change adds its own); pushq takes PUSHQ_RAN from it when unset
  and checks a PUSHQ_RAN you set against it: each required word must be
  a step a passing gate of this patch id ran. A check run outside a gate
  goes in `PUSHQ_RAN_HAND="WORD: JOB OR LOG"` (kept in the push log).
  offload-gate.sh refuses OFFGATE_EXTRA when no step beyond --needs is
  named (steps are positional).
- The record's key (gatelib gate_patch_id) leaves out CHANGELOG.md and
  std/changes/*.md hunks, so rebases keep the gate. A worktree with no
  record takes a passing one of the same patch id from another worktree
  (the push log names it), void if that worktree's last gate of the
  change ended other than 0 (130, cancelled, excepted).

### Required checks by path

- compiler/ssa, compiler/arm64 or compiler/llvm sources need `codegen`
  in `PUSHQ_RAN`; std/native/llrt or std/native/rt*.xo need `wasm` (e.g.
  `PUSHQ_RAN="codegen wasm"`): `xo dev codegen
  --backend=arm64,llvm,amd64 test/codegen` and
  `XO_WASM_GOLDENS='<the goldens the change touches>,conc_*,atomic_ops,map_*'
  go test ./internal/selfhost -run '^TestSelfhostWasm$'` (a few minutes;
  the full suite runs in the main check and tier). gate.sh runs both by
  path after its named steps and prints `pushq: PUSHQ_RAN="..."`
  (XO_GATE_PUSHQ=0 skips them).
- Changes to what compiler/xo builds from (compiler/ but compiler/macho,
  compiler/wasm and `_test.xo` files; std/native; std/llrt) need
  `selfbuild`: `XO_MAX_MEM=8G XO_BACKEND_CACHE=off XO_BIN_CACHE=off
  xo build --phase-times -o OUT ./compiler/xo` (wall and phase peak heap
  reported), then that xo runs `scripts/targets-smoke.sh` (about 12 s):
  hello world for `--targets=all`, freebsd/amd64 and arm64, wasip2/wasm
  and LLVM (host, plus linux/riscv64 when XO_LINUXSYSROOT names a
  riscv64 sysroot); any nonzero build fails (`targets-smoke.txt`).
- The same changes need `seedbuild`, offload host only
  (`offload-gate.sh WORKTREE seedbuild`): compiler/xo built by the
  host's seed (XO_SEED, from offload-gate-remote.sh) under
  XO_INLINE_STRICT=1 with its own caches (the hourly fixed point's s1).
  It first runs `XO_STD=WT/std SEED check WT/compiler/xo` (gatelib
  gate_seed_check, seedcheck.txt), CheckXo's check in internal/xotool,
  which reads all of std/native (a `uses sync` there breaks the seed
  build even when compiler/xo's closure builds). Last verified:
  2026-11-15.
- `scripts/gatelib/gate-needs.txt`, read by `--needs`, gate.sh and pushq
  through gatelib.sh: one row per rule (STEP, light or full set, path
  regex, optional added-line regex, source incident). Rows: clihelp
  (compiler/xo), goldenasm (compiler/arm64), tsanmaps and codegen
  (compiler/ssa borrow and rc), codegen (llrt crypto), testheavy
  (heavy.sh, quiet.sh, hangcheck.sh), stdobj (std/native), wasmlist
  (compiler/wasm, netwasi, selfhost wasm tests), vetcost (bench/perf
  programs), evalstages (a top-level std module or a test/release-eval
  stage's files: the release eval stages that use it, task #2460),
  cmdtests (an added or changed cmd/xo test file: its Test functions on
  the Linux host, task #2487), stdcov (a std file gaining a pub declaration; fails only on
  the change's own uncovered ones), xounit (compiler cache and store
  formats), wasm (a new fn in std/native/rt.xo, or
  compiler/wasm/asm.xo), harness (full set: internal/xotool,
  clangcache, testtmp, lifeline, gate.sh), tracebacks (llrt
  crashbundle.xo, fault.xo, or a stderr or traceback line added in other
  llrt writers), record (cmd/xo TestRecordReplay* without -short: llrt
  entry, process, exitst, fxrec, fxtrace or fault.xo, or a std/native
  line naming fxrec, exitst or exit_status; #2328), inputs
  (TestCodegenInputsClassified: a module field set
  in compiler/xo, or an XO_* or file system read in a compiler module).
  Each is a gate.sh check `prove_STEP`: name it as a step or let paths
  require it. A new rule is a row plus two cases in
  scripts/lead/gatesteps_test.sh.
- `std/*.xo` changes run cmd/xo's TestStdChecks with the worktree's
  bin/xo (about 2 s; catches e.g. an XO0804 in std/native/http.xo):
  build bin/xo first, else pushq notes it did not run.
- A corpus, corpus generator or std module with a corpus (changed or
  rebased in) runs `go run ./scripts/stdcorpus -check MODS` on the Mac
  (PUSHQ_CORPUS=0 skips). It and gate.sh's `corpuscheck` go through
  gatelib.sh gate_corpus_run: heavy.sh bulk class, HEAVY_DARWIN=1
  (HEAVY_NESTED=queue inside a gate job), about 10 minutes, never a gate
  slot. Last verified: 2026-11-16.

### Lead shell tests

- Every `scripts/lead/*_test.sh` has a caller: a Go test in
  internal/repotest, or a `scripts/lead/shelltests.txt` line (NAME, then
  its inputs) that TestLeadShell runs, 4 at a time, as
  TestLeadShell/NAME. TestLeadShellListed fails on an unlisted test or a
  changed input list and prints the line. pushq's fast checks skip a
  subtest whose inputs the push leaves alone.
- Mac only (BSD date and sed, plutil, expect): pushq runs it, linux
  tiers skip it. A test needing a real host is a `NAME manual REASON`
  line (offload_test.sh): run it by hand through heavy.sh after its
  script changes. Each subtest has its own process group, stopped after
  10 minutes.

### Squashing and rebases

- Squash only onto your own merge-base:
  `git reset --soft "$(git merge-base HEAD origin/main)"`, commit, let
  pushq rebase. `git reset --soft origin/main` after main moved reverts
  main's new commits: refused ("the push undoes main's last change to
  ..."). pushq also reads the reflog (scripts/lead/straycheck.sh) and
  refuses a path the branch never touched before the squash ("a squash
  onto a moved origin/main"); `git log -g` names the merge base to use.
- A rebase bringing commits into a compiler/ directory the push changes
  type-checks those directories (`go run ./scripts/xocheck DIRS`, 2 s).
- A decision linked twice in decisions/README.md, one Proposed and one
  Accepted, Rejected or Superseded, keeps the decided line (amended into
  HEAD, `adr-dedup.py`); any other duplicate stops the push.
- Before any check using bin/xo (stdgen, prelude interfaces,
  TestStdChecks, TestVetCostStd, new wasm and arm64 goldens), pushq
  checks bin/xo matches the rebased tree (scripts/xoclicheck) and else
  rebuilds with `go run ./scripts/xobuild` under heavy.sh
  (`PUSHQ_STALE_XO=refuse` stops instead, `off` runs the old xo with a
  note). On a worktree already on origin/main this runs before the merge
  lane, logged `(before the lane)`.

### Checks before the lane

- Default on (`PUSHQ_PRE_REBASE=0` off). pushq first runs as
  `PUSHQ_PHASE=pre`, no lock or lane: rebase onto origin/main (Markdown
  add/add conflicts resolved as in the lane) and every check: content
  rules, stdcorpus -check, fast repo checks (internal/repotest and the
  two listed tests), prelude interfaces, TestStdChecks, TestVetCostStd,
  new goldens. A failure ends the push before the wait, logged
  `(before the lane)`; so does a conflict resolve-addadd cannot settle
  (exit 2).
- repotest's 8 slow tests (`pq_fast_slow` in pushq.sh) run only when
  the push changes their inputs (the 2 hour main tier runs them).
  gate.sh's `repo` step uses the same table from the worktree's
  pushq.sh; a gate with no change against its base, or
  `XO_GATE_REPO_ALL=1`, runs them all. A changed internal/repotest file
  runs only its own tests or its `//pushq:owner TestX`; the whole
  package only for a helper in internal/repotest/shared.txt, testdata/
  or a deleted file (TestRepotestShared keeps shared.txt exact).
- The lane run rebases and pushes, rerunning a check only when the push
  and main's new commits overlap (two-level directories, docs not
  counted) or both touch its inputs: stdgen on `std/*.xo`,
  `scripts/stdgen/`, `compiler/gen/`; TestStdChecks on `std/`,
  `cmd/xo/`; corpus check on a shared corpus or generator; fast checks
  on overlap or internal/repotest, xotool or selfhost changes. The log
  names skipped reruns; a HEAD changed after the pre pass reruns all.
  The gate's base goes to both runs as `--base`.
- Tested by scripts/lead/pushq_prelane_test.sh (stub heavyd landing
  commits during the wait; `PUSHQ_TEST_CHECKS` records checks).
  Last verified: 2026-11-17.

### Content checks

- Refused: an edit of a released CHANGELOG section
  (PUSHQ_ALLOW_CHANGELOG=1 for a release's own fix); a std change log
  Breaking entry without a CHANGELOG Breaking line.
- A gated code push citing a decision still Proposed on main parks:
  exit 7, "awaiting acceptance"; scripts/lead/pushq-adrwait.sh saves it
  (worktree, HEAD, decisions, PUSHQ_* and XW_* settings) under
  `~/xo-lead/pushq-adrwait/`. Each landed push runs
  `pushq-adrwait.sh release`: once all are Accepted on origin/main it
  reruns `pushq.sh WORKTREE --gated` with those settings. Rejected,
  Withdrawn, Superseded or Deferred, a gone worktree or moved HEAD drop
  it (push.end rc 5 with why). Commit nothing in a parked worktree.
  `PUSHQ_ADR_OK='<the reason>'` pushes now; `PUSHQ_ADR_PARK=0` refuses
  (exit 4). Tested by scripts/lead/pushq_adrwait_test.sh.
- A std module code change (`xo api-diff std/M origin/main HEAD` exits
  1 or 2) needs a std/changes/M.md line, plus a CHANGELOG.md line for a
  removal, lost `pub` or changed signature, else exit 4 (decision 0765
  step 4b, gatelib.sh gate_std_unlogged). No user visible effect:
  `PUSHQ_STDLOG_OK='<the reason>'`. Last verified: 2026-11-23.
- A cited hash that is an ancestor of neither origin/main nor the pushed
  commit is refused (exit 4; pq_cite_check,
  scripts/lead/pushq_cite_test.sh): describe it in words.
  `PUSHQ_ALLOW_CITE=1` is the lead's. Last verified: 2026-12-07.
- A closing keyword (fix, close, resolve, -s and -d forms) before a bare
  `#N` is refused (exit 4: it closes GitHub issue N). Naming
  `xo-lang/xo#N` without a `Fixes xo-lang/xo#N` line warns
  (pq_issue_check, scripts/lead/pushq_issue_test.sh). Last verified:
  2026-12-10. The hourly xw job ghissues (scripts/lead/ghissues.sh)
  alerts on an open GitHub issue no task title names (`xo-lang/xo#N`),
  or one labeled fixed-on-main with tasks done 13 h or more.
- A commit whose author or committer is not the public identity
  (`NAME <ADDRESS>`: `PUSHQ_IDENTITY`, else line 1 of
  `~/xo-lead/pushq-identity.txt`, since pushq-env.sh scrubs agents' env;
  neither: the guard says so and checks nothing) is refused (exit 4;
  pq_id_check, scripts/lead/pushq_identity_test.sh; publish.sh too):
  `git commit --amend --reset-author --no-edit`; never an agent's name.
  `PUSHQ_ALLOW_IDENTITY=1` is the lead's. Last verified: 2026-12-09.
- A new top-level entry not in scripts/lead/root-entries.txt is refused
  (exit 4; pq_root_check, scripts/lead/pushq_root_test.sh): scratch goes
  outside the repository, test data beside its test, a real new entry is
  listed in the same change. `PUSHQ_ALLOW_ROOT=1` is the lead's. Last
  verified: 2026-12-08.

## Gate scripts

- `. ~/xo-lead/agents/gatelib.sh` (scripts/gatelib/gatelib.sh, from
  install.sh), then `gotests PKG 'TestA|TestB'` for proving tests
  (exactly those, -v, one `--- PASS` each) and `no_tests_check FILE`
  after other go test steps: a `-run` matching nothing or only some
  names passes otherwise (gotchas/go-test-run-matches-nothing.md). Last
  verified: 2026-10-21.

## Rebase or merge conflicts

- `~/xo-lead/agents/resolve-addadd FILE...` (or
  `python3 -I ~/xo-lead/agents/resolve-addadd.py FILE...`; source
  scripts/lead/resolve, via scripts/lead/install.sh) re-merges each file
  from the index: .go by top level declaration (imports united, table
  entries both added merged), other files only where both sides added
  lines at one place (and spec core's `xo vet` row codes). Changes on
  both sides are refused: file left and named (exit 1), resolve by hand.
  Name files one by one under zsh, then `git diff` and `git add` (it
  stages nothing). Last verified: 2026-10-21.
