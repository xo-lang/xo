# 0779: An opt-in RVA22U64 level for linux/riscv64

Status: Accepted as written (owner, 2026-12-02, xw ask #593, decision
#594: opt-in XO_RISCV64=rva22u64, default rva20u64). Was: Proposed (Xo
Lang 1, 2026-12-02, task #1174; owner decision #592 asked for this ADR
before the native backend resumes).

## Context

linux/riscv64 builds with the LLVM backend for RV64GC (decision 0571:
`-march=rv64gc -mabi=lp64d`, the level Debian, Ubuntu and Go's default
`GORISCV64=rva20u64` assume). Task #643 measured LLVM riscv64 against
LLVM arm64 under qemu (bench/results/riscv64-llvm-vs-arm64-2026-12-02.md,
ADR 0645 Evidence): json runs 1.66x arm64's instructions. About a third
of that gap was the runtime's word reads, which LLVM split into bytes;
task #1173 fixes that with an address test (one `ld` or `sd` when
aligned). The rest is the baseline's width:

- no Zba: no `sh1add` to `sh3add` or `add.uw`, so each indexed load is
  `slli`, `add`, `ld` where arm64 has one `ldr x, [base, idx, lsl 3]`;
- no Zbb: no `ctz`, `clz`, `cpop`, `rev8`, `andn`, `orn`, `min`, `max`,
  `rol`, `ror`, `sext.b`, `zext.h`, so the SWAR scanners (json, text,
  bytes) count trailing zeros with a loop or a multiply-and-table, and
  rotates in hashes and digests (sha256 is digest's 6.6x) are three
  instructions.

RVA22U64 is the RISC-V profile most boards shipped since 2024 implement
(the SpacemiT K1 and M1 of the Milk-V Jupiter that ADR 0645 names; the
T-Head TH1520 of the Lichee Pi 4A lacks standard Zba and Zbb, per 0645;
other boards unverified here). It adds Zba,
Zbb, Zbs, Zicbom/Zicboz/Zicbop, Zfhmin, Zkt, Zihintpause and Zicclsm
(misaligned loads and stores work, though they need not be fast).
Go offers the same choice as `GORISCV64=rva20u64|rva22u64` (default
rva20u64). No Xo target has a CPU level option today (ADR 0645, Evidence),
so this ADR also sets the pattern for one.

## Decision (proposed)

1. **The variable.** `XO_RISCV64=rva20u64|rva22u64`, Go's names and
   values; unset is rva20u64 (RV64GC, today's code). It applies only
   when the target is linux/riscv64 and is ignored otherwise. Any other
   value is a usage error (exit 2) that names the two levels.
2. **LLVM backend.** rva22u64 passes `-march=rva22u64` (clang's profile
   name) in place of `-march=rv64gc` in llvm_cross_flags
   (compiler/xo/clang.xo). clang_target_attrs reads the target features
   from clang's own `-###`, so every attribute group then carries
   `+zba,+zbb,+zbs,...` with no list of ours to keep current. LLVM picks
   the instructions; `Int.trailing_zeros`, `leading_zeros` and
   `ones_count` already lower to `llvm.cttz`, `llvm.ctlz` and
   `llvm.ctpop` (rt.ctz, rt.clz, rt.popcount in compiler/llvm/call.xo),
   which become single instructions at this level.
3. **Alignment.** Zicclsm makes a misaligned access legal, not fast, and
   LLVM does not assume fast misaligned access for rva22u64 (no
   `+unaligned-scalar-mem`; to confirm in Plan 3). Task #1173's address test stays at both
   levels.
4. **Native backend (ADR 0645).** When the native backend lands it reads
   the same variable: Zba's `shNadd` and `add.uw` for indexing, Zbb for
   the intrinsics, as 0645 Plan 2 already describes. Its encoder's
   oracle adds `+zba,+zbb` to llvm-mc's `-mattr` for those forms.
5. **Cache keys.** The level joins the backend cache key and the binary
   cache key whenever the target is linux/riscv64 (as the instruction
   selector did in d4e8220cf), and `XO_RISCV64` is listed in the
   codegen inputs (`TestCodegenInputsClassified`).
6. **A clear failure on an older CPU.** An rva22u64 program checks at
   start, before main, that the CPU has Zba and Zbb (the
   `riscv_hwprobe` syscall, key IMA_EXT_0, bits ZBA and ZBB; Linux 6.4
   or later, else the check passes and trusts the builder). Without
   them it writes "this program was built for XO_RISCV64=rva22u64; this
   CPU lacks Zba or Zbb" to stderr and exits 2, instead of a SIGILL
   somewhere later. Go does the same for GOAMD64 levels.
7. **No runtime dispatch** in generated code. The runtime may later
   pick a few hot routines (the SWAR scanners, memmove) by
   `riscv_hwprobe` at rva20u64; that is its own task, not this ADR.
8. **Releases.** No prebuilt xo for riscv64 exists (0571), so nothing
   ships at the new level. The default stays rva20u64 until the owner
   moves it, which would be its own ADR.

## Plan

1. `XO_RISCV64` read and checked in compiler/xo, passed to
   llvm_cross_flags; cache keys; TestCodegenInputsClassified.
   Test: `xo asm --backend=llvm --targets=linux/riscv64` with
   `XO_RISCV64=rva22u64` shows `+zbb` in the attribute groups (a
   test/codegen key cannot set the variable, so it is a Go test in
   internal/llvm or a compiler/cli unit test).
2. The start check (std/native's riscv64 start path; llrt for LLVM)
   with a test under `qemu-riscv64 -cpu rv64` (no Zba/Zbb: exits 2
   with the message) and `-cpu rva22u64` (runs).
   Steps 1 and 2 done (task #1178, 2026-12-02): riscv64_level in
   compiler/xo/clang.xo picks `-march=rva22u64` in llvm_cross_flags (in
   lk.flags, so the binary key, and in each split object's key); the
   check is ssa.rva22_check at the top of the riscv64 `_start`
   (riscv_hwprobe key 4, bits 3 and 4), the LLVM IR's module asm, so
   content keyed; with the C library (XO_NOLIBC=0, no _start of Xo's)
   the same code is a function in .preinit_array
   (ssa.rva22_check_preinit). The native riscv64 backend builds RV64GC code at both
   levels with no check until it emits Zba and Zbb. Tests: the
   compiler/xo and compiler/ssa unit tests, and TestRiscv64Level
   (internal/llvm, on a host with /work/riscv64): +zbb by level, the two
   binaries differ, exit 2 under `-cpu rv64,zba=false,zbb=false` and
   runs under `-cpu rva22u64`.
3. Evidence: the riscv64 LLVM goldens that need no network under
   `qemu-riscv64 -cpu rva22u64`, and the bench/perf instruction counts
   of #643 at both levels (host 2, not the timing host; instructions,
   not time) in a bench/results file. Spec and toolchain.md updated;
   CHANGELOG line.
   Step 3 done (task #1178, 2026-12-03,
   bench/results/riscv64-rva22u64-2026-12-03.md): over the 71 bench/perf
   workloads rva22u64 runs 0.957 of rva20u64's instructions (sha256_big
   0.574, text rune_count 0.696), with .text 1 to 4% smaller; portable
   u64 (1.190), arith8 (1.130) and digest pbkdf2 (1.076) run more, not
   yet explained. 993 of 1008 LLVM goldens pass at rva22u64, 992 at
   rva20u64; the 15 failing at both are environment or target gaps. Run
   on host 4, not host 2 (the lead's), since counts do not depend on load.

## Consequences

- riscv64 users with an RVA22 board get shorter code for indexing,
  bit scans and rotates with one variable, as Go users do; the default
  and every existing binary are unchanged.
- One more build input to test: the riscv64 golden tier runs at the
  default level only; the rva22u64 level gets a smaller sample (the
  scanners, digest, json) in the 12-hour full tier.
- The pattern (an `XO_ARCH` level variable, a start check, cache keys)
  is there for a later amd64 level (x86-64-v3) if one is wanted; this
  ADR does not add one.

## Alternatives

- **rva22u64 as the default.** Shorter code for most new boards, but it
  excludes RV64GC-only boards still sold (the TH1520, per 0645), and
  Debian's and Go's defaults are rva20u64. Left
  for a later ADR once the evidence and the boards in use are known.
- **A per-CPU `-mcpu` option.** Finer than a profile but not portable
  between boards, and Go has no equivalent; profiles are what
  distributions target.
- **A build flag (`--riscv64=`) or an xo.mod field instead of a
  variable.** A flag would have to be passed to every command that
  builds (build, run, test, asm); an environment variable reaches all
  of them, as GORISCV64 does. A module field would bind a library's
  users to a level. A flag can be added later as a spelling of the
  same setting.
- **Runtime dispatch in generated code.** Keeps one binary for both
  levels but costs a branch or an indirect call at each use; only a few
  hot runtime routines are worth it (Decision 7).
- **Do nothing beyond #1173.** The remaining json gap is mostly
  indexing and scans that Zba and Zbb shorten; without a level, the
  native backend (0645) would also be limited to RV64GC.
