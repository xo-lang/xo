# Agent tools: what exists, and when to reach for it

The index of the tools built for agents working on Xo: one line per
symptom or task, each naming the tool and the topic file under
[tools/](tools/README.md) that documents it. Read the index, then only
the topic file you need. The team's workflow (work queue, build runner,
gates, push queue, hosts) is [agent-workflow.md](agent-workflow.md);
build and test commands are [toolchain.md](toolchain.md).
Last verified: 2026-12-16.

## Symptom to first tool

Reach for the row's tool first; a hand made diagnostic (a DIAG build, ad
hoc counters, println) only when it falls short, and the report says
which tool you used and, if none, why. A missing tool is an xw task.
`xw task start ID [--kind memory|perf|hang|miscompile|flaky|evidence]`
prints the rows for a task's kind, and a bug fix or perf task closes
with `xw task done ID "tool: NAME"` (or `"tool: none, WHY"`). The full
table, with the next step for each row, is
[tools/symptoms.md](tools/symptoms.md).

- Resident size larger than the heap explains: `XO_HEAPSTATS=maps PROGRAM`.
- Memory grows: `xo prof http://HOST/debug/heap`, else `XO_PROF=heap` snapshots and `go tool pprof -base`.
- A leak at exit, a use after free, an overrun: `xo run --check=all .`, `xo test --check=all ./...`.
- Too slow: `XO_PROF=cpu`, callgrind; `xo bench --ab` is the only proof of a speedup; a slow build: `xo build --phase-times`.
- Where a linux run's time goes (user, system, syscalls): `go run ./scripts/proctime -- CMD`.
- Slow on one linux host only: `perf record` on that host ([debugging](tools/debugging.md)).
- Hang or deadlock: `xo debug -p PID --batch -c tasks`.
- A hot loop slower than its code: `xo dev spills`.
- Wrong output, miscompile: `xo dev bisect-pass DIR`, `XO_PASSES=-name`, `XO_LOWER=-name`.
- Fails on main, worked before: `scripts/bisect.sh` ([testing](tools/testing.md)).
- Fails on one host only: observe on that host first ([debugging](tools/debugging.md), "A failure seen on one host only").
- Flaky or rare failure: `stdproven stress` and `race` on the offload hosts ([std evidence](tools/std-evidence.md)).
- Flaky golden or nondeterministic build: `xo dev repeat DIR`.
- Metal engine slower than another engine: `XO_METAL_CBLOG=1`.
- Leftover or stuck processes on the Mac: `python3 scripts/lead/rogueproc.py` (reports only).

Environments come from the scripts, not from memory: `pushq.sh WT
--needs` names the gate's checks, `offload-gate.sh` picks the host,
`heavy.sh --status` shows every lane.

## Finding and writing code: [tools/code.md](tools/code.md)

- Look up code: `xo def`, `xo refs`, `xo type FILE:LINE:COL`, `xo doc`, `xo symbols`, `xo query`; `xo serve` caches lookups.
- A module's API change between revisions: `xo api-diff MODULE REV`.
- Name forms in lookups, prelude names, what a root's check skips.
- Guards the gate runs: evidence programs, the public tree, the Mac step, platform-port classes (`targetbr`).
- Every reference the checker resolves: `xo dev edges`; std deprecations: `xo dev deprecations`.
- Rename across the tree: `xo edit rename OLD NEW`; a half done edit: `xo check --wip`, `xo check --support`; `xo vet`.
- Low-level arithmetic: Int word methods (decision 0260).

## Debugging: [tools/debugging.md](tools/debugging.md)

- Memory errors: `xo run --check=all` (decision 0638).
- `xo debug`: breakpoints, attach, tasks, batch mode.
- A native program dying on a hardware fault: its crash report, `xo dev symbolize`.
- Passes and lowerings on and off: `XO_PASSES`, `XO_LOWER`; a miscompile inside xo: `scripts/bisect-pass-self.sh`.
- The LLVM backend's passes: `xo dev bisect-pass --backend=llvm`.
- Shrink a failing program: `reduce-diff.py --crash`.
- What the inliner and register allocator read; one function's machine code; a test build's functions.
- `XO_POISON_FRAMES=1`, `XO_DCE=off|debug|list`, `XO_TRACEBACK=locals`.
- A failure seen on one host only.

## Testing and gates: [tools/testing.md](tools/testing.md)

