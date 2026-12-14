# Native riscv64 backend, ADR 0645 stage 3, 2026-12-14

Task #2180 (owner decision on ask #881, option B). Xo Lang 1. Everything
below runs linux/riscv64 binaries built by `--backend=riscv64` under
qemu-user 10 (qemu-riscv64, /work/riscv64 from scripts/riscv64-toolchain.sh)
on the linux/arm64 offload hosts. Pass/fail only: no timing.

## Std modules

`xo test --backend=riscv64 --targets=linux/riscv64 --std-module=M` with
XO_TEST_EXEC running the test binary under qemu, for every module with
_test.xo files (std/, std/native/, std/native/llrt/: 181). A failing
module is tested again with --backend=llvm.

- Run 1 (271aa5f67c): 0 of 181 ran: `xo test --backend=riscv64` linked
  the test binary and stopped at "-o names the file". Fixed in
  35d9b65ca6 (devgoldens TestXoTestRiscv64RunsBinary).
- Run 2 (35d9b65ca6, host 2, 824 s): 170 of 181 pass. The 11 others:
  ten module names that are both std/NAME and native/NAME, which the
  run named bare (ambiguous: nothing ran, on either backend), and
  brotli, whose quality 11 encode test ran past the default 1 minute of
  CPU time under qemu (LLVM's brotli times out on 7 tests the same way).
- Run 3 (the 11 as std/NAME, --timeout=10m for qemu's CPU time, 35d9b65ca6,
  host 2, 300 s): 11 of 11 pass (brotli 32 passed).
- Together: 181 of 181 std modules pass on native riscv64 under qemu.
  Tests that need clock, net or rand skip without --real, as in the
  std module tests elsewhere (std/http and std/tls run none here).

## Corpora

internal/stdtest's 234 corpora (TestStdCorpora's `xo test DIR`), on
35d9b65ca6, host 2: 234 of 234 pass, 21,353 tests. Eight corpora run
no test without --real (clock, net or rand), as TestStdCorpora runs them.

## Progen

TestProgenAmd64Dump's programs, 250 per kind, built with --backend=riscv64
and run under qemu, compared with the arm64 reference by
TestProgenAmd64Compare:

- Run 1 (271aa5f67c, host 2): compile 0 of 250 diverge, defer 0 of 250;
  arith: 3 programs did not build (seeds 98, 140, 168: `cmn $u0, #k;
  fcsel`, a Float select on an Int compared with a small negative
  constant, untranslated). Fixed in 6426766007 (rv_test.xo).
- Run 2 (6426766007, host 2): every program builds, and 0 of 250 diverge
  in each kind (compile, arith, defer): 750 of 750 match.

## Fixed point

xo built with --backend=riscv64 for linux/riscv64 (s1), s1 under qemu
building s2, s2 building s3; s2 and s3 compared byte for byte (scripts as in
riscv64-tier.sh's fixed point, 6426766007, host 2, 18 CPUs):

- s1: 263 s (native build on the host), 94,831,592 bytes, sha256
  bbbd52746819e4f8, `xo version`: xo 0.61.0 linux/riscv64.
- s2 (s1 under qemu): 3,513 s, 94,831,592 bytes, sha256 bbbd52746819e4f8.
- s3 (s2 under qemu): 3,443 s, 94,831,592 bytes, sha256 bbbd52746819e4f8.
- s1 == s2 == s3: the native riscv64 xo reaches a fixed point. (The
  times are qemu-user times on an arm64 host, not riscv64 speed.)

## Fixes found by stage 3

- 35d9b65ca6: xo test --backend=riscv64 runs its tests.
- 6426766007: cmn with an immediate before fcsel.
- 610bc10fc1 (task #2172, before stage 3): the 32 bit byte reverse.

## Result

Stage 3 passes: 181 of 181 std modules, 234 of 234 corpora, 750 of 750
progen programs and the fixed point on native riscv64 under qemu. The
default switch for linux/riscv64 (ADR 0645 stage 4) waits for the owner
(xw decision #883).
