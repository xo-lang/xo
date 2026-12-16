# Symptom to first tool

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

Reach for the row's tool first. Build a hand made diagnostic (a DIAG
build, ad hoc counters, println) only when the row's tool falls short,
and say in the report which tool you used and, if none, why; a missing
tool is an xw task, never a quiet workaround. Each tool's details are in
the section named, or in toolchain.md.
`xw task start ID [--kind memory|perf|hang|miscompile|flaky|evidence]`
prints this table's rows for the task's kind (from the title when no
--kind). Close a bug fix or perf task with `xw task done ID
"tool: NAME"` (or `"tool: none, WHY"`): without that line xw warns and
`xw check` raises a no-tool-line alert.

| Symptom | First tool | Then |
|---|---|---|
| Resident size larger than the heap explains | `XO_HEAPSTATS=maps PROGRAM` (decision 0763; `maps,json` for a script; `kill -QUIT PID` on a running server prints it after the dump): every mapping with owner, mapped and resident size, totals per owner | a hand read of `/proc/PID/maps` or `vmmap` only for what the report calls `other` |
| Memory grows (RSS creep) | a running server: `xo prof http://HOST/debug/heap` (decision 0325); else `XO_PROF=heap` (default rate; RATE=1 overflows the sample table) snapshots at two `debug.mem_label` times (`XO_PROF_HEAP_AT`), `xo prof`, then `go tool pprof -base early.pprof late.pprof` (`-tagfocus=5MiB` for one size) | `XO_HEAPSTATS=1` (`=waste`, `=pages`) for the heap by size class at exit; `/proc/PID/smaps` outside the heap; `XO_THP=off` to rule out huge pages |
| A leak at exit, a use after free, an overrun | `xo run --check=all .` / `xo test --check=all ./...` (decision 0638) | `xo debug` at the reported site |
| Too slow | `XO_PROF=cpu` / `xo run --profile=cpu`, callgrind for instruction counts | `xo bench --ab` is the only proof of a speedup (decision 0340); a slow build: `xo build --phase-times` first |
| Where a linux run's time goes: user against system CPU, syscalls, context switches (no strace on host 2, `perf trace -s` hangs under load, WSL has neither) | on the host: `go run ./scripts/proctime -- CMD ARGS` (or `-pid PID -for 30s`): rusage, running/sleeping/disk-wait shares, blocking syscalls and wchan points, threads by CPU; samples /proc every `-every` (20 ms) over the process tree | a sampled syscall share is wall time, not a call count; for counts or latency per call, strace (a host install: owner OK) |
| Slow on one linux host only, the same on the Mac | on that host: `perf record`, then `perf script -F ip \| sort \| uniq -c` mapped with `go tool objdump` (gotchas/perf-annotate-empty-on-host2.md) | a load whose block covers a store of the same iteration (gotchas/host2-store-forwarding-stall.md); alternate A and B binaries in one lease before blaming the host |
| Hang or deadlock | `xo debug -p PID --batch -c tasks -c 'task N bt' PROG` (attaches, lists every task and what it waits on, detaches) | `--race` on llvm for a data race; the crash report and `xo dev symbolize` for a fault |
| A hot loop slower than its code should be (register pressure, float conversions) | `xo dev spills [--func=TEXT] [--profile=SUMMARY.txt] FILE.s...` over `xo asm DIR > F.s` or `xo test --std-module=std/M --asm=F.s`: each innermost arm64 loop's stack stores and loads, calls and fcvt round trips, ranked; `--profile` weights by CPU share | `scripts/spills.sh XO OUTDIR` over all of std and bench (Measuring); `XO_DUMP_FN` for the loop's MIR |
| Wrong output, miscompile | `xo dev bisect-pass DIR` (`--backend=llvm` searches LLVM's passes too), `XO_PASSES=-name`, `XO_LOWER=-name`; only a natively built xo compiles DIR wrong: `scripts/bisect-pass-self.sh` on that host | `reduce-diff.py --crash` to shrink; `xo dev dump ssa --fn=NAME` |
| Fails on main, worked before | `scripts/bisect.sh` (Testing); for a failure seen only on a host: `amd64-run.sh REV NAME script scripts/bisect.sh TEST GOOD BAD` | message the lead with good and bad commits |
| Fails on one host only | "A failure seen on one host only": observe on that host first | |
| Flaky or rare failure | `stdproven stress` / `race` sharded to the offload hosts (Std maturity evidence) | a failing seed or count kept as the regression test |
| Flaky golden or nondeterministic build | `xo dev repeat [--backend=B] [--builds=N] [--runs=M] [--env='XO_SEPCOMP_LLVM=1'] DIR`: N fresh builds (each its own empty `XO_BACKEND_CACHE_DIR`, binary cache off), M runs each; prints each distinct output with its count against want.txt, and differing binary sections and cached files; exit 0 stable, 1 not | the golden itself, or a codegen test on the differing section |
| Metal engine slower than another engine on the same prompt: GPU idle or busy (xo-lang/llm:engine/metal) | `XO_METAL_CBLOG=1`: one stderr line per batch (parts, busy_us, gaps_us, lead_gap_us, span_us, encode and wait microseconds); another engine's process gets a `speed1005`-style tap that swizzles command buffer commit and logs GPUStart/GPUEnd (cbtap.m, observes only) | busy near wall: rank kernels with `XO_INK_KPROF=2`; gaps large: fewer commits or waits per chunk |
| Leftover or stuck processes on the Mac | `python3 scripts/lead/rogueproc.py` (reports only; xw runs it every 2 hours and alerts the lead) | recheck the PID's command, then `kill PID` only for a process your session started; the rest go to the lead |

Environments come from the scripts, not from memory: `pushq.sh WT
--needs` names the gate's checks, `offload-gate.sh` picks the pass/fail
host, `heavy.sh --status` shows every lane, and the env files hold each
host's slots and paths. A run placed by hand (an `OFFLOAD_ENV`, a
lane's `-max`) says why in its report.