- Golden selection by binaries and by inputs; light push sets.
- The loops under launchd; fail fast; a gate step that hangs.
- Testing a server's stop.
- Trying a std or llrt edit without a new xo; a compiler edit's type errors (`scripts/xocheck`) and rebuild (`scripts/xobuild`).
- Separately compiled, branch island and targeted pass goldens.
- Idle test steps (`scripts/serial-hold.py`); new intrinsics; Docker; default and runtime changes.
- A hung xo in a test; changing a printed text.
- `xo test --std-module=MODULE`; no silent success; why the run cache missed.
- The internal/llvm timeout; one golden on every golden driver; runtime fault corpora.
- Go backend parity; job logs; `tier.sh` and `tier-check.py`.
- `scripts/gate.sh WORKTREE STEP...` and gate.sh's steps; warm build sequences; gate memory admission; `XO_GATE_CONCURRENT=1`.
- `scripts/bisect.sh`; progen, objverify, pass-fuzz, codesize, newest Go in Docker, the identity scripts.
- `xo test --since=REV`, `xo test --watch`; a long suite that fails only some tests; a changed command's flags or help.
- A stale `XO_CLI`; checking a compiler edit; output identity.

## Std tooling: [tools/std-tools.md](tools/std-tools.md)

- `scripts/stdsync`, `scripts/stdadvisories`, `scripts/stdaudit`.
- `scripts/stdcov -release` (and `-stale=`), the evidence `ran:` header, `stdproven landed`.
- `scripts/stdcoverage` (std functions no test reaches) and pushq's pre-pass.
- `xo dev edges --impls`; `scripts/stdfuzz`, the backend differential fuzzer.
- The private-module probes; protoc as the oracle for `protodesc.build`; the head and URL parser checks.
- std/term/vt differs from vt v0.1.0: TestTermVtDifferential (seeded streams, every cell) and TestTermVtCaptureOracle (vtref).

## Std maturity evidence: [tools/std-evidence.md](tools/std-evidence.md)

- `stdproven` (units, gotests, stress, race, racelong, fuzz, interop, invariants, harnesses, hash) and `stdproven-offload.sh` batches.

## Measuring: [tools/measuring.md](tools/measuring.md)

- Which tool answers what: `xo bench --ab` decides a speedup; profiles explain where time goes.
- `xo bench --ab` rules: where it runs, one per measure job, both sides built first, loaded rounds and `--max-load`.
- Checks kept (`scripts/faultsites`); spill reports; worker count.
- Code size: `xo dev size --by-cause`, `scripts/sizebreak`, `scripts/codesize.py`.
- Placement claims; ceilings before building; fewer instructions is not faster.
- Bench twins: `scripts/twincheck`, C twins, twin.txt inputs.
- Build cache changes; a breakdown before any hypothesis; `HEAVY_CLASS=measure`.
- Codegen changes: internal/arm64 and code-size reports.
- Edit-build time; HTTP callgrind; who allocates per request.
- `xo version --json`; `scripts/asmnorm.py`; `scripts/fieldcheck.py`; XO0530 and XO0531.
- Signing: `scripts/sign-macos.sh`, `scripts/sign-windows.sh`; `scripts/cache-churn.sh`.

## Runs and hosts: [tools/runs.md](tools/runs.md)

- Waiting: never wait or poll; start the job in the background and act on the xw message its end brings.
- Gates on the Mac: `HEAVY_CLASS=gate heavy.sh NAME CMD...`; quick runs; bulk runs need `HEAVY_DARWIN=1`.
- Continuations, moving off a held lane, overflow to host 1.
- Lease first; heavyd's load rules; a heavyd restart; heavyd admission by policy.
- Main's xo prebuilt on the pass hosts.
- Gates on an offload host: `offload-gate.sh WORKTREE STEP...`.
- SDK stress; one Go test on another OS (`scripts/go-test-host.sh`).

## Pushing: [tools/push.md](tools/push.md)

- `pushq.sh WORKTREE --gated`: `--needs`, `PUSHQ_RAN`, `PUSHQ_RAN_HAND`, the gate record, `--done ID`.
- Gate scripts: `gatelib.sh`.
- Rebase or merge conflicts: `resolve-addadd FILE...`.

## xw and coordination: [tools/xw.md](tools/xw.md)

- `xw queue`, `xw task ack|start|gate|done`, `xw sessions`, `xw ack`, decisions and owner questions.
- Job ends arrive as messages; ccguard refuses status-only commands and polling reads.
- Alerts: wrong-class, hangs, RUNAWAY, SPIN, stragglers, orphans; `xw alerts`, `xw digest`.
- `xw std`; main check reruns and bisects; the agent rules registry ([agent-rules.md](agent-rules.md)); `xw isdone`.
- Push holds; the web view; when xw is down.
- Numbers: `adr-claim.sh SLUG WHO`.
- Before a run: `xw preflight`; origin claims: `scripts/shipped-in.sh`.
- ccguard, the Claude Code hook: what it blocks and what to run instead.

## Coming

- `dbg` in pure and no-GC code (0265), vet hints for
  copy-modify-store (0266).
