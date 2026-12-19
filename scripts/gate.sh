#!/bin/bash
# gate.sh: an agent's gate before a push, as named steps (CLAUDE.md
# "Tests"); run it under the heavy lock (scripts/lead/heavy.sh NAME
# scripts/gate.sh ...). It rebuilds WORKTREE's bin/xo, then runs each
# step with that xo and prints one line per step, then GATE-DONE.
#
#   scripts/gate.sh WORKTREE STEP...
#
# Steps:
#   repo     internal/repotest, which runs first in every gate anyway (named:
#            also with XO_GATE_REPO=0); its slow tests only when the change
#            reaches their inputs, by pushq's table (repo_skip, task #1540;
#            XO_GATE_REPO_ALL=1 runs them all)
#   short    go test -short over the repository (runs/ excluded)
#   arm64    the full tests of internal/arm64
#   sepcomp  the internal/arm64 tests behind a whole-program guard
#            (scripts/gatelib/sepcomp-tests.txt), with the backend cache
#            on and XO_TEST_SEPCOMP=1: every other step skips them (task
#            #2134; ctier runs it, hourly.sh and tier.sh the same list)
#   llvm     the full tests of internal/llvm, skipped when every file
#            the branch changes is native backend only (owner,
#            2026-10-18; see native_only below); XO_GATE_LLVM=1 runs it.
#            The goldens on the Go backend too (TestGoldenGoParity) only
#            with XO_GATE_GO_PARITY=1, a diagnostic: std needs no Go half
#            since decision 0746 stage 1 (task #732), so no gate or tier
#            asks for it. Its
#            golden programs are only those the change touches (owner,
#            2026-10-22; llvm_goldens below): XO_GATE_LLVM=all runs
#            every one
#   corpora  internal/llvm's Test*Diff differential tests (the native
#            backends against Go's own packages): run when the branch
#            changes a std module (std_change); skipped otherwise. The
#            Go backend's corpora (TestStdCorpora/go/) no longer run
#            (decision 0746 stage 1, task #732)
#   cmd      the full tests of cmd/xo
#   irmanifest
#            HEAD's LLVM IR manifest alone, into the manifest cache, a clean
#            tree only (scripts/lead/irman.sh runs it for main's commits and
#            shares it with every offload host; no repo run before it)
#   fuzz     the private-module parser differentials of internal/stdtest
#            against Go's own parsers: http1's raw request head, its
#            response head, the request smuggling framing table, and
#            neturl's URL parse, non -short and at their default case
#            counts. 20 s alone and 42 s while corpora-all ran, both
#            measured 2026-10-26 (2000 URL cases on arm64 and
#            LLVM, 300 head and response cases, 41 smuggling rows) with a
#            warm xo; run it in every tier (lead, 2026-10-26: 0.33.0's
#            exit criterion 6 is that these run in the full tier)
#   devllvm  internal/devgoldens TestDevGoldensLLVM: every golden program
#            built by xo dev with the LLVM backend and run (#154: no tier
#            ran it, so latch's missing __udivti3, fixed 5f8dd6f98, went
#            unseen); the 8-hourly tier runs it, in 3 shards
#            (XO_GATE_DEVLLVM_SHARD=K/N, devllvm-shards.txt; a push's
#            gate with XO_GATE_GOLDEN_TRACE runs the traced programs:
#            devllvm_select, task #1170); a push's gate builds with
#            XO_SEPCOMP_LLVM=1 and the backend cache on in a new
#            directory (devllvm_sep_on, task #1207)
#   corpora-all
#            every testdata corpus of internal/stdtest on the native
#            backends (TestStdCorpora: arm64 and LLVM, the Go backend's
#            skipped since decision 0746 stage 1; the http,
#            httpurl, mime, multipart and mail tables are the seeded
#            Go-oracle differentials among them). 10 min 32 s measured
#            2026-10-26, mostly clang -O2 thin LTO links of the LLVM
#            corpora; the 8-hourly full tier runs it every time (lead,
#            2026-10-26). The `corpora` step below is the cheaper Go
#            differential subset a per-change gate runs.
#   corpuscheck
#            go run ./scripts/stdcorpus -check: every committed corpus
#            against its generator (26 s and 1.8 GB on the Mac,
#            2026-11-15); the full tier's Mac steps run it, since the
#            oracles need the module cache (lead, 2026-11-15)
#   alloff   internal/arm64's goldens with every optional pass off
#            (XO_PASSES, compiler/arm64 passes.xo)
#   fp       the self rebuild fixed point (scripts/bootstrap-xo.sh); its
#            output (about 3 GB) is removed after
#   warmseq  std goldens built through caches other programs filled, with
#            the default cache settings (internal/arm64
#            TestWarmBuildSequence, gate subset; and TestFrontCacheVerify-
#            AcrossPrograms, two pairs under XO_BACKEND_CACHE=verify, whose
#            read-set check names a body's read its entry does not record,
#            task #353, about 25 s): run after the steps
#            named when the branch changes compiler/ (warmseq_change);
#            XO_WARMSEQ=modules or all for wider sets
#            (a build that differs from its cold one is kept in the
#            keep dir's warmseq-keep/, warm and cold, task #471)
#   chkcache the module check cache's auto mode against a cold check
#            (internal/arm64 TestModuleCheckAuto, ...Generic, ...Zones,
#            ...Kernel, ...KernelUnknown):
#            run after the steps named when the branch changes
#            compiler/check, compiler/ssa or compiler/xo (the build
#            driver; its output must be the same warm and cold), since XO_CHK_CACHE=auto is the
#            default of xo build and run (owner, 2026-10-22; two warm and
#            cold differences slipped past the per-push gates before);
#            XO_GATE_CHKCACHE=0 skips that
#   stdwasm  every std test module under `xo test --backend=wasm` with
#            Node's WASI as XO_TEST_EXEC (decision 0610); a module passes
#            when its summary line is ok, its listed wasm skips named
#            there. Needs node; about 4 minutes on host 2 (2026-11-11);
#            for the 8-hourly full tier
#   targetbr internal/repotest's TestTargetBranchesExercised and
#            TestWasmNativeOnlyGuarded (#362): every target branch of a
#            reached std/native function runs on a lane building for it,
#            and no native-only rt.* call is built for wasm unguarded.
#            About 15 s; when named and for std/native changes
#            (gate-needs.txt)
#   pubtree  internal/repotest and the target branch sweep in a clone
#            without the paths the public mirror leaves out
#            (scripts/publish-removed.txt, task #1815); for repotest and
#            top-level scripts/ changes (gate-needs.txt)
#   stdcov  internal/repotest's TestStdAPICovered with the resolved sweep
#            (`xo dev edges` over every program, XO_STDCOV_JOBS at once,
#            default 2; 3636 s in tier 69 on the Mac beside other steps
#            with NumCPU jobs; at 2 jobs 417 s alone on host 2, 2026-11-12,
#            host memory 19.2 to 22.9 GB of 24 GB). When named, when a std change adds a pub declaration (gate-needs.txt, #140), and by the 8-hourly tier (tier.sh):
#            never after other steps by path, since per push only the bare
#            minimum runs (owner, via lead 2026-11-12; it auto-ran for std
#            pushes from 2026-11-11 and outran a 90 minute gate lease)
#   cross, codegen, wasm, selfbuild, seedbuild
#            pushq.sh's proving checks (below; wasm also runs
#            TestWasmCommandGoldens under wasmtime where the host has it): named, each runs after
#            the other steps even when the paths do not require it, and
#            is named in the PUSHQ_RAN line when it passes
#   (after the steps named)
#            internal/arm64 TestAmd64CrossBuilds (four programs built for
#            linux, windows and darwin amd64, "cross") when the branch
#            changes compiler/arm64 or ssa .xo or std/native/llrt
#            (XO_GATE_CROSS=0 skips that); and internal/arm64
#            TestSwitch65535Arms when it changes compiler/arm64/jumptab.xo
#            (the match lowering; XO_GATE_SCALE=0 skips that); and
#            cmd/xo TestCLIHelp (about 2 s) when it changes xo's help text
#            (compiler/cli/cmdhelp) or its goldens (cmd/xo/testdata/clihelp,
#            clihelp_test.go; XO_GATE_HELP=0 skips that); and
#            internal/arm64's cache tests (-run 'Cache|BinCache',
#            TestMachoBinCache among them) when it changes compiler/xo's
#            bcache.xo, parallel.xo, packseg.xo or cache.xo
#            (XO_GATE_CACHE=0 skips that; lead, 2026-10-30); and
#            internal/arm64 TestStdStoreBuilds when it changes a std
#            module's source (std/*.xo, std/native/*.xo or a
#            std/native/MOD/ directory; XO_GATE_STDSTORE=0 skips that;
#            and internal/stdtest TestStdModules on arm64 for every std
#            module with tests that uses a changed std .xo file's module,
#            directly or through other std modules (std_mods, "stdmods";
#            lead, 2026-11-11: a Url field broke native/http's table
#            past its gate; XO_GATE_STDMODS=0 skips that; past
#            XO_GATE_STDMODS_WARN_S, 300, it warns, task #1520);
#            lead, 2026-11-06); and
#            internal/llvm's TestRaceSyncTable and TestRaceSyncTableArm64
#            on darwin when it changes llrt's task, scheduler or race
#            runtime (XO_GATE_RACE=0 skips that; lead, 2026-10-31); and
#            the checks pushq.sh requires by path (gatelib.sh
#            gate_required_steps, the function pushq.sh asks with), `xo dev codegen` for
#            compiler/ssa, arm64 or llvm and TestSelfhostWasm for llrt or
#            std/native/rt*.xo, and one cold build of compiler/xo with
#            the new xo under XO_MAX_MEM=8G with --phase-times for what
#            compiler/xo builds from (compiler/ but macho and wasm,
#            std/native, std/llrt; "selfbuild") and, for the same paths,
#            one build of compiler/xo by the offload host's seed
#            (XO_SEED) under XO_INLINE_STRICT=1, the hourly fixed
#            point's s1 (on an offload host only; "seedbuild", lead,
#            2026-11-08), and internal/llvm
#            TestFieldGeneratorsInSync for scripts/gen or a file holding a
#            generated block (its table; "fieldgen", lead, 2026-11-08),
#            `xo test compiler/...` for a compiler/ .xo change ("xounit",
#            lead, 2026-11-12), `xo test` of compiler/macho or
#            compiler/wasm for a change there, outside xo's closure
#            ("xounitoff", #826),
#            printing the PUSHQ_RAN
#            value to push with (XO_GATE_PUSHQ=0 skips them; lead,
#            2026-11-06)
#   warm    the backend caches across xo builds (decision 0275): the
#            parent commit's xo is built, then TestFrontCacheAcrossPrograms
#            fills a cache with it and builds every program again with
#            this xo, through the cache and with it off (XO_TEST_WARM_XO);
#            then internal/arm64's TestGoldenRun with XO_BACKEND_CACHE=verify
#            against the user cache, which every earlier xo warmed: a stale
#            entry of another xo fails the build
#
# The branch's changes are counted from $XO_GATE_BASE, else the
# merge-base of HEAD and origin/main.
#
# XO_GATE_CONCURRENT=1 runs the named steps at once, at most XO_GATE_JOBS
# (default 3) at a time (opt in; see "XO_GATE_CONCURRENT" below).
#
# Logs go to $XO_GATE_LOGS (default $TMPDIR/xo-gate-WORKTREE_NAME), one
# file per step; logs or a TMPDIR inside the worktree are refused (exit
# 2), and the steps' scratch lives in $TMPDIR/xo-gate-run.*, deleted when
# the gate ends, passed, failed or stopped (task #168). The first step that fails stops the gate (fail fast,
# lead, 2026-11-15): the steps still running are stopped, those not
# started are skipped, and a FAIL-FAST line names them;
# XO_GATE_FAILFAST=0 runs every step as before. The exit status is 1 when
# any failed, 2 for a refused gate, 3 for a stalled xobuild.
set -u
# a step name in WORKTREE's place (`gate.sh arm64`, 2026-10-30) ran the
# steps in the caller's directory and reported their failures as the
# gate's: refused
wt=$(cd "${1:?usage: gate.sh WORKTREE STEP...}" 2>/dev/null && pwd) || { echo "gate.sh: $1 is not a directory (usage: gate.sh WORKTREE STEP...)"; exit 2; }
shift
# WORKTREE must be an xo checkout (2026-11-11, gotcha
# heavy-cwd-runs-another-repos-gate): a gate given another repository has
# nothing of xo's to build or test
[ -d "$wt/compiler/xo" ] && [ -f "$wt/scripts/gate.sh" ] || { echo "gate.sh: $wt is not an xo checkout (no compiler/xo); give WORKTREE as the xo worktree you gate"; exit 2; }
logs=${XO_GATE_LOGS:-${TMPDIR:-/tmp}/xo-gate-$(basename "$wt")}
# where a step keeps binaries that differ (warmseq #471, chkcache #476):
# GATE_KEEP (offload-gate-remote.sh sets it to the host's
# /work/offgate-keep/NAME, kept 3 days; the logs are removed with the
# gate's worktree), else the logs
gate_keep=${GATE_KEEP:-$logs}
mkdir -p "$logs"
# the logs and the scratch stay outside the worktree (task #168; memory
# "Gate output outside worktree": 2026-10-21 a git add -A after a gate
# committed its .gate-* files): a log or TMPDIR inside it is refused
wtp=$(cd "$wt" && pwd -P)
for o in "logs=$logs" "TMPDIR=${TMPDIR:-/tmp}"; do
  op=$(cd "${o#*=}" 2>/dev/null && pwd -P) || continue
  case $op/ in "$wtp"/*) echo "gate.sh: ${o%%=*} ($op) is inside the worktree $wtp: gate output goes outside it (set ${o%%=*} elsewhere)"; exit 2 ;; esac
done
# one gate per log directory (lead, 2026-11-10: a dry run of tier.sh
# wrote into a running tier's xo-gate-lead-tierN): $logs/.gate.pid names
# the gate using it; a live gate.sh there refuses this one (exit 2). The
# pid is only checked for liveness and that it is a gate.sh, never signaled.
gp=$logs/.gate.pid
# (-f first: bash opens <"$gp" before 2>/dev/null applies, so a first
# gate printed "line 126: .gate.pid: No such file", lead, 2026-11-10)
if [ -f "$gp" ] && read -r op <"$gp" && [ -n "$op" ] && [ "$op" != $$ ] &&
  ps -p "$op" -o command= 2>/dev/null | grep -q 'gate\.sh'; then
  echo "gate.sh: $logs belongs to the running gate pid $op; set XO_GATE_LOGS to a directory of your own"
  exit 2
fi
echo $$ >"$gp"
# every step's scratch (the fixed point's ~3 GB, IR and base trees) is
# made under $gt, deleted when the gate ends however it ends: a stopped
# or fail-fast gate left them in TMPDIR (task #168; memories "Delete fp
# outputs", "Trim scratch per gate"). XO_GATE_FP_KEEP=1 still moves a
# failed fixed point's output into the logs first.
gt=$(mktemp -d "${TMPDIR:-/tmp}/xo-gate-run.XXXXXX") || exit 1
trap 'rm -f "$gp"; rm -rf "${gt:?}"' EXIT
# a stopped gate stops its running steps first (their own $! only, as
# ff_check), so none writes into $gt after it is deleted
trap 'for kp in ${jobpids:-}; do gate_tree_kill "${kp#*:}" 2>/dev/null; done; exit 143' TERM
trap 'for kp in ${jobpids:-}; do gate_tree_kill "${kp#*:}" 2>/dev/null; done; exit 130' INT
rm -f "$logs/times.tsv" "$logs/golden-sel.txt"
cd "$wt" || exit 1
# gate_required_steps and gate_plan: the proving checks, as pushq.sh asks
# for them (the tree's own copy, so a gate and its pushq agree)
. scripts/gatelib/gatelib.sh || exit 1
# a base that lacks main's test-input commits from over an hour ago fails
# on diffs main already fixed: refused (GATE_STALE_OK=1 gates anyway)
gate_stale_check . || exit 2
# XO_GATE_SELFTEST_NOBUILD=1 (task #1266): gate_failfast_test.sh's cases
# run only selftest steps, which run no xo, so they skip the xo build,
# the race runtime and the check below (one case still builds). Each case
# rebuilt xo before: in a tree with an uncommitted change to xo's inputs
# xobuild reuses no cached xo, so ds-1's 15 cases with a dirty
# std/netip.xo took about 40 s each and go test ./internal/repotest
# passed its 10 minutes (2026-12-03). Only with XO_GATE_SELFTEST=1,
# XO_GATE_BASE=HEAD (no proving checks from the diff) and selftest steps.
# It skips the checks by path too (after_steps), which an uncommitted
# change still names under XO_GATE_BASE=HEAD.
# A selftest step without XO_GATE_SELFTEST=1 is refused here, before the
# xo build: refused after it, gate_failfast's case built xo cold in a tree
# with an uncommitted change to xo's inputs, about 120 s (task #1545).
if [ "${XO_GATE_SELFTEST:-0}" != 1 ]; then
  for s in "$@"; do
    case $s in selftest-*) echo "gate.sh: $s is a test step (XO_GATE_SELFTEST=1)"; exit 1 ;; esac
  done
fi
gate_nobuild=0
if [ "${XO_GATE_SELFTEST_NOBUILD:-0}" = 1 ]; then
  for s in "$@"; do
    case $s in selftest-*) ;; *) [ -n "$s" ] && { echo "gate.sh: XO_GATE_SELFTEST_NOBUILD=1 runs selftest steps only, not $s"; exit 2; } ;; esac
  done
  [ "${XO_GATE_SELFTEST:-0}" = 1 ] && [ "${XO_GATE_BASE:-}" = HEAD ] || { echo "gate.sh: XO_GATE_SELFTEST_NOBUILD=1 needs XO_GATE_SELFTEST=1 and XO_GATE_BASE=HEAD"; exit 2; }
  gate_nobuild=1
  echo "xobuild skipped (XO_GATE_SELFTEST_NOBUILD=1)"
fi
if [ "$gate_nobuild" = 0 ]; then
t0=$(date +%s)
rm -f bin/xo
# a build that prints nothing for XO_GATE_XOBUILD_IDLE_MIN minutes
# (default 10) is stopped and the gate exits 3, an infrastructure
# failure (lead, 2026-11-15: 18 offload gates in 2026-11 sat to the
# ceiling with no xobuild line, 15 of them while the hosts' seeds
# changed; every finished xobuild took 302 s or less)
go run ./scripts/xobuild >"$logs/xobuild.txt" 2>&1 &
gate_wait_progress $! "$logs/xobuild.txt" $((${XO_GATE_XOBUILD_IDLE_MIN:-10} * 60))
xbrc=$?
if [ "$xbrc" = 124 ]; then
  echo "XOBUILD-STALL: xobuild printed nothing for ${XO_GATE_XOBUILD_IDLE_MIN:-10} min after $(($(date +%s) - t0)) s and was stopped; an infrastructure failure, not the change (seed: ${XO_SEED:-none}; $logs/xobuild.txt ends:)"
  tail -5 "$logs/xobuild.txt" | cut -c1-300 | sed 's/^/  /'
  exit 3
fi
[ "$xbrc" = 0 ] || { gate_xobuild_fail "$logs/xobuild.txt"; exit 1; }
echo "xobuild $(($(date +%s) - t0)) s"
# darwin: xo's own race runtime in lib/xo/race, so the race tests link
# the runtime xo ships, not clang's dylib (scripts/lead/race-rt.sh
# --local; lead, 2026-11-14); a failed build stops the gate. Off the
# lead's Mac (no ~/xo-lead) it says so and the tests use clang's.
if [ "$(uname -s)" = Darwin ]; then
  if [ -d "${XO_LEAD_DIR:-$HOME/xo-lead}" ]; then
    bash scripts/lead/race-rt.sh --local "$PWD" || { echo "RACE-RT-FAIL: no xo darwin race runtime"; exit 1; }
  else
    echo "gate: no lead directory: darwin race tests link clang's ThreadSanitizer runtime"
  fi
fi
# the xo every step runs is the one this tree's sources key (owner,
# 2026-11-08): xobuild serves a cached build by key, so this confirms the
# cache entry, in a second or two
go run ./scripts/xoclicheck "$wt/bin/xo" || { echo "XOBUILD-STALE: $wt/bin/xo is not built from this tree's sources"; exit 1; }
fi # gate_nobuild
# XO_INLINE_STRICT=1: an inlined module that does not verify fails the
# step instead of building slower with a warning (decision 0342)
export XO_CLI=$wt/bin/xo XO_BACKEND_CACHE=off XO_INLINE_STRICT=1
# XO_GATE_GOLDEN_PASS_DIR and XO_GATE_GOLDEN_PASS_SKIP (offload-gate.sh
# passes only XO_GATE_ knobs): the goldens' pass keys (decision 0737 step 2,
# internal/xotool/goldenpass.go)
if [ -n "${XO_GATE_GOLDEN_PASS_DIR:-}" ]; then
  export XO_GOLDEN_PASS_DIR=$XO_GATE_GOLDEN_PASS_DIR
  [ "${XO_GATE_GOLDEN_PASS_SKIP:-}" = 1 ] && export XO_GOLDEN_PASS_SKIP=1
  # a cached pass names the run and commit that passed it (task #1836)
  export XO_GOLDEN_PASS_RUN=${XO_GATE_GOLDEN_PASS_RUN:-gate-$(hostname -s)-$(date -u +%Y%m%dT%H%M%SZ)}
  XO_GOLDEN_PASS_SHA=$(git -C "$wt" rev-parse --short=12 HEAD) && export XO_GOLDEN_PASS_SHA
fi
failed=0
# slowest JSON: the tests of a go test -json log by time, slowest first
# (lead, 2026-10-26: the full tier's 83 minutes needed per-subtest times)
slowest() {
  python3 - "$1" <<'PY'
import json, sys
rows = []
for line in open(sys.argv[1], errors="replace"):
    try:
        e = json.loads(line)
    except ValueError:
        continue
    if e.get("Test") and e.get("Action") in ("pass", "fail", "skip"):
        rows.append((e.get("Elapsed", 0), e["Action"], e["Test"]))
for el, act, t in sorted(rows, reverse=True)[:40]:
    print(f"{el:9.2f} {act:4} {t}")
PY
}
# gate_times NAME JSON (each parent's subtests too, as kind "subtests":
# the span from the first subtest's start to the last one's end, the wall
# time they took. Until #1520 it was the sum of their Elapsed, which
# counts every wait for a parallel slot: TestStdModules' 4 jobs read as
# 922 s of subtests in a 99 s package, and ranked stdmods the second
# gate cost at 6 times its wall time): each top-level test of a go test -json log that
# took a second or more, as "NAME<TAB>TEST<TAB>SECONDS<TAB>ACTION" lines
# in $logs/times.tsv, and the package's own wall time as TEST "-"
# (lead, 2026-11-14, owner's test-time plan: the daily check
# scripts/lead/gatetime.sh reads every gate's lines to find a step or
# a test that grew)
# A step named in XO_GATE_TIMES_SUBS (default chkcache; task #1541, to
# measure TestModuleCheckAuto's programs before selecting them) also gets
# each leaf subtest of a second or more as kind "sub": its running time,
# from its last start or continue to its end, so a parallel subtest's
# wait for a slot is not counted. gatetime.sh and the cost ranking read
# no "sub" rows.
gate_times() {
  GT_SUBS=" ${XO_GATE_TIMES_SUBS-chkcache} " python3 - "$1" "$2" >>"$logs/times.tsv" 2>/dev/null <<'PY'
import json, os, sys
from datetime import datetime
n, rows, pk, span = sys.argv[1], [], None, {}
subs = (" " + n + " ") in os.environ.get("GT_SUBS", "")
began, ran, parents = {}, {}, set()
# each top-level test's wall interval (task #1892): from its run, or its
# cont when it paused for a parallel slot (time spent paused is not its
# own), to its or a subtest's last end; START is seconds after the
# package's first event: rows "N TEST SECONDS wall START"
iv, cont, t0 = {}, {}, None
act, act0 = {}, {}
def at(e):
    try:
        return datetime.fromisoformat(e["Time"].replace("Z", "+00:00")).timestamp()
    except (KeyError, ValueError):
        return None
for line in open(sys.argv[2], errors="replace"):
    try:
        e = json.loads(line)
    except ValueError:
        continue
    t, a = e.get("Test"), e.get("Action")
    # each test's running time, less its pauses for a parallel slot: the
    # leaves' sum is a top-level test's work, which a part's other tests
    # do not stretch as they stretch its wall (task #1892)
    if t and a in ("run", "cont", "pause", "pass", "fail", "skip"):
        w = at(e)
        if w is not None:
            if "/" in t:
                parents.add(t.rsplit("/", 1)[0])
            if a in ("run", "cont"):
                act0[t] = w
            elif t in act0:
                act[t] = act.get(t, 0.0) + w - act0.pop(t)
    if t and a in ("run", "cont", "pass", "fail"):
        w = at(e)
        if w is not None:
            t0 = w if t0 is None else min(t0, w)
            top = t.split("/")[0]
            if a == "cont" and "/" not in t:
                cont.setdefault(t, w)
            else:
                lo, hi = iv.get(top, (w, w))
                iv[top] = (min(lo, w), max(hi, w))
    if subs and t and "/" in t:
        w = at(e)
        if a in ("run", "cont") and w is not None:
            began[t] = w
            parents.add(t.rsplit("/", 1)[0])
        elif a in ("pass", "fail") and w is not None and t in began:
            ran[t] = w - began[t]
    if t and "/" in t and a in ("run", "pass", "fail", "skip"):
        # a parent's Elapsed leaves out its parallel subtests' time: their
        # span (first run to last end) at each depth, the longest kept
        w = at(e)
        if w is not None:
            k = (t.split("/")[0], t.count("/"))
            lo, hi = span.get(k, (w, w))
            span[k] = (min(lo, w), max(hi, w))
        continue
    if a in ("pass", "fail", "skip"):
        if t and "/" not in t and e.get("Elapsed", 0) >= 1:
            rows.append(f"{n}\t{t}\t{e.get('Elapsed', 0):.1f}\t{a}")
        elif not t:
            pk = e.get("Elapsed")
most = {}
for (p, _), (lo, hi) in span.items():
    most[p] = max(most.get(p, 0), hi - lo)
for p, v in sorted(most.items()):
    if v >= 10:
        rows.append(f"{n}\t{p}\t{v:.1f}\tsubtests")
for t, v in sorted(ran.items()):
    if t not in parents and v >= 1:
        rows.append(f"{n}\t{t}\t{v:.1f}\tsub")
work = {}
for t, v in act.items():
    if t not in parents:
        work[t.split("/")[0]] = work.get(t.split("/")[0], 0.0) + v
for t, v in sorted(work.items()):
    if v >= 1:
        rows.append(f"{n}\t{t}\t{v:.1f}\twork")
for t, (lo, hi) in sorted(iv.items()):
    lo = max(lo, cont.get(t, lo))
    if hi - lo >= 1:
        rows.append(f"{n}\t{t}\t{hi - lo:.1f}\twall\t{lo - t0:.1f}")
if pk is not None:
    rows.append(f"{n}\t-\t{pk:.1f}\tpackage")
print("\n".join(rows))
PY
}
# pkg_budget PKG: go test's -timeout for PKG's run in a step, from the
# continuous tier's actuals with every test on, about 1.5 times the
# slowest finished run on the slowest host (2026-11-15: host 4 runs every
# step about 1.7 times as long as host 3, and with 3 steps at once the
# llvm step's golden run (57,000 subtest seconds) passed 120m twice while
# the same work took 4,257 s on host 3; #51). XO_GATE_TIMEOUT overrides
# it for every package.
pkg_budget() {
  [ -n "${XO_GATE_TIMEOUT:-}" ] && { echo "$XO_GATE_TIMEOUT"; return; }
  case $1 in
  ./internal/llvm) echo 200m ;;  # 4,257 s host 3, over 7,200 s host 4
  ./internal/arm64) echo 120m ;; # 2,778 s host 3, 4,821 s host 4
  ./cmd/xo) echo 90m ;;          # 1,868 s host 3, 3,301 s host 4
  *) echo 120m ;;                # as before (gen 1,395 s, stdtest 1,140 s on host 4)
  esac
}
# arm64_rest_shard K/N OWN: shard K of N of internal/arm64's top-level
# tests that OWN (an alternation) does not name, as an alternation (task
# #1845). The tests are dealt by weight, the slowest first, each to the
# shard with the least time so far (ties: the lower shard), from
# scripts/gatelib/arm64-test-times.txt (SECONDS NAME, from a full.yml
# run's GATE-TIME lines: scripts/lead/arm64-times-refresh.sh RUN_ID); a
# test it lacks weighs ARM64_REST_DEFAULT (60) seconds, and repotest
# TestArm64TimesCovered fails until its row is added. Round robin in
# `go test -list` order put the cache and sepcomp tests together: rest-1/3
# took 85.8 min of full.yml run 48364104857 against 33.9 for rest-3/3.
# rc 1 with why for a malformed K/N or a list that fails. ARM64_REST_LIST
# (a file of test names) and ARM64_REST_TIMES (the times file) stand in
# for the list and the table in scripts/lead/gate_arm64_rest_test.sh.
# ARM64_SPREAD (an alternation, default TestFrontCacheAcrossPrograms; task
# #2070): tests that split their own programs (XO_FCACHE_SHARD=K/N, set
# by the rest-K/N step below) run in every shard, after the dealt ones, and
# are not dealt: that test alone spanned 46 of rest part 3's 57 test
# minutes in full.yml run 48966459043.
arm64_rest_shard() {
  local k=${1%/*} n=${1#*/} list
  case "$1" in */*) ;; *) echo "XO_GATE_ARM64_PART=rest-$1: want rest-K/N"; return 1 ;; esac
  case "$k/$n" in
    [1-9]*/[1-9]*) case "$k$n" in *[!0-9]*) echo "XO_GATE_ARM64_PART=rest-$1: want rest-K/N"; return 1 ;; esac ;;
    *) echo "XO_GATE_ARM64_PART=rest-$1: want rest-K/N"; return 1 ;;
  esac
  [ "$k" -le "$n" ] || { echo "XO_GATE_ARM64_PART=rest-$1: K is past N"; return 1; }
  if [ -n "${ARM64_REST_LIST:-}" ]; then list=$(cat "$ARM64_REST_LIST")
  elif ! list=$(go test -list '^Test' ./internal/arm64 2>&1); then echo "go test -list: $(echo "$list" | tail -3)"; return 1; fi
  echo "$list" | grep -E '^Test[A-Za-z0-9_]*$' | grep -vxE "($2)" |
    awk -v k="$k" -v n="$n" -v tf="${ARM64_REST_TIMES:-scripts/gatelib/arm64-test-times.txt}" -v dw="${ARM64_REST_DEFAULT:-60}" -v sp="^(${ARM64_SPREAD-TestFrontCacheAcrossPrograms})\$" '
    BEGIN { while ((getline l < tf) > 0) { if (l ~ /^#/ || l !~ /[^ \t]/) continue; split(l, f, /[ \t]+/); w[f[2]] = f[1] + 0 } }
    sp != "^()$" && $0 ~ sp { spread = spread "|" $0; next }
    { m++; name[m] = $0; wt[m] = ($0 in w) ? w[$0] : dw + 0 }
    END {
      for (i = 1; i <= m; i++) idx[i] = i
      for (i = 2; i <= m; i++) {
        j = i
        while (j > 1 && (wt[idx[j-1]] < wt[idx[j]] || (wt[idx[j-1]] == wt[idx[j]] && name[idx[j-1]] > name[idx[j]]))) { t = idx[j]; idx[j] = idx[j-1]; idx[j-1] = t; j-- }
      }
      for (b = 1; b <= n; b++) load[b] = 0
      for (i = 1; i <= m; i++) { best = 1; for (b = 2; b <= n; b++) if (load[b] < load[best]) best = b; load[best] += wt[idx[i]]; bin[idx[i]] = best }
      out = ""
      for (i = 1; i <= m; i++) if (bin[i] == k) out = out (out == "" ? "" : "|") name[i]
      if (spread != "") out = (out == "") ? substr(spread, 2) : out spread
      print out
    }'
}

# test_list NAME [NAMED]: which top-level tests of $logs/NAME.json ran,
# passed, failed and skipped (task #2132, lead 2026-12-13: a passing
# arm64 step with XO_GATE_ARM64_OWN naming four tests showed one, and
# nothing said where the other three went). The whole list goes to
# $logs/NAME.tests.txt; the step's output gets the counts, each skipped
# test with its t.Skip reason (at most 20), and each test of NAMED (an
# alternation) that never started, so was selected out by -run or -skip.
test_list() {
  python3 scripts/gatelib/test_list.py "$logs/$1.json" "${2:-}" "$logs/$1.tests.txt" "$1"
}
# arm64_own OWN SKIP: the arm64 step's own part (XO_GATE_ARM64_PART=own),
# the tests of the alternation OWN. Tests a caller names
# (XO_GATE_ARM64_OWN) run as named (task #2132, 2026-12-13: four named
# tests, one ran): no area skip SKIP (an empty diff skips every scoped
# test), and XO_TEST_SEPCOMP=1 over the offload host's XO_TEST_SEPCOMP=0
# (offload-gate-remote.sh), which skips the separate compile tests. The
# release tier's default own (TestModuleCheckAuto) keeps SKIP.
# scripts/lead/gate_arm64_own_test.sh
arm64_own() {
  if [ -n "${XO_GATE_ARM64_OWN:-}" ]; then
    echo "arm64 own: $1, as named: no area skip${2:+ (it would skip $2)}, XO_TEST_SEPCOMP=1"
    XO_TEST_SEPCOMP=1 FULL_NAMED=$1 full arm64 ./internal/arm64 -run "^($1)\$"
  else
    FULL_NAMED=$1 full arm64 ./internal/arm64 -run "^($1)\$" ${2:+-skip "$2"}
  fi
}
# sepcomp_tests [OS]: scripts/gatelib/sepcomp-tests.txt's tests for OS
# (default this machine's: darwin adds the darwin-only ones) as a go test
# alternation (task #2134)
sepcomp_tests() {
  local os=${1:-$(uname -s | tr 'A-Z' 'a-z')}
  awk -F'\t' -v os="$os" '!/^#/ && NF == 3 && ($2 == "any" || $2 == os) { print $1 }' scripts/gatelib/sepcomp-tests.txt | paste -sd'|' -
}
full() { # NAME PKG [go test args]: one package's full tests
  n=$1; p=$2; shift 2
  # -json keeps every test's time ($logs/NAME.json, the 40 slowest in
  # NAME.slow.txt); NAME.txt is its output as go test -v prints it
  go test -json -count=1 -timeout "$(pkg_budget "$p")" "$p" "$@" >"$logs/$n.json" 2>"$logs/$n.err"
  rc=$?
  python3 -c 'import json,sys
for l in open(sys.argv[1], errors="replace"):
    try: e = json.loads(l)
    except ValueError: sys.stdout.write(l); continue
    sys.stdout.write(e.get("Output", ""))' "$logs/$n.json" >"$logs/$n.txt"
  cat "$logs/$n.err" >>"$logs/$n.txt"
  slowest "$logs/$n.json" >"$logs/$n.slow.txt"
  gate_times "$n" "$logs/$n.json"
  # which tests ran and which skipped, and why (FULL_NAMED: the tests the
  # caller named, each one that never started said; task #2132)
  test_list "$n" "${FULL_NAMED:-}"
  # XO_GOLDEN_PASS_DIR (decision 0737 step 2, the continuous tier): the
  # goldens' keys of this run go into the directory's pass.json, a failed
  # golden's key out; with XO_GOLDEN_PASS_SKIP=1 a golden whose binary is
  # identical to its last passing run's was skipped (internal/xotool
  # goldenpass.go). A merge that fails leaves pass.json as it was (the
  # next run skips less, never more), so it warns and fails nothing.
  if [ -n "${XO_GOLDEN_PASS_DIR:-}" ]; then
    go run ./scripts/goldenpass "$XO_GOLDEN_PASS_DIR" >"$logs/$n.pass.txt" 2>&1 || echo "$n: golden pass merge failed (warning): $(tail -1 "$logs/$n.pass.txt")"
    echo "$n: $(tail -1 "$logs/$n.pass.txt")"
  fi
  if [ "$rc" = 0 ]; then
    echo "$n: $(tail -1 "$logs/$n.txt")"
  else
    failed=1
    echo "$n: FAIL ($logs/$n.txt)"
    grep -E '^(    )?--- FAIL' "$logs/$n.txt" | head -10
  fi
}
# gate_skip PKG: the -skip pattern for PKG's tests that scripts/gate-areas.txt
# scopes to areas the change does not touch (owner's test-time plan, lead,
# 2026-11-14: the llvm step's TLS, crypto and runtime tests and the arm64
# step's cache tests ran in every gate whatever it changed); empty for the
# full tier (XO_GATE_LLVM=all or XO_GATE_TESTS=all) and when nothing is
# scoped out. Writes a line for the log to $logs/PKG-areas.txt (PKG's
# slashes as dashes).
gate_skip() {
  local pkg=$1 note
  note="$logs/$(echo "$pkg" | tr / -)-areas.txt"
  rm -f "$note"
  [ "${XO_GATE_LLVM:-}" = all ] || [ "${XO_GATE_TESTS:-}" = all ] && return 0
  [ -f scripts/gate-areas.txt ] || return 0
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | sort -u |
    python3 scripts/gate-areas.py "$pkg" scripts/gate-areas.txt "$note"
}
# native_only: every changed file is one the LLVM backend never reads
# (compiler/arm64, which holds the amd64 emitter too, compiler/macho,
# internal/arm64's tests, documentation, bench results), so internal/llvm
# cannot see the change except through the xo it builds with: the arm64
# backend compiles compiler/llvm into that xo, and -short's LLVM goldens
# (shortGoldens) still run it. A change to compiler/ssa, the front end, compiler/xo,
# std or the runtime runs the step.
native_only() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  files=$(git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-)
  [ -n "$files" ] || return 1
  ! echo "$files" | grep -v -E '^(compiler/arm64/|compiler/macho/|internal/arm64/|knowledgebase/|bench/results/)|\.md$' | grep -q .
}
# std_change: the branch changes a std module's source (std/MOD.xo,
# std/native/MOD.xo, std/native/llrt/X.xo or a _test.xo of them), so the
# corpora step's Test*Diff differentials run (decision 0746 stage 1, task
# #732: they were keyed on std/rt twins, the Go backend's half of std).
std_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^std/(native/(llrt/)?)?[a-z0-9_]+\.xo$'
}
# std_mods: the std modules with tests (std/**/M_test.xo, the modules of
# internal/stdtest TestStdModules) that use a changed std file's module,
# directly or through other std modules (the reverse `use` closure), as
# a go test -run pattern on arm64; empty when none.
# Lead, 2026-11-11: 7501b8eb5 added Url.user and password and its gate
# ran only url's own checks; native/http's Go table (which shows Url's
# debug text) failed in the hourly run. A module and its native half are
# one unit (std/http.xo, std/native/http.xo); std/native/llrt/X is its own.
std_mods() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | python3 -c '
import os, re, sys
def unit(rel):
    rel = re.sub(r"(_test|_c)?\.xo$", "", rel)
    if rel.startswith("std/"):
        rel = rel[4:]
    if rel.startswith("native/") and not rel.startswith("native/llrt/"):
        rel = rel[7:]
    return rel.split("/")[0] if not rel.startswith("native/llrt/") else "/".join(rel.split("/")[:3])
