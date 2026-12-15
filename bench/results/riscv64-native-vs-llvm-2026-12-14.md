# Native riscv64 against LLVM riscv64, 2026-12-14

Task #2179, evidence for owner ask #881 (ADR 0645 stage 5, a default
switch to the native riscv64 backend). Xo Lang 1.

## Method

- Commit: main 2f8272700c. Host 4 (linux/arm64, a pass/fail host, not the
  timing host): build seconds are a labeled diagnostic.
- Programs: the 8 bench/perf programs of
  riscv64-llvm-vs-arm64-2026-12-02.md (atomic, ctx, digest, json,
  portable, rsa, text, fault), each built for linux/riscv64 two ways:
  - native: `xo build --backend=riscv64 --targets=linux/riscv64`
  - llvm: `XO_LINUXSYSROOT=... xo build --backend=llvm --targets=linux/riscv64`
- Build seconds: the second of two builds with a cold backend cache
  (XO_BACKEND_CACHE_DIR emptied before each) and `XO_WHOLE_BUILD=off`
  (gotchas/build-timing-hits-run-cache.md). Wall seconds, one build
  each, the host not exclusive.
- Code size: the .text section's bytes (`readelf -SW`).
- Code quality: each workload's guest instruction count under qemu-riscv64
  user mode (`-one-insn-per-tb -d exec,nochain`, one log line per
  executed instruction), the same count the 2026-12-02 file used.
  Instruction counts, not time: there is no riscv64 hardware here, and
  qemu says nothing about the memory system or the pipeline, so no row
  below is a speed claim.
- Each workload's output checksum is compared between the two builds.
- Ratios: native over llvm, each workload's count less its program's
  `none` workload (startup and exit), geometric means per program and
  over all workloads.
- Scripts: rvcmp.sh, rvcmp-remote.sh, summarize.py (task notes, not in
  the repository).

## Results

Summary (native over LLVM, geometric means): build seconds 0.192, .text
bytes 1.390, executed instructions 0.942 over 70 workloads (below 1 is
fewer for native). Every workload prints the same checksum on both.
rsa's sign4096 (the heaviest workload under qemu's per-instruction log)
was counted after this file was written, at N=5 signatures (the program
runs 50), on host 4 at the same commit: native 1,056,274,827, LLVM
935,004,032, 1.130 (its row below; the other rows and the summary leave
it out).

### Build seconds

| program | native riscv64 | LLVM riscv64 | native/LLVM |
|---|---:|---:|---:|
| atomic | 1.55 | 6.20 | 0.250 |
| ctx | 1.46 | 6.18 | 0.236 |
| digest | 1.53 | 7.91 | 0.193 |
| json | 1.48 | 7.04 | 0.210 |
| portable | 1.26 | 6.65 | 0.189 |
| rsa | 3.22 | 34.30 | 0.094 |
| text | 1.48 | 7.78 | 0.190 |
| fault | 1.41 | 6.16 | 0.229 |
| geomean | 1.60 | 8.34 | 0.192 |

### .text bytes

| program | native riscv64 | LLVM riscv64 | native/LLVM |
|---|---:|---:|---:|
| atomic | 806,956 | 594,504 | 1.357 |
| ctx | 809,988 | 624,268 | 1.298 |
| digest | 969,288 | 705,932 | 1.373 |
| json | 959,440 | 599,266 | 1.601 |
| portable | 864,832 | 563,366 | 1.535 |
| rsa | 4,215,756 | 4,249,982 | 0.992 |
| text | 1,061,144 | 629,482 | 1.686 |
| fault | 805,184 | 573,752 | 1.403 |
| geomean | | | 1.390 |

### Executed instructions (qemu user mode, net of each program's `none`)

| program | workloads | native/LLVM geomean | min | max |
|---|---:|---:|---:|---:|
| atomic | 8 | 0.845 | 0.235 (contended) | 1.600 (cas) |
| ctx | 5 | 0.595 | 0.457 (budget) | 0.811 (await) |
| digest | 5 | 1.040 | 0.714 (argon2) | 1.199 (sha256_big) |
| json | 11 | 0.939 | 0.822 (parse) | 1.292 (enc_floats) |
| portable | 10 | 0.947 | 0.539 (float32) | 1.267 (shift) |
| rsa | 3 | 1.115 | 1.101 (verify2048) | 1.124 (sign2048) |
| text | 25 | 0.995 | 0.649 (cut_prefix) | 1.383 (float_fmt) |
| fault | 3 | 1.226 | 1.015 (isolate) | 1.423 (defer) |
| all | 70 | 0.942 | | |

