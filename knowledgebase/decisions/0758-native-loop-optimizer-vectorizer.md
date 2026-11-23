# 0758: A native loop optimizer and auto-vectorizer

Status: Accepted (owner 2026-11-23, xw decision #342; task #713). Staged:
each stage stays behind `XO_LOOPVEC=1` until its host 1 `--ab` and the
full suites on main; a stage costing over 2% of the self build,
build_json or build_http is reworked first.
Xo Lang 1, 2026-11-23, for the owner's goal of 2026-11-22: the native backends reach
LLVM's loop optimizer and auto-vectorizer level. Revisits decision 0532's
step 3 (a loop vectorizer proper), which 0532 left for after its
measurements; ADR 0745 makes the native backends the ones to beat LLVM.

## Context

### What LLVM's vectorizers buy on Xo code

bench/perf/veckern (this task): eleven kernels written as Xo code is
written today (checked Int arithmetic, bounds checked indexing, strict
Float order). Built native, `--backend=llvm`, and `--backend=llvm` with
its vectorizers off. The LLVM backend links with LTO, so turning the
vectorizers off needs the flags in the link too
(gotchas/llvm-lto-no-vectorize-flags.md: with `-fno-vectorize` alone the
"off" build kept 502 of 514 vector instructions; with the link flags, 86).

Host 1 (linux/arm64, 12 CPUs), `xo bench --ab` with 4 rounds per pair,
the benchmark at 7542287ebd (ROUNDS 400000, so every median is 100 ms or
more), cpu_ms medians divided (native or LLVM off over LLVM); every row's
verdict is better, worse or within noise, none too coarse
(notes p713/ab713d1.out and ab713d2.out):

| Kernel | native / LLVM | LLVM off / LLVM | The gap is |
|---|---:|---:|---|
| sum_wrap (wrapping Int sum) | 3.99 | 3.92 | vectorization |
| max_int | 3.90 | 3.78 | vectorization |
| map_float (`x * a + 0.5`) | 1.65 | 1.64 | vectorization |
| first_diff (byte compare, early exit) | 1.62 | 0.95 | scalar code |
| xor_mask (byte xor with a 4 byte mask) | 1.05 | 0.99 | mostly scalar |
| dot_float (strict order) | 1.14 | 1.18 | scalar (the add chain stays serial on both) |
| sum_int, axpy_int (checked) | 0.99, 1.07 | 1.00, 1.03 | none: LLVM does not vectorize them |
| add_i32 (checked) | 0.85 | 1.00 | native ahead |
| sum_bytes | 1.00 | 1.01 | none |
| count_byte | 0.87 | 0.99 | native ahead |

The Mac's best of 3 (darwin/arm64, p713/vk2 and vk4) read the same way:
sum_wrap 4.24, max_int 4.23, map_float 2.50, first_diff 1.43.

Readings:

- Where LLVM vectorizes, the gap is 1.6 to 4.0 times, and LLVM without
  its vectorizers is native's speed: native's scalar loops are not the
  problem there.
- LLVM leaves every checked Int kernel scalar: an overflow trap that must
  fire at its own element blocks its vectorizer. Xo's default arithmetic
  is checked, so a vectorizer that stops where LLVM stops reaches only
  wrapping, max/min, bitwise, byte and Float elementwise code.
- Strict Float (decision 0287) keeps a Float sum or dot serial on both
  backends; Float maps vectorize with no change in results (each lane
  rounds as the scalar does).
- first_diff shows the free scalar work: native's inner loop is 10
  instructions per byte, recomputing `b`'s data address each iteration
  (the Bytes view base, loop invariant, not hoisted) and keeping `b[i]`'s
  bounds check (one `b.len() >= a.len()` test before the loop would do).

Decision 0532's ceiling table (2026-11-06, 9b2e88cc2) built "LLVM
without vectorizers" with compile-time `-fno-vectorize` only. Whether
that build linked with LTO (where the flag does not reach) is
unverified; its equal row did change (1.5 times), so the flag reached
some code. Its "the vectorizers gain under 5 percent" is not relied on
here: veckern's own kernels, with the vectorizers verified off by their
instruction count, are the evidence.

### What exists

- compiler/ssa unroll.xo: full unrolling of small counted loops (both
  targets).
- compiler/arm64 (both targets' backend): lsr.xo (decision 0054: pointer
  induction variables, loop index facts, rotation, load pairs, latch
  layout), fieldlicm.xo (decision 0257: invariant fields and indexes of
  lists), loopsplit.xo (#426, 0724: register pressure of inner loops),
  slp.xo (decision 0323: two lane Float SLP, arm64 only, `g.x86` returns),
  ranges.xo (index and value ranges; decision 0184 removes `0..len`
  checks).
- A wide register class (0323): V registers, 16 byte spill slots, `$q`
  and `$v` templates, arm64 only.
- Hand vectorized std paths (0532: about 337 sites through lane
  intrinsics and SWAR).

## Decision

Proposed: build a loop optimizer and vectorizer in stages, each one
measured on veckern plus the arith and loop rows of
bench/results/native-vs-llvm-2026-11-20.md (callgrind explains, host 1
`--ab` proves; compile time and `__text` size reported per stage):

1. Scalar loop work for both targets, no new instructions: hoisting of
   loop invariant view and list bases (first_diff's `b` address), bounds
   check removal by loop versioning (one range test before the loop, the
   checked loop kept as the fallback), and the counted loop unrolling
   LLVM does for small bodies (two or four iterations per trip, with
   independent accumulators only where the result is the same: Int
   wrapping, bitwise, min/max; never a Float or checked sum).
2. A shared loop analysis on compiler/ssa, after inlining (#712 exposes
   std's loops): natural loops, the induction variable and trip count,
   affine index expressions, dependence (Xo values do not alias: a List
   or Bytes written in the loop is a new value, decision 0322's
   uniqueness tells when it is updated in place), the operations that
   widen, reductions (Int wrapping add, and, or, xor, min, max; no Float
   reduction unless the order is kept), and the scalar tail. The output
   is a plan per loop: vector factor, the widened body, the runtime
   checks (lengths, overlap of an in place update), the tail.
3. arm64 NEON lowering of the plan (128 bit, every chip): the wide
   register class of 0323 generalized from `.2d` to 16b, 8h, 4s, 2d;
   loads and stores `ld1`/`st1`, the integer and Float lane operations,
   compares into masks, `addv`/`umaxv`-style reductions after the loop.
4. x86-64 SSE2 lowering of the same plan (the baseline, every x86-64):
   the wide class for xmm registers, encodings in the x86 encoder.
5. AVX2 behind runtime CPU detection (cpu.hw bits, a second loop body
   chosen once per call, the SSE2 body the fallback; TestX86SIMDGated).
6. Checked Int arithmetic in a vector body (beyond LLVM): an overflow
   test per vector step (the lanes' overflow flags or-ed), and on any
   overflow the step reruns scalar, so the trap fires at the same element
   with the same message (fault_add_loop and the other trap goldens hold).
   Its own measurement before code: the per step test against the
   sum_int and axpy_int rows.
7. wasm SIMD128 later, a smaller step (the wasm backend's own lowering of
   the plan). riscv64 has no native backend (LLVM only, ADR 0645).

Kept as they are: rt.ct_barrier loops (constant time, never vectorized or
made early exit), Float order (0287: no reassociation, no auto FMA), and
the lane intrinsics of std (0532 step 1) where they are already faster.

## Consequences

What the owner gets, stage by stage (veckern ratios are native over
LLVM's cpu_ms on host 1, today's values in the table above):

- Stage 1 (scalar, both targets): first_diff from 1.62 toward LLVM
  without vectorizers (0.95); every loop that indexes a Bytes or List
  view gains the hoisted base. No new instruction class, so it is the
  lowest risk and lands first.
- Stages 2 and 3 (analysis, NEON): sum_wrap (3.99), max_int (3.90) and
  map_float (1.65) to within 1.1 of LLVM on arm64. These three are the
  measured case for the whole ADR: plain user loops that no std kernel
  covers.
- Stages 4 and 5 (SSE2, AVX2): the same rows on linux/amd64, measured
  with the amd64 sample host's `--ab`.
- Stage 6 (checked Int in vector bodies): sum_int and axpy_int ahead of
  LLVM, which leaves them scalar. It goes ahead only if its own
  measurement (the per step overflow test) shows a gain.

Costs and how they are held:

- Compile time: the loop analysis runs on every function with a loop.
  Each stage reports the self build's phase times and the
  cgcheck build rows; a stage that adds more than 2% to the self
  build or to build_json and build_http is reworked before it lands.
- Code size: a vectorized loop keeps its scalar loop for the tail and
  for the runtime check's fallback, so each one grows. `__text` of xo
  and of the veckern binary is reported per stage, as
  every codegen change reports it.
- Correctness: results do not change. Float lanes round as the scalar
  does (no reassociation, no FMA, 0287); a trap fires at the same
  element with the same message (stage 6 reruns the step scalar);
  rt.ct_barrier loops are never touched. Each stage adds TestCodegen
  patterns (the vector instructions present in the veckern kernels),
  keeps veckern's checksums equal across native, LLVM and LLVM without
  vectorizers, and runs progen loops with the optimizer on and off
  (`XO_LOOPVEC=0`, an off switch for bisecting, also a cache input).
- Default on only after the stage's host 1 `--ab` and the full suites
  on main; until then each stage is behind `XO_LOOPVEC=1`.
- The wide register class grows from 0323's `.2d` to every lane shape,
  and x86-64 gets one for xmm. That touches the register allocator and
  the spill code, the largest risk of the plan; stage 3 lands the class
  before any vector body uses it, with the spill tests first.
- Not covered on purpose: Float reductions (strict order keeps them
  serial), gathers and scatters, loops with calls that are not inlined,
  wasm SIMD128 (stage 7, later), riscv64 (no native backend).
- The hand vectorized std paths (0532) stay. A std path is moved to
  plain code only when the vectorizer matches or beats it on that path's
  own timing row.

## Alternatives

- Keep 0532's order (intrinsics, then idiom recognition into std
  kernels): covers search shapes, but not user code; veckern's three
  vectorization rows are plain user loops no std kernel names.
- Vectorize through LLVM only (`--backend=llvm` for hot code): against
  ADR 0745's goal of native ahead of LLVM.
- A vectorizer per backend (arm64 and x86 apart): the analysis is the
  same and the larger part; one plan with two lowerings keeps them in
  step, as LLVM's own vectorizer does.