uses, tests = {}, {}
for d, ds, fs in os.walk("std"):
    ds[:] = [x for x in ds if x not in ("rt", "testdata", "changes") and not x.startswith(".")]
    for f in fs:
        if not f.endswith(".xo"):
            continue
        p = os.path.join(d, f)
        u = unit(p)
        if f.endswith("_test.xo"):
            tests.setdefault(u, set()).add(p[4:-8])
        for l in open(p, errors="replace"):
            m = re.match(r"use (\S+)", l)
            if m and (m.group(1).startswith("std/") or m.group(1).startswith("native/")):
                uses.setdefault(u, set()).add(unit(m.group(1) + ".xo"))
changed = {unit(l.strip()) for l in sys.stdin if re.match(r"std/(?!rt/|changes/).*\.xo$", l.strip())}
hit, grew = set(changed), True
while grew:
    grew = False
    for u, deps in uses.items():
        if u not in hit and deps & hit:
            hit.add(u); grew = True
mods = sorted(m for u in hit for m in tests.get(u, ()))
# go test -run splits its pattern at each slash, a level per subtest
# name element: NAME, native/NAME and native/llrt/NAME as levels (a
# shorter name matches the levels it has)
one = sorted(m for m in mods if "/" not in m)
nat = sorted({m.split("/")[1] for m in mods if m.count("/") == 1})
llrt = sorted({m.split("/")[2] for m in mods if m.count("/") == 2})
if mods:
    lv = ["^TestStdModules$", "^arm64$", "^(" + "|".join(one + (["native"] if nat or llrt else [])) + ")$"]
    if nat or llrt:
        lv.append("^(" + "|".join(nat + (["llrt"] if llrt else [])) + ")$")
    if llrt:
        lv.append("^(" + "|".join(llrt) + ")$")
    print("/".join(lv))
'
}
# check_change: the branch changes the checker or the SSA builder, whose
# whole-program passes the module check cache's skipped modules must
# replay (gotchas/module-check-cache-skips-whole-program-passes.md), or
# the build driver (compiler/xo), whose output the tests compare byte for
# byte between a warm and a cold build (lead, 2026-10-24: 1ca32d5cc's
# random work-dir names reached the linked binary's N_OSO paths, its gate
# skipped this step, and main was red 11:50 to 14:15).
check_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^compiler/(check|ssa|xo)/'
}
# chkcache_slow_files FILES: true when the changed FILES (one a line) are
# ones the chkcache step's slow goldens (native_sqlite, and since task
# #1541 native_sqlite_file and native_sqlite_math: about 137 s of cc on
# sqlite3.c in each build) stand for, so the step runs them
# (XO_CHKCACHE_SLOW=1); else they wait for the 12 h tier's
# XO_SELFHOST_TIER=full (lead, 2026-11-24, task #854): std/sqlite, the
# compiler code that builds or links C (use c, cc flags) and the module
# check cache. scripts/lead/gate_chkcache_slow_test.sh holds the cases.
chkcache_slow_files() {
  echo "$1" | grep -q -E '^std/(sqlite\.xo|sqlite_test\.xo|native/sqlite)|^compiler/xo/(cffi|clang|link|ld|cache|opts|tools|bcache|main)\.xo$|^compiler/check/(cimport|modcache|load|derive)\.xo$|^compiler/ssa/build\.xo$'
}
# chkcache_slow: 1 when the branch's files make chkcache run its slow
# goldens, else empty
chkcache_slow() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  chkcache_slow_files "$({ git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; })" && echo 1
}
chkcache_ran=0
# the cross step (internal/arm64 TestAmd64CrossBuilds) runs when the
# branch changes the native backend (compiler/arm64 holds the amd64
# emitter and the shared MIR passes; lead, 2026-10-23: daed94d4d, a mir.xo
# change, passed its arm64 gate and broke every amd64 build of three
# goldens on main for an hour) or std/native/llrt (the runtime xo's native
# code generator compiles with each program; lead, 2026-11-08: a762dc2e3's
# num.append_json_float32 left main red on amd64 for 2 hours):
# gatelib.sh gate_required_steps decides, as for pushq.sh. XO_GATE_CROSS=0
# skips it unless named.
named=""
# scale_change: the branch changes the match lowering (compiler/arm64
# jumptab.xo), so internal/arm64's TestSwitch65535Arms (about 100 s) runs
# after the steps named (lead, 2026-10-24: 9479f31cd's compare tree made
# that match quadratic, past XO_MAX_MEM, and only the 8 hourly full tier
# saw it). XO_GATE_SCALE=0 skips it.
scale_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^compiler/arm64/jumptab\.xo$'
}
# stdstore_change: the branch changes a std module's source, which std's
# store build (every std module at once, decision 0388) compiles, so
# internal/arm64's TestStdStoreBuilds (about 30 s) runs after the steps
# named (lead, 2026-11-06: f0b4e8523 added std/sqlite, the first std
# module with `use c`; the store build went down the cc link path, every
# build fell back to whole program, and main was red 11:23 to 14:22
# (gotchas/std-store-build-use-c-module.md)). XO_GATE_STDSTORE=0 skips it.
stdstore_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^std/([a-z0-9_]+\.xo|native/[a-z0-9_]+\.xo|native/[a-z0-9_]+/)'
}
# help_change: the branch changes xo's help text (compiler/cli/cmdhelp) or
# its goldens (cmd/xo/testdata/clihelp, cmd/xo/clihelp_test.go), so cmd/xo's
# TestCLIHelp (about 2 s) runs after the steps named (lead, 2026-11-14:
# 3c7227589 added --check to xo build, run and test's help but not the
# goldens, its gate ran no cmd/xo test, and main's -short check failed at
# 9dea0a645 until a4b46f321). XO_GATE_HELP=0 skips it.
help_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^(compiler/cli/cmdhelp/|cmd/xo/testdata/clihelp/|cmd/xo/clihelp_test\.go$)'
}
# race_change: the branch changes llrt's task, scheduler or TSan runtime
# (tasks.xo, sched.xo, racesym.xo, cabi_race*.xo), so on darwin, where the
# race tables run, internal/llvm's TestRaceSyncTable(Arm64) runs after the
# steps named (lead, 2026-10-31: 7b526e8ac's TSan edge hid the table's
# mutex race; it was verified on linux/arm64 only, where the tables skip,
# and main stayed red two hours). XO_GATE_RACE=0 skips it.
race_change() {
  [ "$(uname -s)" = Darwin ] || return 1
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^std/native/llrt/(tasks|sched|racesym|cabi_race[a-z]*)\.xo$'
}
# cache_change: the branch changes the build driver's cache files
# (compiler/xo bcache.xo, parallel.xo, packseg.xo, cache.xo), so
# internal/arm64's cache tests (Cache|BinCache: the backend and front
# caches, the binary cache, TestMachoBinCache) run after the steps named
# (lead, 2026-10-30: 50f08a853's spill files in the build directory were
# hashed into the binary cache key, its gate ran none of these, and main
# was red 01:04 to 02:30). XO_GATE_CACHE=0 skips it.
cache_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -q -E '^compiler/xo/(bcache|parallel|packseg|cache)\.xo$'
}
# warmseq_change: the branch changes the compiler (compiler/, but not
# compiler/macho, compiler/wasm or a _test.xo file), so internal/arm64's
# TestWarmBuildSequence (its gate subset, about 50 s) runs after the steps
# named: std goldens built through caches other programs filled, with the
# default cache settings, each the same file as its cold build (0.51.0
# respin, 2026-11-13: building one std/log program after another failed
# with XO1201, and no gate built two programs through one default cache).
# XO_GATE_WARMSEQ=0 skips it; the 2-hourly main check runs its modules
# set (XO_WARMSEQ=modules, about 3 minutes).
warmseq_change() {
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | drop_unreached | grep -v -E '^compiler/(macho|wasm)/|_test\.xo$' | grep -q -E '^compiler/'
}
warmseq_ran=0
# llvm_goldens: the golden programs the llvm step runs (owner,
# 2026-10-22: the whole package cost 46 to 56 minutes a gate), "all" or
# XO_LLVM_GOLDENS's list (internal/llvm golden_select_test.go): those
# whose LLVM IR differs between this xo and the merge base's
# (TestGoldenIRManifest: every golden's IR, no clang, hashed) or whose
# directory the branch changes; "none" when no golden did (the package's
# other tests still run; TestGoldenTasks and TestGoldenASan build with
# runtimes of their own and run every golden). Every golden for
# XO_GATE_LLVM=all, for a change to what builds or runs them past the IR
# (internal/llvm's tests, internal/xotool, compiler/xo: clang's flags, the
# link, the split; compiler/llvm debug.xo: TestDebugInfoSameOutputLLVM's
# --debug-info IR), and
# when a manifest cannot be made. The merge base's manifest is made once
# (its xo built in a worktree of its own) and kept in
# $XO_LLVM_IR_CACHE (default <user cache>/xo/llvm-ir) by commit and
# manifest code. Writes
# a line for the log to $logs/llvm-select.txt.
# ir_jobs: how many goldens' IR the selection builds at once: every CPU,
# as the available memory allows (llvm_goldens); ir_jobs_why says why
ir_avail_mb() {
  if [ -r /proc/meminfo ]; then
    awk '/^MemAvailable:/ {print int($2 / 1024)}' /proc/meminfo
  else
    # darwin: free, inactive and purgeable pages
    vm_stat | awk -v ps="$(pagesize 2>/dev/null || echo 16384)" '/Pages (free|inactive|purgeable)/ {gsub(/\./, "", $NF); n += $NF} END {print int(n * ps / 1048576)}'
  fi
}
ir_jobs() {
  local ncpu avail bymem
  ncpu=$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 4)
  avail=$(ir_avail_mb); avail=${avail:-0}
  bymem=$(((avail - ${XO_GATE_IR_RESERVE_MB:-8192}) / ${XO_GATE_IR_MB:-1600}))
  [ "$bymem" -lt "$ncpu" ] && ncpu=$bymem
  [ "$ncpu" -lt 2 ] && ncpu=2
  echo "$ncpu"
}
ir_jobs_why() {
  echo "$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 4) CPUs, $(ir_avail_mb) MB available, ${XO_GATE_IR_RESERVE_MB:-8192} MB kept for the other steps, ${XO_GATE_IR_MB:-1600} MB a build"
}
# ir_mem_watch FILE: the summed resident size (MB) of the xo processes,
# every 2 s, until stopped (the selection's own memory, for sizing ir_jobs)
ir_mem_watch() {
  while :; do
    ps -A -o rss= -o comm= 2>/dev/null | awk '$2 ~ /(^|\/)xo$/ {n += $1} END {print int(n / 1024)}' >>"$1"
    sleep 2
  done
}
# ir_cache_setup: $cache, the IR manifests' cache directory, and $mcode,
# the manifest code's key (its normalization in golden_select_test.go)
ir_cache_setup() {
  if [ "$(uname)" = Darwin ]; then ucache=$HOME/Library/Caches; else ucache=${XDG_CACHE_HOME:-$HOME/.cache}; fi
  cache=${XO_LLVM_IR_CACHE:-$ucache/xo/llvm-ir}
  mkdir -p "$cache"
  mcode=$(git hash-object internal/llvm/golden_select_test.go | cut -c1-12)
}
# ir_manifest_for COMMIT: sets $irm to COMMIT's manifest: the cache's, else
# the one the lead's irman.sh shared into $XO_LLVM_IR_SHARED (an offload
# host's /work/in: main's manifest made once on one host for every
# host's gates, lead 2026-11-15), named by the host's OS and
# architecture since the IR is the target's; the cache's path when
# neither exists
ir_manifest_for() {
  irm="$cache/$1-$mcode.txt"
  [ -s "$irm" ] && return
  local sh="${XO_LLVM_IR_SHARED:-}/llvm-ir-$(uname -s | tr A-Z a-z)-$(uname -m)-$1-$mcode.txt"
  [ -n "${XO_LLVM_IR_SHARED:-}" ] && [ -s "$sh" ] && irm=$sh
}
# ir_share COMMIT MANIFEST: shares the base manifest a gate built (and its
# deps file) into $XO_LLVM_IR_SHARED under irman's name, so a second gate
# on the same base, on this host, reuses it (decision #87, task #275:
# irman made 6 of 31 manifests on 2026-11-17, and compiler-change gates
# built the base's whole manifest, 1,330 to 1,569 s to select). Deps
# first, then the manifest, each by a rename (a reader never sees half a
# file); a .gate file beside it marks it a gate's (the log says which
# served a base). An existing one is kept; offload-prune removes entries
# idle 6 hours.
ir_share() {
  [ -n "${XO_LLVM_IR_SHARED:-}" ] && [ -d "$XO_LLVM_IR_SHARED" ] && [ -w "$XO_LLVM_IR_SHARED" ] && [ -s "$2" ] || return 0
  local sh="$XO_LLVM_IR_SHARED/llvm-ir-$(uname -s | tr A-Z a-z)-$(uname -m)-$1-$mcode.txt"
  [ -s "$sh" ] && return 0
  if [ -s "${2%.txt}.deps" ]; then
    cp "${2%.txt}.deps" "${sh%.txt}.deps.tmp$$" && mv -f "${sh%.txt}.deps.tmp$$" "${sh%.txt}.deps" || { rm -f "${sh%.txt}.deps.tmp$$"; return 0; }
  fi
  : >"${sh%.txt}.gate"
  cp "$2" "$sh.tmp$$" && mv -f "$sh.tmp$$" "$sh" || rm -f "$sh.tmp$$"
  return 0
}
# ir_source MANIFEST: who made a manifest ir_manifest_for found, for the log
ir_source() {
  case $1 in
  "${XO_LLVM_IR_SHARED:-/nonexistent}"/*) if [ -e "${1%.txt}.gate" ]; then echo " (shared by a gate)"; else echo " (shared by irman.sh)"; fi ;;
  esac
}
# ir_head_manifest OUT JOBS [DEPS]: the IR manifest of this tree's goldens,
# built by its bin/xo with JOBS at once, into OUT (and each golden's std
# files into DEPS, for ir_scope); logs the time and the xo processes'
# resident peak. XO_LLVM_IR_ONLY=a,b builds only those goldens.
ir_head_manifest() {
  local irw t_ir rc
  echo "llvm IR manifest: -parallel $2 ($(ir_jobs_why))" >&2
  ir_mem_watch "$logs/llvm-ir-mem.txt" &
  irw=$!
  t_ir=$(date +%s)
  # niced (XO_GATE_IR_NICE, default 10): the tests that run beside it
  # keep the CPU first (lead, 2026-11-15: TestOneThreadSpawnJoin's steal
  # bound failed at steal=48 while twelve IR builds ran beside llvmpre)
  XO_LLVM_IR_MANIFEST=$1 XO_LLVM_IR_DEPS=${3:-} nice -n "${XO_GATE_IR_NICE:-10}" go test -count=1 -timeout 60m -parallel "$2" -run '^TestGoldenIRManifest$' ./internal/llvm >"$logs/llvm-ir-head.txt" 2>&1
  rc=$?
  kill "$irw" 2>/dev/null; wait "$irw" 2>/dev/null
  [ "$rc" = 0 ] && echo "llvm IR manifest: $(($(date +%s) - t_ir)) s, xo processes' resident peak $(sort -n "$logs/llvm-ir-mem.txt" 2>/dev/null | tail -1) MB" >&2
  return $rc
}
# ir_free_gb DIR: the GB free on DIR's file system (df -Pk), "" when
# unknown
ir_free_gb() {
  df -Pk "$1" 2>/dev/null | awk 'NR==2 {print int($4 / 1048576)}'
}
# ir_inputs_changed A B: whether the commits A..B change what a golden's
# LLVM IR is made from: the compiler (but its wasm and Mach-O linker
# parts) or std's sources (not tests, docs, the Go runtime std/rt), or the
# manifest's own code (its key: a manifest made before is not found, so
# irman.sh makes one)
ir_inputs_changed() {
  git diff --name-only "$1" "$2" -- compiler std internal/llvm/golden_select_test.go | drop_unreached |
    grep -v -E '^compiler/(wasm|macho)/|_test\.xo$|\.md$|^std/(rt|changes|evidence)/' |
    grep -q -E '^compiler/|^std/.*\.xo$|^internal/llvm/golden_select_test\.go$'
}
# golden_inputs DIR: `$XO_CLI build --list-inputs` of every llvm golden
# into DIR/NAME.txt, at most ir_jobs at once; fails when this xo has no
# --list-inputs or any golden's list fails (then the scope falls back)
golden_inputs() {
  local d=$1
  rm -rf "${d:?}"; mkdir -p "$d"
  "$XO_CLI" build --list-inputs "internal/llvm/testdata/golden/$(ls internal/llvm/testdata/golden | head -1)" >/dev/null 2>&1 || return 1
  ls internal/llvm/testdata/golden | GI_DIR=$d xargs -P "$(ir_jobs)" -n 1 sh -c \
    '[ -d "internal/llvm/testdata/golden/$1" ] || exit 0; "$XO_CLI" build --list-inputs "internal/llvm/testdata/golden/$1" >"$GI_DIR/$1.txt" 2>/dev/null || { rm -f "$GI_DIR/$1.txt"; exit 1; }' _
}
# llvm_shard_goldens K N: the goldens of shard K (1..N), by CRC-32 of the
# golden's name mod N, a stable split that a new golden does not reshuffle
llvm_shard_goldens() { gate_llvm_shard_goldens "$1" "$2"; }
# drop_unreached: stdin's paths (one a line) less _test.xo files and the
# compiler files no golden's build or run reaches
# (scripts/golden-unreached.txt, or XO_GATE_UNREACHED; task #1195: a one
# line edit of compiler/xo/wasmskip.xo ran every llvm golden and test)
drop_unreached() {
  local u=${XO_GATE_UNREACHED:-scripts/golden-unreached.txt}
  if [ -f "$u" ]; then
    grep -v -E '_test\.xo$' | grep -v -x -F -f <(sed -e 's/[[:space:]]*#.*//' -e '/^$/d' "$u")
  else
    grep -v -E '_test\.xo$'
  fi
}
# llvm_touch_all FILES: true when the changed FILES (one a line) make the
# llvm step run every golden: internal/llvm's tests, internal/xotool,
# compiler/xo (but drop_unreached's files) or the LLVM debug information. XO_GATE_BIN_SELECT=force
# answers false, as bin_select's own check does, so a measure branch that
# adds internal/llvm's selection test still measures the selection
# (decision 0657 stage 2; bsE1 on 2026-11-17 ran every golden without it).
# scripts/lead/gate_llvm_touch_test.sh holds the cases.
llvm_touch_all() {
  [ "${XO_GATE_BIN_SELECT:-0}" != force ] && printf '%s\n' "$1" | drop_unreached | grep -q -E '^(internal/llvm/[^/]+$|internal/xotool/|compiler/xo/|compiler/llvm/debug\.xo)'
}

