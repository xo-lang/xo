# Measuring

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Which tool answers what

- `xo bench --ab` decides "is it faster" (real time, interleaved, with
  an interval); callgrind (deterministic instruction counts) and
  `XO_PROF` say where the cost is. A speedup claim needs an `--ab`.
  Scheduler, lock, spin, I/O and concurrency changes use `--ab` only
  (callgrind serializes threads). A codegen only change reports the
  callgrind count and confirms with one `--ab`. Run long programs under
  callgrind with `XO_PREEMPT=0`
  (gotchas/callgrind-asserts-on-preempt-signal.md).
- Fewer instructions is not faster: on macOS `xo bench --ab` reports
  cycles, cycles_per_op and ipc with B/A intervals; explain a wall
  change with them and quote them with the instruction ratio. Linux GNU
  time has neither (`n/a`).
- A slow build or run starts with a breakdown, not a hypothesis:
  `--phase-times` and `XO_CACHE_STATS=1` (windows-race.sh sets both), or
  `XO_PROF=cpu` for a program, compared with a known good xo. Check how
  each xo was built (`xo version -m`: backend, release preset).
- Which build an xo is: `xo version --json` (or `-v`): commit, dirty
  diff hash, source key, builder (decision 0264). bench/perf/run.sh,
  llvm/native.sh, conc/run.sh and http/callgrind-docker.sh refuse an xo
  whose source key is not the checkout's (`go run ./scripts/xobuild
  --key`); XO_BENCH_ANY=1 overrides.

## A/B measurement

- `xo bench --ab A [B] [--env-b=K=V] [--max-load=X] -- ARGS` (decision
  0340, toolchain.md "A/B measurement"): interleaved rounds, median,
  spread, a 95% interval for B/A, "within noise" when it includes 1.0.
  Never a hand rolled loop.
- Rounds: 4 by default (`xo bench --ab` and ab-host.sh) after 1 warmup
  (3 for `edit`); an odd `--rounds` adds one so each side runs first
  equally often. Do not pass `--rounds=3`. Small effects and "no
  slower" claims run 4 too; say so for a verdict under about 3%. A
  wall_ms verdict needs both medians at 100 ms or more ("too short").
- More than 5 rounds by hand: use `xo bench --early`; from round 5 it
  stops once wall, CPU and max RSS (or `--metrics`) are each better,
  worse, or the same within 1% at two looks in a row (alpha over the
  number of looks), printing "stopped early after N of M rounds".
- On Linux both sides run from copies in one /dev/shm directory (tmpfs
  with exec; else `XO_BENCH_STAGE=DIR`, or exit 2); a hand-made null A/B
  compares two copies written the same way.
- The pair differs in the change only: both programs from one revision
  (not a moved origin/main via `git show origin/main:FILE`), xos from
  committed trees (a dirty xo, XO_DIRTY set, runs on cold caches),
  print each `xo version -m` and build exit status (`set -o pipefail`;
  a failed xobuild behind `| tail` leaves the old xo).
- Build both sides with `XO_INLINE_STRICT=1`: otherwise a module that
  fails verification builds without inlining, with one warning line
  that `| tail -1` or `> /dev/null` hides
  (gotchas/arm64-inline-verify-fallback.md). gate.sh, hourly.sh, the Go
  tests and bootstrap-xo.sh set it. Such a binary shows `build
  inline=fallback` in `xo version -m`, and `xo bench --ab` refuses it
  (exit 2) unless `--allow-fallback`.
- One shared back-end cache makes each round's second build about 25%
  slower. Give each side its own cache
  (`--env-a=XO_BACKEND_CACHE_DIR=DIR/a`, `--env-b=...DIR/b`) and output
  (`-o out-{side}`: `{side}` becomes `a` or `b`); `xo bench --ab` warns
  when both sides' XO_BACKEND_CACHE_DIR are equal and the cache is on.
  The "same slot B/A" column (JSON `same_slot_first`,
  `same_slot_second`) compares B-first with A-first runs; disagreement
  means the sides interfere (gotchas/bench-run-position-effect.md).
  Last verified: 2026-11-06.
- Load: without --max-load a round is loaded when a side starts at the
  pre-run load plus 3 (at least 6), printed on the load line
  (gotchas/bench-fixed-load-limit.md). A program that loads the machine
  itself (a cold self build, about 7 of host 1's 12 CPUs) gets every
  round left out (`used 0`, `loaded: 7 of 7`, empty `metrics`;
  --load-wait does not help): pass --max-load near the CPU count (11 on
  host 1) and read per-round values.
- A placement claim (XO_ARM64_PAD sweep, alignment, layout) carries the
  one-binary control: one binary in all 16 slots x the rounds; only a
  spread above that floor is placement. A run under about 100 ms varies
  about 14% on the Mac even when quiet; a 600 ms run's floor is under
  1%. Run long or carry the floor
  (gotchas/placement-sweep-noise-floor.md).

### Where an --ab runs

- Claims that are not darwin specific run on the linux/arm64 offload
  host: `~/xo-lead/agents/ab-host.sh BASE NEW NAME [--rounds=N] --
  self|edit PROG|PROG` (offload.md), no heavy.sh slot or Mac window.
  `edit PROG` is a warm rebuild (front end, cache, linker claims).
  `self` builds NEW's compiler/xo; when NEW adds a std function the
  compiler calls ("round 0: A: exit 1"), use `self=a` (BASE's sources).
- `stage2` before the mode (`-- stage2 self`) rebuilds each xo with
  itself first: required for self, self=a or edit claims from codegen
  or runtime changes (gotchas/measure-xo-speed-needs-self-built-xo.md;
  those modes warn without it). A pass change needs no stage2.
- `scorecard [FLAG...] [TWIN_DIR...]` as the mode: decision 0727's
  scorecard (scripts/scorecard, from NEW's tree): each std bench twin's
  Xo/Go ratio for A and B (decision 0726: median of per-round ratios, at
  least 30 rounds; twincheck `-xo-b`), each test/codegen program's
  instruction count in `xo asm` with changed functions, and
  compiler/xo's build wall and phase medians (`-self-rounds N`, default
  3). Narrow with twin dirs (`bench/perf/adler32`), `-corpus-run RE`,
  `-twins=false`, `-corpus ""` or `-self ""`. Locally, under heavy.sh:
  `XO_CLI=A XO_STD=A/std go run ./scripts/scorecard -b B -std-b B/std`.
- `AB_DRIVER=REV` runs `xo bench --ab` from a third xo built at REV
  (`AB_DRIVER=origin/main` to rerun an old pair).
- `AB_ENV='KSCALE=4 XO_X=1'` sets variables on the host for the bench
  driver, both xos and the program's builds and runs (not the xos' own
  builds); nothing else is forwarded; the header names them. Names the
  run sets (PATH, HOME, GO*, XO_SEED*, XO_STD, cache and lead
  variables) are refused (exit 2).
- PROG builds from each side's tree; if it differs, ab-host prints
  `ab-host: WARNING: PROG differs between A and B` and the commits. Read
  it before B/A (gotchas/ab-host-prog-from-each-side.md).
- The result reaches the agent via xw as `offload ab-host-NAME: pass`
  (or `FAIL rc N`); ab-host.sh records offload.start and offload.end
  itself, in heavyd's lease too (scripts/lead/ab_host_events_test.sh).
- One --ab per agent: a second ab-host.sh from the same Claude session
  while the first is live or queued exits 2 (`AB_HOST_MULTI_OK=1` skips
  the check).
- The Mac's measure windows are only for darwin only claims (Mach-O,
  macOS scheduler or syscalls) and Mac memory footprints.

## Measure jobs on the Mac

- `HEAVY_CLASS=measure ~/xo-lead/agents/heavy.sh NAME CMD...` waits its
  turn (one at a time), waits out the lead's full tier or main check,
  drains (new slot runs and gates wait, "a measurement drains"; quick
  runs go on), opens its quiet window when the timed run starts, runs,
  and closes it. No lead go needed; never start one by hand when the
  load drops.
- A drain yields to waiting gates after HEAVY_MEASURE_YIELD_S (300);
  the HEAVY_MEASURE_DRAIN cap (30 min) spans all yields. At the cap it
  exits 75 with a line saying to run it on host 1.
- The quiet test (load under HEAVY_MEASURE_LOAD, 7) subtracts the Mac
  VMs' CPU (ps %CPU of Virtualization.framework or QEMU processes):
  `load 5.40 (20.40 less 15.0 for the VMs)`. A timing needing the whole
  Mac waits for the VMs by hand (`heavy.sh --status`, host 3/4 lanes).
  Last verified: 2026-11-19.
- In a window the lead opened by hand, wait with
  `~/xo-lead/agents/quiet.sh wait [LOAD]`. While a window is open (a
  future epoch in ~/xo-lead/quiet) only its own runs proceed: through
  heavy.sh with HEAVY_QUIET=1, or XO_BENCH_IN_WINDOW=1 by hand. The load
  guard (--max-load) applies either way.
- One A/B per measure job, about 30 minutes at most, each its own
  `HEAVY_CLASS=measure` job launched with run_in_background (never a
  trailing `&`, which loses the PID), so gates run between them.
- `xo bench --ab` inside a gate or slot run exits 2 (it would deadlock
  on the window: XO_HEAVY_SLOT set, not `measure`, not the window's run,
  no --no-guard or --guard; gotchas/bench-ab-inside-gate-deadlock.md).
  A quick instruction count in a gate reads `/usr/bin/time -l`'s
  "instructions retired" line.
- A `HEAVY_CLASS=gate` run logs `queued (gate)` at once and a `gate
  waits:` line (memory, gate count, load, quiet window) when the reason
  changes; check `~/xo-lead/agents/heavyd logpath NAME-cmd.log` before
  restarting it.
- heavy.sh sets `HEAVY_JOB=NAME` (nested jobs too); `go run
  ./scripts/xobuild` checks it: on the Mac a build outside heavy.sh
  exits 64 (`go run` shows exit status 1 and `exit status 64`),
  elsewhere it warns and builds. `XO_UNGUARDED=1` skips the check;
  `--key` and `--stamp-args` are not checked. `go run ./scripts/xocheck`
  checks the same (internal/xotool Unguarded) only when it would build
  (no xo has the checker sources and neither bin/xo nor the shared cache
  has the tree's key, xotool.Built). Mac scripts that build xo
  (scripts/release.sh, repro scripts) run under heavy.sh or set
  XO_UNGUARDED=1.

## Before measuring

- Measure the build that ships; calibrate a stand-in against a case
  with a known answer; check one job's log before queueing siblings (a
  typo like `--env-b X` for `--env-b=X` exits in a second). Last
  verified: 2026-10-27.
- Ceilings before building a speedup: stub or skip the phase on a
  throwaway branch (never pushed), time the target with n=5 interleaved
  in the gate class, and build only steps whose ceilings reach the goal.
  Summed per-phase CPU time is not a wall estimate; a stub that changes
  a pass's output measures downstream effects too (check with a
  same-output variant or profile). Last verified: 2026-10-27.
- Re-measure a ranked gap on today's main before starting, citing the
  figure's file:line and date; rankings cite sources the same way.
- Before measuring a runtime or allocator change, the fixed point (from
  the seed when the change is in std/native or llrt) and its tests pass
  on the exact build measured.
- Before queueing a bulk gate, run its new tests alone in the gate
  class.
- Build cache lookup, store, listing or prune changes are timed against
  the real shared user cache (tens of GB) before push
  (gotchas/fs-read-dir-stats-every-entry.md): one cross-target `xo dev
  goldens --build-only` of a few goldens, wall time beside main's.
- Before a Windows CI run: build the script's programs on the Mac with
  the oldest seed CI may use (missing imports or intrinsics fail
  xobuild's smoke), run its steps under Wine, and check each tool exists
  on the runner (no clang, no cdb by default).

## Codegen gates

- An arm64 or x86 isel or emitter change runs internal/arm64
  `TestGoldenAsm` (`-update`, review, commit the goldens with it).
- A code generation change (isel, emitter, pass, intrinsic, a crypto or
  runtime routine the patterns name) runs `xo dev codegen test/codegen`
  (default backends arm64, amd64, llvm; `// amd64: "re"` patterns on
  AT&T text: `callq`, `\tjae ` for a bounds check, `%rip`,
  `@GOTPCREL`). A new x86 win adds its pattern and checks it fails with
  the win off (`XO_PASSES=-x86_...`) or on the parent's xo
  (gotchas/codegen-absent-pattern-never-matches.md).
