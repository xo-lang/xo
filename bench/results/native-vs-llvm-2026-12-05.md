# Native backends against LLVM, both architectures, 2026-12-05 (ADR 0745 measures)

Xo Lang 1, task #1568 (owner, 2026-12-05): bench/results/native-vs-llvm-2026-11-20.md
measured again at main fce3884ec7, after #712 (profile-guided inlining),
#713 (the vectorizer) and #1556 (instruction selection), with all four of
ADR 0745's measures: compile time, compile peak memory, code size and run
speed. The same programs, workloads and method as 2026-11-20 (its "How");
one xo for both sides; every binary built with XO_INLINE_STRICT=1.

Result. Instructions, native / LLVM, geometric mean over 71 workloads: on
arm64 0.992 in the default build (0.906 whole program), on x86-64 1.088
(1.037). On the wall (`xo bench --ab`, linux/arm64 host 1, 17 workloads)
native is faster on ctx (0.427 and 0.722), portable arith8 (0.907) and RSA
(0.924 and 0.979), and slower on the fault unwinder (1.056 to 1.213),
text cut_suffix (1.166), portable checked (1.104), digest argon2 (1.087),
atomic max (1.078) and json invalid (1.064). Native compiles 2.6 to 12.5
times faster than LLVM (arm64 1.12 to 2.73 s against 5.64 to 28.07 s,
x86-64 2.06 to 4.17 s against 18.17 to 52.10 s), at about the same peak
memory except RSA (native 324 to 551 MB, LLVM 310 to 594 MB, and 923 MB
for arm64 RSA), and its text is 0.74 to 1.05 times LLVM's on arm64, 0.83
to 1.13 on x86-64.

Since 2026-11-20 (default geomeans, arm64 then x86-64): atomic 1.252 to
1.167 and 1.461 to 1.083, portable 1.268 to 1.159 and 1.251 to 1.129,
digest 0.750 to 0.713; fault rose, 1.159 to 1.615 and 1.224 to 1.787,
because LLVM's side got cheaper (the unwinder changes 68a8180e28 and
c7c317a15c: LLVM's fault/defer 580,395,000 instructions on arm64), not
because native got slower. LLVM's build times fell too (arm64 atomic 9.09
to 5.64 s).

## How