# golden_trace_select DIR FILES: the goldens a change can reach by the
# golden trace in DIR (decision 0737 step 3, task #678): comma separated
# names, "none", or "all". DIR/T is the traced main commit; DIR/OS-ARCH-
# BACKEND/index.json (scripts/goldsel/goldidx.py) one trace for each of
# the llvm and arm64 backends on this host's OS and architecture (a
# function only one OS's path reaches, its linker, is untraced on the
# other). All when: a trace is missing, T is not an ancestor of HEAD, the
# tree has uncommitted changes under compiler/ or std/, the walk leaves a
# change unresolved (scripts/goldsel/goldsel.py), or the files outside
# compiler/ that T..HEAD and the branch change reach all goldens by xo
# build --list-inputs (golden-std-deps.py), or more than
# XO_GATE_IR_SCOPE_MAX. The refs walk runs in its own detached worktree.
golden_trace_select() {
  local dir=$1 t os tr wt out sel rest gi scope b
  t=$(cat "$dir/T" 2>/dev/null) && [ -n "$t" ] || { echo "golden trace: no $dir/T" >&2; echo all; return; }
  git merge-base --is-ancestor "$t" HEAD 2>/dev/null || { echo "golden trace: $t is not an ancestor of HEAD" >&2; echo all; return; }
  [ -z "$(git status --porcelain -- compiler std)" ] || { echo "golden trace: uncommitted changes under compiler/ or std/" >&2; echo all; return; }
  os=$(uname -s | tr A-Z a-z)-$(uname -m)
  out=$(mktemp -d "$gt/xo-gate-trace.XXXXXX")
  wt=$out/tree
  git worktree add -q --detach "$wt" HEAD >&2 || { rm -rf "${out:?}"; echo all; return; }
  sel=""
  for b in llvm arm64; do
    tr=$dir/$os-$b
    if [ ! -s "$tr/index.json" ]; then echo "golden trace: no $tr/index.json" >&2; sel=all; break; fi
    GOLDSEL_NAMES=$out/$b.txt python3 -I scripts/goldsel/goldsel.py "$PWD" "$wt" "$XO_CLI" "$t" HEAD "$tr" >&2 || { sel=all; break; }
    grep -qx all "$out/$b.txt" 2>/dev/null && { sel=all; break; }
    [ -s "$out/$b.txt" ] || { sel=all; break; }
  done
  git worktree remove --force "$wt" >/dev/null 2>&1
  if [ "$sel" != all ]; then
    # files outside compiler/ (std, the runtime): the --list-inputs scope
    rest=$( { git diff --name-only "$t" HEAD; echo "$2"; } | grep -v '^compiler/' | sort -u | grep .)
    # no golden's IR made from them (docs, tests, scripts): no scope build
    [ -n "$rest" ] && [ "$(echo "$rest" | python3 scripts/golden-std-deps.py "$PWD" - 2>/dev/null)" = none ] && rest=""
    if [ -n "$rest" ]; then
      gi=$out/inputs
      if golden_inputs "$gi"; then
        scope=$(echo "$rest" | python3 scripts/golden-std-deps.py "$PWD" "inputs:$gi") || scope=all
      else scope=all; fi
      echo "golden trace: files outside compiler/ reach: $(case $scope in all|none) echo "$scope" ;; *) echo "$scope" | tr ',' '\n' | grep -c . ;; esac) (xo build --list-inputs)" >&2
      if [ "$scope" = all ] || [ "$(echo "$scope" | tr ',' '\n' | grep -c .)" -gt "${XO_GATE_IR_SCOPE_MAX:-300}" ]; then sel=all
      elif [ "$scope" != none ]; then echo "$scope" | tr ',' '\n' >"$out/std.txt"; fi
    fi
  fi
  if [ "$sel" != all ]; then
    sel=$(cat "$out"/*.txt | grep -vx none | sort -u | paste -sd, -)
    [ -n "$sel" ] || sel=none
  fi
  rm -rf "${out:?}"
  echo "$sel"
}

# devllvm_select: the devllvm step's -run subtest pattern for
# TestDevGoldensLLVM ("" every program, "none" no program), with why in
# $logs/devllvm-select.txt; rc 1 for a shard that does not fit the file
# (task #1170: the full step's 1,037 programs took about 170 minutes cold
# on host 4, past its lease). In order: XO_GATE_DEVLLVM_RUN; shard K of
# XO_GATE_DEVLLVM_SHARD=K/N (line K of
# internal/devgoldens/testdata/devllvm-shards.txt, N its lines); with
# XO_GATE_GOLDEN_TRACE (not XO_GATE_LLVM=all), the programs
# golden_trace_select names plus those whose own directory changed, or
# every program when the change touches what the llvm step's selection
# cannot see (llvm_touch_all) or xo dev and its driver. Else every program.
# scripts/lead/gate_devllvm_select_test.sh holds the cases.
# devllvm_sep_on DIR: a push's gate (XO_GATE_GOLDEN_TRACE, not a shard or
# XO_GATE_LLVM=all) builds the LLVM goldens against std's LLVM objects
# (decision 0738's opt in, task #1207; on host 2 with XO_DEV_FORCE=1, all
# 1,040 programs: 1,997 s cold and 1,685 s warm against 1,987 s for the
# whole program, n=1, notes l1207-ab-report.md run 3; earlier figures
# replayed the pass cache, gotchas/dev-goldens-timing-needs-force.md);
# the tier's shards keep the whole program, what a release builds.
# XO_GATE_DEVLLVM_SEPCOMP=1 or 0 overrides, and a caller's XO_SEPCOMP_LLVM
# other than 1 keeps the whole program. The objects live in the backend
# cache, which the gate turns off (XO_BACKEND_CACHE=off made every build
# whole and the first #1207 gate took 2,092 s), so the step gets the cache
# on in DIR, new and empty: a cold run. rc 0 when it exported XO_SEPCOMP_LLVM=1,
# XO_BACKEND_CACHE=on and XO_BACKEND_CACHE_DIR=DIR; devllvm_sep_off puts
# the three back. scripts/lead/gate_devllvm_select_test.sh holds the cases.
devllvm_sep_on() {
  local s=${XO_GATE_DEVLLVM_SEPCOMP:-}
  if [ -z "$s" ]; then
    s=0
    if [ -n "${XO_GATE_GOLDEN_TRACE:-}" ] && [ -z "${XO_GATE_DEVLLVM_SHARD:-}" ] && [ "${XO_GATE_LLVM:-}" != all ]; then s=1; fi
  fi
  [ "$s" = 1 ] || return 1
  case "${XO_SEPCOMP_LLVM:-1}" in 1) ;; *) return 1 ;; esac
  dsv_sep=${XO_SEPCOMP_LLVM-}; dsv_sep_set=${XO_SEPCOMP_LLVM+1}
  dsv_bc=${XO_BACKEND_CACHE-}; dsv_bc_set=${XO_BACKEND_CACHE+1}
  dsv_dir=${XO_BACKEND_CACHE_DIR-}; dsv_dir_set=${XO_BACKEND_CACHE_DIR+1}
  rm -rf "${1:?}"; mkdir -p "$1" || return 1
  export XO_SEPCOMP_LLVM=1 XO_BACKEND_CACHE=on XO_BACKEND_CACHE_DIR=$1
}
devllvm_sep_off() {
  if [ -n "$dsv_sep_set" ]; then export XO_SEPCOMP_LLVM=$dsv_sep; else unset XO_SEPCOMP_LLVM; fi
  if [ -n "$dsv_bc_set" ]; then export XO_BACKEND_CACHE=$dsv_bc; else unset XO_BACKEND_CACHE; fi
  if [ -n "$dsv_dir_set" ]; then export XO_BACKEND_CACHE_DIR=$dsv_dir; else unset XO_BACKEND_CACHE_DIR; fi
}
devllvm_select() {
  local note="$logs/devllvm-select.txt" sf=internal/devgoldens/testdata/devllvm-shards.txt
  local k n pats pat base files tsel tg names
  if [ -n "${XO_GATE_DEVLLVM_RUN:-}" ]; then
    echo "XO_GATE_DEVLLVM_RUN=$XO_GATE_DEVLLVM_RUN" >"$note"; echo "$XO_GATE_DEVLLVM_RUN"; return
  fi
  if [ -n "${XO_GATE_DEVLLVM_SHARD:-}" ]; then
    k=${XO_GATE_DEVLLVM_SHARD%/*} n=${XO_GATE_DEVLLVM_SHARD#*/}
    pats=$(grep -v '^#' "$sf" 2>/dev/null | grep .)
    case $k$n in *[!0-9]*|'') pat="" ;; *) pat=$(echo "$pats" | sed -n "${k}p") ;; esac
    if [ -z "$pat" ] || [ "$(echo "$pats" | grep -c .)" != "$n" ]; then
      echo "XO_GATE_DEVLLVM_SHARD=$XO_GATE_DEVLLVM_SHARD does not fit $sf ($(echo "$pats" | grep -c .) shards)" >"$note"; return 1
    fi
    echo "shard $k of $n ($pat, $sf)" >"$note"; echo "$pat"; return
  fi
  if [ -z "${XO_GATE_GOLDEN_TRACE:-}" ] || [ "${XO_GATE_LLVM:-}" = all ]; then
    echo "every program" >"$note"; echo ""; return
  fi
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  files=$(git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-)
  if llvm_touch_all "$files" || printf '%s\n' "$files" | grep -q -E '^(internal/devgoldens/|compiler/cli/dev)'; then
    echo "every program (the change touches internal/llvm's tests, internal/xotool, compiler/xo, the LLVM debug information, or xo dev and its driver)" >"$note"; echo ""; return
  fi
  tsel=$(golden_trace_select "$XO_GATE_GOLDEN_TRACE" "$files" 2>>"$logs/devllvm-trace.txt") || tsel=all
  if [ "$tsel" = all ]; then
    echo "every program (the golden trace selects all: $logs/devllvm-trace.txt)" >"$note"; echo ""; return
  fi
  tg=$(printf '%s\n' "$files" | sed -n -e 's|^internal/llvm/testdata/golden/\([^/]*\)/.*|\1|p' -e 's|^internal/arm64/testdata/run/\([^/]*\)/.*|\1|p')
  names=$( { [ "$tsel" = none ] || echo "$tsel" | tr ',' '\n'; echo "$tg"; } | sort -u | grep .)
  if [ -z "$names" ]; then
    echo "0 programs (the golden trace at $(cut -c1-10 "$XO_GATE_GOLDEN_TRACE/T"): no program compiles a changed function)" >"$note"; echo none; return
  fi
  echo "$(echo "$names" | grep -c .) programs (the golden trace at $(cut -c1-10 "$XO_GATE_GOLDEN_TRACE/T") and the program directories changed)" >"$note"
  echo "^($(echo "$names" | paste -sd '|' -))\$"
}

llvm_goldens() {
  sel_note="$logs/llvm-select.txt"
  if [ "${XO_GATE_LLVM:-}" = all ] && [ -n "$llvm_shard_n" ]; then
    local s
    s=$(llvm_shard_goldens "$llvm_shard_k" "$llvm_shard_n")
    echo "shard $llvm_shard_k of $llvm_shard_n: $(echo "$s" | tr ',' '\n' | grep -c .) goldens (XO_GATE_LLVM=all, XO_GATE_LLVM_SHARD)" >"$sel_note"
    if [ -z "$s" ]; then echo none; else echo "$s"; fi
    return
  fi
  if [ "${XO_GATE_LLVM:-}" = all ]; then
    echo "every golden (XO_GATE_LLVM=all)" >"$sel_note"; echo all; return
  fi
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  files=$(git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-)
  if llvm_touch_all "$files"; then
    echo "every golden (the change touches internal/llvm's tests, internal/xotool, compiler/xo or the LLVM debug information)" >"$sel_note"; echo all; return
  fi
  # decision 0737 step 3 (task #678, prototype): XO_GATE_GOLDEN_TRACE=DIR
  # holds a trace made at main commit DIR/T (every golden compiled by an
  # xo with one coverage guard per compiler function); the goldens of the
  # compiler functions T..HEAD changes are looked up, not found by
  # building HEAD's IR of every golden (1,132 to 1,703 s, the gate's
  # floor). "all" falls through to the paths below.
  if [ -n "${XO_GATE_GOLDEN_TRACE:-}" ]; then
    local tsel t_tr=$(date +%s)
    tsel=$(golden_trace_select "$XO_GATE_GOLDEN_TRACE" "$files" 2>>"$logs/llvm-trace.txt") || tsel=all
    printf 'llvm\t(sel-trace)\t%s\tselect\n' "$(($(date +%s) - t_tr))" >>"$logs/times.tsv"
    if [ "$tsel" != all ]; then
      local tg tn
      tg=$(echo "$files" | sed -n 's|^internal/llvm/testdata/golden/\([^/]*\)/.*|\1|p' | sort -u | grep .)
      tn=$(ls internal/llvm/testdata/golden | wc -l | tr -d ' ')
      tsel=$( { [ "$tsel" = none ] || echo "$tsel" | tr ',' '\n'; echo "$tg"; } | sort -u | grep . )
      if [ -z "$tsel" ]; then
        echo "0 of $tn goldens (the golden trace at $(cat "$XO_GATE_GOLDEN_TRACE/T" | cut -c1-10): no golden compiles a changed function; $logs/llvm-trace.txt)" >"$sel_note"; echo none; return
      fi
      echo "$(echo "$tsel" | wc -l | tr -d ' ') of $tn goldens (the golden trace at $(cat "$XO_GATE_GOLDEN_TRACE/T" | cut -c1-10) and the golden directories changed; $logs/llvm-trace.txt): $(echo "$tsel" | paste -sd' ' -)" >"$sel_note"
      echo "$tsel" | paste -sd, -; return
    fi
    echo "llvm: the golden trace selects every golden ($logs/llvm-trace.txt): the paths below" >&2
  fi
  ir_cache_setup
  # (B) of the gate-time plan (lead, 2026-11-15): the scope first, from
  # every golden's `xo build --list-inputs` (golden_inputs, seconds): no
  # golden reads a changed file, so no IR is built and only the goldens
  # whose own directory changed run; or a scope of at most
  # XO_GATE_IR_SCOPE_MAX goldens (300) has the base's and HEAD's IR built
  # for those goldens alone (a probe of a std/csv.xo comment: 3 goldens,
  # where the base's whole manifest took 385 to 509 s to build). A larger
  # scope, "all" (a compiler or runtime change), or XO_GATE_IR_INPUTS=0
  # goes on to the manifests below.
  local gi escope gdirs ntot pw2 bpart hpart
  gi="$logs/golden-inputs"
  escope=""
  local t_gi=$(date +%s)
  if [ "${XO_GATE_IR_SCOPE:-1}" != 0 ] && [ "${XO_GATE_IR_INPUTS:-1}" != 0 ] && golden_inputs "$gi"; then
    printf 'llvm\t(sel-inputs)\t%s\tselect\n' "$(($(date +%s) - t_gi))" >>"$logs/times.tsv"
    escope=$(echo "$files" | python3 scripts/golden-std-deps.py "$PWD" "inputs:$gi" 2>>"$logs/llvm-ir-head.txt") || escope=""
  fi
  gdirs=$(echo "$files" | sed -n 's|^internal/llvm/testdata/golden/\([^/]*\)/.*|\1|p' | sort -u | grep .)
  ntot=$(ls internal/llvm/testdata/golden | wc -l | tr -d ' ')
  # a golden the base lacks (a new directory) runs by its directory alone:
  # it has no base IR to compare, and a scope of only new goldens built
  # the base's xo and IR for nothing (task #1195: a std module's push with
  # one new golden)
  if [ -n "$gdirs" ] && [ -n "$escope" ] && [ "$escope" != all ] && [ "$escope" != none ]; then
    local g rest=""
    for g in $(echo "$escope" | tr ',' ' '); do
      if printf '%s\n' "$gdirs" | grep -q -x -F "$g" && ! git cat-file -e "$base:internal/llvm/testdata/golden/$g" 2>/dev/null; then
        continue
      fi
      rest="$rest${rest:+,}$g"
    done
    escope=${rest:-none}
  fi
  if [ "$escope" = none ]; then
    if [ -z "$gdirs" ]; then
      echo "0 of $ntot goldens (no golden reads a changed file, by xo build --list-inputs: no IR built)" >"$sel_note"; echo none; return
    fi
    echo "$(echo "$gdirs" | wc -l | tr -d ' ') of $ntot goldens (their directories changed; no golden reads another changed file, by xo build --list-inputs), and the -O2 sample: $(echo "$gdirs" | paste -sd' ' -)" >"$sel_note"
    echo "$gdirs" | paste -sd, -; return
  fi
  if [ -n "$escope" ] && [ "$escope" != all ] && [ "$(echo "$escope" | tr ',' '\n' | grep -c .)" -le "${XO_GATE_IR_SCOPE_MAX:-300}" ]; then
    echo "llvm IR: scoped by xo build --list-inputs to $(echo "$escope" | tr ',' '\n' | grep -c .) goldens; base and HEAD IR built for them alone" >&2
    pw2=$(mktemp -d "$gt/xo-gate-ir.XXXXXX")
    bpart=$pw2/base.txt hpart=$pw2/head.txt
    # the base's manifest, when the cache or irman's shared copy has it
    # (main's, made once a commit), filtered to the scope: no base tree,
    # xo build or base IR build (#275: the selection took 10 to 27 minutes
    # of agents' llvm gates, the base's xo and IR built each time)
    local t_b=$(date +%s) bfull c
    ir_manifest_for "$(git rev-parse "$base")"; bfull=$irm
    # else an ancestor's within XO_LLVM_IR_BACK commits whose commits up to
    # the base change no IR input, the same rule as the full path below
    # (irman shares main's manifests for some commits, not each one)
    if [ ! -s "$bfull" ]; then
      for c in $(git rev-list --max-count="${XO_LLVM_IR_BACK:-30}" "$base"); do
        ir_manifest_for "$c"
        if [ -s "$irm" ]; then
          ir_inputs_changed "$c" "$base" || bfull=$irm
          break
        fi
      done
    fi
    if [ -s "$bfull" ]; then
      awk -v s=",$escope," 'index(s, "," $1 ",")' "$bfull" >"$bpart"
      echo "llvm IR: the base manifest$(ir_source "$bfull") from $bfull ($(wc -l <"$bpart" | tr -d ' ') of the scope's goldens); no base build" >&2
    fi
    if { [ -s "$bpart" ] || { git worktree add -q --detach "$pw2/tree" "$base" >"$logs/llvm-ir-base.txt" 2>&1 &&
      cp internal/llvm/golden_select_test.go "$pw2/tree/internal/llvm/" &&
      (cd "$pw2/tree" && go run ./scripts/xobuild) >>"$logs/llvm-ir-base.txt" 2>&1 &&
      (cd "$pw2/tree" && XO_CLI=$pw2/tree/bin/xo XO_LLVM_IR_ONLY=$escope XO_LLVM_IR_MANIFEST="$bpart" go test -count=1 -timeout 60m -parallel "${XO_GATE_IR_PARALLEL:-$(ir_jobs)}" -run '^TestGoldenIRManifest$' ./internal/llvm) >>"$logs/llvm-ir-base.txt" 2>&1; }; } &&
      printf 'llvm\t(sel-base)\t%s\tselect\n' "$(($(date +%s) - t_b))" >>"$logs/times.tsv" && t_b=$(date +%s) &&
      XO_LLVM_IR_ONLY=$escope ir_head_manifest "$hpart" "${XO_GATE_IR_PARALLEL:-$(ir_jobs)}" && [ -s "$bpart" ] && [ -s "$hpart" ]; then
      printf 'llvm\t(sel-head)\t%s\tselect\n' "$(($(date +%s) - t_b))" >>"$logs/times.tsv"
      names=$( { comm -3 <(sort "$bpart") <(sort "$hpart") | awk '{print $1}'; echo "$gdirs"; } | sort -u | grep . )
      git worktree remove --force "$pw2/tree" >/dev/null 2>&1; rm -rf "${pw2:?}"
      if [ -z "$names" ]; then
        echo "0 of $ntot goldens (no IR changed among the $(echo "$escope" | tr ',' '\n' | grep -c .) goldens that read a changed file, by xo build --list-inputs)" >"$sel_note"; echo none; return
      fi
      echo "$(echo "$names" | wc -l | tr -d ' ') of $ntot goldens (IR changed among the $(echo "$escope" | tr ',' '\n' | grep -c .) that read a changed file, by xo build --list-inputs), and the -O2 sample: $(echo "$names" | paste -sd' ' -)" >"$sel_note"
      echo "$names" | paste -sd, -; return
    fi
    echo "llvm IR: the scoped build failed ($logs/llvm-ir-base.txt, $logs/llvm-ir-head.txt): the manifests below" >&2
    git worktree remove --force "$pw2/tree" >/dev/null 2>&1; rm -rf "${pw2:?}"
  fi
  # decision 0657 stage 2 (XO_GATE_BIN_SELECT=1): the goldens whose llvm
  # binaries differ, in place of the IR manifests, once the scope above
  # did not settle it. A compiler change alters nearly every golden's IR
  # but few binaries: Lang 1's E (b1f55ed34) changed 16 of 743 llvm
  # binaries (6 more use C), where the manifests select about 720 for
  # 1,000 to 2,200 s (host 1, 2026-11-16: about 800 s a side at 12 CPUs;
  # the head side's builds fill TestGolden's run cache)
  if bin_select_ok && [ -z "$llvm_shard_n" ]; then
    local bs
    bs=$(bin_select llvm 2>>"$logs/bin-select-base-llvm.txt")
    [ -n "$bs" ] || bs=all
    echo "$(cat "$logs/bin-select-llvm.txt" 2>/dev/null) (decision 0657 stage 2, by their llvm binaries)" >"$sel_note"
    echo "$bs"; return
  fi
  ir_manifest_for "$(git rev-parse "$base")"; bm=$irm
  # an ancestor's manifest in place of the base's (lead, 2026-11-14,
  # owner's test-time plan: main moves between almost every gate, so the
  # base's manifest was nearly always missing, and making it built the
  # base's xo and every golden's IR, about 7 to 12 minutes a gate): the
  # goldens whose IR differs between an ancestor and HEAD are the base's
  # plus those the commits between them changed, a superset, so nothing the
  # base would select is lost. Within XO_LLVM_IR_BACK (default 30) commits
  # of the base; an older one is replaced by the base's own.
  # Only an ancestor whose commits up to the base change no IR input
  # (ir_inputs_changed): a host 1 gate of a comment change took the
  # manifest 25 commits back, across compiler commits that changed
  # nearly every golden's IR, and ran 722 of 728 goldens (lead,
  # 2026-11-15; bench/results/gate-time-2026-11-14.md); the base's own
  # manifest is built then.
  ib=""
  if [ ! -s "$bm" ]; then
    for c in $(git rev-list --max-count="${XO_LLVM_IR_BACK:-30}" "$base"); do
      ir_manifest_for "$c"
      if [ -s "$irm" ]; then
        if ir_inputs_changed "$c" "$base"; then
          echo "llvm IR manifest: $(git rev-parse --short "$c")'s is $(git rev-list --count "$c..$base") commits before the base, across IR input changes: the base's own is built" >&2
        else
          bm=$irm; ib=" (manifest of $(git rev-parse --short "$c"), $(git rev-list --count "$c..$base") commits before the base, no IR input changed between)"
        fi
        break
      fi
    done
  fi
  ib="$ib$(ir_source "$bm")"
  if [ ! -s "$bm" ]; then
    bm="$cache/$(git rev-parse "$base")-$mcode.txt"
    pw=$(mktemp -d "$gt/xo-gate-ir.XXXXXX")
    # the branch's manifest test in the base's tree: both sides hashed
    # by the same code (a base older than the test has none)
    if git worktree add -q --detach "$pw/tree" "$base" >"$logs/llvm-ir-base.txt" 2>&1 &&
      cp internal/llvm/golden_select_test.go "$pw/tree/internal/llvm/" &&
      (cd "$pw/tree" && go run ./scripts/xobuild) >>"$logs/llvm-ir-base.txt" 2>&1 &&
      (cd "$pw/tree" && XO_CLI=$pw/tree/bin/xo XO_LLVM_IR_MANIFEST="$bm.tmp$$" XO_LLVM_IR_DEPS="${bm%.txt}.deps.tmp$$" nice -n "${XO_GATE_IR_NICE:-10}" go test -count=1 -timeout 60m -parallel "${XO_GATE_IR_PARALLEL:-$(ir_jobs)}" -run '^TestGoldenIRManifest$' ./internal/llvm) >>"$logs/llvm-ir-base.txt" 2>&1; then
      mv "${bm%.txt}.deps.tmp$$" "${bm%.txt}.deps" 2>/dev/null
      mv "$bm.tmp$$" "$bm"
      ir_share "$(git rev-parse "$base")" "$bm"
    fi
    rm -f "$bm.tmp$$" "${bm%.txt}.deps.tmp$$"
    git worktree remove --force "$pw/tree" >/dev/null 2>&1
    rm -rf "${pw:?}"
  fi
  nm="$logs/llvm-ir.txt"
  rm -f "$nm"
  # HEAD's manifest is kept by commit too, for a gate of the same commit
  # again (a clean tree only), and built with more goldens at once: with
  # -parallel 4 it took 1,419 s of a host 2 gate that selected no golden
  # (bench/results/gate-time-2026-11-14.md). XO_GATE_IR_PARALLEL sets it.
  # The default is every CPU, as memory allows (lead, 2026-11-14: the
  # selection is the floor both the llvm and the arm64 golden tests wait
  # for; at -parallel 4 each golden's xo was blocked half its time, 204% CPU,
  # and every CPU took the selection from 988 to 292 s on host 1): at most
  # (MemAvailable - XO_GATE_IR_RESERVE_MB, default 8192) / XO_GATE_IR_MB
  # (default 1600, about one xo IR build's resident peak) at once, at least
  # 2 (ir_jobs).
  hm=""
  [ -z "$(git status --porcelain --untracked-files=no)" ] && hm="$cache/$(git rev-parse HEAD)-$mcode.txt"
  irp=${XO_GATE_IR_PARALLEL:-$(ir_jobs)}
  # ir_scope (lead, 2026-11-15, gate-time plan (b)): for a std only
  # change, HEAD's IR is built only for the goldens that can reach it
  # (scripts/golden-std-deps.py: their imports' closure and the std files
  # their base IR names), and the others keep the base's lines; every
  # golden for a compiler, prelude or runtime change, or with no
  # deps file beside the base's manifest. XO_GATE_IR_SCOPE=0 builds every
  # golden.
  # (B) of the plan (lead, 2026-11-15): with every golden's
  # `xo build --list-inputs` (golden_inputs, about 11 s for 742 on the
  # Mac), the scope is the goldens one of whose input files changed, and
  # needs no deps file beside the base's manifest; XO_GATE_IR_INPUTS=0 uses
  # the deps file's key closure as before
  scope=all
  bd="${bm%.txt}.deps"
  if [ "${XO_GATE_IR_SCOPE:-1}" != 0 ] && [ -s "$bm" ] && { [ -z "$hm" ] || [ ! -s "$hm" ]; }; then
    gi="$logs/golden-inputs"
    if [ "${XO_GATE_IR_INPUTS:-1}" != 0 ] && golden_inputs "$gi"; then
      scope=$(echo "$files" | python3 scripts/golden-std-deps.py "$PWD" "inputs:$gi" 2>>"$logs/llvm-ir-head.txt") || scope=all
      echo "llvm IR scope from xo build --list-inputs of every golden" >&2
    elif [ -s "$bd" ]; then
      scope=$(echo "$files" | python3 scripts/golden-std-deps.py "$PWD" "$bd" 2>>"$logs/llvm-ir-head.txt") || scope=all
    fi
    [ -n "$scope" ] || scope=all
  fi
  if [ -n "$hm" ] && [ -s "$hm" ]; then
    cp "$hm" "$nm"; echo "HEAD's manifest from $hm" >"$logs/llvm-ir-head.txt"
  elif [ "$scope" = none ]; then
    cp "$bm" "$nm"; ib="$ib (no golden's imports reach the change: HEAD's IR not built)"
    echo "llvm IR manifest: scoped: no golden reaches the change" >&2
  elif [ "$scope" != all ] && [ -s "$bm" ]; then
    echo "llvm IR manifest: scoped to $(echo "$scope" | tr ',' '\n' | grep -c .) goldens the change can reach" >&2
    if XO_LLVM_IR_ONLY=$scope ir_head_manifest "$nm.part" "$irp"; then
      # the base's lines, those built replaced
      awk 'NR == FNR {h[$1] = $2; next} {print $1, ($1 in h) ? h[$1] : $2}' "$nm.part" "$bm" >"$nm"
      awk 'NR == FNR {b[$1] = 1; next} !($1 in b)' "$bm" "$nm.part" >>"$nm"
      sort -o "$nm" "$nm"
      ib="$ib (HEAD's IR built for the $(wc -l <"$nm.part" | tr -d ' ') goldens the change can reach)"
    else
      rm -f "$nm"
    fi
    rm -f "$nm.part"
  elif [ -s "$bm" ]; then
    ir_head_manifest "$nm" "$irp" || rm -f "$nm"
    [ -s "$nm" ] && [ -n "$hm" ] && cp "$nm" "$hm.tmp$$" && mv "$hm.tmp$$" "$hm"
  fi
  if [ ! -s "$bm" ] || [ ! -s "$nm" ]; then
    echo "every golden (no IR manifest: $logs/llvm-ir-base.txt, $logs/llvm-ir-head.txt)" >"$sel_note"; echo all; return
  fi
  names=$( { comm -3 "$bm" "$nm" | awk '{print $1}'; echo "$files" | sed -n 's|^internal/llvm/testdata/golden/\([^/]*\)/.*|\1|p'; } | sort -u | grep . )
  total=$(wc -l <"$nm" | tr -d ' ')
  if [ -z "$names" ]; then
    echo "0 of $total goldens (no golden's IR or directory changed$ib)" >"$sel_note"; echo none; return
  fi
  echo "$(echo "$names" | wc -l | tr -d ' ') of $total goldens$ib, and the -O2 sample: $(echo "$names" | paste -sd' ' -)" >"$sel_note"
  echo "$names" | paste -sd, -
}
# XO_GATE_LLVM_SHARD=K/N (scripts/lead/ctier.sh; lead, 2026-11-15: one
# full llvm step held host 4's single slot 78 minutes while a 30 second
# lease waited 51): with XO_GATE_LLVM=all, shard 0 runs the package's
# tests that do not follow the golden selection, shards 1..N the selected
# tests on their share of the goldens (llvm_shard_goldens), so each is a
# lease of its own and waiting leases run between them.
llvm_shard_k="" llvm_shard_n=""
case ${XO_GATE_LLVM_SHARD:-} in
  "") ;;
  */*) llvm_shard_k=${XO_GATE_LLVM_SHARD%/*} llvm_shard_n=${XO_GATE_LLVM_SHARD#*/} ;;
  *) echo "gate.sh: XO_GATE_LLVM_SHARD wants K/N, got $XO_GATE_LLVM_SHARD"; exit 2 ;;
