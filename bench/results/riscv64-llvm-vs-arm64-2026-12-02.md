# LLVM linux/riscv64 against arm64 (native and LLVM), 2026-12-02

Task #643, evidence for ADR 0645 (a native riscv64 backend). Xo Lang 1.

## Method

- Commit: main 81fbc9832a. Host 2 (linux/arm64, the pass/fail host, not
  the timing host): build seconds here are a labeled diagnostic, beside
  ADR 0727's baseline (native-vs-llvm-2026-11-20.md, same host).
- Programs: the 8 bench/perf programs of that baseline (atomic, ctx,
  digest, json, portable, rsa, text, fault), each built three ways:
  - na: `xo build --backend=arm64` (native arm64, the default)
  - la: `xo build --backend=llvm` (LLVM arm64)
  - lr: `XO_LINUXSYSROOT=... xo build --backend=llvm --targets=linux/riscv64`
- Build seconds: the second of two builds with a cold backend cache
  (XO_BACKEND_CACHE_DIR emptied before each), as the baseline measures,
  and `XO_WHOLE_BUILD=off`: without it the timed build is a copy from the
  whole-build run cache (0.07 to 0.13 s for every build in the first run;
  gotchas/build-timing-hits-run-cache.md). Wall seconds, one build each,
  the host not exclusive.
- Code quality: each workload's guest instruction count under qemu 10
  user mode (`-one-insn-per-tb -d exec,nochain`, one log line per
  executed instruction), arm64 builds under qemu-aarch64 and riscv64
  under qemu-riscv64, so all three are counted the same way. Instruction
  counts, not time: no riscv64 hardware, and qemu says nothing about the
  memory system.
- Instruction ratios: each workload's count less its program's `none`
  workload (startup and exit), then geometric means per program and over
  all 71 workloads.
- Scripts: full.sh, builds.sh, hot.sh and hot2.sh (task notes, not in the
  repo).

## Results

### Build seconds (host 2, not the timing host)

Wall seconds, one timed build each (load before the builds 2.78):

| program | native arm64 | LLVM arm64 | LLVM riscv64 | LLVM riscv64/native arm64 |
|---|---:|---:|---:|---:|
| atomic | 1.84 | 10.29 | 9.26 | 5.03 |
| ctx | 1.47 | 8.49 | 10.72 | 7.29 |
| digest | 1.70 | 10.97 | 7.32 | 4.31 |
| json | 1.54 | 9.79 | 6.85 | 4.45 |
| portable | 1.35 | 8.81 | 10.21 | 7.56 |
| rsa | 2.75 | 28.56 | 24.89 | 9.05 |
| text | 1.62 | 10.39 | 7.60 | 4.69 |
| fault | 1.56 | 10.08 | 9.40 | 6.03 |
| geomean | 1.69 | 11.20 | 9.87 | 5.84 |

LLVM riscv64 builds at 0.88x LLVM arm64's time (cause not measured)
and 5.84x native arm64's. The
baseline's json on this host (2026-11-20): 2.29 s native, 14.54 s LLVM.

### Executed instructions (qemu user mode, net of each program's `none`)

Geometric means of the per-workload ratios (lower is fewer instructions
for the first build named):

| program | workloads | native/LLVM arm64 | LLVM riscv64/LLVM arm64 | LLVM riscv64/native arm64 |
|---|---|---|---|---|
| atomic | 8 | 0.882 | 1.174 | 1.332 |
| ctx | 5 | 0.624 | 2.344 | 3.757 |
| digest | 5 | 0.776 | 6.626 | 8.543 |
| json | 11 | 0.916 | 1.659 | 1.811 |
| portable | 10 | 0.970 | 1.357 | 1.398 |
| rsa | 4 | 0.960 | 3.686 | 3.840 |
| text | 25 | 0.919 | 1.842 | 2.003 |
| fault | 3 | 1.629 | 6.423 | 3.942 |
| all | 71 | 0.910 | 2.013 | 2.213 |

Without digest (66 workloads): LLVM riscv64 1.839x LLVM arm64, 1.997x
native arm64; without digest and rsa (62): 1.759x and 1.915x. digest's
SHA-256 runs arm64's SHA-2 instructions on both arm64 builds
(std/native/llrt/cpu.xo sha256_blocks, ssa a64sha256.xo) and the
software rounds on riscv64 (`sha256_big` 40.3x). Largest other rows:
fault isolate 8.28x, rsa verify4096 8.22x, verify2048 7.19x, fault owned
6.38x. Smallest: atomic cas 0.91x, rsa sign4096 0.95x, text float_parse
0.97x.

### Code size (.text bytes)

| program | .text na | .text la | .text lr | lr/la | lr/na |
|---|---:|---:|---:|---:|---:|
| atomic | 532,760 | 499,804 | 600,892 | 1.202 | 1.128 |
| ctx | 554,484 | 518,852 | 631,744 | 1.218 | 1.139 |
| digest | 649,980 | 579,800 | 724,220 | 1.249 | 1.114 |
| json | 632,992 | 517,848 | 609,026 | 1.176 | 0.962 |
| portable | 554,244 | 481,012 | 572,204 | 1.190 | 1.032 |
| rsa | 2,494,072 | 3,259,860 | 3,638,592 | 1.116 | 1.459 |
| text | 733,836 | 539,436 | 633,800 | 1.175 | 0.864 |
| fault | 523,964 | 490,200 | 582,700 | 1.189 | 1.112 |
| geomean | | | | 1.189 | 1.090 |

riscv64 is built with the C extension (compressed instructions) and is
still 1.19x LLVM arm64's text.

## Where riscv64's extra instructions go

json `small`, executed instructions per function (qemu PCs summed per
symbol; la 249,952,490 in all, lr 487,095,372, 1.95x):

| function | la | lr | lr/la |
|---|---:|---:|---:|
| x.jsontext.scan | 99,987,120 | 166,932,280 | 1.67 |
| x.json.decode[User] | 30,820,000 | 53,000,000 | 1.72 |
| x.obj.rl_free_n | 9,100,128 | 38,271,296 | 4.21 |
| x.alloc.alloc | 6,565,121 | 32,648,711 | 4.97 |
| x.alloc.resize | 3,144,448 | 16,893,103 | 5.37 |
| x.obj.rl_new_c | 2,783,154 | 14,100,976 | 5.07 |

The four allocator functions (about 102M lr against 22M la) are about
80M of the 237M gap. Their 8-byte field reads come from `rt.mem_load`,
which compiler/llvm/call.xo lowers as `load i64, ptr P, align 1`. arm64
does each in one `ldr`. The baseline riscv64 target
(rv64i_m_a_f_d_c_zicsr_zifencei, from the binary's .riscv.attributes)
has no guaranteed fast misaligned access, so LLVM splits each into 8
`lbu`, 7 shifts and 7 ors: x.alloc.alloc is 920 instructions on riscv64,
203 on arm64. The JSON scanner and decoder (about 1.7x) reflect the
baseline's width: no Zba/Zbb (no shNadd, no ctz for the SWAR scanner)
and no condition flags.