- Instructions: as 2026-11-20 (callgrind's "Collected" of one run of each
  workload, each bench's measure.sh list), natively on linux/arm64 host 2
  (18 CPUs, valgrind 3.24.0, clang 23.1.3) and the linux/amd64 host (28
  CPUs, valgrind 3.22.0, clang 18.1.3), both at fce3884ec7. Default: the
  host's caches, every native build's log saying "cache std ... reused";
  whole program: a private empty `XO_BACKEND_CACHE_DIR` ("std variant:
  miss ... the whole program is built"); LLVM builds the whole program in
  both.
- HTTP server: bench/perf/http/callgrind.sh, instructions a request, the
  minimum of 2 repetitions.
- Compile time and compile peak memory (ADR 0745): `/usr/bin/time` of `xo
  build` of the whole program with a cold private backend cache and the
  front end warm, wall seconds and max RSS, hosts not exclusive.
- Code size: the default build's text sections (`size -A`, every section
  with "text" in its name), bytes.
- Run speed: `xo bench --ab --rounds=10` on linux/arm64 host 1 under an
  exclusive lease (OFF_TIMING=1), A the default native build ("cache std
  c0d149b916d5 ... reused" checked per bench), B the LLVM build. A
  workload runs 1 to 154 ms, under bench's 100 ms floor, so each side is a
  shell loop running the binary K times (K for about 300 ms of the native
  side); the whole process is timed, start-up included, on both sides.
  Per bench the workloads with the lowest and the highest arm64
  instruction ratio, and all three fault workloads.
- Not countable on arm64, as before: the LLVM HTTP server's tls,
  tls-newconn and h2 scenarios (it did not come up under callgrind).

## arm64 (linux/arm64 host 2, fce3884ec7)

| arch | bench | workloads | default: geomean | min | max | whole program: geomean | native build s | LLVM build s | native peak MB | LLVM peak MB | native text bytes | LLVM text bytes |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| arm64 | atomic | 8 | 1.167 | 0.802 | 1.881 | 0.882 | 1.27 | 5.64 | 348 | 337 | 524244 | 530312 |
| arm64 | ctx | 5 | 0.617 | 0.437 | 0.821 | 0.607 | 2.20 | 5.73 | 324 | 347 | 546996 | 551356 |
| arm64 | digest | 5 | 0.713 | 0.616 | 0.894 | 0.710 | 1.30 | 7.21 | 397 | 371 | 641356 | 609288 |
| arm64 | json | 11 | 0.937 | 0.888 | 1.039 | 0.925 | 1.18 | 6.60 | 346 | 311 | 625536 | 631492 |
| arm64 | portable | 10 | 1.159 | 0.732 | 3.056 | 0.973 | 1.12 | 5.67 | 340 | 310 | 545224 | 556164 |
| arm64 | rsa | 4 | 0.961 | 0.947 | 0.970 | 0.961 | 2.73 | 28.07 | 509 | 923 | 2502476 | 3362176 |
| arm64 | text | 25 | 1.010 | 0.877 | 1.214 | 0.925 | 1.27 | 7.85 | 357 | 328 | 714472 | 700200 |
| arm64 | fault | 3 | 1.615 | 1.562 | 1.719 | 1.628 | 1.15 | 6.01 | 364 | 323 | 515704 | 519520 |
| arm64 | all | 71 | 0.992 | 0.437 | 3.056 | 0.906 | | | | | | |

HTTP, instructions a request: plain 28,278 native against 29,072 LLVM
(0.973), plain-newconn 38,449 against 40,222 (0.956).

## x86-64 (linux/amd64 host, fce3884ec7)

| arch | bench | workloads | default: geomean | min | max | whole program: geomean | native build s | LLVM build s | native peak MB | LLVM peak MB | native text bytes | LLVM text bytes |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| amd64 | atomic | 8 | 1.083 | 0.394 | 2.149 | 1.083 | 2.62 | 18.17 | 407 | 406 | 655808 | 597688 |
| amd64 | ctx | 5 | 0.765 | 0.537 | 0.889 | 0.762 | 2.25 | 18.96 | 401 | 396 | 676070 | 620472 |
| amd64 | digest | 5 | 0.927 | 0.729 | 1.030 | 0.926 | 2.19 | 19.15 | 455 | 456 | 787398 | 698808 |
| amd64 | json | 11 | 1.048 | 0.961 | 1.213 | 1.039 | 2.20 | 19.64 | 400 | 391 | 777350 | 718184 |
| amd64 | portable | 10 | 1.129 | 0.806 | 2.660 | 0.981 | 2.06 | 19.08 | 385 | 382 | 685094 | 629928 |
| amd64 | rsa | 4 | 1.198 | 1.154 | 1.255 | 1.202 | 4.17 | 52.10 | 551 | 594 | 4079910 | 4897000 |
| amd64 | text | 25 | 1.122 | 0.700 | 1.581 | 1.030 | 2.23 | 18.34 | 398 | 385 | 883494 | 788926 |
| amd64 | fault | 3 | 1.787 | 1.693 | 1.968 | 1.942 | 2.11 | 18.38 | 400 | 391 | 641894 | 588008 |
| amd64 | all | 71 | 1.088 | 0.394 | 2.660 | 1.037 | | | | | | |

HTTP: plain 1.056, plain-newconn 1.064, tls 0.730, tls-newconn 0.999, h2
0.758 (native 32,604, 48,372, 56,247, 2,929,644, 105,125 instructions a
request; LLVM 30,866, 45,465, 77,074, 2,931,939, 138,629).

## Code size: the codegen corpus

Each test/codegen program (77) built by both backends with the host's
caches (`XO_BIN_CACHE=off`), the ELF `.text` bytes (`size -A`). The
programs are small, so their text is mostly std's and the runtime's.

| arch | programs | native bytes | LLVM bytes | native / LLVM (total) | geomean of ratios | min | max |
|---|---:|---:|---:|---:|---:|---|---|
| arm64 | 77 | 45135056 | 46142360 | 0.978 | 1.023 | intrinsics 0.767 | fillsplit 1.091 |

The x86-64 corpus run was still going when this file landed; its row
follows in a later commit.

## Run speed (linux/arm64 host 1, `xo bench --ab`)

| workload | K | native ms | LLVM ms | native / LLVM (medians) | 95% interval |
|---|---:|---:|---:|---:|---:|
| atomic/set | 150 | 142.7 | 143.6 | 0.994 | 0.957 to 1.010 |
| atomic/max | 50 | 326.7 | 303.2 | 1.078 | 1.075 to 1.081 |
| ctx/budget | 11 | 291.6 | 683.1 | 0.427 | 0.425 to 0.428 |
| ctx/spawn | 150 | 345.6 | 478.8 | 0.722 | 0.715 to 0.730 |
| digest/argon2 | 27 | 290.7 | 267.4 | 1.087 | 1.078 to 1.093 |
| digest/sha256_big | 60 | 290.2 | 293.5 | 0.989 | 0.984 to 0.992 |
| json/invalid | 25 | 297.4 | 279.6 | 1.064 | 1.053 to 1.076 |
| json/enc_floats | 37 | 281.1 | 275.1 | 1.022 | 1.016 to 1.030 |
| portable/arith8 | 42 | 293.1 | 323.2 | 0.907 | 0.904 to 0.910 |
| portable/checked | 14 | 292.2 | 264.7 | 1.104 | 1.098 to 1.110 |
| rsa/verify2048 | 150 | 220.0 | 238.0 | 0.924 | 0.907 to 0.938 |
| rsa/sign4096 | 1 | 153.5 | 156.8 | 0.979 | 0.972 to 0.986 |
| text/quote | 60 | 306.1 | 297.4 | 1.029 | 1.010 to 1.036 |
| text/cut_suffix | 50 | 253.0 | 216.9 | 1.166 | 1.147 to 1.190 |
| fault/owned | 10 | 285.8 | 261.9 | 1.091 | 1.088 to 1.096 |
| fault/isolate | 18 | 274.6 | 226.4 | 1.213 | 1.205 to 1.221 |
| fault/defer | 7 | 275.9 | 261.2 | 1.056 | 1.052 to 1.064 |

Every row but atomic/set (interval across 1.0) is outside noise. The
wall agrees with the instruction ratios in direction except digest
argon2 and json invalid (fewer instructions, 1.087 and 1.064 on the
wall) and rsa verify2048 (0.947 instructions, 0.924 wall).

## What trails, ranked (the work list; filed as tasks)

1. The fault unwinder's native code, both arches and both builds
   (instructions 1.562 to 1.968, wall 1.056 to 1.213): on x86-64 the
   unwinder's step, fc_restore and lookup_frame run 728M instructions
   native against 340M in LLVM's code for fault/defer.
2. Std calls left out of line in the default build (portable checked
   3.056 arm64 and 2.660 x86-64, 1.038 and 1.001 whole program; portable
   unix 1.590 and 1.405; atomic max 1.881 arm64; text cut_prefix 1.581
   and cut_suffix 1.575 x86-64): on arm64 52% of portable checked's
   native instructions are std/native/llrt/ints.xo's floor division and
   prelude helpers called from the loop, and atomic max and add call
   llrt/atomic.xo's loops; LLVM inlines both. ADR 0762's stage 1
   (`XO_SEP_INLINE=1`, opt in) closes most of it but for atomic and
   portable checked (arm64, host 2, the same std variant c0d149b916d5,
   instructions):

   | bench | workload | default | XO_SEP_INLINE=1 | LLVM | default / LLVM | inline / LLVM |
   |---|---|---:|---:|---:|---:|---:|
   | portable | checked | 327112699 | 231115322 | 107055405 | 3.056 | 2.159 |
   | portable | unix | 97090441 | 53101883 | 61047704 | 1.590 | 0.870 |
   | text | cut_prefix | 86969007 | 56969566 | 73019476 | 1.191 | 0.780 |
   | text | cut_suffix | 86969026 | 58370421 | 71618212 | 1.214 | 0.815 |
   | text | trim | 77918116 | 72119701 | 67745734 | 1.150 | 1.065 |
   | atomic | max | 64068311 | 64068303 | 34062100 | 1.881 | 1.881 |
   | atomic | add | 84061689 | 84060846 | 64055920 | 1.312 | 1.312 |
   | atomic | contended | 66077437 | 66245786 | 48127489 | 1.373 | 1.376 |
3. Counted loops of atomic stores and loads on x86-64 (atomic set 2.149,
   cas 1.851, get 1.549, the same in both builds): the same xchg a store,
   but LLVM unrolls the loop ten times (5 instructions an iteration
   against 2.3).
4. arm64 atomic cas 1.363 and swap 1.167 in both builds.
5. x86-64 text and json formatting (trim 1.338, zone_offset 1.319,
   float_fmt 1.301, dur_fmt 1.195, enc_floats 1.213) and RSA signing
   (1.209 to 1.255).

Every row at or over 1.05 by default, worst first:

| arch | bench | workload | native | LLVM | default | whole program |
|---|---|---|---:|---:|---:|---:|
| arm64 | portable | checked | 327115470 | 107055405 | 3.056 | 1.038 |
| amd64 | portable | checked | 423420084 | 159209516 | 2.660 | 1.001 |
| amd64 | atomic | set | 10097088 | 4697970 | 2.149 | 2.149 |
| amd64 | fault | isolate | 365937709 | 185970266 | 1.968 | 1.985 |
| arm64 | atomic | max | 64068686 | 34062100 | 1.881 | 1.000 |
| amd64 | atomic | cas | 26097142 | 14097974 | 1.851 | 1.851 |
| arm64 | fault | isolate | 323099065 | 187967176 | 1.719 | 1.719 |
| amd64 | fault | defer | 957524375 | 559120492 | 1.713 | 1.775 |
| amd64 | fault | owned | 631262376 | 372757612 | 1.693 | 2.079 |
| arm64 | portable | unix | 97095388 | 61047704 | 1.590 | 0.870 |
| amd64 | text | cut_prefix | 129018609 | 81626438 | 1.581 | 0.762 |
| amd64 | text | cut_suffix | 127618342 | 81026444 | 1.575 | 0.913 |
| arm64 | fault | defer | 910767023 | 580395000 | 1.569 | 1.608 |
| arm64 | fault | owned | 611925844 | 391790188 | 1.562 | 1.561 |
| amd64 | atomic | get | 14096661 | 9097966 | 1.549 | 1.549 |
| amd64 | portable | unix | 139376336 | 99183648 | 1.405 | 0.922 |
| arm64 | atomic | contended | 66160496 | 48127489 | 1.375 | 0.501 |
| arm64 | atomic | cas | 30060842 | 22055516 | 1.363 | 1.363 |
| amd64 | text | trim | 101892114 | 76130462 | 1.338 | 1.166 |
| amd64 | text | zone_offset | 92403038 | 70029188 | 1.319 | 1.192 |
| arm64 | atomic | add | 84064120 | 64055920 | 1.312 | 0.719 |
| amd64 | text | float_fmt | 135251901 | 103968967 | 1.301 | 1.255 |
| amd64 | rsa | sign2048 | 1080666615 | 860843140 | 1.255 | 1.247 |
| arm64 | text | cut_suffix | 86968191 | 71618212 | 1.214 | 0.684 |
| amd64 | json | enc_floats | 142378712 | 117415270 | 1.213 | 1.161 |
| amd64 | rsa | sign4096 | 6149846133 | 5087628810 | 1.209 | 1.214 |
| amd64 | text | dur_fmt | 155577567 | 130232477 | 1.195 | 1.194 |
| arm64 | text | zone_offset | 71458870 | 59897749 | 1.193 | 1.069 |
| arm64 | text | cut_prefix | 86969007 | 73019476 | 1.191 | 0.638 |
| amd64 | text | time_fmt | 172992334 | 145995275 | 1.185 | 1.185 |
| amd64 | rsa | verify2048 | 37716276 | 32050481 | 1.177 | 1.180 |
| amd64 | text | zone_civil | 122184176 | 104594956 | 1.168 | 1.086 |
| arm64 | atomic | swap | 28061381 | 24055578 | 1.167 | 1.167 |
| amd64 | rsa | verify4096 | 125791629 | 109004432 | 1.154 | 1.168 |
| amd64 | atomic | flag | 40097154 | 34764250 | 1.153 | 1.153 |
| arm64 | text | trim | 77918116 | 67745734 | 1.150 | 0.990 |
| amd64 | text | utf8 | 138681617 | 122768418 | 1.130 | 1.086 |
| amd64 | portable | shift | 89433470 | 79217445 | 1.129 | 1.104 |
| amd64 | text | dur_parse | 128677584 | 114564699 | 1.123 | 1.084 |
| amd64 | portable | str_hash | 371761826 | 331206082 | 1.122 | 1.083 |
| arm64 | text | float_fmt | 104419408 | 94300429 | 1.107 | 1.079 |
| amd64 | text | cut | 219998678 | 199331329 | 1.104 | 0.909 |
| amd64 | json | maps | 427429676 | 387641628 | 1.103 | 1.088 |
| arm64 | portable | arith32 | 45108370 | 41074510 | 1.098 | 1.049 |
| amd64 | text | quote | 124793674 | 114175507 | 1.093 | 1.092 |
| arm64 | text | cut | 167097114 | 153581282 | 1.088 | 0.827 |
| amd64 | json | enc_small | 131392266 | 121119572 | 1.085 | 1.068 |
| amd64 | text | parse_int | 29673542 | 27486693 | 1.080 | 1.078 |
| amd64 | text | hex | 108407505 | 100521884 | 1.078 | 0.985 |
| arm64 | text | dur_fmt | 114909487 | 106551066 | 1.078 | 1.071 |
| amd64 | text | time_parse | 49294449 | 45939738 | 1.073 | 1.066 |
| arm64 | portable | str_hash | 263562808 | 245655481 | 1.073 | 1.069 |
| amd64 | text | int_fmt | 62533924 | 58619743 | 1.067 | 1.058 |
| amd64 | json | strings | 279273212 | 261896083 | 1.066 | 1.061 |
| amd64 | text | base64 | 158414124 | 148647020 | 1.066 | 1.065 |
| amd64 | text | zone_fmt | 138258770 | 129967507 | 1.064 | 1.056 |
| arm64 | portable | u64 | 35148030 | 33062430 | 1.063 | 1.063 |
| amd64 | atomic | swap | 34097149 | 32098467 | 1.062 | 1.062 |
