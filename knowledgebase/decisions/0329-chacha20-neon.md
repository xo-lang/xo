# 0329: ChaCha20's key stream four blocks at a time in vector registers

Status: Accepted (owner, 2026-10-21, via the lead: route (b), an rt
intrinsic, over an integer-lane SLP stage, which stays a candidate)

## Context

TLS 1.2 ChaCha20-Poly1305 bulk ran at 0.44 of Go on linux/arm64, 2.2
times its CPU per MB (bench/results/tls-h2-vs-go-2026-10-21.md, Xo Lang
3's profile): std/native/llrt chacha.xo's xor_stream computed one 64
byte block at a time in scalar 32 bit arithmetic in 64 bit registers
(an `& M32` per addition), and pushed each word of output (push_xor,
12% flat). Go computes four blocks at a time in NEON (chacha_arm64.s).
The arm64 SLP pass (decision 0323) pairs Float operations only.

## Decision

- cpu.chacha_blocks4(dst, src, st) in std/native/llrt cpu.xo, with a
  portable body (chacha_blocks4_soft), as cpu.aes_enc10 is: dst = src
  xor four blocks of key stream (256 bytes), from the 80 bytes at st (the
  16 state words, word 12 unused, then the four blocks' counters).
- compiler/ssa maps it to rt.chacha_blocks4 on arm64 only (cpu_call);
  amd64 (both backends) and wasm run the portable body.
- arm64 (compiler/arm64 calls.xo chacha_neon): the vertical layout, one V
  register per state word, a lane per block; the four quarter rounds of
  a half round step by step together; rotations by 16 as rev32 on
  halfwords, the others shl and sri into a free register that becomes
  the word's (no moves); the state added back, each group of four words
  transposed into the blocks (trn1 and trn2 on .4s then .2d), xored with
  src, stored. The instruction clobbers v0 to v7 and v16 to v31 (never
  v8 to v15, whose low halves a callee keeps). compiler/macho encodes
  shl and sri by an immediate, rev32 .8h, dup .4s from a lane, trn1 and
  trn2 (words checked against the system assembler).
- LLVM (compiler/llvm call.xo chacha4): the same in <4 x i32> vector IR,
  rotations with llvm.fshl, the transposes as shufflevector.
- chacha.xo's xor_stream writes four blocks at a time straight into the
  output string's room (no per word push), then the rest a block at a
  time as before.

## Consequences

- Bulk ChaCha20 (2,000 x 16 KB, Mac arm64 instructions): native 837 to
  197 M (-76%), LLVM 881 to 192 M (-78%); output identical. Poly1305
  stays scalar (a separate item).
- Golden chacha_blocks4: every length class around 256 (0 to 4101 bytes)
  at two counters, as a SHA-256 of the output, against the Go backend's
  output, which is Go's own ChaCha20.
- A new intrinsic the compiler's own code reaches (xo includes std's
  TLS) must not be mapped in a build whose backends cannot lower it:
  gotchas/intrinsic-mapped-before-lowered.md.

## Addendum 2026-10-22: one loop over the record (cpu.chacha_stream4)

Xo Lang 3's bench/perf/chacha put ChaCha20 alone at 1.23x Go's
chacha_arm64.s on linux/arm64. The kernel's rounds were already Go's
(rev32, tbl for the 8 bit rotation, shl and sri), but chacha.xo called it
once per 256 bytes and stored the four counters as words before each
call. cpu.chacha_stream4(dst, src, st, n) runs the kernel as one loop
over n bytes (a multiple of 256), the counters at st advanced by 4 with
a vector add (v31 the step, so 6 free registers instead of 7) and stored
back; compiler/ssa a64chacha.xo generates the lines for both arm64
lowerings (the native emitter, LLVM inline asm), and rt.chacha_blocks4
uses the same generator unchanged. The portable body loops over
chacha_blocks4. Docker linux/arm64, `xo bench --ab --rounds=10`: xor
0.888 of main (0.880 to 0.892), 1.13x Go's time before and 1.005x
after; seal 0.919 of main. On the Mac the instructions fall 4.3% and
the time does not change (main was already even with Go there).

An eight block kernel needs 32 state registers of the 24 a call may
clobber; the next step past Go is OpenSSL's mix of NEON and scalar
blocks (chacha-armv8.pl: four NEON blocks with two in general purpose
registers), measured with the same driver.

## Addendum 2026-12-04: AVX-512VL's rotations for a small message (cpu.chacha_blocks2_vl)

Task #1090 (owner decision #549; ceiling in task #1076's notes: a C
model of the two block kernel ran 111.8 ns against 133.5 with SSE's
rotations on the linux/amd64 host's Zen 5). A small ChaCha20-Poly1305
message takes chacha.xo's small4 with two lanes, cpu.chacha_blocks2,
whose rounds are a latency chain: SSSE3 rotates by 16 and 8 with one
pshufb and by 12 and 7 with a shift, a shift and an or.

- cpu.HW_AVX512VL (65536): CPUID.7 EBX bits 16 (AVX-512F) and 31
  (AVX-512VL), with OSXSAVE and AVX, and XCR0's SSE, AVX, opmask and ZMM
  states (`xgetbv0() & 0xe6 == 0xe6`), as Go's X86.HasAVX512VL.
- cpu.chacha_blocks2_vl: chacha_blocks2 with `vprold $r` (EVEX, xmm)
  for every rotation (compiler/ssa x86chacha.xo chacha2_vl_x86_lines,
  for the native emitter and LLVM's inline asm; compiler/macho
  enc_amd64.xo encodes vprold, checked against Apple clang 21's bytes).
  chacha.xo calls it when cpu.hw() has the bit and chacha_blocks2
  otherwise; TestX86SIMDGated lists it under HW_AVX512VL. Other targets
  lower nothing: its body is chacha_blocks2's portable one.
- The four block kernel (chacha_stream4) is throughput bound and keeps
  SSSE3: its rotations are not on the critical path.
- Checks: cpu_test.xo compares chacha_blocks2_vl with chacha_blocks2 on
  7 states, in place and not, on the linux/amd64 host (which has
  AVX-512VL) with the amd64 and LLVM backends; the chacha module's tests
  there. The fallback is the SSSE3 kernel main ran before.
- Timing: `xo bench --ab` on the linux/amd64 host (Zen 5, AVX-512VL), bench/perf/aead chacha_small 4 (four times the workload), 6 rounds, 5569b30210 to this change: wall 314.1 to 279.6 ms, 0.89 (95%: 0.883 to 0.891), better; cpu 0.893 (0.884 to 0.894), better

## Alternatives

- (a) An integer-lane SLP stage (4 x 32 bit add, eor, rotate) for
  ChaCha, SHA-256, and Poly1305 limbs: general, but multi-day; measure
  SHA-256 and Poly1305's gain first (the lead's condition).
- A source restructure (four blocks per iteration in scalar Xo): more
  instruction level parallelism only, no vectors.