esac
# XO_GATE_LLVM_PART=J/P (task #1272, 2026-12-04: shard 0 alone ran past
# 50 minutes on host 3, over its lease): shard 0 in P parts, packed by the
# seconds scripts/llvm-test-times.txt measured (gatelib.sh
# gate_llvm_other_part); part P runs every test the others do not name, so
# a test missing from the file still runs. Only with shard 0.
case ${XO_GATE_LLVM_PART:-} in
  "") ;;
  [1-9]*/[1-9]*) [ "$llvm_shard_k" = 0 ] || { echo "gate.sh: XO_GATE_LLVM_PART needs XO_GATE_LLVM_SHARD=0/N"; exit 2; } ;;
  *) echo "gate.sh: XO_GATE_LLVM_PART wants J/P, got $XO_GATE_LLVM_PART"; exit 2 ;;
esac
llvm_step() {
    # XO_GATE_LLVM_SAN_SHARD=K/N (ctier's llvmsan unit, task #1452): only
    # the sanitizer goldens (TestGoldenTasks, TestGoldenASan) of golden
    # shard K of N, every one of them (no area scope), so ctier covers all
    # of them in N runs while gates run only the touched area's (#1451)
    if [ -n "${XO_GATE_LLVM_SAN_SHARD:-}" ]; then
      case $XO_GATE_LLVM_SAN_SHARD in [1-9]*/[1-9]*) ;; *) echo "gate.sh: XO_GATE_LLVM_SAN_SHARD wants K/N, got $XO_GATE_LLVM_SAN_SHARD"; return 2 ;; esac
      unset XO_LLVM_SAN_ALL XO_LLVM_SAN_AREA
      XO_LLVM_GOLDENS=$(llvm_shard_goldens "${XO_GATE_LLVM_SAN_SHARD%/*}" "${XO_GATE_LLVM_SAN_SHARD#*/}"); export XO_LLVM_GOLDENS
      echo "llvm: sanitizer shard $XO_GATE_LLVM_SAN_SHARD: TestGoldenTasks and TestGoldenASan on $(echo "$XO_LLVM_GOLDENS" | tr ',' '\n' | grep -c .) goldens"
      full llvm ./internal/llvm -run '^(TestGoldenTasks|TestGoldenASan)$'
      return
    fi
    if [ -n "$llvm_shard_n" ] && [ "$llvm_shard_k" = 0 ]; then
      sel_tests='TestGolden|TestGoldenSplit|TestGoldenGoParity|TestDebugInfoSameOutputLLVM|TestGoldenTasks|TestGoldenASan'
      sk=$(gate_skip internal/llvm)
      presk="^($sel_tests)\$"
      [ -n "$sk" ] && presk="^($sel_tests|${sk#^(}"
      echo "llvm: shard 0 of $llvm_shard_n: the tests that do not follow the golden selection"
      # XO_GATE_LLVM_PART=J/P: part J of P of them (above)
      case ${XO_GATE_LLVM_PART:-} in
        "") full llvm ./internal/llvm -skip "$presk" ;;
        *)
          local part; part=$(gate_llvm_other_part "${XO_GATE_LLVM_PART%/*}" "${XO_GATE_LLVM_PART#*/}")
          echo "llvm: part $XO_GATE_LLVM_PART of shard 0: ${part%% *} $(echo "${part#* }" | tr '|' '\n' | grep -c .) tests (XO_GATE_LLVM_PART)"
          case $part in
            "run "*) full llvm ./internal/llvm -run "^(${part#run })\$" -skip "$presk" ;;
            *) presk="^($sel_tests|${part#skip })\$"; [ -n "$sk" ] && presk="^($sel_tests|${part#skip }|${sk#^(}"
              full llvm ./internal/llvm -skip "$presk" ;;
          esac ;;
      esac
      # each top-level test's seconds, in the log the host sends back, so
      # scripts/llvm-test-times.txt can be refreshed from any shard 0 run:
      # grep '^llvm-time ' LOG | cut -d' ' -f2- (task #1272)
      python3 -I - "$logs/llvm.json" <<'PY' || true
import json, sys
for line in open(sys.argv[1], errors="replace"):
    try:
        e = json.loads(line)
    except ValueError:
        continue
    t = e.get("Test")
    if t and "/" not in t and e.get("Action") in ("pass", "fail") and e.get("Elapsed", 0) >= 1:
        print(f"llvm-time {t} {round(e['Elapsed'])}")
PY
      echo none >"$logs/golden-sel.txt"
      return
    fi
    if [ -z "${XO_GATE_LLVM:-}" ] && native_only; then
      echo "llvm: skipped (native backend only change; XO_GATE_LLVM=1 runs it)"
      echo all >"$logs/golden-sel.txt"
    else
      # the package's tests that do not follow the golden selection run
      # while it is made (lead, 2026-11-14: the selection took 1,014 to
      # 2,186 s of a host 2 gate, and the 800 to 1,350 s of package tests
      # waited for it; bench/results/gate-time-2026-11-14.md); the tests
      # that read XO_LLVM_GOLDENS (goldenSelected) run after it.
      # XO_GATE_LLVM_OVERLAP=0 runs them all after it, as before.
      sel_tests='TestGolden|TestGoldenSplit|TestGoldenGoParity|TestDebugInfoSameOutputLLVM|TestGoldenTasks|TestGoldenASan'
      pre_pid=""
      sk=$(gate_skip internal/llvm)
      [ -s "$logs/internal-llvm-areas.txt" ] && echo "llvm areas: $(cat "$logs/internal-llvm-areas.txt")"
      # XO_GATE_IR_FIRST=1 (ir_first_wait): the selection runs alone, not
      # niced, and the package's other tests run after it
      if [ "${XO_GATE_IR_FIRST:-0}" = 1 ]; then
        export XO_GATE_IR_NICE=0
      fi
      # a golden shard (1..N) leaves those tests to shard 0
      if [ -z "$llvm_shard_n" ] && [ "${XO_GATE_LLVM_OVERLAP:-1}" != 0 ] && [ "${XO_GATE_IR_FIRST:-0}" != 1 ]; then
        presk="^($sel_tests)\$"
        [ -n "$sk" ] && presk="^($sel_tests|${sk#^(}"
        ( failed=0; full llvmpre ./internal/llvm -skip "$presk"; echo "$failed" >"$logs/llvmpre.failed" ) >"$logs/llvmpre.out" 2>&1 &
        pre_pid=$!
      fi
      t_sel=$(date +%s)
      sel=$(llvm_goldens)
      printf 'llvm\t(select)\t%s\tselect\n' "$(($(date +%s) - t_sel))" >>"$logs/times.tsv"
      case $sel in all) ng=all ;; none) ng=0 ;; *) ng=$(echo "$sel" | tr ',' '\n' | grep -c .) ;; esac
      printf 'llvm\t(goldens)\t%s\tcount\n' "$ng" >>"$logs/times.tsv"
      echo "llvm goldens: $(cat "$logs/llvm-select.txt") ($(($(date +%s) - t_sel)) s to select)"
      if [ "$sel" = all ]; then unset XO_LLVM_GOLDENS; else export XO_LLVM_GOLDENS=$sel; fi
      # for the arm64 step's golden tests (arm64_goldens)
      echo "$sel" >"$logs/golden-sel.txt.tmp" && mv "$logs/golden-sel.txt.tmp" "$logs/golden-sel.txt"
      # the sanitizer goldens (TestGoldenTasks, TestGoldenASan) follow the
      # selection too, except for a change in an area whose sanitizer
      # behavior the plain IR may not show (internal/llvm skipUnselectedSan)
      # Beyond the selection, by the most specific area each changed path
      # is in (task #1451, lead 2026-12-05: 19 of 41 llvm gates ran all of
      # them, about 1,000 to 2,400 s of the step): an HTTP path runs the
      # network goldens, a scheduler or race path the concurrency goldens
      # (XO_LLVM_SAN_AREA, name prefixes), the runtime's core, any other
      # runtime path, the LLVM backend or the driver every one; ctier's
      # llvm shards run every one in rotation (they set no scope here).
      unset XO_LLVM_SAN_ALL XO_LLVM_SAN_AREA
      if [ -z "$llvm_shard_n" ]; then
        san=$({ git diff --name-only "${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}" HEAD; git status --porcelain | cut -c4-; } |
          python3 scripts/gate-areas.py --san scripts/gate-areas.txt)
        case $san in
          all) export XO_LLVM_SAN_ALL=1; echo "llvm sanitizer goldens: every one (the change touches the runtime, LLVM backend or driver areas)" ;;
          none | "") ;;
          *) export XO_LLVM_SAN_AREA=$san; echo "llvm sanitizer goldens: the selection plus the touched area's ($san)" ;;
        esac
      fi
      # with the overlap, the tests after the selection are only those
      # that read it
      if [ -n "$pre_pid" ] || [ -n "$llvm_shard_n" ]; then
        sk=""; set -- -run "^($sel_tests)\$"
      else
        set -- ${sk:+-skip "$sk"}
      fi
      # XO_GATE_GO_PARITY=1: every golden on the Go backend too, a
      # diagnostic only (decision 0746 stage 1, task #732: std needs no Go
      # half, so the gate, ctier and the tiers stopped asking for it)
      if [ "${XO_GATE_GO_PARITY:-0}" = 1 ]; then
        XO_TEST_GO_PARITY=1 XO_GO_PARITY_SAMPLE=${XO_GATE_GO_PARITY_SAMPLE:-1} full llvm ./internal/llvm "$@"
      else
        full llvm ./internal/llvm "$@"
      fi
      unset XO_LLVM_GOLDENS
      if [ -n "$pre_pid" ]; then
        wait "$pre_pid"
        cat "$logs/llvmpre.out"
        [ "$(cat "$logs/llvmpre.failed" 2>/dev/null)" = 0 ] || failed=1
      fi
    fi
}
# XO_GATE_CONCURRENT=1 (opt in; arm64 beside llvm since 2026-10-26,
# every independent step since 2026-11-10, owner's test-speed plan): the
# named steps run at once, at most XO_GATE_JOBS (default 3) at a time, each
# with its own logs as before and its result lines printed together when
# it ends ("gate.sh: STEP done in N s" after them). corpora and
# corpora-all write the same logs, so they share one job, in order. The
# checks run after the named steps (chkcache, scale, caches, stdstore,
# race, stdmods) are one more job, and the proving checks codegen, wasm, cross and
# fieldgen one job each; selfbuild and seedbuild run after every job ends
# (their wall time and peak heap are what they report). A failure is
# collected as in the serial order. Unset or 0 runs everything in order,
# as before. Background: in a full tier at most two tests ran for 72% of
# arm64's 1,904 s and 55% of llvm's 1,866 s on the 12 core Mac, and the
# llvm step left 69% of memory free; tier 64's Mac steps took about 100
# minutes one after another.
conc=0
[ "${XO_GATE_CONCURRENT:-0}" = 1 ] && conc=1
# fail fast (XO_GATE_FAILFAST, default 1; lead, owner approved
# 2026-11-15): ff=1 once a step has failed; ff_by names it, ff_stopped the
# jobs stopped while they ran, ff_skipped the steps never started
ff=0 ff_by="" ff_stopped="" ff_skipped="" ff_last=repo
ff_on() { [ "${XO_GATE_FAILFAST:-1}" = 1 ]; }
# ff_serial: in the serial order, true (stop) once anything failed
ff_serial() {
  ff_on && [ "$failed" = 1 ] || return 1
  [ "$ff" = 1 ] || { ff=1; ff_by=${ff_by:-${ff_last:-an earlier check}}; }
  return 0
}
gjobs=${XO_GATE_JOBS:-3}
case $gjobs in '' | *[!0-9]* | 0) echo "gate.sh: XO_GATE_JOBS=$gjobs is not a positive number"; exit 2 ;; esac
# repo: internal/repotest, the fast repo checks pushq runs before a push
# (about 20 s), first in every gate unless short (which includes it) is
# named; XO_GATE_REPO=0 skips it (lead, 2026-11-06 bottleneck review:
# pushq refused 14 pushes in 3 hours on TestStdAPICovered,
# TestThirdPartyOrigins, TestWasmUnsupportedListsNetGoldens,
# TestOutsideBytesValidated, TestStdGenCurrent and TestWaitsClassified,
# each found only after a whole gate had passed). It runs before the
# concurrent jobs too: it is short, and a repo failure is the first thing
# to fix.
# A named `repo` is that same first run (lead, 2026-11-11: offload-gate
# callers name it, and gate.sh failed the gate on "unknown step repo"
# after every step had passed); it runs even with XO_GATE_REPO=0.
has_short=0
has_repo=0
only_irman=1
for s in "$@"; do
  [ "$s" = short ] && has_short=1
  [ "$s" = repo ] && has_repo=1
  [ "$s" = irmanifest ] || only_irman=0
done
# (not before an irmanifest alone: it checks nothing, it makes main's
# manifest)
[ "$#" -gt 0 ] && [ "$only_irman" = 1 ] && [ "$has_repo" = 0 ] && has_short=1
# repo_skip (task #1540, #1538: the repo step was the top gate cost, 8660 s
# over 120 gates in a day, 72 s mean, serial before every concurrent job):
# go test's -skip pattern for internal/repotest's slow tests (and
# TestLeadShell's scripts) that no changed path reaches, by pushq.sh's
# own table and function (pq_fast_slow, pq_fast_skip, read from the
# worktree's scripts/lead/pushq.sh as pushq_fast_skip_test.sh reads them),
# so a gate gives the verdicts pushq's fast checks give for the same
# paths. Nothing to skip (every test runs) when nothing changed against
# the base (a tier or main check on main's own commit), when
# XO_GATE_REPO_ALL=1, or when the table cannot be read.
repo_skip() {
  local ch
  [ "${XO_GATE_REPO_ALL:-0}" = 1 ] && return 0
  ch=$({ git diff --name-only "${XO_GATE_BASE:-$(git merge-base HEAD origin/main 2>/dev/null)}" HEAD 2>/dev/null; git status --porcelain -uall | cut -c4-; } | sort -u)
  [ -n "$ch" ] || return 0
  [ -f scripts/lead/pushq.sh ] || return 0
  ( eval "$(sed -n "/^pq_fast_slow='/,/'\$/p; /^pq_fast_skip() {\$/,/^}\$/p" scripts/lead/pushq.sh)" 2>/dev/null &&
    [ -n "${pq_fast_slow:-}" ] && command -v pq_fast_skip >/dev/null 2>&1 &&
    printf '%s\n' "$ch" | pq_fast_skip )
}
if { [ "${XO_GATE_REPO:-1}" != 0 ] || [ "$has_repo" = 1 ]; } && [ "$has_short" = 0 ]; then
  rskip=$(repo_skip)
  [ -n "$rskip" ] && echo "gate.sh: repo: skipping $rskip (the change reaches none of their inputs; pushq's table; the main tier runs them)"
  full repo ./internal/repotest ${rskip:+-skip "$rskip"}
fi
# The pre-check (lead, owner approved 2026-11-15, gate-failures-2026-11.md
# (F): 11 of 28 failed gates in 2026-11 failed a check of seconds, then
# ran their llvm and arm64 suites 30 to 90 minutes before reporting):
# after repo and before the steps, one after another, the host's free
# disk (hostcheck) and the quick checks the paths call for: TestCLIHelp
# and TestStdChecks, which otherwise run after the steps (stdgen -check
# was one until decision 0746 stage 1, task #732). With fail fast, a
# failure here ends the gate in minutes. XO_GATE_PRECHECK=0 leaves them
# after the steps; each keeps its own switch (XO_GATE_HELP,
# XO_GATE_STDCHECKS).
pre_done=" "
pre_ran() { case "$pre_done" in *" $1 "*) return 0 ;; esac; return 1; }
stdchecks_check() {
  # XO_GATE_NEED_RELEASE_TAG: in a gate the release tag std/VERSION names must
  # be there, so the deprecate-before-remove check fails instead of skipping
  # (task #1114: offload hosts had only v0.37.0 and skipped it); public CI
  # only may compare with the release before while the new tag is not on
  # the mirror (gatelib gate_release_tag_mode, task #2290)
  if XO_GATE_NEED_RELEASE_TAG=$(gate_release_tag_mode) go test -count=1 -run '^TestStdChecks$' ./cmd/xo >"$logs/stdchecks.txt" 2>&1; then
    echo "stdchecks: ok"
  else
    failed=1; echo "stdchecks: FAIL ($logs/stdchecks.txt)"; grep -E 'stdcheck_test.go' "$logs/stdchecks.txt" | head -8
  fi
}
# hostcheck: XO_GATE_MIN_FREE_GB (default 10) free on the file systems of
# TMPDIR, the logs and the worktree, else HOSTCHECK-FAIL (a full disk
# failed jsondec's gate in 2026-11 after its steps had run); many
# TIME_WAIT sockets (Linux ss) only print a warning
hostcheck() {
  local d free tw min=${XO_GATE_MIN_FREE_GB:-10}
  for d in "${TMPDIR:-/tmp}" "$logs" "$wt"; do
    free=$(df -Pk "$d" 2>/dev/null | awk 'NR == 2 { print int($4 / 1048576) }')
    [ -n "$free" ] || continue
    if [ "$free" -lt "$min" ]; then
      failed=1
      echo "HOSTCHECK-FAIL: $free GB free on the file system of $d, under $min (XO_GATE_MIN_FREE_GB): infrastructure, not the change; free space or gate elsewhere"
      return
    fi
  done
  if command -v ss >/dev/null 2>&1; then
    tw=$(ss -Htan state time-wait 2>/dev/null | wc -l | tr -d ' ')
    [ "${tw:-0}" -gt 20000 ] && echo "hostcheck: warning: $tw TCP sockets in TIME_WAIT (the HTTP diff tests can run out of ephemeral ports)"
  fi
  echo "hostcheck: ok"
}
if [ "${XO_GATE_PRECHECK:-1}" != 0 ] && ! ff_serial; then
  tpre=$(date +%s)
  pch=$({ git diff --name-only "${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}" HEAD; git status --porcelain | cut -c4-; } | grep -v '_test\.xo$')
  ff_last=hostcheck; hostcheck; pre_done="$pre_done hostcheck "
  if ! ff_serial && [ "${XO_GATE_HELP:-1}" != 0 ] && help_change; then ff_last=clihelp; full clihelp ./cmd/xo -run '^TestCLIHelp$'; pre_done="$pre_done clihelp "; fi
  if ! ff_serial && [ "${XO_GATE_STDCHECKS:-1}" != 0 ] && echo "$pch" | grep -qE '^std/.*\.xo$'; then ff_last=stdchecks; stdchecks_check; pre_done="$pre_done stdchecks "; fi
  printf 'precheck\t=\t%s\tstep\n' "$(($(date +%s) - tpre))" >>"$logs/times.tsv"
  echo "gate.sh: pre-check: $(echo $pre_done) in $(($(date +%s) - tpre)) s"