### Per workload

| program | workload | native riscv64 | LLVM riscv64 | native/LLVM |
|---|---|---:|---:|---:|
| atomic | set | 10,000,031 | 9,999,983 | 1.000 |
| atomic | get | 22,000,002 | 19,999,965 | 1.100 |
| atomic | swap | 32,000,175 | 26,000,140 | 1.231 |
| atomic | contended | 14,096,243 | 60,100,063 | 0.235 |
| atomic | flag | 36,000,064 | 38,000,018 | 0.947 |
| atomic | cas | 32,000,050 | 19,999,996 | 1.600 |
| atomic | max | 42,006,230 | 40,006,153 | 1.050 |
| atomic | add | 42,000,083 | 82,000,146 | 0.512 |
| ctx | spawn | 134,996,683 | 183,882,531 | 0.734 |
| ctx | await | 162,204,965 | 200,070,101 | 0.811 |
| ctx | defer | 445,988,186 | 921,984,071 | 0.484 |
| ctx | budget | 844,034,031 | 1,845,067,006 | 0.457 |
| ctx | mutex | 1,115,989,203 | 1,963,985,461 | 0.568 |
| digest | argon2 | 313,830,986 | 439,672,770 | 0.714 |
| digest | sha256_small | 1,001,733,412 | 926,964,959 | 1.081 |
| digest | sha256_big | 1,134,396,073 | 945,945,877 | 1.199 |
| digest | hmac | 1,374,966,847 | 1,250,932,823 | 1.099 |
| digest | pbkdf2 | 2,338,604,803 | 1,951,219,734 | 1.199 |
| json | ints | 105,951,034 | 120,339,990 | 0.880 |
| json | small | 311,442,714 | 357,503,568 | 0.871 |
| json | floats | 166,625,385 | 162,011,246 | 1.028 |
| json | enc_small | 143,394,460 | 138,139,652 | 1.038 |
| json | invalid | 222,649,449 | 260,903,027 | 0.853 |
| json | strings | 364,957,926 | 419,472,257 | 0.870 |
| json | parse | 330,143,686 | 401,691,436 | 0.822 |
| json | enc_floats | 159,169,165 | 123,226,672 | 1.292 |
| json | enc_strings | 232,057,011 | 261,901,378 | 0.886 |
| json | maps | 466,158,126 | 487,029,034 | 0.957 |
| json | bytes | 309,053,707 | 337,252,274 | 0.916 |
| portable | arith32 | 54,037,169 | 50,039,685 | 1.080 |
| portable | arith8 | 32,038,689 | 46,021,871 | 0.696 |
| portable | u64 | 36,054,757 | 42,037,098 | 0.858 |
| portable | shift | 76,059,008 | 60,048,038 | 1.267 |
| portable | unix | 68,012,834 | 78,015,754 | 0.872 |
| portable | conv | 128,035,475 | 124,024,586 | 1.032 |
| portable | divmod | 162,043,943 | 158,043,760 | 1.025 |
| portable | float32 | 62,078,651 | 115,110,816 | 0.539 |
| portable | checked | 144,040,117 | 116,035,042 | 1.241 |
| portable | str_hash | 382,901,069 | 334,655,418 | 1.144 |
| rsa | verify2048 | 62,484,214 | 56,768,954 | 1.101 |
| rsa | verify4096 | 231,957,824 | 207,251,774 | 1.119 |
| rsa | sign2048 | 1,635,783,660 | 1,454,942,336 | 1.124 |
| rsa | sign4096 (N=5) | 1,056,274,827 | 935,004,032 | 1.130 |
| text | parse_int | 20,909,680 | 19,921,061 | 1.050 |
| text | dur_parse | 100,315,252 | 90,792,888 | 1.105 |
| text | dur_fmt | 164,217,780 | 129,697,901 | 1.266 |
| text | time_parse | 60,412,094 | 67,965,957 | 0.889 |
| text | time_fmt | 183,294,950 | 155,603,342 | 1.178 |
| text | split | 89,087,123 | 88,049,597 | 1.012 |
| text | quote | 164,415,004 | 162,674,553 | 1.011 |
| text | trim | 79,290,522 | 85,088,502 | 0.932 |
| text | rune_count | 56,286,691 | 44,773,626 | 1.257 |
| text | replace | 111,465,304 | 127,838,163 | 0.872 |
| text | lines | 223,296,841 | 254,955,574 | 0.876 |
| text | cut_prefix | 55,446,973 | 85,493,683 | 0.649 |
| text | cut_suffix | 62,645,827 | 86,093,757 | 0.728 |
| text | int_fmt | 79,833,485 | 74,816,633 | 1.067 |
| text | utf8 | 213,847,983 | 192,727,956 | 1.110 |
| text | float_fmt | 169,808,506 | 122,752,972 | 1.383 |
| text | float_parse | 138,893,295 | 114,910,522 | 1.209 |
| text | cut | 355,057,881 | 537,056,959 | 0.661 |
| text | hex | 117,365,080 | 113,658,829 | 1.033 |
| text | zone_offset | 73,129,368 | 69,689,001 | 1.049 |
| text | base64 | 179,961,881 | 156,189,896 | 1.152 |
| text | zone_load | 33,062,675 | 42,135,433 | 0.785 |
| text | zone_civil | 113,111,224 | 115,785,055 | 0.977 |
| text | zone_fmt | 160,438,991 | 161,271,025 | 0.995 |
| text | debug | 369,171,312 | 344,720,558 | 1.071 |
| fault | isolate | 720,556,137 | 710,188,896 | 1.015 |
| fault | owned | 1,505,519,355 | 1,179,827,378 | 1.276 |
| fault | defer | 2,332,940,742 | 1,638,973,985 | 1.423 |