- `// func *` points the patterns below it at the whole program (std and
  runtime included) for emitter invariants (test/codegen/retains
  forbids `bl ..._x16`). Pair an absent whole-program pattern with a
  present one so it cannot pass vacuously.

## Code size

- `go run ./scripts/sizebreak [-top=N] [-json] [-reach] BINARY` (Mach-O,
  ELF; under heavy.sh) sizes each text symbol by the gap to the next and
  fails when gaps do not cover the code: `__text` plus a split link's
  `_ptext` (ELF `.text.xoprog`, the program's modules when linked
  against the std store; xo's own build has none). Quote the `code`
  line; `size -m`'s `__text` only with no `_ptext`. Groups by module
  from `_xo_f_<module>_2e<name>` (ELF: `xo_f_...`, `xo_h*`; xo.map,
  xo.mlog, xo.maph per element type, then `_xo_h*` helpers and non-Xo
  symbols). `-reach` lower-bounds unreachable code (direct branches and
  materialized addresses, arm64 Mach-O and ELF, roots `main`/`_start`;
  indirect calls not followed). Size claims quote sizebreak's `__text`
  and group table, not hand-run `nm`/`otool`.
- `xo dev size --by-cause PROG` (decision 0443) builds native (arm64,
  or `--flags=--target=linux/amd64`; not windows) and splits code bytes
  into body, frame, fault_exit, landing, fault_stub, preempt, rc, copy,
  inline_rt and data with top functions and modules. `--save=FILE`
  keeps rows; `--diff [--top=N] A B` compares (flags before files). Use
  it for any size-change push (name the cause that moved) and each
  release. `xo dev size --by-cause ./compiler/xo` takes about 50 s; use
  a stage 2 xo. XO_SIZE_CAUSES=FILE on any arm64 build writes the rows;
  the tool prints the share of `__text` covered. Last verified:
  2026-10-30.

## Compiler build time and callgrind

- `xo build --backend=arm64 --phase-times ./xo` in compiler/ prints
  phases, sub-phases (insert_rc.plan|read|apply, inline.apply|verify)
  and cache hits (decision 0220, bench/results/fast-builds-2026-10-13.md
  "Stage D"); `XO_PROF=cpu XO_PROF_HZ=500` then `xo prof` for a phase's
  CPU. XO_BACKEND_CACHE=off gives the full build a cached one must
  equal.
- `MODE=short bench/perf/http/callgrind-docker.sh` for gates (2 to 3
  minutes); the full run only per toolchain.md "HTTP callgrind: short or
  full". `ANN=1` keeps per-function counts; `xo dev compare [--json]
  [--top=N] BASE/run NEW/run [SCENARIO...]` prints instructions per
  request and top changed functions (decision 0264; cgcompare.py is the
  cross-check).
- Callers per request: `KEEP=1` (bench/perf/http/callgrind.sh keeps
  OUT/cg.SCENARIO.N), then `xo dev compare --callers='halloc$|rs_new_n$'
  OUT/run plain` (Xo names: `obj.halloc`, not `xo_f_obj_2ehalloc`).
  Arm64 tail calls (`b`) bill the caller's caller; for addresses use
  `CGFLAGS=--dump-instr=yes`. An edge marked `[!]` (JSON `"suspect"`)
  costs over 4x the callee's cheapest edge: likely a fiber switch billed
  to the interrupted frame (as `rl_copy_n` from `H2Conn.fragment` once
  showed). Confirm with `xo bench --ab` before acting.

## Other measurement tools

- `xo dev spills FILE.s...` reads arm64 assembly, one row per innermost
  loop: `spills reloads calls cvt_pairs insns function loop file` (sp
  or x29 stack stores and loads, outgoing-argument stores not counted;
  calls; conversion pairs), ranked by spills plus reloads, then
  conversions. `--top=N` (0: all), `--func=TEXT`,
  `--profile=SUMMARY.txt` (an `xo prof` summary, e.g. of `XO_PROF=cpu
  ./brotli enc11`: rank by flat share times accesses).
  `scripts/spills.sh XO OUTDIR [J]` covers std test assembly,
  bench/perf and bench/xo, writing OUTDIR/report.txt (top 60; about 6
  minutes on host 2 at J=6). A row is a lead; prove a fix with `xo
  bench --ab`. Last verified: 2026-12-02.
- `go run ./scripts/faultsites [-kind overflow|shl|divzero] [-top N]
  FILE...` counts a fault's call sites per function in `objdump -d` text
  or an LLVM `.ll` (`call` and `invoke`). Keep IR with a clang wrapper as
  XO_CLANG copying each `.ll` (with `XO_LLVM_SPLIT=1 XO_LLVM_LTO=none`).
  Static counts: compare backends per function or with
  `XO_PASSES=-inline` (ADR 0793).
- Workers (decision 0638): on the container offload hosts a native
  program follows the cgroup CPU quota; `XO_RTSTATS=1 PROG` prints
  `workers=N`. Pin `XO_THREADS=N` when comparing hosts; it counts main
  (decision 0640), so N workers is XO_THREADS=N+1. Quota without Docker
  on the amd64 host (writable cgroup v2): `systemd-run --user --scope -q
  -p CPUQuota=200% PROG` (cpu.max 200000 100000, as `docker --cpus=2`);
  hosts 1 and 2 have read-only cgroups. Per-thread CPU: /proc/PID/task/*/stat
  (fields 14, 15) and cpu.stat nr_throttled each 100 ms
  (~/xo-lead/notes/xo-lang-2/thr/thr100-remote.sh).
- `xo vet --cost --cost-std DIR` notes cost patterns (XO0907 to XO0914)
  in reached std code; cmd/xo TestVetCostStd keeps std free of new
  XO0913 and XO0914 over bench/perf (allow-list:
  cmd/xo/testdata/vetcost-std-allow.txt, a reason a line). `xo vet`
  XO0530 and XO0531 flag large payloads bound and shared or stored
  (decision 0263).
- `scripts/asmnorm.py FILE` strips DWARF sections and source columns
  from an `xo build --asm` file to check a rewrite builds the same code
  (gotchas/rewrite-moves-source-columns.md); `scripts/std-identity.sh XO
  REV_A REV_B` runs it over every internal/llvm golden and the compiler
  with std at two revisions (heavy lock, about 25 minutes).
- `scripts/fieldcheck.py [--quick]` checks regenerated x25519.xo or
  nistec.xo field code against Python big integers, including a planted
  dropped carry. Generators: `xo run scripts/gen/x25519fe64` (also
  nistecmul4p, keccaklazy for sha3.xo); internal/llvm
  TestFieldGeneratorsInSync catches drift.
- `scripts/cache-churn.sh [--dir DIR] [--since UNIX] [--live-min N]`
  (decision 0365), read only, on the cache's machine: store churn by
  hour, last 24 hours and whole period from DIR/store-log and
  DIR/prune-log (GB stored and pruned, distinct ids, GB by ids with no
  store in N minutes, default 60). `--since` defaults to 2026-10-24
  about 20:45 local.

## Bench twins

- A new std module or Go port reads
  knowledgebase/std-performance-guide.md and ships a Go twin
  (bench/perf/<module>, twincheck) with a row in the std timing audit.
- Before a bench results file: `go run ./scripts/twincheck DIR` (under
  heavy.sh) builds and runs the program and its Go twin and compares
  output, so checksums agree (it caught bench/perf/aesgcm's `open`
  mismatch). Not in the hourly tier. A mismatch in a bench with results
  is reported, not fixed quietly.
- `twin.txt`: cases (`XOPROG GOPROG [ARGS] [-- GOARGS]`, `-` for the
  default), `compare fields N`, `env KEY=VALUE`, `require MODULE
  VERSION` (offline from the module cache), `skip REASON`, `input DIR
  [ARGS]` (another twin's output as stdin), `expect OUT [ARGS] [< IN]`,
  `clibs -lNAME...` (C twin libraries).
- `-time N` times each agreeing case N times alternating at full size,
  printing `time NAME xo MS go MS ratio R` (medians, Xo over Go): a
  survey, not a claim, which takes `xo bench --ab` on an offload host.
- C twin `twin.c`: built with `$TWINCHECK_CC` (default `cc`), `cflags
  FLAG...` (default `-O2`) and `-lm`, output held to the Go twin's;
  `-time N` adds `c MS cratio R`. Float sums use `cflags -O2
  -ffp-contract=off` and the Go twin wraps products in `float64()` (Xo
  never fuses multiply-add). bench/perf/kernels has both twins.
- bench/perf/clbg: the ten Benchmarks Game programs (knucleotide,
  revcomp, regexredux read fasta's output; pidigits needs GMP,
  regexredux PCRE2). On the Mac: `CPATH=/opt/homebrew/include
  LIBRARY_PATH=/opt/homebrew/lib`.

## Signing

- `scripts/sign-macos.sh [--notarize] FILE...`: Developer ID signing
  (XO_SIGN_IDENTITY) and notarization (credentials from the environment,
  in a subshell); internal/arm64 TestCodesignAcceptsLinkerOutput checks
  compiler/macho's output (code-signing.md).
- `scripts/sign-windows.sh FILE.exe...`: Authenticode via Azure
  Artifact Signing and jsign 7.5 (JSIGN_JAR, JAVA; six AZURE_*
  credentials from the environment, in a subshell; billed per
  signature), then prints certificate subjects and whether the RFC 3161
  timestamp is present; internal/llvm TestWindowsCertTableAppends checks
  a signed layout parses (code-signing.md "Windows").