fi
# the named steps, in order: pushq's proving checks are collected into
# named (they run after the steps, with the ones the paths require), an
# unknown name fails the gate, and a named chkcache keeps it from running
# a second time after the steps
steps=""
for step in "$@"; do
  case $step in
  codegen|selfbuild|seedbuild|wasm|cross|fieldgen|xounit|xounitoff|stdfast|stdwasmnew|staleref|checkall|clihelp|goldenasm|tsanmaps|testheavy|stdobj|wasmlist|vetcost|evalstages|cmdtests|stdcov|harness|tracebacks|record|inputs|targetbr|pubtree|evidence|darwin|amd64|proptests|vettests)
    # pushq's proving checks: run after the named steps with the ones the
    # change's paths require (gate_plan), each once, and named in the
    # PUSHQ_RAN line when they pass (lead, 2026-11-08: a named `cross
    # codegen` ran neither, then pushq refused the push for cross).
    # darwin off the Mac prints its note and passes (public gate.yml names
    # it, #2187)
    named="$named $step" ;;
  repo) ;; # ran first, above
  xo) ;; # only the xobuild above: xo-prewarm.sh's build of main's xo on a host (#264)
  hourly)
    # hourly.sh's main check on a pass host (#265: on the Mac its -short
    # timed out after 180 min at load ~50): -short with reruns alone and its
    # targeted non-short tests (scripts/lead/hourly-short.sh); its log is
    # printed on a failure, which hourly.sh reads as its .short file; on a
    # pass whose failed packages passed alone, the full run's log is named
    # with KEEP (PATH), which offload-gate keeps and copies back (#1062)
    if bash scripts/lead/hourly-short.sh "$logs/hourly"; then echo "hourly: pass"; grep ': passes alone in ' "$logs/hourly.short" | head -10
      if [ -s "$logs/hourly.short.full" ]; then echo "hourly: KEEP ($logs/hourly.short.full): the full -short run, its failed packages passed alone"; fi
    else failed=1; echo "hourly: FAIL"; cat "$logs/hourly.short"; fi ;;
  releaseeval)
    # decision 0769 item 3 (task #875): the owner's release evaluation
    # stages against this tree's xo with default settings (the gate's
    # cache-off and strict-inline settings left out), each stage's log in
    # $logs/releaseeval/; the summary is printed either way.
    # XO_GATE_EVAL_STAGES=36,37 runs only those stages, and
    # XO_GATE_SOAK_ROUNDS=N sets stage 37's soak rounds (default 6), for a
    # diagnostic run (offload-gate's OFFGATE_GATE_ENV passes XO_GATE_ knobs)
    # shellcheck disable=SC2086 # the stage list is words
    eval_stages=${XO_GATE_EVAL_STAGES:-}
    if env -u XO_BACKEND_CACHE -u XO_INLINE_STRICT ${XO_GATE_SOAK_ROUNDS:+SOAK_ROUNDS=$XO_GATE_SOAK_ROUNDS} XO_CLI="$wt/bin/xo" bash scripts/release-eval.sh --out "$logs/releaseeval" ${eval_stages//,/ } >"$logs/releaseeval.txt" 2>&1; then echo "releaseeval: pass"
    else failed=1; echo "releaseeval: FAIL"; fi
    if grep -q '^release-eval: summary' "$logs/releaseeval.txt"; then sed -n '/^release-eval: summary/,$p' "$logs/releaseeval.txt" | head -120
    else tail -5 "$logs/releaseeval.txt"; fi
    # the host's logs go with the gate: each failed stage's last lines here
    for f in $(sed -nE 's/^([0-9]{2}-[a-z0-9-]+) +(FAIL|TIMEOUT) .*/\1/p' "$logs/releaseeval.txt"); do
      # its FAIL lines with the detail a stage prints after them (36's
      # matrix lists each differing scenario there), then its last lines
      [ -f "$logs/releaseeval/$f.log" ] && { echo "--- releaseeval $f (FAIL lines, 8 after each)"; grep -v 'fmahash\|bisect-match' "$logs/releaseeval/$f.log" | grep -E -A8 '^ *FAIL' | head -150 | cut -c1-400; echo "--- releaseeval $f (last 15 lines)"; tail -15 "$logs/releaseeval/$f.log" | cut -c1-400; }
    done ;;
  short|arm64|llvm|irmanifest|corpora|cmd|fuzz|corpora-all|corpuscheck|alloff|fp|warm|chkcache|warmseq|stdwasm|devllvm|sepcomp|riscv64)
    [ "$step" = chkcache ] && chkcache_ran=1
    [ "$step" = warmseq ] && warmseq_ran=1
    steps="$steps $step" ;;
  selftest-fail|selftest-sleep|selftest-busy|selftest-ok|selftest-tmp|selftest-json|selftest-mem)
    if [ "${XO_GATE_SELFTEST:-0}" = 1 ]; then steps="$steps $step"; else echo "gate.sh: $step is a test step (XO_GATE_SELFTEST=1)"; failed=1; fi ;;
  # an unknown name is the gate's failure by name (#533, 2026-11-20: stdmods
  # was reported as "hostcheck failed", the last pre-check before the loop)
  *) echo "gate.sh: unknown step $step"; failed=1; ff_by=${ff_by:-"unknown step $step"} ;;
  esac
done
# arm64's golden selection (lead, 2026-11-14, owner's test-time plan:
# TestGoldenRun was 3,523 s of subtests in a host 2 gate): the arm64 tests
# that build every golden of internal/llvm follow the llvm step's selection
# (the goldens whose LLVM IR or directory the change alters) when the
# change leaves the native backend's own code alone: the LLVM IR is made
# from the same SSA module, so a golden whose IR is unchanged has the same
# SSA, and the arm64 output changes only with the native backend, the
# shared SSA passes, the driver or the arm64 tests. They need the llvm step
# in the same concurrent gate (its selection is written to
# $logs/golden-sel.txt); otherwise, or with XO_GATE_ARM64_SELECT=0, every
# golden runs.
arm64_sel_tests='TestGoldenRun|TestGoldenRunSpill|TestGoldenRunHeapGuard|TestGoldenPassesOff|TestDebugInfoSameCode'
arm64_select_ok() {
  [ "${XO_GATE_ARM64_SELECT:-1}" != 0 ] || return 1
  [ "$conc" = 1 ] || return 1
  case " $steps " in *" llvm "*) ;; *) return 1 ;; esac
  [ "${XO_GATE_LLVM:-}" != all ] && [ "${XO_GATE_TESTS:-}" != all ] || return 1
  ! { git diff --name-only "${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}" HEAD; git status --porcelain | cut -c4-; } |
    grep -q -E '^(compiler/(arm64|macho|ssa|xo)/|internal/arm64/|internal/xotool/|scripts/xobuild/|go\.mod$|std/native/llrt/[a-z0-9_]*(arm64|a64|darwin|macho|elf|linux)[a-z0-9_]*\.xo$)'
}
# arm64_goldens: the llvm step's selection, once it is written (at most
# XO_GATE_ARM64_SEL_WAIT seconds, default 3600; then every golden)
arm64_goldens() {
  local w=0
  while [ ! -s "$logs/golden-sel.txt" ] && [ "$w" -lt "${XO_GATE_ARM64_SEL_WAIT:-3600}" ]; do
    sleep 5; w=$((w + 5))
  done
  if [ -s "$logs/golden-sel.txt" ]; then cat "$logs/golden-sel.txt"; else echo all; fi
}
# bin_select BACKEND: decision 0657 (owner through the lead, 2026-11-15):
# the goldens to run, from the binaries themselves. Every golden is built
# by the merge base's xo with the base's std and by this xo with this std
# (each std copied to one path in turn, this branch's golden sources at
# one path, every cache off: the std path is in the debug information and
# strings, so two paths differ everywhere), and scripts/golden-bin-select.py
# names those whose binaries differ with the build-info id masked, those
# a side could not build, and those that use C (their C step records a
# path of its own). A compiler change left 98% of the arm64 binaries
# byte-identical (E: 14 of 743 differ; openenum: 8 of 742, all C;
# ~/xo-lead/notes/lang2/artifact-keyed-tests.md), where its LLVM IR differed
# in nearly every golden. Prints "all", "none" or the comma separated
# names, with a line for the log in $logs/bin-select-BACKEND.txt; every golden when
# the change touches the golden tests, the test harness or the selection,
# or when a build of the base fails. The full tier on main (ctier.sh) runs
# every golden. Off by default (lead, 2026-11-15: on E it made the arm64
# step 1,006 s against 912 s on host 2; a selection mode is on by default
# only once it measures a net gate-time win on its host):
# XO_GATE_BIN_SELECT=1 turns it on, force also skips the touched-files check.
bin_select() {
  local be=$1 base files T bx t0 sel n ntot
  # a note and base log per backend: the arm64 and llvm selections run
  # at once in a concurrent gate (decision 0657 stage 2)
  local note="$logs/bin-select-$be.txt"
  t0=$(date +%s)
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  files=$({ git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; })
  # XO_GATE_BIN_SELECT=force skips this check (for proving the selection
  # on a branch that carries a change to it)
  if [ "${XO_GATE_BIN_SELECT:-0}" != force ] && echo "$files" | grep -q -E '^(internal/(arm64|llvm)/[^/]+$|internal/xotool/|scripts/xobuild/|scripts/golden-bin-select\.py$|go\.(mod|sum)$)'; then
    echo "every golden (the change touches the golden tests, internal/xotool, scripts/xobuild or the selection)" >"$note"; echo all; return
  fi
  T=$(mktemp -d "$gt/xo-gate-bin.XXXXXX")
  if ! { git worktree add -q --detach "$T/tree" "$base" && (cd "$T/tree" && go run ./scripts/xobuild); } >"$logs/bin-select-base-$be.txt" 2>&1 || [ ! -x "$T/tree/bin/xo" ]; then
    # the log's last lines in the note, which the gate prints: the host
    # prunes the log, and bsE1c's cause (2026-11-17) was lost with it
    echo "every golden (the merge base's xo did not build: $logs/bin-select-base-$be.txt: $(tail -3 "$logs/bin-select-base-$be.txt" 2>/dev/null | tr '\n' ' ' | cut -c1-400))" >"$note"
    git worktree remove --force "$T/tree" >/dev/null 2>&1; rm -rf "${T:?}"; echo all; return
  fi
  cp "$T/tree/bin/xo" "$T/xo-base"
  mkdir -p "$T/src" && cp -R internal/llvm/testdata/golden "$T/src/golden"
  ls "$T/src/golden" | sort >"$T/names.txt"
  ntot=$(wc -l <"$T/names.txt" | tr -d ' ')
  # both sides build to one output path, renamed after: a Mach-O's code
  # signature and UUID take the output's path
  # (gotchas/darwin-binary-identity-output-name.md)
  bin_build_side() { # XO STDDIR OUT
    rm -rf "$T/std" "$T/o" && cp -R "$2" "$T/std" && mkdir -p "$T/o"
    XO_BIN_CACHE=off XO_BACKEND_CACHE=off XO_FE_CACHE=off XO_PART_CACHE=off XO_CHK_CACHE=off XO_CLANG_CACHE=off XO_BACKEND_CACHE_DIR="$T/bcache" \
      BX="$1" XSTD="$T/std" SRC="$T/src/golden" OUT="$T/o" BE="$be" \
      xargs -P "${XO_GATE_BIN_JOBS:-$(ir_jobs)}" -n 1 sh -c 'mkdir -p "$OUT/$0" && cd "$SRC/$0" && XO_STD="$XSTD" "$BX" build --backend="$BE" -o "$OUT/$0/prog" . >"$OUT/$0/log" 2>&1; :' <"$T/names.txt"
    mv "$T/o" "$3"
  }
  # arm64: both sides build through internal/arm64's
  # TestGoldenBinSelectBuild, in TestGoldenRun's own shape (directory,
  # -o name, options, environment), so the head side's builds fill the
  # run cache (decision 0360) that TestGoldenRun hits later in this gate
  # (lever b, lead 2026-11-15); the base side runs the test with the merge
  # base's xo and std. XO_GATE_BIN_SHAPE=script builds both with xargs.
  bin_test_side() { # XO STDDIR OUT
    # arm64: internal/arm64's test; llvm: internal/llvm's, in TestGolden's
    # shape (goldenEnv's optimization level and LTO; decision 0657 stage 2)
    mkdir -p "$3"
    # the base side's xo is older than this tree, so xotool's stale check
    # is off for it (without it every build failed to start and the side
    # built nothing; 2026-11-15)
    # one literal package per backend: TestGateRunPatterns checks each
    # gate.sh `go test PKG -run PAT` names a test of PKG
    case $be in
    arm64)
      env ${2:+XO_STD="$2" XO_CLI_STALE_OK=1} XO_CLI="$1" XO_GOLDEN_BIN_OUT="$3" \
        go test -count=1 -timeout 120m ./internal/arm64 -run '^TestGoldenBinSelectBuild$' >"$3.log" 2>&1 ;;
    llvm)
      env ${2:+XO_STD="$2" XO_CLI_STALE_OK=1} XO_CLI="$1" XO_GOLDEN_BIN_OUT="$3" \
        go test -count=1 -timeout 120m ./internal/llvm -run '^TestGoldenBinSelectBuild$' >"$3.log" 2>&1 ;;
    esac
  }
  if { [ "$be" = arm64 ] || [ "$be" = llvm ]; } && [ "${XO_GATE_BIN_SHAPE:-test}" = test ]; then
    bin_test_side "$T/xo-base" "$T/tree/std" "$T/a"
    bin_test_side "$XO_CLI" "" "$T/b"
    # a side that built no golden (its test fails "none of N goldens
    # built": no std, a broken clang) selects every golden, and says why
    local sl
    for sl in "$T/a.log" "$T/b.log"; do
      if grep -q 'none of [0-9]* goldens built' "$sl" 2>/dev/null; then
        echo "every golden (a side built none, $(basename "$sl" .log): $(grep -m1 -E 'build failed|build:' "$sl" | cut -c1-300))" >"$note"
        git worktree remove --force "$T/tree" >/dev/null 2>&1; rm -rf "${T:?}"; echo all; return
      fi
    done
  else
    bin_build_side "$T/xo-base" "$T/tree/std" "$T/a"
    bin_build_side "$XO_CLI" "$PWD/std" "$T/b"
  fi
  sel=$(python3 scripts/golden-bin-select.py "$T/a" "$T/b" "$T/src/golden" "$T/names.txt" 2>"$T/count.txt")
  # the goldens whose own directory the branch changes or adds: both sides
  # built this branch's sources
  sel=$( { echo "$sel"; echo "$files" | sed -n 's|^internal/llvm/testdata/golden/\([^/]*\)/.*|\1|p'; } | sort -u | grep . | grep -x -F -f "$T/names.txt")
  n=$(echo "$sel" | grep -c .)
  echo "$n of $ntot goldens by their $be binaries ($(sed 's/^golden-bin-select: //' "$T/count.txt"); $(($(date +%s) - t0)) s): $(echo "$sel" | paste -sd' ' -)" >"$note"
  printf '%s\t(binselect)\t%s\tselect\n' "$be" "$(($(date +%s) - t0))" >>"$logs/times.tsv"
  git worktree remove --force "$T/tree" >/dev/null 2>&1; rm -rf "${T:?}"
  if [ "$n" = 0 ]; then echo none; else echo "$sel" | paste -sd, -; fi
}
bin_select_ok() {
  [ "${XO_GATE_BIN_SELECT:-0}" != 0 ] || return 1
  [ "${XO_GATE_LLVM:-}" != all ] && [ "${XO_GATE_TESTS:-}" != all ]
}
# ir_first_wait STEP: with XO_GATE_IR_FIRST=1 in a concurrent gate that
# runs llvm, every other step but repo starts once the llvm step's golden
# selection is made, so HEAD's IR builds have the host to themselves at
# normal priority (lead, 2026-11-15: 1,253 s niced beside arm64 and cmd
# on host 1, 288 s alone; bench/results/gate-time-2026-11-14.md). The
# wait is not counted in the step's time; times.tsv records it.
ir_first_wait() {
  [ "${XO_GATE_IR_FIRST:-0}" = 1 ] && [ "$conc" = 1 ] || return 0
  case " $steps " in *" llvm "*) ;; *) return 0 ;; esac
  case $1 in llvm | repo) return 0 ;; esac
  local t0 w=0
  t0=$(date +%s)
  while [ ! -s "$logs/golden-sel.txt" ] && [ "$w" -lt "${XO_GATE_ARM64_SEL_WAIT:-3600}" ]; do
    sleep 5; w=$((w + 5))
  done
  printf '%s	(ir-first wait)	%s	wait
