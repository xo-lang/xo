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

## Progress

- Stage 1, 2026-11-24 (Xo Lang 1, task #713): hoist_invariants' budget
  is 8 values a loop on arm64 (4 on x86-64, where registers are fewer;
  opt.xo `hoist_max`), on by default. veckern first_diff's inner loop
  spent the old 4 on a's and b's lengths and a's address, so b's data
  address was made each iteration (test/codegen/loops first_diff).
  Loop versioning is compiler/arm64/version.xo, the optional pass
  `version_loops`: an inner loop that indexes a second Bytes with the
  first's bounded index is copied under `b.len() >= a.len()`, and the
  copy's index needs no bounds check (FACT_LE). It was off unless
  `XO_PASSES=+version_loops` (this ADR's `XO_LOOPVEC=1` for stage 1)
  until its host 1 `--ab` and the full suites (`XO_PASSES=-version_loops`
  turns it off now); test/codegen/loopversion
  pins the copy's loads, and internal/llvm golden loop_version_bytes
  checks results and the fault position (its output with the pass on
  was the same, run by hand 2026-11-24). Host 1 `xo bench --ab`
  (2026-11-24, 4 rounds, A 44be0acd46 with the pass off, B the same tree
  with it on): veckern first_diff wall_ms 766.6 to 388.7, B/A 0.507
  (0.506 to 0.508). It turns on by default in its own push, after the
  self build bar (2%) and the arm64 and llvm suites with it on.
  On by default since 2026-11-24 (task #713): the self build `--ab` on
  a linux/arm64 offload host, 12 CPUs (ab-host vl-self, 4 rounds, A 7ee4abe378 with it off, B
  an unpublished commit with it on) is wall_ms 35889 to 36066, B/A 1.005 (0.996 to
  1.012, within noise), cpu_ms B/A 0.998.
- Stage 2, 2026-11-24 (Xo Lang 1, task #713): the shared loop analysis
  is compiler/ssa/loopplan.xo, `loop_plans(f, types)`: one plan per
  innermost natural loop (induction variable, step, bound, every
  element load and store with its offset and width, reductions
  wrapping_add, add, and, or, xor, min and max, the checks the vector
  entry needs, the checked arithmetic stage 6 handles) or the reason it
  stays scalar (a call, a dependence across trips, a Float reduction
  under decision 0287, an early exit). It changes no code yet; the IR
  dump (`XO_DUMP_FN`) prints the plans under `== loops`. On veckern
  with `XO_PASSES=-inline` sum_wrap, max_int, sum_bytes, axpy_int and
  map_float are planned and first_diff is scalar (an early exit);
  compiler/ssa/loopplan_test.xo pins the shapes and the rejections.
- Stage 3 first cut, 2026-11-24 (Xo Lang 1, task #713): the optional
  pass `vec_loops` (compiler/arm64/vecloop.xo, off unless
  `XO_PASSES=+vec_loops` until its host 1 `--ab` and the full suites)
  lowers a planned List[Int] reduction (wrapping_add, and, or, xor, min,
  max; one load at i, the list and bound made before the loop) to a
  NEON loop of two 2d accumulators, 4 elements a trip, put on the
  loop's entry edge before instruction selection; the scalar loop runs
  the tail from where it stopped, and the whole loop when start < 0 or
  the bound passes the list's length, so a bounds fault is at the same
  element. Loop plans now count Int arithmetic as checked by its source
  position only, as instruction selection does: an inlined body's add
  carries its caller's landing pad but no test, and every veckern
  kernel inlined in main had been "i's step can overflow". Mac, best of
  5, pass off against on: veckern sum_wrap 391 to 176 ms, max_int 778
  to 365 ms, same checksums. Tests: internal/arm64 TestLoopVecSameOutput
  (test/codegen/loopvec prints the same with the pass on and off, every
  range of lists of length 0 to 37), test/codegen/loopvec's NEON
  patterns, and loopplan_test's inlined add case.
- Stage 3 byte lanes, 2026-11-24 (Xo Lang 1, task #713): `vec_loops`
  also lowers a planned Bytes reduction (one `bytes.index` at i): and,
  or, xor, min and max of the UInt8 element into a UInt8, and a sum of
  Int(b[i]) into an Int, as two 16b accumulators, 32 bytes a trip
  (rt.vloop_ivb, rt.vloop_b_OP). The sum widens by uaddlp 16b to 8h to
  4s and uadalp into 2d lanes. Its add may be checked (`s += Int(b[i])`):
  every element is 0 to 255, so the vector loop runs only when
  init <= Int.MAX - 255 * trips, and otherwise the scalar loop runs the
  whole range and faults at the same element. The built-in assembler
  (compiler/macho op.xo) gained uaddlp, uadalp, umaxv, uminv, umax and
  umin on 16b, and umov wD, vN.b[0] (encodings from clang in
  macho_test.xo). Mac, best of 3, 1 MiB Bytes summed and xored 2000
  times, pass off against on: 0.93 to 0.07 s, same checksum. Tests:
  TestLoopVecSameOutput's loopvecb (every range of Bytes of length 0 to
  99, and an overflow run whose fault and output match the pass off),
  test/codegen/loopvecb's NEON patterns.
- Stage 3 store loops, 2026-11-24 (Xo Lang 1, task #713): `vec_loops`
  also lowers a planned loop whose one store is out[i] = an expression
  of loads at i (of out itself or of lists made before the loop),
  values made before the loop and constants: Int.wrapping_add and
  wrapping_sub, &, |, ^ on Int elements, +, - and * on Float ones (strict
  floats: the lanes round as the scalar operations do, no FMA, decision
  0287). rt.vloop_iv takes every list and runs no trip when the bound
  passes any list's length; rt.vloop_map carries the expression as a
  postfix program of constants and runs four elements a trip in two q
  registers, loading each half before storing it, so out[i] read and
  written at i keeps the scalar order. The list stored into is held
  once at the loop's entry already (decision 0322), as the scalar
  stores assume. Checked Int arithmetic (axpy with + and *) stays
  scalar until stage 6; NEON has no 2d integer multiply, so a wrapping
  Int axpy stays scalar too. Mac, best of 3, veckern map_float
  (`ys[i] = xs[i] * a + 0.5`) pass off against on: 378 to 174 ms, same
  checksum. Tests: TestLoopVecSameOutput's loopstore (every range of
  lists of length 0 to 29, out also loaded, and a store past the end
  whose fault and output match the pass off), test/codegen/loopstore's
  NEON patterns. Still to come in stage 3: 8h and 4s lanes (UInt16,
  Int32 elements); Float reductions stay scalar (this decision keeps
  their order).
- Stage 4 first cut, 2026-11-24 (Xo Lang 1, task #713): `vec_loops`
  runs on x86-64 too, for List[Int] reductions with wrapping_add, &, |
  and ^: an SSE2 loop of two 2-lane accumulators (xmm14, xmm15; paddq,
  pand, por, pxor), 4 elements a trip from movdqu loads, folded with
  pshufd and finished in a general register, in front of the scalar loop,
  which runs the tail; the trip bound is the same guarded template as
  NEON's (vloop_iv_x86). Still scalar on x86-64: min and max (SSE2 has
  no 64-bit compare; pcmpgtq is SSE4.2, stage 5) and store loops.
  Bytes reductions (all six: checked sum, &, |, ^, min, max) run 32 bytes
  a trip in two 16-byte accumulators (vloop_red_b_x86): pand, por, pxor,
  pmaxub, pminub, and for a sum psadbw against zero, which adds each 8
  bytes into a 64-bit lane, then paddq; the fold is psrldq for min and
  max and general register shifts for the rest. The trip bound
  (vloop_ivb_x86) rounds to 32 and, for a sum, leaves the loop to the
  scalar one when init + 255 * trips overflows (jo), as NEON's guard.
  Tests: test/codegen/loopvec and loopvecb amd64 patterns,
  TestLoopVecSameOutput's loopvec and loopvecb (with "overflow") on
  linux/amd64. linux/amd64 `xo bench --ab` (ab-host, 3 rounds) of
  bench/perf/veckern sum_wrap, vec_loops off (43903fecf2) against on
  (timing branch b3dc3fbd10): cpu_ms 335.0 to 158.8, B/A 0.474 (0.473
  to 0.475); sum_bytes, off (b0d929058) against on (1d53828c3): cpu_ms
  334.8 to 17.21, B/A 0.051 (0.049 to 0.054), wall_ms 337.0 to 19.93.

- `vec_loops` on by default, 2026-11-24 (Xo Lang 1, task #713): the
  NEON (stage 3) and SSE2 (stage 4) vector loops no longer need
  `XO_PASSES=+vec_loops`; `XO_PASSES=-vec_loops` turns them off. The
  self build `--ab` on a linux/arm64 offload host, 12 CPUs (ab-host
  vec-self2, 8 rounds, stage 2 compilers, A 2845c5552c with it off, B
  77f7670316 with it on): wall_ms 34402 to 34555, B/A 1.004 (0.993 to
  1.018), cpu_ms B/A 1.004 (0.990 to 1.016), max_rss 1.002, inside the
  2% bar (the run's "loaded" warning is the self build's own threads).
  The kernels' own `--ab` rows are in the stage 3 and 4 entries above.
  The arm64 suite ran with it on in the push's gate;
  TestLoopVecSameOutput now compares the default against
  `XO_PASSES=-vec_loops`, and test/codegen's loopvec, loopvecb and
  loopstore patterns run with the default passes.

- Stage 6 first cut, 2026-11-24 (Xo Lang 1, task #713): a checked Int
  sum over a List[Int] (`s += x`, the only reduction of its loop) gets
  a NEON loop on arm64 (vecloop.xo vloop_ivc, vloop_addc). Not as item
  6 sketched it: or-ed lane overflow flags are not enough, because the
  lanes can stay in range where a prefix of the scalar order overflows
  (Int.MAX, 1, then a -1 in the same lane as the 1: the scalar loop
  faults at the second element, no lane and not the total overflows).
  The loop adds wrapping in two 2d accumulators and ors the elements'
  magnitudes (`abs`, Int.MIN's is 2^63 as an unsigned word); after it,
  the sum stands only if every |x| < 2^B, the count < 2^C and
  B + C <= 62, and |init| <= 2^62, so no prefix of the scalar sum
  could pass Int's range. Otherwise the vector loop's work is dropped
  and the scalar loop runs the whole range with its checks: the fault,
  its message and its element are the scalar loop's own. The cost of a
  refused guard is one vector pass over the range (elements near 2^57
  and above over more than a few trips, where a sum is close to
  overflowing anyway). The measurement item 6 asks for, before the
  code: a C kernel of the same loop on the Mac, 0.228 to 0.114 ns an
  element at 64, 4,096 and 1,000,000 elements, 0.481 to 0.336 at 16.
  As built, Mac, 3 runs each, veckern sum_int with the pass off against
  on: 0.38 to 0.19 s, same checksum. linux/arm64 `xo bench --ab`
  (ab-host s6-sumint, 3 rounds and a warmup, a quiet host) of veckern
  sum_int, vec_loops on without the checked sum (bd49d2a41f) against
  with it: wall_ms 421.3 to 208.5, B/A 0.495 (0.484 to 0.5), cpu_ms
  421.3 to 208.1, B/A 0.494 (0.484 to 0.498). Tests: test/codegen/loopsumc (every range of lists of
  length 0 to 41 in three element sizes: the guard passes, passes for
  short ranges, never passes; five overflow faults, the lane case
  among them) through TestLoopVecSameOutput, its NEON patterns, and
  compiler/macho's `abs vD.2d` encoding rows. Still scalar: a checked
  sum beside another reduction, checked products and axpy_int.
  On x86-64 (SSE2, vloop_ivc_x86, one template with two results) the
  first cut made the magnitudes with a sign mask (pshufd, psrad, pxor:
  SSE2 has no 64-bit abs) and gained almost nothing: linux/amd64
  `--ab` of veckern sum_int, wall_ms 333.3 to 325.5, B/A 0.977 (0.975
  to 0.978). The guard there is a bias instead: with the count under
  2^(b+1) and k = 61 - b, every element must be in [-2^k, 2^k), which
  is x + 2^k < 2^(k+1) unsigned, so the loop adds 2^k to each vector,
  adds that into the accumulators and ors it, and the sum is the
  accumulators' less count * 2^k (two operations a vector beside the
  load and the add). `--ab` on the same host (ab-host s6-sumint-amd2, 3
  rounds and a warmup), without the checked sum (bda2d20aa) against
  with it (5c646ea35a): wall_ms 332.9 to 181.4, B/A 0.545 (0.544 to
  0.551), cpu_ms 330.4 to 178.6, B/A 0.541 (0.535 to 0.547). The
  refusal is a `jbe`: test/codegen/lists reads any `jae` as a bounds
  check. TestLoopVecSameOutput's loopsumc passes on linux/amd64.

- Stage 4 store loops, 2026-11-24 (Xo Lang 1, task #713): the store
  loops of stage 3 on x86-64 (vecloop.xo vloop_map_x86, SSE2, one
  template): r9 the index, each list read through its own register and
  the index, the program's stack in xmm8 up (paddq, psubq, pand, por,
  pxor, addpd, subpd, mulpd; a leaf is put in both lanes where the
  program takes it, movq or movdqa then punpcklqdq). The first half's
  result stays in xmm8 while the second half computes from xmm9, and
  both halves load before either stores, as NEON's loop. With eight
  registers a store's expression has at most 13 nodes there (24 on
  arm64). compiler/macho's encoder gains addpd, subpd and mulpd.
  linux/amd64 `xo bench --ab` (ab-host s4-mapfloat-amd, 3 rounds and a
  warmup) of veckern map_float, before (a0d354450) against after
  (5c646ea35a): wall_ms 341.0 to 247.8, B/A 0.727 (0.725 to 0.729),
  cpu_ms 338.3 to 245.1, B/A 0.725 (0.722 to 0.728). Tests:
  TestLoopVecSameOutput's loopstore on linux/amd64 (with "bounds"),
  test/codegen/loopstore's amd64 patterns, the encoder's survey rows.
  Still scalar on x86-64: List[Int] min and max (stage 5, pcmpgtq).
  test/codegen/accrange's byte_sum on amd64 now forbids a jump to a
  fault label, not any `jo`: with vec_loops on by default the Bytes
  sum's own guard is a `jo 1f` inside its template. The gate's codegen
  step runs the arm64 and LLVM patterns only; the amd64 patterns were
  run by hand (`xo dev codegen --backend=amd64 test/codegen`, 60
  programs, 352 patterns).

- Four accumulators, 2026-11-24 (Xo Lang 1, task #713): the List[Int]
  reduction loops (vloop_red, the checked sum's vloop_ivc, and
  vloop_red_x86) run 8 elements a trip in four accumulators, where two
  left them at twice LLVM's time: the Mac, veckern native over LLVM,
  best of 3, sum_wrap 1.94 and max_int 1.97 (LLVM's loop interleaves
  four vectors). The lane operation's latency is the loop's chain, so
  the accumulators are its width. vloop_iv's count stays a multiple of
  4: after the trips of 8, one step of two vectors can be left for the
  first two accumulators. Mac, best of 3 after: sum_wrap 170 to 88 ms
  and max_int 347 to 176 ms (LLVM 90 and 177), sum_int 195 to about
  155. linux/arm64 `xo bench --ab` (ab-host acc4-sumwrap, acc4-maxint,
  acc4-sumint; 3 rounds and a warmup, a quiet host), two accumulators
  (d8c555a4f4) against four (5f825f40a4): sum_wrap wall_ms 195.9 to
  103.5, B/A 0.528 (0.52 to 0.531); max_int cpu_ms 396.2 to 204.5, B/A
  0.516 (0.503 to 0.521); sum_int wall_ms 207.2 to 159.0, B/A 0.767
  (0.751 to 0.786: its loop is bound by its eight operations a vector
  pair, not by the chain). linux/amd64 (ab-host acc4-sumwrap-amd and
  acc4-sumint-amd): sum_wrap wall_ms 160.4 to 119.1, B/A 0.743 (0.74
  to 0.746), two accumulators (d8c555a4f4) against four (701cd1795f);
  sum_int, whose template (vloop_ivc_x86) takes xmm8 and xmm9 as the
  third and fourth, wall_ms 181.3 to 165.3, B/A 0.911 (0.882 to
  0.912), 701cd1795f against 0cfd1796eb. The Mac's table of all eleven kernels
  against LLVM before this change (native over LLVM): sum_bytes 0.06,
  sum_int 0.48, count_byte 0.85, add_i32 0.97, axpy_int 0.97,
  first_diff 0.98, map_float 1.05, dot_float 1.16, xor_mask 1.19,
  sum_wrap 1.94, max_int 1.97. Still behind after it: xor_mask (a
  Bytes store loop with a mask indexed by `i & 3`, no lane form yet)
  and dot_float (scalar on both backends, decision 0287). Tests:
  TestLoopVecSameOutput's loopvec and loopsumc (lists of length 0 to
  41 cover no trip of 8, the remainder step alone, and both), on arm64
  and linux/amd64, and their patterns.

- Stage 3 byte store loops, 2026-11-24 (Xo Lang 1, task #713): a loop
  storing out[i] = an expression of UInt8 loads into a List[UInt8] gets
  a vector loop of 32 bytes a trip (vecloop.xo mapb_why, mapb_apply,
  rt.vloop_ivm, rt.vloop_mapb; 16b lanes on arm64, SSE2 on x86-64): &,
  | and ^ over loads at i of the stored list or of a Bytes or
  List[UInt8] made before the loop, values made before the loop and
  constants. The planner (compiler/ssa loopplan.xo) takes a load at
  `i & (P - 1)` of a container made before the loop, P 2, 4 or 8, as a
  periodic reference (LoopRef.period): a key or mask applied round and
  round, `out[i] = b[i] ^ key[i & 3]`. Its lane form is one vector made
  before the loop, the key's P bytes from the start on (each at
  (start + j) & (P - 1)) gathered in a general register and put in
  every lane group of P bytes; a trip moves by 32, a multiple of P, so
  the vector repeats, and the scalar loop goes on from the vector
  loop's end with the same indexes. The trip bound runs no trip when
  the bound passes a container's length or a periodic container is
  shorter than its period, so the scalar loop faults at its element
  with its message. A periodic load anywhere else (a reduction, a
  store loop of words) keeps its loop scalar. UInt8 has no wrapping +
  or -, so the lanes are the three bitwise operations. On x86-64 what
  is made before the loop lives from xmm15 down and the program's
  stack from xmm8 up, so a store with more than about five leaves
  stays scalar there (mapb_counts). Mac, veckern xor_mask, the pass's
  byte store loops off against on: 466 to 20.8 ms, same checksum
  (LLVM: about 395 ms; the row was 1.19 native over LLVM). linux/arm64
  `xo bench --ab` (ab-host mapb-xormask, 3 rounds and a warmup), before
  (98fec7ec97) against after (3b61a59b8f): wall_ms 505.0 to 29.64, B/A
  0.059 (0.054 to 0.061). linux/amd64
  (ab-host mapb-xormask-amd), 98fec7ec97 against 91b506af5b: wall_ms
  541.8 to 19.93, B/A 0.037 (0.036 to 0.037).
  Tests: test/codegen/loopstoreb
  (five functions: keys of period 2, 4 and 8 from a List and a Bytes,
  two periodic loads in one store, a store in place with an invariant,
  three lists; every start of buffers of length 0 to 75, so the key's
  bytes from each start modulo its period; "short", a key shorter than
  its period, and "bounds", a store past the end, end in the scalar
  loop's fault) through TestLoopVecSameOutput on arm64 and
  linux/amd64, its NEON and SSE2 patterns.

- Float sums in order, 2026-11-24 (Xo Lang 1, task #713): "Float
  reductions stay scalar (this decision keeps their order)" above was
  more than decision 0287 asks. A loop `s = s + e` (the sum the first
  operand, the loop's only reduction, no store) gets a vector loop
  (NEON here; SSE2 below) that computes e two lanes at a time (the store loops' Float
  lanes: +, - and * of loads at i, invariants and constants) and adds
  the lanes to s one at a time in index order (vecloop.xo fsum_why,
  fsum_apply, rt.vloop_fsum; the planner's RedOp.FAdd, loopplan.xo
  fsum_of). Every add is the scalar loop's, with its operands on their
  sides and in its order, so the sum's bits are the scalar loop's: no
  reassociation, no FMA. LLVM does the same (its ordered reduction:
  fmul.2d, then scalar fadds), which is what left veckern's dot_float
  at 1.17 of LLVM's time on the Mac. Read wrongly first: the scalar
  loop keeps a bounds check on the second list each trip, but a dot of
  one list with itself (no such check) took the same time (474 against
  471 ms, LLVM 398 on both), so the check was not the gap. `x + s`
  stays scalar (a sum of two NaNs gives the first operand's payload),
  as does any other Float fold. A scalar `fadd` on the sum in place of
  the lane form measured no better (840 to 862 against 827 to 835 ms)
  and was dropped. Mac, best of 3, veckern dot_float: 944 to about
  830 ms (LLVM about 800). linux/arm64 `xo bench --ab` (ab-host fsum-dot, 3 rounds and a warmup), before (ce2cd78a50) against after (3daee0eecc): wall_ms 1054 to 956.2, B/A 0.907 (0.902 to 0.922). Tests:
  test/codegen/loopfsum (a dot product over every range of lists of
  length 0 to 37, a plain sum, a polynomial with an invariant; values
  where the order shows: 1e16 beside 1, both signs, -0.0, a NaN with a
  payload and infinities at each place; every sum's bits printed;
  "bounds" ends in the scalar loop's fault) through
  TestLoopVecSameOutput, its NEON patterns (with `x + s` kept scalar),
  compiler/ssa loopplan_test.xo (s + x is a reduction in order, x + s
  stays scalar). x86-64 has the same loop in SSE2 (vloop_fsum_x86,
  one template: mulpd, addpd and subpd in xmm8 up, then addsd of lane
  0, psrldq and addsd of lane 1 into the sum in xmm15; a sum of up to
  11 nodes there), and gains almost nothing on the amd64 host:
  linux/amd64 `--ab` (ab-host fsum-dot-amd) of dot_float, ce2cd78a50
  against 154acdfd64, wall_ms 656.8 to 650.6, B/A 0.991 (0.99 to
  0.991). Its loop is bound by the addsd chain alone, which the order
  keeps. It is kept for the two backends to plan the same loops:
  without it TestLoopVecSameOutput's loopfsum failed on linux/amd64
  ("vec_loops left the program unchanged"), which the linux/arm64 gate
  does not run. Still scalar: a Float min or max, a sum beside another
  reduction.

- Stage 6 narrow lanes, 2026-11-24 (Xo Lang 1, task #713): a checked
  Int32 store loop, `out[i] = a[i] + b[i]` or `a[i] - b[i]` over
  List[Int32] (an operand may be an Int32 made before the loop or a
  constant), gets a vector loop of four lanes (vecloop.xo mapn_why,
  mapn_apply, rt.vloop_mapn, vloop_mapn_x86). The planner refused the
  loop as "a branch in the body": a checked Int32 add reads, after
  lowering, as an Int add of the widened operands, a range test
  `(sum + 2^31) >> 32 != 0` that leaves the loop for the fault, and a
  narrowing. loopplan.xo's narrow_of takes that branch (8, 16 or 32
  bits, signed or unsigned) as a NarrowCheck of the plan. The lane
  form is the one item 6 sketched, and here it is exact, because a
  store loop has no prefix: each element's check is its own. A trip
  computes the wrapping result and tells whether any lane overflowed
  (NEON: sqadd or sqsub beside add or sub, which differ exactly in the
  lanes that overflow, their eor tested through two umovs; SSE2, which
  has no saturating 32-bit add: the sign of (a ^ r) & (b ^ r) for a
  sum, of (a ^ b) & (a ^ r) for a difference, through movmskps), and
  a trip with an overflow is left before its store: the vector loop
  gives the index it stopped at, and the scalar loop stores the
  elements before the overflow and faults at it with its message.
  LLVM leaves the loop scalar. The Mac, best of 3, veckern add_i32:
  622 to 149.5 ms, same checksum (LLVM 600: the row was 0.97 native
  over LLVM). linux/arm64 `xo bench --ab` (ab-host mapn-addi32, 3 rounds and a warmup), before (be5a99eb53) against after (3e93bf7c9f): wall_ms 667.6 to 176.2, B/A 0.264 (0.261 to 0.272). linux/amd64 (ab-host mapn-addi32-amd): wall_ms 802.7 to 168.0, B/A 0.209 (0.209 to 0.21). Tests: test/codegen/loopaddn
  (a sum over every range of lists of length 0 to 37, a difference, an
  invariant operand, a constant in place, Int32.MAX reached exactly;
  seven overflow faults: each lane of a trip, a later trip, the tail,
  a difference past Int32.MIN) through TestLoopVecSameOutput on arm64
  and linux/amd64, its NEON and SSE2 patterns, compiler/ssa
  loopplan_test.xo (the signed and the unsigned check; a shift by
  another width and a test whose true edge stays in the loop are still
  a branch in the body), compiler/macho's sqadd and sqsub rows. One
  vector a trip: four elements. Still scalar: Int8, Int16 and the
  unsigned widths (the plan has their checks; no lane form yet), an
  expression of more than one operation, a checked product, a narrow
  reduction.

- Stage 6 other narrow lanes, 2026-12-01 (Xo Lang 1, task #1027): the
  checked store loop of 2026-11-24 takes the other narrow elements:
  Int8, Int16, UInt8, UInt16 and UInt32 (List[T] loads and the store of
  T at i, an operand an element, a T made before the loop, or a
  constant in T's range). A trip is 16 bytes, so 16, 8 or 4 lanes; the
  vector loop's end is rounded down to a whole trip and the scalar loop
  takes the elements after it. NEON: add or sub beside sqadd, sqsub,
  uqadd or uqsub on 16b, 8h or 4s (the macho encoder gains uqadd,
  uqsub, the 8h and 16b sq/uq forms, add and sub 8h, dup 8h). SSE2 has
  saturating byte and word operations (paddsb, paddusw, psubsb,
  psubusw, ...): the wrapping and the saturating results compared with
  pcmpeqb and pmovmskb, a trip with any byte unequal left whole to the
  scalar loop; UInt32, which has no saturating form, takes the carry
  (a & b) | ((a | b) & ~r) or the borrow (~a & (b | r)) | (b & r)
  through movmskps. The AVX2 body takes 32 bytes, with the VEX forms
  and vpmovmskb. The op code rt.vloop_mapn reads is sub | (log2 bytes
  << 1) | (unsigned ? 8 : 0); a loop whose range check is narrower than
  its widest element (an Int8 sum stored from Int16 loads) stays
  scalar. Tests: test/codegen/loopaddw (every function over lists of
  length 0 to 37, every range of two; eleven overflow faults: the first
  and last lane of a trip, a later trip, the tail after the last whole
  trip, a signed difference, a UInt16 borrow and carry, the UInt32
  carry and borrow) through TestLoopVecSameOutput on arm64 and
  linux/amd64, its NEON, SSE2 and AVX2 patterns, compiler/macho's new
  NEON rows and enc_amd64's 29 rows (from clang's output). Still
  scalar: an expression of more than one operation, a checked product,
  a narrow reduction, a range check narrower than the loop's element.
  `xo bench --ab` of veckern's new rows (3 rounds and a warmup), before
  (e2d8025524: e260150a0d with the rows) against after (a69373ed8e, the
  pushed facf17b456's tree): linux/arm64 add_u8 4 reps wall_ms 2473 to
  156.6, B/A 0.063 (0.061 to 0.067); add_i16 2 reps wall_ms 1406 to
  176.6, B/A 0.126 (0.125 to 0.128); linux/amd64 add_u8 8 reps wall_ms
  5044 to 140.7, B/A 0.028 (0.028 to 0.028).

- Stage 5 first cut, 2026-11-24 (Xo Lang 1, task #713): a List[Int]
  min or max gets a vector loop on x86-64 too, with SSE4.2's pcmpgtq
  (x86-64's baseline is SSE2, which has no 64-bit signed compare), and
  the run time check item 5 asks for. The check is cpu.hw's word
  (std/native/llrt/cpu.xo: HW_CRC32C is CPUID.1 ECX bit 20, SSE4.2):
  the runtime's start now calls cpu.hw() on x86-64 (entry.xo; it was
  computed at std's first use), and the vector loop's trip count,
  rt.vloop_ivh(start, bound, hw, bits, list), is no trip unless the
  word has HW_KNOWN and the bit, so a CPU without SSE4.2, or a program
  whose start did not run, keeps the scalar loop. The reduction's
  template runs none of its code, folds included, when there is no
  trip. A step is a mask (pcmpgtq into xmm0) and SSE4.1's blendvpd;
  four accumulators, 8 elements a trip, as the other reductions. A
  first cut blended with pand, pandn and por and gained 6% (linux/amd64
  `--ab` of veckern max_int, 7a65c68405 against b2d540eab3: B/A 0.943,
  0.941 to 0.947): six operations a vector.
  compiler/arm64 vecloop.xo holds its own copy of the word's number
  and bits; internal/repotest TestVecHwBits keeps it to cpu.xo's.
  linux/amd64 `xo bench --ab` (ab-host s5a-maxint-amd2, 3 rounds and a warmup) of veckern max_int, before (7a65c68405) against after (d79c6f293d): wall_ms 359.1 to 183.3, B/A 0.51 (0.507 to 0.526), cpu_ms 359.0 to 181.4, B/A 0.505 (0.503 to 0.51). The start's cost is three CPUID leaves and an
  XGETBV, once a process. Since entry.xo references cpu.hw, prelude's
  float_fma is inlined where it was called on x86-64
  (test/codegen/floats' pattern takes either form). Tests:
  TestLoopVecSameOutput's loopvec on linux/amd64 (the max and min of
  every list of length 0 to 37 against the pass off), its amd64
  patterns (the bit test `andq $516`, pcmpgtq, blendvpd), the
  encoder's pcmpgtq and blendvpd rows, TestVecHwBits. Not run: a CPU
  without SSE4.2 (none at hand; the path is the scalar loop every
  x86-64 build took before).
  Still to come in stage 5: AVX2 bodies behind HW_AVX2.

- Stage 5 AVX2, 2026-11-24 (Xo Lang 1, task #713): the List[Int]
  reductions add, and, or and xor get an AVX2 body on x86-64, in front
  of the SSE2 loop, where cpu.hw's word has HW_AVX2 (the CPU's AVX2
  with the OS saving the ymm state): four ymm accumulators, 16 elements
  a trip (vecloop.xo vloop_red_x86; the word is the reduction call's
  fifth argument, read in the loop's entry block). It is item 5's
  "second loop body chosen once per call, the SSE2 body the fallback",
  as a prefix: after the trips of 16 the accumulators' high halves come
  down to xmm8 to xmm11 (vextracti128), vzeroupper ends the 256 bit
  code, the halves are folded into the xmm accumulators, and the SSE2
  loop runs what is left (its trips of 8, its step of two vectors) and
  the folds as before. Without the bit the SSE2 loop runs alone. The
  encoder gains vpaddq and vpand. linux/amd64 `xo bench --ab` (ab-host
  s5b-sumwrap-amd, 3 rounds and a warmup) of veckern sum_wrap, the
  SSE2 loop of four accumulators (bf67f8ec17) against the AVX2 body in
  front of it (an unpublished commit): wall_ms 119.0 to 64.42, B/A 0.541 (0.538
  to 0.545), cpu_ms 115.7 to 63.75, B/A 0.551 (0.524 to 0.561). Tests:
  TestLoopVecSameOutput on linux/amd64, whose host has AVX2 (loopvec:
  every reduction over every range of lists of length 0 to 37, so no
  trip of 16, trips of 16 with each remainder, against the pass off),
  test/codegen/loopvec's amd64 patterns (the bit test `andq $68`,
  vpaddq, vextracti128, vzeroupper), the encoder's survey rows. Not
  run: a CPU or an OS without AVX2 (none at hand: that path is the
  SSE2 loop as it landed). Still SSE only: a min or max (vpcmpgtq and
  vblendvpd), the checked sum, store loops, Bytes loops.

- Stage 5's fallback loops, tested, 2026-11-24 (Xo Lang 1, task #713,
  the lead's ask): the two stage 5 entries above say "Not run" of a
  CPU without SSE4.2 or AVX2. `XO_CPU_HW_MASK=<digits>` now clears
  bits of cpu.hw's word at the runtime's start (entry.xo, cpu.clear),
  and TestLoopVecSameOutput runs every case on linux/amd64 once more
  with 576 (SSE4.2 and AVX2 off): the scalar min and max and the SSE2
  reductions give the pass-off output in all seven cases.
  std/native/llrt/process_test.xo through cmd/xo TestCPUHwMask shows
  the variable takes bits away that the CPU has. What stays untested
  is only a CPU whose instructions are really absent (SIGILL if a
  gated loop ran): the mask shows the gate's logic, and the gate reads
  the same word.

- Stage 5 AVX2 store loops, 2026-11-24 (Xo Lang 1, task #713): the
  store loops of words (Int and Float expressions of lists loaded at
  i) get an AVX2 body on x86-64 in front of the SSE2 loop, where
  cpu.hw's word has HW_AVX2 (vecloop.xo map_avx_body; the store call
  is rt.vloop_mapx there, with the word as its last argument): two ymm
  vectors a trip, 8 elements. Each value made before the loop is in
  every lane of a register from ymm15 down, made once in front of the
  loop; the program's values take the registers below, and VEX's three
  operands write a value's own register or a new one, never a leaf's.
  A program that does not fit ymm8 to ymm15 keeps the SSE2 loop alone.
  The encoder gains vaddpd, vsubpd, vmulpd and vpsubq, with their
  sources on their sides (the integer commutative ones may swap for the
  shorter prefix; a difference, and a Float sum or product, whose NaN
  is the first source's, do not). linux/amd64 `xo bench --ab` (ab-host
  s5c-mapfloat-amd, 3 rounds and a warmup) of veckern map_float, the
  SSE2 loop (an unpublished commit) against the AVX2 body in front of it
  (an unpublished commit): wall_ms 248.0 to 107.9, B/A 0.435 (0.428 to 0.44),
  cpu_ms 245.2 to 106.0, B/A 0.433 (0.428 to 0.434). Tests:
  TestLoopVecSameOutput's loopstore on linux/amd64, with AVX2 and with
  XO_CPU_HW_MASK=576 (the SSE2 loop alone), against the pass off;
  test/codegen/loopstore's amd64 patterns (the bit test, vmulpd, the
  second vector's store, vzeroupper); the encoder's survey rows.
  Still SSE only on x86-64: a min or max, the checked sum, Bytes
  loops, the Int32 store loop, the Float sum in order.

- Stage 5 AVX2 min and max, 2026-11-24 (Xo Lang 1, task #713): a
  List[Int] min or max gets the AVX2 body the other reductions have
  (four ymm accumulators, 16 elements a trip), each step vpcmpgtq's
  mask in ymm10 and vblendvpd; the encoder gains both (vblendvpd's
  mask register is the trailing byte's high four bits). The high
  halves come down to xmm8 to xmm11 and are folded with the SSE4.2
  step, the fourth accumulator first: that step takes its value in
  xmm11, where the fourth's high half is. The first cut folded in
  index order and overwrote it; xo built with that cut crashed building
  std on linux/amd64 (TestLoopVecSameOutput failed at its first build,
  amd64-run l713q-amd1), and passes with the order fixed (l713q-amd2).
  linux/amd64 `xo bench --ab` (ab-host s5d2-maxint-amd, 3 rounds and a
  warmup) of veckern max_int, the SSE4.2 loop (an unpublished commit) against the
  AVX2 body in front of it (an unpublished commit): wall_ms 182.7 to 92.14, B/A
  0.504 (0.503 to 0.505), cpu_ms 180.1 to 90.5, B/A 0.502 (0.493 to
  0.514). Tests: TestLoopVecSameOutput's loopvec on linux/amd64 (with
  AVX2, and masked with XO_CPU_HW_MASK=576); test/codegen/loopvec's
  amd64 patterns (vpcmpgtq with its sources each way, vblendvpd,
  vzeroupper); the encoder's survey rows. Still SSE only on x86-64:
  the checked sum, Bytes loops, the Int32 store loop, the Float sum in
  order.

- Stage 5 AVX2 checked sum, 2026-11-24 (Xo Lang 1, task #713): the
  checked Int sum's loop (stage 6, vloop_ivc_x86) gets an AVX2 body in
  front of its SSE2 loop where cpu.hw's word (the fifth argument of
  rt.vloop_ivc on x86-64) has HW_AVX2: the same four accumulators and
  two ors as ymm registers, 16 elements a trip, the bias in every lane
  of ymm13. What it adds and ors is what the SSE2 loop would have, so
  the guard (the or under twice the bias, the count's bound) and the
  sum (less count times the bias) read the same totals: the ymm
  accumulators are added into one and the ors into one, the high
  halves come down before vzeroupper, and the SSE2 loop goes on from
  xmm14 and xmm10 with the others zero. vloop_ivc's argument count
  check admits the fifth argument on x86-64 (it refused the call at
  first: "used before it is defined" in three amd64 fixtures).
  linux/amd64 `xo bench --ab` (ab-host s5e-sumint-amd, 3 rounds and a
  warmup) of veckern sum_int, the SSE2 loop (an unpublished commit) against the
  AVX2 body in front of it (an unpublished commit): wall_ms 165.5 to 83.55, B/A
  0.505 (0.501 to 0.509), cpu_ms 163.7 to 81.8, B/A 0.5 (0.487 to
  0.503). Tests: TestLoopVecSameOutput's loopsumc on linux/amd64 (with
  AVX2, and masked with XO_CPU_HW_MASK=576: its overflowing and
  refused cases fault where the scalar loop does); test/codegen/
  loopsumc's amd64 pattern (the bit test, the biased add, the or, the
  or's high half, vzeroupper). Still SSE only on x86-64: Bytes loops,
  the Int32 store loop, the Float sum in order.

- Stage 5 AVX2 Int32 store loop, 2026-11-24 (Xo Lang 1, task #713):
  the checked Int32 store loop (out[i] = a[i] + b[i], or less;
  vloop_mapn_x86) gets an AVX2 body in front of its SSE2 loop where
  cpu.hw's word (the ninth argument of rt.vloop_mapn on x86-64) has
  HW_AVX2: a trip of eight Int32, the overflow test as the SSE2 loop's
  (the sign of (a ^ r) & (b ^ r), or of (a ^ b) & (a ^ r) for a
  difference) read by vmovmskps. VEX's three operands leave an operand
  made before the loop in its register, so nothing is copied. A trip
  with an overflow is left before its store, through vzeroupper to the
  SSE2 loop, which stores the four before the overflow when it is in
  the trip's second half and leaves the rest to the scalar loop, which
  faults at the element as it always did. The encoder gains vpsubd
  (its sources kept on their sides) and vmovmskps. linux/amd64 `xo
  bench --ab` (ab-host s5f-addi32-amd, 3 rounds and a warmup) of
  veckern add_i32, the SSE2 loop (an unpublished commit) against the AVX2 body in
  front of it (an unpublished commit): wall_ms 168.3 to 85.87, B/A 0.51 (0.495 to
  0.514), cpu_ms 165.5 to 84.07, B/A 0.508 (0.504 to 0.511). Tests:
  TestLoopVecSameOutput's loopaddn on linux/amd64 (with AVX2, and
  masked with XO_CPU_HW_MASK=576); test/codegen/loopaddn's amd64
  patterns (the bit test, vpaddd and vpsubd, vmovmskps, vzeroupper);
  the encoder's survey rows. Still SSE only on x86-64: Bytes loops,
  the Float sum in order.
- Stage 5 aligned loop heads, 2026-11-27 (Xo Lang 1, task #713): every
  x86-64 vector loop's head label has `.p2align 5` in front of it
  (X86_LOOP_HEAD in compiler/arm64 vecloop.xo; the padding is nops on
  the way in, never in the loop). Found while adding the AVX2 Bytes
  body below: veckern xor_mask, a byte store loop whose own code did
  not change, ran 1.41 times as long on linux/amd64 because the
  function it is inlined into had grown in front of it (`--ab` B/A
  1.409, 1.398 to 1.422), and was back at its time with the head
  aligned (B/A 0.699 against the slow build, 0.99 against the build
  before the growth). Gotcha: x86-vector-loop-head-unaligned.md. Tests:
  each amd64 loop test in test/codegen (loopvec, loopvecb, loopstore,
  loopstoreb, loopaddn, loopfsum, loopsumc) has the pattern
  `.p2align 5` then the head label.
- Stage 5 AVX2 Bytes reductions, 2026-11-27 (Xo Lang 1, task #713): a
  Bytes reduction (&, |, ^, min, max of the bytes, the sum of
  `Int(b[i])`; vloop_red_b_x86) gets an AVX2 body in front of its SSE2
  loop where cpu.hw's word (now the fifth argument of the rt.vloop_b_*
  calls on x86-64, whatever the operation) has HW_AVX2: two ymm
  accumulators, 64 bytes a trip, the sum through vpsadbw against a zero
  register into four 64-bit lanes. The accumulators start as the xmm
  ones do (zero, or the first value in every byte); after the body
  their high halves come down with vextracti128, vzeroupper follows,
  and they are folded into the xmm accumulators the SSE2 loop goes on
  with, so the tail and the result are made as before. The encoder
  gains vpsadbw, vpmaxub and vpminub. linux/amd64 `xo bench --ab`
  (ab-host s5g4-ROW-amd, 4 rounds and a warmup) of veckern at 10
  repeats (its new second argument: the byte rows run about 20 ms, which
  `--ab` marks too short), main with that argument (921879cdf3) against
  this change on it (cd7f85cdeb): sum_bytes wall_ms 198.0 to 95.08, B/A
  0.48 (0.478 to 0.484), cpu_ms 195.5 to 92.25, B/A 0.472 (0.467 to
  0.487); xor_mask, the byte store loop above, whose only change is its
  aligned head, 233.1 to 157.3, B/A 0.675 (0.673 to 0.676), which fits the gotcha (the repeat loop
  around the kernels moved main's code; the two builds' asm was not
  compared for this run).
  The first runs, at one repeat (ab-host s5g2-ROW-amd, main 2994d522d2
  against 58c0447d12): sum_bytes 19.95 to 12.61 ms, B/A 0.632 (0.598 to
  0.65), xor_mask 0.978 (0.962 to 1.007), both marked too short;
  count_byte (not a reduction this stage vectorizes) 437.5 to 437.9,
  B/A 1.001 (0.999 to 1.003), within noise. Tests: TestLoopVecSameOutput on
  linux/amd64 (with AVX2, and masked with XO_CPU_HW_MASK=576);
  test/codegen/loopvecb's amd64 patterns (the bit test, vpsadbw,
  vpaddq, vpmaxub, vpminub, vextracti128, vzeroupper); the encoder's
  survey rows. Still SSE only on x86-64: byte store loops, the Float
  sum in order.
- Stage 5 AVX2 byte store loops, 2026-11-27 (Xo Lang 1, task #713): a
  byte store loop (out[i] = &, | and ^ of UInt8 loads at i, values made
  before the loop and a key's bytes at i & (P - 1); vloop_mapb_x86)
  gets an AVX2 body in front of its SSE2 loop where cpu.hw's word (the
  last argument of the call, rt.vloop_mapbx on x86-64) has HW_AVX2: 64
  bytes a trip, the program's stack in ymm8 up as the SSE2 loop's is in
  xmm8 up (mapb_body_x86 writes both). What is made before the loop (a
  periodic key's vector, each leaf in every byte) is made in xmm15 down
  as before and gets its high half by vinserti128: a period divides 16,
  so the second half repeats the first. vzeroupper after the body
  leaves the low halves for the SSE2 loop, which takes the 32 bytes
  that can be left (the trips are a multiple of 32, vloop_ivm). A loop
  whose operands leave no register for the word keeps the SSE2 loop
  alone. linux/amd64 `xo bench --ab` (ab-host s5h-ROW-amd, 4 rounds and
  a warmup) of veckern at 10 repeats, the stage 5 entry above
  (cd7f85cdeb) against this change on it (178034322f): xor_mask wall_ms
  157.1 to 105.7, B/A 0.673 (0.638 to 0.673), cpu_ms 154.3 to 103.6,
  B/A 0.671 (0.624 to 0.682); sum_bytes, which this does not change,
  95.02 to 95.0, B/A 1.0 (0.995 to 1.007). Tests: TestLoopVecSameOutput's
  loopstoreb on linux/amd64 (with AVX2, and masked with
  XO_CPU_HW_MASK=576), its buffers now 0 to 139 bytes so that a range
  runs the AVX2 body and then the SSE2 loop; test/codegen/loopstoreb's
  amd64 pattern (the bit test, vinserti128, vpxor, the second half's
  store, vzeroupper); the encoder's survey rows for vmovdqu with a base
  and an index. Still SSE only on x86-64: the Float sum in order, by
  design and not a gap: strict Float (decision 0287) forbids
  reordering the adds, and a wider register would only help if lanes
  were summed apart. With this entry stage 5's AVX2 bodies are all in.

- Store loops over a grid row, 2026-12-02 (Xo Lang 2, task #1161): an
  index `B + i + c` (c a constant, |c| up to 2^40) with B the same in
  every trip, made before the loop or a mul, add or sub of two values
  made before it or constants (`r * W`, which the loop recomputes until
  instruction selection hoists it), plans like an index at `i + c`
  (based_offset in loopplan.xo; the plan text prints `vB + i + c`). The
  index operations (B in the loop, B + i, B + i + c) are checked ops
  the plan lists apart from the overflow list: rt.vloop_ivo, before the
  vector loop, takes the vector trips only when |start|, |bound|, |B|
  (and the operands of an add or sub B) are under 2^61, a mul's
  operands cannot overflow (leading zero counts of their magnitudes sum
  to at least 67), B + start + lo >= 0 and every list's length holds
  B + bound + hi; otherwise the scalar loop runs the whole range and
  faults where it always did. rt.vloop_mapo runs the map store loop
  with a pointer per (list, offset) stream. A plan mixing based indexes
  with plain `i + c` ones, or two bases, stays scalar; x86-64 and the
  other loop kinds refuse a based plan ("an index from a base outside
  an arm64 store loop of 2 lanes"). The bench/perf/kernels stencil
  kernel (`h[k] = (g[k-1] + g[k+1] + g[k-W] + g[k+W]) * 0.25`, k =
  i * n + j), which ran 2.58x its C twin's time on the Mac with four
  bounds checks a trip, gets fadd/fmul .2d: callgrind (cgab
  l2-1161cg, linux/arm64) 2131028641 to 542687247
  instructions, -74.53%; linux/arm64 `xo bench --ab` on host 1
  (5 rounds and a warmup, KSCALE=200) wall_ms 1054 to 420.8, B/A 0.399
  (0.398 to 0.401). Tests: test/codegen/loopgrid (stencil_row and
  shift_row's .2d patterns, which fail at 51591e9ce1) and
  TestLoopVecSameOutput's loopgrid, every row and range of grids of 2
  to 6 rows, the stored list also the loaded one, and the scalar faults
  at an index below 0, past the end, an overflowing r * W and a base
  near the Int maximum.

## Alternatives

- Keep 0532's order (intrinsics, then idiom recognition into std
  kernels): covers search shapes, but not user code; veckern's three
  vectorization rows are plain user loops no std kernel names.
- Vectorize through LLVM only (`--backend=llvm` for hot code): against
  ADR 0745's goal of native ahead of LLVM.
- A vectorizer per backend (arm64 and x86 apart): the analysis is the
  same and the larger part; one plan with two lowerings keeps them in
  step, as LLVM's own vectorizer does.
