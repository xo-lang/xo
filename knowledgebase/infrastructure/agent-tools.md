# Agent tools: what exists, and when to reach for it

One index of the tools built for agents working on Xo (owner,
2026-10-18: make sure every agent knows them). Each entry names where
its full documentation lives. Last verified: 2026-10-18 (main 41a6afe2).

## Symptom to first tool (owner, 2026-11-18)

Reach for the row's tool first. Build a hand made diagnostic (a DIAG
build, ad hoc counters, println) only when the row's tool falls short,
and say in the report which tool you used and, if none, why; a missing
tool is an xw task, never a quiet workaround. Each tool's details are in
the section named, or in toolchain.md.
`xw task start ID [--kind memory|perf|hang|miscompile|flaky|evidence]`
prints this table's rows for the task's kind (from the title when no
--kind), and a bug fix or perf task is closed with `xw task done ID
"tool: NAME"` (or `"tool: none, WHY"`): without that line xw warns and
`xw check` raises a no-tool-line alert (xw #340, workstream 286f38d).

| Symptom | First tool | Then |
|---|---|---|
| Resident size larger than the heap explains (where is the memory) | `XO_HEAPSTATS=maps PROGRAM` (decision 0763; `maps,json` for a script; `kill -QUIT PID` on a running server prints it after the dump): every mapping with its owner, mapped and resident size, and totals per owner | a hand read of `/proc/PID/maps` or `vmmap` only for what the report calls `other` |
| Memory grows (RSS creep, a server that only grows) | a running server's timed snapshots, `xo prof http://HOST/debug/heap` (decision 0325), else `XO_PROF=heap` (default rate: RATE=1 overflows the sample table within an hour) snapshots at two `debug.mem_label` times (`XO_PROF_HEAP_AT`), `xo prof`, then `go tool pprof -base early.pprof late.pprof` (`-tagfocus=5MiB` for one size): names the call sites holding the growth | `XO_HEAPSTATS=1` (`=waste`, `=pages`) for the heap by size class at exit; `/proc/PID/smaps` for mappings outside the heap; `XO_THP=off` to rule out huge pages |
| A leak at exit, a use after free, an overrun | `xo run --check=all .` / `xo test --check=all ./...` (decision 0638) | `xo debug` at the reported site |
| Too slow | `XO_PROF=cpu` / `xo run --profile=cpu`, callgrind for instruction counts | `xo bench --ab` is the only proof of a speedup (decision 0340); a slow build: `xo build --phase-times` before any hypothesis |
| Where a linux run's time goes: user against system CPU, blocked in which syscall, context switches (no strace on host 2, `perf trace -s` hangs under load, WSL has neither; task #1868) | on the host: `go run ./scripts/proctime -- CMD ARGS` (or `-pid PID -for 30s`): the run's rusage (user, sys, max rss, voluntary and involuntary switches, faults), the share of thread samples running, sleeping and in disk wait, the syscalls and wchan points blocked threads sat in, and threads by CPU; it samples /proc every `-every` (20 ms) over the process and its descendants | a sampled syscall share is wall time, not a call count; for a call count or latency per call, strace (a host install: owner OK) |
| Slow on one linux host only, the same on the Mac | on that host: `perf record`, then `perf script -F ip \| sort \| uniq -c` mapped with `go tool objdump` (gotchas/perf-annotate-empty-on-host2.md) | a load whose block covers a store of the same iteration (gotchas/host2-store-forwarding-stall.md); alternate the A and B binaries in one lease before blaming the host |
| Hang or deadlock | `xo debug -p PID --batch -c tasks -c 'task N bt' PROG` (attaches, lists every task and what it waits on, detaches) | `--race` on llvm for a data race; the crash report and `xo dev symbolize` for a fault |
| A hot loop slower than its code should be (register pressure, float conversions; a codegen gap before a port finds it) | `xo dev spills [--func=TEXT] [--profile=SUMMARY.txt] FILE.s...` over `xo asm DIR > F.s` or `xo test --std-module=std/M --asm=F.s` (task #392): each innermost arm64 loop's stack stores and loads, calls and redundant conversions (fcvt round trips), ranked; `--profile` weights by the CPU profile's flat share | `scripts/spills.sh XO OUTDIR` over all of std and bench (Measuring); `XO_DUMP_FN` for the loop's MIR |
| Wrong output, miscompile | `xo dev bisect-pass DIR` (`--backend=llvm` searches LLVM's passes too), `XO_PASSES=-name`, `XO_LOWER=-name`; only an xo built natively compiles DIR wrong: `scripts/bisect-pass-self.sh` on that host | `reduce-diff.py --crash` to shrink; `xo dev dump ssa --fn=NAME` |
| Fails on main, worked before | `scripts/bisect.sh` (Testing); on a host for a failure seen only there: `amd64-run.sh REV NAME script scripts/bisect.sh TEST GOOD BAD` | message the lead with good and bad commits |
| Fails on one host only | "A failure seen on one host only" below: observe on that host first | |
| Flaky or rare failure | `stdproven stress` / `race` sharded to the offload hosts (Std maturity evidence) | a failing seed or count kept as the regression test |
| Flaky golden or nondeterministic build | `xo dev repeat [--backend=B] [--builds=N] [--runs=M] [--env='XO_SEPCOMP_LLVM=1'] DIR`: N fresh builds (each its own empty `XO_BACKEND_CACHE_DIR`, binary cache off), M runs of each; prints each distinct output once with its count against want.txt, and the binary sections and cached files that differ between builds; exit 0 stable, 1 not (task #630, replaces hand flake/determinism loops) | the golden itself, or a codegen test on the differing section |
| Metal engine slower than another engine on the same prompt: is the GPU idle or busy (xo-lang/llm:engine/metal) | `XO_METAL_CBLOG=1` on the engine run: one stderr line per batch (parts, busy_us, gaps_us, lead_gap_us since the last batch, span_us, encode and wait microseconds); another engine's process gets `speed1005`-style tap that swizzles command buffer commit and logs GPUStart/GPUEnd (cbtap.m, kept beside the task's scripts, observes only) | busy near wall: rank kernels with `XO_INK_KPROF=2`; gaps large: fewer commits or waits per chunk. Task #1051 (2026-11-28): ours busy 3,410 ms of a 3,441 ms wall, so the gap to oMLX was busy time, not idle |
| Leftover or stuck processes on the Mac (loops, stopped runs, idle ssh, orphans) | `python3 scripts/lead/rogueproc.py` (reports only; xw runs it every 2 hours and alerts the lead) | check the PID's command again, then `kill PID` only for a process your session started; the rest go to the lead |

Environments come from the scripts, not from memory: `pushq.sh WT
--needs` names the gate's checks, `offload-gate.sh` picks the pass/fail
host, `heavy.sh --status` shows every lane, and the env files hold each
host's slots and paths. A run placed by hand (an `OFFLOAD_ENV`, a
lane's `-max`) says why in its report.

## Finding code (decision 0261)

- `xo def NAME`, `xo refs NAME`, `xo type FILE:LINE:COL`, `xo doc NAME`
  (a type's methods), `xo symbols [DIR] [--pub]` (the directory's own
  declarations; at a root with no .xo files of its own it names the
  directories below that have them; `--file=F.xo` or a .xo argument for
  one file, `--module=std/json` or `native/llrt/pool` or an import path
  for one module, 2026-10-21); `--dir=DIR`. Output is compact text, a
  record a line, everywhere (decision 0386, 2026-10-26: the old JSON
  default printed `xo symbols --dir=compiler/ssa` as one 540 KB line):
  symbols `kind name  file:line  signature`, refs `file:line:col
  context`; `xo symbols [--dir=D] NAME` filters by name (substring, or
  `check_*`), `--limit=N` on symbols and refs, `--doc` adds symbols' doc
  comments, `--json` is JSON a record a line for scripts. Pipe through
  grep or head freely; prefer NAME and --limit over a whole listing.
  A running `xo serve` (in its own terminal or as a background task)
  answers repeated lookups inside a module from its cache until a file
  under the module root or std changes (decision 0283 stage 1,
  2026-11-05); without one each lookup checks from cold (0.2 to 0.7 s
  on compiler/). Opt in (decision 0283 prototype, 2026-12-06): a server
  started with `XO_SERVE_INPROC=1` also runs `xo test` from a client with
  `XO_SERVE_TEST=1` in a kept worker (host 1: 465.5 to 336.5 ms a
  one-line edit of a 10-file module; the worker is about 0.5 GB).
- `xo api-diff [--json] MODULE REV [REV2]` (decision 0765, task #818,
  2026-11-23): which top level declarations of a std module (`std/json`)
  or a module directory changed since REV (to REV2, default the work
  tree), by tokens, so docs, comments, layout and moves are no change.
  `surface KIND NAME: WHAT` for an exported one whose surface changed,
  `body KIND NAME` for the rest; exit 0 none, 1 body only, 2 surface,
  3 error. Std's export rule applies: a std module std/merged.txt does
  not list exports every item, and std/native files are implementation.
  Use it to tell whether a std diff needs a std/changes entry or a
  CHANGELOG Breaking line.
  Use them instead of grep for declarations, callers, types, and to check
  that a method exists before calling it (`Map.update` existed while
  agents guessed `update_or`, 2026-10-18).
- Names (decision 0289, the same in def, refs, doc, and `xo query`): write
  them as code does: `check.Checker.check_dirs`, `Str.find`, `j.f` for
  `use std/json as j`, `main.f`, `std/tls.client`. A method or field
  is named by its type, not by a value: `xo refs G.label` lists every
  `g.label(...)`, `b.g.label(...)` and `mk().label(...)`, while `g.label`
  (a value, not a type) answers every member named `label`, each with its
  references, and says first that the answer is by name, not by `g`'s
  type (task #2059; before, it missed and named the `Type.label`
  candidates, 2026-11-11). Only a two part `X.member` is answered by
  name; `mod.var.member` still misses. Std and runtime
  modules load when named (`tls.client`, `pool.park_wait`), so
  `xo refs pool.park_wait` finds tasks.xo's call too. A runtime name is
  qualified by its file (`pool.park_wait` in std/native/llrt/pool.xo);
  refs lists the calls inside std and the runtime (their bodies are
  checked for it), from a program's directory, `--dir=std/native`, or
  `--dir=std/native/llrt` (each runtime file its own module there, so a
  bare `park_wait` lists pool's, poll's, and tasks'). A miss suggests the
  std functions of that name (`nosuchmod.park_wait` -> `pool.park_wait`).
  `--dir` may be a workspace or repository root; a module there whose
  `use go` or `use c` binding is missing (the xo checkout's
  examples/realtime-control), or whose requirement is not in the module
  cache, is left out and the rest checked, and the answer names it
  (`"skipped"` in JSON, a `note: skipped` line in text).
- Prelude names: an unqualified name resolves to the program's own
  declaration first, so in the repository `File` is compiler/parser's,
  not the prelude's file handle. Write `prelude.File` (`prelude.Map.get`)
  for the prelude's. When the program's declaration hides a prelude one,
  def and doc say so: a `note: the prelude also declares File, hidden
  here by the program's own: xo doc prelude.File` line in text, a
  `"prelude"` key in JSON (2026-11-03, cmd/xo TestDocPreludeHidden).
- A root's check skips every `testdata` directory, as each DIR/... walk
  does (decision 0210), so the program goldens under
  internal/*/testdata are not searched: refs names the directories it
  left out (`"testdata_skipped"`, a `note: not checked` line), and
  `xo refs --testdata` checks them too. With XO_STD unset, def, refs,
  type, doc and symbols read the std of the tree --dir is in (a `std`
  directory holding prelude.xo, or a checkout's std/), not bin/../std:
  another checkout's bin/xo run in a worktree answers from the
  worktree's std (2026-11-04; before, the calls resolved to the other
  std and only the declaration was listed). At a root, refs checks only the
  modules whose text spells the name's last segment as a whole
  identifier (a module that does not cannot refer to it; 2026-10-26):
  inside those, a function body that spells none of the names is not
  parsed or checked (Checker.body_words). At the xo root with
  --testdata, `trim_prefix` (350 refs) takes 1.35 s and 1.0 GB (was
  15.5 s and 5.8 GB), `json.decode` 0.8 s and 0.7 GB,
  `Str.contains_where` 0.46 GB (Last verified: 2026-10-26);
  XO_REFS_SPELL=off checks every module and body. def, doc and
  symbols by name, and query def, api, imports and deps, check no
  function body at all (Checker.decls_only), and query callers only the
  bodies that spell the name: def at the xo root 0.38 s and 0.38 GB, doc
  0.53 s, query callers 0.38 s; in compiler/ 0.24 to 0.37 s (was 1.1 to
  2.3 s and 1.8 to 2.7 GB; Last verified: 2026-10-26). type FILE:L:C,
  query type and query effects still check every body (0.2 s, and 1.1
  to 1.4 s for effects). XO_LOOKUP_EAGER=1 checks every module and body
  for every lookup (TestAgentLookupsEager compares the two). Two modules
  under a root with one module path (the xo checkout's
  `example.com/notes` three times) are checked once: the first, and the
  others named (`"same_path"`, a `note: not checked` line); look one up
  with `--dir` (2026-10-26: their references were missing silently).
  `xo check`, vet and query check each such module on its own. Refs of a std name checks
  only the std and runtime files whose text spells the name: 0.08 to
  0.4 s for a rare name, about 1 s for a common one (`find`, `push`),
  where every std module was checked before (1.2 to 1.8 s on a quiet
  Mac, 5 s under load). `xo refs A B C` answers several names from one
  check (JSON `{"results": [...]}`, in order; exit 1 when one has no
  answer): use it for a sweep instead of one call per name. Last
  verified: 2026-10-26.
  Last verified: 2026-10-21.
- Evidence program check (task #2019, gate step `evidence`, required by
  gatelib.sh gate_required_steps for a change under
  std/evidence/MODULE/{stress,scaling,interop}/): each such directory's
  main.xo builds with the change's xo, its scripts pass `bash -n`, and a
  Go twin under it (a go.mod) passes `go vet` and `go build`. A row's .md
  needs no step (an evidence-rows-only push still goes with no gate).
  Last verified: 2026-12-11.
- Public-tree guard (task #1815, gate step `pubtree`, gate-needs.txt for
  internal/repotest and top-level scripts/ changes): internal/repotest and
  the target branch sweep in a clone of HEAD without the paths the public
  mirror leaves out (scripts/publish-removed.txt, kept in step with the
  owner's publish.sh), with the gate's xo copied in; a test that reads
  scripts/lead/ fails in the private gate instead of first in public CI
  (#1813). Last verified: 2026-12-08.
- Mac step (task #2164, gate step `darwin`, gate-needs.txt for
  std/native/llrt, std/native/rt*.xo, sys_darwin, compiler/macho and
  compiler/xo/stdcache.xo or sepenv.xo; about 1 minute):
  `HEAVY_CLASS=gate heavy.sh NAME bash WT/scripts/gatelib/darwin-step.sh WT`
  on the Mac (a darwin xobuild of the tree, a near build smoke against the
  merge base's std in private caches, cmd/xo's darwin memory tests from
  scripts/lead/darwin-cmd-tests.txt), then `PUSHQ_RAN_HAND="darwin: NAME"`.
  A gate on a linux host prints a note and does not name it (#2161 and
  #2163 passed every linux gate), also when named (public gate.yml names
  it). A new proving step goes in gatelib.sh's GATE_PROVE_ORDER and in
  gate.sh's named-step case arm, or every public gate stops at "unknown
  step" (#2187; scripts/lead/gatesteps_test.sh checks it). Last verified:
  2026-12-14.
- Platform-port class guard (task #362, gate step `targetbr`, gate-needs.txt
  for std/native and std/llrt changes; about 15 s). internal/repotest
  `TestTargetBranchesExercised`: each branch of a reached std/native
  function that only some targets take (a folded `target.os`/`target.arch`
  test, a `layer()`/`os()` number, a runtime layer variable) must be
  reached on a lane building for one of them (laneDirs: all goldens on
  linux and darwin arm64 and linux/amd64, scripts/docker-amd64-sample.txt
  on Windows, riscv64's goldens, wasm goldens minus wasm_unsupported).
  `TestWasmNativeOnlyGuarded`: no rt.* call the wasm backend lacks (and
  arm64 and llvm lower) is built for wasm unguarded. Allow lists:
  internal/repotest/testdata/target_branches_allow.txt (`FILE FUNC
  TARGETS # REASON (#TASK)`, or `* * TARGETS` for a lane not scheduled
  yet) and wasm_native_only_allow.txt. Run: `XO_TARGETBR_SWEEP=1
  XO_CLI=bin/xo XO_STDCOV_JOBS=8 go test -run 'TestTargetBranchesExercised|TestWasmNativeOnlyGuarded' ./internal/repotest`;
  `XO_TARGETBR_WHY=FILE:FUNC[,...]` logs the call chain to it per lane (or
  "not reached"). A miss: add the golden that reaches the branch to the
  lane's list (Windows: run it first with `OFFLOAD_ENV=offload-win.env
  amd64-run.sh REV NAME GOLDEN...`, about 10 s).
- `xo dev edges [--out=FILE] DIR` prints every reference the checker
  resolves in DIR's program, one tab separated line each: the function
  whose body holds it, the declaration it names (path, line, name), and
  the reference itself (path, line, column, name). It is the resolved
  reference graph a name scan cannot give: `s.find_where(f)` resolves to
  `Str.find_where` although the receiver written is a variable, not a
  type. `scripts/stdcoverage -edges=DIR` reads a directory of its .tsv
  files and reports the name scan's coverage against it (2026-10-25: of
  1455 declarations the scan over-claims 129, 86 of them with no
  collision to explain them, and misses none; 43 are interface dispatch,
  which needs implementation edges). A `use go` or `use c` program needs
  its binding first, or the command exits 1 naming it. Since 2026-10-30
  (decision 0381) the std graph (the edges whose sites are in std's
  files, the same for every program checked by one xo over one std) is
  cached once under `<backend cache>/edges/` and a program is checked
  alone (about 0.3 s against 16 s with std's bodies): the first program
  after a std or xo change pays the full check and stores the graph, the
  rest read it; `XO_EDGES_CACHE=off` checks std's bodies with every
  program, `XO_BACKEND_CACHE=verify` does both and compares,
  `XO_CACHE_STATS=1` says hit or miss. The full sweep below (1035 programs,
  2026-10-30) takes 202 s with the cache against 18.3 s a program
  without (about 5.3 hours projected; 3.5 to 4 hours for the 890 of
  2026-10-26), measured on the linux/arm64 host; the output is byte for
  byte the uncached one (ten programs checked all four ways). Last
  verified: 2026-10-30.
- `xo dev deprecations [--check REV]` (decision 0775): std's
  `// xo:deprecated` markers, `due` ones may be removed this minor;
  `--check v0.N.0` fails on a pub std declaration removed without a
  marker at that release (TestStdChecks runs it). Last verified:
  2026-12-01.
- `xo edit [--dry-run] rename OLD NEW` renames functions, methods,
  constants, types, fields and enum variants (`Type.member`), and
  interface methods (`Iface.m`, with every implementing type's method),
  every place they are written; a Json or SqlRow field keeps its wire key
  (`new as "old"`); `--dry-run` prints a diff. Last verified: 2026-10-21.
  The edit's second check reuses the first's std parses.
- `xo check --wip DIR` while an edit is half done: unused bindings and
  imports (XO0110) and unused computed values (XO0209) are warnings, so
  only the errors that matter show; check without it before reporting
  done (decision 0293).
- `xo check --support DIR` for code a native build compiles: plain `xo
  check` accepts what only the native backends reject (XO1201, such as a
  test's own struct converted to `Fs`), which a build then fails on
  (gotchas/test-fs-wrapper-not-native.md). It lowers every function and
  test block of DIR's modules, a library's too (decision 0523); in a workspace check,
  other modules only for a walk (`DIR/...`) or `--support-all`.
- `xo vet` takes a `.xo` file, a std directory (`xo vet std/native/llrt`,
  every runtime module in one check, 0.6 s), or `--std-module=M`.

## Writing low-level arithmetic

- Int word methods (decision 0260, on main since 34dab50f):
  `wrapping_add|sub|mul`, `wrapping_shl`, `shr_logical`,
  `rotate_right[32]`, `swap_bytes`, `mul_hi_unsigned`,
  `lt_unsigned`/`le_unsigned`, lowered to the same instructions as the
  rt.int_wrap intrinsics (spec/std.md). std uses them throughout;
  internal/repotest TestStdUsesWordMethods rejects `rt.int_wrap` and
  `rt.u64_mul_hi` in std outside the methods' bodies.

## Debugging a wrong program or a fault

- Memory errors (decision 0638, 2026-11-14): `xo run --check=all .` or
  `xo test --check=all ./...` (arm64 or amd64) runs with the free check
  (a use after free faults, a write after free ends with status 70), the
  guarded records (an overrun faults) and the failing leak check (blocks
  live when main returns: the report, then status 1; a test that leaks
  fails). Use the flag rather than exporting the variables: an exported
  XO_LEAKCHECK also makes xo itself report. `xo build --check=leak`
  keeps the check in a binary run elsewhere (XO_LEAKCHECK=0 turns it
  off there). LLVM and wasm take leak only.
- `xo debug` (decisions 0253, 0504; in 0.40.0, macOS arm64, Linux and
  Windows amd64) is Xo's own debugger: reach for it before adding
  println or rerunning with guesses (lead, 2026-11-05). Scripted for
  agents: `xo debug --batch --timeout=30s -c 'break main.xo:18' -c run
  -c locals -c bt -c 'print v.field' PROG [ARGS]` echoes each command
  and its output; `--json` prints one JSON line per command (spec 11.5);
  `--timeout` ends the program instead of waiting forever. A hung or
  deadlocked program: `xo debug -p PID --batch -c tasks -c 'task 3 bt'
  PROG` attaches, lists every task and what it waits on, and detaches,
  leaving it running (every platform above; on Linux, Yama's
  ptrace_scope 1, the offload amd64 host's WSL among them, allows -p
  only on xo's own descendants: the error says so). PROG is a
  native build with its debug information (any build but -s or
  --release). On the Mac xo needs the debugger entitlement and Developer
  Mode (`xo debug -h`). Run it under heavy.sh like any repro.
- A native program that dies on a hardware fault (SIGSEGV, SIGILL, an
  access violation) prints a crash report (decision 0343): the first
  line, the registers, `frames:` and a `traceback:` with files and
  lines. When the traceback is missing (it timed out or faulted) or the
  binary was stripped, `xo dev symbolize PROG < REPORT` names the
  frames from the unstripped PROG (2026-10-22).
- `XO_PASSES=-name,...` turns optional passes off; `XO_PASSES=+name`
  turns on one a target leaves off (none today: hollow is on for
  darwin/amd64 too since 2026-10-26);
  `xo dev bisect-pass
  DIR` finds the first pass that changes a program's output
  (`--ref=go|off|want`: the Go backend's run, every pass off, or DIR's
  want.txt). When every pass on matches and every pass off does not, it
  names the first pass the run needs instead ("first needed pass", task
  #459): code that relies on a pass, as std's sort_in_place relied on
  addr_keep (#461; at b691c5cd2^ `--ref=want` on golden addr_keep_cross
  named addr_keep in about a minute, and reported no divergence with
  b691c5cd2's prelude). Use `--ref=want` or `go` there: `off` takes the
  broken run as the reference and names an unrelated pass (map_core).
- A miscompile inside xo (task #459, 2026-11-20): when only an xo built
  by the native backend on a host compiles DIR wrong (#446: the xo built
  on linux/amd64 compiled native_json wrong, a binary cross built on the
  Mac ran right), `xo dev bisect-pass --self=TOP DIR` bisects the passes
  of xo's own build: each step builds TOP's compiler/xo with a pass
  prefix and has that xo build and run DIR (reference `off` or `want`).
  On the linux/amd64 host, from the Mac: `amd64-run.sh REV NAME script
  scripts/bisect-pass-self.sh --ref=want DIR` (REV committed; each step
  is an xo build, so a run takes several leases of the amd64 lane's 45
  minutes: start the same command again and it resumes from the attempts
  saved under ~/xo-work/bisect-self/COMMIT-DIRNAME).
- The LLVM backend (task #1970, 2026-12-11): `xo dev bisect-pass
  --backend=llvm DIR` bisects xo's optional passes as above, and when the
  run diverges with all of them off it searches LLVM's own passes with
  clang's `-opt-bisect-limit` (through a clang wrapper it writes under
  --out; LTO off) and names the first diverging one from clang's BISECT
  line. With llvm, `--ref=off` is xo's passes off and clang at O0. On the
  Mac, the NaN probe of #1959 named `InstCombinePass on x.main` (pass
  29539) in about 4 minutes. `--prog-backend=B` builds DIR with another
  backend than the bisected one, and `--prog-cache` builds it with the
  backend and front end caches on in a directory emptied each attempt
  (#1853: an LLVM-built xo crashed only on the front end cache's path):
  `scripts/bisect-pass-self.sh --backend=llvm --prog-backend=arm64
  --prog-cache --ref=want DIR` bisects an LLVM-built xo.
- `XO_PASSES=+deadw,+deadw_poison` (decision 0624, 2026-11-13): with
  +deadw a returned enum's words past its active variant are not
  written; +deadw_poison writes 0xDEADBEEFDEADBEEF there instead. Run a
  suspect program or golden under it when a crash or a wrong value
  might come from code reading an enum word it should not: the poison
  faults when followed as a pointer and shows up in printed values.
- `XO_LOWER=-name,...` turns optional SSA builder lowerings off
  (2026-10-21; compiler/ssa lowerings.xo lists them: `eq_lower`, the
  `a.to_lower() == b.to_lower()` rewrite, and `user_cap_call`, decision
  0307's dispatch on user capabilities, which then work only for the
  runtime's own): bisect inside a commit that changed what the builder
  emits, as XO_PASSES does for the native passes. A wrong name fails and
  lists them; the front end cache keys on it; a new lowering is added
  to lowerings() and gated with `b.lowering_on("name")`
  (TestLoweringsListed fails when they disagree). `xo dev dump ssa
  --fn=NAME` with and without it shows the difference.
- `reduce-diff.py --crash` shrinks a failing program; property tests
  keep the failing program, print the build's output, the culprit pass,
  and the reduced program.
- What the inliner and the register allocator read (2026-10-21):
  `xo dev dump ssa --fn=NAME --stage=build|unwind|landings|cleanup|rc DIR`
  prints only the functions NAME names (`Type.method`, `name`, or with
  the module's name before it: `flate.InStream.push`) after that pass; a
  non generic function main does not reach is declared as a root, so a
  std function works from any program directory. `xo dev dump asm
  --ssa=rc|inline --fn=NAME DIR` prints them after the passes or after
  the native inliner (a function every caller inlined is gone from
  inline; `call sq` becomes its body). `--stage=rc` marks borrowed
  parameters (`borrow v1`). Without --fn the dump is as before.
- A test build's functions (task #1023; found in #1022, where a crash showed only under `xo test`): `xo dev dump
  ssa --test [--fn=test.N] [--stage=rc] DIR` and `xo dev dump asm --test --ssa=rc|inline --fn=test.N DIR` dump
  the module's test blocks (`test.0`, `test.1`, in file order) and the generated `main`; without `--test` a
  module with no `main` answers "no `main` function in the root module". The dump reads `XO_PASSES` as a build
  does (since task #1023; before, a pass turned off left the dumped code unchanged). `xo dev dump asm --fn=test.N --test
  DIR` (and `xo asm --test --fn=test.N DIR`) print the build's own code of a test block (`xo test`'s fuzzed
  property tests are not in it). One limit remains: the whole `xo dev dump asm`, without `--fn`, runs the
  dump's own pipeline, which may differ from the build's code. For the code a test really ran,
  disassemble the test binary: it is under `<user cache>/xo/testbin/run/` (set `XO_CACHE_HOME`, or `HOME` for
  an xo older than 114c6a8848, to find it alone), `nm -n BIN | grep test_2e1` gives `test.1`'s address and
  `objdump -d --start-address=..` its code; a crash report's `lr` names the call.
- The machine code the build makes for one function (task #468,
  2026-11-20): `xo asm --backend=arm64 --fn=NAME DIR` (`--fn` repeats;
  amd64 too, not llvm) prints only NAME's sections of `xo asm`'s text,
  from the build's own pipeline (packed byte lists, `XO_PASSES`, every
  build pass). Since task #753 (2026-11-23, decision 0750 step 2) it
  generates only NAME and what it reaches, after the whole program's
  inlining, so the code is the build's (`XO_ASM_FN_EMIT=off` generates
  everything and filters the text). `xo dev dump asm --fn=NAME DIR` without --ssa runs that
  same build (its old output came from the dump's own pipeline and was
  not the build's code; it printed every function). `--fn=NAME` matches
  the same way for dump ssa, dump asm and `xo asm` (`ssa.named_in`): a
  bare NAME names that function in every module (`main` is the
  program's main and std's `cabi_c.main`; `InStream.push` is
  `flate.InStream.push`), a qualified `pkg.NAME` names that module's
  function alone (`cabi_c.main`), and `main.NAME` the program's own
  (`main.main`). Last verified: 2026-11-20.
- `XO_POISON_FRAMES=1` fills frame slots with a poison pattern, so a
  read before a write shows up at once.
- `XO_DCE=off|debug|list` controls and lists native dead function
  removal.
- `XO_TRACEBACK=locals` (decision 0268): a native fault report lists each
  frame's variables under it (Int, Float, Bool, Str text, a list's first
  elements, struct fields, enum variants), read from the program's own
  DWARF; `<unavailable>` means the frame no longer keeps the value.
  Off by default; toolchain.md has the details.

### A failure seen on one host only (lead, 2026-11-10)

Observe it on the host where it fails before reproducing it anywhere else:
`strace -f -tt -e trace=network` (with `-xx -s 400` for packet bytes), the
service's journal, `ausearch -m avc` and `-m SECCOMP`, all read only. On
2026-11-10 the 0568 log's uploads to R2 timed out only on the OCI host; about
40 minutes of container repros all passed, while one strace on the host showed
xo dialing addresses built from the wrong DNS reply (std's resolver mixed the
A and AAAA answers that arrived 0.1 ms apart). A host that is hosting only
(the OCI host) gets read only checks from the lead; never restart its services
yourself.

## Testing

- Golden selection by binaries (decision 0657, 2026-11-15): the arm64
  step builds every golden with the merge base's xo and with yours (each
  side's std at one path, caches off) and runs TestGoldenRun and its
  variants only for the goldens whose binaries differ with the build-info
  id masked, plus those a side could not build, those that use C, and
  those whose directory you changed (scripts/golden-bin-select.py). The
  log's `arm64 goldens:` line counts each kind; `$XO_GATE_LOGS/bin-select-base.txt`
  holds the base's build. Every golden runs for a change to the golden
  tests, internal/xotool, scripts/xobuild or the selector. Off by
  default since 2026-11-15 (E on host 2: arm64 step 1,006 s with it, 912
  s without; a selection mode is on by default only after a measured net
  win on its host): `XO_GATE_BIN_SELECT=1` turns it on; the continuous tier runs
  every golden on main. Traps: gotchas/binary-compare-build-id-and-paths.md.
- Golden selection by inputs ((B) of the gate-time plan, lead, 2026-11-15):
  the llvm step first runs `xo build --list-inputs` on every golden (about
  11 s for 742 on the Mac). When no golden reads a changed file, no IR is
  built. When at most `XO_GATE_IR_SCOPE_MAX` (300) do, the base's and
  HEAD's IR are built for those goldens alone; a std/csv.xo probe took 39 s
  to select, where the base's whole manifest took 385 to 509 s. A compiler
  or removed std file change, or a larger scope, goes through the IR
  manifests as before. std/rt (the Go backend's runtime) is no IR input:
  TestGolden runs LLVM alone (2026-11-17, #275: a std/rt/http.go edit beside
  std/http.xo made the scope "all" and took 1,354 s to select; 119 goldens
  without it). `XO_GATE_IR_INPUTS=0` turns it off; the continuous
  tier (ctier.sh, below) runs every golden (LLVM: a fifth a run, all five
  in 5 runs).
  The sanitizer goldens (TestGoldenTasks, TestGoldenASan) in a gate:
  the selection plus the touched area's (an HTTP change the network
  goldens, a scheduler or race change the concurrency goldens), every one
  for a runtime core, other runtime, LLVM backend or driver change
  (`gate-areas.py --san`, log line `llvm sanitizer goldens:`; task #1451).
  ctier runs every sanitizer golden within 4 runs: a sanitizer-only
  quarter each run (`llvmsan:K/4`, `XO_GATE_LLVM_SAN_SHARD`; task #1452).
  A gate that builds its base's whole manifest (a compiler change, or no
  manifest for the base) shares it into the host's `/work/in` under
  irman's name with a `.gate` mark (gate.sh `ir_share`, decision #87 of
  xw, 2026-11-17), so the next gate on that base and host reuses it; the
  log names the source, "(shared by irman.sh)" or "(shared by a gate)".
- Light push sets (owner, 2026-11-15, CLAUDE.md "Std Proven push"):
  `pushq.sh WT --needs` and the offload-gate planner ask only for
  - a std module outside xo's closure (`scripts/gatelib/xo-closure.txt`,
    the std files `xo build --list-inputs compiler/xo` reads; refresh
    with `go test ./internal/repotest -run TestXoClosureCurrent
    -update-closure`), and since #1269 (2026-12-04) a closure module's
    own `.xo` or `_test.xo` too, and since #1317 (2026-12-04) a closure
    module's `std/native/M_test.xo` (http, json, time, tls, x509, crypto,
    archive): `stdfast`, which runs per changed module
    (and, since #1317, `xo test --std-module=native/M` when
    `std/native/M_test.xo` exists: `std/M` does not run those)
    `xo test --std-module=M` (when it has `_test.xo` files; most std
    modules have none), then the same tests under `--check=free,guard`
    on arm64 and amd64 hosts (task #350, gatelib `gate_stdfast_check`;
    `XO_GATE_STDFAST_CHECK=0` skips it; the arm64 goldens run under
    the same check every 12 hours as xw's scheduled job
    golden-freecheck, `scripts/lead/golden-freecheck.sh` on host 2
    (xw-schedule.conf's OFFLOAD_ENV) under a memory lease of two slots
    that starts once 8000 MB are free (task #2146: it peaked at 7257 MB
    against a one-slot share of 7000) for at most 120 minutes, and a
    trapped golden is a sched-failed alert naming it; last verified
    2026-12-13), and its corpora (`TestStdCorpora/*/M` and `M*`,
    every backend: csv's take 15 s), `xo vet --cost --std-module=M`
    (every function of M lowered, 1 to 3 s a module; a XO0913, XO0914
    or XO0915 note that cmd/xo/testdata/vetcost-std-allow.txt does not
    list fails: TestVetCostStd's rule, gatelib `gate_vetcost_new`), plus
    TestStdChecks (stdgen -check no longer, decision 0746 stage 1, task
    #732);
  - a new std test file (std/**/*_test.xo the merge base lacks; any
    push, light or full set): `stdwasmnew` runs its module once under
    the tier stdwasm step's line (`xo test --backend=wasm --count=1
    --std-module=M`, Node's WASI, needs node) and fails unless the
    summary is `ok:` (task #579, gatelib `gate_new_std_tests`, gate.sh
    `stdwasm_one`): eight modules added 2026-11-10 to 11-18 failed
    only in tier 919 (gotchas/new-std-test-module-needs-wasm-skip.md);
  - a std module change (std/M.xo, std/M/, std/native/M.xo; not
    _test.xo) that 1 to 24 internal/llvm goldens `use std/M` for:
    `staleref` runs those goldens too (llvm and arm64; task #562, gatelib
    `gate_module_hits`, `GATE_MODULE_GOLDENS_MAX`): f2c5573a5's yaml
    message spelled a type name the code composes, so no removed string
    matched and two goldens broke on main. More goldens (std/http 138,
    std/json 62) are left to mainsmall on main (gate_module_goldens,
    #561). A sweep of 40 std commits on 2026-11-20: 16 added 1 to 24
    goldens, 6 over the cap, 18 none;
  - any std change (std/**/*.xo, std/rt/*.go) that removes a string
    literal some golden's want.txt still expects: `staleref`, those
    goldens on each backend that runs them (llvm `TestGolden/NAME` and
    arm64 `TestGoldenRun/NAME` for internal/llvm goldens, gen
    `TestGolden/NAME` for internal/gen's; task #435, gatelib
    `gate_stale_goldens`, `GATE_STALE_WHY=1` names the string). Only
    pieces of two or more words count (cut at `${...}`, `%v` and
    escapes) that no added line keeps; a sweep of 150 std commits on
    main (2026-11-19) flagged one, 164195274, whose native_sql and
    sql_decode goldens it left stale;
  - a closure change (compiler/, std/native, llrt, closure std
    modules): `selfbuild` and `seedbuild`, plus the one or two proving
    tests you name;
  - a std/native/llrt or std/native/rt*.xo change: `wasm` (the
    targeted TestSelfhostWasm, CLAUDE.md's per-push rule; task #1882,
    2026-12-09: llrt changes ran none, and 79 wasm goldens failed on main
    and shipped in v0.60.1); compiler/arm64, llvm and ssa: `codegen`
    (#1684);
  - no arm64, llvm, cmd or cross suites per push (the fast repo checks
    stay). `GATE_FULL_SET=1` restores the old sets.
  The full suites run on main back to back instead:
  `scripts/lead/ctier.sh` (run_in_background) gates the newest
  origin/main on one arm64 host (host 4, else host 3) with every
  golden, Go parity on every golden (`XO_GATE_GO_PARITY=1`) and no
  fail fast. Its steps include `sepcomp` (task #2134): the internal/arm64
  tests behind a whole-program guard (`skipWholeTier`,
  `xotool.WholeOnly()`, `sepDarwinEnv`), listed in
  `scripts/gatelib/sepcomp-tests.txt` (repotest TestSepcompTestsListed
  keeps it complete), with the backend cache on; every other step and
  gate skips them, since gate.sh sets `XO_BACKEND_CACHE=off` and the
  hosts `XO_TEST_SEPCOMP=0`. And `riscv64` (task #2172):
  `scripts/lead/riscv64-tier.sh` under qemu-user, std/native's test
  modules (LLVM) and `scripts/riscv64-sample.txt`'s goldens built with
  `--backend=llvm` and the native `--backend=riscv64`; it needs
  `/work/riscv64` (hosts 2 and 4: offload-gate leases only those for it)
  and fails elsewhere
  (the full tier, its only caller before, paused on 2026-11-22).
  hourly.sh runs the darwin ones on the Mac
  (`sep=` in its result) and tier.sh's separately compiled step the
  whole list. The ctier is linux only, so hourly.sh also runs cmd/xo
  on the Mac (`dcmd=` in its result, task #2162): `go test -short
  ./cmd/xo` (about 150 s), then the memory and peak tests -short skips,
  listed in `scripts/lead/darwin-cmd-tests.txt` (about 15 s). A failure
  is a "FAIL steps: dcmd" line, the same main-check alert. Before it,
  the darwin-only TestGunzipPeakMemory failure from ce92bc0bf0
  (2026-12-11) first surfaced at the v0.61.0 install check (#2161).
  Last verified: 2026-12-14. Runs go to `~/xo-lead/notes/ctier/runs.tsv`, a failure to
  `failures.txt` with the bad and the last good commit (the lead names
  the bisect owner), and `touch ~/xo-lead/notes/ctier/stop` ends it
  after the current run. A release candidate's run sets `CTIER_RELEASE=1`
  (task #1811): its steps and shards in lanes that run at once (ahead
  of queued gates only with `CTIER_RELEASE_URGENT=1`, the lead's flag
  for a real release; a dry run must not starve gates): LLVM ones on hosts 3 and 4 (one lane each), the others
  in 2 lanes on host 2, the longest first (the 0.60.0 run took 213
  minutes one leg after another); `CTIER_NOTES=DIR` keeps a dry
  run's records apart. A release run skips no golden, and while it runs
  heavyd keeps its lanes between steps and holds leases over 30 minutes
  off the pass lanes (offload.md, #1811). Last verified: 2026-12-09.
  A step on host 4 or 3 whose lease heavyd holds
  `CTIER_MOVE_MIN` (30; 0 off) minutes for the Mac's memory (the queue's
  "a memory lease waits for" line) is cancelled and run again on host 2's
  lane pass2 (task #1196, 2026-12-03; `CTIER_MOVE_STEPS`: arm64, cmd,
  corpora-all, not llvm or devllvm, which run host 2 out of memory), still taking the whole lane there; a
  wait for the lane's slots stays. Each step is its own lease, and the llvm step
  is `CTIER_LLVM_SHARDS` + 1 leases (4: shard 0 runs internal/llvm's
  tests that do not follow the golden selection, shards 1 to 4 a CRC-32
  share of the goldens each; gate.sh `XO_GATE_LLVM_SHARD=K/N` with
  `XO_GATE_LLVM=all`), `CTIER_SHARD_MIN` (120) minutes each, so waiting
  leases run between them (2026-11-15: one full llvm step held host 4's
  single slot 78 minutes while a 30 second lease waited 51).
  `CTIER_LLVM_SHARDS=0` runs it as one lease. gate.sh `XO_GATE_LLVM_PART=J/P` splits shard 0 into P parts packed by
  the seconds in `scripts/llvm-test-times.txt` (the last part runs every
  test the others do not name; task #1272, 2026-12-04); tier-mac.sh's host 3
  llvm uses 2 (`TIER_HOST3_LLVM_PARTS`). A run takes only one of
  those leases (#716, owner 2026-11-22): shard = the run's number (the
  rows of runs.tsv before it) mod `CTIER_LLVM_SHARDS` + 1, so 12 runs a
  day run every golden at least twice; the 12-hour tier runs them all.
  `CTIER_LLVM_SAMPLE=0` runs every shard each run, and a release run
  (`CTIER_RELEASE=1`) always does (task #1895). The devllvm step is
  `CTIER_DEVLLVM_SHARDS` leases (3, every run; 0: one lease) of
  `CTIER_DEVLLVM_SHARD_MIN` (95) minutes, shard K being line K of
  `internal/devgoldens/testdata/devllvm-shards.txt` (gate.sh
  `XO_GATE_DEVLLVM_SHARD=K/N`; TestDevLLVMShards checks that the lines
  cover all 1,037 programs once), the even shards on
  `CTIER_DEVLLVM_ENV2` (offload-arm64c.env, host 3) (task #1170: the
  whole step took about 170 minutes cold on host 4, past its 90 to 95
  minute lease, and looked hung because devllvm.json reports nothing
  until xo dev goldens ends). A push's gate with `XO_GATE_GOLDEN_TRACE`
  runs only the devllvm programs the trace names
  (`$logs/devllvm-select.txt` says which). A ctier "good" commit
  (the bisect's start) has passed only its run's llvm shard. Last
  verified: 2026-11-22.
  Golden pass keys (decision 0737 step 2, task #610): ctier passes
  `XO_GATE_GOLDEN_PASS_DIR=/work/golden-pass XO_GATE_GOLDEN_PASS_SKIP=1`
  (`CTIER_GOLDEN_PASS_DIR=` turns it off), so an llvm `TestGolden` or
  arm64 `TestGoldenRun` subtest whose binary (build-info id masked),
  golden files other than .xo, and run settings are identical to its last
  passing run on that host is skipped; a failed run drops the key. The
  12-hourly tier (offload-tier.sh) records keys and never skips. gate.sh
  merges the step's records (`go run ./scripts/goldenpass DIR`, the step's
  `NAME.pass.txt`: passed, skipped, run seconds saved, failed). The skip
  saves the run, never the build. Last verified: 2026-11-22.
  Input keys (task #1836): a subtest whose build inputs (xo's binary,
  `xo build --list-inputs`, the golden's files, the C compiler and its
  version, XO_* settings) match its last passing run is skipped before
  the build, logged as `cached pass: inputs identical to run R at SHA`;
  the merge line counts cached passes. `XO_GOLDEN_NOCACHE=1` builds and
  runs every golden (a bisect wanting real runs). Last verified:
  2026-12-08.
  Golden trace (decision 0737 step 3, task #678): offload-gate.sh passes
  `XO_GATE_GOLDEN_TRACE=/work/golden-trace` (`OFFGATE_GOLDEN_TRACE=` turns
  it off), so a compiler change's llvm step selects the goldens whose
  compile reached a changed function (gate.sh `golden_trace_select`, the
  `(sel-trace)` row of times.tsv, errors in `llvm-trace.txt`) instead of
  building every golden's IR first; it selects all when the host has no
  trace or the trace cannot answer (0737 lists when).
  `scripts/lead/golden-trace.sh [HOST_ENV...]` builds the trace on hosts
  4 and 2 (a plain lease each: no figure needs a quiet host); `scripts/goldsel/trace.sh OUT` builds
  one in a checkout with bin/xo. Its clang wrapper no longer marks giant
  functions optnone (optnone.sh, task #1093, removed in #1099): build_native
  (#1096) and the two inline_rt functions (#1099) are split, and xo's
  largest function is under 4,000 IR blocks. Last verified: 2026-12-01.
- The loops under launchd (#80, owner 2026-11-15: a loop started from a
  session died with it): `launchd-install.sh ctier|mainwatch` (installed
  by install.sh) runs `~/xo-lead/agents/NAME.sh` as `org.xolang.NAME`
  from a login zsh, restarted after a failure exit only (so a ctier stop
  file's clean exit stays stopped), output in `~/xo-lead/logs/NAME.log`;
  `uninstall` removes it. `mainwatch.sh` is mainwatch2.sh's loop (the
  2-hourly hourly.sh, its windows and spacing) that keeps going after a
  failing check: xw's main-check alert reports it. A check waits up to
  30 minutes for the Mac's 1-minute load to fall under 20, then runs
  anyway; its hourly.log verdict ends `[Mac load L at the start, ...]`,
  with `(over 20: a timeout may be the load)` when it ran loaded (lead,
  2026-11-16; `MAINWATCH_LOAD_MAX`, `_WAIT`, `_POLL`). At every wake and
  every 30 minutes of a wait it runs the installed diskguard.sh (Go's build
  cache trimmed by age under 200 GB free, an xw `disk.low` event under 100;
  trims and alerts in notes/lead/diskguard.log; scripts/lead/diskcap.sh,
  task #303, keeps each pile under a cap: xw's alert loop runs it
  `--real` every 2 hours (decision #124, workstream (private commit)) through
  heavy.sh's bulk class as `diskcap-EPOCH`, from origin/main's copy;
  idle worktrees are listed to their owners, never removed). Each loop writes a
  heartbeat at every wait (`~/xo-lead/xw/beat/NAME`: due epoch and what
  it waits on), and xw raises `loop-stale` when one is overdue. Stop a
  session's copy before installing (mainwatch2.sh in the lead's session;
  ctier's loop with its stop file at a run's end), so two never run.
- Fail fast (lead, owner approved 2026-11-15): the first gate step that
  fails stops the gate. Steps still running are stopped (their output
  so far in `$XO_GATE_LOGS/STEP.stopped.txt`), the rest are skipped, and a
  `FAIL-FAST: STEP failed ...; stopped while running: ...; not run: ...`
  line names them before the exit 1. A pre-check runs first, after repo
  (`gate.sh: pre-check: ...`): free disk (HOSTCHECK-FAIL under
  `XO_GATE_MIN_FREE_GB`, 10) and, when the paths call for them, stdgen
  -check, TestCLIHelp and TestStdChecks (`XO_GATE_PRECHECK=0` runs them
  after the steps). Fix the failure and gate again;
  `XO_GATE_FAILFAST=0` runs every step when you want the whole list (a
  tier, a sweep). Every `XO_GATE_*` exported where offload-gate.sh runs reaches
  the host's gate.sh (its header line `from the Mac's environment:`
  names them; OFFGATE_GATE_ENV wins on a clash; task #1860, 2026-12-13). A test's own
  variable does not (XO_ARM64_GOLDENS): to run arm64 goldens alone, say
  `TestGoldenRun/pin_main`, export `XO_GATE_ARM64_PART=own
  XO_GATE_ARM64_OWN=TestGoldenRun XO_GATE_ARM64_GOLDENS=pin_main` and name
  the `arm64` step (task #2152). A change to gate.sh's step runner runs
  `scripts/lead/gate_failfast_test.sh WORKTREE` through heavy.sh (about
  20 s idle, 153 s at Mac load; repotest's TestLeadShell runs it with the
  checkout since task #588, its nested gate.sh's xobuild a cache hit once
  the checkout's xo is built); a change to its logs or scratch runs
  `scripts/lead/gate_output_test.sh WORKTREE` the same way (about 25 s:
  logs or a TMPDIR inside the worktree exit 2; the steps' scratch,
  `$TMPDIR/xo-gate-run.*`, is deleted when the gate ends, stopped by
  TERM too; task #168, 2026-11-16). Gate exit codes: 1 a failure, 2 refused, 3 a
  stalled xobuild (offload.md "Stalled builds and the seed"). While
  concurrent steps run, a heartbeat every `XO_GATE_HEARTBEAT_S` (600;
  0: off) prints `gate.sh: STEP running (N s ...); STEP.txt N lines;
  last: --- PASS: ...` per step, with `no new lines since the last beat`
  when its log did not grow: a long llvm step is no longer silent for
  heavyd's 45 minute STALLED mark, and a hung test shows as a log that
  stopped growing (2026-11-15). A lease holding the whole lane (a
  memory gate, an exclusive) that writes no line for twice its STALLED
  mark (`HEAVYD_STALL_STOP_MIN`, 90 minutes for llvm; 0: never) is
  stopped with rc 131 and a `STALLED-STOP` line, so the lane's waiters
  start (#449, 2026-11-19: xw1-425mon held pass4 2h34m with no line,
  beats included, while repro2 waited 2h14m). On an offload host the
  beats reach the Mac's gate log as `offload-gate: beat: ...` lines as
  they come (offload-gate-remote.sh og_progress, 2026-11-19); before,
  only step ends streamed, so a healthy llvm step past 90 minutes would
  have been stopped. A beat whose step wrote no line, used no CPU (its
  process tree, by parent) and started or ended no process since the
  last beat ends `; idle: no CPU and no new process since the last
  beat`, and og_progress does not forward it: the Mac's gate log then
  goes quiet only for a gate whose jobs all sit idle (decision 0735's
  stall test, task #600, 2026-11-21; before, the 10 minute beats kept
  a hung concurrent gate "alive" until its budget). Last verified:
  2026-11-21.
- A gate step that hangs or runs far past its usual time (lead,
  2026-11-07): before blaming your change or the gate, run the same
  step at main as a control with a go test `-timeout` a few times its
  usual length, so a hang prints every goroutine's stack. The stack
  names the stuck test; a control that hangs too means a regression on
  main (message the lead with both, who names one bisect owner). That
  night a 50 minute internal/llvm step was blamed on clang -O2, then on
  the Go parity sample, then on the change being gated, for 1 h 30 min
  across three agents, before a control at main hung in
  TestHTTP1ParseDiff and a bisect found 1c9bc8e5f in 20 minutes.
  scripts/gate.sh's diffs step now has `-timeout 20m`. Last verified:
  2026-11-07.
- Testing a server's stop (2026-11-05; the owner approved this as the
  template): copy internal/llvm/testdata/golden/http_stop_keepalive.
  It covers the connection states a stop must handle, in one process,
  since `os.proc.request_stop()` happens once per process:
  - kept-alive connections that answered a request a moment ago (each
    must be closed);
  - a slow client with half a request head (it must end: answered with
    Connection: close, or closed unanswered);
  - a request in flight (its answer is sent with Connection: close).
  `os.proc.set_grace(2s)` bounds a regression: it shows as "canceled by
  the grace period: true" or missing lines, never a hung suite. A
  server whose own stop path changes (a new protocol, a new
  connection state, TLS) adds its state to a copy, and the copy runs
  on arm64, LLVM and the Go backend (TestGoldenGoParity). Found by the
  stability soak: no golden had stopped a server with a recently used
  kept-alive connection, and SIGTERM hung such servers in 0.36.0 to
  0.40.0 (gotchas/park-after-stop-check-then-act.md).
- A std, std/native or llrt edit needs no new xo to try (2026-11-05): build
  the program with an xo you already have and the edited tree's std,
  `XO_STD=WT/std XO/bin/xo build ...` (or `--std=WT/std`). xobuild is needed
  only when the edit adds a runtime intrinsic the compiler lowers
  (gotchas/seed-older-than-intrinsics.md) or changes a file compiler/xo
  itself is built from (a std module the compiler imports). Lang 2 ran a
  42 s xobuild for a one-line std/native/llrt/hserve.xo fix that only a
  test server used.
- A compiler edit's type errors: `go run ./scripts/xocheck DIR` uses any
  cached xo whose checker sources match the tree and builds only when the
  edit is in the checker itself (compiler/check, compiler/parser, ...;
  --no-gc adds compiler/ssa). `XO_XOBUILD_TIMES=1 go run ./scripts/xobuild`
  prints each step's time and the build's --phase-times and cache stats.
- A compiler edit's rebuild (2026-11-05): `go run ./scripts/xobuild` builds
  with the newest clean build of an ancestor commit (a stable builder, so
  its caches stay warm), and after a pull far past every cached build it
  builds HEAD once first, in a temporary worktree. Commit or build once
  clean before a run of edits; each edit then rebuilds in about 10 to 15 s
  on the Mac instead of 50 to 65 s (bench/results/edit-loop-2026-11-05.md,
  gotchas/xobuild-edit-rebuilds-cold.md). `XO_SEED=...` overrides the
  builder and turns the HEAD build off.
- Separately compiled goldens (2026-11-02): every other golden test
  builds whole programs, so `TestSepcompGoldens` (internal/arm64, not
  -short) builds std's variants into a private cache and builds
  scripts/docker-sepcomp-sample.txt's goldens plus sepcompGoldens against
  them (the default path of a build outside the tests). A fault that
  appears only with std's variants cached goes in sepcompGoldens.
- Branch island goldens (2026-11-07): a linker veneer for a far `bl`
  clobbers x16 and x17, and only programs past 128 MB of text get one, so
  `TestGoldenRunIslands` (internal/arm64, not -short) builds goldens with
  `XO_BRANCH_REACH=262144` (both linkers' islands and veneers in a small
  program), plain and with XO_ARM64_REGS=4, and runs them. A change to
  arm64 call sequences, thunks, stubs or the linkers' islands runs it in
  its gate; a fault that appears only in huge binaries goes in its list
  (gotchas/veneer-clobbers-x16-thunk.md).
- Targeted pass goldens (2026-11-02): `pass_*` in
  internal/llvm/testdata/golden are programs aimed at what each optional
  native pass assumes (moves, loop-carried values, flags, spills, two
  indexes naming one element). They run as goldens on every backend, and
  `TestGoldenPassesOff` (internal/arm64, not -short) builds each with
  every optional pass off and with each pass it targets off
  (passHuntTargets), against the same want.txt. A new pass adds a program
  aimed at its assumptions there, run with equal and unequal indexes
  where it moves memory; check with `XO_PASSES=-PASS` and `otool -t`
  that the pass changes the program's code, since the whole binary
  differs either way.
- Idle test steps (2026-10-30): `python3 scripts/serial-hold.py
  $logs/STEP.json` lists a gate step's serial top-level tests and how many
  tests ran at once per 100 s; go test runs serial tests alone before the
  parallel ones resume (gotchas/go-serial-tests-hold-parallel.md), so a
  slow step's first check is this, then t.Parallel on each test without
  process-wide state.

- New intrinsics (2026-10-25): an rt intrinsic that lands before its
  first std caller (a seed has to know it first, gotchas/seed-older-than-intrinsics.md)
  still lands with a test that builds a caller on every backend that
  lowers it, such as a std-internal `_test.xo` run with `xo test
  --std-module=MODULE --backend=arm64` and `--backend=llvm`. rt.case_fold16
  (115e372a5) landed without one, and its LLVM lowering emitted invalid IR
  twice (an i64 where a ptr was due, then hexadecimal integer literals),
  found only when the caller arrived (eec0768d3).

- Docker (2026-10-25): start Docker Desktop for a run with
  `~/xo-lead/agents/docker-up.sh` and stop it after with `docker-up.sh stop`,
  never `open -a Docker`: twice Docker Desktop came up "running" while
  `docker info` hung, and the waiting agent lost 15 minutes. The script
  waits for the daemon, force stops and starts it once when it does not
  answer in 90 s, and exits 1 for the lead after a second failure.

- Default changes (2026-10-25): a push that changes a default (a flag on
  by default, a default-on pass) runs its full suites on the exact tree it
  pushes, after its last commit, not on an earlier commit of the same
  work. `--trimpath` (303dc270d) passed a full internal/arm64 run made
  before its last commits, and TestBackendCacheObjectsAcrossDirs, which
  expects absolute DWARF directories, was red on main for about two hours
  (fixed in ec8602220). An inliner or cost-model change also runs the full
  native-vs-LLVM instruction sweep before its quiet --ab, so the window's
  rows are the sweep's movers rather than the author's choice.

- Runtime changes (2026-10-23; the allocator added 2026-10-30): a change
  to std/native/llrt pool, tasks, mutex, sched (the scheduler and its
  shared words) or to the allocator, scheduler or sync code (alloc,
  heapos, cabi, heapprof, obj) runs internal/llvm's ThreadSanitizer tests
  in its gate, `go test ./internal/llvm -run 'TestRuntime|TestRace'
  -count=1` (decision 0425's page table link read with page blocks off
  reached main and crashed TestRuntimeAlloc under --race at the first
  main check, gotchas/page-table-link-with-pages-off.md; the llvm step of
  gate.sh is not skipped for std/native/llrt files, but the bare minimum
  gate names only what the agent names), or the older form `go test
  -short -count=1 -run
  'TestRuntimeThreads|TestRuntimeEventLoop|TestRuntimeAlloc|TestRuntimeRealtime'
  ./internal/llvm`, more than once (a race hit 3 runs in 4): the runtime is
  instrumented in a --race build, so a plain store to a word every worker
  writes is a reported data race, and the conc rows built with --race ran too
  briefly to see it (935c3779e, fixed in b33e9ed22). Share such words with
  relaxed atomics (rt.slot_load, rt.slot_store).

- Hung xo in a test (2026-10-23): xotool.Build and asm run xo through
  `xotool.RunWatched`; a child still running after `XO_BUILD_LIMIT` (a Go
  duration, default 20m, `0` for none) gets `xo dump PID`, `lsof -p PID` and
  (macOS) a 3 second `sample` appended to its output, then SIGKILL, and the
  build counts as failed. The report names the waiting task, which a bare
  stack sample of an idle runtime cannot. Last verified: 2026-10-23.

- Changing a printed text (an error message, a diagnostic, a failure
  report, a CLI line): before pushing, grep every expected-output file
  for the old text, `git grep -l -F 'OLD TEXT' -- '*want*.txt'
  '*_test.go' '*_test.xo'`, and run or update each test that names it
  (lead, 2026-10-23: three main failures that day were stale want files
  after a text change: test_go_callback_deadlock, net_only,
  TestBuildSettings). A text built at run time (a derived Display,
  `${...}`) is not in any source literal, so grep for the printed form.
- `xo test --std-module=MODULE` runs a std module's `_test.xo` files with
  private access (decision 0262); internal/stdtest runs every std module
  that has tests. Tests under std/ and compiler/ live only in `_test.xo`
  files. Only std/native and std/native/llrt have them (2026-10-24; `find
  std -name '*_test.xo'`): another module (std/time, std/strings) runs no
  tests, and its checks are internal/stdtest's corpora (TestStdCorpora)
  and the goldens. A run of no tests says "xo test: no tests in ..." on
  standard error and still exits 0; gate scripts pass `--fail-empty` so
  it fails (2026-10-24: a gate's `--std-module=time` printed "ok: 0
  passed" and read as a pass). Since decision 0437 `--std-module` implies
  `--fail-empty`, takes a bare name for the tested module (`base64` is
  `native/base64`), and exits 2 with the nearest tested modules for a
  name that has no tests or no module; `xo test PATH` on a path in std
  exits 2 naming the `--std-module` to use.
- No silent success (decision 0437): `xo test`'s summary names its skips
  without -v (`ok: 1 passed, 0 failed, 1 skipped (1 uses fs: run with
  --real)`); XO_DUMP_FN, XO_INLINE_REPORT, XO_CACHE_STATS, XO_FE_STATS,
  XO_PARSE_STATS, XO_PROF and XO_PROF_SELF turn the run cache off for that
  build (a hit wrote no dump); `xo query` outside a module (no xo.mod
  above, no .xo files) exits 2 naming --dir; in internal/arm64,
  internal/llvm, internal/gen and cmd/xo a `go test -run` that names no
  test exits 1 (testtmp.RequireRunMatch; gotchas/go-run-matches-nothing.md).
- Why the run cache missed (2026-10-30): with `--phase-times`, a build
  or test that misses the run cache prints `cache run miss: <why>`: no
  entry for the key, the entry's binary gone, or the first recorded
  input that no longer holds (`file changed: PATH`, `directory listing
  changed`, `tree changed`, `probe changed` with the old and new value,
  `environment changed: NAME`), then `cache run key HASH12 TEXT` for
  each part of the run key. A miss on every build: compare two builds'
  key parts (a part that differs) and their miss reasons (an input
  recorded that changes by itself) before forming a hypothesis
  (a Linux miss on every build was a /proc/meminfo read, 6f19adde3).
- internal/llvm timeout (2026-10-24): the package's goldens need 46+ minutes
  (each builds and links with clang), and go test's default timeout is 10
  minutes, so a bare `go test ./internal/llvm` FAILs at 600s naming no test,
  after ten minutes of work (two agents lost a run each that evening). Run
  one golden with `-run 'TestGolden/NAME$'` (NAME is a directory under
  internal/llvm/testdata/golden; XO_TEST_GO_PARITY=1 adds the Go backend
  comparison), or the whole package with `-timeout 90m`. The test binary
  itself now stops such a run at once with that advice
  (internal/llvm/golden_timeout_test.go), and -short is unaffected.
- One golden on every golden driver (2026-10-26): `-run 'TEST/NAME$'`
  builds only NAME. internal/llvm TestGolden and TestGoldenGoParity,
  internal/arm64 TestGoldenRun and internal/gen TestGolden build inside
  each subtest; TestSelfhostWasm (XO_SELFHOST_TIER=merge) and the
  internal/devgoldens tests (TestDevGoldensArm64, LLVM, Go, ELF) read the
  pattern (internal/runfilter) and compile only the goldens it selects,
  then report one subtest a golden. Before that change a one-golden
  TestSelfhostWasm compiled every golden (about 14 minutes) and the
  devgoldens tests ran every program. A pattern that names a test but no
  subtest still runs them all.
- A runtime fault cannot run inside a test binary, so its corpus is one
  small program per case: internal/stdtest/testdata/faults/AREA/NAME/
  main.xo with the behavior recorded in its want.txt (exit status, stdout,
  and the `fault: ` stderr line). TestSliceFaults builds and runs every case
  on the corpus backends (go, arm64, llvm) outside -short, about 40 s.
  `go run ./scripts/stdcorpus` writes the programs (scripts/stdcorpus/
  faults.go) and `go test ./internal/stdtest -run TestSliceFaults
  -fault-update` records want.txt from the Go backend, whose message and
  position are the oracle: a native backend that says anything else fails
  the test. The Str and Bytes slice cases are spec/core.md 3.6.
- protoc is the oracle for `protodesc.build` (2026-11-16): `go run
  ./scripts/protocdesc` compiles scripts/protocdesc/testdata/*.proto and
  every protoparse corpus file protoc accepts (with the well known types
  from protoc's include directory) and rewrites the generated block of
  std/protodesc_test.xo (each file's text and protoc's descriptor). It needs
  protoc (Homebrew's on the Mac; none on the offload hosts), so it is not a
  stdcorpus generator, whose `-check` runs in gates: run it by hand after a
  change to those .proto files.
- The request and response head parsers and the runtime URL parser are
  Go-reference properties since task #1539 (2026-12-05; decision 0764
  stage F): std/native/llrt/http1_test.xo "std/http's request head
  fields ..." and "... response head fields ..." (obs-fold lines, tabs,
  control bytes, odd separators, repeated names, LF endings, an empty line
  mid-block; with #1489's request and response properties for status
  lines, Content-Length and Transfer-Encoding shapes and trailers) and
  std/native/llrt/neturl_test.xo (url_parse through Parse and
  ParseRequestURI). Run them with `xo test --std-module=native/llrt/http1
  --fuzz --ref --seed=N --cases=5000` (neturl the same); Go answers through
  internal/goref/http and internal/goref/neturl. ReadRequest is still not
  the server layer (gotchas/readrequest-not-the-server-layer.md). The
  internal/stdtest harnesses TestHttpHeadFuzz, TestHttpResponseFuzz and
  TestHttpUrlFuzz are gone.
- `go run ./scripts/stdsync [-check]` after changing std/prelude.xo: one
  command for every file a prelude change derives, spec/std.md's Appendix A
  index (every prelude function and method by type, internal/stdindex), the
  habit goldens (their want.json text and fixed.xo name prelude methods;
  regenerated only when the prelude's declarations changed, checked against
  cmd/xo/testdata/habits/prelude.sha256), and std/rt's generated files.
  `-check` names each stale artifact and prints the one command that fixes
  them all. TestStdIndexCurrent and stdgen -check name it in their failure
  messages too.
- `go run ./scripts/stdadvisories [-db DIR] [-since 1.26.0]` (task #365):
  the Go vulnerability database's standard library advisories fixed after
  the Go release std was ported from that no change log
  (`std/changes/MODULE.md`) or decision 0616 review
  (`std/evidence/MODULE/review.md`) of the std modules porting the package
  names by ID. Packages map to modules through std-coverage.md's "Go
  packages" table; `net/http/internal/http2` counts as net/http. Prints
  `ID PACKAGE MODULES SUMMARY`, exit 1 when any; fetches vuln.go.dev into
  the user cache (xo/vulndb) unless `-db` names a local copy. Each listed ID
  is answered by a change log entry: affected (the fix ported with its
  test) or not affected (why). 31 listed on 2026-11-19 (go1.26.0 to
  go1.27.2), opened as tasks. Last verified: 2026-11-19.
- `go run ./scripts/stdaudit` (2026-11-10): the function level audit of Go's
  standard library against Xo. `-go` lists every exported symbol of the
  std-coverage.md packages (linux/arm64 context), `-xo BIN -std DIR` lists Xo's
  surface, `-report -go-file F -xo-file F -map scripts/stdaudit/map.txt` joins
  them (doc-named, seeded by snake_case name, mapped, skipped, gap, stale,
  unmapped), `-rank REPORT DIRS...` counts uses in GOROOT/src and the pinned
  modules of scripts/stdaudit/corpus.txt. map.txt takes `go.Symbol = xo name`,
  `= not planned: why` or `= gap: what`; add a line for each symbol you review
  (`pkg.*` and `pkg.Type.*` cover what no exact line, doc comment or seed
  names; a key written twice is an error). `-rank REPORT -status gap DIRS...`
  ranks the gaps instead of the unmapped rows. Results:
  bench/results/std-audit-2026-11-10.md and -10b.md, std-coverage.md
  "Function level gaps". Outside Go's standard library (decision 0655,
  2026-11-15): scripts/stdaudit/outside.txt pins each audited row's
  reference module (`NEED | XO MODULE | MODULE VERSION | PACKAGES`), `-go`
  lists those packages from the module cache (`go mod download`, network
  once), map.txt keys them by the import path's last element (a `/vN` suffix skipped: `jwt.Parse`, `go-amqp.Dial`), and
  `PKG.behavior.ITEM = gap: what` lines hold the row's behavior checklist. A module with no Go
  reference pins `spec/std.md -` with one checklist key (sse, go, amqptest,
  deque): its bar is spec/std.md's declared surface plus that checklist.
  scripts/stdcov reads both: a module is features Proven only with no open
  gap and no done outside row left unpinned.
- `go run ./scripts/stdcov -release [-mode=hash]` (decision 0760, tasks
  #789 and #793; a report only since 0774, Proven an internal quality bar
  and never a release-notes label, 0801): the release Proven check; each
  std module short of Proven at this commit (missing kind, failed result,
  stale evidence, or a used module short), exit 1 while any remain.
  Stale (decision 0820, owner 2026-12-14, tasks #2189 and #2190): the
  code the record's run executed changed by more than 40 lines since its
  `commit:` (added plus deleted, comments, blank lines, whitespace and
  `use` lines left out, one diff to HEAD); the report says "executed code
  changed since C: N lines, over 40 (FILE N; rerun)". Stress never goes
  stale; race, fuzz, scaling and perf count own code only, interop its
  own files; own code counts only in the executed functions when the row
  has `ran-scope: own`. No `-minor` (0760's minor rule is gone: a cut
  reruns only stale evidence). `-mode=hash`: any `source:` hash other than
  `go run ./scripts/stdproven hash MODULE`. The stdcov page counts
  evidence by the same rule (task #2192: no 90-day or minor-tag aging;
  `-today` is ignored). Last verified: 2026-12-14 (all 106 modules Proven
  on host 2, 3 short before 20561af1cb, 7 s).
- Evidence `ran:` header (decision 0790, task #874): race, stress, fuzz,
  scaling, interop and invariants runs set `XO_COVER=func` with a private
  `XO_COVERPROFILE` (the environment form of `--cover=func`, task #1627)
  and record the runtime functions the runs executed; stdcov -release
  (reach) then stales such a row only when one of them changed. Until
  #1627 lands xo writes no profile and rows keep `reach:`. Since decision
  0807 (task #1843) the record holds the module's own executed functions
  too, with `ran-scope: rt, own`, and such a row counts own code only in
  the functions its runs executed; a row without the scope counts all
  its own code (decision 0820's 40-line bar applies to both). stdcov read
  no `ran-scope:` before task #2190 (its header regex stopped at the
  hyphen). Last verified: 2026-12-14.
- `go run ./scripts/stdproven landed [-n] [FILE...]` (task #1620):
  rewrites evidence `commit:` lines that name a branch commit to the main
  commit equal to it on the module's closure and evidence programs; run
  it after a push of evidence that ran on unpushed code. stdcov -release
  prints `ERROR commit X is not in this clone` for a commit it lacks.
  Last verified: 2026-12-06.
- `go run ./scripts/stdcov -release -stale=rt|api|reach` (decision 0789,
  accepted 2026-12-06; task #874): what makes evidence of any kind stale. rt: any `// owner: rt` file of the closure;
  api: only the module's own code (api-diff); reach (default): own code, or an rt
  file the evidence's `reach:` header lists (a row without one keeps rt). `go run ./scripts/stdproven
  reach MODULE KIND...` writes that header (builds the row's program with
  XO_KEEP_ASM=1 and reads its function labels). Last verified: 2026-12-06.
- `XO_CLI=bin/xo go run ./scripts/stdcoverage -since=BASE` (task #259,
  owner 2026-11-17): TestStdAPICovered on the std modules a change since
  BASE edits, plus the modules a program the change edits or deletes used
  at BASE (they may have lost their last caller): every declaration of
  those modules needs a resolved call from a program whose `xo build
  --list-inputs` reads one of the module's files, or an allow.txt line.
  About a minute for one module (toml 68 s, amqp 61 s, grpchealth 82 s
  on the Mac, XO_STDCOV_JOBS=8) where the full sweep takes up to 29
  minutes and no longer fits a 30 minute lease; an edit to
  std/native/prelude.xo reaches every program. The full sweep stays in
  the tier (decision #69). Run it before pushing a new pub std
  declaration.
- pushq's pre-pass runs `XO_CLI=bin/xo go run ./scripts/stdcoverage
  -since=origin/main` when the push adds a `pub ` line to a std source
  (gatelib gate_adds_pub_std; #269, 2026-11-17): a new public declaration
  no program calls, and allow.txt does not name, refuses the push (about a
  minute a module the push edits; the full sweep runs in the tier).
- `go run ./scripts/stdcoverage` prints every std function and method no
  corpus or golden calls (internal/stdcoverage): std/*.xo and
  std/native/prelude.xo against the calls in internal/stdtest's corpora,
  internal/llvm's and internal/arm64's goldens, internal/gen's goldens,
  cmd/xo's testdata, bench/perf's benchmark programs and scripts/,
  and, since task #1606, std's own test files (std/**/*_test.xo: a
  module's tests reach its API, so std/testing's hostile helpers and
  std/otlp's JSON writer no longer read as gaps; the resolved sweep still
  asks for a corpus, decision 0616), following std's own calls and the
  prelude lowering (decision 0074). The -short TestStdAPICovered fails for
  an uncovered declaration that internal/stdcoverage/allow.txt does not
  name with its reason, and for an allowlist line that matches nothing;
  a new std function or method needs a corpus, a golden, or such a line.
  The name scan cannot tell two receivers apart (a corpus writes
  `xs.map(f)`, so the receiver of a method call is a variable), so
  `xo dev edges` resolves the calls instead: over the corpus and the
  goldens, 214 declarations are uncovered by resolution against 128 by the
  name scan, and 86 declarations the scan calls covered are reached by no
  edge (2026-10-25, internal/stdcoverage UncoveredResolved;
  `-edges=DIR -dirs=FILE` compares the two over the same programs). Those
  numbers predate the impl-file sites (2026-10-26, next bullet), so most of
  the 86 were sites the edges never held; the comparison has to be re-run
  with them. A like-with-like comparison needs the same programs on both
  sides: `go run ./scripts/stdcoverage -programs` prints the 890
  directories the sweep runs `xo dev edges` over (the corpora, the
  goldens, bench/perf, scripts), which is the file `-dirs` reads.
  On the full sweep (2026-10-26, all 890 program dirs, impl-file sites
  included, 219 million edges, plus a re-sweep of the three programs
  commit e8fe6f28f added or changed): the name scan calls 126 declarations
  uncovered and the resolved edges call 187; 61 declarations the scan
  credits are reached by no edge and none goes the other way, so the scan
  is the safe direction and remains the gate. The two causes of the 61,
  which is what the audit is for: interface dispatch (a call through an
  interface resolves to the interface's method, never to the
  implementation, so `<Type>Err.display` looks unused) and bare-name
  collisions, the scan's known limit and not a corpus gap: `prelude.Buf.push`
  has no reference while `prelude.List.push` has 7,553,
  `prelude.Bytes.contains` none while `prelude.Str.contains` has 525,
  `prelude.Duration.abs` none while `prelude.Int.abs` has 4 (checked with
  `xo refs`). A line the edges contradict is worth a look; a declaration
  the edges cannot reach is not by itself proof of a missing corpus.
  The 61 split as 41 marked `[impl]` (30 of the 31 `.display` methods plus
  eleven others) against 20 not: `sql.Driver.connect` and eight
  of `sql.DriverConn`'s methods (an interface only a program's own driver
  implements, the one corpus gap left), `prelude.read_or`,
  `read_text_or`, `texts`, `llrt_concat_int`, `Stream.close`,
  `internal.SharedLock.unlock`, `metrics.latency_buckets`,
  `go.Error.message` and `go_type`, `http.StatusError.status` and
  `display`, the cold paths no program in the sweep drives. Do not count
  a declaration the sweep's base predates: the sweep's xo is older than
  the corpora landed during it, and re-sweeping only the programs a later
  commit added or changed is the cheap fix (three runs and one `-edges`
  run found six declarations the base had left uncovered, 2026-10-26).
  The audit's procedure, and why a sweep is not a gate: a sweep is 3.5
  hours of `xo dev edges` and 22 GB of text (1.5 GB gzipped), against
  seconds for the name scan. Run it as shards of about 90 programs (each
  `HEAVY_CLASS=gate`, about 2 minutes: decompress the shard's parts, one
  `-edges` run, delete them), never one long job (owner, 2026-10-26), and
  merge the shards' lists. Because the roots are the non-std site paths and
  the walk only crosses edges out of a root and then through std bodies, a
  declaration is reached by the sweep exactly when one program's own edges
  reach it, so the reached sets union and the uncovered sets intersect.
  `-list=DIR` writes `uncovered.txt`, `over.txt` and `under.txt` with the
  `[impl]` mark, which is what makes a sharded merge faithful. How to merge,
  and which list to merge how: `uncovered.txt` intersects across the shards
  (a declaration is uncovered by the sweep only when every shard leaves it
  uncovered); `over.txt` must NOT be intersected shard by shard, because
  each shard was run with an empty dirs file (`scanned` is everything, so
  over is empty) and a project run instead can count a declaration as over
  whose only reaching edge sits in another shard. Derive over after the
  merge: the merged uncovered set minus the name scan's own uncovered set,
  read from one `-dirs` run over all the program dirs (the same file the
  sweep used). The mark and the two lists are the audit's product. Do not
  record the audit's entries in allow.txt, which means "uncovered and
  accepted": a declaration the edges contradict is documented with its
  reason in the audit's results, not accepted.
  Since 2026-10-26 the walk also crosses from a std module's front
  declaration into its implementation: `implAliases` reads std/native/<module>.xo
  for positions only (they are not reported declarations, which are the API
  surface) and links same module, symbol and kind, so a covered front
  declaration follows its body's edges and covers its twin. A declaration
  that exists only in the body file (std/native/sql.xo's Pool) is a node of
  the walk too (`loadImplDecls`, which reads std/native/llrt/*.xo as well),
  unlisted and uncounted, so body -> native helper -> declaration and body ->
  llrt helper -> declaration chains are followed rather than dropped. An llrt
  file's module is its base name and can equal a front file's
  (std/native/llrt/trace.xo against std/trace.xo), so its declarations never
  join an alias pair. Before that, every declaration called only from an
  implementation body read as unreached; measured on four programs, uncovered
  went 1357 to 1257 and 100 declarations were newly reached, among them
  `sql.Driver.connect`,
  `sql.DriverConn.begin/commit/close/exec/is_broken/ping/query/rollback`,
  `prelude.read_or`, `read_text_or`, `prelude.Str.trim`, and 8 that llrt
  helpers reach (`Int.wrapping_shl`, `Int.mul_hi_unsigned`,
  `Int.shr_logical`, `List.insert` and `prelude.fault`, with their lowered
  helpers; std/native/llrt/alloc.xo and asn1.xo are the callers). Keep each
  shard's .tsv until the audit's numbers are superseded: the first sweep
  deleted them after each shard, so its figures can only be recomputed with a
  second full sweep.
- `xo dev edges [--out=FILE] [--impls] DIR` writes the checked program's
  resolved references, one tab separated line each:
  SRC_PATH SRC_LINE SRC_NAME TGT_PATH TGT_LINE TGT_NAME SITE_PATH
  SITE_LINE SITE_COL SITE_NAME, where SRC is the function whose body holds
  the site (line 0 outside one) and TGT is the declaration it resolves to
  (compiler/cli/servers/edges.xo). `--impls` adds an edge from each
  interface method to the method of every type whose method names cover
  the interface's (the checker's structural rule, the one
  rename_iface_method uses), with the interface method as SRC and 0 as the
  site column; a call through an interface names the interface method, so
  without these edges every implementation looks unused. TestDevEdges runs
  it on the strwhere golden.
  The check preloads `native/NAME` for every `std/NAME.xo` that has a
  `std/native/NAME.xo`, so the implementation files' bodies are checked
  and their sites are in the output: without that the eight impl files
  that nothing imports (the prelude's, big, http, internal, log, sql,
  testing, time) had no site and no target at all, and every declaration
  they implement looked unreachable (2026-10-26). The cost is a full
  runtime check a program: 16 s for a small corpus against 0.3 s for
  `xo check`, so a sweep over 800 programs is hours; run it in a bulk
  slot, and sample when a full sweep is not needed.
  Since 2026-11-17 (task #198) the default output's std part is the
  program's import closure only (the std modules its own files import,
  their imports, the prelude and their native impl files): 12.7 s against
  75.7 s for the whole std graph on the strwhere golden (Mac), guarded by
  TestDevEdges's 40 s budget. `--std` still prints the whole std graph,
  which is what the coverage sweep reads with `--own`.
  A `use go` or `use c` program needs its binding before it checks: with
  the binding missing the check stops before names resolve, and the
  command now exits 1 with that reason. It wrote only the standard
  library's references and exited 0 until 2026-10-26, so a per-directory
  sweep counted every `use go` golden as a program with no references of
  its own (the first coverage sweep lost them all, see its results file).
  Run `xo bind --dir=DIR <go imports...>` in the module first, or use a
  golden that commits its `.xo/gobind`; the binding can be deleted after
  the sweep. TestDevEdgesMissingBinding holds the exit 1.
- `go run ./scripts/stdfuzz` is the backend differential fuzzer: it
  generates one Xo program of seeded random inputs through pure std
  functions (strings, bytes, strconv, json encode/parse, runes, path,
  url, base64/base32/hex, time formatting and parsing, regexp, csv,
  netip, big, compress, archive, mime, multipart, xml, sql, http,
  template), including the Str and Bytes methods that take a Rune
  closure, and the
  internal.crypto_op test paths (cryptostream, x509 on mutated real
  certificates, ECDSA P-256/P-384 verify and ECDH, RSA verify and sign),
  plus a limits area at the chunk and buffer edges (sizes up to 1 MiB
  through counts, search, replace, split, the codecs, JSON, CSV and URL
  escaping), a runes area that pushes every Rune predicate, case
  mapping, utf8_len and both quotes over the class, block, bitmap,
  surrogate and scalar-range edges, and a maps area of put, get, remove,
  contains, len, update, put after remove and re-put over six key and value
  type pairs (Str and Int keys, Int, Str, Option, List and struct values),
  with growth cases around powers of two to 100,000 entries; the phase
  summaries print the length, an order sensitive mix and the first and last
  entries in iteration order, because a Map is insertion ordered (core.md
  2.4, decision 0091) and that order is the contract a rewrite can break
  (the Go backend is the oracle); it builds and runs
  arm64, LLVM and the Go backend at once (at most three at a time; since
  2026-10-25, when they ran one after another and a seed of every area took
  about nine minutes), and compares the outputs line by line. A divergence
  prints the case, its source and a `-only=NAME` rerun; report it, do not
  fix it in the tool. `-seed` and `-n` widen a run, `-area` narrows it, and
  `-keep=/DIR` keeps the generated program. `-release` builds the arm64 and
  LLVM programs with `xo build --release` and runs the binaries, so the
  release driver's contents are compared too (the DWARF readers left out,
  and the hollow pass that empties unreached functions); the Go backend
  stays an oracle run, and a plain run never exercises those paths
  (2026-10-24).
- The private-module probes compare what only a std module can reach,
  against Go, on a seeded or hand written table (2026-10-26):
  (The head, response and URL probes became properties, task #1539; see
  above.) TestHttpSmuggle
  is the smuggling table: 41 hand rows (Content-Length duplicates and
  conflicts, CL with Transfer-Encoding, short bodies and a CL that
  swallows pipelined bytes, TE lists, folds, casing, bad chunk framing,
  Host shapes, name bytes, and header values with valid UTF-8 and with
  obs-text bytes) are sent to a Go net/http server on
  127.0.0.1, which answers each request it accepts with the framing its
  handler saw (Content-Length or chunked, the length, and the body bytes
  read, or its error and the bytes before it); the Xo side reads the same
  bytes as a Str the way the server does (rt.cast[Bytes, Str], no
  conversion), takes the framing from its own Head (clen, chunked), then
  chunked for the body, slices bodies from the raw Bytes, and reports short
  data as an error with the bytes
  read so far, never as a body taken from what follows. The comparison is
  that framing line
  per request, joined in order, so a body framed differently by the two
  sides fails even when both accept it, and the pipelined row pins where
  the next request starts; the table fails if Go accepts or rejects fewer
  than five rows or fewer than five carry framing, so it cannot go
  vacuous. The port's two documented non-Go field shapes (RespHead.clen
  is readTransfer's realLength, close is shouldClose) and the folded
  Connection trap are in gotchas/readrequest-not-the-server-layer.md. A
  divergence is reported to the lead before std changes, never fixed in
  the probe. scripts/gate.sh has two steps for them (lead, 2026-10-26):
  `fuzz` runs TestHttpSmuggle, non -short (the other three probes were
  retired into properties, task #1539), and every tier runs it; `corpora-all`
  runs every corpus on every backend (TestStdCorpora with no /go/ suffix),
  10 min 32 s measured 2026-10-26 mostly in the LLVM corpora's clang
  links, and the 12-hourly full tier runs it every time. Both are where
  0.33.0's exit criterion 6 is met.
  A divergence is reported to the lead before std changes, never fixed in
  the probe.
- Go backend parity in scripts/gate.sh (lead, 2026-11-02): the `llvm`
  step sets XO_TEST_GO_PARITY=1 and the `corpora` step runs the Go
  backend's corpora and internal/llvm's `Diff$` tests when the change
  touches compiler/gen, std/rt, or a std module std/rt also implements
  (`std_twin`: std/MOD.xo, std/native/MOD.xo, rtMOD.xo or a _test.xo with
  std/rt/MOD.go or std_gen_MOD.go, and llrt files named after such a
  module, jsontext for json, http1 for http). A native std fix gates
  with `scripts/gate.sh WT llvm corpora` so the Go backend is checked
  before the push, not on main an hour later (0579a7513's json fix
  turned TestGenGoldensNative/json_fast red that way).
- Job logs (task #2128, 2026-12-13): a heavy.sh or heavyd job's NAME-cmd.log, pushq's pushq.log and pushq-STEP.PID.log, offload-gate's offgate-*.log.gz and the tier's lead-tierN-*-cmd.log live in `~/xo-lead/logs/YYYY-MM/` (the month the job started; pushq.log in `~/xo-lead/logs/`), no longer beside the installed scripts in `~/xo-lead/agents/` (69,613 logs there made `ls` fail). `~/xo-lead/agents/heavyd logpath NAME-cmd.log` prints a log's path: the newest month that has it, then agents/ (older logs), then a gzipped copy; `-new` is a new job's path. heavyd gzips a log not written for 7 days once an hour (never a held job's) and deletes nothing on its own. `heavyd logprune -dry|-run -cite PATH...` lists or deletes the logs not written for 60 days, keeping every log whose name a text file under a -cite names (owner yes on 2026-12-13, xw decision #869: cite ~/xo-lead/notes, knowledgebase/ and an `xw queue --json` dump of open tasks; the scan reads text kinds only, about 40 s over notes' 536,275 files). `scripts/lead/logprune.sh` runs it daily as the xw schedule job `logprune 1d agents/logprune.sh`, deleting nothing past 5,000 logs or 2 GB (a SCHED-TRAP line instead; the lead runs that batch once by hand). heavy.sh refuses a NAME with a '/' (exit 2). `internal/repotest` TestAgentsDirScriptsOnly keeps log paths out of agents/. Last verified: 2026-12-13.
- `heavy.sh NAME CMD...` prints the last 20 lines of NAME-cmd.log (they end with `=== ... exit N`) to stdout when the job ends and exits with the job's status; `HEAVY_QUIET=1` keeps the old silence (lead, 2026-11-08: a call piped through `tail` showed nothing and a failed check read as passed). Read a result from the `exit N` line, never from a piped `$?`.
- `tier.sh`: a linux offload step (llvm, cmd) that finds no slot in 20 minutes is retried once at the end with OFF_WAIT_MIN=45 and reported `SKIPPED after retry` only if that finds none either.
- The 12-hour tier (tier.sh) runs the full fixed point (offload-tier.sh fp, a step tier-plan.sh places like the others, in its own lease) and the Docker LLVM smoke (scripts/docker-llvm-smoke.sh with the tier's xo, heavy job lead-tierN-llvmsmoke, at most TIER_DOCKER_SMOKE_MAX_MIN=30 minutes) since task #733 (owner, 2026-11-22); hourly.sh runs them only with HOURLY_FP=1 and HOURLY_DOCKER_SMOKE=1. tier-check.py reports both. Last verified: 2026-11-22.
- `tier-check.py N` (decision 0730, task #567): before a release tag, the finished tier N on the candidate, step by step: PASS, FAIL or NO-RESULT (stopped, skipped, no slot, memory stop, missing log), a no-result step counting as failing; exit 0 only when all pass. The lead records its output in OWNER-TAG.md (0730 item 5).
- `scripts/gate.sh WORKTREE STEP...`: an agent's gate as named steps (its llvm step runs only the LLVM goldens the change touches, toolchain.md "A gate's goldens"; its llvm, arm64 and cmd steps skip the slow tests scripts/gate-areas.txt scopes to areas the change does not touch, toolchain.md "Gate test areas" (2026-11-14): a new test of a minute or more gets a line there; the full tier runs every test). `codegen`, `wasm`, `cross`, `selfbuild`, `seedbuild` (offload hosts only) and `fieldgen` (the words of PUSHQ_RAN, pushq's proving checks; `fieldgen` is internal/llvm TestFieldGeneratorsInSync with the push's xo, required by scripts/gen/, the test, or a file in its table holding a generated block, lead 2026-11-08: a hand edit of sha3.xo's generated Keccak reached main) `checkall` (scripts/checkall.sh: `xo check` over test/, cmd/xo/testdata, internal/*/testdata and each std module with tests, test files included, with the change's xo and the merge base's, failing on an error only the change's reports; about a minute a side; required by a compiler/check .xo change; lead 2026-11-15, #54: decision 0662 broke std/sql's corpus tests, TestCheckFlag's program and native_sqlite, which its gate never checked) and `xounit` (`xo test --count=1 compiler/...`, the compiler's own xo tests, required by any compiler/ .xo change in the full set; lead 2026-11-12: 0617 A's parser change broke compiler/parser's test, which only hourly.sh ran) and `xounitoff` (`xo test --count=1` of compiler/macho or compiler/wasm, whichever the change touches, test files included: those two are outside xo's closure, so the light set asked nothing of them; #826, 2026-11-23). offload-gate.sh refuses a gate with no steps named when pushq --needs names none too (exit 2, no lease; #826: l794's gate took a 35 minute lease for an empty list, ran 3 s and xw recorded a pass) run after the other steps: those the changed paths require and every one named, each once, and the PUSHQ_RAN line names those that passed. gate.sh and pushq.sh take the required set from one function, scripts/gatelib/gatelib.sh gate_required_steps, so a gate's plan covers what pushq asks for (lead, 2026-11-08: a gate named `cross codegen`, ran neither, and pushq refused the push for cross); scripts/lead/gatesteps_test.sh (internal/repotest TestGateStepsShared) tests it. Last verified: 2026-11-08. Step `releaseeval` (task #875) runs scripts/release-eval.sh, the release evaluation before a tag (release-eval.md; give the gate OFF_MAX_MIN=240), never a push gate.
- Warm build sequences (decision 0631): a compiler/ change's gate also runs internal/arm64 `TestWarmBuildSequence` (std goldens built through caches other programs filled, default cache settings, each byte-equal to its cold build; about 50 s; named step `warmseq`, `XO_GATE_WARMSEQ=0` skips). `XO_WARMSEQ=modules` (about 3 min, the 2-hourly check) or `all` for wider sets; `XO_WARMSEQ_SEED` reruns a shuffle. A front end cache entry that does not replay fails it unless listed in its `knownNoReplay`. Last verified: 2026-11-14
- `XO_GATE_CONCURRENT=1 scripts/gate.sh WORKTREE STEP...` (opt in, owner's test-speed plan 2026-11-10): the named steps run at once, at most `XO_GATE_JOBS` (default 3), each with its own logs and its result lines printed when it ends, then `gate.sh: STEP done in N s`; corpora and corpora-all share one job (the same logs), the checks after the steps are one more job, codegen, wasm, cross and fieldgen one job each, and selfbuild and seedbuild run after every job ends. Unset runs everything in order as before. Every gate now prints `gate.sh: steps took N s`. heavy.sh and heavyd log a job's `peak N MB of the job's tree` after its exit line. Last verified: 2026-11-10 (stub go only; real timings in ~/xo-lead/notes/aws-43/queued-test-speed-2026-11-10.md).
- Gate memory admission (task #2233, 2026-12-14; alerts 617889, 618617 and 618810: three ordinary gates over host 2's 7509 MB share in one afternoon, from wasm, stdobj and codegen at once): a concurrent gate's next job starts only while the running jobs' expected peaks plus its own fit in the budget, `XO_GATE_MEM_MB`, else the lease's share `LEASE_PEAK_MB` that offload.sh exports on the host (0 or unset: no memory limit, as on the Mac). Expected peaks are `scripts/gatelib/step-mem.txt` (`KEY MB`; `XO_GATE_MEM_TABLE` names another file; unlisted jobs count `XO_GATE_MEM_DEFAULT_MB`, 2000); a job larger than the budget runs alone. A held job prints `gate.sh: KEY waits for memory: its N MB beside the running jobs' would pass B MB`; the concurrent header names the budget. Each concurrent job records its own peak (`KEY (peak) MB mem` in times.tsv, `gate.sh: KEY peak N MB resident`), so remeasure a moved step with `XO_GATE_JOBS=1` and update the table. Agents no longer need `OFF_MEM_SLOTS=2` for an ordinary gate. Last verified: 2026-12-14. A job with no line counts as the whole share and runs alone (lead msg #1609). The table is raised daily by `scripts/lead/stepmemsched.sh` (xw schedule job `stepmem 1d agents/stepmemsched.sh`; pushed with `pushq.sh --docs`, which takes step-mem.txt as documentation), which runs `xw gates --since 7d | bash scripts/gatelib/step-mem-update.sh` (each line to the 7 day maximum plus 10%, never lowered; alert 620831, 2026-12-14: `after`, which runs the path-chosen checks, was listed at 100 MB and peaked at 4022 MB).
- A gate step's go tests run `-parallel` N `-p 1` within its memory (task #2247, 2026-12-14; lead msgs #1630, #1666, #1668): when its `scripts/gatelib/step-mem.txt` line names a per-test cost (`STEP MB [since YYYYMMDD-HHMM] test PER [base BASE]`), gate.sh's `go_par` exports `GOFLAGS='-parallel=N -p=1'` for that step, N = (its line, no more than the budget, minus BASE) / PER, at least 1 (gatelib.sh `gate_go_parallel`); a step with no PER keeps go's defaults; `XO_GATE_GO_PARALLEL=N` sets N for every step. `-p 1` because `-parallel` limits only one package's tests. corpora (internal/llvm's Diff tests): 1400 MB plus 1300 MB a test, measured on host 2 (-parallel 2 3557 MB in 472 s, 4 5705 MB in 302 s, 8 10827 MB in 267 s; go's default, 18 there, near 15 GB), so 4 in host 2's 7509 MB share.
- `XO_GATE_CORPORA_PARALLEL=N` caps the corpora-all step's `go test -parallel` (task #525, 2026-11-22); the lead's tier Mac gates set 12 (`TIER_CORPORA_PARALLEL`, empty for go's default), since tier 926's step held about 28 cores for 7 minutes.
- `scripts/bisect.sh [--pkg=PKG] [--timeout=D] [--keep] [--skip-verify]
  TEST GOOD BAD`:
  the first commit between GOOD (passes) and BAD (fails) where TEST
  fails, and its author: TEST a go test -run pattern (the package found
  at BAD) or a shell command (it has a space) run with that step's
  XO_CLI. Each step's xo is built with this checkout's seed choice
  (era-correct seeds), every xo cache private and deleted after. It
  tests GOOD and BAD first and stops (exit 3) when GOOD fails or BAD
  passes (a GOOD that already failed once named the commit after GOOD,
  2026-10-22); `--skip-verify` skips that check. After editing it, run
  `scripts/bisect_test.sh` (seconds, no xo build). On a host (task
  #459): `amd64-run.sh REV NAME script scripts/bisect.sh TEST GOOD BAD`
  from the Mac (one lease, at most 45 minutes; #469's four steps took
  193 s with each step's xo already in the host's checkout cache), REV a local commit that adds
  the repro script; TEST a command like `bash
  "$XO_BISECT_ROOT/scripts/repro.sh"` (XO_BISECT_ROOT is the invoking
  checkout, so the repro need not be in the steps' trees; exit 0 good,
  1 bad, 125 skip), each step's xo built with the host's seed
  (XO_BISECT_SEED, which offload-amd64.sh's script mode sets). Proof
  case: #469's repro on linux/amd64 named 19e3f5961 between 8d8741fe5d9a
  and 39477ffb8 (2026-11-20; ~/xo-lead/notes/xw-1/469-bisect.out). Run it
  as `HEAVY_CLASS=bulk ~/xo-lead/agents/heavy.sh NAME scripts/bisect.sh
  ...`, once the lead has named you the bisect owner (CLAUDE.md).
  A crash or a failure that could be intermittent (a fault, a signal,
  a race, a timeout) is first rerun on BAD about 10 times to measure
  how often it fails, and bisected only if it fails every time; an
  intermittent one goes to a repro loop and its owner instead (lead,
  2026-10-27: an xo SIGSEGV that hits about 1 in 32 builds was bisected
  twice, and its GOOD failed, before the repro showed it predates the
  range).
- `scripts/progen-batches.sh`, the amd64 progen runner, TestArithOracle.
- `scripts/lead/objverify.sh XO OUT [NAME...]` (task #359), the object file and debug info class guard: each golden built with --dsym (darwin, whole program and XO_SEPCOMP=1) or --debug-info=split (linux), then `dwarfdump --verify` (or llvm-dwarfdump), `readelf -W -a` warnings on linux, and an lldb breakpoint on xo_f_main that must stop on main's line table entry row. Reverting the prologue_end mark (4141e07cd) fails it (BREAK closures want 23 got 25); 664a1277e's weak duplicate no longer arises at 502a0170c, so its revert passes. Last verified: 2026-11-18.
- `scripts/pass-fuzz.sh XO BACKEND OUT SEED ROUNDS [NAME...]` (task #358,
  the miscompile class guard, 2026-11-18): the amd64 sample and the pass
  hunt's goldens with a random third of the optional passes off
  (`XO_PASSES`, from SEED and the round) and `XO_POISON_FRAMES=1`, each
  against its want.txt; a failure reruns with every pass on to tell a
  pass's doing (`FAIL`, with its XO_PASSES) from a golden broken anyway
  (`BASE`). Linux hosts only; `amd64-run.sh REV NAME script
  scripts/pass-fuzz.sh - amd64 pf SEED ROUNDS` (`-` is the host's built
  xo). Zero cost on the default path (nothing in xo changes). Proof:
  de11c4e13's fix reverted fails round 0.
- `scripts/codesize.py BINARY` (`__text` only: a split link's `_ptext`, the program's own modules, is not in it; sizebreak counts both): where a darwin/arm64 build's `__text` goes (functions, modules, generic copies, instruction kinds, whole value word copies, release runs, constant addresses); bench/results/xo-code-size-2026-10-18.md.
- `scripts/docker-newest-go.sh DARWIN_XO ARCH WORK` (owner, 2026-10-27;
  decision 0393): `use go` against the newest Go release, read from
  go.dev/VERSION when it runs and printed first, in its official golang
  image, with an xo laid out as a release (a Linux xo cross built with the
  Go backend, std, xo-gobind built with this Mac's Go, the helper's source
  under lib/xo): internal/gen's go_* goldens and a bind of strings, strconv
  and encoding/json, PASS or FAIL each, exit 1 on any failure.
  `XO_ROOT=DIR` tests another checkout (main, to see a bug before its
  fix). Run it as `~/xo-lead/agents/docker-up.sh && HEAVY_CLASS=bulk
  ~/xo-lead/agents/heavy.sh NAME scripts/docker-newest-go.sh bin/xo arm64
  WORK; ~/xo-lead/agents/docker-up.sh stop` (it needs the network for the
  version and the image). Last verified: 2026-10-27.
- `scripts/arm64-identity.sh`, `scripts/docker-goldens.sh`,
  `scripts/intel-goldens.sh XO HOST REMOTE_DIR WORK` (the Intel laptop;
  owner rules in the lead's notes: one new directory, nothing deleted),
  `scripts/macho-link-compare.sh` (`scripts/macho-symview.py code|data
  EXE` prints an executable's code or data by symbol, for its
  differences).
- `scripts/gate-http.sh OUTDIR [STEP...]`, `scripts/fuzz-http.sh OUTDIR
  [SECONDS]`.
- `xo test --since=REV DIR` and `xo test --std-module=M --since=REV`
  run once, only the tests a change since REV (your merge base) reaches;
  an unchanged `--std-module` run of a module whose tests use only the
  fakes replays its stored result in about 50 ms (decision 0701).
- `xo test --watch DIR` reruns only the tests an edit reaches (a test
  that names a changed function, an edited or new test; `a` and Enter
  runs all); `xo run --watch DIR` restarts the program only when the
  built binary changed (SIGTERM, `--grace`, then SIGKILL). `--json` gives
  a line a cycle and `last.json` under `<user cache>/xo/watch/HASH`, with
  the builds (decision 0267; nothing is written into the project since
  2026-10-22).
- Test programs started by Go tests run in their own process group and
  are stopped (TERM, then KILL) when the test ends (testtmp.Guard).
- A long package suite that fails only some tests: when the fix changes
  only those tests' own code, rerun only them (`go test ./PKG -run
  'TestA$|TestB$'`, a gate), not the whole suite; rerun the suite only
  when the fix changes code other tests use (2026-10-24: internal/arm64's
  37 minute suite reran in full for a 1.6 s TestMachoBinCache fix and held
  a bulk slot and the measurement window).
- A change to an xo command's flags, `-h` help or printed output runs
  the full `go test ./cmd/xo` suite (about 4 minutes), after `go test
  ./cmd/xo -run '^TestCLIHelp$' -update-help` and a look at the diff; and
  a `-run` pattern that matches nothing passes as "ok" (with -v, "no tests
  to run"), so check the count of tests it ran (2026-10-24: a gate's
  `-run 'TestHelp'` matched nothing, TestCLIHelp/test failed on main).

### Std maturity evidence (decision 0616)

A fuzz harness (`internal/stdtest/*fuzz_test.go`) puts the hostile
dictionary in a share of its cases (task #352, 2026-11-18): package
`internal/hostile` has `Ints`, `Uints`, `Lengths(width)` (top-bit
lengths and counts), `Digits` and `Hex` (runs past Int), `UTF8` and
`CutUTF8(s)` (cut inside a rune, surrogates, overlong), `Nest(open,
close, n)` with `Depths`, and `Pick(r, xs)`. Use them in place of a
harness's own edge values: about 15 std faults on such input were found
by reviews after the module was fuzzed. A harness whose cases come from
a generator calls them there: `scripts/stdcorpus/NAME*.go` imports
`internal/hostile`; an oracle module of its own
(`scripts/stdcorpus/NAMEoracle`) keeps a byte-for-byte copy at
`hostile/hostile.go` (`cp internal/hostile/hostile.go
scripts/stdcorpus/NAMEoracle/hostile/`; repotest
TestHostileCopiesCurrent checks the copies). repotest
TestFuzzHarnessUsesHostile fails on a harness when neither it nor the
generator it names calls them; harnesses not yet converted are listed in
`internal/repotest/testdata/fuzz-hostile-todo.txt` (drop the line when
converting). The html and websocket harnesses, with the dictionary in
place of their own values, find 5834fc96c's and 6d6aaf8a4's Int overflows
again within 10,000 cases when those fixes are reverted.

The scheduled std fuzz rotation (task #1107, xw schedule job `fuzzrot`):
`~/xo-lead/agents/fuzzrot.sh` fuzzes the next FUZZROT_N modules (default
4) of `go run ./scripts/stdproven fuzzmods` (every module with a fuzz
harness, sorted) for FUZZROT_MIN minutes each (default 15), on hosts 2
and 3 in turn (one host a run), each module a plain lease in the host's
lane through stdproven-offload.sh. Its state
(`~/xo-lead/xw/sched/fuzzrot.state`) holds the next module, the run count
and each module's next seed (`-from`), so runs resume and never repeat
seeds; the evidence is not committed. A fuzz failure files a bug task
for the lead with the test, seed, host and commit; a run that breaks
another way keeps the module's seed. Between runs (and before a failed
seed's rerun) the worktree loses every file a run left under std,
compiler, internal/stdtest and scripts/stdproven, the paths
stdproven-offload.sh wants committed: a failing case's corpus file
(std/testdata/fuzz) stopped the rerun and the later modules at "commit
first" until task #2156. fuzzrot_test.sh checks the order, the host
turn, the seeds, the task and (on a real git origin) that cleanup.
Last verified: 2026-12-13.

The scheduled race and long test rotation (ADR 0774 item 2, task #1108,
xw schedule jobs `racelong` and `racelong-amd64`):
`~/xo-lead/agents/racelong.sh` runs the next RACELONG_N units (default 8)
of `go run ./scripts/stdproven racelong-units` (211 at 81820b30aa:
`race:std:MODULE`, xo test --race of a std module's tests and corpus;
`race:compiler:DIR`, xo test --race of compiler/DIR; `long:PKG:K`, go test
-v without -short of the K-th chunk of PKG's tests that skip under -short:
at most six, and at most 8 minutes by the measured times in
scripts/stdproven/testdata/longtimes.tsv, which `go run ./scripts/stdproven
longtimes LOG...` rebuilds from racelong logs, keeping each test's most;
an unmeasured test counts 80 seconds; task #1983) in one plain lease on hosts 2 and 3 in turn, through
stdproven-offload.sh and `stdproven units` (no unit starts after
RACELONG_MIN, 40 minutes; each command has RACELONG_TIMEOUT, 25 minutes).
`racelong.sh --amd64` is the daily slice on the linux/amd64 host: 4
units, 15 minutes, its own place in the list, inside that host's 45
minute plain lease. A failing unit runs once more at a fresh
origin/main on the same host (task #1984): a pass there is not filed;
a second failure (or a rerun that did not run) files a bug task with
its failing tests or race report lines, host and both commits to the
area's agent (long:internal/llvm, arm64, selfhost, cmd/xo to xo-lang-1;
race:std:* to xo-lang-2; the rest to the lead), the lead copied by xw
msg (`RACELONG_OWNER_LEAD=1` sends all to the lead; fuzzrot.sh reruns
a failing seed for a minute the same way and files to xo-lang-2,
`FUZZROT_OWNER`); a unit the
budget skipped runs first next time; a run that ran none keeps its place
(`~/xo-lead/xw/sched/racelong.state`, `racelong-amd64.state`). Repro one
unit: `stdproven-offload.sh WT NAME -- units UNIT`. Each mode syncs its
own worktree (`~/xo-wt/racelong`, `~/xo-wt/racelong-amd64`; RACELONG_WT
replaces it) and holds `WT.lock` for the run: a run that finds a live
holder exits 0 and says so (#1110: both rows shared one tree and the
second's worktree add failed, alert #348882). racelong_test.sh checks
the order, the host turn, the skip, the task, the amd64 slice, the
per-mode trees and the lock.
`racelong.sh --release REV [--amd64]` (task #1907, 2026-12-10: std/grpc
first ran under --race on amd64 in rotation run 8 on 2026-12-09 and
failed 3/3 with a race there since v0.59.0) races the release set,
RACELONG_RELEASE_UNITS (std/http, grpc, tls, dns, udp, websocket, sql,
sqlite), at REV on host 2 or the amd64 host, every unit, in as many
leases as the budget takes, in its own tree (`~/xo-wt/racelong-rel`,
`-rel-amd64`), and leaves the rotation's place alone. ctier.sh runs both
beside a release run's steps (CTIER_RELEASE=1; CTIER_RELEASE_RACE=0
leaves them out), and a failing check fails the run. Each unit's result
goes to xw as a `racelong.unit` event (unit, arch, result, rev, mode)
and each rotation run posts its list (`racelong.units`), from which `xw
racecov` names the units racelong has never run per arch.
Last verified: 2026-12-10.

A scheduled (not release) ctier run checks before each step (task
#1911) and queues no more when its chain's cancel file
`~/xo-lead/locks/cancel/ctier-SHORT` exists (a step's own lease is
`ctier-SHORT-STEP`: cancel both to end the step now and the chain),
when runs.tsv has a passed run at a commit containing this one, or when
the commit is over CTIER_STALE_H (12; 0 off) hours old and origin/main
has moved. It logs `ctier: stopped before step U: WHY`, posts an xw
`ctier.stop` event (subject SHORT, step, why) and ends rc 75: no
verdict, no bisect. Last verified: 2026-12-10.

A module reaches Proven with evidence files under
`std/evidence/MODULE/` (race, stress, fuzz, review), each with a header
naming its commit and the module's source hash.
`go run ./scripts/stdproven hash MODULE` prints the hash and the files it
covers; `go run ./scripts/stdproven gotests [-backends arm64,llvm]
[-check] MODULE` (decision 0720) runs the input tables of Go's own
_test.go files that `std/evidence/MODULE/gotests/tables.txt` lists
through a Go adapter (`gotests/go`) and an Xo one (`gotests/main.xo`),
prints each MISMATCH with both texts, and writes `gotests.md` (`-check`
writes nothing); seconds a module, on the Mac. A FIELDS entry `NAME:const`
takes a package constant (or a `|` of them) as its name for the adapters
to map; a slice of integer or rune literals reads as its values joined
with commas; `NAME=DEFAULT` reads as DEFAULT where a keyed element
leaves NAME out or sets it to `nil` (Go's zero value, `Comma=0`;
zlibTests' `dict=`) instead of skipping it. A `:bytes` input that is not
UTF-8 reaches an Xo adapter's main as "" unless the main keeps it
(std/evidence/compress/gotests/main.xo passes it as U+FFFF, `b64:` and
its base64).
FIELDS `.` reads each element of a table of values (`[]int64{...}`)
as itself, and integer constant expressions of literals fold. A
conversion of a literal (`[]byte("...")`) reads as the literal and
`strings.Repeat(LIT, N)` as its text, and a call of one literal to a
function named `must...` or `Must...` (`mustIP("::1")`,
`netip.MustParsePrefix(...)`) as the literal, which the adapters parse
(std/evidence/netip/gotests). Since task #1549 (2026-12-05):
`math.Float32frombits(LIT)` and `Float64frombits(LIT)` read as the
integer bits (std/evidence/float16/gotests), time's units
(`10 * time.Millisecond`) and `time.Duration(N)` fold to nanoseconds
(std/evidence/rate/gotests), and a `:const` field takes another
package's exported constant as `PKG.NAME` (`otp.AlgorithmSHA1`,
std/evidence/otp/gotests); a `NAME:bytes` field keeps text
that is not UTF-8 (other fields skip it), for an adapter that reads
that input as Bytes (std/evidence/gif/gotests). A `NAME:json` field
reads a slice of strings, or of structs of them, as JSON (nil `null`,
a struct as the array of its fields, one left out ""), for nested
tables such as cookiejar's jarTest (`setCookies:json,queries:json`,
std/evidence/cookiejar/gotests). `NAME@PATTERN` reads
the bytes of the file PATTERN names beside the _test.go file, `{}` the
value (`.@testdata/pngsuite/{}.png`, std/evidence/png/gotests); a
missing file is a skipped element. A table named `TestX.range` is the
literal the first `for ... := range []T{...}` of TestX ranges over
(`TestX.range2` the second), the form most of math/big's float tests
use (std/evidence/big/gotests). A `gotests/go/go.mod` (with its
go.sum) makes the Go adapter its own module: it requires the module a
port follows (golang.org/x/net for publicsuffix, httpproxy and idna,
x/text for norm), tables of a package outside GOROOT are read from that
module's source, and the measure line names its version. An adapter
result of "" is an empty line, a case (2026-11-19).
Last verified: 2026-11-19.
`go run ./scripts/stdproven fuzz [-cases N] [-hours H] [-batch N]
[-backends B] [-host LABEL] MODULE` runs every fuzz harness that names
the module (scripts/stdproven harnesses) with fresh seeds until 1,000,000
cases per backend or 8 hours, and writes `fuzz.md`; a seed whose test program the host killed before it checked a case (`signal: killed; 0 passed, 0 failed`) runs once more, logged in `fuzz.md`, and a mismatch or a second kill fails the run (2026-11-15). Long runs go to host 2
outside the lane: `~/xo-lead/agents/stdproven-offload.sh WORKTREE NAME --
fuzz -host "linux/arm64 host 2" MODULE` (run it from a commit on main, so
the evidence names one). stdproven refuses a `-host` label whose OS/ARCH is not the one it
runs on (task #2176, 2026-12-14: a `-host "linux/arm64 host 2"` stress
run under plain heavy.sh ran on the Mac) and names stdproven-offload.sh. A failing run's error shows the last 20000 bytes
of its output; the whole output (a goroutine dump, say) is written to
`~/xo-lead/stdproven-out/NAME/LABEL.txt` and the log names the path
("the whole output of a failing run: ...", task #2043; a local
`go run ./scripts/stdproven` keeps it in the ignored `stdproven-out/`).
A fuzz goes in shards so gates start between
them (lead, 2026-11-16, #98: an 8 hour run outside the lane holds host 2's
memory gates off): `SP_SHARD_MIN=55 stdproven-offload.sh WT NAME -- fuzz
-host "linux/arm64 host 2" MODULE` runs `stdproven fuzz -minutes 55`
shards, each a lease in the host's lane (OFF_MAX_MIN 75), named BASE-sN
(BASE the run's lease name, printed at the start); to stop the whole fuzz
touch `~/xo-lead/locks/cancel/BASE` (or the running shard's BASE-sN): the
loop starts no further shard and stops a running or waiting one through
`heavyd cancel`, exit 130, within SP_CANCEL_POLL seconds (60; task #2090,
2026-12-12: ds-1's cancel/BASE matched no shard and shards 5 to 10 ran;
a cancel/BASE older than the run is removed). Each shard's xw end
comes from the loop, not the shard's own run (task #2175, 2026-12-14:
five partial shards read "pass" and started duplicate chains): "stdproven
NAME-sN: shard N of up to M, partial (S seeds, C cases so far), not the
row's verdict" (M is `-hours`, 8, over SP_SHARD_MIN), and only the shard
that writes the pass ("pass at full depth") or a failing one gives the
verdict. A shard starts
no seed round that its longest round so far would carry past its minutes
(#320, 2026-11-18: a jsonrpc shard began one near its end and ran 1h25m,
past the lease's -max); a shard writes
`result: partial` with `cases:` (`ran:` before task #1843), `elapsed:`
and `shards:` lines, which the
loop commits in WT for the next shard to resume (same source hash: the
counts, time, seeds and log carry on), until `result: pass` at 1,000,000
cases per backend or 8 hours over every shard. stdcov counts only
`result: pass`. With no OFFLOAD_ENV a run goes to the least-loaded of
hosts 2, 3 and 4 (heavyd's running and waiting leases per lane slot; the
first on a tie) and the `-host "linux/arm64 host N"` label is rewritten
to name it; each shard picks again, and a shard that has waited 5 minutes
(SP_MOVE_MIN) moves to another of them whose lane starts it at once. An
OFFLOAD_ENV pins the host; SP_PICK=0 keeps host 2 (lead, 2026-11-16,
alert #4165: three pinned leases waited up to 1 h 47 min on host 4 while
host 3 had 2 of 3 slots free; stdproven_offload_test.sh). Last verified:
2026-11-16. A scaling run (task #2011, ADR 0712) is a timing: it goes
to host 2 with no OFFLOAD_ENV (or the amd64 host when OFFLOAD_ENV names
it), pinned (OFF_PIN, no heavyd move) and labelled for that host; hosts 3
and 4 are refused (rc 2). Last verified: 2026-12-11.
Several runs go as one job, on one xo build:
`stdproven-offload.sh WT NAME -- batch fuzz -host "linux/arm64 host 2" url
+ race url + stress url + fuzz html`; every evidence file comes back and a
failing run does not stop the others. One lease per module (task #1923,
2026-12-10: ds-1's 5-module stress batch held one host 2 slot 5 h+ under a
480-minute cap and every job behind it waited): a `batch` or `par N` run
of more than one group runs each group as a run of its own, each its own
lease and host pick, N at once for `par N` (one xo build per group), so
gates start between them; a group's lease, and a single run's, is
OFF_MAX_MIN, else a budget from its legs with stdproven's defaults for
flags not given, at least SP_GROUP_MIN (60) (task #1931): a stress is
`-minutes` (30) times 3 runs a backend times the backends (2; 1 with
`-parallel`) plus `-check-minutes` (5) plus 25, 210 by default; a fuzz
`-minutes` M plus 40, else `-hours` (8) times 60 plus 40; a race
`-stress-minutes` (10) times 2 plus 40; racelong SP_MOD_MIN (140). Each
lease is named sp-AGENT-KIND-MODULE-NAME (AGENT from XW_AS or
OFFGATE_AGENT; OFF_NAME set is kept), so `touch
~/xo-lead/locks/cancel/NAME` stops that one run; the run's rc is 1 when any group failed, and a
failing group does not stop the others (stdproven_split_test.sh).
SP_ONE_LEASE=1 keeps the old form below: a batch is one job and returns
its files only at the end (gotchas/stdproven-batch-180-minute-cap.md). With
OFF_MAX_MIN unset its cap is SP_MOD_MIN (default 140) minutes a module, a
fuzz group's -minutes M counting at least M + 40, a `par N` run's modules
N at once (task #331, 2026-11-18: a 3-module stress batch hit the fixed
180); an OFF_MAX_MIN set is kept, and a single run keeps offload.sh's 180 (a single run that is not a soak: SP_MOD_MIN). Lanes (task #1596, lead 2026-12-06): a fuzz or racelong run, or a batch holding one, is a soak outside the lane (OFF_NO_LANE=1); stress, race and every other kind take a plain lease in the host's lane, so heavyd's memory admission weighs them (a no-lane stress batch on host 4 held ctier's devllvm lease 2h44m). A batch prints each run's file as it ends and a stop keeps the finished ones (gotchas/stdproven-batch-timeout-loses-results.md). `stdproven stress` (decision 0717, 2026-11-18) runs each backend until 2 runs pass the memory bar (the median of minutes 15 to 17 against the last 3 minutes, under 10%), at most 3, so a module takes 2 or 3 runs a backend; every run is a line of `stress.md`, a mismatch or fault in any run fails it. A module whose evidence needs Go (std/go, or a module or stress program with `use go "..."`, which the native backends refuse with XO1201) runs its stress and fuzz on the Go backend alone when `-backends` is not given, without the `--check=all` run, which is the native backends' memory check (#152, lead 2026-11-18; `goOnly` in scripts/stdproven, TestGoOnlyModule). Evidence for many modules at once (#152, 2026-11-16) goes in phases, stress then race then fuzz, one batch job per host per phase outside the lane (OFF_NO_LANE=1), with `stdproven-offload.sh ... -- par N KIND ARGS MODULE + ...` running N of the runs at once (64 task stress each; `par N batch ...` is read as `par N ...`, and a `batch` or `par` inside a group is refused before the lease, task #1866): 4 wide on host 3, 3 on host 4, 2 on host 2 (its third slot stays for gates). The xw preflight refuses a job past OFF_MAX_QUEUED=3 open runs or while the Mac (hosts 3 and 4 are containers on it) is under its memory or load bar, so a round retries every 5 minutes until it starts. Measured 2026-11-16: stress took 72 min for 9 modules at 4 wide on host 3, 74 min for 5 at 2 wide on host 2, 97 min for 7 at 3 wide on host 4; race takes about 18 to 21 min per module (85 min for 8 at 4 wide on host 3). Fuzz runs in 30 minute shards on the Mac (4 modules at once through heavy.sh, waiting while the load is over 48 or memory under 45% free) and as SP_SHARD_MIN shards on the hosts; a pass is pushed in batches per phase with `PUSHQ_TASK=ID pushq.sh WT --docs` from a fresh worktree. The runner's "commit first" checks
leave std/evidence out, so one worktree serves run after run. The race
kind runs the module's tests (std/MODULE_test.xo, std/native/MODULE_test.xo),
its corpora and its stress program under --race; a module with no tests
and no corpus, as websocket and dns, whose servers the test world cannot
host (http.server there serves requests, not raw connections: #120), gets
its race evidence from the stress program alone on real loopback, which
race.md says (lead, 2026-11-16; -stress-minutes 0 then refuses). The source
hash follows std modules, their std/native files and module specific
llrt files, and std/internal.xo, but stops at the runtime (decision 0616
section 3, amended 2026-11-14); the prelude's own hash is that runtime (std/prelude.xo, std/native/prelude.xo, rt.xo and the llrt core), and its perf evidence comes from the Str, Bytes, List and Map benches scripts/stdproven's perfOwners names (sort, strsplit, bytessearch and the rest; 2026-11-16). Security reviews follow
[std-security-checklist.md](std-security-checklist.md). Last verified:
2026-11-14.

Decision 0769's kinds (task #873, 2026-11-24; the twin bar 2026-12-09,
task #1898): `go run ./scripts/stdproven
scaling MODULE` times each case of std/evidence/MODULE/scaling/main.xo at
n and 10n (fail: the n run under 10 ms, peak memory over 15x, time over
15x for a case without a twin, time over 1.5x the growth of the case's Go
twin at std/evidence/MODULE/scaling/twin measured in the same run with
medians of 3 on both sides, no `scaling guard: NAME` test for a guard
case); `stdproven interop MODULE`
and `stdproven invariants MODULE` run std/evidence/MODULE/KIND/run.sh
(exit 0 and a `measure: ...` line); `stdproven interop -na REASON MODULE`
for a module that ports nothing. The protocols are in decision 0769's
Implementation section. Last verified: 2026-12-09.

## Measuring

- Checks kept (task #1653, 2026-12-07): `go run ./scripts/faultsites
  [-kind overflow|shl|divzero] [-top N] FILE...` counts a fault's call
  sites per function in a native binary's `objdump -d` text or an LLVM
  `.ll` file (`call` and `invoke`: a function with a landing pad raises
  through invoke). Keep a build's IR with a clang wrapper as XO_CLANG
  that copies each `.ll` argument (with `XO_LLVM_SPLIT=1
  XO_LLVM_LTO=none`). Static counts: native inlining copies a callee's
  checks into each caller, so compare backends per function or with
  `XO_PASSES=-inline` (ADR 0793's estimate).
- Spill report (task #392, 2026-12-02): `xo dev spills FILE.s...` reads
  arm64 assembly and prints one row per innermost loop: `spills reloads
  calls cvt_pairs insns function loop file` (stack stores and loads in
  the body, sp or x29 based, a store to frame bytes the function never
  reads being an outgoing argument and not counted (task #1156); calls;
  conversions whose source is another conversion in the loop), ranked by spills plus reloads, then
  conversions, a function counted once across files. `--top=N` (0: all),
  `--func=TEXT`, `--profile=SUMMARY.txt` (the `xo prof` text summary of
  the same program: rank by flat share times accesses). `scripts/spills.sh
  XO OUTDIR [J]` builds every std module's test assembly and every
  bench/perf and bench/xo program and writes OUTDIR/report.txt (the top
  60); about 6 minutes on host 2 at J=6 (273 files), past the xo build.
  A row is a lead, not a proof: a spill outside the hot path costs
  nothing, so for one program rank with its profile. On brotli built
  before #381 (8ea9d82696), the plain report puts estimate_bit_costs_utf8
  first, and `--profile` with an `XO_PROF=cpu ./brotli enc11` summary
  puts update_nodes' three loops first (56.67% flat), the loops #381
  fixed. Prove a fix with `xo bench --ab`. Last verified: 2026-12-02.
- Worker count (decision 0638 step 2, 2026-11-14): the offload hosts
  run in containers, and a native Xo program there follows the
  container's cgroup CPU quota (as Go's GOMAXPROCS); `XO_RTSTATS=1 PROG`
  prints `workers=N` first. Pin `XO_THREADS=N` in a measurement that
  compares hosts. To run under a quota without Docker, the amd64 host
  has a writable cgroup v2: `systemd-run --user --scope -q -p
  CPUQuota=200% PROG` (cpu.max 200000 100000, as `docker --cpus=2`);
  host 1 and host 2 have read-only cgroups and no Docker. Per-thread
  CPU and the scope's throttles: read /proc/PID/task/*/stat (fields 14
  and 15) and the scope's cpu.stat nr_throttled each 100 ms (decision
  0640's residual: ~/xo-lead/notes/xo-lang-2/thr/thr100-remote.sh).
  `XO_THREADS=N` counts main's helping thread since decision 0640, so
  a run with N workers plus main is now XO_THREADS=N+1.
- Code size by cause (decision 0443): `xo dev size --by-cause PROG`
  builds PROG native (arm64, or amd64 with
  `--flags=--target=linux/amd64`; not windows) and splits its code bytes into body,
  frame, fault_exit, landing, fault_stub, preempt, rc, copy, inline_rt and
  data, with the top functions and modules of each; `--save=FILE` keeps
  the rows, `--diff [--top=N] A B` compares two saved runs (flags go
  before the files: one after them is read as a file). Use it for any push
  that claims a size change (name the cause that moved, not only the
  total) and at each release. xo itself takes about 50 s
  (`xo dev size --by-cause ./compiler/xo`); size it with a stage 2 xo,
  since the checkout's bin/xo was built by the older compiler and a
  codegen change does not show in it. XO_SIZE_CAUSES=FILE on any arm64
  build writes the rows (its parts assembled again past the object
  cache); the tool prints the share of `__text` they cover (99.9% for
  xo, 2026-10-30). Last verified: 2026-10-30.

- Where an `--ab` runs (owner, 2026-10-30): a claim that is not darwin
  specific runs on the linux/arm64 offload host with
  `~/xo-lead/agents/ab-host.sh BASE NEW NAME [--rounds=N] -- self|edit
  PROG|PROG` (offload.md; `edit PROG` is the warm rebuild of a program,
  the claim of a front end, cache or linker change); it needs no heavy.sh
  slot and no Mac measure window. `self` has both xos build NEW's
  compiler/xo; when NEW adds a std function the compiler calls, BASE
  cannot build it ("round 0: A: exit 1"), so use `self=a` (BASE's
  sources, which NEW's std also builds; 2026-10-30).
  `stage2` before the mode (`-- stage2 self`) rebuilds each side's xo
  with itself first: use it whenever a self, self=a or edit claim comes
  from a change to code generation or the runtime, which a seed-built xo
  lacks in its own code (gotchas/measure-xo-speed-needs-self-built-xo.md,
  hit 2026-11-04 and 2026-11-08); those modes warn without it (lead,
  2026-11-08). A pass change (a compiler/ source the xo runs) needs no
  stage2: the seed compiles the new pass code into xo.
  `scorecard [FLAG...] [TWIN_DIR...]` as the mode is decision 0727's
  scorecard of a compiler-wide change (task #478, scripts/scorecard, run
  from NEW's tree): every std bench twin's Xo/Go ratio for A and B
  (decision 0726: median of per-round ratios, at least 30 rounds; twincheck
  `-xo-b`), each test/codegen program's own functions' instruction count
  in `xo asm` with the functions that changed, and compiler/xo's build
  wall and phase medians (`-self-rounds N`, default 3). Narrow it with
  twin dirs (`bench/perf/adler32`), `-corpus-run RE`, `-twins=false`,
  `-corpus ""` or `-self ""`; locally: `XO_CLI=A XO_STD=A/std go run
  ./scripts/scorecard -b B -std-b B/std` under heavy.sh (2026-11-20).
  `AB_DRIVER=REV` builds a third xo at REV that runs `xo bench --ab`
  instead of NEW's: use `AB_DRIVER=origin/main` to rerun an old pair,
  whose own xo bench is older than the round-order fix (4bd89c76b, task
  #373; 2026-11-18).
  `AB_ENV='KSCALE=4 XO_X=1'` sets variables for both sides on the host
  (task #1873, 2026-12-09: the run forwards no other environment): the
  bench driver, both xos and the program's builds and runs see them, the
  two xos' own builds do not; the header line names them. Words split on
  spaces; a name the run sets itself (PATH, HOME, GO*, XO_SEED*, XO_STD,
  the cache and lead variables) is refused (exit 2).
  PROG is built from each side's own tree: when its files differ between
  A and B, ab-host prints `ab-host: WARNING: PROG differs between A and
  B` and the commits (task #1877, 2026-12-09: a REPS argument added in
  the range read as a 4.6x regression); read it before B/A
  (gotchas/ab-host-prog-from-each-side.md).
  Its end reaches the agent from xw as `offload ab-host-NAME: pass` (or
  `FAIL rc N`): ab-host.sh records offload.start and offload.end itself,
  in heavyd's lease too, where offload.sh records none (#420,
  scripts/lead/ab_host_events_test.sh).
  One --ab per agent (#171): a second ab-host.sh from the same Claude
  session while its first is live or queued is refused, exit 2 (read
  the first result, then queue the next; `AB_HOST_MULTI_OK=1` skips it).
  Rounds (owner, 2026-11-18, question #163, lead decision #167; this
  replaced 2026-10-31's "Do 3 rounds"): every --ab runs 4 rounds, `xo
  bench --ab` and ab-host.sh by default, after 1 warmup (3 for `edit`);
  an odd `--rounds` runs one more round (task #372, 4bd89c76b), so each
  side runs first equally often: with 3, one side ran first twice, and a
  second-run-slower effect read as a speedup of the other. Do not pass
  `--rounds=3`. Small effects and "no slower" claims run 4 too (no
  10-round confirmations, owner 2026-10-31); report a 4-round verdict on
  an effect under about 3% as such. A wall_ms verdict needs both medians
  at 100 ms or more ("too short", decision #162). On Linux `--ab` runs
  both sides from copies in one /dev/shm directory (task #378: on ext4 a
  cp copy ran 9.3% slower than its tar extracted original), a tmpfs that
  allows exec (task #382: else `XO_BENCH_STAGE=DIR`, or exit 2); a
  hand-made null A/B compares two copies written the same way. A run given more than 5 rounds by hand runs with `xo bench --early` (2026-10-31, owner's OK): from round 5
  the run stops once wall, CPU and max RSS (or `--metrics`) are each
  decided better, worse, or the same within 1% at two looks in a row,
  each look at alpha over the number of looks; the output says "stopped
  early after N of M rounds".
  The Mac's measure windows are only for darwin only claims (Mach-O,
  the macOS scheduler or syscalls) and Mac memory footprints.
- Two xos building through one back-end cache (Xo Lang 4, 2026-11-06):
  the second build of each --ab round ran about 25% slower than the
  first, whichever side it was, since it followed the other xo's build
  (a cache per side, or A against A, showed none). Give each side its
  own cache (`--env-a=XO_BACKEND_CACHE_DIR=DIR/a`, `--env-b=...DIR/b`)
  and output (`-o out-{side}`: `{side}` in an argument is `a` or `b`).
  `xo bench --ab` warns when a build, run or test would share one
  cache (both sides' XO_BACKEND_CACHE_DIR equal and the cache on).
  `xo bench --ab` prints a "same slot B/A" column (JSON
  `same_slot_first`, `same_slot_second`): B's B-first runs against A's
  A-first runs, and the same for the second slots; when they disagree
  the sides interfere. gotchas/bench-run-position-effect.md. Last
  verified: 2026-11-06.
- A placement claim (a sweep over XO_ARM64_PAD, an alignment, a layout)
  carries the one-binary control beside it: the same statistic with one
  binary in every slot (16 slots x the rounds); only a spread above that
  floor is placement. A run under about 100 ms varies about 14 percent
  run to run on the Mac even in a quiet window (interp, 50 ms: one
  binary as 16 placements gave 1.139, the same as every sweep that day,
  2026-10-29, gotchas/placement-sweep-noise-floor.md); a 600 ms run's
  floor is under a percent (collatz 1.008). Make the run long or carry
  the floor (owner, lead, 2026-10-29).
- `xo bench --ab` with no --max-load counts a round as loaded when a side
  starts at the load sampled before the first round plus 3 (at least 6);
  the load line prints that baseline (2026-10-28,
  gotchas/bench-fixed-load-limit.md).
  A program that loads the machine itself (a cold self build, about 7 of
  host 1's 12 CPUs) leaves the next round's 1 minute load above that
  limit: every round is left out (`used 0`, `loaded: 7 of 7`, and an
  empty `metrics`) and --load-wait does not help, since the load is the
  bench's own. Interleaved A and B load it alike: pass --max-load near
  the CPU count (11 on host 1) and read the per-round values (2026-11-08,
  decision 0562's self build timing).

- `xo vet --cost --cost-std DIR` notes the cost patterns (XO0907 to
  XO0914) in the std code program DIR reaches; cmd/xo TestVetCostStd runs
  it over bench/perf and keeps std free of new XO0913 and XO0914 notes
  (allow-list: cmd/xo/testdata/vetcost-std-allow.txt, a reason a line).
- A new std module, or a port of a Go package, reads
  knowledgebase/std-performance-guide.md first and ships a Go twin
  (bench/perf/<module>, twincheck) with a timing row in the std timing
  audit (owner, 2026-10-28).

- Measure the build that ships, and check a stand-in before trusting it
  (lead, 2026-10-27; Last verified: 2026-10-27): three 0377 runs measured
  a fixed cap with no raise while the default to flip was mode 3, and
  were dropped after waiting; a faster stand-in (the HTTP server's cold
  build for the self build) is calibrated first against a case whose
  answer is known (fixed cap 4: +26% on the self build), and a mistyped
  flag (`--env-b X` for `--env-b=X`) made three jobs exit in a second, so
  check one job's log before queueing its siblings.
- One A/B per measure job, about 30 minutes at most (lead, 2026-10-27;
  Last verified: 2026-10-27): every slot run waits while a measurement
  holds the measure lock, so a job of four 20 round self build A/Bs
  (la10, 02:07 to about 04:15) held both slots idle for two hours while
  two milestone gates waited 115 minutes. Queue each A/B as its own
  `HEAVY_CLASS=measure` job, launched with run_in_background (never a
  trailing `&`: the job's PID is then lost), so gates run between them.
- `xo bench --ab` only as its own measure job (2026-10-27): inside a gate
  or slot run it would wait for the quiet window that waits for that gate,
  so it exits 2 there with that advice (XO_HEAVY_SLOT set by heavy.sh, not
  `measure`, not the window's own run, and no --no-guard or --guard;
  gotchas/bench-ab-inside-gate-deadlock.md). A quick instruction count in a
  gate reads `/usr/bin/time -l`'s "instructions retired" line instead.
- Before queueing a bulk gate, run its new tests alone in the gate class
  (lead, 2026-10-27): g499's first bulk run failed only on its new
  test's own expectations (a line number, a type annotation), and the
  rerun queued for another hour.
- Ceilings before building (lead, 2026-10-27; Last verified: 2026-10-27):
  before building a speedup step, measure the most it can save. Stub or
  skip the phase on a throwaway branch (never pushed; output ignored),
  time the target quiet with n=5 interleaved in the gate class, and only
  build steps whose ceilings add up to the goal. A budget summed from
  per-phase CPU time is not a wall estimate: ADR 0382 stage 2 was built
  and gated against a CPU budget and broke even, and stage 3 plus the
  chain delivered 11 ms of about 35 planned, while the oracle table
  (Lang 1, o497) priced every remaining candidate in about an hour,
  dropping two of them at about 0 ms. A stub that changes a pass's output
  measures its downstream effects too, so check a candidate's own share
  with a same-output variant or its profile before trusting the ceiling
  (2026-10-27: the prune_unwind stub's -17.5 ms on HTTP was downstream;
  the pass made 2 ms cheaper moved the wall 0 ms).
- Fewer instructions is not faster (agent poll 2026-10-26: the most
  misleading trap; Lang 3's cut_suffix ran +1.6% instructions and +9.7%
  wall, an IPC drop). `xo bench --ab` on macOS reports cycles,
  cycles_per_op and ipc beside instructions, each with its B/A interval:
  explain a wall change that instructions do not with the cycles and ipc
  rows, and quote them with the instruction ratio. Linux GNU time has
  neither counter (`n/a`).
- Code size is measured with `go run ./scripts/sizebreak [-top=N] [-json]
  [-reach] BINARY` (Mach-O and ELF; use it through heavy.sh like any build
  or test): it sizes every text symbol by the gap to the next one, checks
  the gaps against the code size and fails when they do not cover it
  (the code is `__text` plus a split link's `_ptext`, ELF's
  `.text.xoprog`, which holds the program's own modules past std's when
  it links against the std store; xo's own build has none: `__text` alone missed
  0.42 of a gcp Calendar program's 2.02 MB, aws-43 2026-11-13; quote the
  `code` line, and `size -m`'s `__text` alone only for a program with no
  `_ptext`),
  groups the symbols by module from the `_xo_f_<module>_2e<name>` mangling
  (an ELF binary's symbols have no leading underscore: `xo_f_...`, `xo_h*`;
  the Map families xo.map, xo.mlog and xo.maph broken out per element
  type, then the hidden `_xo_h*` helpers and the non-Xo symbols), and
  prints the groups and the top symbols. `-reach` adds a lower bound on
  unreachable code (direct branches plus materialized addresses, arm64
  Mach-O and ELF, whose roots are `main`/`_start` without the underscore;
  indirect calls are not followed, so a listed symbol may still run). A
  size claim quotes sizebreak's `__text` and group table, not hand-run
  `nm`/`otool` numbers, so two reports compare the same way (lead,
  2026-10-24).
- Before starting on a ranked gap (lead, 2026-10-22: five items that
  day came from old tables: two already fixed, one misread, two
  stale), re-measure it on today's main and cite the figure's file:line
  and date; rankings name their source the same way.
- An A/B pair differs in the change only (lead, 2026-10-24: three runs
  thrown away that day): build both programs from one revision, the base
  from that revision's file and not a moved origin/main (`git show
  origin/main:FILE` picked up another push), with xos built from committed
  trees (a dirty tree's xo, XO_DIRTY set, runs on cold caches and measured
  5 times slower), and print each xo's `xo version -m` and each build's exit
  status (`set -o pipefail`; a failed xobuild behind `| tail` left the old
  xo in place). A `HEAVY_CLASS=gate` run logs `queued (gate)` at once and
  a `gate waits:` line (memory, gate count, load, quiet window) whenever
  the reason changes, so a waiting gate is not a failed launch; check
  its log (`~/xo-lead/agents/heavyd logpath NAME-cmd.log`) before starting it again (2026-10-30).
  Start a measurement with `HEAVY_CLASS=measure
  ~/xo-lead/agents/heavy.sh NAME CMD...` (2026-10-26): it waits its turn
  (one measurement at a time), waits out the lead's full tier or main
  check without a window, drains (new slot runs and gates wait, "a
  measurement drains"; quick runs go on) while the running slots and gates
  finish (at most 30 minutes; past that it exits 75, refused, rather than
  measure under load: start it again), opens its quiet window when its
  timed run starts (2026-11-15), runs, and closes the window, so no lead
  go is needed; never start one by hand when the
  load drops (two runs started that way overlapped another agent's
  window).
- heavy.sh sets `HEAVY_JOB=NAME` in every job's environment (nested jobs
  too), and `go run ./scripts/xobuild` checks it (lead, 2026-11-05, after
  two direct xo builds in one afternoon). On the Mac, a build outside
  heavy.sh is refused with exit 64 (`go run` reports it as exit status
  1, with `exit status 64` printed). Elsewhere (an offload host, a
  contributor's machine) it prints one warning line and builds.
  `XO_UNGUARDED=1` skips the check. `--key` and `--stamp-args` build
  nothing and are not checked. `go run ./scripts/xocheck` makes the same
  check (internal/xotool Unguarded) only when it would build: when no
  xo has the tree's checker sources and neither bin/xo nor the shared
  cache holds a build of the tree's key (xotool.Built; lead, 2026-11-05:
  a 60 s xocheck build ran outside heavy.sh). A Mac script that builds xo
  (scripts/release.sh, a repro script) runs under heavy.sh, or sets
  XO_UNGUARDED=1 when it must not take a slot.
- Build both sides of an A/B (`xo build` in a scratch script, `xo bench
  --ab`) with `XO_INLINE_STRICT=1`: without it a module that fails
  verification builds without inlining and says so in one warning line
  that `| tail -1` or `> /dev/null` hides (gotchas/arm64-inline-verify-fallback.md;
  observed again 2026-10-24 on an RC change). gate.sh, hourly.sh, the Go
  tests and bootstrap-xo.sh already set it. Since 2026-10-24 such a
  binary also says so in `xo version -m` (`build inline=fallback`), and
  `xo bench --ab` refuses it (exit 2) unless `--allow-fallback`.
- Before asking for a Windows CI run (lead, 2026-10-22: four of five
  crash and PDB runs failed on setup, not on the code): build the
  script's programs on the Mac with the oldest seed that CI may use
  (an import or intrinsic the seed lacks fails xobuild's smoke), run the
  script's steps under Wine, and check every tool it calls exists on
  the runner (no clang, no cdb by default).
- Before writing a bench results file, run `go run ./scripts/twincheck DIR`
  (through heavy.sh): it builds the bench program and its Go twin, runs
  both, and compares the lines they print, so a results table's checksums
  are known to agree. It found that bench/perf/aesgcm's and chacha's `open`
  checksums had never matched (Xo's internal.crypto_op("aes.open" and
  "chacha.open") returns a status byte then the plaintext, which the twins
  did not count; 2026-10-24). A bench directory's `twin.txt` says how to run
  it: cases (`XOPROG GOPROG [ARGS] [-- GOARGS]`, `-` for the directory's
  default program), `compare fields N` for a program that prints its own
  timing as another field, `env KEY=VALUE` for a smaller iteration count,
  `require MODULE VERSION` for a twin importing outside the standard library
  (built offline from the module cache), and `skip REASON` for a server.
  It is a pre-results step, not part of the hourly tier: it builds every
  program twice. `-time N` also times each agreeing case's two programs N
  times, alternating, at full size (without twin.txt's env), and prints
  `time NAME xo MS go MS ratio R` (medians, Xo over Go): a survey's first
  cut across every twin (2026-11-07), not a claim about one change, which
  still takes `xo bench --ab` on an offload host. A mismatch in a bench that has a results file is a finding
  to report, not to fix quietly.
- A bench directory may also hold a C twin, `twin.c` (task #395,
  2026-12-02): twincheck builds it with `$TWINCHECK_CC` (default `cc`),
  the flags of twin.txt's `cflags FLAG...` line (default `-O2`) and `-lm`,
  runs it with the Go twin's arguments, and holds its output to the Go
  twin's; `-time N` adds `c MS cratio R` (Xo over C). A twin that sums
  Floats builds with `cflags -O2 -ffp-contract=off` and the Go twin wraps
  each product in `float64()`, since Xo never fuses a multiply-add.
  bench/perf/kernels is the suite of kernels written here with both twins.
- twin.txt's `input DIR [ARGS]` feeds every side the output of another
  bench directory's Go twin as standard input (made once per run),
  `expect OUT [ARGS] [< IN]` holds the Xo program to a committed expected
  output file, and `clibs -lNAME...` links the C twin with a library
  after its source (task #1180, 2026-12-02). bench/perf/clbg holds the
  ten Benchmarks Game programs: knucleotide, revcomp and regexredux read
  fasta's output, and pidigits (GMP) and regexredux (PCRE2) need the
  library on the host; on the Mac run twincheck with
  `CPATH=/opt/homebrew/include LIBRARY_PATH=/opt/homebrew/lib`.
- A change to the build cache's lookup, store, listing or prune paths
  is timed against the real shared user cache (tens of GB, every shard
  full), not only a small private one, before it is pushed (lead,
  2026-10-24: 284b87da9 listed whole shard directories with a stat per
  entry; fast on a private cache, 120 s timeouts on the 19 GB user
  cache, main slowed for 1 h 40 min until 712928e22 reverted it; gotcha
  fs-read-dir-stats-every-entry.md): one cross-target `xo dev goldens
  --build-only` of a few goldens with the new xo, against the user
  cache, with its wall time beside main's.
- A slow build or run starts with a breakdown before any hypothesis
  (lead, 2026-10-23: four Windows CI runs and about five agent-hours
  went to cache theories, cold pack, prune, cold keys, pack size, until
  `--phase-times` showed 538 of 564 s in link; the cause was xo.exe
  built with the Go backend): the first run of an investigation sets
  `--phase-times` and `XO_CACHE_STATS=1` (windows-race.sh sets both), or
  `XO_PROF=cpu` for a program, and compares the same breakdown from a
  known good xo. Check how each xo under comparison was built (`xo
  version -m`: backend, release preset) before blaming the code.
- A measurement needing a quiet machine runs with HEAVY_CLASS=measure
  (above); inside a window the lead opened by hand, it waits with
  `~/xo-lead/agents/quiet.sh wait [LOAD]`.
  A drain yields to waiting gates after HEAVY_MEASURE_YIELD_S (300) and
  drains again, but its HEAVY_MEASURE_DRAIN cap (30 min) runs from the
  first drain through every yield: at the cap it is refused (exit 75)
  with a line that says to run it on host 1 (#415, 2026-11-19:
  l1-87-mvar drained 06:44 to past 08:18, the cap restarting on each of
  18 re-drains, at a load the host 3/4 VMs keep near 13 to 22).
  The drain's quiet test (load under HEAVY_MEASURE_LOAD, 7) leaves out
  the CPUs the Mac's VMs use (ps %CPU of each Virtualization.framework
  or QEMU process): its lines read `load 5.40 (20.40 less 15.0 for the
  VMs)`, so a Mac-only timing is not refused while the VMs run gates
  (#421). The VMs still hold their cores: a timing that needs the whole
  Mac waits for them by hand (`heavy.sh --status`, host 3/4 lanes).
  Last verified: 2026-11-19.
- Gate before measuring a runtime or allocator change (lead, 2026-10-26:
  a threshold allocator was measured twice and its self-build footprint
  taken before its fixed point from the seed showed a race that crashed
  s1; every number was redone): the fixed point (from the seed when the
  change is in std/native or llrt) and the change's tests pass on the
  exact build you measure, then the `--ab`.
- An arm64 or x86 isel or emitter change runs internal/arm64
  `TestGoldenAsm` in its gate (lead, 2026-10-26: a compare encoding
  change reached main with four stale assembly goldens; `-update`, review
  the diff, commit the goldens with the change).
- A code generation change (isel, emitter, a pass, an intrinsic, a
  crypto or runtime routine the patterns name) runs `xo dev codegen
  test/codegen` in its gate; since 2026-10-27 its default backends are
  arm64, amd64 and llvm, so the x86 wins are checked too (`// amd64:
  "re"` patterns on AT&T text, the host's object format: `callq`,
  `\tjae ` for a bounds check, `%rip` and `@GOTPCREL` addresses). A new
  x86 win adds its pattern, and checks that it fails with the win
  turned off (`XO_PASSES=-x86_...`) or on the parent's xo
  (gotchas/codegen-absent-pattern-never-matches.md).
  A line `// func *` points the patterns below it at the whole program's
  code (std's and the runtime's included), for an invariant of the
  emitter rather than an optimization of one function (2026-11-07:
  test/codegen/retains forbids `bl ..._x16`, the thunk call a veneer
  breaks; it fails on an xo from before 386a19f3a). Pair an absent
  whole-program pattern with a present one, so a change in how the
  emitter spells the call cannot make it pass vacuously.
- Which tool answers what (owner, 2026-10-22): `xo bench --ab` decides
  "is it faster" (real time, interleaved, with an interval; threads,
  waits and I/O included); callgrind (instruction counts, deterministic)
  and `XO_PROF` say where the cost is. A speedup claim needs an `--ab`
  result. For scheduler, lock, spin, I/O and concurrency changes use
  `--ab` only: callgrind serializes threads, so spin loops look free and
  fiber switches are misattributed. For a codegen only change report
  the callgrind count and confirm with one `--ab` run.
  Run xo itself (or any long program) under callgrind with
  `XO_PREEMPT=0`: callgrind asserts on the runtime's preemption signal
  (gotchas/callgrind-asserts-on-preempt-signal.md, 2026-11-18).
- Two builds or two settings, a verdict with an interval: `xo bench --ab
  A [B] [--env-b=K=V] [--max-load=X] -- ARGS` (decision 0340,
  toolchain.md "A/B measurement"): interleaved rounds, median, spread, a
  95% interval for B/A, "within noise" when it includes 1.0. Use it
  instead of a hand rolled loop. While the lead's measurement window is
  open (a future epoch in ~/xo-lead/quiet), only the window's own runs
  proceed: started through heavy.sh with HEAVY_QUIET=1 (heavy.sh passes
  it to the run), or with XO_BENCH_IN_WINDOW=1 by hand; every other run
  waits for the window to close (2026-10-23: two queued `--ab` runs
  without it sat idle through a whole window, then ran under load). The
  load guard (--max-load) applies either way.
- The compiler's own edit-build time: `xo build --backend=arm64
  --phase-times ./xo` in compiler/ prints each phase, its sub-phases
  (insert_rc.plan|read|apply, inline.apply|verify) and the cache's hits
  (decision 0220 addendum stage D, bench/results/fast-builds-2026-10-13.md
  "Stage D"); `XO_PROF=cpu XO_PROF_HZ=500` on the build, then `xo prof`,
  for where a phase spends its CPU. XO_BACKEND_CACHE=off for the full
  build a cached one must equal.
- HTTP callgrind: `MODE=short bench/perf/http/callgrind-docker.sh` for
  gates (2 to 3 minutes); the full run only for what toolchain.md "HTTP
  callgrind: short or full" lists. `ANN=1` keeps per-function counts;
  `xo dev compare [--json] [--top=N] BASE/run NEW/run [SCENARIO...]`
  prints each scenario's instructions a request and the functions that
  changed most (decision 0264 stage 1; cgcompare.py prints the same and
  stays as the cross-check until stage 2's build stamps land).
- Who allocates (or calls anything) per request: run the callgrind with
  `KEEP=1` (bench/perf/http/callgrind.sh keeps OUT/cg.SCENARIO.N), then
  `xo dev compare --callers='halloc$|rs_new_n$' OUT/run plain`: each
  caller's calls and inclusive instructions a request, names as Xo
  writes them (`obj.halloc`, not `xo_f_obj_2ehalloc`; decision 0264).
  Arm64 tail calls (`b`) bill a callee to the caller's caller; for call
  sites by address run with `CGFLAGS=--dump-instr=yes` (both formats
  read).
  An edge marked `[!]` (JSON `"suspect"`) costs over 4x a call what the
  callee's cheapest edge costs: probably a fiber switch billed to the
  interrupted frame (callgrind runs threads one at a time and charges the
  next fiber's work to the call in progress), not work the callee did.
  On 2026-10-22 `rl_copy_n` showed 9,035 instructions a call from
  `H2Conn.fragment` (15.6% of an h2 request) that a list reuse change and
  `xo bench --ab` showed did not exist. Confirm any such cost with
  `xo bench --ab` before acting.
- Which build an xo is: `xo version --json` (or `-v`): commit, dirty
  diff hash, source key, the xo that built it (decision 0264). The bench
  runners (bench/perf/run.sh, llvm/native.sh, conc/run.sh,
  http/callgrind-docker.sh) refuse an xo whose source key is not the
  checkout's (`go run ./scripts/xobuild --key`); XO_BENCH_ANY=1
  overrides.
- `scripts/asmnorm.py FILE`: an `xo build --asm` file without DWARF
  sections and source columns, to check that a source rewrite builds the
  same code and data (gotchas/rewrite-moves-source-columns.md).
  `scripts/std-identity.sh XO REV_A REV_B` runs it over every
  internal/llvm golden and the compiler with std at two revisions (heavy
  lock, about 25 minutes).
- `scripts/fieldcheck.py [--quick]`: after regenerating x25519.xo or
  nistec.xo's field code, interprets the generated Xo against Python big
  integers and checks that a planted dropped carry is caught. The
  generators are Xo programs: `xo run scripts/gen/x25519fe64` (also
  nistecmul4p, keccaklazy for sha3.xo) prints the code to splice in;
  internal/llvm TestFieldGeneratorsInSync fails when a file and its
  generator disagree.
- `xo vet` XO0530 (a field's large payload bound and shared) and XO0531
  (a large parameter only stored while each caller passes its last use),
  decision 0263.

- `scripts/sign-macos.sh [--notarize] FILE...`: Developer ID signing
  (XO_SIGN_IDENTITY) and notarization (credentials from the environment,
  sourced in a subshell) of macOS binaries; internal/arm64
  TestCodesignAcceptsLinkerOutput checks that codesign accepts
  compiler/macho's output (code-signing.md).
- `scripts/sign-windows.sh FILE.exe...`: Authenticode signing of
  Windows executables with Azure Artifact Signing through jsign 7.5
  (JSIGN_JAR, JAVA; the six AZURE_* credentials from the environment,
  sourced in a subshell; billed per signature), then prints each file's
  certificate subjects and whether the RFC 3161 timestamp is there;
  internal/llvm TestWindowsCertTableAppends checks that a signed
  layout still parses (code-signing.md "Windows").
- `scripts/cache-churn.sh [--dir DIR] [--since UNIX] [--live-min N]` (2026-10-24, decision 0365's churn measurement): the back-end cache's store churn by hour and for the last 24 hours and the whole period, from DIR/store-log and DIR/prune-log: GB stored, GB pruned, distinct ids, GB stored by retired ids (an id with no store in the last N minutes, default 60) and their share. Read only; `--since` defaults to 2026-10-24 about 20:45 local. Run it on the cache's machine, e.g. Sunday morning for the owner's review.

## Waiting (lead, 2026-11-15; waits retired 2026-11-18, decision #165)

Since 2026-11-18 an agent does not wait at all: start the job (a
heavy.sh run, `pushq.sh WT --gated`, `offload-gate.sh WT STEPS`), go on
with the next item, and act on the xw message its end brings (xw
delivers job, gate and push ends to the agent's session; 1769 of 1822 in
the 24 h before the switch, 0 failed; since 2026-11-19 also the end of an
offload run of 2 minutes or more, an ab-host.sh --ab included, as
`offload NAME: pass`, #420, and of a stdproven-offload.sh run of 2
minutes or more as `stdproven NAME: pass`, #422; a lease hand-off,
rc 5 or 78 with `next=1`, is not sent, nor its inner offload.sh's
`offload stdproven-remote.sh` end). ccguard blocks a command that only
waits (`heavy.sh`, `pushq.sh` or `offload-gate.sh --wait`, or a sleep),
in the background too. `xw notify [--since 1d]` counts the deliveries by
outcome. The waits below stay for scripts and the lead's tools.

Never poll a job with repeated status or log reads: over 24 hours of
transcripts about 30% of every agent's Bash calls were such polls, and
each one re-reads the whole session context (plausibly 40 to 50% of all
tokens). Start one blocking wait with the harness's background run
(`run_in_background`), which wakes the session once when it ends, and
work on the next item meanwhile. Each wait polls by itself, prints a
short result, exits with the job's status, and exits 124 at its ceiling.

| Wait | Blocks until | Prints | Ceiling |
|---|---|---|---|
| `~/xo-lead/agents/heavy.sh --wait NAME [--max-min N]` | the newest run of heavy.sh job NAME ends (its log's last `cwd` line starts the run; a log not there yet is waited for) | exit, duration and peak, then on failure up to 20 distinct error lines (`--- FAIL`, `panic:`, errors; else its last lines), on success its last 3 lines | `HEAVY_WAIT_MAX_MIN`, 180 |
| `~/xo-lead/agents/pushq.sh --wait WORKTREE [--max-min N]` | the running push of WORKTREE ends (`$LEAD/pushq-run/BASENAME.run`); at once when none runs | `rc=N`, then that push's last 5 log lines (the pushed SHA, or the refusal) | `PUSHQ_WAIT_MAX_MIN`, 90 |
| `~/xo-lead/agents/offload-gate.sh --wait WORKTREE [--max-min N]` | the running offload gate of WORKTREE ends (its git directory's `offload-gate-run`, kept across reroutes); at once when none runs | `rc=N host=... HEAD=...`, the `pass PUSHQ_RAN=...` line or NOT PASSED with its log, and up to 20 failing test or step lines; a note when the verdict is for another HEAD | `OFFGATE_WAIT_MAX_MIN`, 240 |
| `~/xo-lead/agents/board.sh` | (unchanged: no wait) | | |
| `~/xo-lead/xw/bin/xw` | (no wait: answers in under 0.1 s) | | |

Exit 2 is a usage error or nothing recorded. A job started in the same
command needs no wait: run `offload-gate.sh WT STEPS` or `pushq.sh WT
--gated` itself in the background, and the harness wakes the session
when it ends. The waits are for a job another command started (a chain,
a gate queued earlier, a push from another worktree's script). A NAME
has one live run at a time: heavy.sh refuses a NAME whose run is live
(exit 66, nothing written to its log) and moves an ended run's log to
NAME-cmd.log.1, so each run starts a fresh log (#165; a nested run under
XO_HEAVY_SLOT and `HEAVY_NAME_REUSE=1` append as before; tested by
scripts/lead/heavy_name_test.sh). Tested by scripts/lead/offload_gate_test.sh.
Last verified: 2026-11-15

Stopping a chain frees its leases (#164): a heavyd lease client watches
the processes that started it, up to the agent's claude process, every
10 s. When one of them gets a new parent (its chain was stopped by PID,
so the gate under it was orphaned), a waiting lease leaves the queue and
a running one stops its job, exit 129, with `ORPHAN lease NAME` in
heavyd.log and the lead's bottleneck.log. A run meant to outlive its
caller starts under nohup or with `HEAVYD_DETACHED=1`. Last verified:
2026-11-16

Cancelling a job, lease or tier (#694): `~/xo-lead/agents/heavyd cancel
[-why TEXT] NAME|PID|group:NAME` stops a running heavy.sh run or lane
lease (TERM to its process group and tree, KILL after 10 s; a remote
job stops when its ssh goes) and drops a queued one; the caller sees
exit 130 (LeaseExitCancelled). Only the target's own agent, the lead
(the PID `heavyd lead-agent` writes to `$LEAD/locks/lead-agent`) or a
caller with no agent (the owner's terminal) may cancel; another agent
gets exit 3, no match exit 1, and every cancel is logged in heavyd.log
with who and why. `heavyd group NAME -- CMD...` runs CMD with
HEAVY_GROUP=NAME, which every heavy.sh run and lease under it sends;
`heavyd cancel group:NAME` stops CMD's tree and every running member and
refuses every member (and the group name) for 12 h after. tier.sh runs
itself as `heavyd group lead-tierN` (TIER_NAME names it, TIER_NO_GROUP=1
skips it). `xw job cancel TARGET [WHY]` (workstream 0039b73) runs it
for the caller, takes an `xw jobs` row id too, and the cancel shows on
that row in `xw jobs` ("cancelled by agent N: WHY"). The cancel file a queued lease prints
(`$LEAD/locks/cancel/NAME` or `/PID`) still works for one job: it drops
a waiting run or lease and stops a running one (a heavy.sh run too since
task #783, 2026-11-23, rc 130 and a "CANCEL heavy.sh NAME" line in its
log; before, it left a started heavy.sh run alone). Tested by
scripts/lead/heavyd/cancel_test.go and cancel_run_test.go. Since task
#2064 (2026-12-12) a started no-lane run (OFF_NO_LANE=1, offload.sh's
"no-lane run NAME; to stop it" line) stops on the same file too, here and
on the host, rc 143 (offload_nolane_cancel_test.sh); stdproven-offload
refuses an unsharded fuzz over SP_NOLANE_MAX_MIN (55) minutes, which would
run outside the lane: shard it with SP_SHARD_MIN=55 (SP_NOLANE_OK=1 is the
lead's exception). Last verified: 2026-12-12

## Coordinating (scripts/lead/README.md)

- Gates: `HEAVY_CLASS=gate ~/xo-lead/agents/heavy.sh NAME CMD...`: no slot,
  no queue; starts when 35% of memory is free (HEAVY_GATE_MIN_FREE) and
  fewer than 5 gates run (HEAVY_GATE_MAX) with the load under 48
  (HEAVY_GATE_MAX_LOAD); heavy runs take one of 3 slots (HEAVY_SLOTS; owner, 2026-11-11, was 4) and are
  stopped past 32 GB (HEAVY_MAX_GB). Owner, 2026-11-09, for the 96 GB, 30-core
  Mac Studio. Last verified: 2026-11-09.
  A job whose script (the command, or bash's script operand) has a
  `# heavy: max_gb=N` line in its first 20 lines runs with HEAVY_MAX_GB=N
  and is admitted by N GB (task #796, 2026-11-23: a flat 16 GB cap stopped
  xo-ai's sv26 at 17.4 GB); N over the slot limit (HEAVY_SLOT_MAX_GB, 32,
  raised by the lead only for an agent whose cap rule allows more) is
  refused at start with exit 2.
  The cap and the `peak` line count GPU wired memory too (task #923,
  2026-11-24): a job whose tree holds a Metal client (ioreg's
  IOGPUDeviceUserClient) is charged the system's wired growth since its
  first client appeared, split between such jobs; the stop line says
  "(N MB of it wired for the GPU)". The figure is approximate: other wired
  growth while it runs (a VM starting) is charged to it too
  (gotchas/metal-wired-invisible-to-rss.md).
  A bulk run waits while its agent (the Claude session above it) runs 2
  bulk slot runs (HEAVY_BULK_PER_AGENT, 0 off; task #781, 2026-11-23: one
  agent's three bulk runs held every slot and the owner's xo-ai run waited
  34 minutes), and is not counted ahead of other waiters; `heavy.sh
  --status` shows "bulk: cap 2 per agent".
  A new slot run also waits (it is never stopped for it) while the Mac's
  swap is over 70% (HEAVY_SWAP_HOLD) at a memory pressure level that
  is not normal (kern.memorystatus_vm_pressure_level 2 or 4; any swap
  at 4, task #663: swap in use stays high after the pressure is gone),
  and at level 2 only with under 35% free (HEAVY_SWAP_HOLD_FREE, task
  #701: level 2 stayed on at 56% free and held bulk runs for hours), or
  its 5 minute load over 48 (HEAVY_LOAD5_HOLD), and the admission policy's load rule counts each
  running pass3/pass4 lease at its machine's cores (hosts 3 and 4 run in
  the Mac's Docker VM; task #661, 2026-11-21).
  A new bulk run waits in the queue (task #1692; its status line
  `swap N GB, level L, F% free`), or with HEAVY_SWAP_NOWAIT=1 is refused
  at once (exit 75, the reason in NAME-cmd.log), while
  the Mac's swap in use is over 12 GB (HEAVY_SWAP_REFUSE_GB, 0 off; task
  #1677, bottleneck review 2026-12-07: a gate-class stress and AI jobs
  drove load 62 and 17.5 GB of swap) and the memory is under pressure,
  as macload's overload alert reads it: a critical level, or a level that
  is not normal with free memory under HEAVY_SWAP_HOLD_FREE (35%; task
  #1691: 15.9 GB of swap held from earlier peaks at a normal level, 28%
  free and load 8 refused every bulk run). The line names the swap, the
  level and the free memory. Pushq's runs (HEAVY_PRIORITY=1 or
  a pushq- name), the lead's (lead-) and AI jobs (xo-ai-, ai-) are not
  refused, and a running job is never stopped for it.
  An agent's gate-class job is stopped at 10 minutes
  (HEAVY_AGENT_GATE_MAX_MIN; task #1677, lead 2026-12-07), its log line
  saying where it belongs (offload-gate.sh, offload.sh, or
  `HEAVY_CLASS=bulk HEAVY_DARWIN=1` for darwin-only work); the same
  exempt runs keep the gate class's 90 minutes (HEAVY_GATE_TIMEOUT).
  Tested by scripts/lead/heavyd TestAgentGateLimit and TestSwapRefusal.
  Last verified: 2026-12-07.
- Continuations (task #679, 2026-11-22): an offload.sh job run with
  `OFF_CONT=1` (heavyd -cont) is the next step of a run already under way
  (tier.sh sets it on every offload-tier.sh step after prepare). The
  lane's oldest waiting cont lease goes ahead of the plain queue, behind
  OFF_PRIORITY leases; at most one per lane, so the gates still move. A
  whole-lane (memory or exclusive) lease that arrived before the cont keeps
  its place (#699, 2026-11-22: tier 928's chained steps held pass2 back to
  back and ctier-a023437d81-llvm-0 waited over 70 min for every slot). The
  8-hour tier waited 9.3 h in 2 days, 0.4 h of it at prepare and the rest
  between steps (~/xo-lead/notes/xw-1/offmovable-callers.md).
- Moving off a held lane (task #672, 2026-11-22): an offload.sh job run
  with `OFF_MOVABLE=1` (its script brings its own inputs: no `--put` to
  one host beforehand) may start on pass3 or pass4 once it has waited
  15 minutes (HEAVYD_MOVE_BEHIND_MIN; HEAVYD_MOVE_BEHIND_TO) on lanes
  that a running exclusive or memory lease holds whole, when the Mac's
  admission admits it; offload.sh then runs it on that lane's host
  (HEAVY_LANE_ENV) and heavyd's log says "moved from SPEC to LANE".
  Without OFF_MOVABLE a job waits on its own lane as before.
- Overflow to host 1 (task #784, owner 2026-11-23, xw decision #328;
  #823, owner 2026-11-23, also with hosts 3 and 4 up): a plain lease
  (any but OFF_PIN=1, a tier step with OFF_CONT set, exclusive, memory,
  half or -parent; #786 made it default-on) that has waited 2 minutes
  (HEAVYD_OVERFLOW_MIN, 0 off), that pass2 takes, and that every lane
  taking it leaves waiting (all slots busy, counting one per live
  OFF_NO_LANE run on that host file, #824; or the host DOWN) may start
  on host 1's arm64 lane (offload.env); heavyd's log says "overflow from
  SPEC to arm64". A gate whose spec has host 3 too goes to host 3 while
  it has room. Timing keeps priority: an exclusive or half lease running
  or waiting on host 1 (ab-host.sh) blocks it, so no new overflow starts
  while a timing waits. An overflowed lease may carry -max up to 60
  minutes (HEAVYD_OVERFLOW_MAX_MIN, lead 2026-11-23, #825: at host 1's
  45-minute plain cap, #379, no cold gate overflowed, since
  offload-gate's formula gives 49 to 52), so a timing that arrives
  behind one waits at most 60 minutes (was 45); a lease over 60 stays
  on pass2 and its --status why ends "no overflow: timing lane arm64
  refuses -max N ..."; offload-gate.sh runs a gate heavyd placed there
  (OFFGATE_IN_LEASE), and host 1's disk caps are unchanged. A moved run finds its caller's files: offload.sh --put
  records each file in a puts ledger (~/xo-lead/locks/puts/PGID-START, the
  caller's process group and its leader's start time, so a reused group
  id starts a new ledger, task #1900; kept a day), and a run heavyd started on
  another host than OFFLOAD_ENV first puts every recorded file of that
  caller to the new host (the last put to each host path), each git bundle after a
  top-up bundle of the prerequisite commits that host lacks (fetched
  into /work/priv as xo, `offload.sh --fetch-bundle`); log lines say
  "moved run: put ...". A caller keeps each file it put until its run
  ends: a file gone by then stops the moved run with exit 4 naming it
  (task #1209; it was skipped, and the run failed later with "the bundle
  did not fetch", as offload-gate.sh's did in task #798); a put no run
  needs takes OFF_NO_LEDGER=1. A job that needs other host 2 state (a commit it
  checked with --has-commit and sent no bundle for, files a job made
  there) sets OFF_PIN=1. Over the cap, resubmit by hand with
  OFFLOAD_ENV=offload.env OFF_LANE=arm64 (decision #329).
  HEAVYD_OVERFLOW_FROM and _TO set the lanes (_WHEN_DOWN is gone, #823). Last verified: 2026-11-23
  `OFF_CARRY=LOCAL:REMOTE[,LOCAL:REMOTE...]` makes a job movable and puts
  each file to the host the lease lands on, inside the lease (a bundle
  built thin against a base every pass host holds; exit 4 when a put
  fails). mainsmall.sh's small check uses it when every pass host answers
  `--has-commit` for its rev or one base; else it stays on its host
  (MAINSMALL_MOVE=0 keeps it there). offload-tier.sh does not move: its
  steps share /work/tierN state on one host. A gate that
  takes the whole lane (llvm, arm64, corpora-all, cmd, devllvm, or
  OFFGATE_MEM=1) prints which steps made it so.
- Quick runs (2026-11-15): `HEAVY_CLASS=quick ~/xo-lead/agents/heavy.sh
  NAME CMD...` for a run of seconds (one package's `xo test`, a vet, a
  short repro): it starts at once, past the slot queue, the gate cap,
  stagger and load rule and a draining measurement; only a timed run's
  open window, memory under 15% free (HEAVY_QUICK_MIN_FREE) or 6 quick
  runs at once (HEAVY_QUICK_MAX) hold it. It is stopped past 60 s
  (HEAVY_QUICK_SEC) or 4 GB (HEAVY_QUICK_MAX_GB), so anything longer is a
  gate. Without heavyd the fallback runs it as a gate.
- Lease first (decision 0732 step 2, task #600; the default since
  2026-11-21 and the only path since 2026-11-22, when the old pick was
  deleted: the shortest queue lane pick of #258, host 4 first for memory
  gates, a short gate started on host 4, and `OFFGATE_LEASE_FIRST`,
  `OFFGATE_PICK`, `OFFGATE_HOST4`; with no heavyd lane the gate runs on
  host 2): a gate with no host
  named takes one heavyd lease on every host it may use
  (`env:offload-arm64b.env|env:offload-arm64c.env` for a plain gate;
  hosts 4, 2 and 3 for a memory gate, host 3 left out only while
  `~/xo-lead/host3-memory-no` exists, and its header then says so in a
  `GATE-NOTE=` line (task #2143, 2026-12-13: the old opt-in file
  host3-memory-ok vanished and a memory gate went to host 2's 24 GB
  silently); host 1
  only with OFFGATE_NO_HOST1=0; reserved hosts out). A memory gate named
  to host 3 by `OFFLOAD_ENV=offload-arm64c.env` alone with no `llvm` or
  `devllvm` step leases hosts 3 and 2 (task #2169, 2026-12-14: #2094's
  arm64 gate waited on host 3 for its llvm gate's whole lane while host 2
  ran short jobs); `OFF_PIN=1` or `OFF_LANE` keeps it on host 3. heavyd's queue
  and fit place it. The bundle, race runtime and disk check then run
  inside the lease on the granted host, so the pick, host 4 first and the
  reroutes are not used; a host short of disk ends the gate rc 6. The
  lease minutes are fixed first: the formula, or 1.3 times the p90 of
  runs on those hosts when more, warm when every host already holds the
  tree's xo (`offload.sh --has-xo`, one ssh each), else plus the xo build
  (OFFGATE_XOBUILD_MIN, 20).
  `OFFGATE_PLAN=spec` prints the spec. Last verified: 2026-11-21.
- heavyd starts a short Mac gate-class job regardless of the load
  (#263, cost:mac-load-wait, 2026-11-17: 2,207 gate jobs in 24 h with a
  median run of 4 s waited 12.3 h in total, mostly on the load ceiling): a
  job whose name stem (the name less its run counters and hashes) ran 3
  times or more with a p90 under 60 s skips the load wait; the memory
  floor, gate cap, quiet windows and stagger still hold it. The history is
  ~/xo-lead/heavyd-runs.json (heavyd history.go). Takes effect once the
  lead restarts heavyd.
- A heavyd restart keeps running and waiting work if the daemon is back
  within about 60 s (lead and xw-1, 2026-11-21; restarted 11:45 at
  b4d7490a4, all 5 running leases re-adopted with their start times). A
  client whose connection drops redials every 2 s for up to 60 s
  (heavyd client.go `reconnect`). A running lease comes back as
  `lease-adopt` with its lane, slot and start time (lanes.go, the lease
  client's reconnect, and `handleLease`), and heavy.sh runs as `adopt`.
  A waiting lease or run comes back with its ticket and keeps its place
  (TestWaitingLeaseSurvivesRestart). For 15 s after start heavyd grants
  no lane lease, so the re-adopts take their slots first (`AdoptGrace`,
  TestAdoptGraceAfterRestart). Past 60 s a running job goes on
  unmanaged (heavyd no longer counts its slot), and a waiting lease
  exits with "the daemon went away and did not come back"
  (LeaseExitNoDaemon) and must be started again. So restart inside the
  minute with `~/xo-lead/agents/heavyd-restart.sh` (the lead; bootout,
  then bootstrap, retried once after 5 s: on 2026-11-21 the first
  bootstrap after a bootout ended rc 5, Input/output error, and a retry
  5 s later worked), never a stop left in place. Last verified: 2026-11-21.
- Main's xo is prebuilt on the pass hosts (#264, cost:xo-cold-build,
  2026-11-17: gates cold-built xo, about 150 s p50): when main moves, xw
  runs scripts/lead/xo-prewarm.sh, which builds main's xo key on each of
  hosts 2 and 3 that lacks it (a gate of gate.sh's `xo` step only, outside
  the lanes, nice 19), so a gate whose change leaves the key equal to
  main's starts its tests at once. Its lease is 40 minutes (the `xo`
  step's cold budget is 38; 2026-11-23) and a host that does not answer
  `--has-xo` is skipped, not gated.
- Gates on an offload host (owner, 2026-11-07): `OFFGATE_AGENT=NAME ~/xo-lead/agents/offload-gate.sh WORKTREE
  [STEP...]` runs `scripts/gate.sh` on the pass/fail host for a committed worktree, with no hand made bundle or
  host script: it bundles HEAD and origin/main (only the commits the host lacks, so no detached HEAD or
  missing prerequisite), takes a lease sized from the steps (OFF_MAX_MIN overrides it; one below the steps' formula is
  refused, exit 2, since a cut lease reports no step: unset it or split the steps; OFFGATE_SHORT_LEASE_OK=1
  for a run meant to be cut, #167), sets
  origin/main on the host, streams gate.sh's lines and each failed step's log, keeps the output in
  `~/xo-lead/notes/NAME/gate-*.log` on a failure, and ends with the PUSHQ_RAN value to give pushq.sh
  --gated; its exit status is the gate's. A step that needs the Mac (darwin output) still runs there.
  pushq --gated refuses a change whose last gate ended other than 0, except a cancelled one (rc 130)
  after a passing gate of the same change: that pass stands, so stopping a redundant queued gate
  needs no rerun (task #2154).
  Last verified: 2026-11-07.
  A failed step's whole log (the stream shows its last 60 lines) is copied back to
  `~/xo-lead/agents/offgate-NAME-STEP.log.gz` (NAME is the worktree and short HEAD), and the run's last lines
  name it; the host keeps its copy in /work/offgate-keep for 3 days (lead, 2026-11-11: a host-only corpus
  failure scrolled out of the tail and the checkout's logs were deleted). The NOT PASSED line, the gate log
  and `offload-gate.sh --wait`'s result name it too ("failed step log(s): PATH"), or name the host path
  (`HOST:/work/offgate-keep/...`) when the copy back failed (task #327, 2026-11-18: Lang 2 looked for a
  TestRaceOrphanScope log on host 2; offload_gate_test.sh). Last verified: 2026-11-18.
  While the gate runs, the host streams each failing Go test's block from
  the step logs as `offload-gate: FAIL-BLOCK STEP: LINE` (task #1961, ds-1's
  #1956, 2026-12-10: an rc 124 gate kept only a beat's `last: --- FAIL:
  TestDevGoldensArm64/native_mem (0.00s)` line, and the cause was lost):
  the FAIL line with the log indented under it (go test without -v), or
  from the test's `=== RUN` with its parent's setup lines (-v), at most 10
  blocks a step and 60 lines a block (OG_FAILBLOCK_MAX, OG_FAILBLOCK_LINES).
  The blocks stay in the gate log and in offload-gate-result (up to 120
  lines) when the lease ends before the step's log comes back, and xw's
  verdict excerpt keeps them (they carry FAIL). Last verified: 2026-12-10.
  Since 2026-11-10 (lead, owner's test-speed plan item 5) the host's gate.sh runs the steps at once, at most 3
  (OFFGATE_CONCURRENT=3 by default; 0 runs them one after another), and the output ends with the host's memory
  peak while the gate ran ("offload-gate: host memory peak N MB in use of T MB"). Each step is slower beside
  the others (arm64 1039 to about 1700 s) but the host is held 25 to 43% less:
  | host 2 (18 CPUs, 24 GB), arm64 llvm cmd | wall s | step s | host memory peak |
  |---|---|---|---|
  | serial (OFFGATE_CONCURRENT=0)            | 4097   | 3486   | not sampled      |
  | OFFGATE_CONCURRENT=3, run 1              | 2343   | 2287   | not sampled      |
  | OFFGATE_CONCURRENT=3, run 2              | 3066   | 2911   | 18.0 of 24.0 GB (75%) |
  Every run failed only cmd TestGoCompiledMethodRouting (a main regression then). Use 2 if a gate's peak
  passes 80% of the host's memory.
- SDK stress (owner, 2026-11-08): `scripts/lead/sdk-stress.sh XO_DIR [big|limits|downstream...]` on host 2
  (see scripts/lead/README.md for the offload.sh line) builds the largest generated modules of the public
  xo-lang aws, azure and gcp repos with a given xo, under a wall and memory budget per module, and runs the
  SDK tests that pin xo's output against Go's (JSON key order, Float32 text, wire formats). It is in the
  lead's full tier; an agent can run it on its own xo build to see whether a change breaks a downstream
  repo before pushing (decision 0543's sorted keys and the Float32 JSON change each failed an SDK pin hours
  after their push; 0554's stack lists faulted the compiler on azblob). Each repo is tested at its main
  (printed); `SDK_REV="REPO=HASH ..."` pins one for a bisect. Last verified: 2026-11-08.
- Heavy runs: `~/xo-lead/agents/heavy.sh NAME CMD...`. Slot order:
  pushq's runs, then gates, then `HEAVY_CLASS=bulk` runs (measurements,
  profiles, suites). While `~/xo-lead/merge-first` exists, gates are the
  bare minimum and other checks go to `~/xo-lead/notes/deferred.md`
  with their commands (CLAUDE.md "merges before testing").
- Bulk runs need the Mac (owner, 2026-10-30): `HEAVY_CLASS=bulk` is
  refused (exit 64) unless `HEAVY_DARWIN=1` says the run needs darwin
  (darwin tests, a darwin measurement or footprint, a release step); a
  long run that does not goes to an offload host: `offload.sh SCRIPT`
  (linux/arm64), `OFFLOAD_ENV=offload-amd64.env offload.sh` (linux/amd64),
  `ab-host.sh` for `--ab` (offload.md). A slot run older than 30 minutes no
  longer holds every other run for a waiting measurement.
  A refusal (this one, exit 64, or a script's `# heavy: max_gb=N` over
  the slot limit, exit 2) is the last line of NAME-cmd.log, "heavy.sh: not
  queued (exit N): ...", and the job.end event's `reason=` (task #1493).
  Last verified: 2026-12-05.
  The linux/arm64 host runs 2 jobs at once (owner, 2026-10-30): a job
  that measures time or memory sets `OFF_EXCLUSIVE=1` so it runs alone
  (ab-host.sh does), every job stops after `OFF_MAX_MIN` (default 180),
  and each agent keeps at most 2 jobs queued there (chain the rest).
  On the linux/amd64 host (6 slots) only a timing takes every slot, and
  says so with `OFF_TIMING=1` beside `OFF_EXCLUSIVE=1` (ab-host.sh, the
  stdproven perf and serverperf kinds); any other `OFF_EXCLUSIVE=1` job
  there becomes a 2-slot memory lease (`-mem=2`; `OFF_AMD64_MEM_SLOTS=N`
  or the job's own `OFF_MEM_SLOTS` another count) and offload.sh prints
  one line saying so (#370, lead 2026-11-18: every amd64 job asked for
  the whole host and runs waited 3 to 4.5 h). A script that times on the
  amd64 host and is not ab-host.sh sets `OFF_TIMING=1`.
  A low priority job that names its predicted peak with
  `OFF_MEM_FREE_MB=MB` starts on the host only once that much memory is
  free (the smaller of MemAvailable and the container's cgroup room),
  checking every 15 s for up to `OFF_MEM_FREE_WAIT_MIN` (10) minutes,
  then starts anyway, saying so in its output; the wait comes before the
  job's OFF_MAX_MIN clock (task #920, 2026-11-24: host 2's 22 GB
  container OOM-killed the golden trace and xo-prewarm beside mainsmall).
  golden-trace.sh asks for 6000 MB, xo-prewarm.sh for 10000 MB
  (`PREWARM_MEM_MB`) and fuzzrot.sh for 8000 MB (`FUZZROT_MEM_MB`, a
  first figure until its runs' peaks are read; task #2133).
  Every ssh host job's resident memory (its session's processes) is
  sampled every 15 s; at the end the wrapper prints
  `OFFLOAD-MEMPEAK PEAK SHARE` (MiB; SHARE is LEASE_PEAK_MB, the lease's
  slots' part of the smaller of MemTotal and the container's cgroup
  `memory.max`, unrounded: a plain lease on host 2 gets 7810, where the
  whole GB LEASE_MEM_GB that sizes builds gives 7; #2146), and a
  peak past its share records an xw `offload.overmem` event naming the
  lease (heavyd passes `HEAVY_LEASE`), which raises an `overmem` alert to
  the lead and the lease's agent (task #2133, 2026-12-13: a plain lease
  ran 56 xo builds, 29.7 GB of host 3's 31 GiB container, and the OOM
  killer ended other leases' builds). xotool words a build ended by
  SIGKILL as "signal: killed (likely memory ...)", and fuzzrot.sh turns
  one into a SCHED-TRAP line for the lead.
  Hosts 3 and 4 are containers in the Mac's one Docker VM: a job that
  must not share that VM sets `OFF_PARENT=1` (heavyd `lease -parent`,
  #632, 2026-11-21): it waits while the other container host holds a
  lease, and no new lease starts there while it runs (tier.sh sets it
  for llvm on host 3 or 4). Host 2 and other lanes ignore it.
  `offload.sh --status` shows the host lanes and their jobs without
  queueing anything (#172; `OFFLOAD_ENV=FILE` for one host).
  An exclusive job on host 1 (lane arm64's host file) over 30 minutes
  is refused, exit 2 (#170): split it into leases of `OFF_MAX_MIN=30` or
  less so queued --ab runs interleave (ab-host.sh's own run, inside its
  lease, passes; `OFF_LONG_EXCLUSIVE_OK=1` for an approved long run).
  Short runs go first after an exclusive (task #1199, decision #610):
  when an exclusive lease ends on a host lane, waiting leases with
  `OFF_MAX_MIN` (heavyd `-max`) of 15 or less start before the next
  exclusive one, at most 3 in a row, then the exclusive starts once the
  lane is empty; longer plain leases wait behind it as before. The
  exclusive's wait line says so (`... start first, N started (#1199)`).
  heavyd's `HEAVYD_SHORT_FIRST_MAX_MIN` (15; 0 turns the rule off) and
  `HEAVYD_SHORT_FIRST_RUN` (3) set the bounds. So a 10 minute job
  queued behind two --ab runs waits for one, not both.
  A change's arm64 tests gate on arm64 (the Mac or that host); the
  linux/amd64 host skips them and is an addition, not a substitute
  (lead, 2026-10-30; gotchas/amd64-gate-skips-arm64-tests.md).
- One Go test on another OS: `scripts/go-test-host.sh PKG RUNREGEX
  [FLAGS...]` runs `go test -count=1 -v -run RUNREGEX PKG` with the
  built xo as XO_CLI, through an offload host's script mode:
  `~/xo-lead/agents/amd64-run.sh REV NAME script scripts/go-test-host.sh
  ./cmd/xo '^TestName$'` (linux/amd64), with
  `OFFLOAD_ENV=offload-win.env` on Windows itself (Git Bash), and with
  `OFFLOAD_ENV=offload-arm64b.env` on host 2, linux/arm64 (an env file
  with no OFF_KIND is a plain Linux host; task #977, 2026-11-26: it
  stopped with "OFF_KIND: unbound variable" before). REV must be
  committed (lead, 2026-11-08: a windows-only branch of a cmd/xo test).
- Pushes: `~/xo-lead/agents/pushq.sh WORKTREE [--base SHA] [-- GATE...]`.
  A push touching `std/*.xo` also runs cmd/xo's TestStdChecks with the
  worktree's bin/xo (about 2 s; owner, 2026-10-30, after an XO0804 in
  std/native/http.xo reached main), so build bin/xo before pushing a std
  change; without it pushq notes the check did not run.
  Every `scripts/lead/*_test.sh` has a caller (task #588, 2026-11-21: 56
  had none, and pushq_prelane_test.sh had failed since #579 unnoticed):
  a Go test in internal/repotest, or a line in
  `scripts/lead/shelltests.txt` (NAME, then its inputs), which
  TestLeadShell runs 4 at a time as subtest TestLeadShell/NAME. A new
  test with neither fails TestLeadShellListed, which prints the line to
  add; a changed input list fails it the same way. pushq's fast checks
  skip a subtest when the push changes none of its inputs.
  TestLeadShell runs on the Mac only (the scripts use BSD date and sed,
  plutil, expect: 10 of 55 failed on linux/arm64 host 3, 2026-11-21), so
  pushq's fast checks run it and the linux tiers skip it. A test that
  needs a real host is a `NAME manual REASON` line (offload_test.sh):
  skipped, run it by hand through heavy.sh after its script changes.
  Each subtest runs in its own process group, stopped whole after 10
  minutes.
  Since 2026-11-06 scripts/gate.sh runs internal/repotest first (pushq's
  fast repo checks, about 20 s) and a passing gate records the
  codegen/wasm/selfbuild checks it ran, so pushq takes PUSHQ_RAN from it
  when you leave it unset and the change is unchanged (rebases are fine).
  Since 2026-12-06 (#1629) a PUSHQ_RAN you set is checked against that
  record too: each word the change requires must be a step the passing
  gate of this patch id ran (gate.sh on the Mac and offload-gate.sh both
  write `pushq-ran`, and a second gate of the change adds its steps); a
  check run outside a gate goes in `PUSHQ_RAN_HAND="WORD: JOB OR LOG"`,
  which the push log keeps. offload-gate.sh refuses OFFGATE_EXTRA when
  no step beyond --needs is named (steps are positional).
  The record's key (gatelib gate_patch_id, #1635) leaves out the change's
  CHANGELOG.md and std/changes/*.md hunks, so a rebase onto a main whose
  new commits touch only those files keeps the gate.
  Since 2026-12-16 (#2306) a worktree with no record of its own for the
  change takes a passing record of the same patch id from another
  worktree of the repository (a takeover in a new worktree), and the push
  log names that worktree; the record is void if that worktree's last
  gate of the change ended other than 0 (130, cancelled, excepted).
  Squash only onto your branch's own merge-base:
  `git reset --soft "$(git merge-base HEAD origin/main)"`, commit, then let
  pushq rebase. Squashing with `git reset --soft origin/main` after main
  moved folds main's newer commits into yours as reverts, and pushq
  refuses it ("the push undoes main's last change to ..."; 4 refusals
  from 16:00 to 19:00 on 2026-11-06, lead bottleneck review). Since
  2026-11-18 (#360) pushq also reads the worktree's reflog before its
  rebase (scripts/lead/straycheck.sh): after such a squash, any path the
  push changes that the branch never touched before the squash refuses
  it ("a squash onto a moved origin/main"), even a file main changed
  twice, which the whole-file check misses. `git log -g` names the old
  merge base to squash onto instead.
  When the rebase brings commits into a compiler/ directory the push
  also changes, pushq type-checks those directories of the rebased tree
  (`go run ./scripts/xocheck DIRS`, about 2 s; lead, 2026-10-31: a field
  removal rebased over a new use of it broke main's build).
  After the rebase pushq repairs a decision linked twice in
  decisions/README.md when one line is Proposed and the other Accepted,
  Rejected or Superseded: the decided line stays (amended into HEAD,
  `adr-dedup.py`; lead, 2026-11-05, after six pushes stopped on it); any
  other duplicate stops the push with the numbers.
  After the rebase, before the first check that runs the worktree's
  bin/xo (stdgen, the prelude interfaces, TestStdChecks, TestVetCostStd,
  new goldens on wasm and arm64), pushq checks that bin/xo was built from
  the rebased tree (scripts/xoclicheck) and rebuilds it with
  `go run ./scripts/xobuild` under heavy.sh when not
  (`PUSHQ_STALE_XO=refuse` stops the push instead, `off` runs the old xo
  with a note; 2026-11-10, pushq-arm64.6319.log: an older xo ran main's
  newer std and failed with XO1201). When the worktree already sits on
  origin/main and one of those checks applies, the check and any
  rebuild (41 to 75 s) run before pushq takes the merge lane, and the
  lane only re-checks (0.3 s), so the rebuild no longer holds the lane
  (lead, 2026-11-11); the log line says `(before the lane)`.
  Checks before the lane (task #232, on by default since 2026-11-17;
  `PUSHQ_PRE_REBASE=0` turns it off): pushq first runs itself once
  with `PUSHQ_PHASE=pre`, with no push lock and no lane, which rebases
  the worktree onto origin/main (Markdown add/add conflicts resolved
  as in the lane) and runs every check: the content rules, stdcorpus
  -check, the fast repo checks (internal/repotest and the two listed
  tests; repotest's 8 slow tests, pushq.sh's `pq_fast_slow`, are skipped
  unless the push changes their inputs, task #539, 2026-11-20: 98 s at
  Mac load 30 to 42 instead of 814 s; the 2 hour main tier runs them;
  gate.sh's `repo` step skips the same tests by the same table and
  function, read from the worktree's pushq.sh, task #1540, 2026-12-05:
  the repo step was the top gate cost in #1538, 72 s mean over 120
  gates, serial before every concurrent job; a gate with no change
  against its base, or `XO_GATE_REPO_ALL=1`, runs them all;
  a changed internal/repotest file runs only the tests it defines, or
  the test its `//pushq:owner TestX` line names, and the whole package
  only for a shared helper file listed in internal/repotest/shared.txt,
  testdata/ or a deleted file, task #589, 2026-11-21; TestRepotestShared
  keeps shared.txt exact: a file whose declarations another file uses),
  the prelude interface check, TestStdChecks,
  TestVetCostStd and the new goldens. A failed check ends the push
  there, before the wait (log lines say `(before the lane)`). The lane
  run then rebases and pushes, and reruns a check only when this push and
  the commits main gained since the pre pass overlap (two-level
  directories, documentation never counting, as pushq's overlap), or
  both touch that check's inputs: stdgen on `std/*.xo`,
  `scripts/stdgen/` or `compiler/gen/`; TestStdChecks on `std/` or
  `cmd/xo/`; the corpus check on a corpus both change (or a generator);
  the fast checks only on an overlap or a change to internal/repotest,
  xotool or selfhost (#254, lead 2026-11-17: main gains 30 to 60 files
  during a wait, so "main touched its inputs" always held and holds
  stayed 3 to 5.7 min; main's commits were checked when they landed and
  the 2-hourly tier catches a clash). The log names what it did not
  rerun. A HEAD changed after the pre pass runs every check in the lane. The gate's base goes to both runs as
  `--base`, so the overlap still counts from the gate's commit; a
  conflict in the pre pass that resolve-addadd cannot settle stops the
  push there (exit 2), before the wait. Before: a median lane
  hold of 188 s (about 19 pushes an hour) and a median wait of 33 min
  (p90 49, max 57; xw jobs, 41 pushes, 3 hours to 08:45 2026-11-17).
  Tested by scripts/lead/pushq_prelane_test.sh (a bare origin and a
  stub heavyd whose lease lands commits on main during the wait;
  checks recorded, not run, through `PUSHQ_TEST_CHECKS`).
  Last verified: 2026-11-17.
  Pushes wait in heavyd's `merge` lane (decision 0451, 2026-10-31), so
  `~/xo-lead/agents/heavy.sh --status` shows the push queue; with no
  daemon pushq queues on its own lock as before.
  A gated push that changes compiler/ssa, compiler/arm64 or compiler/llvm
  sources must name `codegen` in `PUSHQ_RAN`, and one that changes
  std/native/llrt or std/native/rt*.xo must name `wasm` (e.g.
  `PUSHQ_RAN="codegen wasm"`), after its gate ran `xo dev codegen
  --backend=arm64,llvm,amd64 test/codegen` and a targeted wasm run,
  `XO_WASM_GOLDENS='<the goldens the change touches>,conc_*,atomic_ops,map_*'
  go test ./internal/selfhost -run '^TestSelfhostWasm$'` (a few minutes;
  the unfiltered suite took over an hour on the arm64 host on 2026-11-05
  and runs in the main check and the tier instead) (lead, 2026-11-05 bottleneck review: main went red twice
  that night on exactly these two skipped checks); pushq refuses otherwise.
  scripts/gate.sh runs both by the same paths after its named steps and
  prints the line `pushq: PUSHQ_RAN="..."` to push with (XO_GATE_PUSHQ=0
  skips them; lead, 2026-11-06 bottleneck review: two pushes were refused
  in three hours for a wasm run their gates never did).
  Before gating, `pushq.sh WORKTREE --needs` prints the checks a gated
  push of that worktree will ask for (from the merge base; nothing is
  queued), so the gate runs them from the start (lead, 2026-11-07
  bottleneck review: 6 refusals in 3 hours for an unnamed selfbuild,
  codegen or wasm, one costing 37 minutes).
  The path-to-check table (#140, 2026-11-16): `scripts/gatelib/gate-needs.txt`
  holds one row per "a change to X needs check Y" rule (STEP, light or
  full set, a path regex, optionally a regex an added line must match,
  and the incident it comes from), and `--needs`, gate.sh and pushq read
  it through gatelib.sh: clihelp (compiler/xo), goldenasm
  (compiler/arm64), tsanmaps and codegen (compiler/ssa borrow and rc),
  codegen (llrt crypto), testheavy (heavy.sh, quiet.sh, hangcheck.sh),
  stdobj (std/native), wasmlist (compiler/wasm,
  netwasi, selfhost wasm tests), vetcost (bench/perf programs), stdcov (a
  std file gaining a pub declaration; it fails only on the change's own
  uncovered declarations, main's are a note), xounit (compiler cache and store
  formats), wasm (a new fn in std/native/rt.xo, or compiler/wasm/asm.xo,
  #826), harness (full set only:
  internal/xotool, clangcache, testtmp, lifeline, gate.sh), tracebacks
  (llrt crashbundle.xo or fault.xo, or a stderr or traceback line added in
  the other llrt writers: the whole-stderr tests, #1066), inputs
  (TestCodegenInputsClassified: a module field set in compiler/xo, or an
  XO_* or file system read in a compiler module, #1115). Each is a
  gate.sh proving check (`prove_STEP`): name it as a gate step, or let
  the paths require it. A new rule is a new row and its two cases in
  scripts/lead/gatesteps_test.sh. pushq also checks what a change says:
  it refuses an edit of a released CHANGELOG section
  (PUSHQ_ALLOW_CHANGELOG=1 for a release's own fix), a std change log
  Breaking entry without a CHANGELOG Breaking line; a gated code push whose
  commit message cites a decision still Proposed on main waits for it
  (task #797, 2026-11-23): pushq exits 7, "awaiting acceptance", and
  scripts/lead/pushq-adrwait.sh records the push (worktree, HEAD, the
  decisions, its PUSHQ_* and XW_* settings) under
  `~/xo-lead/pushq-adrwait/`. After every push that lands, pushq runs
  `pushq-adrwait.sh release`: once every cited decision is Accepted on
  origin/main the push runs again as `pushq.sh WORKTREE --gated` with its
  saved settings (the overlap rule decides whether the gate still counts,
  and its push.end reaches the author as usual); a decision Rejected,
  Withdrawn, Superseded or Deferred, a worktree gone, or a HEAD moved
  since the park drops it with a push.end rc 5 naming why. Commit nothing
  in a parked worktree. `PUSHQ_ADR_OK='<the reason>'` pushes now;
  `PUSHQ_ADR_PARK=0` refuses (exit 4) as before. Tested by
  scripts/lead/pushq_adrwait_test.sh (about 2 s). A std module whose
  code changes (`xo api-diff std/M origin/main HEAD` exits 1 or 2) needs
  an added std/changes/M.md line, and a removal, lost `pub` or changed
  signature a CHANGELOG.md line too, or pushq refuses (exit 4; ADR 0765
  step 4b, task #830, gatelib.sh gate_std_unlogged); an internal change
  with no user visible effect pushes with `PUSHQ_STDLOG_OK='<the
  reason>'`. Last verified: 2026-11-23. A commit message that cites a
  hash of a commit that is an ancestor of neither origin/main nor the pushed
  commit (a scratch, private or unlanded commit) is refused (exit 4; task
  #1676, pq_cite_check, tested by scripts/lead/pushq_cite_test.sh): describe
  that commit in words; a word naming no commit here passes;
  `PUSHQ_ALLOW_CITE=1` is the lead's. Last verified: 2026-12-07. A
  closing keyword (fix, close, resolve and their -s and -d forms) before
  a bare `#N` is refused (exit 4; on the public repository it closes
  GitHub issue N, not xw task N), and a message naming `xo-lang/xo#N`
  without a `Fixes xo-lang/xo#N` line gets a warning: a fix of a GitHub
  issue ends its message with that line (xw decision #837,
  pq_issue_check, tested by scripts/lead/pushq_issue_test.sh). Last
  verified: 2026-12-10. The hourly xw schedule job ghissues
  (scripts/lead/ghissues.sh, task #1953) alerts the lead every hour for
  an open GitHub issue no xw task's title names (`xo-lang/xo#N`), and for
  one labeled fixed-on-main whose tasks are done 13 h or more but still
  open: name the issue in the task title. A new
  commit whose author or committer is not the public identity (`NAME
  <ADDRESS>`: `PUSHQ_IDENTITY`, else the first line of
  `~/xo-lead/pushq-identity.txt`, the lead's file outside the repository,
  since pushq-env.sh scrubs agents' env; neither, the guard says so and
  checks nothing) is refused (exit 4;
  task #1857, pq_id_check, tested by scripts/lead/pushq_identity_test.sh;
  publish.sh refuses any other identity): `git commit --amend
  --reset-author --no-edit`; never set an agent's own name as author.
  `PUSHQ_ALLOW_IDENTITY=1` is the lead's. Last verified: 2026-12-09. A push
  adding a top-level file or directory that scripts/lead/root-entries.txt
  does not list is refused (exit 4; task #1760, pq_root_check, tested by
  scripts/lead/pushq_root_test.sh): scratch files go outside the
  repository, test data beside its test; a real new root entry is listed
  in the same change; `PUSHQ_ALLOW_ROOT=1` is the lead's. Last verified:
  2026-12-08. And for a change to a corpus, a corpus generator, or a
  std module with a corpus, or a rebase that brings one in, it runs
  `go run ./scripts/stdcorpus -check MODS` on the Mac before pushing
  (PUSHQ_CORPUS=0 skips it). It and gate.sh's `corpuscheck` step run the
  check through gatelib.sh gate_corpus_run, which queues it in heavy.sh's
  bulk class with HEAVY_DARWIN=1 (HEAVY_NESTED=queue inside a gate job): it
  is darwin only and takes about 10 minutes, so it never holds a gate slot
  (lead, 2026-11-16). Last verified: 2026-11-16.
  A gated push that changes what compiler/xo builds from (compiler/ but
  compiler/macho, compiler/wasm and `_test.xo` files; std/native;
  std/llrt) must also name `selfbuild`: one cold build of compiler/xo
  with the new xo, `XO_MAX_MEM=8G XO_BACKEND_CACHE=off XO_BIN_CACHE=off
  xo build --phase-times -o OUT ./compiler/xo`, which gate.sh runs and
  reports with its wall and the peak heap of its phases (owner,
  2026-11-06: b29c306c8's inliner runaway passed 22 GB building xo and
  reached main; builders found it, not a gate). Then the self built xo
  runs `scripts/targets-smoke.sh` (task #911, about 12 s on the Mac):
  a hello world for `--targets=all`, freebsd/amd64 and arm64,
  wasip2/wasm and the LLVM backend (host, and linux/riscv64 when
  XO_LINUXSYSROOT names a riscv64 sysroot),
  failing on any build that does not exit 0 (f7a5525c8e's vec_loops
  passed selfbuild and codegen, yet its xo crashed in compiler/wasm on
  every wasm build; logs in `targets-smoke.txt`). The same pushes name
  `seedbuild`: compiler/xo built by the offload host's seed (XO_SEED,
  exported by offload-gate-remote.sh) under XO_INLINE_STRICT=1 with
  caches of its own, the hourly fixed point's s1, so a change the
  current seed cannot build fails its own gate (lead, 2026-11-08:
  a98d1d71c passed a gate whose xo came from a cached ancestor build and
  failed s1 on the hosts); gate.sh prints its time and the seed's
  version. It runs only on an offload host: `offload-gate.sh WORKTREE
  seedbuild`. Since 2026-11-15 (#57) it first runs the seed's check
  that internal/xotool CheckXo runs before every build of xo from a
  seed, `XO_STD=WT/std SEED check WT/compiler/xo` (gatelib
  gate_seed_check, log seedcheck.txt): it reads all of std/native, the
  build only compiler/xo's closure (638f2f645's `uses sync` in
  std/native passed seedbuild and broke main's build from the 0.51.1
  seed). Last verified: 2026-11-15.
- Status and work queue: xw (ADR 0658; server org.xolang.xw on
  127.0.0.1:7480, private repo xo-lang/workstream). Run as yourself:
  `XW_AS=NAME ~/xo-lead/xw/bin/xw ...` (your token is XW_TOKEN_NAME in
  ~/xo-lead/xw.env; never print it).
  - `xw queue NAME`: your ordered tasks, each with the goal it serves;
    OFF-CHARTER marks a task outside your charter the lead has not
    allowed: ask the lead before working it.
  - `xw sessions [--transcripts|--json]`: each agent's current Claude
    Code session (peer name, the SendMessage address; session id;
    crosswalk id; busy, idle or gone), then live sessions no agent
    claims yet. A new session is claimed by its first `XW_AS=NAME xw`
    call (it sends CLAUDE_CODE_SESSION_ID). xw writes
    `~/xo-lead/xw/agent-transcripts.txt` (idlewatch2.sh's format) from
    it, so nobody keeps that file by hand (#79, workstream 75aaf53).
    Last verified: 2026-11-15.
  - Lead: `xw restart AGENT [--note TEXT] [--resume PATH]` writes
    `~/xo-lead/notes/lead/brief-AGENT-DATE.md` (b, c, ... when taken)
    from the agent's newest resume note (notes/AGENT/resume*.md,
    notes/NAME-resume*.md, a memory dir's resume-NAME-*.md), its queue,
    open decisions and current session, records the handover and prints
    the line to send ("Read and follow PATH"); the crosswalk steps stay
    the lead's. `xw restarts [AGENT]` shows each handover's old session
    and the one that took over, or "not yet" (#81, workstream d0e61e2).
  - `xw task ack|start|gate|done ID`, `xw task push ID SHA [--partial]`
    (`--partial`: one part of a longer task, recorded with the task kept
    working and no task-pushed alert; #122, 2026-11-16), `xw task
    block ID REASON`, `xw task drop ID [--dup OF] [REASON]` (closed
    without doing it: a duplicate or no longer wanted; 2026-11-15); `xw
    task add NAME TITLE --goal RANK` adds to your own queue (another
    agent's: the lead) and warns when the queue already holds a task with
    a near title. A bug fix is `--bug` (or `xw task kind ID bug`): `xw
    check` flags one pushed or done whose commit changed no test file
    (`_test` files, test scripts, goldens, corpora, test/, testdata/;
    owner, 2026-11-15). A bug that reached a release names it and its
    finder: `xw task shipped ID vX.Y.Z --found user|tier|agent` (or
    `--shipped` and `--found` on `xw task add`; the task's owner or the
    lead), and `xw releases [--json]` counts each release's bugs by finder,
    newest first (task #564; xw history starts 2026-11-15, so releases
    before v0.52.0 have few rows). The version is the first published
    release (`gh release list --repo xo-lang/xo`) holding the commit that
    introduced the bug, not the first tag: seeds such as v0.38.0 and
    v0.54.0 were never published, and xw refuses them (lead, 2026-11-20).
  - `PUSHQ_TASK=ID` on pushq.sh records a pushed push on task ID itself
    (`xw task push ID SHA --auto`: partial when the title names two or
    more std modules; `PUSHQ_PARTIAL=1` makes it `--partial`). Detached,
    it never fails or slows the push (scripts/lead/xwhook.sh
    xw_task_push; #122, 2026-11-16).
  - The tools mark the task (#246, owner 2026-11-17: xw bookkeeping was
    2 to 3 calls a commit): `XW_TASK=ID` on a heavy.sh or offload-gate.sh
    run binds task ID to that worktree (the git dir's xw-task file) and
    marks it started, once; offload-gate.sh then marks gate on every run
    in the worktree, and pushq.sh marks the push for PUSHQ_TASK or the
    bound task. `pushq.sh WT --gated --done ID` (or `--docs --done ID`)
    marks the push and then done; on a bug task, or a perf task (its
    `symptom (perf)` line in `xw task show`, else a title word as xw's
    symptom_of reads it; the tasks xw's no-tool-line alert covers, #1940),
    it needs the diagnosis tool, `--tool NAME` or `PUSHQ_TOOL=NAME`
    ("none, WHY" when none helped), passed to `xw task done` as "tool:
    NAME", and refuses the push (exit 2) without it (#405; tested by
    pushq_done_tool_test.sh). Last verified: 2026-12-10.
    A bug fix proven by a test that already existed and failed before
    the fix (no test file in its commit) adds `--test NAME`
    (`PUSHQ_TEST`), or `xw task done ID "tool: X; test: NAME"`: the note
    "test: NAME" keeps xw's bug-no-test check quiet; "test: none" does
    not (#515, 2026-11-20).
    Detached, none of them fails or slows
    its tool (xwhook.sh xw_task_bind, xw_task_of, xw_task_mark; tested
    by xwhook_test.sh and pushq_prelane_test.sh). Agents call only `xw
    task ack` and `xw task block` (and `done` for a task with no push).
    A block on the owner names its open owner ask (#915, workstream
    96c0c3b): `xw task block ID --ask N REASON`, or `--ask new` to file
    one from the reason; a reason naming the owner without --ask is
    refused. No task-blocked alert while the ask is open; `xw digest`
    lists it first under "Waiting on the owner". Last verified: 2026-11-24.
  - ccguard refuses a status-only command (a `--status` of heavy.sh,
    pushq.sh or offload-gate.sh, `xw status|jobs|sessions`, tail, cat or
    head of a .log, .out, .output or .result file) repeated within 10
    minutes in the same session, and names the `--wait` forms (#246:
    polls were 2.4 to 2.9 a commit). A backgrounded one is a wait and is
    not counted (scripts/lead/ccguard rules.ts checkRepeatStatus; state
    in ~/xo-lead/notes/ccguard-polls/SESSION.json). Last verified:
    2026-11-17.
  - Job ends come as messages (#247, ADR 0702 stage 1): xw sends each
    agent's heavy.sh, gate and push ends to its live session (XW_NOTIFY=1
    in xw.env; a pass-only batch as its lines, a failure summarized by a
    no-tools `claude -p`, delivered by a SendMessage-only one; about 3K
    input tokens a message) and the hook inbox shows them on the next
    prompt. A failed end a later pass of the same job or worktree
    supersedes is dropped. With `~/xo-lead/ccguard-retire-waits` present
    (the lead's switch), ccguard refuses a command that only waits for a
    job (a `--wait` of heavy.sh, pushq.sh or offload-gate.sh, or a sleep);
    a chain that waits and then gates or pushes still runs.
  - ccguard refuses a read (tail, cat, head or grep, alone or piped to
    cut, grep, sed and the like) of a heavy.sh job's
    a job's NAME-cmd.log (agents/ or logs/YYYY-MM/) before the job ended (its last `=== `
    line is not `exit N`): its end comes as an xw message; read its tail
    once then (#1465, 2026-12-05: 70 of 146 job-log reads in 24 h came
    before the job ended; cost:polls 2.47 a commit). Last verified:
    2026-12-05.
  - `xw ack ID` for each decision sent to you (`xw decisions --open
    --agent NAME`), in the tool round you read it.
    The Claude Code hook (scripts/lead/xw-cc-hook.sh, `xw cc-inbox`)
    prints each new decision and assigned task into your session on your
    next prompt or Stop, once per session (owner, 2026-11-15: decision
    #28 went unacked by every agent for 18 minutes); act on those lines.
    `xw search WORDS` finds tasks, decisions, alerts, failed gate tests,
    holds and main's commits, and (#78) the knowledgebase decision and
    gotcha files on origin/main and ~/xo-lead/notes *.md files (3
    levels) holding every word, as FILE:LINE (the line with the most
    words); the files come from an index xw refreshes every 2 minutes,
    about 0.1 s a search. On http://127.0.0.1:7480/search each file
    hit links to `/file?p=...#LN`. `xw check` also raises
    `unacked-idle` (5 min, an idle session's unacked items: wake it
    with a message) and `no-token` (an agent that cannot ack: `xw
    token set NAME`). Last verified: 2026-11-15.
  - `xw priority` (the owner's ranked goals), `xw charter NAME`, `xw
    status [NAME]`, `xw jobs --since 2h` (wait vs run per job; #720,
    2026-11-22: `--tests` adds each gate's step times and its 10 slowest
    tests and subtest groups under its heavy.sh job or heavyd lease, and
    `--test PAT` every test whose name holds PAT with their sums and
    share of the step, e.g. `xw jobs --since 7d --test TestGoldenASan`;
    from notes/gate-times, where gate.sh's header is followed by
    `# job job NAME` under heavy.sh and offload-gate.sh files `# job
    lease NAME`; tested by gate_failfast_test.sh and
    offload_gate_test.sh), `xw
    gates [NAME] --since 24h` (ended offload gates: by rc, step time
    total, p50 and max, slowest tests, failing tests with the newest
    log), `xw pushes [NAME] --since 24h` (#522, 2026-11-20: ended
    pushes by rc, wall time p50 and max, and each pushq step's pushes,
    total, p50 and max: `pre.STEP` before the lane, `queue.wait` for
    it, `lane.STEP` in it; pushq.sh puts them on push.end as
    steps=PHASE.STEP:SECS, tested by pushq_prelane_test.sh), `xw
    builds [NAME] --since 24h` (#525, 2026-11-20: ended heavy.sh jobs
    by kind, costliest first: jobs, run total, p50, max, waited, and the
    top targets; heavy.sh's job.start carries kind= and target= from
    xwhook.sh `xw_job_kind`, inferred from the command line: go-test
    PKG, xo-build DIR, xobuild, script NAME.sh, else the program's name;
    jobs from before it read "unknown"), `xw check` (off-charter tasks, idle agents with queued work,
    DONE without a restart, unacknowledged tasks and decisions).
  - `xw task title ID TEXT` replaces a stale task title (the old one
    stays in the task log).
  - `xw alerts` (lead): the open alerts, one per problem while it lasts:
    `xw check`'s problems, a run that waited over 30 minutes, 6 pushq
    refusals in 3 hours, a worktree refused twice in a row, a BLOCKED
    memory lease, a failed hourly.log result or ctier run. `xw alerts
    --wait` under run_in_background wakes once per new alert (it prints
    the next `--wait --after SEQ` command) and replaces idlewatch and
    bottlewatch; `xw snooze ID [--for 2h]` quiets one (the idle-ok
    file's grace). Last verified: 2026-11-15.
  - `xw digest [--since 8h] [--local] [--json]` (#92), also
    http://127.0.0.1:7480/digest (8h, 12h, 24h, 3d windows): what
    happened in a window for the owner's morning: pushes by agent, tasks
    done and blocked, ADRs whose Status line changed or that were added
    (origin/main's knowledgebase/decisions), seeds cut
    (scripts/seed-chain.txt), std marks that moved, and alerts by kind
    with how each ended (cleared after, resolved by, snoozed, still
    open). Last verified: 2026-11-16.
  - `wrong-class` (#82): a heavy.sh job in the Mac gate class running
    past 10 minutes (the class is for runs under about 2 minutes) is an
    alert naming the job and pid; the agent sees it once a session in
    its hook inbox. pushq.sh's own checks (`pushq-*` jobs) run in the
    gate class by design and are never one (#614). Rerun such work as bulk on an offload host
    (offload.sh, offload-gate.sh for a gate), `HEAVY_CLASS=bulk
    HEAVY_DARWIN=1` on the Mac only for darwin-only work. Last
    verified: 2026-11-16.
  - Hang alerts and quiet logs (#83): a hangcheck.sh GATE or SLOT "log
    quiet" line is dropped when NAME-cmd.log or any file the job's
    process tree writes as stdout or stderr (lsof) changed within 15
    minutes, or when a fresh launchd loop beat covers the job
    (mainwatch's `hourly`, ctier's `ctier-*`); one still quiet names the
    last gate.sh heartbeat and its file, or says none was seen. A long
    job that writes its own log needs nothing more. Last verified:
    2026-11-16.
  - RUNAWAY (#928): a process over 16 GB is reported unless a running
    heavy job's tree (its process group too) holds it and it is within
    that job's max_gb; `heavyd owner PID` answers "NAME CAPGB LIMITMIN
    AGEMIN" (the job's time limit, 0 for none, and minutes since it
    started; #1484). A report names the job and its cap, or says unknown.
    Last verified: 2026-12-05.
  - SPIN (#1484): a process at over half a core past its time (20 min,
    45 for xo test temp binaries, 3 h for .test) is passed while a live
    heavy job's tree holds it and the job is within its time limit (or
    has none): a stress run under heavy.sh spins by design. Past the
    limit the line names the job, its age and its limit. Last verified:
    2026-12-05.
  - Stragglers (#951): when a heavy job's leader exits, heavyd stops what
    is left of its process group, except processes under a prefix of
    ~/xo-lead/runaway-ok.txt (the owner's AI programs, #1071's list) and
    everything of a job run with HEAVY_KEEP_GROUP=1; the job log names
    what was kept and what was stopped. Last verified: 2026-12-02.
  - Orphans (task #2176, 2026-12-14: a heavy.sh run killed outright left
    its go run and a 64-task stdproven binary running under launchd, Mac
    load 71 for 25 minutes): when a running client's connection ends with
    no exit and heavy.sh's PID is gone within 10 s, heavyd stops the job's
    process group and tree (TERM, then KILL); heavyd.log says "client and
    heavy.sh pid N gone with the job running". A live heavy.sh keeps it.
  - `xw std [MODULE] [--since 14d]`: std maturity over time (decision
    0461's axes): each axis's Proven/Solid/Early counts then and now, the
    marks that moved up or DOWN, new modules, the timeline; MODULE gives
    its marks where they changed. It reads the snapshots in
    ~/xo-lead/notes/stdcov: xw takes one itself when main moves, at most
    hourly (scripts/lead/stdcov-snap.sh as of origin/main, heavy.sh quick
    job `xw-stdsnap-SHA-*`), and an axis that falls (Proven to Solid,
    Solid to Early) between the two newest is an `xw alerts` std-fall
    naming the commit. By hand: `HEAVY_CLASS=quick heavy.sh NAME
    scripts/lead/stdcov-snap.sh [REV...]` (about 15 s; `--site
    WEBSITE_DIR` reads the website page's history back to 2026-11-03).
    Every `--since` takes days too (2d, 1d12h). What Proven needs
    (#93): `xw std MODULE` ends with what each axis below Proven lacks
    (stdcov -json's missing lists: Go rows and map.txt gaps; race,
    stress, fuzz or review evidence; a perf row over 1.05 or no Go twin)
    and the open tasks naming it as std/MODULE; /std opens with the
    same for every module below Proven, worst first. A task title
    credits a module named as std/MODULE, in a run of three or more bare
    module names ("brotli cbor grpc") or in a slash list ("amqp/grpc");
    a lone or paired word ("testing Early to Proven") does not count
    (#96). /std lists the modules below Proven no open task names, and
    from 07:00 local a daily `std-uncovered` alert to the lead lists
    them. `xw std --next` (#150) lists the modules that lack only
    testing evidence (race, stress, fuzz) for Proven, fewest pieces
    first, then the cheapest (stress, then race, then fuzz), with the
    tasks naming each: what to run next when a host lane is free. An
    `evidence-stall` alert to the lead names those whose missing list
    has not changed for 6 h while an evidence lane (pass2, pass3, pass4)
    has a free slot, with each module's kinds and wait and the free
    lanes. The `xw digest` text folds long-wait and lease-blocked alerts
    into one line each (#147). Last verified: 2026-11-16.
  - Owner questions (2026-11-15, replacing OWNER-MORNING.md and todo.md's
    OWNER lines): `xw ask TEXT` (anyone) opens one; the lead records the
    owner's word with `xw answer ID --by owner TEXT`; `xw decisions
    --owner [--all]` lists them and the open ones head `xw status` as
    "needs you (owner)". `xw task add NAME TITLE --parked` (or `xw task
    park|unpark ID`) keeps an idea out of the queue's work and the idle
    checks; `--after JOB` raises a task-after alert when that heavy.sh
    job or lease ends. Last verified: 2026-11-15.
  - Decisions through xw (#136, owner 2026-11-16): an agent raises an
    owner or lead question with `xw ask --options "A | B | C" --recommend
    N [--decider owner|lead] TEXT`, never by SendMessage or a note. The
    owner's open ones, with options and the recommendation, are `xw
    decisions --owner` (the morning list); the lead's are `xw decisions
    --lead`, each also an `ask` alert until answered. `xw answer ID N`
    (option N) or `xw answer ID TEXT` (`--by owner` for the owner's word)
    records it and sends the answer to the asker as a decision to ack.
    Last verified: 2026-11-16.
  - xw alerts (#134, #135, 2026-11-16): long-wait (under 90 min) and
    lease-blocked go to `xw digest` only (stored acked by digest; `xw
    alerts --all` shows them); a wait past 90 min still alerts, and
    wait-rising does when a lane's hourly median wait rises three hours
    running to past 15 min. Since #386 (2026-11-18) long-wait, waiting
    and hang raise only for an avoidable wait: another lane that takes
    the run (pass2 to pass4 take each other's) has a free slot; a run
    still queued is not a hang, and one wait raises one alert.
    host-disk-low: an offload host's /work under
    15 GB free after a job's prune (offload.sh reports it in each job's
    output as OFFLOAD-FREE-MB, xwhook.sh's xw_host_disk sends it).
    Step history (decision 0733 "Planning a batch", task #600,
    2026-11-21): offload.sh sends each `NAME: ok|FAIL in S s, host
    memory peak P of T MB` line of a job's output (offload-tier.sh's
    steps) as a step.end event (subject NAME, without the line's `moved` or `linux` prefix, which goes in kind; host, batch, ok, secs,
    peak_mb, total_mb; xwhook.sh xw_steps), the per host history `xw
    plan` places a batch from.
    retry-storm: one lease name (not a .sh default) started and failed
    (its offload.end rc not 0) over 5 times in 30 min; starts that pass or
    have not ended never count (`offload.sh -c` runs share the name "-c",
    task #1244). Last verified: 2026-12-03.
  - Main check reruns (#193, 2026-11-17): when hourly.sh's `go test
    -short` step fails, scripts/lead/short-rerun.sh reruns each failed
    package alone (`-short -count=1`, 30 minute limit, at most
    XO_SHORT_RERUN_MAX=6 packages; a build failure is not rerun). A
    package that passes alone is a `note: -short PKG: passes alone in DUR
    (full run: FIRST)` line in hourly.log and the step passes; one that
    fails alone keeps it red, and the summary, the `hourly-short-HHMM.log`
    copy and the bisect below read the rerun's output (the full run is
    `hourly-short-HHMM-full.log`). Gotcha
    hourly-short-red-under-load.md. Last verified: 2026-11-17.
  - Main check with no host slot (#851, 2026-11-24): when the -short
    step's lease gets no slot (offload-gate.sh rc 77), hourly.sh tries it
    again up to HOURLY_SHORT_TRIES=3 times (a `note:` line each), then
    writes a `NOT RUN (-short: no host slot ...)` line: no PASS or FAIL,
    so xw raises no main-check alert, and hourly-last-good stays. Only
    when no -short has run for HOURLY_NOSLOT_MAX_SEC (3 h, from
    $LEAD/hourly-last-short) is it a FAIL, `short (first: hourly: -short
    not run for N h: no host slot ...)`. Test hourly_noslot_test.sh.
    Last verified: 2026-11-24.
  - Main-failure bisect (#137, owner 2026-11-16): when the hourly main
    check (hourly.sh) or ctier fails a test, it starts `mainbisect.sh
    --from-log LOG GOOD BAD` detached: the first failed top-level test of
    the log is bisected over GOOD..BAD's first-parent line on host 2
    (mainbisect-remote.sh: xo built and that one test run at each point,
    at most MB_MAX points, default 9, in one lease of at most MB_MAX_MIN
    minutes, default 120). ctier's bisect replays the gate's XO_GATE_*
    settings (MB_GATE_ENV, all but the golden pass ones; task #2268,
    gotchas/gate-env-leaks-into-shell-tests.md). A blamed commit is confirmed first (#203):
    the test runs MB_CONFIRM more times (default 3) alone at it and at
    its parent; one that passes every run there, or fails at the parent
    too, goes to the lead as a load flake (`MAINBISECT-FLAKE`, an
    `error=load flake` event), not a first bad commit. One that passes
    every run alone at both then has its whole package run once at each
    (#227; #226's os.Chdir leak was called a load flake): a package run
    that fails at the commit is `MAINBISECT-ORDER`, an `error=passes
    alone: order dependence or load` event naming both package results.
    A failed subtest (TestX/sub) is kept from the log (#587): the host
    first checks it ran at GOOD; a sampled test (every 8th golden) that
    did not run it there is pinned with XO_SELFHOST_TIER=full
    (`MAINBISECT-PINNED`, a `note=not run at GOOD: sample shift...` on
    the event), so a commit that only moved the sample is not blamed;
    not run even pinned is an `error=not run at GOOD` event to the lead.
    A point that does not build prints its build log's last 20 lines
    (`MAINBISECT-NOBUILD-LOG SHA`, lines prefixed `  | `; the whole log
    in WORK/mbNAME.logs/SHA.log on the host) and, like a not-run point,
    is never a bound (#849): one between the last pass and the first
    fail gives `MAINBISECT-SKIPPED-BETWEEN` and a range, not a commit,
    and a GOOD that does not build ends with `MAINBISECT-GOOD-NOBUILD`
    (an `error=` event). A one-commit range
    is confirmed on the host too (no host only with MB_CONFIRM=0). Its
    `bisect.done` event becomes a `bisect`
    alert to the first bad commit's owner (by the push that carried it,
    else its task), or to the lead with a narrowed range. A first bad
    commit is checked against main first (#709: alert #136361 fired
    after #703's fix had landed): when origin/main has moved past BAD, a
    second lease runs the test there (MB_CONFIRM times); passing, it
    bisects BAD..main for the first commit it passes at and the event
    carries `fixed=SHA`, which xw keeps with no alert (the bisect's last
    line says "passes on main again from SHA"); still failing (`MAINBISECT-STILL-FAILS`,
    log NAME.log.fix) the alert goes out as before. MB_FIXCHECK=0 skips
    the check. By hand:
    `mainbisect.sh GOOD BAD ./PKG TestName`; MAINBISECT=0 turns the
    automatic run off; logs in $LEAD/notes/bisect/. Last verified:
    2026-11-22.
  - Agent rules registry (#139): [agent-rules.md](agent-rules.md) lists
    every rule's home, enforcement and test (TestAgentRulesRegistry in
    internal/repotest fails when a listed path goes missing) and the
    schedules. xw raises `rule-gap` when an alert kind repeats 3 times in
    7 days with no enforced rule listing it, and `schedule-missed` when a
    schedule's evidence is older than twice its period. A new rule, check
    or schedule adds its row in the same change. Last verified: 2026-11-16.
  - `xw isdone TERM...` (before assigning; replaces agents/isdone.sh):
    main commits of 21 days, xw tasks in any state, xw decisions,
    knowledgebase decisions, std change logs and spec/std.md that hold
    every term, case-insensitive. Last verified: 2026-11-15.
  - Web view (ADR 0658 stage 4; std/ui since 2026-11-15, #76):
    http://127.0.0.1:7480/ (`/` the board, `/status/` the agent cards
    and alerts, `/tasks/`, `/alerts/`, `/gates/`, `/std/`,
    `/decisions/`, `/debug/`, live: std/ui pages that update in place
    over a websocket, about 10 s after the data changes; `/search`,
    `/task?id=N`, login and the resolve button are server pages on
    std/ui's page layer, ADR 0670: search runs as you type). The board
    (#85, owner 2026-11-16): the active goals, then each agent's queue
    in xw's order, its current task highlighted with its run, held
    worktrees and last gate or push; parked and done in 24 h behind
    toggles; a task's title opens its whole text and history; the row's
    buttons move it within the queue or to another agent (`xw task
    move` and `assign`, logged as web:USER). Users: `read -rs P; printf '%s\n' "$P" |
    xw user set NAME` (Argon2id; ends NAME's sessions), `xw user list`,
    `xw user rm NAME`. Last verified: 2026-11-15.
  - Push holds (#64; lead, 2026-11-15: decision #3 held compiler/xo's
    closure by message only, and a compiler push landed under it): the
    lead runs `xw hold "PATHS" REASON` (a file, `dir/`, a pattern with
    `*`, or `closure`: compiler/ but macho and wasm, std/native,
    std/llrt and scripts/gatelib/xo-closure.txt's std files, as
    gatelib.sh `gate_closure_files` lists them; `_test.xo` files never
    count) and `xw release ID`; `xw holds [--all]` lists them. pushq.sh
    runs `xw hold-check` on the files its push's own commits change and
    refuses a held one (exit 4, one `refused: held by xw hold #ID` line),
    which `xw alerts` raises as push-held for the lead. Only the lead
    passes `PUSHQ_HOLD_OK=ID[,ID]` (logged). A down or missing xw does not
    stop a push (a note in pushq.log); `PUSHQ_HOLDS=0` skips the check.
    Tested by scripts/lead/pushq_hold_test.sh (a stub xw, about 3 s).
    Last verified: 2026-11-15.
  - pushq clears every gate-only setting (`OFF_*`, `OFFGATE_*`,
    `OFFLOAD_*`, `GATE_*`) at start and logs the names ("cleared
    gate-only settings: ..." in pushq.log): a gate's OFF_MAX_MIN=40 in
    the same shell reached TestOffloadGateLease and failed the push
    (#169, gotchas/gate-env-leaks-into-push.md). Tested by
    scripts/lead/pushq_env_test.sh. Last verified: 2026-11-16.
  - Fire and forget: a down xw never fails heavy.sh, pushq or
    offload-gate (events spool under ~/xo-lead/xw/spool). An xw that
    cannot run at all (missing, not executable, exit 127: l3smtpfin's
    push.end on 2026-11-18) loses no event either: xwhook.sh writes it
    to ~/xo-lead/xw/hookspool with its time (`at=`), the next hook with
    a working xw replays it, and xw raises `hook-spool` to the lead for
    one waiting over 10 minutes (#337). Last verified: 2026-11-18.
  - board.sh stays for claims and a one-line NOW until it becomes a
    wrapper over xw. Last verified: 2026-11-15.
- Numbers: `~/xo-lead/agents/adr-claim.sh SLUG WHO` for a decision
  number, `~/xo-lead/agents/code-claim.sh PREFIX WHO [WHAT]` for a
  diagnostic code (PREFIX is the family, `XO09` or `XO13`): each reads
  origin/main (and the old claims files, ~/xo-lead/adr-claims.txt and
  code-claims.txt, read only since #316) and records the next free one
  as an xw claim (`xw claim`; `xw claims adr|code` lists them), and
  prints it. Last verified: 2026-11-20.
  Claim before writing the code into a branch; a claimed code is never
  given out again, even if its branch is dropped (core 10: a code keeps
  its meaning). A code used twice on main fails -short
  (internal/repotest explainCodes and TestSpecListsEveryCode).
- `XO_CLI` pinned to a worktree's bin/xo goes stale when that worktree is
  rebased (pushq does): the Go tests then fail at once with `xotool:
  XO_CLI=... is stale` and both keys and commits, instead of running newer
  std and goldens against the older compiler (Xo lang 5 lost a 60 minute
  suite to that, 2026-10-21). Rebuild (`go run ./scripts/xobuild` in that
  tree) or, for a deliberate cross version run, `XO_CLI_STALE_OK=1`.
  heavy.sh exit 67 means "not queued: a fuzz sweep in the gate class"
  (#177, 2026-11-16): `stdproven fuzz` (directly or through sp-par.sh)
  under `HEAVY_CLASS=gate` with no shard limit or `-minutes` of 2 or more;
  shard it to a host or run it as `HEAVY_CLASS=bulk HEAVY_DARWIN=1`
  (scripts/lead/heavy_fuzz_test.sh).
  heavy.sh exit 68 means "not queued: this run's shape ran past 2 min
  in the gate class before" (task #918, 2026-11-24; 52 wrong-class alerts
  in 7 days were such runs): xw predicts the run from the median of the
  newest 10 gate-class runs of its shape in 14 days (`xw builds --predict
  SHAPE`; the shape is kind:target:flags from xwhook.sh xw_job_shape, with
  +short and +run for go test's -short and -run) and refuses at 3 runs or
  more over 2 min. Gate it with offload-gate.sh, run it on a host with
  offload.sh, or `HEAVY_CLASS=bulk HEAVY_DARWIN=1` when it needs the Mac;
  `HEAVY_DARWIN=1` in the gate class and an xw that does not answer in 5 s
  start the run (scripts/lead/heavy_predict_test.sh). A one-off script
  has no history, so its first long runs still raise wrong-class.
  Last verified: 2026-11-24.
  offload.sh asks xw about each lease by its name (OFF_NAME or the
  script's) before heavyd queues it (task #918 part 2, 2026-11-24: 56 of
  200 lease waits over 30 min in 7 days were behind leases over an hour,
  22 of them only ran to rc 124): `xw builds --predict NAME --lease`
  takes heavyd's newest 10 ended leases of that name in 14 days. A median
  over 60 min at 3 runs or more asks heavyd for `-plong`, and heavyd runs
  one such lease per lane at a time, so the lane's other slots stay for
  short leases. A name whose newest 3 leases all ended rc 124 is "not run
  (exit 2)" with the median and the shape; split the work, or set
  OFF_MAX_MIN above that median to run it anyway. Names with a commit in
  them (ctier legs) have no history of their own
  (scripts/lead/offload_plong_test.sh, heavyd TestLaneDecidePredictedLong).
  Last verified: 2026-11-24.
  heavy.sh exit 65 means "not queued: a stale xo" (2026-11-07: a stale
  control run waited for a gate slot, then failed in 0.26 s; owner,
  2026-11-08), decided in about a second by `go run ./scripts/xoclicheck
  [PATH]`, the same check. Only an xo of the job's own worktree is judged,
  against that worktree's source key: `XO_CLI`, or the job's command,
  when it lies inside the worktree (its bin/xo). An xo from elsewhere (an
  identity base, a bisect step, a seed, a release, another worktree)
  passes; under `go test` an `XO_CLI` of another key is refused wherever
  it lies, since xotool refuses it at the tests' start anyway.
  `XO_CLI_STALE_OK=1` skips the check for a deliberate cross version run.
  gate.sh checks the bin/xo it built the same way (`XOBUILD-STALE`), and
  offload-gate.sh refuses a worktree with uncommitted changes to tracked
  files, since its host builds xo from HEAD. Last verified: 2026-11-08.
  Every such run's log starts with `xotool: xo PATH (key ..., commit ...);
  tree key ...`: check it when a run's failures look unrelated.
- Checking a compiler edit: `go run ./scripts/xocheck [--no-gc] DIR...`
  runs `xo check` with an xo that reports what a fresh build would (the
  tree's current bin/xo, else a cached build whose checker sources,
  internal/xotool CheckerDirs, are the tree's; --no-gc adds compiler/ssa)
  and the tree's std, building only when there is none. Never check with
  an older worktree's bin/xo: its checker and std differ (2026-10-21). A
  directory inside std is refused with that advice (2026-10-24): std's
  modules are checked as a program's dependencies, so `xocheck
  std/native/llrt` printed 7,530 "module native/llrt/raw not found"
  errors; check a program that uses the module.
- Output identity (a change that claims no output change): `go run
  ./scripts/identity [-targets T,...] [-backend B] [-step N] [-std DIR]
  [-out DIR] BASE NEW [DIR...]`. BASE and NEW are xo binaries or git
  revisions (built in a temporary worktree, removed after; the base is the
  change's parent, not main). Every -step-th golden and compiler/xo by
  default, with one std for both, the same output names, every cache off,
  a private backend cache for every xo it starts (old xos' prune), each
  pair deleted once compared and a differing one kept in OUT/keep; Mach-O
  compared by disassembly, ELF byte for byte. Exit 1 when one differs or
  NEW fails to build one. Run it in a bulk slot (`HEAVY_CLASS=bulk
  heavy.sh`). Last verified: 2026-10-21 (the same xo on both sides: 12
  compared, 0 differing).
- Gate scripts: `. ~/xo-lead/agents/gatelib.sh` (scripts/gatelib/gatelib.sh,
  installed by install.sh), then `gotests PKG 'TestA|TestB'` for the
  proving tests (exactly those names, -v, one `--- PASS` line each) and
  `no_tests_check FILE` after any other go test step: a `-run` filter that
  matches nothing, or only some names, passes otherwise
  (gotchas/go-test-run-matches-nothing.md). Last verified: 2026-10-21.
- Rebase or merge conflicts: `~/xo-lead/agents/resolve-addadd FILE...`
  (or `python3 -I ~/xo-lead/agents/resolve-addadd.py FILE...`; source
  scripts/lead/resolve, installed by scripts/lead/install.sh) merges each
  conflicted file again from the index: a .go file by top level
  declaration (imports united, entries both sides added to one table
  merged), any other file only where both sides added lines at one place
  (and spec core's `xo vet` row codes). Whatever changed on both sides is
  refused: the file is left as is and named (exit 1), to resolve by hand.
  Name the files one by one under zsh, then read `git diff` and
  `git add` (it stages nothing). Last verified: 2026-10-21.

### Before a run: xw preflight (#157)

`xw preflight offload|gate|batch [--jobs N] [--host HOST.env|mac] [--quiet]`
checks a run before it starts and prints each check with its fix:

1. seed age: warns only when origin/main's minor version (compiler/cli/core/cli.xo
   VERSION) is above the seed's, and then opens one `xw ask` to the owner
   per seed version; commits behind and the p50 xo build a job (from
   `xobuild` events) are shown but never warn or refuse (#388,
   2026-11-18: on host 2 seed 0.54.0, about 100 commits behind, built
   compiler/xo in 45.85 s against 45.27 s for an xo built at main);
2. Docker answers (no open DOCKER-DEAD alert);
3. host free disk (warn under 30 GB, a batch refused under 15 GB);
4. main's open failures; 5. tier leases on the evidence lanes;
6. this agent's open offload runs against OFF_MAX_QUEUED (a run whose
   offload.sh pid is gone counts as ended, #385, 2026-11-18: killed runs
   log no offload.end);
7. the Mac's load and free memory for a run on hosts 3 or 4 (containers on
   the Mac) or the Mac itself, against the gate threshold (load 48, 55%).

offload.sh and offload-gate.sh call it and only warn; stdproven-offload.sh
refuses a `batch` or `par` run (exit 2). `XW_PREFLIGHT_OK=REASON` runs a
refused batch anyway (recorded as a preflight.override event);
`XW_PREFLIGHT=0` skips the check. xw down or hung (5 s bound): the run goes
on. Rows: agent-rules.md. Last verified: 2026-11-16.

### Origin claims (scripts/shipped-in.sh)

- `scripts/shipped-in.sh REV...` prints, for each revision, the first
  release tag (v*, by version) that contains it, or `unreleased`, with
  the dates. Every origin claim ("Shipped in:" in std/changes, "since
  vX" or "first in vX" in CHANGELOG.md, a report, a release note's Known
  issues, a message to the lead) comes from its output, pasted or
  quoted, never from memory or a guess (lead, 2026-11-03: a wasm stdin
  bug was reported as shipped in v0.36.0 when the feature reaching it
  came after the tag, and two earlier origin claims were corrected).
- A tag containing the commit that wrote the faulty code is not enough
  for a behavior claim: run it also for the commit that made the path
  reachable (the feature or caller that first runs it) and use the later
  of the two tags. Last verified: 2026-11-03.

### When xw is down: $LEAD/xw/DOWN (#575)

Every alert, inbox and decision reaches agents through xw, so an outage of
Docker's engine, xw-postgres or xw's server is silent there (2026-11-20:
23:16 to 23:25, no alert for 9 minutes). heavyd (launchd, independent of
Docker) probes xw every minute (`GET /health` only since 2026-11-22: with xw on
SQLite, Docker stopped and a closed `XW_PG_PORT` are not xw down;
scripts/lead/heavyd/xwwatch.go). Two failed
rounds in a row write `$LEAD/xw/DOWN` (`since=`, `why=`, `by=heavyd`), log
`XW DOWN:` to heavyd.log and show the owner a macOS notification; the first
passing round removes it and logs `XW UP after`. xw-cc-hook.sh prints
`XW DOWN since HH:MM (...)` to each session's prompt or PostToolUse once
per 10 minutes (`XW_DOWN_SECS`). Seeing it: tell the lead; never restart
Docker or xw yourself (the owner's call). The watch only reads;
`HEAVYD_XWWATCH=0` turns it off. While xw is down the tools keep working:
events spool and replay (xwhook.sh), pushq notes the holds and `--tool`
checks it could not make (3172597ea). Last verified: 2026-11-22.

#### heavyd admission by policy (0733, owner question #240)

The thresholds for refusing new Mac work at high load are xw policy
rows, not code (scripts/lead/heavyd/admission.go). `xw policy get
admission default`, `xw policy list machine`, `xw policy log` read them;
the lead changes one with `xw policy set admission default FILE --why
TEXT` (validated, each set a new version) and undoes it with `xw policy
rollback admission default`. `refuse_load_per_core` holds new non-urgent
gates and slot runs on the Mac, and new leases on lanes whose machine
row has the Mac as an ancestor (pass3, pass4, docker), while the Mac's
1-minute load is over that times machine mac's cores; `min_free_pct`
does the same under that free memory percent. A lease that also takes
another lane (pass2|pass3) goes there. The waiter's reason names the
version: `admission v2: load 62.10 over 1.5 x 30 cores (45)`. Both are
null (off) until the owner answers #240. Since #690 (2026-11-22), while heavyd has a CPU busy sample (iostat -n 0 -c 2 -w 2 since #1024, top -l 2 before,
every 10 s), the load rule (and HEAVY_GATE_MAX_LOAD, HEAVY_LOAD5_HOLD)
waits on the CPU instead: at least `cpu_busy_max_pct` (90;
HEAVY_CPU_BUSY_MAX for gates) busy, or the load over `load_cap_per_core`
(6) x the cores, since macOS counts disk waits in the load
(gotchas/macos-load-counts-disk-waits.md): `admission v3: CPU 95% busy
(28.5 of 30 cores) over 90%`. heavyd reads the rows every
minute through the tools token, keeps the last good copy an hour, and
otherwise fails open to its built-in rules; `HEAVYD_ADMISSION=0` turns
the reading off. `"fit": true` in the same row (0733's fit rule, off by
default) holds a new non-urgent Mac gate or slot run while the running
Mac jobs' admitted memory plus its own need would pass machine mac's gb
less reserve_gb: a job's need is its name stem's p90 tree peak over its
last 20 runs (`~/xo-lead/heavyd-peaks.json`, written at each job's
end), a running job counts at the larger of that and its own peak so
far, and a stem with fewer than 3 runs is never held by it. The reason
reads `admission v3 fit: 61.0 GB admitted + 30.0 GB over 88 (mac 96 -
reserve 8)`. The containers of the machines under the Mac
(xo-host3, xo-host4: "xo-" plus the machine row's name) count at their
`docker stats` use, read once a minute with the policy (since task #682,
2026-11-22, the container's own cgroup memory.stat when `docker exec
NAME cat /sys/fs/cgroup/memory.stat` answers: anon, shmem and kernel
memory, never the active_file page cache docker stats counts as used,
which held mainsmall 2h8m on an idle host 4); a failed read
or one older than 3 minutes counts as 0 (fail open), and with fit off
docker is never asked. A new lease on pass3 or pass4 (not `-p`) waits too
while its p90 peak (`lease NAME` in heavyd-peaks.json: the container's
rise over its use at the lease's start, recorded only for a lease alone
on its container) would pass its container's machine gb, docker-vm's
gb (both containers), or the Mac's room; a container counts at the
larger of its use and its running leases' p90 peaks. Last verified: 2026-11-21.

`"need_gb": N` in the same row (0733 "jobs with needs", 0732 step 2;
off when null or absent) gives every Mac job a need: a stem with fewer
than 3 runs needs N GB, or its HEAVY_MAX_GB cap when that is smaller.
With it set and fit on, the fit also counts the Mac's measured use (gb
x (100 - free%), when that is over the admitted MB: memory heavyd does
not run, such as the Windows VM, is seen), and heavyd's own
free-percent rules (HEAVY_GATE_MIN_FREE, HEAVY_GATE_SMALL_MIN_FREE,
HEAVY_MIN_FREE for a second slot) give way to the fit; min_free_pct
stays the floor. The reason then reads `admission v4 fit: 81.6 GB in
use (15% free) + 8.0 GB over 88 (mac 96 - reserve 8)`. Way back: `xw
policy rollback admission default`. Last verified: 2026-11-21.
A job's history (runs and peaks) is keyed by its name's stem, the name
less its trailing counters; HEAVY_STEM names the stem when the counter
sits inside the name (task #600: tier.sh's tier_heavy and tier-mac.sh
set lead-tier-STEP for lead-tierN-STEP, so a tier step has history
across tiers and is not counted at need_gb). heavyd's "admission policy
vN" line names need_gb. Last verified: 2026-11-21.

A lease's time limit on host 3 or 4 scales with the Mac's load at its
start (owner question #240, 0733; off until the owner answers #240:
heavyd started with HEAVYD_SCALE_LIMITS=1 turns it on): `-max`
times load / the cores of the lane's parent machine (docker-vm, 20),
rounded up, when that is over 1 (Mac load 30: a 12 minute limit becomes
18). heavyd logs `lease NAME: limit N min, was M`, the lease prints
`heavyd lease: limit N minutes`, and the job gets HEAVY_LEASE_MAX_MIN,
which offload.sh uses as its OFF_MAX_MIN. Host 2 and a quiet Mac keep
the limit asked for. Last verified: 2026-11-21.

A lane whose host does not answer grants no new lease (task #693,
2026-11-22: with Docker stopped heavyd placed two gates on pass3, and
both failed copying their bundle): heavyd connects over TCP to the
lane's host file OFF_HOST and OFF_PORT (default 22), caches the result
for HEAVYD_REACH_SEC (60; 0 turns the check off) and refreshes it in the
background. A lease that takes another lane too (`pass3|pass2`) goes
there; one for the down lane alone waits, its status saying `host
ENV unreachable (REASON, probed N ago; #693)`. Running leases are left
alone. A down lane is also never a move target: a lease's `-move` and
late spec (offload-gate.sh's and stdproven-offload.sh's reroute) skip it
(2026-11-22 09:32, the hourly check moved from pass2 to a down pass3
until this). `heavy.sh --status` prints `    DOWN host ENV unreachable
(...)` under such a lane, and offload-gate.sh's own reroute (a plain
gate's 10 minute give-up, og_move) and its move and late lists skip the
hosts it marks (gatelib.sh gate_lanes_down; 2026-11-22 10:04, l607i left
pass2's queue for a down pass3 and lost its connection). Last verified:
2026-11-22.

### ccguard: the Claude Code hook (#138)

A PreToolUse hook (`scripts/lead/ccguard/`) stops the commands agents
kept getting wrong and says what to run instead. A blocked call shows
"ccguard blocked (RULE): WHY. Instead: COMMAND."; run the command it
names, never a rewording of the blocked one. It blocks: pkill, killall,
or kill by name (only `kill <PID>` of a PID you captured); `git stash`
(commit first, or `git pull --rebase --autostash`); heavy.sh piped or
launched with `&` (output to /dev/null, read its NAME-cmd.log, `heavyd logpath NAME-cmd.log`;
run_in_background); heavy.sh around offload.sh, offload-gate.sh or
pushq.sh (run them directly); `git reset --hard` over uncommitted tracked
changes (commit, or `--soft`); an em-dash in a commit message, or
backticks in `git commit -m` (`git commit -F -` with a quoted heredoc);
Edit or Write of a generated file (its header's generator, then
regenerate; a hand-written test goes in a new file beside it); rm,
rmdir, unlink or trash fed a list from `ls` (an aliased `ls -F` adds
`/` and `*`; `find DIR -maxdepth 1 -name 'PATTERN' -print`, check it,
then `-delete`, #178); git commit, amend, rebase, checkout, switch,
reset, merge, pull or cherry-pick in a worktree where an offload-gate.sh
or pushq.sh run (not `--wait` or `--needs`) or a heavyd gate lock's
heavy.sh is live (a new worktree, or `--wait` under run_in_background;
#163); a whole-file read (owner, 2026-11-17, #220: whole-file reads
were 19% of tool output overnight): Read with no `limit` of a text file
over 400 lines, `cat` of such a file as a command's last output, or
`sed -n 'A,Bp' FILE` over 300 lines (Read with offset/limit of at most
400 lines, `sed -n` of at most 300, `grep -n`, or `xo def` / `xo doc` /
`xo symbols`). Images, PDFs and notebooks, output piped on to another
command, and output redirected to a file are not counted. It allows
a call it cannot parse (fail open) and logs blocks and errors to
`~/xo-lead/notes/ccguard.log`. It runs once `~/xo-lead/ccguard-on`
exists and install.sh ran (it adds itself to the main checkout's
`.claude/settings.local.json`); sessions pick it up at their next start.
Replayed over 25,230 Bash commands of past sessions (2026-11-16): the
blocks were all real breaks of these rules, none a false alarm after the
fixes its tests now pin.

## Coming

- `dbg` in pure and no-GC code (0265), vet hints for
  copy-modify-store (0266).