' "$1" "$(($(date +%s) - t0))" >>"$logs/times.tsv"
}
# step_peak FILE (task #582, tier 919: the Mac llvm rerun was stopped
# twice at 33.8 GB and no gate record said how close the steps had come):
# every XO_GATE_PEAK_S (5) seconds the resident MB (ps rss) of ROOT's
# process tree (ROOT: the shell that started it), its own subshell left out, the largest so far kept in FILE.
# ROOT is a concurrent job's subshell, so the peak is that step's alone; in
# the serial order it is gate.sh itself, so the peak also counts what gate.sh
# started in the background beside the step (the arm64 binary selection).
# The sampler finds its own PID through a child sh's $PPID (macOS's bash
# 3.2 has no BASHPID; $$ is gate.sh's in every subshell), and ROOT as its
# parent: the shell that started it, run_step's.
step_peak() {
  local f=$1 me root mb peak=0
  sh -c 'echo $PPID' >"$f.me" && read -r me <"$f.me"
  rm -f "$f.me"
  # pool_beat's job_sig leaves this sampler (and its ps) out of the idle test
  echo "$me" >"$f.pid"
  root=$(ps -o ppid= -p "$me" 2>/dev/null | tr -d ' ')
  [ -n "$root" ] || return 0
  while kill -0 "$root" 2>/dev/null; do
    mb=$(ps -Ao pid=,ppid=,rss= 2>/dev/null | awk -v root="$root" -v me="$me" '
      { kids[$2] = kids[$2] " " $1; rss[$1] = $3 }
      END {
        n = 1; q[1] = root; seen[root] = 1
        for (i = 1; i <= n; i++) { c = split(kids[q[i]], a, " "); for (j = 1; j <= c; j++) if (!(a[j] in seen) && a[j] != me) { seen[a[j]] = 1; q[++n] = a[j] } }
        for (p in seen) s += rss[p]
        print int(s / 1024)
      }')
    [ "${mb:-0}" -gt "$peak" ] && { peak=$mb; echo "$peak" >"$f"; }
    sleep "${XO_GATE_PEAK_S:-5}"
  done
}
# run_step: one named step, its wall time recorded in times.tsv as
# "STEP<TAB>=<TAB>SECONDS<TAB>step", and its process tree's resident peak
# (step_peak) as "STEP<TAB>(peak)<TAB>MB<TAB>mem", which xw gates reports
# per step (runs, p50, max); the peak so far stays in $logs/peak-STEP.mb
# while the step runs, so a step stopped for memory still leaves it
# (tier-mac.sh files it). XO_GATE_PEAK=0 samples nothing.
run_step() {
  local t1 rc pk="" mb
  ir_first_wait "$1"
  t1=$(date +%s)
  if [ "${XO_GATE_PEAK:-1}" != 0 ]; then
    rm -f "$logs/peak-$1.mb"
    step_peak "$logs/peak-$1.mb" &
    pk=$!
  fi
  go_par "$1"
  run_step_body "$1"
  rc=$?
  go_par_end
  printf '%s\t=\t%s\tstep\n' "$1" "$(($(date +%s) - t1))" >>"$logs/times.tsv"
  if [ -n "$pk" ]; then
    kill "$pk" 2>/dev/null
    wait "$pk" 2>/dev/null
    mb=$(cat "$logs/peak-$1.mb" 2>/dev/null)
    # a step that ended before its first sample: 0, so its row exists
    mb=${mb:-0}
    if [ -n "$mb" ]; then
      printf '%s\t(peak)\t%s\tmem\n' "$1" "$mb" >>"$logs/times.tsv"
      echo "gate.sh: $1 peak $mb MB resident (its process tree, ${XO_GATE_PEAK_S:-5} s samples)"
    fi
  fi
  return $rc
}
run_step_body() {
  case $1 in
  selftest-*)
    # scripts/lead/gate_failfast_test.sh's steps (XO_GATE_SELFTEST=1):
    # fail after 2 s, sleep 60 s, or pass at once
    case $1 in
    selftest-fail) sleep 2; failed=1; echo "selftest-fail: FAIL (on purpose)" ;;
    selftest-sleep)
      echo '--- PASS: TestSelf/first (0.01s)' >"$logs/$1.txt"
      # XO_GATE_SELFTEST_SLEEP_S (default 60, past every case's failing
      # step): the heartbeat case needs only two beats (task #1545)
      sleep "${XO_GATE_SELFTEST_SLEEP_S:-60}"; echo "selftest-sleep: ok" ;;
    selftest-busy)
      # CPU for XO_GATE_SELFTEST_BUSY_S (14) s with no new log line: its
      # beats are not idle. gate_failfast_test.sh gives 30: under load the
      # first 5 s beat came at 9 s, the step ended at 14 s with one beat,
      # and "no new lines since the last beat" never printed (task #1633)
      echo '--- PASS: TestSelf/first (0.01s)' >"$logs/$1.txt"
      e=$((SECONDS + ${XO_GATE_SELFTEST_BUSY_S:-14})); while [ "$SECONDS" -lt "$e" ]; do :; done
      echo "selftest-busy: ok" ;;
    selftest-json)
      # a go test -json step: STEP.json grows while STEP.txt is written
      # only at its end (pkg_test)
      echo '{"Time":"2026-11-19T00:00:00Z","Action":"pass","Package":"x","Test":"TestJ/first","Elapsed":0.1}' >"$logs/$1.json"
      sleep 7; echo '{"Time":"2026-11-19T00:00:07Z","Action":"pass","Package":"x","Test":"TestJ/second","Elapsed":0.1}' >>"$logs/$1.json"
      sleep 8; echo "selftest-json: ok" ;;
    selftest-mem)
      # about 300 MB resident for 6 s (step_peak's case in
      # gate_failfast_test.sh): random bytes, which macOS cannot compress
      # under memory pressure as it did 300 MB of one byte
      python3 -c 'import os, time; b = os.urandom(300 << 20); time.sleep(6)'
      echo "selftest-mem: ok" ;;
    selftest-tmp)
      # a step's scratch left behind: the gate's end deletes it
      d=$(mktemp -d "$gt/xo-gate-selftest.XXXXXX") && echo x >"$d/out"
      echo "selftest-tmp: ok ($d)" ;;
    *) echo "$1: ok" ;;
    esac ;;
  short)
    # -p and -parallel capped (2026-11-07): uncapped, -short's parallel
    # packages and tests passed 16 GB on the Mac (six packages at once,
    # each with parallel xo builds); XO_SHORT_P and XO_SHORT_PARALLEL set them
    go test -short -count=1 -p="${XO_SHORT_P:-2}" -parallel="${XO_SHORT_PARALLEL:-4}" $(go list ./... | grep -v /runs/) >"$logs/short.txt" 2>&1
    # gate_go_fails names them in the kept log, and counts a package that
    # failed with no --- FAIL line (a timeout, a panic; task #1520)
    gate_go_fails "$logs/short.txt" >"$logs/short.fails"
    nf=$(head -1 "$logs/short.fails")
    [ "$nf" -gt 0 ] && failed=1
    echo "short fails: $nf"
    tail -n +2 "$logs/short.fails" | sed 's/^/short: /' ;;
  riscv64)
    # linux/riscv64 under qemu-user (task #2172): scripts/lead/riscv64-tier.sh,
    # std/native's test modules (LLVM) and scripts/riscv64-sample.txt's
    # goldens built with --backend=llvm and the native --backend=riscv64
    # (decision 0645). Since the full tier paused on 2026-11-22 no schedule
    # ran it, and nothing had built with the native backend since
    # 2026-12-03. It needs the host's /work/riscv64
    # (scripts/riscv64-toolchain.sh: hosts 2 and 4, and offload-gate.sh
    # leases only those for it); elsewhere the step fails, so a gate sent
    # to another host is seen, not passed with nothing run.
    if [ ! -x /work/riscv64/qemu/usr/bin/qemu-riscv64 ] || [ ! -d /work/riscv64/sysroot ]; then
      failed=1; echo "riscv64: FAIL: no /work/riscv64 on this host (scripts/riscv64-toolchain.sh; hosts 2 and 4 have it)"
    elif bash scripts/lead/riscv64-tier.sh "$wt" >"$logs/riscv64.txt" 2>&1; then
      tail -1 "$logs/riscv64.txt"
    else
      failed=1; echo "riscv64: FAIL"
      grep -E -A9 ': (FAIL|BUILD FAILED)' "$logs/riscv64.txt" | head -150 | cut -c1-240; tail -1 "$logs/riscv64.txt"
    fi ;;
  sepcomp)
    # the tests every other step skips because it builds whole program
    # (task #2134, from #2130: no gate ran them, and since the full tier
    # paused on 2026-11-22 no schedule either): the backend cache on,
    # XO_TEST_SEPCOMP=1, and the offload host's XO_SEPCOMP_BG=0 lifted, as
    # a user's build has them. No area skip: the step is the list.
    sct=$(sepcomp_tests)
    if [ -z "$sct" ]; then
      echo "sepcomp: scripts/gatelib/sepcomp-tests.txt lists no test"; failed=1
    else
      echo "sepcomp: $(echo "$sct" | tr '|' '\n' | grep -c .) tests, backend cache on"
      scbg=${XO_SEPCOMP_BG-}; scbgset=${XO_SEPCOMP_BG+1}; unset XO_SEPCOMP_BG
      XO_BACKEND_CACHE=on XO_TEST_SEPCOMP=1 FULL_NAMED=$sct full sepcomp ./internal/arm64 -run "^($sct)\$"
      [ -n "$scbgset" ] && export XO_SEPCOMP_BG=$scbg
    fi ;;
  arm64)
    sk=$(gate_skip internal/arm64)
    [ -s "$logs/internal-arm64-areas.txt" ] && echo "arm64 areas: $(cat "$logs/internal-arm64-areas.txt")"
    if bin_select_ok; then
      # decision 0657: the goldens whose arm64 binaries differ, selected
      # while the package's other tests run
      ( bin_select arm64 >"$logs/arm64-binsel.txt.tmp" 2>>"$logs/bin-select-base-arm64.txt"; mv "$logs/arm64-binsel.txt.tmp" "$logs/arm64-binsel.txt" ) &
      bpid=$!
      presk="^($arm64_sel_tests)\$"
      [ -n "$sk" ] && presk="^($arm64_sel_tests|${sk#^(}"
      full arm64 ./internal/arm64 -skip "$presk"
      wait "$bpid"
      asel=$(cat "$logs/arm64-binsel.txt" 2>/dev/null); [ -n "$asel" ] || asel=all
      echo "arm64 goldens: $(cat "$logs/bin-select-arm64.txt" 2>/dev/null)"
      asel=${XO_GATE_ARM64_GOLDENS:-$asel}
      case $asel in
        all) full arm64sel ./internal/arm64 -run "^($arm64_sel_tests)\$" ${sk:+-skip "$sk"} ;;
        *) XO_ARM64_GOLDENS=$asel full arm64sel ./internal/arm64 -run "^($arm64_sel_tests)\$" ${sk:+-skip "$sk"} ;;
      esac
      # what ran, so a selection that matched no golden shows
      echo "arm64 golden subtests: $(grep -c -E -- '--- PASS: Test[A-Za-z]+/[^ ]+' "$logs/arm64sel.txt") passed, $(grep -c -E -- '--- FAIL: Test[A-Za-z]+/[^ ]+' "$logs/arm64sel.txt") failed, $(grep -c -E -- '--- SKIP: Test[A-Za-z]+/[^ ]+' "$logs/arm64sel.txt") skipped"
    elif arm64_select_ok; then
      # the tests that build every golden run after the others, on the
      # llvm step's selection (arm64_goldens)
      presk="^($arm64_sel_tests)\$"
      [ -n "$sk" ] && presk="^($arm64_sel_tests|${sk#^(}"
      full arm64 ./internal/arm64 -skip "$presk"
      asel=${XO_GATE_ARM64_GOLDENS:-$(arm64_goldens)}
      echo "arm64 goldens: $asel"
      case $asel in
        all) full arm64sel ./internal/arm64 -run "^($arm64_sel_tests)\$" ${sk:+-skip "$sk"} ;;
        *) XO_ARM64_GOLDENS=$asel full arm64sel ./internal/arm64 -run "^($arm64_sel_tests)\$" ${sk:+-skip "$sk"} ;;
      esac
    else
      # XO_GATE_ARM64_PART (task #1811, a release tier's arm64 in two
      # leases): "own" runs only the tests of XO_GATE_ARM64_OWN (an
      # alternation; TestModuleCheckAuto, 47 of the step's 54 minutes in
      # the 0.60.0 release run), "rest" the package without them, and
      # "rest-K/N" (task #1845, public CI's 4-core runners: one arm64 job
      # passed go test's 2 h timeout) every Nth of the rest's top-level
      # tests by weight (arm64_rest_shard). TestModuleCheckAuto's
      # own programs split with XO_CHKAUTO_SHARD=K/N in the environment.
      own=${XO_GATE_ARM64_OWN:-TestModuleCheckAuto}
      case ${XO_GATE_ARM64_PART:-} in
        own) arm64_own "$own" "$sk" ;;
        rest)
          if [ -n "$sk" ]; then full arm64 ./internal/arm64 -skip "^($own|${sk#^(}"
          else full arm64 ./internal/arm64 -skip "^($own)\$"; fi ;;
        rest-*)
          if ! names=$(arm64_rest_shard "${XO_GATE_ARM64_PART#rest-}" "$own"); then
            echo "arm64: $names"; failed=1
          else
            echo "arm64 rest shard ${XO_GATE_ARM64_PART#rest-}: $(echo "$names" | tr '|' '\n' | grep -c .) tests"
            # the ARM64_SPREAD tests take this shard's share of their
            # programs (task #2070)
            export XO_FCACHE_SHARD=${XO_GATE_ARM64_PART#rest-}
            full arm64 ./internal/arm64 -run "^($names)\$" ${sk:+-skip "$sk"}
            unset XO_FCACHE_SHARD
          fi ;;
        *) full arm64 ./internal/arm64 ${sk:+-skip "$sk"} ;;
      esac
    fi ;;
  llvm) llvm_step ;;
  irmanifest)
    # HEAD's IR manifest alone, into the cache (scripts/lead/irman.sh
    # runs it for main's commits and shares the file with every host)
    ir_cache_setup
    hm="$cache/$(git rev-parse HEAD)-$mcode.txt"
    # skipped, not failed, when the disk is short (lead, 2026-11-15: under
    # XO_GATE_IRMAN_MIN_GB, default 25, free after offload.sh's prune)
    irfree=$(ir_free_gb .)
    if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
      echo "irmanifest: FAIL (uncommitted changes: a manifest is kept by commit)"; failed=1
    elif [ -n "$irfree" ] && [ "$irfree" -lt "${XO_GATE_IRMAN_MIN_GB:-25}" ]; then
      echo "irmanifest: skipped: $irfree GB free here, under ${XO_GATE_IRMAN_MIN_GB:-25}"
    elif [ -s "$hm" ] || {
      # at ir_jobs' full count and not niced, so it finishes (lead,
      # 2026-11-15: niced at half width on a shared host 3 it took over 5
      # times test1's 277 s; irman.sh runs it on host 2 and limits how
      # often instead); its wall and CPU time are logged for irman.sh
      irj=${XO_GATE_IR_PARALLEL:-$(ir_jobs)}
      # this shell's own and its waited children's CPU ticks (its PID read
      # here: inside $( ) BASHPID names the substitution's subshell)
      me=$BASHPID
      t0=$(date +%s); c0=$(awk '{print $14 + $15 + $16 + $17}' /proc/$me/stat 2>/dev/null)
      XO_GATE_IR_NICE=0 ir_head_manifest "$hm.tmp$$" "$irj" "${hm%.txt}.deps.tmp$$" && mv "${hm%.txt}.deps.tmp$$" "${hm%.txt}.deps" && mv "$hm.tmp$$" "$hm" &&
        echo "irmanifest: built in $(($(date +%s) - t0)) s wall, $(( ($(awk '{print $14 + $15 + $16 + $17}' /proc/$me/stat 2>/dev/null || echo 0) - ${c0:-0}) / $(getconf CLK_TCK) )) s CPU, -parallel $irj"
    }; then
      echo "irmanifest: $hm ($(wc -l <"$hm" | tr -d ' ') goldens)"
    else
      rm -f "$hm.tmp$$" "${hm%.txt}.deps.tmp$$"; echo "irmanifest: FAIL ($logs/llvm-ir-head.txt)"; failed=1
    fi ;;
  corpora)
    if std_change; then
      # the native-against-Go differential tests of internal/llvm
      # (TestTimeDiff, TestNumDiff, TestJSONTextDiff, ...: lead,
      # 2026-10-24: 7822046d4 made the Go backend's RFC 3339 parse strict,
      # passed its gate, and TestTimeDiff, a -short test the gate never
      # ran, kept main red for 1 h 30 min)
      # -timeout 20m (later than full's 120m, so it wins): the step takes
      # 161 s on the second host, and a hang prints its stacks at 20 min
      # instead of holding a host for two hours (lead, 2026-11-07:
      # TestHTTP1ParseDiff hung at afb174dc1 and three agents chased the
      # wrong cause for 1 h 30 min before a stack named it)
      # its -parallel comes from step-mem.txt's corpora line (go_par, task
      # #2247; lead msg #1630: go's default ran 18 at once on host 2, near
      # 15 GB)
      full diffs ./internal/llvm -run 'Diff$' -timeout 20m
    else
      echo "corpora: skipped (no std module changed)"
    fi ;;
  cmd)
    sk=$(gate_skip cmd/xo)
    [ -s "$logs/cmd-xo-areas.txt" ] && echo "cmd areas: $(cat "$logs/cmd-xo-areas.txt")"
    full cmd ./cmd/xo ${sk:+-skip "$sk"} ;;
  fuzz)
    # the private-module probes only, at their default counts, non -short:
    # they skip under -short. The head, response and URL harnesses are
    # Go-reference properties in std/native/llrt since task #1539 (their
    # module's tests run them); the smuggling probe stays.
    full fuzz ./internal/stdtest -run '^TestHttpSmuggle$' ;;
  devllvm)
    # the LLVM dev goldens (#154); TestDevGoldensLLVM skips without clang,
    # which every linux host has
    # XO_GATE_DEVLLVM_RUN=REGEXP: only those programs (a rerun of failures)
    # XO_GATE_DEVLLVM_SHARD=K/N: shard K of devllvm-shards.txt; with
    # XO_GATE_GOLDEN_TRACE, the programs of the changed functions
    # (devllvm_select, task #1170)
    dr='^TestDevGoldensLLVM$'
    if ! dsel=$(devllvm_select); then
      echo "devllvm: FAIL ($(cat "$logs/devllvm-select.txt"))"; failed=1
    elif [ "$dsel" = none ]; then
      echo "devllvm: skipped: $(cat "$logs/devllvm-select.txt")"
    else
      [ -n "$dsel" ] && dr="$dr/$dsel"
      # a push's gate builds against std's LLVM objects (devllvm_sep_on)
      dsep=""
      devllvm_sep_on "$gt/devllvm-bc" && dsep=1
      echo "devllvm: $(cat "$logs/devllvm-select.txt"); XO_SEPCOMP_LLVM=${XO_SEPCOMP_LLVM:-0} XO_BACKEND_CACHE=${XO_BACKEND_CACHE:-}"
      full devllvm ./internal/devgoldens -run "$dr"
      if [ -n "$dsep" ]; then devllvm_sep_off; rm -rf "${gt:?}/devllvm-bc"; fi
    fi ;;
  corpora-all)
    # every corpus of internal/stdtest on every backend, non -short (under
    # -short the corpora run the host backend alone). 10 min 32 s measured
    # 2026-10-26, mostly the LLVM corpora's clang links.
    # XO_GATE_CORPORA_PARALLEL=N caps go test -parallel (task #525: tier
    # 926's Mac step ran 11,459 s of subtests in 404 s, about 28 cores at
    # once; the tier sets 12, lead 2026-11-22); unset, go's default.
    cpar=${XO_GATE_CORPORA_PARALLEL:-}
    case $cpar in '' ) ;; *[!0-9]* | 0) echo "gate.sh: XO_GATE_CORPORA_PARALLEL=$cpar is not a positive number"; failed=1; return ;; esac
    # the Go backend's corpora skipped: std needs no Go half (decision
    # 0746 stage 1, task #732)
    full corpora ./internal/stdtest -run '^TestStdCorpora$' -skip '^TestStdCorpora$/^go$' ${cpar:+-parallel "$cpar"} ;;
  corpuscheck)
    # stdcorpus -check: every committed corpus against its generator, so a
    # change to Go, an oracle or a generator shows (lead, 2026-11-15: a
    # check that always reports stale hides real drift). 26 s and 1.8 GB
    # on the Mac, 2026-11-15 (generators run one at a time). The oracles
    # read their Go modules from the module cache (GOPROXY=off), so the
    # step runs where they are: the Mac's tier steps.
    # gatelib.sh gate_corpus_run: on the Mac in heavy.sh's bulk class with
    # HEAVY_DARWIN=1, whatever class the gate runs in (lead, 2026-11-16)
    if gate_corpus_run "$logs/corpuscheck.txt"; then
      echo "corpuscheck: every corpus is current"
    else
      failed=1
      echo "corpuscheck: FAIL: a corpus differs from its generator ($logs/corpuscheck.txt)"
      grep -E 'stale|panic|error' "$logs/corpuscheck.txt" | head -8
    fi ;;
  alloff)
    off=$(sed -n '/^pub fn passes()/,/^}/p' compiler/arm64/passes.xo | grep -o '"[a-z0-9_]*"' | tr -d '"' | sed 's/^/-/' | paste -sd, -)
    XO_PASSES=$off full alloff ./internal/arm64 -run '^TestGoldenRun$' ;;
  fp)
    tmp=$(mktemp -d "$gt/xo-gate-fp.XXXXXX")
    cp bin/xo "$tmp/seed"
    # bin/xo was just built from this tree, so it is s1 (one build less)
    if XO_BOOTSTRAP_SEED_IS_S1=1 scripts/bootstrap-xo.sh "$tmp/seed" "$tmp/out" >"$logs/fp.txt" 2>&1; then
      echo "fp: $(tail -1 "$logs/fp.txt")"
    else
      failed=1
      # the bootstrap's own logs, before the cleanup below deletes them (an
      # s3 failure on 2026-11-03 left only "see .../out/log.txt", and three
      # reruns passed); XO_GATE_FP_KEEP=1 keeps the whole output (s2 and
      # s3 with their assembly for scripts/identity, a few GB)
      for f in log.txt times.txt hello.txt; do
        [ -f "$tmp/out/$f" ] && cp "$tmp/out/$f" "$logs/fp-$f"
      done
      echo "fp: FAIL ($logs/fp.txt, $logs/fp-log.txt)"
      if [ "${XO_GATE_FP_KEEP:-}" = 1 ]; then
        mv "$tmp/out" "$logs/fp-out" && echo "fp: output kept in $logs/fp-out"
      fi
    fi
    rm -rf "$tmp" ;;
  warm)
    base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
    pw=$(mktemp -d "$gt/xo-gate-warm.XXXXXX")
    if git worktree add -q --detach "$pw/tree" "$base" >"$logs/warm-base.txt" 2>&1 &&
      (cd "$pw/tree" && go run ./scripts/xobuild) >>"$logs/warm-base.txt" 2>&1; then
      XO_TEST_WARM_XO=$pw/tree/bin/xo full warm-across ./internal/arm64 -run '^TestFrontCacheAcrossPrograms$'
      XO_BACKEND_CACHE=verify full warm-verify ./internal/arm64 -run '^TestGoldenRun$'
    else
      failed=1
      echo "warm: the base's xo did not build ($logs/warm-base.txt)"
    fi
    git worktree remove --force "$pw/tree" >/dev/null 2>&1
    rm -rf "${pw:?}" ;;
  chkcache)
    XO_CHKCACHE_SLOW=$(chkcache_slow) XO_WARMSEQ_KEEP=$gate_keep/chkcache-keep full chkcache ./internal/arm64 -run '^TestModuleCheckAuto(Generic|Zones|Kernel|KernelUnknown)?$' ;;
  warmseq)
    XO_WARMSEQ_KEEP=$gate_keep/warmseq-keep full warmseq ./internal/arm64 -run '^(TestWarmBuildSequence|TestFrontCacheVerifyAcrossPrograms|TestWarmHelperOrder)$' ;;
  stdwasm)
    # every std test module under `xo test --backend=wasm` (decision 0610),
    # Node's WASI as the runner: a module passes when its summary line is
    # ok (its listed wasm skips name their reasons there); for the lead's
    # tier, about 4 minutes on host 2 (2026-11-11)
    if ! command -v node >/dev/null 2>&1; then
      failed=1; echo "stdwasm: FAIL (node not found: the wasm test modules run under Node's WASI)"
    else
      : >"$logs/stdwasm.txt"
      bad=0; nmod=0
      for m in $(find std -name '*_test.xo' | sed 's#^std/##; s#_test\.xo$##' | sort); do
        nmod=$((nmod + 1))
        stdwasm_one "$m" "$logs/stdwasm.txt" || bad=$((bad + 1))
      done
      [ "$bad" -gt 0 ] && failed=1
      echo "stdwasm: $((nmod - bad)) of $nmod std test modules ok on wasm ($logs/stdwasm.txt)"
    fi ;;
  esac
}
# stdcov (prove_stdcov, a proving check since #140: a std change adding
# a pub declaration requires it): internal/repotest's TestStdAPICovered with the resolved
# sweep (stdcoverage.Sweep: `xo dev edges --own` of every program and the
# std graph once a bindings value), so a std declaration counts as covered
# only when a call resolves to it (owner, 2026-11-11). Not a few minutes:
# about an hour in tier 69 (NumCPU jobs, 32 GB peak on a 24 GB Mac beside
# selfbuild gates); with XO_STDCOV_JOBS (default 2) 417 s alone on host 2
# (18 CPUs, 2026-11-12), host memory 19.2 GB at the start to a 22.9 GB
# peak, so about 4 GB its own. Not in the fast set: it runs when named and
# in the 8-hourly tier, never by path.
# the checks after the named steps, by path
after_steps() {
  # a selftest case runs no xo, so none of the checks by path either: in
  # a tree with an uncommitted std change each case ran stdstore and
  # stdmods for real, about 60 s a case (task #1266, 2026-12-04)
  if [ "$gate_nobuild" = 1 ]; then echo "checks by path skipped (XO_GATE_SELFTEST_NOBUILD=1)"; return 0; fi
  ir_first_wait after
  if [ "$chkcache_ran" = 0 ] && [ "${XO_GATE_CHKCACHE:-1}" != 0 ] && check_change; then
    XO_CHKCACHE_SLOW=$(chkcache_slow) XO_WARMSEQ_KEEP=$gate_keep/chkcache-keep full chkcache ./internal/arm64 -run '^TestModuleCheckAuto(Generic|Zones|Kernel|KernelUnknown)?$'
  elif [ "$chkcache_ran" = 0 ] && [ "${XO_GATE_CHKCACHE:-1}" != 0 ] && [ "$(chkcache_slow)" = 1 ]; then
    # a std/sqlite change outside check_change: the slow goldens alone
    XO_CHKCACHE_SLOW=1 XO_WARMSEQ_KEEP=$gate_keep/chkcache-keep full chkcache ./internal/arm64 -run '^TestModuleCheckAuto$/^programs$/^native_sqlite(_file|_math)?$'
  fi
  if [ "$warmseq_ran" = 0 ] && [ "${XO_GATE_WARMSEQ:-1}" != 0 ] && warmseq_change; then
    XO_WARMSEQ_KEEP=$gate_keep/warmseq-keep full warmseq ./internal/arm64 -run '^(TestWarmBuildSequence|TestFrontCacheVerifyAcrossPrograms|TestWarmHelperOrder)$'
  fi
  if [ "${XO_GATE_SCALE:-1}" != 0 ] && scale_change; then
    full scale ./internal/arm64 -run '^TestSwitch65535Arms$'
  fi
  if [ "${XO_GATE_CACHE:-1}" != 0 ] && cache_change; then
    full caches ./internal/arm64 -run 'Cache|BinCache'
  fi
  if [ "${XO_GATE_STDSTORE:-1}" != 0 ] && stdstore_change; then
    full stdstore ./internal/arm64 -run '^TestStdStoreBuilds$'
  fi
  pre_ran clihelp || { [ "${XO_GATE_HELP:-1}" != 0 ] && help_change && full clihelp ./cmd/xo -run '^TestCLIHelp$'; }
  if [ "${XO_GATE_RACE:-1}" != 0 ] && race_change; then
    full race ./internal/llvm -run '^TestRaceSyncTable(Arm64)?$'
  fi
  local sm
  if [ "${XO_GATE_STDMODS:-1}" != 0 ] && sm=$(std_mods) && [ -n "$sm" ]; then
    local st=$SECONDS
    full stdmods ./internal/stdtest -run "$sm"
    # a time budget (task #1520): about 120 s for all 164 modules on host 2
    # (2026-12-05, 4 jobs); past XO_GATE_STDMODS_WARN_S a module's tests
    # grew or the host is crowded. A warning: it fails nothing
    if [ $((SECONDS - st)) -gt "${XO_GATE_STDMODS_WARN_S:-300}" ]; then
      echo "stdmods: WARNING took $((SECONDS - st)) s, over its ${XO_GATE_STDMODS_WARN_S:-300} s budget (task #1520); the slowest: $(head -3 "$logs/stdmods.slow.txt" 2>/dev/null | tr '\n' ' ')"
    fi
  fi
}
# The proving checks, one function each: a passing one adds its name to
# ran. Serial order (codegen, wasm, cross, selfbuild, seedbuild, fieldgen)
# is the PUSHQ_RAN order.
prove_codegen() {
  local f0=$failed
  failed=0
  # amd64 too (lead, 2026-11-24): its patterns are cross emitted on any
  # host, and ungated they broke twice unseen (task #841's --fn markers;
  # accrange's byte_sum when vec_loops became the default, task #713)
  if "$XO_CLI" dev codegen --backend=arm64,llvm,amd64 test/codegen >"$logs/codegen.txt" 2>&1; then
    echo "codegen: $(tail -1 "$logs/codegen.txt")"
    # Execute the generated programs as well as checking assembly patterns.
    full structsize ./internal/arm64 -run '^TestStructSizeSweep$'
    [ "$failed" = 0 ] && ran="$ran codegen"
  else
    failed=1; echo "codegen: FAIL ($logs/codegen.txt)"
  fi
  [ "$f0" = 1 ] && failed=1
}
prove_wasm() {
  # the goldens the branch touches, and the concurrency, atomics and map
  # sets pushq.sh names
  local g f0
  g=$(echo "$ch" | sed -n 's|^internal/[a-z0-9]*/testdata/golden/\([^/]*\)/.*|\1|p' | sort -u | paste -sd, -)
  # a change to the HTTP runtime adds three server goldens: 017a4113a
  # (task #286) left a fiber switch reachable on wasm in h2_pump, and
  # every wasip2 http golden stopped building with no golden touched
  # (task #492)
  # and the HTTP client and the fiber pool: 1ef3e2529e and 26ccf18abe
  # (llrt hclient.xo, pool.xo) made rt.stack_switch reachable on wasm and
  # 79 goldens (http, grpc, tls, otlp) stopped building (#1881, #1882)
  if echo "$ch" | grep -q -E '^std/native/(http[a-z0-9_]*|llrt/(http|hclient|pool)[a-z0-9_]*)\.xo$'; then
    g="${g:+$g,}http_h2c,http_duplex,http_pipe,http_idle_pings"
  fi
  f0=$failed; failed=0
  # XO_GATE_WASM_ALL=1: every golden on both runners (a fix to a wasm
  # regression on main proves itself on the whole suite)
  local w1="${g:+$g,}conc_*,atomic_ops,map_*" w2="${g:+$g,}conc_*,atomic_ops,map_*,file_*,fs_*"
  [ "${XO_GATE_WASM_ALL:-0}" = 1 ] && { w1=; w2=; }
  XO_WASM_GOLDENS="$w1" full wasm ./internal/selfhost -run '^TestSelfhostWasm$'
  # the same goldens and the file ones as wasip2/wasm commands under
  # wasmtime (TestWasmCommandGoldens): the Node runner above runs the
  # preview 1 build, which hid a component-only fd_seek stub until the
  # tier (gotchas/wasip2-p1-call-stubbed-enosys.md; lead, 2026-11-11).
  # The offload hosts keep wasmtime in /work/tools/bin; where it is
  # missing (the Mac) the test would skip, so say so instead
  local wp=$PATH
  [ -d /work/tools/bin ] && wp=/work/tools/bin:$PATH
  if PATH=$wp command -v wasmtime >/dev/null && PATH=$wp command -v wasm-tools >/dev/null; then
    PATH=$wp XO_TEST_WASM_TOOLS=1 XO_WASM_GOLDENS="$w2" full wasmcmd ./internal/selfhost -run '^TestWasmCommandGoldens$'
  else
    echo "wasmcmd: skipped (no wasmtime or wasm-tools here; an offload host runs it)"
  fi
  [ "$failed" = 0 ] && ran="$ran wasm"
  [ "$f0" = 1 ] && failed=1
}
prove_cross() {
  local f0=$failed; failed=0
  full cross ./internal/arm64 -run '^TestAmd64CrossBuilds$'
  [ "$failed" = 0 ] && ran="$ran cross"
  [ "$f0" = 1 ] && failed=1
}
# what compiler/xo builds from: one cold self build with the new xo under
# an 8 GB budget (owner, 2026-11-06: 11a08a448's inliner runaway passed
# 22 GB building xo and reached main, found only when builders failed)
prove_selfbuild() {
  local t1
  t1=$(date +%s)
  # XO_LOCKCHECK=1: a heap region window (decision 0633) that switches
  # fibers stops the build; the release must have run with no thread left
  # in region mode (2026-11-14: a preempted lazy check left the mode on,
  # the release was skipped in 3 of 4 self builds, and one gate's RSS
  # did not show it; gotchas/region-mode-preempted.md)
  if XO_MAX_MEM=8G XO_BACKEND_CACHE=off XO_BIN_CACHE=off XO_WHOLE_BUILD=off XO_LOCKCHECK=1 XO_HEAP_REGION_STATS=1 "$XO_CLI" build --phase-times -o "$logs/selfbuild-xo" ./compiler/xo >"$logs/selfbuild.txt" 2>&1; then
    local rel
    rel=$(grep -m1 '^xo heap region: release' "$logs/selfbuild.txt")
    if [ -z "$rel" ] || ! printf '%s' "$rel" | grep -q ' 0 threads in region mode' || printf '%s' "$rel" | grep -q 'pooled -1 units'; then
      failed=1; echo "selfbuild: FAIL (the heap region release did not run: ${rel:-no release line}; $logs/selfbuild.txt)"
    else
      echo "selfbuild: $(($(date +%s) - t1)) s, $(grep -o 'peak [0-9]* MB' "$logs/selfbuild.txt" | sort -k2 -n | tail -1)"
      # task #911: the self built xo builds a hello world for every target
      # and backend (8dbc65a163 passed selfbuild and codegen, and its xo
      # crashed in compiler/wasm on every wasm build)
      if XO_STD="$PWD/std" scripts/targets-smoke.sh "$logs/selfbuild-xo" "$logs/targets-smoke" >"$logs/targets-smoke.txt" 2>&1; then
        echo "selfbuild: $(tail -1 "$logs/targets-smoke.txt")"; ran="$ran selfbuild"
      else
        failed=1; echo "selfbuild: FAIL (the self built xo's targets smoke; $logs/targets-smoke.txt):"; grep -A3 'FAIL' "$logs/targets-smoke.txt" | head -12
      fi
      rm -rf "$logs/targets-smoke"
    fi
  else
    failed=1; echo "selfbuild: FAIL ($logs/selfbuild.txt: $(grep -m1 -E 'memory budget|error' "$logs/selfbuild.txt"))"
  fi
  rm -f "$logs/selfbuild-xo"
}
# seedbuild: compiler/xo built by the offload host's seed (XO_SEED,
# which offload-gate-remote.sh exports) under XO_INLINE_STRICT=1, the
# hourly fixed point's s1, with caches of its own so no cached build of
# an ancestor stands in (lead, 2026-11-08: db70f6030 passed its gate,
# whose xo came from the newest cached ancestor, and failed
# XO_INLINE_STRICT from the 0.44 seed on the hosts). The Mac has no
# XO_SEED: run it there with offload-gate.sh WORKTREE seedbuild.
prove_seedbuild() {
  if [ -z "${XO_SEED:-}" ] || [ ! -x "${XO_SEED:-}" ]; then
    failed=1; echo "seedbuild: FAIL (no XO_SEED: it runs on an offload host, ~/xo-lead/agents/offload-gate.sh WORKTREE seedbuild)"
  else
    local t1 sb nolibc
    t1=$(date +%s) sb=$logs/seedbuild nolibc=${XO_NOLIBC:-}
    # as xobuild (internal/xotool hostBackend): xo links with the C
    # library on Linux
    [ "$(uname -s)" = Linux ] && [ -z "$nolibc" ] && nolibc=0
    rm -rf "${sb:?}" && mkdir -p "$sb"
    # first the seed's check of compiler/xo with this std, as xotool
    # CheckXo runs before every build of xo from a seed: it reads all of
    # std/native, the build below only compiler/xo's closure (#57)
    if ! gate_seed_check "$XO_SEED" "$wt" "$logs/seedcheck.txt"; then
      failed=1; echo "seedbuild: FAIL (the seed's check, XO_STD=$wt/std $XO_SEED check compiler/xo: $logs/seedcheck.txt: $(grep -m1 -E ' error |^error|: error' "$logs/seedcheck.txt" || tail -1 "$logs/seedcheck.txt")) with $("$XO_SEED" version 2>/dev/null)"
    elif XO_NOLIBC=$nolibc XO_INLINE_STRICT=1 XO_MAX_MEM=8G XO_BACKEND_CACHE=off XO_BIN_CACHE=off XO_BUILD_DIR="$sb/build" XO_RTOBJ_CACHE="$sb/rtobj" \
      XO_BACKEND_CACHE_DIR="$sb/backend" "$XO_SEED" build --std="$wt/std" -o "$sb/xo" ./compiler/xo >"$logs/seedbuild.txt" 2>&1; then
      echo "seedbuild: $(($(date +%s) - t1)) s with $("$XO_SEED" version 2>/dev/null)"; ran="$ran seedbuild"
    else
      failed=1; echo "seedbuild: FAIL ($logs/seedbuild.txt: $(grep -m1 -E 'XO[0-9]{4}|error|verif|panic' "$logs/seedbuild.txt")) with $("$XO_SEED" version 2>/dev/null)"
    fi
    rm -rf "${sb:?}/build" "${sb:?}/rtobj" "${sb:?}/backend" "${sb:?}/xo"
  fi
}
# a generated block (scripts/gen's output in the runtime) against its
# generator, run by this xo (lead, 2026-11-08: a hand edit of sha3.xo's
# Keccak reached main)
prove_fieldgen() {
  local f0=$failed; failed=0
  full fieldgen ./internal/llvm -run '^TestFieldGeneratorsInSync$'
  if [ "$failed" = 0 ] && ! grep -q -- '--- PASS: TestFieldGeneratorsInSync' "$logs/fieldgen.txt"; then
    failed=1; echo "fieldgen: FAIL (TestFieldGeneratorsInSync did not run: $logs/fieldgen.txt)"
  fi
  [ "$failed" = 0 ] && ran="$ran fieldgen"
  [ "$f0" = 1 ] && failed=1
}
# prove_checkall: `xo check` over every Xo program of the repository,
# test files included, with this xo and the merge base's
# (scripts/checkall.sh: test/, cmd/xo/testdata, internal/*/testdata and
# each std module with tests of its own), failing on an error only this
# xo reports; check only, about a minute a side (lead, 2026-11-15, #54:
# decision 0662's checker change broke std/sql's corpus tests, cmd/xo
# TestCheckFlag's program and the native_sqlite golden, which its gate
# did not check). Required for compiler/check (gatelib
# gate_required_steps).
prove_checkall() {
  local base T
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  T=$(mktemp -d "$gt/xo-gate-checkall.XXXXXX")
  if ! { git worktree add -q --detach "$T/tree" "$base" && (cd "$T/tree" && go run ./scripts/xobuild); } >"$logs/checkall-base.txt" 2>&1 || [ ! -x "$T/tree/bin/xo" ]; then
    failed=1; echo "checkall: FAIL (the merge base's xo did not build: $logs/checkall-base.txt)"
  elif scripts/checkall.sh "$T/tree/bin/xo" "$logs/checkall-base-errors.txt" >>"$logs/checkall.txt" 2>&1 &&
    scripts/checkall.sh "$XO_CLI" "$logs/checkall-head-errors.txt" >>"$logs/checkall.txt" 2>&1; then
    # new = a FILE and CODE reported more often than at the base; a
    # message reworded at the same FILE and CODE is information (#2383)
    scripts/checkall-diff.sh "$logs/checkall-base-errors.txt" "$logs/checkall-head-errors.txt" "$logs/checkall-new.txt" "$logs/checkall-reworded.txt"
    if [ -s "$logs/checkall-reworded.txt" ]; then
      echo "checkall: $(wc -l <"$logs/checkall-reworded.txt" | tr -d ' ') messages reworded, same file and code (not new): $logs/checkall-reworded.txt"
      head -10 "$logs/checkall-reworded.txt" | cut -c1-200
    fi
    if [ -s "$logs/checkall-new.txt" ]; then
      failed=1; echo "checkall: FAIL ($(wc -l <"$logs/checkall-new.txt" | tr -d ' ') errors the merge base's xo does not report: $logs/checkall-new.txt)"
      head -10 "$logs/checkall-new.txt" | cut -c1-200
    else
      echo "checkall: ok ($(tail -1 "$logs/checkall.txt"); none new)"; ran="$ran checkall"
    fi
  else
    failed=1; echo "checkall: FAIL ($logs/checkall.txt)"
  fi
  git worktree remove --force "$T/tree" >/dev/null 2>&1; rm -rf "${T:?}"
}
# the compiler's own xo tests (compiler/..._test.xo) with this xo (lead,
# 2026-11-12: a parser change broke compiler/parser's test, which only
# hourly.sh ran); a few seconds
# (no --count=1 since #251: xo's run cache keys on what each test build
# read, so an unchanged package replays)
# xounitoff: `xo test` of compiler/macho and compiler/wasm, the ones the
# change touches (both when none can be told), the compiler packages
# outside xo's closure (#826)
prove_xounitoff() {
  local dirs d bad=""
  base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  dirs=$({ git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -oE '^compiler/(macho|wasm)/' | sort -u | sed 's#/$##')
  [ -n "$dirs" ] || dirs="compiler/macho compiler/wasm"
  : >"$logs/xounitoff.txt"
  for d in $dirs; do
    "$XO_CLI" test --count=1 "$d" >>"$logs/xounitoff.txt" 2>&1 || bad="$bad $d"
  done
  if [ -z "$bad" ]; then
    echo "xounitoff: $(echo $dirs): $(tail -1 "$logs/xounitoff.txt")"; ran="$ran xounitoff"
  else
    failed=1; echo "xounitoff: FAIL in$bad ($logs/xounitoff.txt: $(grep -m1 -- '--- FAIL' "$logs/xounitoff.txt"))"
  fi
}
prove_xounit() {
  if "$XO_CLI" test compiler/... >"$logs/xounit.txt" 2>&1; then
    echo "xounit: $(tail -1 "$logs/xounit.txt")"; ran="$ran xounit"
  else
    failed=1; echo "xounit: FAIL ($logs/xounit.txt: $(grep -m1 -- '--- FAIL' "$logs/xounit.txt"))"
  fi
}
# The checks of scripts/gatelib/gate-needs.txt (#140): each one test run
# that proves the row's kind of change, named in PUSHQ_RAN when it passes.
# prove_go NAME PKG [go test args]: one such run through full()
prove_go() {
  local n=$1 f0=$failed; failed=0
  full "$@"
  [ "$failed" = 0 ] && ran="$ran $n"
  [ "$f0" = 1 ] && failed=1
}
prove_clihelp() { prove_go clihelp ./cmd/xo -run '^TestCLIHelp$'; }
# the property and fuzz tests of cmd/xo (TestProperty*), which the test
# world's fault exit and compiler/ssa/testmode feed (task #2384: #2339's
# gate ran none and property expect failures stopped shrinking)
prove_proptests() { prove_go proptests ./cmd/xo -run '^TestProperty'; }
# cmd/xo's vet tests (TestVet*), whose programs the checker must accept
# (2026-12-17: df54036f15's XO0209 change broke TestVetSelfRecursion unseen)
prove_vettests() { prove_go vettests ./cmd/xo -run '^TestVet'; }
prove_goldenasm() { prove_go goldenasm ./internal/arm64 -run '^TestGoldenAsm$'; }
# the conc_ goldens as a second level: inside the first level's parentheses
# go test never ran them (#249, TestGateRunPatterns)
prove_tsanmaps() { prove_go tsanmaps ./internal/llvm -run '^(TestTSanSharedMaps|TestGolden)$/^(map_log=|conc_)'; }
prove_stdobj() { prove_go stdobj ./internal/arm64 -run '^(TestStdRecordIdentity|TestStdTreesRebuild)$'; }
prove_vetcost() { prove_go vetcost ./cmd/xo -run '^TestVetCostStd$'; }
# cmdtests (task #2487): every Test function in a cmd/xo test file the
# change adds or changes, run on this (Linux) host with -count=1 and no
# -short. dd54dfc2fb's TestBenchWasmMode passed on the Mac and failed on
# every Linux host (noexec /dev/shm); its gate ran no cmd/xo step.
prove_cmdtests() {
  local sfb files names f0=$failed
  sfb=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  files=$({ git diff --name-only --diff-filter=AM "$sfb" HEAD; git status --porcelain | cut -c4-; } | sort -u | grep -E '^cmd/xo/[^/]+_test\.go$')
  names=$(for f in $files; do [ -f "$f" ] && grep -hoE '^func (Test[A-Za-z0-9_]+)\(t \*testing\.T\)' "$f" | sed -E 's/^func (Test[A-Za-z0-9_]+).*/\1/'; done | sort -u | paste -sd'|' -)
  if [ -z "$names" ]; then echo "cmdtests: no Test function in the changed cmd/xo test files"; ran="$ran cmdtests"; return; fi
  failed=0
  full cmdtests ./cmd/xo -count=1 -run "^($names)\$"
  [ "$failed" = 0 ] && ran="$ran cmdtests"
  [ "$f0" = 1 ] && failed=1
}
# evalstages (task #2460): the release eval stages (test/release-eval/NN-*)
# a change reaches, a stage's own files or a std module one of its .xo
# files uses (`use std/NAME`, std/NAME.xo or std/NAME/), run against this
# tree's xo as the releaseeval step runs them. 27d368ebcf changed
# std/cbor's duplicate key text and stage 33's comparison failed only at
# the 0.65.0 release eval. No stage reached: a pass that says so.
prove_evalstages() {
  local sfb ch d s n m stages=""
  sfb=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  ch=$({ git diff --name-only "$sfb" HEAD; git status --porcelain | cut -c4-; } | sort -u)
  for d in test/release-eval/[0-9][0-9]-*/; do
    s=$(basename "$d"); n=${s%%-*}
    if printf '%s\n' "$ch" | grep -q "^test/release-eval/$s/"; then stages="$stages $n"; continue; fi
    for m in $(grep -rhoE '^use std/[a-z0-9_]+' "$d" --include='*.xo' | sed 's#^use ##' | sort -u); do
      if printf '%s\n' "$ch" | grep -qE "^$m(\.xo|/)"; then stages="$stages $n"; break; fi
    done
  done
  if [ -z "$stages" ]; then echo "evalstages: no release eval stage uses a changed path"; ran="$ran evalstages"; return; fi
  # shellcheck disable=SC2086 # the stage list is words
  if env -u XO_BACKEND_CACHE -u XO_INLINE_STRICT XO_CLI="$wt/bin/xo" bash scripts/release-eval.sh --out "$logs/evalstages" $stages >"$logs/evalstages.txt" 2>&1; then
    echo "evalstages: pass (stages$stages)"; ran="$ran evalstages"
  else
    failed=1; echo "evalstages: FAIL (stages$stages; $logs/evalstages.txt)"
    sed -n '/^release-eval: summary/,$p' "$logs/evalstages.txt" | head -40
    grep -h -E -A4 '^ *FAIL' "$logs"/evalstages/*.log 2>/dev/null | cut -c1-400 | head -40
  fi
}
# a module field, XO_* read or file system read the cache keys must
# classify (#1115: pushq's fast checks were the first to run it)
prove_inputs() { prove_go inputs ./internal/xotool -run '^TestCodegenInputsClassified$'; }
# the tests that compare a fault's whole standard error (#1066,
# gotchas/new-stderr-line-breaks-exact-stderr-tests.md); the darwin-only
# ones (TestStdDebugMap, TestStdHalfTools, TestReleaseTracebackDebugInfo)
# skip on a linux host
prove_tracebacks() {
  local f0=$failed; failed=0
  full tracebacks ./internal/arm64 -run '^(TestTraceback[A-Za-z]*|TestCrashFileFault|TestStdDebugMap|TestStdHalfTools)$'
  full tracebacks-cmd ./cmd/xo -run '^TestReleaseTracebackDebugInfo$'
  [ "$failed" = 0 ] && ran="$ran tracebacks"
  [ "$f0" = 1 ] && failed=1
}
# cmd/xo's record and replay tests, without -short (they skip under it):
# the trace's effects and its end's exit code on the native backend, and
# TestRecordReplayNativeExitCode on native and llvm (#2328: cfae0b486f
# moved main's status into the runtime entry, which ended a failing main's
# recording with code 0, and no gate step ran these, #2327)
prove_record() { prove_go record ./cmd/xo -run '^TestRecordReplay'; }
# stdcov fails only on what the change adds: an uncovered declaration main
# already has is a note (gatelib.sh gate_stdcov_blame; lead, 2026-11-16,
# main red with 80 entries stopped every std push)
# targetbr (#362): internal/repotest's TestTargetBranchesExercised and
# TestWasmNativeOnlyGuarded with the target branch sweep (every golden's
# `xo dev edges --own` per lane target, XO_STDCOV_JOBS at once; about 15 s
# with 8 jobs on the Mac, 2026-12-01)
# darwin (task #2164): scripts/gatelib/darwin-step.sh on the Mac (xobuild,
# the near build smoke against the base's std, cmd/xo's darwin memory
# tests). On a linux host it is not run and not named in PUSHQ_RAN, so
# pushq asks for it: run the script on the Mac under heavy.sh and name it
# with PUSHQ_RAN_HAND="darwin: JOB" (#2161 and #2163 passed every linux
# gate)
prove_darwin() {
  if [ "$(uname -s)" != Darwin ]; then
    echo "darwin: not run on this $(uname -s) host: on the Mac, HEAVY_CLASS=gate heavy.sh NAME bash WORKTREE/scripts/gatelib/darwin-step.sh WORKTREE, then PUSHQ_RAN_HAND=\"darwin: NAME\""
    return 0
  fi
  local f0=$failed
  failed=0
  if bash scripts/gatelib/darwin-step.sh "$PWD" "${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}" > "$logs/darwin.txt" 2>&1; then
    echo "darwin: pass ($(tail -1 "$logs/darwin.txt"))"
    ran="$ran darwin"
  else
    failed=1
    echo "darwin: FAIL ($logs/darwin.txt: $(tail -1 "$logs/darwin.txt"))"
  fi
  [ "$f0" = 1 ] && failed=1
}
# amd64 (task #2440): a change to the x86 emitter (compiler/arm64/x86*.xo)
# runs the amd64 goldens, which no arm64 step executes: d3c076fae6 passed
# a full arm64 gate and miscompiled linux/amd64. They run on the amd64
# host through amd64-run.sh (offload-amd64.sh builds each golden with the
# amd64 backend and runs scripts/golden-run.sh; internal/arm64's
# TestGoldenRun skips off arm64), so here a note, as darwin's off the Mac
prove_amd64() {
  echo "amd64: not run in a gate: on the Mac, ~/xo-lead/agents/amd64-run.sh REV NAME all (every amd64 golden on the amd64 host, REV committed), then PUSHQ_RAN_HAND=\"amd64: NAME\""
  return 0
}
prove_targetbr() {
  local f0=$failed
  failed=0
  XO_TARGETBR_SWEEP=1 XO_STDCOV_JOBS=${XO_STDCOV_JOBS:-8} full targetbr ./internal/repotest -run '^(TestTargetBranchesExercised|TestWasmNativeOnlyGuarded)$'
  [ "$failed" = 0 ] && ran="$ran targetbr"
  [ "$f0" = 1 ] && failed=1
}
# pubtree (task #1815): internal/repotest in a clone of HEAD with the
# paths the public mirror leaves out (scripts/publish-removed.txt) removed,
# with this gate's xo copied in and the repo step's skips, plus the target
# branch sweep; a test reading scripts/lead/ or another removed path fails
# here instead of first in public CI (task #1813). Committed changes only.
# evidence (task #2019): each evidence program directory the change
# touches (gatelib.sh gate_evidence_dirs) builds with the change's xo
# (main.xo), its scripts parse (bash -n), and a Go twin under it (a
# go.mod: a scaling or interop program's Go side) vets and builds; a
# changed stress program also passes internal/stdtest's source rules for
# every stress program (TestStressRssMedians, -short: the shared median
# helper and decision 0717's mark). db134b059b's maphash stress program
# built, landed, and failed only in the long stdtest rotation (task #2435)
prove_evidence() {
  local f0=$failed sfb d m g bad=0 stress=0
  failed=0
  sfb=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  for d in $({ git diff --name-only "$sfb" HEAD; git status --porcelain --untracked-files=all | cut -c4-; } | sort -u | gate_evidence_dirs); do
    [ -d "$d" ] || { echo "evidence $d: removed"; continue; }
    m=ok
    if [ -f "$d/main.xo" ] && ! "$XO_CLI" build -o "$logs/evidence-bin" "$d" >>"$logs/evidence.txt" 2>&1; then
      m="FAIL (xo build $d: $logs/evidence.txt)"
    fi
    for g in $(find "$d" -name '*.sh'); do
      bash -n "$g" >>"$logs/evidence.txt" 2>&1 || m="FAIL (bash -n $g: $logs/evidence.txt)"
    done
    for g in $(find "$d" -name go.mod); do
      (cd "${g%/go.mod}" && go vet ./... && go build -o /dev/null ./...) >>"$logs/evidence.txt" 2>&1 ||
        m="FAIL (go vet/build ${g%/go.mod}: $logs/evidence.txt)"
    done
    echo "evidence $d: $m"
    [ "$m" = ok ] || bad=1
    case "$d" in */stress) stress=1 ;; esac
  done
  rm -f "$logs/evidence-bin"
  if [ "$stress" = 1 ]; then
    if XO_CLI="$XO_CLI" go test -count=1 -short -run 'TestStressRssMedians$' ./internal/stdtest >>"$logs/evidence.txt" 2>&1; then
      echo "evidence stress rules: ok"
    else
      echo "evidence stress rules: FAIL (TestStressRssMedians: $logs/evidence.txt)"
      bad=1
    fi
  fi
  if [ "$bad" = 0 ]; then ran="$ran evidence"; else failed=1; fi
  [ "$f0" = 1 ] && failed=1
}
prove_pubtree() {
  local f0=$failed top=$PWD d paths
  failed=0
  d=$(mktemp -d "${TMPDIR:-/tmp}/gate-pubtree.XXXXXX")
  paths=$(sed 's/#.*//' scripts/publish-removed.txt | awk 'NF { print $1 }')
  if git clone -q --no-local . "$d/xo" 2>"$logs/pubtree-clone.txt" &&
    (cd "$d/xo" && git rm -rq --ignore-unmatch -- $paths && git -c user.name=gate -c user.email=gate@localhost commit -q --allow-empty -m pubtree) >>"$logs/pubtree-clone.txt" 2>&1 &&
    mkdir -p "$d/xo/bin" && cp "$XO_CLI" "$d/xo/bin/xo"; then
    cd "$d/xo"
    XO_CLI=$d/xo/bin/xo XO_TARGETBR_SWEEP=1 XO_STDCOV_JOBS=${XO_STDCOV_JOBS:-8} full pubtree ./internal/repotest ${rskip:+-skip "$rskip"}
    cd "$top"
  else
    failed=1
    echo "pubtree: FAIL (the clone without the removed paths: $logs/pubtree-clone.txt)"
  fi
  rm -rf "$d"
  [ "$failed" = 0 ] && ran="$ran pubtree"
  [ "$f0" = 1 ] && failed=1
}
prove_stdcov() {
  local f0=$failed
  failed=0
  XO_STDCOV_SWEEP=1 full stdcov ./internal/repotest -run '^TestStdAPICovered$' >"$logs/stdcov.step"
  if [ "$failed" = 1 ] && grep -q 'stdcoverage_test.go:' "$logs/stdcov.txt"; then
    gate_stdcov_note "$logs/stdcov.step" "$logs/stdcov.txt" "$base" && failed=0
  else
    cat "$logs/stdcov.step"
  fi
  [ "$failed" = 0 ] && ran="$ran stdcov"
  [ "$f0" = 1 ] && failed=1
}
prove_wasmlist() {
  local wp=$PATH
  [ -d /work/tools/bin ] && wp=/work/tools/bin:$PATH
  PATH=$wp prove_go wasmlist ./internal/selfhost -run '^(TestWasmCommandGoldens|TestSelfhostWasm|TestWasmComponentTargets)$'
}
# a heavy.sh, quiet.sh or hangcheck.sh change: test-heavy.sh's scenarios
prove_testheavy() {
  if bash scripts/lead/test-heavy.sh >"$logs/testheavy.txt" 2>&1; then
    echo "testheavy: $(tail -1 "$logs/testheavy.txt")"; ran="$ran testheavy"
  else
    failed=1; echo "testheavy: FAIL ($logs/testheavy.txt)"
  fi
}
# a test-harness change (GATE_FULL_SET only): the suites whose builds go
# through it, internal/llvm and cmd/xo, full
prove_harness() {
  local f0=$failed; failed=0
  full harness-llvm ./internal/llvm
  full harness-cmd ./cmd/xo
  [ "$failed" = 0 ] && ran="$ran harness"
  [ "$f0" = 1 ] && failed=1
}
# a std change that removes a string some golden's want.txt expects
# (#435, gatelib.sh gate_stale_goldens): exactly those goldens, on each
# backend that runs them (llvm TestGolden and arm64 TestGoldenRun for
# internal/llvm's goldens, gen TestGolden for internal/gen's); gotests
# fails a name that did not pass (skipped or misspelled)
prove_staleref() {
  local f0=$failed hits pkg names
  failed=0
  # plus the goldens using a changed std module when few (#562)
  hits=$({ GATE_DIFF_BASE=$base GATE_STALE_WHY=1 gate_stale_goldens 2>"$logs/staleref-why.txt"; GATE_DIFF_BASE=$base gate_module_hits; } | grep -E '^(\./|xocheck )' | sort -u)
  # past GATE_MODULE_GOLDENS_MAX the goldens using the module are checked,
  # not run (task #2388): `xo check` of each, with this checkout's std
  local d bad=0 nc=0
  for d in $(echo "$hits" | awk '$1 == "xocheck" { print $2 }'); do
    nc=$((nc + 1))
    if ! XO_STD="$PWD/std" "$XO_CLI" check "$d" >>"$logs/staleref-check.txt" 2>&1; then
      bad=$((bad + 1)); echo "staleref check: FAIL $d"
    fi
  done
  if [ "$nc" -gt 0 ]; then
    if [ "$bad" = 0 ]; then echo "staleref check: ok ($nc goldens using a changed module, past GATE_MODULE_GOLDENS_MAX, checked)"; else failed=1; echo "staleref check: FAIL ($bad of $nc; $logs/staleref-check.txt)"; grep -m 10 ' error ' "$logs/staleref-check.txt" | cut -c1-200; fi
  fi
  hits=$(echo "$hits" | grep '^\./')
  for pkg in $(echo "$hits" | cut -d' ' -f1 | sort -u); do
    names=$(echo "$hits" | awk -v p="$pkg" '$1 == p { print $2 }' | paste -sd'|' -)
    if gotests "$pkg" "$names" -timeout 60m >"$logs/staleref-${pkg##*/}.txt" 2>&1; then
      echo "staleref $pkg: ok ($names)"
    else
      failed=1
      echo "staleref $pkg: FAIL ($logs/staleref-${pkg##*/}.txt; why: $logs/staleref-why.txt)"
      grep -E '^(    )?--- FAIL|^gotests:' "$logs/staleref-${pkg##*/}.txt" | head -10
    fi
  done
  [ -n "$hits" ] || [ "$nc" -gt 0 ] || echo "staleref: no golden expects a removed std string or uses a changed module"
  [ "$failed" = 0 ] && ran="$ran staleref"
  [ "$f0" = 1 ] && failed=1
}
# prove_stdfast: the std fast lane (owner, 2026-11-15, CLAUDE.md "Std
# Proven push"): for each std module off compiler/xo's closure the change
# touches (gatelib gate_stdfast_mods), `xo test --std-module=NAME`, its
# corpora, and `xo vet --cost --std-module=NAME` (every function of it
# lowered; a cost note TestVetCostStd would refuse fails: gatelib
# gate_vetcost_new; seconds), then stdchecks (the pre-check's when it
# ran them); minutes, no golden suites, the tier on
# main runs the rest
# stdwasm_one M LOG: the std test module M (its path under std/ less
# _test.xo) under `xo test --backend=wasm`, Node's WASI the runner
# (decision 0610), its summary line appended to LOG, and its last 20
# lines when the summary is not ok:, then status 1 (steps stdwasm and
# stdwasmnew, so the tier's line and the push's are one)
stdwasm_one() {
  local m=$1 a out sum
  # std/NAME when std/native has NAME too (a bare cbor is ambiguous)
  a=$m; [ -f "std/native/$m.xo" ] && a=$(gate_stdfast_test_mod "$m")
  # --timeout=10m: a test runs several times slower under Node than
  # native; std/brotli's quality and window sweep takes 3+ minutes and
  # failed on the 60 s default (#1517, as #1466 for the warm pass)
  out=$(XO_TEST_EXEC="node --no-warnings $PWD/compiler/wasm/run.mjs" timeout 900 bin/xo test --backend=wasm --count=1 --timeout=10m --std-module="$a" 2>&1)
  sum=$(printf '%s\n' "$out" | grep -E '^(ok|FAIL): [0-9]+ passed' | tail -1)
  echo "$m: ${sum:-no summary}" >>"$2"
  case $sum in ok:*) return 0 ;; esac
  printf '%s\n' "$out" | tail -20 | sed "s#^#  [$m] #" >>"$2"
  return 1
}
# stdwasmnew (#579, lead #578): a std test file the push adds or changes (changed too since task #2387)
# (gatelib gate_changed_std_tests) runs once under the stdwasm step's line.
# Seven modules added 2026-11-15 to 11-18 passed their pushes and failed
# only in tier 919's stdwasm: socket, process or C tests the wasm
# backend cannot build, not in compiler/xo/wasmskip.xo (a skipped
# module still prints an ok: summary; gotchas/
# new-std-test-module-needs-wasm-skip.md).
prove_stdwasmnew() {
  local sfb f m bad=0
  if ! command -v node >/dev/null 2>&1; then
    failed=1; echo "stdwasmnew: FAIL (node not found: the wasm test modules run under Node's WASI)"
    return
  fi
  sfb=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  : >"$logs/stdwasmnew.txt"
  for f in $({ git diff --name-only "$sfb" HEAD; git status --porcelain | cut -c4-; } | sort -u | GATE_DIFF_BASE=$sfb gate_changed_std_tests); do
    m=${f#std/}; m=${m%_test.xo}
    if stdwasm_one "$m" "$logs/stdwasmnew.txt"; then
      echo "stdwasmnew $(grep "^$m: " "$logs/stdwasmnew.txt" | tail -1)"
    else
      bad=1; echo "stdwasmnew $m: FAIL on wasm ($logs/stdwasmnew.txt): list it, or its native-only tests, with the reason in compiler/xo/wasmskip.xo (wasm_module_skip, wasm_test_skip; gotchas/new-std-test-module-needs-wasm-skip.md)"
    fi
  done
  if [ "$bad" = 1 ]; then failed=1; else ran="$ran stdwasmnew"; fi
}
prove_stdfast() {
  local sfb mods m lm bad=0
  sfb=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
  mods=$({ git diff --name-only "$sfb" HEAD; git status --porcelain | cut -c4-; } | sort -u | gate_stdfast_mods)
  local cdirs="" d t
  for m in $mods; do
    # the module's own tests (std/M_test.xo, std/M/*_test.xo): most std
    # modules have none, their tests are internal/stdtest's corpora below
    # (the probe of 2026-11-15: "xo test: the std module csv has no tests")
    t=0
    for d in std/"$m"_test.xo std/"$m"/*_test.xo; do [ -f "$d" ] && t=1; done
    if [ "$t" = 0 ]; then
      echo "stdfast $m: no xo tests of its own"
    elif ! gate_stdfast_tests "$m" "$sfb" "$logs"; then
      bad=1
    fi
    # its native side's own tests, std/native/M_test.xo (task #1317)
    t=$(gate_stdfast_native_test "$m")
    if [ -n "$t" ] && ! gate_stdfast_tests "$m" "$sfb" "$logs" "$t"; then
      bad=1
    fi
    # its cost notes against cmd/xo/testdata/vetcost-std-allow.txt
    # (TestVetCostStd's rule, which the tier runs over bench/perf)
    # (std/tzdata holds data, no .xo file: nothing to vet)
    # a nested module's log names take a dash for the slash (#2407)
    lm=$(gate_stdfast_log_name "$m")
    t=0
    for d in std/"$m".xo std/"$m"/*.xo; do [ -f "$d" ] && t=1; done
    if [ "$t" = 1 ]; then
      "$XO_CLI" vet --json --cost --std-module="$m" >"$logs/stdfast-vet-$lm.json" 2>"$logs/stdfast-vet-$lm.err"
      t=$?
    else
      t=skip
    fi
    if [ "$t" = skip ]; then
      echo "stdfast vet $m: no .xo files"
    elif [ "$t" != 0 ]; then
      bad=1; echo "stdfast vet $m: FAIL (xo vet exited $t: $logs/stdfast-vet-$lm.err: $(head -1 "$logs/stdfast-vet-$lm.err"))"
    elif gate_vetcost_new "$logs/stdfast-vet-$lm.json" std cmd/xo/testdata/vetcost-std-allow.txt >"$logs/stdfast-vet-$lm.txt" 2>&1; then
      echo "stdfast vet $m: no new cost notes"
    else
      bad=1; echo "stdfast vet $m: FAIL, fix the code (knowledgebase/std-performance-guide.md) or allow it with a measured reason in cmd/xo/testdata/vetcost-std-allow.txt (only for a line a bench/perf program reaches: TestVetCostStd refuses an allow line no note there matches):"; sed 's/^/  /' "$logs/stdfast-vet-$lm.txt"
    fi
    # its corpora: internal/stdtest/testdata/corpus/M and M* (csv, csvfuzz)
    for d in internal/stdtest/testdata/corpus/"$m" internal/stdtest/testdata/corpus/"$m"*; do
      [ -d "$d" ] && cdirs="$cdirs ${d##*/}"
    done
  done
  # corpus directories the change adds or edits itself (task #1618)
  for d in $({ git diff --name-only "$sfb" HEAD; git status --porcelain | cut -c4-; } | sort -u | gate_corpus_dirs); do
    [ -d "internal/stdtest/testdata/corpus/$d" ] && cdirs="$cdirs $d"
  done
  cdirs=$(echo $cdirs | tr ' ' '\n' | sort -u | paste -sd'|' -)
  if [ -n "$cdirs" ]; then
    if XO_CLI="$XO_CLI" go test -count=1 -timeout 30m ./internal/stdtest -run "^TestStdCorpora\$/.*/^($cdirs)\$" -skip '^TestStdCorpora$/^go$' >"$logs/stdfast-corpora.txt" 2>&1; then
      echo "stdfast corpora ($cdirs): $(tail -1 "$logs/stdfast-corpora.txt")"
    else
      bad=1; echo "stdfast corpora ($cdirs): FAIL ($logs/stdfast-corpora.txt: $(grep -m1 -- '--- FAIL' "$logs/stdfast-corpora.txt"))"
    fi
  else
    echo "stdfast: no corpora for $mods"
  fi
  pre_ran stdchecks || { [ "${XO_GATE_STDCHECKS:-1}" != 0 ] && stdchecks_check; }
  if [ "$bad" = 1 ]; then failed=1; else ran="$ran stdfast"; fi
}
# The concurrent jobs (conc=1): job KEY CMD... starts CMD in the
# background once fewer than gjobs jobs run, with its output buffered in
# $logs/.job-KEY.out and printed when it ends; its failed and ran go to
# files that pool_wait folds in, in the order the jobs started.
jobkeys="" jobpids="" jobneeds=""
job() {
  local k=$1 need; shift
  need=$(job_mem "$k")
  ff_check
  job_fits "$need"
  if [ $? = 2 ] && [ "$ff" = 0 ]; then
    echo "gate.sh: $k waits for memory: its $need MB beside the running jobs' would pass $gmem MB (task #2233)"
  fi
  while [ "$ff" = 0 ] && ! job_fits "$need"; do sleep 2; ff_check; done
  if [ "$ff" = 1 ]; then ff_skipped="$ff_skipped $k"; return 0; fi
  rm -f "$logs/.job-$k".*
  (
    failed=0 ran="" t1=$(date +%s) pk=""
    # the job's own peak (task #2233), but for a named step, which
    # run_step samples itself
    if [ "${XO_GATE_PEAK:-1}" != 0 ] && [ "$1" != run_step ]; then
      rm -f "$logs/peak-$k.mb"
      step_peak "$logs/peak-$k.mb" &
      pk=$!
    fi
    # a named step sets its own in run_step
    [ "$1" = run_step ] || go_par "$k" >>"$logs/.job-$k.out"
    "$@" >>"$logs/.job-$k.out" 2>&1
    echo "$failed" >"$logs/.job-$k.failed"
    echo "$ran" >"$logs/.job-$k.ran"
    if [ -n "$pk" ]; then
      kill "$pk" 2>/dev/null
      wait "$pk" 2>/dev/null
      mb=$(cat "$logs/peak-$k.mb" 2>/dev/null)
      mb=${mb:-0}
      if [ -n "$mb" ]; then
        printf '%s\t(peak)\t%s\tmem\n' "$k" "$mb" >>"$logs/times.tsv"
        echo "gate.sh: $k peak $mb MB resident (its process tree, ${XO_GATE_PEAK_S:-5} s samples)" >>"$logs/.job-$k.out"
      fi
    fi
    cat "$logs/.job-$k.out"
    echo "gate.sh: $k done in $(($(date +%s) - t1)) s"
  ) &
  jobkeys="$jobkeys $k" jobpids="$jobpids $k:$!" jobneeds="$jobneeds $k:$need"
}
# The memory the concurrent jobs may take together (task #2233: on
# 2026-12-14 three ordinary gates went over host 2's 7509 MB lease share,
# alerts 617889, 618617 and 618810, each from 3 steps at once): MB,
# XO_GATE_MEM_MB, else the lease's share offload.sh gives the job
# (LEASE_PEAK_MB), else none (0: only XO_GATE_JOBS counts, as before).
gmem=${XO_GATE_MEM_MB:-${LEASE_PEAK_MB:-0}}
case $gmem in '' | *[!0-9]*) gmem=0 ;; esac
# job_mem KEY: the MB a job of KEY is expected to take at its peak:
# scripts/gatelib/step-mem.txt's measured line for KEY ("KEY MB", the
# largest peak seen, rounded up; XO_GATE_MEM_TABLE names another file),
# else XO_GATE_MEM_DEFAULT_MB, else the whole budget: a job with no
# measured line runs alone (lead msg #1609, alert 620831; its peak row then
# reaches the table through stepmemsched.sh)
job_mem() {
  local mb
  mb=$(awk -v k="$1" '$1 == k { print $2; exit }' "${XO_GATE_MEM_TABLE:-$(dirname "$0")/gatelib/step-mem.txt}" 2>/dev/null)
  case $mb in '' | *[!0-9]*) mb=${XO_GATE_MEM_DEFAULT_MB:-$gmem} ;; esac
  echo "$mb"
}
# go_par KEY: exports GOFLAGS with -parallel for KEY's go tests when its
# step-mem.txt line names a per-test MB ("KEY MB ... test PER [base
# BASE]"): the tests that fit in its line, no more than the budget
# (gatelib.sh gate_go_parallel; task #2247). XO_GATE_GO_PARALLEL=N sets it
# for every step; -p=1 with it (one package's tests at a time); go_par_end
# puts GOFLAGS back.
go_par() {
  local n line
  go_par_old=${GOFLAGS-} go_par_set=""
  n=${XO_GATE_GO_PARALLEL:-}
  if [ -z "$n" ]; then
    line=$(awk -v k="$1" '$1 == k { print; exit }' "${XO_GATE_MEM_TABLE:-$(dirname "$0")/gatelib/step-mem.txt}" 2>/dev/null)
    n=$(echo "$line" | awk -v b="$gmem" '{ per = ""; base = 0; for (i = 3; i < NF; i++) { if ($i == "test") per = $(i + 1); if ($i == "base") base = $(i + 1) } print $2, b, per, base }' | { read -r l bb p ba; gate_go_parallel "$l" "$bb" "$p" "$ba"; })
  fi
  [ -n "$n" ] || return 0
  # -p=1 too: -parallel limits the tests inside one package, and go test
  # runs -p packages' binaries at once (lead msg #1668)
  export GOFLAGS="${GOFLAGS:+$GOFLAGS }-parallel=$n -p=1"
  go_par_set=1
  echo "gate.sh: $1 runs go test -parallel $n -p 1 (step-mem.txt, budget ${gmem} MB; task #2247)"
}
go_par_end() {
  [ -n "${go_par_set:-}" ] || return 0
  if [ -n "$go_par_old" ]; then export GOFLAGS=$go_par_old; else unset GOFLAGS; fi
  go_par_set=""
}
# job_fits NEED: whether one more job may start (0): fewer than
# XO_GATE_JOBS run (else 1), and with a memory budget (gmem) the running
# jobs' expected MB plus NEED fit in it (else 2); a job always starts when
# none runs, so a step larger than the budget still runs, alone
job_fits() {
  local n=0 used=0 kp k
  for kp in $jobpids; do
    kill -0 "${kp#*:}" 2>/dev/null || continue
    k=${kp%%:*}
    n=$((n + 1))
    used=$((used + $(job_need "$k")))
  done
  [ "$n" -lt "$gjobs" ] || return 1
  [ "$gmem" -gt 0 ] && [ "$n" -gt 0 ] && [ $((used + $1)) -gt "$gmem" ] && return 2
  return 0
}
job_need() {
  local kn
  for kn in $jobneeds; do [ "${kn%%:*}" = "$1" ] && { echo "${kn#*:}"; return; }; done
  echo 0
}
# ff_check: with fail fast on, once a job has ended failed (or a check of
# this shell, such as repo, failed), every job still running is stopped
# (gate_tree_kill: the jobs' own $! only) and ff is set, so job starts
# no more; a stopped job's output so far is kept as $logs/KEY.stopped.txt
ff_check() {
  ff_on || return 0
  local kp k p
  if [ "$failed" = 1 ] && [ "$ff" = 0 ]; then ff=1; ff_by=${ff_by:-${ff_last:-repo}}; fi
  for kp in $jobpids; do
    [ "$ff" = 1 ] && break
    k=${kp%%:*}
    [ "$(cat "$logs/.job-$k.failed" 2>/dev/null)" = 1 ] && { ff=1; ff_by=$k; }
  done
  [ "$ff" = 1 ] || return 0
  for kp in $jobpids; do
    k=${kp%%:*} p=${kp#*:}
    [ -e "$logs/.job-$k.failed" ] && continue
    case " $ff_stopped " in *" $k "*) continue ;; esac
    kill -0 "$p" 2>/dev/null || continue
    gate_tree_kill "$p" 2>/dev/null
    ff_stopped="$ff_stopped $k"
    cp "$logs/.job-$k.out" "$logs/$k.stopped.txt" 2>/dev/null
    echo "gate.sh: $k stopped (fail fast: $ff_by failed; its output so far: $logs/$k.stopped.txt)"
  done
}
# pool_beat: every XO_GATE_HEARTBEAT_S seconds (default 600; 0: off)
# while jobs run, one line per running job with its test log's size and
# last finished test, so a long step is not silent and a hung one shows
# "no new lines" (lead, 2026-11-15: the tier's llvm step printed nothing
# for 77 minutes, and heavyd marked the lease STALLED after 45, though
# no test was slower than 387 s)
# job_sig PID [SKIP]: the CPU seconds of PID's process tree (by parent, so
# a child leading its own group counts) and the tree's PIDs, leaving out
# SKIP's subtree (the step's step_peak sampler, whose ps runs every 5 s),
# for pool_beat's idle mark (decision 0735 "Progress and hang detection",
# task #600)
job_sig() {
  ps -e -o pid=,ppid=,time= 2>/dev/null | awk -v root="$1" -v skip="${2:--1}" '
    { n++; pid[n] = $1; pp[$1] = $2; t = $3; d = 0
      if (index(t, "-")) { split(t, a, "-"); d = a[1]; t = a[2] }
      m = split(t, b, ":"); c = 0; for (i = 1; i <= m; i++) c = c * 60 + b[i]
      cpu[$1] = c + d * 86400 }
    END { tot = 0; ids = ""
      for (i = 1; i <= n; i++) { p = pid[i]; q = p; k = 0
        while (q != root && q != skip && (q in pp) && q + 0 > 1 && k++ < 64) q = pp[q]
        if (q == root) { tot += cpu[p]; ids = ids " " p } }
      printf "%d%s\n", tot, ids }'
}
pool_beat() {
  local kp k f n prev last sig psig idle
  for kp in $jobpids; do
    k=${kp%%:*}
    kill -0 "${kp#*:}" 2>/dev/null || continue
    [ -e "$logs/.job-$k.failed" ] && continue
    f=$logs/$k.txt n=0 last=""
    # a go test -json step (pkg_test) writes STEP.json as it runs and
    # STEP.txt only at its end: count the json while there is no txt, or
    # every beat of a long llvm step said "no new lines" (xw-1,
    # 2026-11-19: 774 goldens passed under 11 such beats on host 3)
    [ ! -s "$f" ] && [ -f "$logs/$k.json" ] && f=$logs/$k.json
    if [ -f "$f" ]; then
      n=$(wc -l <"$f" | tr -d ' ')
      case $f in
      *.json) last=$(grep -E '"Action":"(pass|fail|skip)"' "$f" | grep '"Test":' | tail -1 | sed -E 's/.*"Action":"([a-z]+)".*"Test":"([^"]*)".*/\1 \2/') ;;
      *) last=$(grep -E -- '--- (PASS|FAIL|SKIP): ' "$f" | tail -1 | sed 's/^ *//') ;;
      esac
    fi
    prev=$(cat "$logs/.job-$k.beat" 2>/dev/null)
    echo "$n" >"$logs/.job-$k.beat"
    # idle: no new log line, no CPU and the same processes since the last
    # beat (0735's stall test). offload-gate-remote.sh does not forward an
    # idle beat, so heavyd's lease watch (HEAVYD_PROGRESS) sees a gate whose
    # jobs all sit idle as quiet, and one still computing as alive
    sig=$(job_sig "${kp#*:}" "$(cat "$logs/peak-$k.mb.pid" 2>/dev/null)") psig=$(cat "$logs/.job-$k.sig" 2>/dev/null) idle=""
    echo "$sig" >"$logs/.job-$k.sig"
    [ "$prev" = "$n" ] && [ -n "$sig" ] && [ "$sig" = "$psig" ] && idle="; idle: no CPU and no new process since the last beat"
    echo "gate.sh: $k running ($(($(date +%s) - tsteps)) s since the steps began); ${f##*/} $n lines$([ "$prev" = "$n" ] && echo ', no new lines since the last beat')${last:+; last: $last}$idle"
  done
}
pool_wait() {
  local k kp alive hb=${XO_GATE_HEARTBEAT_S:-600} beat
  beat=$(date +%s)
  while :; do
    ff_check
    alive=0
    for kp in $jobpids; do kill -0 "${kp#*:}" 2>/dev/null && { alive=1; break; }; done
    [ "$alive" = 0 ] && break
    if [ "$hb" -gt 0 ] && [ $(($(date +%s) - beat)) -ge "$hb" ]; then
      pool_beat
      beat=$(date +%s)
    fi
    sleep 2
  done
  ff_check
  wait 2>/dev/null
  for k in $jobkeys; do
    # a job that left no status died before it finished: a failure
    [ "$(cat "$logs/.job-$k.failed" 2>/dev/null || echo 1)" = 0 ] || failed=1
    ran="$ran $(cat "$logs/.job-$k.ran" 2>/dev/null)"
    rm -f "$logs/.job-$k".*
  done
  jobkeys="" jobpids="" jobneeds=""
}
corpora_group() { # corpora then corpora-all, as named: one job (shared logs)
  local s
  for s in $steps; do
    case $s in corpora | corpora-all) run_step "$s" ;; esac
  done
}
tsteps=$(date +%s)
if [ "$conc" = 1 ]; then
  # job waits for capacity before submitting the next step. Admit the
  # writer of golden-sel.txt before arm64_goldens or ir_first_wait can
  # hold the only slot or memory it needs (#2498). Keep the other steps
  # in order and use the same admission rules even for an oversized llvm.
  case " $steps " in
  *" llvm "*)
    if [ "${XO_GATE_IR_FIRST:-0}" = 1 ] ||
       { [[ " $steps " == *" arm64 "* ]] && [ -z "${XO_GATE_ARM64_GOLDENS:-}" ] && ! bin_select_ok && arm64_select_ok; }; then
      steps=" $steps "
      steps=" llvm${steps/ llvm / }"
    fi ;;
  esac
  echo "gate.sh: concurrent, at most $gjobs jobs$([ "$gmem" -gt 0 ] && echo " and $gmem MB of their measured peaks (scripts/gatelib/step-mem.txt)"):$steps"
  cg=0
  for step in $steps; do
    case $step in
    corpora | corpora-all)
      [ "$cg" = 1 ] && continue
      cg=1; job corpora corpora_group ;;
    *) job "$step" run_step "$step" ;;
    esac
  done
  job after after_steps