Output differing between the backends (first 60 bytes, timing fields included):
- atomic set: native `set 1999999 20015986 ` LLVM `set 1999999 20398307 `
- atomic get: native `get 0 48359668 ` LLVM `get 0 41211686 `
- atomic swap: native `swap 996986008 62645579 ` LLVM `swap 996986008 50773480 `
- atomic contended: native `contended 2000000 68447291 ` LLVM `contended 2000000 315098306 `
- atomic flag: native `flag 666667 68961413 ` LLVM `flag 666667 87168361 `
- atomic cas: native `cas 2000000 69599638 ` LLVM `cas 2000000 43958859 `
- atomic max: native `max 997500493 81171680 ` LLVM `max 997500493 87408222 `
- atomic add: native `add 2958000 89620442 ` LLVM `add 2958000 200422176 `
- digest argon2: native `argon2 2 446740696 ` LLVM `argon2 2 989595131 `
- digest sha256_small: native `sha256_small 797721629 2102722642 ` LLVM `sha256_small 797721629 2077405279 `
- digest sha256_big: native `sha256_big 609454640 2447488069 ` LLVM `sha256_big 609454640 2055359581 `
- digest hmac: native `hmac 236318967 3039114926 ` LLVM `hmac 236318967 2926646161 `
- digest pbkdf2: native `pbkdf2 5 5050717094 ` LLVM `pbkdf2 5 4268108481 `
- json ints: native `ints -992501159 192604183 ` LLVM `ints -992501159 215055950 `
- json small: native `small 946556621 700407786 ` LLVM `small 946556621 732865941 `
- json floats: native `floats 800544357 312646818 ` LLVM `floats 800544357 300011187 `
- json enc_small: native `enc_small 579487119 285030733 ` LLVM `enc_small 579487119 272104461 `
- json invalid: native `invalid 140273694 452894787 ` LLVM `invalid 140273694 517569047 `
- json strings: native `strings 759638791 692036842 ` LLVM `strings 759638791 786501765 `
- json parse: native `parse 405984031 609673982 ` LLVM `parse 405984031 683801199 `
- json enc_floats: native `enc_floats 821466738 318568146 ` LLVM `enc_floats 821466738 227797385 `
- json enc_strings: native `enc_strings 481629333 456841779 ` LLVM `enc_strings 481629333 467803085 `
- json maps: native `maps 863563615 946051718 ` LLVM `maps 863563615 899890668 `
- json bytes: native `bytes 222217691 624210450 ` LLVM `bytes 222217691 517691951 `
- portable arith32: native `arith32 121320000 90551769 ` LLVM `arith32 121320000 66001756 `
- portable arith8: native `arith8 4926000 51382914 ` LLVM `arith8 4926000 64897422 `
- portable u64: native `u64 952032756 50913355 ` LLVM `u64 952032756 55444394 `
- portable shift: native `shift -349083447 93790623 ` LLVM `shift -349083447 98868093 `
- portable unix: native `unix 214177238 100746822 ` LLVM `unix 214177238 116125465 `
- portable conv: native `conv 185991608 175205557 ` LLVM `conv 185991608 204459277 `
- portable divmod: native `divmod -13821993 207770069 ` LLVM `divmod -13821993 242730944 `
- portable float32: native `float32 -26898000 85029412 ` LLVM `float32 -26898000 191368378 `
- portable checked: native `checked 687678919 193043640 ` LLVM `checked 687678919 184407573 `
- portable str_hash: native `str_hash 358637856 584508164 ` LLVM `str_hash 358637856 554909929 `
- text parse_int: native `parse_int 559416257 37615076 ` LLVM `parse_int 559416257 37698343 `
- text dur_parse: native `dur_parse 896627521 176642110 ` LLVM `dur_parse 896627521 152639282 `
- text dur_fmt: native `dur_fmt 575464498 330252659 ` LLVM `dur_fmt 575464498 223895968 `
- text time_parse: native `time_parse 10031675 117445401 ` LLVM `time_parse 10031675 96485817 `
- text time_fmt: native `time_fmt 826361646 342121519 ` LLVM `time_fmt 826361646 239250398 `
- text split: native `split 133827773 169483602 ` LLVM `split 133827773 141133549 `
- text quote: native `quote 879119452 331596074 ` LLVM `quote 879119452 270345920 `
- text trim: native `trim 208194108 92046345 ` LLVM `trim 208194108 159774017 `
- text rune_count: native `rune_count 4824600 55377542 ` LLVM `rune_count 4824600 77092276 `
- text replace: native `replace 708681165 157444050 ` LLVM `replace 708681165 242597672 `
- text lines: native `lines 514739973 331201462 ` LLVM `lines 514739973 427424668 `
- text cut_prefix: native `cut_prefix 1200000 56531240 ` LLVM `cut_prefix 1200000 156103957 `
- text cut_suffix: native `cut_suffix 1200000 66543934 ` LLVM `cut_suffix 1200000 159027575 `
- text int_fmt: native `int_fmt 792882063 86656565 ` LLVM `int_fmt 792882063 137813474 `
- text utf8: native `utf8 10381800 233129102 ` LLVM `utf8 10381800 337576941 `
- text float_fmt: native `float_fmt 508981408 194555971 ` LLVM `float_fmt 508981408 223129574 `
- text float_parse: native `float_parse 557081635 153520340 ` LLVM `float_parse 557081635 188515094 `
- text cut: native `cut 1200000 369988080 ` LLVM `cut 1200000 954733614 `
- text hex: native `hex 725143115 114133095 ` LLVM `hex 725143115 211341449 `
- text zone_offset: native `zone_offset 798227171 69741862 ` LLVM `zone_offset 798227171 126782764 `
- text base64: native `base64 199658004 179059423 ` LLVM `base64 199658004 279687726 `
- text zone_load: native `zone_load 703324447 31689028 ` LLVM `zone_load 703324447 75210228 `
- text zone_civil: native `zone_civil 207478926 160431775 ` LLVM `zone_civil 207478926 222525410 `
- text zone_fmt: native `zone_fmt 38788427 218462997 ` LLVM `zone_fmt 38788427 322106206 `
- text debug: native `debug 898330193 538527534 ` LLVM `debug 898330193 635413187 `

### Output checksums

77 workloads print the same checksum on both backends, 0 differ.

