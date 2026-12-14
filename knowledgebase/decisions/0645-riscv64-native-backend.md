# 0645: A native linux/riscv64 backend

Status: Accepted; the default backend for linux/riscv64 since 2026-12-14
(owner, xw decision #889, after stage 3 and the native against LLVM
numbers in bench/results/riscv64-native-vs-llvm-2026-12-14.md).
Was: Accepted (owner, 2026-12-02, xw #591: native riscv64, after 2
LLVM tasks, aligned rt.mem_load and the RVA22U64 ADR; recorded by Xo
Lang 1 through the lead). Was: Proposed (Xo Lang 1, 2026-12-02, task #643: the evidence and a
recommendation are under Evidence; the owner decides). Was: On hold
(owner, 2026-11-15: std Proven first). linux/riscv64 stays on
`--backend=llvm` (decision 0571) until the owner decides; stage 2's work
in progress is the branch `wip/lang1-rv2` (see Progress).
Was: Proposed (Xo Lang 1, 2026-11-15; owner priority through the lead,
2026-11-15: "a native linux/riscv64 backend is next"). Supersedes
Decision 2 of 0571 (no native backend at first) once accepted. The
owner's features-first rule applies: land the backend broadly, then the
evidence.

## Context

linux/riscv64 builds today only with `--backend=llvm` (decision 0571,
stages 1 to 3 done by 2026-11-10): every LLVM golden that needs no
network and std's 60 test modules pass under qemu-user on offload host
2. Every riscv64 build therefore needs clang, a glibc sysroot and
clang's build times, while arm64 and x86-64 build with Xo's own
backend, assemblers and linkers (decisions 0182, 0243, 0254, 0270).

What the native backends look like on main (2026-11-15):

| Part | Where | Lines | riscv64 |
|---|---|---|---|
| Shared front half: MIR as arm64 assembly templates over virtual registers, isel, calls, closures, rc, byref, inline, the MIR passes | compiler/arm64 (isel.xo 4,564, calls, closures, ...) | | shared, as x86 shares it |
| x86-64: the retarget pass (arm64 templates rewritten as x86), emission, runtime intrinsics, Windows | compiler/arm64 x86.xo 3,411, x86emit.xo 2,391, x86rt.xo 630, x86win.xo | about 7,000 | the shape to copy |
| Register allocation (linear scan over register classes) | compiler/arm64 regalloc.xo 1,636 | | riscv64's register sets |
| Encoders: text to bytes (decision 0274 kept the text interface) | compiler/macho enc.xo 556 (arm64), enc_amd64.xo 1,663, asm_amd64.xo 655 | | a new enc_riscv64.xo |
| ELF writer and linker: static and dynamic, GOT, TLS, islands | compiler/macho elf.xo, elflink.xo 2,661 (machines 183 and 62) | | machine 243 and its relocations |
| LLVM port: triple, ecall glue, the context switch, the preemption stub, the riscv64 unwinder step, sigcontext offsets, want_linux_riscv64.txt | 0571 | | the reference for every runtime detail |

RISC-V is closer to arm64 than x86 is: a load/store machine with three
operand instructions and 32 integer registers. Retargeting arm64
templates to riscv64 needs no two-operand rewrite. The differences that
cost work are:

- No condition flags. arm64's `cmp` with `b.cond`, `cset` and `csel`,
  and the `adds`/`adc` carry chains, become compare-and-branch
  (`beq`, `blt`, `bltu` and their inverses), `slt`/`sltu`/`seqz`/`snez`,
  and branches (or Zicond's `czero`, where present) for a select. Carry
  chains become `sltu` sequences, which stay constant time.
- Small immediates. ALU and load/store immediates are 12-bit signed;
  constants are built with `lui`, `addi` and shifts (or a constant pool).
  arm64's `movz`/`movk` sequences and its 9-bit and scaled 12-bit offsets
  map onto other limits.
- Addressing modes. Only base plus a 12-bit offset: no register plus
  register, no scaled index (except Zba's `sh1add` to `sh3add`), and no
  pre- or post-index. arm64's `ldp`/`stp` pairs become two instructions.
- Branch ranges. A conditional branch reaches about ±4 KiB and `jal`
  about ±1 MiB. Far branches need relaxation (an inverted branch around
  a `jal`), as arm64's far_tests_l handles `tbz`'s ±32 KiB. Calls use
  `auipc` plus `jalr` (R_RISCV_CALL_PLT) when the target may be far.
- Misaligned access. The ISA allows it, but many cores trap and emulate
  it in the kernel at about 100x the cost (Linux reports this through
  `riscv_hwprobe`). arm64 code, and std's word-at-a-time scans, assume
  cheap unaligned loads. The retarget must keep emitted accesses
  aligned, and std's word-at-a-time paths need an aligned form or a
  byte loop on riscv64.
- Division. Division by zero returns all ones and does not trap.
  Native arm64 already checks explicitly (`sdiv` returns 0), so this
  only means keeping the check.

## Decision (proposed)

1. **A third native target in compiler/arm64**, as x86 was added (0254
   stage 2a): riscv64 shares the front half and adds a pass `rv_retarget`
   between shrink_split and regalloc. The pass rewrites each arm64
   template as RV64 instructions. The shapes a text rewrite cannot carry
   (exclusive loads and stores, thread locals, the NEON byte searches,
   popcount, the crypto intrinsics, flag-based selects and carry chains)
   are emitted for riscv64 directly by the front half, under the target
   test. The files are rv.xo (retarget), rvemit.xo (frames, spills,
   parallel moves, branches, calls, fault stubs, CFI) and rvrt.xo (the
   rt.* intrinsics). `G` gains the riscv64 ISA, and `--backend=riscv64`
   calls the same generate entry. The 0254 stage 2b split (compiler/mir
   shared) stays separate and is not a prerequisite.

2. **Encoder: RV64GC, in compiler/macho enc_riscv64.xo**, from the text
   the emitter writes (GNU syntax), as enc.xo does for arm64.
   - Base: RV64I, M, A, F, D, Zicsr, Zifencei. That is "G", which Debian
     and Ubuntu (and Go's default `GORISCV64=rva20u64`) assume.
   - Compressed (C): the encoder emits the 16-bit form whenever the
     operands fit, as llvm-mc does with `+c`. This saves about a quarter
     of the code size. It comes in its own stage (Plan 4), because it
     makes instruction sizes variable, so branch sizing then iterates as
     amd64's jump padding does (0398).
   - Zba, Zbb (and later Zicond, Zbs, V): not in the baseline. A target
     level, `XO_RISCV64=rva20u64|rva22u64` (Go's GORISCV64 names; default
     rva20u64), lets codegen use Zba (`sh1add` to `sh3add`, `add.uw`)
     for indexing and Zbb (`clz`, `ctz`, `cpop`, `rev8`, `andn`, `orn`,
     `min`/`max`, `sext.b`/`.h`, `zext.h`, `rol`/`ror`) for the intrinsics
     that need them. There is no runtime dispatch in generated code; the
     runtime may dispatch a few hot routines on `riscv_hwprobe`. The
     level joins the binary and back-end cache keys, as the instruction
     selector did in d4e8220cf.
   - Oracle: every form must encode to llvm-mc's bytes
     (`-triple=riscv64 -mattr=+m,+a,+f,+d,+c -riscv-no-aliases`, with
     relaxation off). The text must also assemble with
     `clang -c --target=riscv64-unknown-linux-gnu -mno-relax` to the same
     bytes, which is the encoder's golden test (0254's interface rule:
     the encoder accepts exactly the emitter's subset, with an error for
     anything else).
   - No linker relaxation. Xo never emits R_RISCV_RELAX, so label
     differences inside a section resolve at assembly time and need no
     R_RISCV_ADD/SUB pairs (DWARF and `.eh_frame` included).

3. **Register allocation and the ABI: LP64D**, for Xo's own calls as
   well as C calls (`use c`), so one convention serves debuggers,
   profilers and the C boundary.
   - Arguments and results: a0 to a7 (and fa0 to fa7 for floats).
   - Caller saved: t0 to t6, a0 to a7; ft0 to ft11, fa0 to fa7.
   - Callee saved: s1 to s11, fs0 to fs11.
   - Fixed: s0 is the frame pointer (kept, for XO_PROF and the fault
     walk, as x29 on arm64); ra, sp; gp is unused (no gp relaxation);
     tp is the thread pointer.
   - Scratch: t5 and t6, as x16 and x17 are arm64's; t0 holds the
     `auipc`/`jalr` call scratch.
   - regalloc.xo gains the riscv64 class tables, as it did x86's.
   - 0151's by-address rule for structs of 256 bytes and up carries
     over. Within Xo code, the aggregate passing that d4e8220cf had to
     work around in LLVM does not arise: the native backend owns both
     sides of every call.

4. **ELF: the elflink and elf writers gain machine 243 (EM_RISCV).**
   - e_flags: EF_RISCV_RVC (once C is on) and
     EF_RISCV_FLOAT_ABI_DOUBLE (0x5 together).
   - Relocations: R_RISCV_64; R_RISCV_BRANCH and R_RISCV_JAL; R_RISCV_CALL_PLT;
     R_RISCV_PCREL_HI20 with PCREL_LO12_I and PCREL_LO12_S (the LO12
     relocation points at its HI20's label, a pairing no other target
     has); R_RISCV_GOT_HI20 for dynamic data; R_RISCV_TPREL_HI20,
     TPREL_LO12_I, TPREL_LO12_S and TPREL_ADD (local exec TLS, as 0571's
     test binaries needed initial exec in PIE: TLS_GOT_HI20); and, with
     C, R_RISCV_RVC_BRANCH and R_RISCV_RVC_JUMP.
   - Static mode (0243) and dynamic glibc linking with the interpreter
     /lib/ld-linux-riscv64-lp64d.so.1, PLT and GOT.
   - Branch islands: elflink's islands (elflink_islands_test) carry over
     for `jal`'s ±1 MiB across parts.
   - Debug information and CFI: DWARF register numbers per the RISC-V
     psABI (x0 to x31 are 0 to 31, f0 to f31 are 32 to 63).

5. **Atomics, the memory model and the fiber switch.**
   - Atomics use the A extension, which RV64GC always has: `amoadd.d`,
     `amoswap.d`, `amoor.d`/`amoand.d` with `.aq`/`.rl`/`.aqrl`, and
     `lr.d`/`sc.d` loops for compare-and-swap, per the RISC-V ISA
     manual's mapping of the C11 orders. Plain acquire loads and release
     stores use the fence mapping (`ld; fence r,rw` and `fence rw,w; sd`).
     arm64's `ldar`/`stlr`/`ldaxr`/`stlxr` templates map one to one.
   - Fiber switch (rvrt.xo): save and restore ra, sp, s0 to s11 and fs0
     to fs11. Reference: the LLVM port's switch asm (0571; Go's
     runtime/asm_riscv64.s gogo).
   - Async preemption (0318): the SIGURG handler reads sigcontext at 176
     (the pc, then x1 to x31), which 0571 already lands in pool.xo. The
     stub saves every caller saved integer and float register (Go's
     preempt_riscv64.s).
   - Unwinding: the s0/ra frame walk at fp-16/fp-8 that unwind.xo
     already has for LLVM riscv64.
   - System calls: `ecall`, the number in a7 (the asm-generic table, with
     0571's exceptions such as renameat2), as the LLVM port does.
   - RVWMO is weaker than TSO and close to arm64's model. The runtime's
     orders were made right on arm64, but qemu's TCG runs memory more
     strongly ordered than hardware does, so ordering bugs show only on
     real hardware (point 7).

6. **The LLVM build is the reference.**
   - Every native riscv64 golden's output must equal the LLVM riscv64
     build's, which is want_linux_riscv64.txt where 0571 added one,
     else want.txt.
   - progen differentials run native riscv64 against LLVM riscv64,
     both under qemu.
   - For speed, LLVM riscv64 at -O2 is the comparison, as LLVM is for
     arm64.
   - riscv64's own asm pattern tests (`test/codegen` `--backend=riscv64`)
     guard the templates.
   - The arm64 and amd64 output stay byte identical: TestGoldenAsm and
     the fixed point pass on every change to the shared front half,
     0254's gate.

7. **The test host.**
   - Pass/fail: qemu-user on offload host 2 (lane pass2), installed by
     scripts/riscv64-toolchain.sh under /work/riscv64 (0571; offload.md
     "linux/riscv64 under qemu-user"). This needs no new setup. The Mac
     cross-builds (native riscv64 needs no sysroot for static programs),
     and a riscv-run.sh in the shape of amd64-run.sh runs the goldens on
     host 2.
   - Instruction counts: qemu's TCG plugin `libinsn.so` counts guest
     instructions deterministically. This is the callgrind analogue for
     a codegen-only claim (native against LLVM), allowed by the
     measuring rules for codegen changes. It is not wall time.
   - Wall time and ordering: there is no riscv64 hardware on any offload
     host (offload.md: host 1 and host 2 are linux/arm64, the amd64 host
     runs FreeBSD and Windows guests). `--ab` wall claims and the
     weak-memory soak need a real machine. Options, for the owner to
     pick:
     - Rent: Scaleway Elastic Metal RV1 (EM-RV1-C4M16S128-A: T-Head
       TH1520, 4 C910 cores at 1.85 GHz, RV64GC with T-Head's own
       extensions and no standard Zba/Zbb, 16 GB, 128 GB, 100 Mb/s).
       Cost: 15.99 EUR a month or 0.042 EUR an hour, excluding VAT, with
       no setup fee (Scaleway Labs' EM-RV1 page, checked 2026-11-15; the
       price is unchanged since the 2024 launch). It is sold as an
       evaluation machine, and is the only riscv64 bare metal rented by
       the hour that we know of; AWS, GCP and Azure offer none. It suits
       RV64GC (rva20u64) timing, not the rva22u64 level.
     - Buy: a Milk-V Jupiter (SpacemiT K1 or M1: 8 cores, RVA22 with
       V 1.0; mini-ITX). Cost: about 60 USD for the 4 GB K1 and about
       115 USD for the 16 GB M1 (2024 to 2025 reports; marketplace
       listings run up to 259 USD), plus a power supply and storage. It
       joins the owner's network as a third offload host.
     - Buy: a Banana Pi BPI-F3 (the same K1 SoC as a board). Cost: about
       74 to 89 USD for 4 GB/16 GB, and up to 230 USD for 16 GB/128 GB at
       some sellers. The 4 GB model is listed end-of-life at one EU
       shop. It is slower to set up than the Jupiter (eMMC, no ITX case).
     - The K1 boards cover both levels (rva20u64 and rva22u64, Zba/Zbb
       and V 1.0), and the EM-RV1 covers rva20u64 only. For timing alone,
       a 16 GB K1/M1 board is the better fit; the EM-RV1 costs nothing up
       front and nothing to keep on the owner's network.
     - Without either, the backend lands on qemu evidence (goldens, fixed
       point, instruction counts) and the wall `--ab` waits for hardware,
       listed as an open item.

## Plan (features first, then the evidence)

1. **Encoder and ELF.**
   - enc_riscv64.xo covers RV64IMAFD, Zicsr and Zifencei, in 4-byte
     forms only, with llvm-mc goldens for every form.
   - elflink and elf handle machine 243 with the relocations above, in
     static and dynamic modes.
   - Done when a hand-written assembly hello world, assembled and linked
     by Xo, runs under qemu, and clang's object of the same text is byte
     equal.
2. **Code generation.**
   - rv.xo retarget, rvemit.xo, rvrt.xo; regalloc's riscv64 sets;
     LP64D calls; frames and CFI; fault stubs; atomics; the fiber switch;
     thread locals; preemption.
   - `--backend=riscv64` for linux/riscv64 (`--targets=linux/riscv64`
     cross-builds from any host).
   - Done when the internal/arm64 goldens pass under qemu, with a list of
     the rest.
3. **Broad.**
   - Every golden, std's tests through XO_TEST_EXEC, the corpora, the
     amd64 and arm64 identity gates, and progen differentials against
     LLVM riscv64.
   - The self build cross-built: xo built natively for linux/riscv64,
     run under qemu, builds compiler/xo twice, and s2 and s3 are
     identical (the fixed point, slow under TCG but pass/fail).
   - riscv64 becomes the default backend for linux/riscv64 in its own
     change, as 0270 did for amd64.
4. **Size and level.** The C extension (variable sizes, branch sizing
   iterated); the `XO_RISCV64=rva22u64` level with Zba and Zbb; std's
   aligned word-at-a-time forms.
   - As built, stage 4a (2026-12-14, task #2219): the assembler writes
     the 16 bit form of every instruction with no label fixup
     (compiler/macho enc_rvc.xo `rvc_compress`, checked against llvm-mc
     `+c` over 9,019 operand edges in rvc_table_test.xo, generated by
     scripts/rvc-table.py); code sections keep each word's byte offset
     and size, alignment pads with c.nop, objects and executables carry
     EF_RISCV_RVC and the `c`, `zca` and `zcd` arch attributes.
     bench/perf/text's .text: 1,047,612 to 830,158 bytes (0.792).
   - Stage 4b (same push): beqz, bnez and j to a label of their own
     section are c.beqz, c.bnez and c.j while in reach. The assembler
     records code offsets as word indexes while parsing and lays the
     code out once at the end (asm_riscv64.xo rv_layout: short forms
     out of reach grow until none does, alignment pads sized, symbols,
     sizes and CFI rows remapped), so sizing costs no second parse (a
     re-parse per round, as amd64's branch rounds do, took the build of
     bench/perf/text from 0.75 s to 1.43 s; the in-place layout 0.80 s).
     .text 799,114 bytes (0.763 of 4 byte code); the four object
     oracles in asm_riscv64_test.xo are clang's `+c` bytes.
   - Calls (task #2219, the next push): a `call` or `tail` to a function
     of its own section within 1 MiB is one jal (global or not: riscv64
     builds no shared objects, so nothing preempts it), which LLVM gets
     from the linker's relaxation and Xo from rv_layout (it grows to
     auipc and jalr out of reach or for a target elsewhere, which keeps
     its R_RISCV_CALL_PLT). .text 743,270 bytes (0.709); the build of
     bench/perf/text 0.80 s to 0.89 s.
5. **Evidence.**
   - The goldens, the cross-built fixed point, and qemu instruction
     counts against LLVM riscv64 (-O2) on bench/perf, recorded in
     bench/results.
   - `--ab` of wall time against LLVM on real hardware when the owner
     provides it, plus the weak-memory soak (the concurrency goldens
     looped) there.
   - __text size against LLVM riscv64.
   - A seed for linux/riscv64 when the owner wants xo itself to run
     there (0216).

## Progress

- Stage 1 (Xo Lang 1, 2026-11-15): done. enc_riscv64.xo encodes 595 forms to
  llvm-mc 23.1.3's bytes (enc_riscv64_test.xo, from scripts/rv64-enc-goldens.py). `li`
  follows LLVM's RISCVMatInt. assemble_elf_rv64 writes LLVM's object: `.riscv.attributes`,
  the ISA named on the first `$x`, `.L0 ` FDE begin symbols, and calls to a local function
  of the same section resolved. clang's object of four test sources is byte equal
  ("riscv64 objects are clang's, byte for byte"). elflink links them static and with
  glibc 2.27, and under qemu-riscv64 on host 2 they print `hello` and `hello from
  riscv64` (gotchas/riscv64-host-tools.md).
- Stage 2 (Xo Lang 1, 2026-11-15): in progress when the work was put on hold,
  unpushed to main, on the branch `wip/lang1-rv2` (92b5307df). `--backend=riscv64`
  runs the arm64 MIR through rv_retarget (compiler/arm64/rv.xo: integer, float,
  compare, branch and fault templates), rvemit.xo (frames, CFI, LP64D calls, tail
  calls, switch tables, landing pads with GCC call site tables) and rvrt.xo (RC
  helpers, trampolines, scheduler switch, TLS, entry, exports, rt's byte intrinsics
  as unrolled byte loads); `XO_RV_REPORT=all` lists the templates not yet
  translated. Hello: 6459 untranslated templates down to 5 (`frintz`, and the
  `fcmp a, a; fccmp vc` branch), and its assembly assembles with assemble_elf_rv64
  (branch relaxation by re-assembly rounds) to a 1,381,832 byte object. Next: those
  5, then link through elflink and run hello under qemu-riscv64 on host 2; confirm
  the frcsr and fscsr words with llvm-mc; check LLVM's riscv64 output is unchanged
  by moving its switch and unwind bodies into compiler/ssa.
- Stage 2 resumed (Xo Lang 1, 2026-12-02, task #1175, owner decision #592):
  rebased on main; the rest of the templates translated (float constants,
  `extr`, the `fcmp a, a; fccmp vc` Float order as branch and select, `fcsel`,
  `tst`/`cmn` selects, float fields through `fld`/`fsd`), and t3/t4 reserved
  for spill reloads. Hello and bench/perf/json: 0 untranslated templates;
  their objects (1,805,216 and 2,172,856 bytes) link static through elflink
  (a static link takes a weak undefined symbol's address, the sanitizer
  hooks' `lla`, as 0) and `xo build --backend=riscv64 --targets=linux/riscv64
  -o FILE` writes the executable. Under qemu-riscv64 10.0.13 on host 4 (host 2
  down, 2026-12-02): hello prints `hello` (stdout md5 5d41402a, as the
  darwin/arm64 build's) and json `small 946556621`, the darwin/arm64 build's
  checksum (the last field is its time). Next: the output goldens under qemu,
  then the frcsr/fscsr words and LLVM's unchanged riscv64 output.
- Stage 2 follow-up (Xo Lang 1, 2026-12-03, task #1175): the `frcsr` and
  `fscsr` words are llvm-mc's. Stage 2 had added `frcsr t0` and `fscsr t0`
  to the encoder's table by hand. scripts/rv64-enc-goldens.py now lists them
  and `fscsr a0`, and the table was regenerated with llvm-mc 23.1.3 on a
  linux/arm64 host. The words are unchanged (0x003022f3, 0x00329073), and
  `fscsr a0` is 0x00351073.

## Evidence (Xo Lang 1, 2026-12-02, task #643)

Asked by the lead before the owner decides whether the work resumes.
Measured at main 81fbc9832a; the run and its scripts are in
bench/results/riscv64-llvm-vs-arm64-2026-12-02.md.

### LLVM riscv64 against arm64 today

| Measure (8 bench/perf programs) | native arm64 | LLVM arm64 | LLVM riscv64 |
|---|---:|---:|---:|
| Build seconds, geomean (host 2, not the timing host) | 1.69 s | 11.20 s | 9.87 s |
| Executed instructions, 71 workloads, against LLVM arm64 | 0.910 | 1 | 2.013 |
| The same without digest (66; arm64 has SHA-2 instructions) | | 1 | 1.839 |
| .text bytes against LLVM arm64 | | 1 | 1.189 |

Build seconds: the second of two builds with a cold backend cache and
`XO_WHOLE_BUILD=off`, one build each, host not exclusive.
Instructions are guest counts under qemu user mode, not time (no
riscv64 hardware). By program LLVM riscv64 runs 1.17x (atomic) to 6.6x (digest) LLVM arm64's instructions; json 1.66x, text 1.84x.

Where riscv64's extra instructions go (json `small`, qemu PCs per
function): about a third of the gap is the runtime's word reads.
`rt.mem_load` is lowered as `load i64, ptr P, align 1`
(compiler/llvm/call.xo, inline_raw); arm64 does that in one `ldr`, but
baseline rv64gc has no guaranteed fast misaligned access, so LLVM
splits each into 8 `lbu`, 7 shifts and 7 ors. x.alloc.alloc is 920
instructions on riscv64 against 203 on arm64, and the allocator's four
hot functions run 4.2x to 5.4x arm64's instructions (about 80M of the
237M gap). The rest (the JSON scanner and decoder, about 1.7x) is the
baseline's width: no Zba/Zbb (no shNadd, no ctz for the SWAR scanner)
and no flags. A native backend would remove neither cause by itself: it
makes the same alignment choice on the same ISA.

### What a native backend reuses

- From arm64: everything through MIR (isel, calls, closures, rc, the
  MIR passes), through rv_retarget, as x86 does. The stage 2 branch is
  that route (`wip/lang1-rv2`: compiler/arm64 +3,327/-9, compiler/macho
  +155/-12, compiler/ssa +44, compiler/xo +67/-6, compiler/llvm
  +3/-33) and translates hello down to 5 templates.
- From amd64: the retarget pattern itself (x86.xo, x86emit.xo,
  x86rt.xo and x86win.xo, 7,119 lines, the size model for rv.xo,
  rvemit.xo and rvrt.xo) and elflink's static and glibc linking, which
  already knows EM_RISCV (243).
- The upkeep is small. Since stage 2's base (2026-11-15) the shared
  compiler/arm64 files changed by +8,775/-283 lines, while x86's four
  files needed +316/-20 to keep up (about 4%). The stage 2 branch,
  2,800 commits behind main, merges with conflicts in 2 files only
  (compiler/arm64/mir.xo, compiler/xo/main.xo). The vectorizer added
  since (vecloop.xo) stays off for riscv64 (no V in the baseline).

### Size

The estimate in Consequences holds: compiler/arm64 +5,000 to 6,000
lines, of which 3,327 are written on the branch; compiler/macho about
+1,500, of which 1,437 are written (stage 1 on main: enc_riscv64.xo
1,123 and asm_riscv64.xo 159; the branch's +155). Remaining: about
2,000 to 2,700 lines in compiler/arm64 (the last templates, linking,
the goldens' gaps, then the level and C stages).

### Recommendation

Resume the native backend, as the owner's call on build time and
toolchain, not on code speed, and do two small LLVM fixes first as their
own tasks:

1. Now, LLVM side (tasks for Xo Lang 1): `rt.mem_load` and its stores
   emit their natural alignment where the address is known aligned
   (the allocator's fields), which removes about a third of json's gap
   (80M of 237M instructions, the 8-`lbu` sequences); this one needs
   no ADR. Then, as its own ADR since no target has a CPU level option
   today, an opt-in riscv64 profile naming RVA22U64 (Zba, Zbb,
   Zicclsm: shNadd, ctz for the SWAR scans, misaligned access allowed
   though not promised fast, so the alignment fix still matters).
   Both help every riscv64 user, and the native backend inherits the
   alignment rule.
2. Then stage 2 again from `wip/lang1-rv2` (rebased; 2 files
   conflict), about 2,000 to 2,700 lines left, under the plan above.
   What it buys: riscv64 builds without clang or a sysroot for static
   programs and at native speed (LLVM riscv64 builds take 5.84x native arm64's
   time on host 2, 9.87 s against 1.69 s, geomean of 8 programs), the same as arm64 and
   x86-64 today. What it does not buy: faster riscv64 code by itself.
   Native arm64 runs 0.91x LLVM arm64's instructions, so a native
   riscv64 port would land near LLVM riscv64, not near arm64; the 2x is
   the ISA baseline and the alignment, not LLVM.

If the owner weighs code speed over build time and independence from
clang, the alternative is to keep LLVM only (0571) and do step 1 alone;
the stage 1 encoder and the branch stay for later.

## Consequences

- linux/riscv64 builds no longer need clang or a sysroot for static
  programs, and build at native backend speed. LLVM stays as
  `--backend=llvm` and as the reference.
- compiler/arm64 grows by an estimated 5,000 to 6,000 lines (fewer than
  x86's 7,000: no two-operand rewrite), and compiler/macho by about
  1,500 (the encoder, then C compression). Every change to the shared
  front half now has a third target to keep green. The riscv64 goldens
  run on host 2 under qemu, which is slower than native, so they belong
  in the 8-hourly full tier, with a small sample per push for changes
  that touch the shared front half (as the amd64 sample does).
- Some performance work is riscv64 specific: flag-free compares,
  constants without movk, two-instruction pair accesses, and alignment.
  Until the level and vector stages land, riscv64 code will be larger
  and slower per clock than arm64's.
- Timing claims for riscv64 wait for hardware. Until then, qemu
  instruction counts are the only speed evidence, and they say nothing
  about the memory system.

## Alternatives

- **Stay LLVM only (0571's Decision 2).** This costs nothing, but every
  riscv64 build pays clang. Rejected by the owner's priority of
  2026-11-15.
- **A separate compiler/riscv64 backend with its own isel.** It could
  produce better code from the start (no arm64 shapes to undo), but it
  would duplicate isel, calls, closures, rc and the MIR passes (more
  than 15,000 lines). The retarget route landed x86 broadly first and
  replaced the costly shapes function by function. The same applies
  here, and 0254 stage 2b's split can later make the shared half
  target-neutral.
- **Emit machine code directly, without text.** 0274 kept the text
  interface (only the amd64 assembler speedup is funded), so riscv64
  follows the same text interface, with llvm-mc as its oracle.
- **The C extension or RVA22 in the baseline.** This gives smaller,
  faster code, but excludes RV64GC-only boards (C is in every shipping
  Linux-capable core, but making it the default before the encoder's
  sizing is proven risks miscompiles). C comes in stage 4, and RVA22
  stays an opt-in level, as Go's GORISCV64 does.
- Stage 2 census (Xo Lang 1, 2026-12-03, task #1175): the 1,010 LLVM output
  goldens built with `--backend=riscv64` on host 3 (census nb5, at 39843b86eb):
  844 built, 166 did not, with 0 untranslated templates left. 144 stopped in
  the assembler on offsets past 12 bits in the runtime's rc helpers (116 on
  `addi sp, sp, -N`, 28 on `ld t0, 2048(s1)`: a value of over 250 words or a
  helper frame past 2 KiB). 16bf76dbdc moves sp and reaches those slots
  through t2, as 11af6bfe9c did for the `$OUT` slot and the equality helper.
  The other 22 used `use c`: 306822bbb5 links such a program against glibc
  dynamically (elflink's dynamic mode: libc.so.6, libm.so.6, libpthread.so.0
  by symbol table), its C files compiled by clang for linux/riscv64 with
  `-mno-relax -fPIE` against `XO_LINUXSYSROOT`; a `-l` flag other than
  libc's own libraries is refused with a pointer to `--backend=llvm`. Time
  zones: the zone table goes into the executable as the LLVM build's does
  (1b22a4656a). Census nb6 (host 3, at 16bf76dbdc): 987 of 1,010 built;
  22 of the 23 others are the `use c` goldens, which host 3 cannot build
  (no riscv64 sysroot). On host 4 (sysroot set) the `use c` goldens first
  all failed to link: the runtime's weak sanitizer hooks became libc.so.6
  imports needing copy relocations (the link now reaches a weak symbol no
  library defines as 0, as the static link does; then 8 of 22 passed),
  then the C's `-fno-pic` code used absolute HI20 relocations and a copy
  relocation for glibc's `stderr` (the C is now compiled `-fPIE`, so
  glibc's data is reached through the GOT; 17 passed), then clang's jump
  tables held label differences as R_RISCV_ADD32 and SUB32 pairs (the
  linker sums R_RISCV_ADD8 to SUB64 per address; 18 passed, all 22
  built), then sqlite's `log` asked libm.so.6 for arm64's GLIBC_2.29
  version, which riscv64's libm lacks (exp, exp2, log, log2 and pow are
  GLIBC_2.27 there; the table's other 59 entries past 2.27 match a
  riscv64 sysroot's libraries). nb6's 23rd failure, big_struct, had a `j`
  past jal's 1 MiB: a far j or jal is now relaxed to auipc and jalr.
  Then the sqlite goldens bound stat64 at GLIBC_2.27, which riscv64's
  glibc lacks (stat and the rest are 2.33 only): the link defines them as
  calls of __xstat and the rest (2.27), as libc_nonshared.a does.
  use_c_read_ranges ran with wrong sums: riscv64 builds kept a
  List[UInt8] at 8 bytes an element while std/native reads it packed on
  every native target (Bytes.from_list), so riscv64 now packs lists like
  the other native backends, and a packed Float32 load is flw. On host 4
  at 2026-12-03 all 22 `use c` goldens build and print want.txt under
  qemu-riscv64 (t1175 uc1, rva22u64 qemu cpu). Next: the full golden
  run under qemu-riscv64 on host 4 and the identity check against the
  LLVM build's output.
- Stage 2 golden run (Xo Lang 1, 2026-12-14, task #2172): every one of
  the 1,065 internal/llvm output goldens built at a6e4127112 with
  `--backend=riscv64 --targets=linux/riscv64` and run under qemu-riscv64
  on host 4, exit status and stdout against the want file
  (want_linux_riscv64.txt, else want_linux.txt, else want.txt), as
  scripts/lead/riscv64-tier.sh compares them: 1,036 passed, 29 failed,
  none failed to build; LLVM's riscv64 build passed each of the 29. 28 of
  them ordered strings wrongly (sorts, `max`, header and directory orders,
  three way compares, `views_eq`): rv.xo's 32 bit `rev` kept the upper
  word after reversing each word in place, which is zero, so str_cmp's 4
  to 7 byte path (task #1534) saw every pair of words equal and ordered
  by length. With the low word zero extended all 29 pass, so 1,065 of
  1,065. The stage 2 criterion (the goldens pass under qemu) is met;
  the list of the rest is empty. riscv64-tier.sh now builds
  scripts/riscv64-sample.txt with both backends (ord_cmp_three_way and
  sort_str added), and it runs as gate.sh's `riscv64` step, one of
  ctier's default steps on a host with /work/riscv64: since the full tier
  paused on 2026-11-22 nothing had run it. Stage 3 and the default
  backend for linux/riscv64 stay the owner's.
- Stage 3 (owner, 2026-12-14, ask #881 option B; task #2180): passed on
  native riscv64 under qemu: 181 of 181 std modules, 234 of 234 corpora,
  750 of 750 progen programs, and the fixed point (s1 == s2 == s3, sha256
  bbbd52746819e4f8 at 6426766007). It found two bugs, fixed in 35d9b65ca6
  (xo test ran no riscv64 binary) and 6426766007 (cmn before fcsel).
  bench/results/riscv64-native-stage3-2026-12-14.md. The default switch
  (Plan step 3's last item) waits for the owner (xw decision #883).
- Default (owner, 2026-12-14, xw decision #889; task #2180): linux/riscv64
  with no `--backend` builds with the native backend; `--backend=llvm`
  stays. Before it: native/LLVM geometric means of build seconds 0.192,
  .text bytes 1.390, qemu instruction counts 0.942 over 70 workloads
  (bench/results/riscv64-native-vs-llvm-2026-12-14.md). Follow-ups: the
  atomic cas (1.60), fault defer (1.42) and text float_fmt (1.38)
  instruction gaps and the .text size. XO_RISCV64=rva22u64 still builds
  RV64GC code with the native backend (Plan 2: Zba and Zbb not emitted).