else
  ff_last=repo
  for step in $steps; do
    if ff_serial; then ff_skipped="$ff_skipped $step"; continue; fi
    ff_last=$step
    run_step "$step"
  done
  if ff_serial; then ff_skipped="$ff_skipped after"; else ff_last=after; after_steps; fi
fi
# The checks pushq.sh requires by path (its "Proving-test reminders"), run
# here so the push is not refused after the gate (lead, 2026-11-06
# bottleneck review: l2-tape at 03:42 and simd at 06:04 were refused for
# a wasm run their gates never did, each a second gate). The same paths
# as pushq.sh; the last line before GATE-DONE names what to pass as
# PUSHQ_RAN. XO_GATE_PUSHQ=0 skips both.
ran=""
base=${XO_GATE_BASE:-$(git merge-base HEAD origin/main)}
ch=$({ git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | grep -v '_test\.xo$')
# the checks: those the paths require (none with XO_GATE_PUSHQ=0; no
# cross with XO_GATE_CROSS=0) and every one named
req=""
if [ "${XO_GATE_PUSHQ:-1}" != 0 ]; then
  # from the gate's base (XO_GATE_BASE), as staleref's literals are
  # plus the new std test files (ch has no _test.xo): stdwasmnew (#579)
  req=$({ echo "$ch"; { git diff --name-only "$base" HEAD; git status --porcelain | cut -c4-; } | sort -u | GATE_DIFF_BASE=$base gate_changed_std_tests; } | grep . | GATE_DIFF_BASE=$base gate_required_steps)
  [ "${XO_GATE_CROSS:-1}" = 0 ] && req=$(echo " $req " | sed 's/ cross / /')
fi
# std's own checks (TestStdChecks: every native and runtime body checked
# with no diagnostic, so an XO0804 or other warning in std fails here, not
# first at pushq; owner, 2026-11-15) for a change to a std .xo file, a few
# seconds; XO_GATE_STDCHECKS=0 skips it
ff_serial
ff_last=stdchecks
if [ "$ff" = 1 ]; then
  echo "$ch" | grep -qE '^std/.*\.xo$' && ff_skipped="$ff_skipped stdchecks"
elif ! pre_ran stdchecks && [ "${XO_GATE_STDCHECKS:-1}" != 0 ] && echo "$ch" | grep -qE '^std/.*\.xo$'; then
  stdchecks_check
fi
# XO_GATE_ARM64_GOLDENS=a,b (task #2152): the arm64 goldens to run, as
# internal/arm64's XO_ARM64_GOLDENS, which a gate on a host did not get
# (only XO_GATE_* names reach it): a gate can run TestGoldenRun/pin_main
# alone (XO_GATE_ARM64_PART=own XO_GATE_ARM64_OWN=TestGoldenRun) and the
# arm64 step's own selection yields to it. scripts/lead/gate_arm64_own_test.sh
if [ -n "${XO_GATE_ARM64_GOLDENS:-}" ]; then
  export XO_ARM64_GOLDENS=$XO_GATE_ARM64_GOLDENS
  echo "gate.sh: arm64 goldens $XO_ARM64_GOLDENS (XO_GATE_ARM64_GOLDENS)"
fi
plan=" $(gate_plan "$req" $named) "
echo "gate.sh: proving checks:${plan% }${plan:+ }(required by the paths: ${req:-none}; named:${named:- none})"
if [ "$conc" = 1 ]; then
  for p in $GATE_PROVE_ORDER; do
    [ "$p" = selfbuild ] || [ "$p" = seedbuild ] && continue
    [[ "$plan" == *" $p "* ]] && job "$p" "prove_$p"
  done
  pool_wait
  for p in selfbuild seedbuild; do
    [[ "$plan" == *" $p "* ]] || continue
    if ff_serial; then ff_skipped="$ff_skipped $p"; continue; fi
    ff_last=$p
    "prove_$p"
  done
  # PUSHQ_RAN in the serial order
  r2=""
  for p in $GATE_PROVE_ORDER; do
    [[ " $ran " == *" $p "* ]] && r2="$r2 $p"
  done
  ran=$r2
  echo "gate.sh: steps took $(($(date +%s) - tsteps)) s (concurrent, at most $gjobs jobs)"
else
  for p in $GATE_PROVE_ORDER; do
    [[ "$plan" == *" $p "* ]] || continue
    if ff_serial; then ff_skipped="$ff_skipped $p"; continue; fi
    ff_last=$p
    "prove_$p"
  done
  echo "gate.sh: steps took $(($(date +%s) - tsteps)) s"
fi
if [ "$ff" = 1 ]; then
  case $ff_by in "unknown step "*) ff_what=$ff_by ;; *) ff_what="$ff_by failed" ;; esac
  echo "FAIL-FAST: $ff_what, so the gate stopped there; stopped while running:${ff_stopped:- none}; not run:${ff_skipped:- none} (XO_GATE_FAILFAST=0 runs every step)"
fi
[ -n "$ran" ] && echo "pushq: PUSHQ_RAN=\"$(echo $ran)\""
# pushq-ran (lead, 2026-11-06 bottleneck review: 6 pushes in 3 hours were
# refused for a PUSHQ_RAN their gate had printed but the agent did not
# pass): a passing gate records the checks it ran with the patch id of
# its change, in the worktree's git dir; pushq.sh uses them when
# PUSHQ_RAN is unset and the change's patch id still matches
pr=$(git rev-parse --git-dir 2>/dev/null)/pushq-ran
if [ "$failed" = 0 ] && [ -n "$ran" ]; then
  pid=$(gate_patch_id . HEAD "$(git merge-base HEAD origin/main)")
  # a second gate of the same change adds its steps (task #1629)
  old=""
  if [ -n "$pid" ] && [ -f "$pr" ]; then
    read -r opid oran <"$pr" || true
    [ "${opid:-}" = "$pid" ] && old=${oran:-}
  fi
  [ -n "$pid" ] && echo "$pid $(printf '%s\n' $old $ran | awk 'NF && !seen[$0]++' | paste -sd' ' -)" >"$pr"
fi
# the gate's test times (gate_times): kept for the daily check in the
# lead's directory when this machine has one, else printed as GATE-TIME
# lines (an offload host; offload-gate.sh files them on the Mac)
if [ -s "$logs/times.tsv" ]; then
  gt_head="# $(date -u +%FT%TZ) $(uname -sm) $(git rev-parse --short HEAD) $(basename "$wt") failed=$failed"
  # the xw jobs row the times belong to (task #720): heavy.sh's job; an
  # offload host's lines get the lease's name from offload-gate.sh instead
  [ -n "${HEAVY_JOB_NAME:-}" ] && gt_head="$gt_head
# job job $HEAVY_JOB_NAME"
  # XO_GATE_TIMES_DIR: where the file goes (default the lead's
  # notes/gate-times). A selftest gate (XO_GATE_SELFTEST=1, the
  # gate_failfast and gate_times tests) files there only when it names one,
  # else prints: its fake selftest-* steps wrote 72 to 219 rows a day into
  # the real directory, 4583 files by 2026-12-05 (task #1542, found in
  # #1538's gate cost ranking)
  gtd=${XO_LEAD_DIR:-$HOME/xo-lead}
  gtdir=${XO_GATE_TIMES_DIR:-$gtd/notes/gate-times}
  if [ "${XO_GATE_SELFTEST:-0}" = 1 ] && [ -z "${XO_GATE_TIMES_DIR:-}" ]; then
    gtdir=""
  fi
  if [ -n "$gtdir" ] && { [ -n "${XO_GATE_TIMES_DIR:-}" ] || [ -d "$gtd" ]; } && [ -z "${XO_GATE_TIMES_PRINT:-}" ]; then
    mkdir -p "$gtdir"
    { echo "$gt_head"; cat "$logs/times.tsv"; } >"$gtdir/$(date -u +%Y%m%dT%H%M%S)-$(basename "$wt")-$$.tsv"
  else
    { echo "$gt_head"; cat "$logs/times.tsv"; } | sed 's/^/GATE-TIME	/'
  fi
fi
echo GATE-DONE
exit $failed
