# Gemma 4 26B, the 8000 token read: arms against mlx-lm (task #811)

Date: 2026-11-23. Mac Studio (M3 Ultra), bf16 mode, 2 byte cache
(XO_MOE_WARM=1 XO_MOE_KV=bf16 XO_MOE_MODE=bf16 XO_MOE_STEP=fast
XO_MOE_AHEAD=1). Prompts: nat8000 (spec/core.md, 8000 ids, 1,480
distinct) and rep8000 (42 distinct). "out" is the md5 of the 40
generated tokens' lines; an arm is kept only with the same out.
Profiles: moetimes, a batch of 2560 at 5120 held, XO_MOE_TIDS natural
ids, XO_METAL_PROF=1.

Baseline (s297): Xo nat 1146 to 1148 ms, rep 1116 to 1117; mlx-lm
bfloat16 nat 1069 to 1081, rep 1051 to 1073 (second pass).

| Arm | Run | nat ms (r1, r2) | rep ms (r1, r2) | out | Kept |
|---|---|---|---|---|---|
| default | s300 | 1146, 1155 | 1137, 1122 | 97ed2331, 960be773 | |
| XO_MOE_XT=128 (xqmm128hb) | s300 | 1207, 1204 | 1172, 1172 | changed | no |
| XO_MOE_GU=1 (gate, up, geglu one run) | s301 | 1261, 1268 | 1231, 1227 | same | no |
| XO_MOE_AB=128 | s302 | 1159, 1160 | 1132, 1130 | same | no |
| XO_MOE_AB=512 (default 256: 1147, 1153; 1117, 1119) | s302 | 1142, 1145 | 1115, 1116 | same | noise |
| default | s305 | 1145, 1146 | 1119, 1117 | 97ed2331, 960be773 | |
| XO_MOE_QP=1 (xvnt1p) | s305 | 1135, 1132 | 1107, 1104 | same | yes |
| XO_MOE_NP=1 (gmmnbp) | s305 | 1136, 1136 | 1107, 1106 | same | yes |
| XO_MOE_QP=1 XO_MOE_NP=1 | s305 | 1125, 1122 | 1094, 1095 | same | yes |

Profile, a batch (s305): default xvnt1 24.6 ms (90 runs), qpermfb 4.2,
qpermbs 2.9, gmmnb 51.0; QP+NP xvnt1p 13.9 + xvnt1 11.0, gmmnbp 51.0,
no qpermfb or qpermbs. The expert product (xqmm64hb 125 ms) and the
attention products (gmmfb 45, gmmnb 51, xsoftb2 16) lead.

Why the losers lose: the 128 row tile (s300) 144.7 ms against 124.9 for
the expert product; the fused gate and up (s301) holds two W tiles and
two accumulators (occupancy), 129 ms for 30 runs against about 83 for
the 60 runs it replaces. A float4 xvnt1p (s304) changed nat's out and
saved 2 ms.

## One run attention, xfattb (s306, s307)

XO_MOE_FA runs the scores, the softmax and the mix of a key head's 32
query rows in one threadgroup (8 SIMD groups, 64 keys a step), the
output divided and stored in position order. All with XO_MOE_QP=1.

| Arm | Run | nat ms (r1, r2) | rep ms (r1, r2) | out | Kept |
|---|---|---|---|---|---|
| NP=1 (reference) | s307 | 1123, 1121 | 1091, 1091 | 97ed2331, 960be773 | |
| FA=1, online softmax | s306 | 1105, 1109 | 1076, 1077 | nat 4bffd465 | no (out) |
| FA=1, keys from the tile's first | s307 | 1109, 1109 | 1080, 1081 | nat 1a41f016 | no (out) |
| FA=2, exact (a max pass, xsoftb2's lane sums) | s307 | 1170, 1168 | 1154, 1147 | nat 1c57e0e4, 4c62277e | no |
| FA=4, exact on the sliding layers, NP=1 on the global | s307 | 1141, 1139 | 1110, 1110 | same | no (slower) |

Profiles (a batch of 2560 at 5120): the reference's attention products
112 ms (gmmfb 45.2, gmmnbp 50.7, xsoftb2 15.8; the 5 global layers 79.7
of it, the 25 sliding about 32). Online xfattb256 23.6 ms for the 25
sliding layers, xfattb512 75.3 for the 5 global; exact xfattb256 34.5
(the max pass repeats the scores), xfattb512 100.4. FA=4 keeps the ids
on both prompts and both rounds, so the exact form reproduces xsoftb2
and gmmnb's arithmetic on the 256 wide heads; FA=2's nat out differs
between rounds, so the 512 wide form has a race or an order that
changes run to run (open).

## Expert product and router (s308, s309)

All with XO_MOE_QP=1 XO_MOE_NP=1; ids equal in every row.

| Arm | Run | nat ms (r1, r2) | rep ms (r1, r2) | Profiled kernel |
|---|---|---|---|---|
| reference | s308 | 1123, 1123 | 1093, 1093 | xqmm64hb 124.6 ms, 90 runs |
| XO_MOE_DB=1 (xqmm64hd, two W tiles, one barrier a step) | s308 | 1130, 1131 | 1102, 1105 | xqmm64hd 127.7 |
| reference | s309 | 1138, 1151 | 1109, 1108 | rq8 13.8 ms, 30 runs |
| XO_MOE_RQ=1 (rq8t, 32 positions a tile, 160 threadgroups) | s309 | 1133, 1143 | 1107, 1114 | rq8t 13.9 |

The expert products run 7.3 TFLOP a batch (2560 positions, 8 experts,
3 products of 2816 by 704, 30 layers) in 124.6 ms: 59 TFLOPS, near the
tile's 70, so overlapping the W loads gains nothing. The router's float
product is not short of threadgroups either. s309's reference is 15 ms
above s308's: the Mac was busier, so only same run pairs compare.

| XO_MOE_XM=1 (expert tiles of 64 and 32 rows; reference XM=2: nat 1141, 1139, rep 1112, 1107) | s310 | 1143, 1137 | 1122, 1120 | ids same | no |
| XO_MOE_QW=1 (qmmwa, qmmwb: dense tiles of 128 positions by 128 W rows, 8 SIMD groups; reference nat 1147, 1139, rep 1105, 1105) | s311 | 1281, 1280 | 1247, 1246 | ids same; qmmwa 111.3 ms against qmm128ha 79.3, qmmwb 47.7 against 37.4 | no |
| XO_METAL_CONC=1 (concurrent encoder, a buffer barrier before each run except q/k/v, gate/up and expert gate/up pairs; reference nat 1174, 1161, rep 1134, 1130) | s312 | 1150, 1147 | 1111, 1117 | ids same; about 15 to 20 ms; profile unchanged (per-run times) | yes, opt in |
| XO_METAL_CONC=2 (CONC=1 plus q/k/v norms and the router norm beside the dense down; reference CONC=1 nat 1123, 1137, rep 1092, 1093) | s313 | 1117, 1115 | 1079, 1081 | ids same | yes, opt in |
| XO_METAL_CONC=3 (CONC=2 plus soft8 with the expert norm and xcnt, xbits beside xoff; reference CONC=2 nat 1115, 1111, rep 1080, 1080) | s314 | 1119, 1108 | 1073, 1071 | ids same; rep about 8 ms, nat within noise | marginal, opt in |
| XO_METAL_CONC=4 (CONC=3 plus attention sub-blocks in two score buffers, a sub-block's gmmfb beside the one before's gmmnbp; reference CONC=3 nat 1108, 1107, rep 1084, 1073) | s315 | 1095, 1096 | 1061, 1067 | ids same; batch unprofiled 377.9 against 387.6 ms | yes, opt in |
| XO_METAL_CONC=5 (CONC=4 plus a three-stage attention pipeline over three score buffers; reference CONC=4 nat 1101, 1100, rep 1063, 1064) | s316 | 1123, 1124 | 1085, 1088 | ids same; three large runs at once are slower | no |
| XO_METAL_CONC=6 (CONC=4 plus the router's norm beside the dense gate/up and its product beside the dense down; reference CONC=4 nat 1094, 1094, rep 1056, 1058) | s317 | 1094, 1098 | 1061, 1061 | ids same; no change | no |

## s318: same run against mlx-lm (2026-11-23)

Xo bf16 mode, 2 byte cache, XO_MOE_STEP=fast; mlx-lm bfloat16 (mlx26nat.py, the second of 2 passes). Each cell is rounds 1, 2.

| arm | nat 8000 ms | rep 8000 ms | out |
|---|---|---|---|
| Xo default | 1146, 1146 | 1117, 1116 | 97ed2331, 960be773 |
| Xo QP+NP | 1124, 1123 | 1093, 1094 | same |
| Xo QP+NP+XO_METAL_CONC=4 | 1081, 1078 | 1044, 1044 | same |
| mlx-lm bfloat16 | 1063, 1060 | 1049, 1038 | |

The repeated-ids read is level with mlx-lm; natural text is 18 ms behind (from 85 ms at the default).

## s319, s320: batch size (2026-11-23)

X_CHUNK (the largest batch) raised from 2560 to 4096; the default batch stays 2560. QP+NP+XO_METAL_CONC=4. Each cell is rounds 1, 2.

| XO_MOE_CHUNK | nat 8000 ms | rep 8000 ms | nat out | rep out |
|---|---|---|---|---|
| 2560 | 1080, 1079 | 1048, 1045 | 97ed2331 | 960be773 |
| 2667 | 1033, 1033 | 1012, 1011 | fe48b47d | 960be773 |
| 4000 | 1003, 1001 | 987, 985 | 7cef5283 | 960be773 |
| mlx-lm bfloat16, same run | 1082, 1079 | 1064, 1060 | | |

s320: the natural read's 40 greedy ids depend on the batch size on the default path as well (arms off: chunk 2560 and 4000 differ from the fourth id); at each size the arms' ids equal the default path's. All Xo runs share the first id with mlx-lm and differ from the second on (mlx-lm 236779,712,...; Xo 236779,4764,...). A default chunk of 4000 changes the natural text's greedy ids, so it waits on the owner (xw ask).

## s321: the new defaults (2026-11-23)

QP and NP on, XO_METAL_CONC 4 for batches of 512 or more (single steps and short batches take the serial encoder), against the old defaults (XO_MOE_QP=0 XO_MOE_NP=0 XO_METAL_CONC=0).

| | nat 8000 ms | rep 8000 ms | decode tok/s | 300 id prompt | out |
|---|---|---|---|---|---|
| new | 1087, 1084 | 1052, 1055 | 169.7 to 172.1 | 95 ms | same |
| old | 1148, 1145 | 1118, 1116 | 163.8 to 171.4 | 95 ms | same |

## s323: XO_MOE_FA on the new defaults (2026-11-23, decision #354)

| | nat 8000 ms | rep 8000 ms | nat out | rep out |
|---|---|---|---|---|
| FA 0 (default) | 1085, 1083 | 1051, 1053 | 97ed2331 | 960be773 |
| FA 1 | 1084, 1082 | 1050, 1050 | 1a41f016 (other ids) | 960be773 |
| FA 2 | 1157, 1169 | 1119, 1121 | 97ed2331 | 960be773 |

With the concurrent encoder and NP on, FA 1 is no faster and changes the natural text's ids, so it stays opt-in as it is, with no tolerance check built. (XO_MOE_SAVE writes only on moeprec's path, so no scores were compared.)

## s324, s325: where the natural read's extra time goes (2026-11-23)

s324, XO_METAL_PROF on a 2560 batch at 2560 held (new defaults, 4 batches): natural ids 348.0 ms unprofiled against repeated 341.5. The only kernel that differs is the expert product xqmm64hb, 124.3 against 115.6 ms (90 runs). Every other kernel is within 0.2 ms (qmm128ha 78.2, gmmnbp 51.7, gmmfb 45.3, qmm128hb 37.1, xsoftb2 17.4).

s325, the 8000 read, expert tiles, rounds 1 and 2:

| | nat ms | rep ms | out |
|---|---|---|---|
| 64 row tiles (default) | 1082, 1084 | 1050, 1052 | same |
| XO_MOE_XM=1 (64 and 32) | 1092, 1089 | 1060, 1059 | same |
| XO_MOE_XT=32 | 1136, 1135 | 1111, 1106 | same |

Smaller tiles lose more in the kernel's rate than they save in padding, so the natural text's xqmm64hb cost is not won back by tile size.

## s326: XO_MOE_GU=1, gate and up fused (2026-11-23)

xqmm64gu: the expert gate and up products in one run (two W tiles a step, two accumulators over one A tile) with geglub's arithmetic in the epilogue. Same outputs (nat 97ed2331, rep 960be773) and KCHECK PASS (836 kernels), but slower: nat 1147 and 1148 ms against 1085 and 1085, rep 1118 and 1116 against 1051 and 1051. Two causes are likely. The run holds 16 KB of threadgroup memory and two accumulators, so fewer groups fit. And it loses the overlap XO_METAL_CONC gives the two separate products. The arm stays opt-in (XO_MOE_GU, off).

## s327: XO_MOE_GU=2, geglu in the up product's epilogue (2026-11-23)

xqmm64hg: the up product loads the gate's finished tile (g_a) as a second cooperative tensor and stores geglu's result, so no geglub pass runs. It uses one W tile, as xqmm64hb does. Same outputs and KCHECK PASS (838 kernels), but slower: nat 1102 and 1105 ms against 1091 and 1086, rep 1057 and 1080 against 1055 and 1072. The up product now waits on the gate, and losing XO_METAL_CONC's gate/up overlap costs more than the 4.9 ms a batch geglub took. Opt-in, off.

## s328: 128 position expert tiles (2026-11-23, not kept)

xqmm128hb (xqmmhb_n<128>, XO_MOE_XT=128, expert scratch padded to 128 rows): a W tile is unpacked once for 128 positions. It is slower and the outputs change: nat 1143 and 1142 ms against 1093 and 1092 (13c330e1 against 97ed2331), rep 1097 and 1099 against 1055 and 1055 (3ed1a9ae against 960be773). The change was reverted; only this row stays.

## s329, s330: XO_MOE_W2=1, a W tile for two position tiles (2026-11-23, now the default)

xqmm64h2: each threadgroup takes tiles 2y and 2y+1. When both belong to one expert, each 64-wide W tile is unpacked into threadgroup memory once for both products; when they don't, the second expert's W tile is unpacked after the first product. The matmul2d shape and each tile's arithmetic are xqmm64hb's, so the outputs are the same (97ed2331, 960be773; KCHECK PASS, 840 kernels). Over s329b and s330 it won 10 of 12 pairs and tied 2. s330's 4 rounds averaged: nat 1083.8 against 1087.5 ms, rep 1048.3 against 1052.8. The default is now XO_MOE_W2=1 (0 restores xqmm64hb).

## s331: four position tiles a group (2026-11-23, not kept)

xqmm64h4 (W2=4): xqmm64h2 with four tiles a threadgroup. The outputs are the same, but it is slower in every round: nat 1129 to 1160 ms against 1080 to 1105 for W2=1, rep 1091 to 1112 against 1049 to 1069. A quarter as many threadgroups leaves the GPU underfilled. The change was reverted.

## s332: dense two tile W reuse (2026-11-23, not kept)

qmm128h2 (DW2=1): qmm128ha with two 128 position tiles a threadgroup sharing one unpacked W tile. The outputs are the same, but it is slower in all 4 rounds: nat 1102 to 1122 ms against 1079 to 1086, rep 1069 to 1071 against 1047 to 1050. The dense grid has half the threadgroups with twice the float accumulators each, which costs more than the halved unpack saves. The expert products gain from W2 because their tiles are padded and per expert. The change was reverted.

## s333: double buffered W tiles in xqmm64h2 (2026-11-23, not kept)

xqmm64h3 (W2=3): two W buffer pairs (32 KB of threadgroup memory), with the next k step unpacked while this step's products run, one barrier a step. The outputs are the same, but it is much slower: nat 1180 to 1192 ms against 1080 to 1093, rep 1141 to 1163 against 1048 to 1063. Four times the threadgroup memory cuts the threadgroups resident per core, which costs more than the barriers it removes. The change was reverted.

## s334: expert runs padded to 128 rows for xqmm64h2's pairs (2026-11-23, not kept)

xoffp (PA=1): each expert's run is padded to two 64-row tiles, so no tile pair spans two experts. The outputs are the same, but it is slower: nat 1152 to 1165 ms against 1085 to 1103, rep 1093 to 1119 against 1061 to 1066. At 2560 positions top 8 (20480 pairs over 128 experts), about 64 more padded rows an expert is about 8000 extra rows, roughly 40% more expert work, which costs far more than the second W unpack it removes. The change was reverted.

## s335: mlx dense products at 2560 positions (2026-11-23)

~/xo-ai/mlxdense.py: mx.quantized_matmul (4 bit, group 64, bfloat16) on the 26B dense shapes (25 sliding layers: q 4096, k 2048, v 2048, o from 4096; 5 full: q 8192, k 1024, v 1024, o from 8192; 30 shared MLP: gate and up 2112, down from 2112; k 2816). 30 layers sum to 123.9 ms a 2560 batch (48 to 87 TFLOPS a shape). xo's dense products (qmm128ha 78 + qmm128hb 37, s324) are about 115 ms, so the dense side is not behind mlx. The natural read's gap is the expert product: xqmm64hb 124.3 ms a batch on natural text against mlx's 111.6 (s324), about 12.7 ms over 3.1 batches, roughly the 36 ms nat gap to mlx-lm's 1048.

## s336: XO_METAL_PROF with W2=1 the default (2026-11-23)

A 2560 batch at 2560 held: xqmm64h2 126.2 ms nat and 115.5 rep (90 runs). qmm128ha 78.6 and 78.4, qmm128hb 37.2 and 37.2, geglub 5.2 and 5.3. The profiler serializes the kernels, so W2's gain (seen only unprofiled, s330) does not show. The extra 10.7 ms on natural text is in the expert product alone, with the same pair count, so the likely cause is more partly filled 64-row tiles (more experts touched a layer). The next step is to count them.

## s337 to s339: padding is the natural text cost; half tail tiles (2026-11-23, W2=5 now the default)

- s337 (XO_MOE_TSTAT=1, xcsave: each layer's expert counts read back by moetimes), a 2560 batch, 30 layers, 614400 pairs both ways. Natural text: 3163 experts used, 11487 tiles of 64, 120768 padded rows. Repeated: 1785 used, 10568 tiles, 61952 padded rows. 8.7% more tiles, 9.3% more xqmm64h2 time (126.1 against 115.3 ms).
- s338: the two size path (XM=1) does not help. xv64hb 103.4 + xv32hb 22.3 = 125.7 ms nat, since each 32 row tail tile still unpacks a W tile of its own.
- s339 (W2=5, xqmm64h5): xqmm64h2 where a tile whose expert's rows end in its first 32 (poff + cnt) runs a 32 row matmul2d on the W tile it already has. Profiled: 122.1 ms nat, 114.5 rep. Unprofiled 4 rounds, same outputs (97ed2331, 960be773; KCHECK PASS, 844 kernels): nat 1071 to 1075 ms against 1079 to 1084 (average 1073.3 against 1080.8), rep 1046 to 1047 against 1047 to 1048. W2=5 is the default.

## s340: 16 row tail products too (2026-11-23, not kept)

xqmm64h6 (W2=6): xqmm64h5 plus a 16 row matmul2d for tails of at most 16 rows. The outputs are the same, but it is slower: profiled 123.3 ms nat against h5's 122.1. Unprofiled nat 1075 to 1076 ms against 1071 to 1073, rep 1050 to 1052 against 1044 to 1047. The third pair of accumulators costs more than the 16 row tails save. The change was reverted.

## s341: mlx gather_qmm on xo's own expert counts (2026-11-23)

XO_MOE_TSTAT=1 now also prints each layer's 128 expert counts (TCNT). ~/xo-ai/mlxexp.py runs mlx's gather_qmm (4 bit, group 64, bf16, sorted indices; gate, up, gelu times up, down) on those counts, a 2560 batch, 30 layers. mlx takes 107.2 ms nat and 101.2 rep. xo, profiled, takes xqmm64h5 + geglub = 122.2 + 5.0 = 127.2 nat and 114.6 + 5.0 = 119.6 rep. That is about 20 ms a batch, roughly 60 ms an 8000 read: the whole remaining gap. mlx's kernel (affine_gather_qmm_rhs_nax, bm 32 or 64, bn 64, bk 64, wm 2 wn 2) masks rows past an expert's end instead of padding, pads its threadgroup W tile to BK + 8, and accumulates in float.

## s342: W tile rows padded to 72 (2026-11-23, W2=7 now the default)

xqmm64h7: xqmm64h5 with the threadgroup W tile 64 x 72 (strided tensor), as mlx's BK + 8 padding. The arithmetic is the same. Profiled: 120.5 ms nat (h5 122.2), 113.2 rep (114.6). Unprofiled 4 rounds, same outputs (97ed2331, 960be773; KCHECK PASS, 846 kernels): nat 1067 to 1070 ms against 1072 to 1073 (average 1068.3 against 1072.3), rep 1040 to 1042 against 1044 to 1045 (1040.8 against 1044.3). W2=7 is the default; the repeated read is now below mlx-lm's 1048 best.

## s343: dense W tile padded to 72 (2026-11-23, not kept)

XO_MOE_DPAD=1 (qmm128hap and qmm128hbp: qmmha_n and qmmhb_n with the W tile rows 72 wide, as s342). Profiled nat: qmm128hap 77.96 ms against qmm128ha 78.58, qmm128hbp 37.25 against 37.05; rep about the same. Under half a millisecond a batch, inside noise, so no unprofiled run. The dense kernels' 128 row A tiles keep the W loads from being the bound (8 simdgroups share one W tile). Reverted.

## s344: one matmul per simdgroup (2026-11-23, W2=8 now the default; both reads below mlx-lm)

xqmm64h8: xqmm64h7 where each of the 4 simdgroups runs its own 32 x 32 x 64 matmul2d (execution_simdgroup, as mlx's NAX tiles) on its quarter of the 64 x 64 tile, instead of one matmul2d over execution_simdgroups<4>. A simdgroup whose 32 rows are past its expert's end skips its product and store, so h5's 32 row tail case needs no second set of accumulators. Profiled: 111.0 ms nat (h7 120.5), 104.7 rep (113.2). Unprofiled 4 rounds, same outputs (97ed2331, 960be773; KCHECK PASS, 848 kernels): nat 1037 to 1038 ms against 1067 (average 1037.8 against 1067.0), rep 1014 to 1015 against 1041 to 1042 (1014.8 against 1041.5). mlx-lm's best is 1048: xo is now 10 ms faster on the natural read and 33 ms faster on the repeated one.

## s345: one matmul per simdgroup in the dense products (2026-11-23, XO_MOE_DSG=1 now the default)

qmm128sa and qmm128sb (qmms_n): qmm128ha and qmm128hb with each of the 8 simdgroups running its own 32 x 32 x 64 matmul2d (execution_simdgroup) on its piece of the 128 x 64 tile, the W tile 72 wide. Profiled nat: qmm128sa 69.9 ms (qmm128ha 78.6), qmm128sb 38.0 (qmm128hb 37.0); rep the same. Unprofiled 4 rounds, same outputs (97ed2331, 960be773; KCHECK PASS, 852 kernels): nat 1019 to 1024 ms against 1036 to 1040 (average 1021.0 against 1037.8), rep 996 to 1002 against 1014 to 1017 (999.3 against 1015.0). Against mlx-lm's 1048 best: 27 ms faster natural, 49 ms faster repeated.

## s346: per simdgroup dense split for the float output only (2026-11-23, no change)

XO_MOE_DSG=2: qmm128sa for the float output, qmm128hb kept for the bf16 output. Same outputs. nat 1020 to 1025 ms (one 1040 outlier) against DSG=1's 1018 to 1024, rep 996 to 998 against 993 to 1000: level. DSG=1 stays the default; DSG=2 remains selectable.

## s347: one matmul per simdgroup in the batch attention (2026-11-23, XO_MOE_ASG=1 now the default)

gmmfs and gmmnbs: gmmfb (scores) and gmmnbp (the mix, with its softmax sum and position order epilogue) with each of the 4 simdgroups running its own 16 x 32 matmul2d (execution_simdgroup, K dynamic) on its quarter of the 32 x 64 tile. Profiled nat: gmmfs 29.4 ms (gmmfb 45.3), gmmnbs 38.5 (gmmnbp 51.6); rep the same. Unprofiled 4 rounds, same outputs (97ed2331, 960be773; KCHECK PASS, 856 kernels): nat 980 to 990 ms against 1020 to 1022 (average 982.8 against 1021.0), rep 958 to 968 against 997 to 1002 (962.3 against 999.8). Against mlx-lm's 1048 best: 65 ms faster natural, 86 ms faster repeated.

## s348: two tiles at once in the expert product (2026-11-23, not kept)

xqmm64h9 (W2=9): xqmm64h8 with 8 simdgroups (256 threads), 0 to 3 on tile 2y and 4 to 7 on tile 2y + 1 at once, with two W tiles when the experts differ. Profiled 111.9 ms nat, 105.8 rep, against h8's 111.2 and 104.7: no gain, no unprofiled run. Reverted.

## s349: 128 x 128 dense tile with one matmul per simdgroup (2026-11-23, not kept)

qmmwsa/qmmwsb (QW=2): qmmw_n's 128 positions by 128 rows, each of 8 simdgroups a 32 x 64 piece, W tile rows 72 wide. Profiled nat: qmmwsa 80.1 ms (qmm128sa 70.1), qmmwsb 41.8 (qmm128sb 37.9); rep the same. Slower, no unprofiled run. Reverted.

## s350: softmax writes only the mix tile's keys (2026-11-23, not kept)

XO_MOE_STR=1: xsoftb2 writes a row's keys only in the range gmmnbs's 32-row tile reads (k0 to k1 with XO_MOE_ASKIP), not all S. Profiled xsoftb2 17.1 ms nat, 16.7 rep, against 17.6: under 1 ms a batch, too small to move the unprofiled read. Reverted.

## s351: a W tile for each expert in the expert product (2026-11-23, XO_MOE_W2=10 now the default)

xqmm64ha: xqmm64h8 with two W tiles; when tiles 2y and 2y + 1 have different experts both are unpacked between one pair of barriers a step (h8 unpacked them in turn, four barriers). Profiled 107.9 ms nat, 102.3 rep, against 111.2 and 104.7. Unprofiled 4 rounds, same outputs (97ed2331, 960be773; KCHECK PASS, 858 kernels): nat 971 to 975 ms against 977 to 980 (average 972.3 against 978.3), rep 947 against 955 to 956 (947.0 against 955.5). Against mlx-lm's 1048 best: 76 ms faster natural, 101 ms faster repeated.

## s352: register prefetch of the next step's W words in xqmm64ha (2026-11-23, not kept)

XO_MOE_W2=11: each thread loads the next k step's packed W words into registers before the current step's products. Profiled 111.2 ms against xqmm64ha's 107.9. Reverted.

## s353: the router product over 4 simdgroups a 32 x 32 piece each (2026-11-23, not kept)

rq8s (XO_MOE_RQ=2): rq8's 64 x 64 tile with each of 4 simdgroups running its own 32 x 32 piece (execution_simdgroup), W tile rows 68 wide. Profiled 14.7 ms nat and rep against rq8's 14.2. Reverted.

## s354: the score product over 64 rows a tile (2026-11-23, not kept)

gmmf6 (XO_MOE_ASG=2): gmmfs over 64 query rows a tile, each of 4 simdgroups a 32 x 32 piece. Profiled 26.9 ms against gmmfs's 29.4, but the 8000 read, 4 rounds, is slower: nat 975, 976, 975, 981 ms against 971, 971, 971, 970; rep 952, 953, 957, 952 against 946, 948, 952, 957. Same ids (97ed2331, 960be773); KCHECK PASS, 860 kernels in 6 sources. Reverted.

## s355 to s358: the norm and rotary passes 8 vectors a threadgroup, 4 values a lane (2026-11-23, XO_MOE_VN=1 now the default)

xvnt1p and xvnt1 ran a threadgroup of 32 threads a vector (about 41,000 threadgroups a layer for the queries), at roughly a sixth of the memory bound. xvnt8p and xvnt8 put 8 vectors in a threadgroup of 256 and give each lane 4 rotary pairs from float4 loads (the cosines and sines as two float4 loads), stores as ushort4 or float4 (the cache's kvs a value at a time).

- s355 (8 vectors a threadgroup only): xvnt8p 12.0 ms profiled against xvnt1p's 14.2.
- s356 (plus the vector loads, `a * c - b * sn`): xvnt8p 10.1 ms, but the natural text's ids changed (4b3ab899 against 97ed2331; rep the same).
- s357: the contraction decides the ids: `fma(a, c, -(b * sn))` and `fma(a, sn, b * c)` give 97ed2331, `fma(-b, sn, a * c)` gives af611c98.
- s358 (that form, and xvnt8 for the keys and values): profiled xvnt8p 10.1 ms and xvnt8 9.5 (60 runs) against 14.2 and 11.0. The 8000 read, 4 rounds: nat 964, 966, 965, 964 ms against 969, 969, 969, 968; rep 940, 941, 940, 941 against 945, 946, 947, 946. Same ids (97ed2331, 960be773); KCHECK PASS, 862 kernels in 6 sources.

## s359: the softmax 8 rows a threadgroup (2026-11-23, not kept)

xsoft8b2 (XO_MOE_SM8=1): xsoftb2 with 8 rows a threadgroup of 256, each lane's keys and sums as before. Profiled 16.9 ms against 17.6: under 1 ms a batch. Reverted.

## s360: the mix product 128 of hd a tile (2026-11-23, XO_MOE_NB2=1, then 2 in s361)

gmmnb2: gmmnbs over a 32 x 128 tile (each simdgroup 16 x 64), so a tile's scores are read hd / 128 times for hd / 64. Profiled 33.1 ms against 38.5. The 8000 read, 4 rounds: nat 960, 959, 959, 959 ms against 966, 965, 966, 965; rep 936, 936, 937, 937 against 943, 941, 942, 942. Same ids (97ed2331, 960be773); KCHECK PASS, 864 kernels in 6 sources.

## s361: the mix product 256 of hd a tile (2026-11-23, XO_MOE_NB2=2 now the default)

gmmnb4: gmmnb2 over a 32 x 256 tile (each simdgroup 16 x 128). Profiled 31.5 ms against gmmnb2's 33.1. The 8000 read, 4 rounds: nat 955, 956, 958, 955 ms against 960, 960, 959, 959; rep 933, 933, 932, 932 against 935, 936, 936, 937. Same ids; KCHECK PASS, 866 kernels in 6 sources.

## s362: the score product 128 keys a tile (2026-11-23, not kept)

gmmf2 (XO_MOE_FS2=1): gmmfs over a 32 x 128 tile (each simdgroup 16 x 64). Profiled 28.6 ms against 29.4: under 1 ms a batch. Reverted.

## s363: the expert count a threadgroup of 256, the norm 8 rows a threadgroup (2026-11-23, XO_MOE_SG8=1 now the default; task #836)

xcnt ran one SIMD group an expert (128 a layer), each reading all 20,480 picks; xcnt8 gives an expert a threadgroup of 256 and sums its 8 SIMD groups' counts (integers, exact). nrm8: nrm1 with 8 rows a threadgroup of 256 and float4 stores, the same products in the same order. Profiled xcnt8 0.9 ms against 4.8, nrm8 3.8 (60 runs) against 4.0. The 8000 read, 4 rounds: nat 944, 942, 944, 944 ms against 962, 955, 957, 959; rep 919, 920, 921, 920 against 933, 936, 939, 934. Same ids (97ed2331, 960be773); KCHECK PASS, 870 kernels in 6 sources. The read gains more than the kernel times: the count holds up the routing passes after it.

## s364, s365: the score softmax 8 rows a threadgroup (2026-11-24, XO_MOE_SB8=3 now the default; task #836)

xsoftb8 is xsoftb2 with 8 rows a threadgroup of 256. SB8=1 keeps each lane's scalar columns: the 8000 read nat 941 to 949 ms against 942 to 954, no gain. SB8=2 reads and writes 4 columns a lane (packed_ushort4): profiled 12.5 ms a batch against 17.7, but the row's sum adds in another order and the nat ids change (4436ff0d against 97ed2331); not kept. SB8=3 keeps the vector loads and stores and passes each 128 column chunk through threadgroup memory, so each lane adds columns lane, lane + 32, lane + 64, lane + 96 as xsoftb2 does: profiled 13.3 ms; the read nat 941, 936, 939, 944 against 947, 943, 947, 949, rep 915, 915, 918, 927 against 953, 923, 924, 932, same ids (97ed2331, 960be773); KCHECK PASS, 872 kernels. A row whose column count is not a multiple of 4 takes the SB8=1 path.

## s366: the router product 128 positions a tile (XO_MOE_RQ=3, not kept)

rq8m: rq8 (64 experts by 64 positions, W's 8 bit values unpacked into threadgroup memory each k step) with 128 positions a tile, so each unpacked W tile serves twice the positions, the same k order. Profiled 17.6 ms a batch (30 runs) against rq8's 14.5: slower, the larger tile halves the threadgroups (40 by 2 at 2560 positions) and the unpack was not the cost. Not kept; the code is not in the tree.

## s367: mlx gather_qmm on the expert products (2026-11-24, task #836)

~/xo-ai/mlxexpert.py: mlx 0.32.4 gather_qmm, 4 bit, group 64, bfloat16, sorted indices (mlx-lm's prefill path), 2560 positions by top 8 of 128 experts. gate 704 x 2816 1.239 ms (65.5 TFLOPS), up 1.214 ms (66.9), down 2816 x 704 2.477 ms (32.8); the 30 layers 147.9 ms a batch. xo's xqmm64ha (gate, up and down, 90 runs) 108.1 ms a batch at s363: 0.73 of mlx's time. With the dense products (108 against mlx's 123.9, s335), the products are about 291 of the 357 ms a profiled batch.

## s368 to s370: the expert products split, gate and up fused again (2026-11-24, task #836; none kept)

s368 (diagnostic, not in the tree): the down product given its own copy of xqmm64ha so the profile splits it. Gate and up 76.1 ms a batch (60 runs, 1.27 ms a run against mlx's 1.24), down 31.6 ms (30 runs, 1.05 ms against mlx's 2.48). The gate and up products are where xo is level with mlx.

s369: XO_MOE_GU=1 (xqmm64gu) and GU=2 (xqmm64hg, geglu in the up product's epilogue on xqmm64hb's one-expert tile), timed again against today's default (W2=10, xqmm64ha): nat GU 0 939, 935; GU 1 1038, 1038; GU 2 958, 956; rep 912, 910 against 1008, 1009 and 932, 932; same ids. Still slower.

s370: GU=3, xqmm64hag: xqmm64ha (two experts' W tiles a step) with xqmm64hg's geglu epilogue. nat 952, 953, 953, 953 against 944, 940, 935, 935, with other ids (d6da0ade against 97ed2331); rep 939, 927, 928, 928 against 912, 911, 911, 913. KCHECK PASS, 874 kernels. Not kept; the code is not in the tree.

## Correction to s367 (2026-11-24)

s367's mlxexpert.py spreads 20,480 picks evenly at random over the 128 experts; the read's real routing is uneven, and mlxexp.py (s34x) runs gather_qmm on the read's own counts: 107.2 ms a batch nat, 101.2 rep. Set against that, xo's expert products (108.1 ms nat at s363, plus about 2.5 ms of geglub) are level with mlx, not 0.73 of its time; the s368 split (down far faster, gate and up level) was likewise against the even spread.

## s371: Xo against mlx-lm, back to back (2026-11-24)

The 8000 read as s297, Xo built at 6c03b091bc (today's defaults) and mlx-lm bfloat16 (~/xo-ai/mlx26nat.py, its second pass), alternating, 3 rounds, load average 6.7 to 9.6. Xo nat 952, 953, 958 ms, rep 926, 930, 931; then 40 tokens at 164.7 to 169.3 tok/s. mlx-lm nat 1086, 1088, 1099 ms, rep 1078, 1077, 1091 (first pass 1206 to 1250); then 118.4 to 133.6 tok/s; peak 16.1 GB. Xo's read takes 0.87 of mlx-lm's time on natural text (953 against 1088, the medians) and 0.86 on repeated ids (930 against 1078); generation is about 1.3 times mlx-lm's rate.

## s372 to s375: the expert side's gather, combine and activation passes (2026-11-24, task #857)

Ceilings first (s372, the nat 8000 read unprofiled at 6c03b091bc, a pass skipped with XO_MOE_NOP, 3 rounds): all passes 963, 960, 959 ms; no gather (xgatherb) 940, 933, 935; no combine (xcombb) 941, 932, 935; neither 922, 920, 922; no activation (geglub) 933, 936, 943. So a fold could save at most about 25, 25 and 20 ms of 960.

Not kept, s374: the three passes with a threadgroup of 256 for 8 rows (the launch nrm8 and xsoftb8 gained from; XO_MOE_GC8 bits 1, 2, 4). Ids unchanged (nat 97ed2331, rep 960be773); nat 948 to 954 ms with none, 949 to 951 with the gather, 952 to 953 the combine, 950 to 952 the activation, 953 to 954 all three; rep 926 to 927 against 929 to 938. The passes are bound by the 115 MB they move a layer, not by their launch.

Not built, s375: the gather folded into the gate and up products needs their input copied to threadgroup memory a step (rows of one expert are not adjacent in position order). A probe of that copy alone (xqmm64has: xqmm64ha with both position tiles' 64 by 64 of a staged from the gathered buffer, W tiles 64 wide to fit 32 KB; same ids) reads nat in 1162 to 1166 ms against 948 to 953 and rep in 1127 to 1129 against 927 to 930: about 210 ms more for a pass whose ceiling is 25. The combine cannot fold into the down product's store: tiles of different experts would add into one position's row at once, and in no fixed order.

## s376: the expert products' W tiles in device memory (2026-11-24, task #859, not kept)

xqmm64hav (XO_MOE_WD=1, gate and up): xqmm64ha with its two W tiles unpacked into a part of a device buffer of the threadgroup's own, the barriers on device memory, to see whether the primitive reads a device tile faster than a threadgroup one (s375's staged input cost 210 ms). Slower: nat 997 to 1008 ms against 950 to 957, rep 973 to 975 against 931 to 935, and the nat ids differ run to run (4436ff0d, 368cdd36, 2186a4c2 for 97ed2331), so the device barrier does not order the unpack and the product as the threadgroup one does. Threadgroup memory stays the W tile's place.

## s377: the large options sized (2026-11-24, task #860; probes, not in the tree)

The 8000 read, 3 rounds, load average 6.2 to 10.1; the default nat 962, 957, 955 ms (97ed2331), rep 937, 931, 938.

- The expert products split (xqmm64hap, timing only, the values are wrong): no W unpack after a product's first step nat 898, 898, 896, rep 893, 890, 892; no multiply nat 724, 715, 713, rep 697, 698, 700. So of the read's 958 ms the expert products' unpack is at most about 60 and their matmul2d runs about 243.
- A k step of 128 for gate and up (xqmm64hak: half the steps and barriers, W tiles 64 by 128; the bfloat sums round at other points): nat 1082, 1064, 1063 with other ids (40f57c21), rep 1035, 1036, 1034. About 105 ms slower.
- XO_MOE_SB8=2 (the softmax's reordered sum, closed by its ids, 4436ff0d): nat 964, 956, 953, rep 930, 929, 934: no gain unprofiled.

The rep ids stay 960be773 even with the unpack or the multiply skipped, so the rep read's ids do not check the expert products; the nat ids do.

## s378, s379: expert padding, a cheaper W unpack, the attention side's ceilings (2026-11-24, task #861)

Padding, from s341's per layer expert counts (the nat read, a 2560 batch, 30 layers): 614,400 pairs, 3,163 experts used; rounding each expert's rows to the 32 the product computes pads 57,024 rows (9.3%), to 16 25,888 (4.2%); rep 28,576 (4.7%) and 13,088. A 16 row tail could spare about 5% of the expert multiply (243 ms at s377), 12 ms at most, and only if a SIMD group that ends early frees its cores while its threadgroup's others run on. Not built.

Kept, XO_MOE_UQ=1 (the default): xqmm64hau, xqmm64ha with xw_unpackq: a thread's 4 words of a W tile are one row's, so it reads the row's scale and bias once and the 4 words as one vector. Same ids (nat 97ed2331, rep 960be773). s379, 4 rounds, load average 33 falling to 10: nat 945, 948, 947, 947 ms against 950, 949, 951, 950; rep 925, 925, 922, 923 against 925, 926, 924, 929. s378 (load 14 to 57): nat 974, 979, 963 against 985, 980, 972. About 3 ms.

Attention ceilings by leaving a pass out (s379, nat, timing only): no xvnt8 945, 946, 945, 946 ms against 950 (5 ms at most). The others do not size their pass: with no scores product (XO_MOE_AP=1) or no xvnt8p the read takes 686 to 689 and 639 to 642 ms with one output (168cacce), so the values downstream collapse and the experts' routing with them; no softmax (AP=2) reads slower, 968 to 971; no mix product (AP=4) 923 to 924. For those the profile's figures stand (a batch: gmmnb4 32, gmmfs 29, rq8 14.5, xsoftb8 13, xvnt8p 10 ms).

Not kept, s380: the same unpack for the dense products (qmm128ua and qmm128ub, XO_MOE_DUQ=1: a thread's 2 words as one vector, scale and bias once). Same ids; 4 rounds, load average 13 to 18: nat 966, 959, 966, 959 ms against 954, 957, 964, 957; rep 936, 937, 933, 933 against 946, 946, 932, 936. No gain on nat.

## s381, s382: the server's prefix reuse and its read's piece (2026-11-24, task #876)

`metal serve` on Gemma 4 26B at 8e20dc6564, the server's defaults, a chat request of 9,821 prompt tokens (30,000 characters of spec/core.md and a question, ~/xo-ai/pre26.py), 8 tokens generated, two rounds, load average 10 to 14; times from the server's log line.

Prefix reuse (serve.xo take_session): the same request again runs 1 token in 6.1 to 6.4 ms (9,820 from cache, "cut"), 58 to 62 ms for the whole request at the client; another question after the same document runs 12 tokens in 31 to 33 ms (9,805 from cache); the first question again 16 tokens in 40 ms.

The cold read by PIECE (serve's fifth argument, the positions read a turn so other conversations generate between turns; the default is 256):

| PIECE | cold read of 9,821 tokens, ms | the last turn, ms |
|---|---|---|
| 256 (the default) | 3604, 3473 | 226, 221 |
| 1024 | 1462, 1409 | 115, 115 |
| 2560 | 1221, 1176 | 288, 289 |
| 5120 | 1260, 1198 | |
| 16384 (one turn) | 1203, 1166 | |

At the default a served cold prompt reads at about 2,800 tokens a second, a third of the 2560 batch's rate: the batch path's kernels start at 512 positions and its tiles fill at 2560. A turn holds other conversations for about 94 ms at 256 (3.5 s over 38 turns), about 150 at 1024, 290 to 310 at 2560.

## s383: the scores product over wider tiles (2026-11-24, task #876, not kept)

gmmfs2 and gmmfs4 (XO_MOE_ASG=2 and 3): gmmfs over 128 and 256 keys a tile (each simdgroup 16 by 64 and 16 by 128), as gmmnb2 and gmmnb4 widened the mix. Same ids. 3 rounds, load average 9 to 13: nat 957, 953, 954 ms with gmmfs; 960, 955, 963 with gmmfs2; 986, 983, 981 with gmmfs4. rep 930, 928, 928; 937, 932, 933; 955, 956, 954. The code is not in the tree. (A 16 row tail for the expert tiles was s340, not kept.)

## s384, s385: the generation step (2026-11-24, task #876; a profile, no change)

At 187f8d7d67, `moe` with the step fast, 2 rounds: after a 28 token prompt 227.1 to 236.6 tokens a second (4.23 to 4.40 ms a token); after the 8000 token nat prompt 170.5 to 176.7 (5.66 to 5.86 ms). The step in flight ahead (XO_MOE_AHEAD=1) or not makes no difference here.

The step's kernels (moetimes, XO_MOE_TN=1, XO_METAL_PROF=1, 30 steps, us a step over its 30 layers): at 64 positions held 4384 us unprofiled, 4916 profiled: xmdh 891, qlin3r4 634, xdown 519, mlphr2 457, qlin 453, xw1 400 (1 run), xattend 328, xfin1 266, xscores 241, xnr1 237, xqkvn1 183, rank32 122. At 8000 held 5608 us unprofiled, 6442 profiled: the same but for the attention, xattend3 855, xscores4 704, xasum4 271, xssoft 222 (2052 against 569). So a step is about 11 kernels a layer of 4 to 30 us each, and 8000 held positions add about 1.2 to 1.5 ms of attention.

The 26B default is 2560 from task #884 (owner, 2026-11-24, question #381). With no PIECE argument the same request's cold read takes 1196 and 1164 ms, and the server's reply digest on guess.py's five prompts is sv26's (11acbf39b0c5, twice).

## s387: a generating conversation while the server reads another's cold prompt (2026-11-24, task #885)

~/xo-ai/conc26.py against `metal serve` at c0be62c5f0: conversation A streams a 2,175 token reply; one second after its first piece B sends a cold prompt of 9,826 tokens (8 generated). A's pieces (one a token) are timed at the client. Two rounds a PIECE, load average 8 to 10. Before B, A gets 210 to 217 pieces a second (gaps 4.6 to 4.7 ms).

| PIECE | B's request, ms | A's pieces during B | A's gaps during B, ms: median, largest | A's whole reply, ms |
|---|---|---|---|---|
| 256 | 3840, 3805 | 49, 48 | 90, 250 | 15304, 15143 |
| 1024 | 1605, 1581 | 21, 20 | 121, 165 | 12993, 13019 |
| 2560 (the 26B default) | 1346, 1317 | 16, 15 | 11, 323 (319) | 12782, 12947 |

So at 2560 A's longest wait is about 320 ms for 250 at 256 (whose last turn is the long one), B is answered 2.5 s sooner and A's own reply ends 2.3 s sooner. In the second after B, A runs at 177 to 191 pieces a second (5.2 to 5.6 ms), below its rate before B: not looked into here.

## s389, s390: the generation step's attention at 8000 positions held (2026-11-24, task #885; no change)

Ceilings (s389: moetimes, XO_MOE_TN=1, XO_MOE_TPOS=8000, a pass left out with XO_MOE_NOP, the unprofiled step, 3 rounds; timing only): whole 5551, 5923, 5775 us; no softmax (xssoft) 5456, 5462, 5393; the mix's chunks unsummed (no xasum4) 5492, 5392, 5384; neither 5255, 5763, 5382; no scores 5058, 4933, 5068; no mix 4636, 4554, 4786. The whole step varies by about 370 us between rounds, so the softmax and the chunk sum are each worth at most 0.1 to 0.4 ms of a 5.7 ms token, the scores about 0.7 and the mix about 1.1.

The shapes the tree already has for the scores and the mix (s390: `moe`, 200 tokens after the 8000 token nat prompt, 3 rounds): the default 174.8, 175.5, 175.3 tokens a second; a key head at a time (XO_MOE_G=1) 119.2, 119.4, 119.2; 128 keys a chunk of the mix (XO_MOE_PER=128) 143.8, 143.5, 143.5; 32 keys a chunk 174.0, 174.2, 173.3 (other output, the chunk being part of the arithmetic); a key's dot over 2 lanes (XO_MOE_SL=2) 157.0, 157.1, 153.5. A fusion of the softmax or the chunk sum into a neighbour needs a threadgroup a head, so longer loops a lane, which is what the slower shapes have; not built.

The short step's largest kernel, xmdh (0.89 ms a token: the 8 chosen experts' gate and up, the dense down and the experts' softmax in one run), has no unpack to split: it takes the 4 bit words' dot directly. By the tensors' sizes in the model's files a token's step reads about 0.94 GB of dense weights, 8 of 128 of the experts' 12.8 GB (0.80 GB) and the 0.47 GB output table: about 2.2 GB in 4.3 ms, about 500 GB a second (an estimate from tensor names, not a measured figure).

## s391 to s396: the step by positions held, the weights' read alone, PIECE above 2560 (2026-11-24, task #887; no change)

A conversation's rate after another's read (s391, ~/xo-ai/conc26b.py, A's pieces in each second of its 2,175 token reply, two rounds): alone 220, 196, 192, 198, 192, 192, 194, 189, 189, 187, 179 and 209, 187, 185, 173, 159, 179, 183, 183, 184, 183, 180; with a 15 token B at 1 s the same curve (218, 183, 191, 192, ...); with the 9,825 token B 215, 6, 130, 181, 188, 187, ... So the 177 to 191 a second s387 saw after B is A's own curve, not B's doing.

That curve is the step's time by positions held (s392, moetimes, XO_MOE_TN=1, unprofiled, two rounds, us): 32 held 4123, 4107; 64 4215, 4153; 128 4376, 4351; 192 4559, 4537; 256 4830, 4659; 320 4823, 4821; 384 4965, 4901; 512 4865, 4708; 768 4869, 4822; 1024 4954, 4935; 2048 5124, 4985; 4096 5255, 5152 (8000: 5551 to 5923 at s389). Below 512 held the attention is xscores and xattend (profiled 233 and 275 us at 32, 341 and 1008 at 384); from 512 xscores4, xssoft, xattend3 and xasum4 (1179 in all at 512). With the long path from 256 (XO_MOE_ROWS=256, s394) the profiled attention at 320 held is 1115 us against 1187 to 1195, about 0.1 ms of a 4.8 ms token between 256 and 512 held only; XO_MOE_ROWS also places the read's cut, and the two paths add in different orders, so the switch stays at 512.

The weights' read alone (s395, moebw, a probe not in the tree: a SIMD group a row adds the row's 4 bit words; 10 runs, the best, 3 rounds): every expert's gate and up of all 30 layers, 7,612 MB in 7238 to 7274 us, 1046 to 1051 GB a second; the first 8 experts a layer (a token's share, 60 runs), 475 MB in 703 to 707 us, 671 to 675 GB a second. xmdh, which takes those words' dots and the dense down besides, is 891 us profiled (s385): within about a quarter of reading them. At the full rate the about 2.2 GB a token (s389's estimate) would take 2.1 ms, at the 8 expert rate 3.3; the step takes 4.1 to 4.3.

PIECE above 2560 (s396, the cold read of 9,826 tokens, two rounds, ms): 2560 1213, 1173; 3072 1215, 1190; 4096 1183, 1155; 5120 1238, 1201. No faster; 2560 stays the 26B default.

## s397 to s400: the generation step: its weights' read by tensor, a launch's cost, xattend8 (2026-11-24, task #889)

The step's 4 bit words read alone, a tensor group at a time (s397, moebw, a probe not in the tree; a SIMD group a row, 30 layers, the best of 10, 3 rounds, us): q, k, v 353 MB in 1075, 1072, 719; o 201 MB in 510, 508, 384; gate, up 178 MB in 686, 684, 516; down 89 MB in 305, 304, 221; the 8 experts' down 237 MB in 859, 860, 860; their gate and up 475 MB in 1064, 1065, 1070; all of them 1,536 MB in 3168, 2904, 3026 (484 to 529 GB a second). The step's own kernels are no slower than this plain read of their words (profiled, s385: qlin3r4 634, qlin 453, mlphr2 457, xdown 519, xmdh 891), so the read in this shape is no floor under them, and they have no slack against it.

A launch (s398, generation after a 28 token prompt with XO_MOE_NOP more launches of one thread a layer, 3 rounds, us a token): none 4428, 4344, 4287; 4 more 4484, 4684, 4513; 8 more 4782, 4755, 4734. About 1.7 us a launch: the step's 11 a layer are about 0.56 ms of a token, and one fewer saves about 0.05 ms beyond its work. No fusion was built.

Kept, XO_MOE_AT=8 (the default): xattend8, the short step's mix (below 512 positions held) with a SIMD group 8 of a head's values, so a key's exponential is made once for the 8 (xattend made it for each value: 4,096 groups a layer each taking every key's exponential; profiled 275 us a token at 32 held, 1008 at 384). Each value's terms are added in xattend's order and the outputs are the same (digests d9b6154b and 31555013 in every arm). s399 and s400, 3 rounds each, load average 13 to 15, tokens a second: after 300 tokens of the nat prompt (150 generated, 300 to 450 held) 221.4 to 227.0 against 194.5 to 202.0; after a 28 token prompt (101 generated) 237.1 to 244.6 against 226.3 to 234.9. 4 values a group 220.8 to 224.4 and 231.6 to 235.6; 16 a group 222.1 to 222.7 and 241.3 to 243.8: 8 is kept.

## s401 to s404: attend8 for the small models, the short scores, the paths' switch (2026-11-24, task #892)

Kept, XO_GEMMA_AT=8 (the default): attend8 in gemma.metal, attend (the step's mix of Gemma 4 E2B and E4B below 1,024 keys seen) as xattend8: a key's exponential made once for 8 of a head's values. Same outputs (digests 82d27656 and 4680982f on E2B, a34ae2ff and 52c20897 on E4B, in both arms). s401, `gemma` (not fast), 3 rounds, load average 9, tokens a second: E2B after 300 tokens (150 generated) 252.2, 253.3, 249.8 against 243.3, 247.6, 243.8; E2B after a 28 token prompt (124 generated) 264.7, 263.6, 262.5 against 258.5, 264.4, 261.1; E4B after 300 tokens 166.1, 164.6, 161.6 against 164.2, 162.8, 162.6 (no change: its step takes the key head products).

Not kept, s402: the 26B short step's scores a lane a key (xscores4 below 512 held, XO_MOE_S4S=1). Same digests; after a 28 token prompt 236.5, 232.2, 233.5 tokens a second against 236.2, 240.4, 237.3; after 300 tokens 223.8, 222.2, 222.3 against 215.8, 223.3, 214.5. No clear gain.

The paths' switch with xattend8 (s403, the step's attention kernels profiled, us a token, two rounds; the short path forced by XO_MOE_ROWS=4096): at 384 held the short path 785 to 806; at 512 the long 1181 to 1187, the short 922 to 982; at 640 1227 to 1228 and 1062 to 1076; at 768 1242 to 1272 and 1253 to 1289; at 1024 1330 to 1343 and 1500; at 1536 1365 to 1418 and 1585 to 1620. They cross near 768 now (near 300 before xattend8). Not changed, s404: with XO_MOE_ROWS=768 generation after 520 tokens (200 generated) is 214.8, 217.3, 216.0 tokens a second against 210.1, 211.9, 211.6 and the 8000 read keeps its time and ids (nat 97ed2331, rep 960be773), but that generation's output differs (524ec92a against 9db02bc0): the two paths add in different orders, so the switch is part of the arithmetic.

## s405 to s407: E4B's step, the chunk sum 16 values a group, SmolLM2's attend (2026-11-24, task #894)

E4B (s401's flat result): its one conversation step takes the same branch as E2B's (scores, then attend8 below 1,024 keys seen); the mix is a smaller share of its 6.1 ms token (42 layers), so attend8's gain is inside the rounds' spread. gbatch's profile (s405, XO_METAL_PROF, one conversation at 300 to 400 held) covers the batch path's kernels, not that step: E4B mlp8n 2230 us a token, attend3b 1536, qlin 1166, qlinp 947, qlin3q 832, plgf32p 732, ssoftb 318, scoresb 286, qkvnormb 284, asum 210; E2B attend3b 1297, mlp8n 1209, qlin 822, qlinp 564, qlin3q 484, plgf32p 425, ssoftb 264, scoresb 230, qkvnormb 230, asum 175.

Kept, XO_MOE_AS=16 (the default): xasum16, the 26B long step's chunk sum (from 512 held) with a SIMD group 16 of a head's values (xasum4: 4), each value's chunks added in xasum4's order. Same outputs (7f2af37c, 3cffffb4). s406, 200 tokens after the nat prompt's first 1,100 and 8,000 tokens, 3 rounds, tokens a second: at 8,000 176.5, 176.5, 177.7 against 173.3, 173.3, 176.7; at 1,100 199.6, 199.6, 200.4 against 199.1, 199.3, 200.0.

Not kept, s407: attend8 for SmolLM2 (llama.metal's attend, 576 groups a layer). Same outputs; `gen`, 3 rounds: 64 tokens 770.3, 765.6, 782.3 tokens a second against 782.6, 761.2, 787.9; 400 tokens 717.7, 720.2, 707.5 against 717.7, 717.5, 713.9. No change; the code is not in the tree.

## s408 to s413: batched generation, several conversations on 26B, mlx-lm again (2026-11-24, task #895)

Kept, attendb8 (under XO_GEMMA_AT=8, the default): gemma.metal's attendb, the batched step's mix below 256 keys seen (several conversations generating together), with a key's exponential made once for 8 of a head's values, as attend8. Same outputs (3f2a0713 on E2B, 288c71d6 on E4B, in both arms). s411, gbatch after a 28 token prompt, 150 tokens a conversation, 3 rounds, load average 8, tokens a second in all: E2B 4 conversations 553.6, 549.0, 548.9 against 526.6, 535.9, 529.7; 8 conversations 1035.3, 1005.8, 1043.5 against 996.2, 967.6, 964.2; 16 conversations 1727.2, 1726.0, 1779.3 against 1512.1, 1209.7, 1590.6. E4B 4 conversations 358.7, 324.9, 357.8 against 345.3, 344.1, 346.3; 8 conversations 686.7, 679.3, 694.6 against 654.3, 643.4, 655.9; 16 conversations 1193.6, 1177.0, 1198.8 against 1071.2, 1080.5, 1088.5.

Not kept: the 26B mix's chunk at 16 or 32 keys (s408, XO_MOE_PER; 200 tokens after 600, 1,100 and 4,000 tokens: 64 keys 204.8 to 208.6, 200.6 to 203.4, 187.7 to 193.5 tokens a second; 32 keys 197.5 to 201.6, 188.8 to 196.6, 183.8 to 188.1; 16 keys 204.9 to 210.9, 196.9 to 202.8, 183.1 to 193.5). attend3c (s410: attend3b, the batched mix from 256 keys seen, with 4 keys' loads before their terms): profiled 1536 us a token against 1267, and slower at 1 and 8 conversations; not in the tree. In E2B's batched step the weights' products are 7.1 of 8.6 ms a batch (s409: wq1 at 4 conversations, qmrti16 at 8), attend3b 1.3 ms whatever the batch.

The 26B server with several conversations generating (s412, ~/xo-ai/conc26c.py, 8 slots of 2,048 positions, 397 pieces a conversation, two rounds, pieces a second while all generate): one 208.8, 210.2; two 206.6, 208.6 in all (103.3 and 104.3 each); four 208.8, 208.5 in all (52.0 to 52.3 each). xlm.xo's multi makes a step a conversation, one after the other: the total does not grow with the conversations (E2B's batched step: 549 to 554 at 4 for about 260 alone).

Xo against mlx-lm again (s413, Xo's 26B kernels as at 588213b6df, mlx-lm bfloat16 by ~/xo-ai/mlx26nat.py, back to back, 2 rounds, load average 4 to 7, 100 tokens generated by Xo): a 300 token prompt, Xo 92 and 97 ms then 222.7 and 226.4 tokens a second, mlx-lm 100 and 77 ms (first pass 277, 224) then 108.4 to 128.4 and 167.8 to 168.4; the 8000 nat prompt, Xo 949 and 947 ms then 166.5 and 177.2, mlx-lm 1127 and 1082 ms then 110.9 to 134.7 and 136.6 to 138.5; the 8000 rep prompt, Xo 924 and 924 ms then 172.3 and 176.1, mlx-lm 1103 and 1067 ms then 117.8 to 135.4 and 136.2 to 138.2.

## s414 to s419: the short read (2026-11-24, task #896; no change)

A read below 512 positions does not take the bf16 batch path's kernels (bfa in moe.xo asks 512). Its profile (s414, moetimes, us a batch): 300 positions 102,185 unprofiled, 81,557 profiled: xqmmh (the experts' products, float) 40,639, qmm64h (dense) 22,269, rq8 4,073, gmmnr 2,896, gmmfr 2,821, xsoft 1,575, qperm 1,473; 511 positions 138,309 and 117,974: xqmmh 57,728, qmm128h 32,032. An expert product run is 451 us at 300 positions for 1,200 at 2,560: a run unpacks every used expert's W whatever its rows.

XO_MOE_ROWS (the step's short and long attention) does not move that threshold: the 300 and 500 token reads take 89 to 101 and 114 to 126 ms at 512, 256 and 128 alike (s415).

A probe not in the tree, XO_MOE_BFN (the positions from which a batch takes the bf16 path; 512): from 256 the 300 token read takes 74, 70, 76 ms against 91, 93, 91 and the 500 token read 90, 94, 88 against 118, 117, 118 (s416); a 256 token read 69 to 71 against 87 to 92 (s417). Below 256 the path is wrong, not only rounded: with XO_MOE_BFN at 128 or 64 prompts of 100, 150 and 200 tokens all give one output (8ab8363e) (s417). From 256 the outputs differ from the default's from the first tokens at 256, 300 and 511 positions and after 21 at 400 (s418). Against float32 a token at a time (s419, moeprec, the last position's scores; the largest difference in parts in a million of their RMS): 300 positions 736,070 from 512 and 1,082,785 from 256 (the same pick false in both); 400 positions 632,675 and 833,875 (the same pick true in both); 700 positions 875,123 in both. So from 256 the reads of 256 to 511 positions are about a fifth faster with a somewhat larger rounding error; which positions take which arithmetic is the owner's choice, and the default stays 512.

The push queue's xostale job (exit 1 at 7508414992 and 489f744006) is pushq.sh's question whether the worktree's bin/xo is stale (scripts/xoclicheck): 1 is yes, and the xobuild job that follows rebuilds it. Not a failure.

## s420: what a batched step for several conversations could give on 26B (2026-11-24, task #896; a sizing, nothing built)

The batch a conversation's guesses already run as (consecutive positions of one conversation, moetimes at 300 held, the step fast, two rounds under a load average of 60, us a batch unprofiled): 1 position 4467, 4312 (the fused step); 2 positions 12081, 11871; 4 positions 13106, 13921; 8 positions 16303, 16335; 16 positions 24002, 24048. A token: 4.4 ms alone, 6.0 at 2, 3.3 to 3.5 at 4, 2.0 at 8, 1.5 at 16. So a batched step with today's small batch kernels would be slower than a step each for 2 conversations, about 1.3 times the total at 4, 2.15 at 8 and 2.9 at 16. The batch's cost is wq1, the dense products (6611 to 7006 us at 2 and 4 positions, 8709 to 8974 at 8, 16434 to 16598 at 16, where the fused step's dense kernels are about 2,000), then xmlpw (1298 to 6276) and xdown (799 to 4094).

A step for several conversations needs 7 kernels with a row's own slot and position (the cache write; the short path's scores and mix; the long path's scores, softmax, mix and chunk sum's callers) and the attention in two sub-batches where rows lie on both sides of 512 held. Not started: at 2 to 4 conversations it gains little until the small batch's dense products are faster.

## s421, s422: small batches' dense products; the bf16 path below 256 (2026-11-24, task #899; probes, no change)

The dense products of a batch of 2 to 32 positions (s421, moetimes at 300 held, profiled us a batch, two rounds): by wq1 (the default below 64 positions; 4 positions a thread) 6,656 to 6,680 at 2 positions, 7,046 to 7,126 at 4, 9,337 to 9,456 at 8, 19,539 to 19,829 at 16, 34,911 to 35,042 at 32; by the 16 position tiles (qmm16h, XO_MOE_TILEN=2, a probe) 14,554 to 15,542 whatever the batch. The whole batch unprofiled: 2 positions 11,957 and 12,630 against 22,041 and 21,843; 4 positions 13,158 against 23,691; 8 positions 15,925 against 26,268; 16 positions 23,716 against 31,250; 32 positions 66,681 and 60,849 against 62,285 and 61,996. The tiles pay about 14.5 ms a batch to unpack every dense W (and the output table), so wq1 stays below 32 positions; neither brings 2 to 4 rows under a step each (4.4 ms a row), and the per row kernels for several conversations were not built.

The bf16 batch path below 256 positions (s417's one output for every prompt): wq2 takes the 16 position tiles below 256 positions whatever the types of a and c, so the bfloat buffers of the bf16 path are read as float. With the 64 position bfloat tiles whenever a or c is bfloat (the probe ~/xo-ai/bfn-probe.diff, not in the tree) and XO_MOE_BFN=64 the outputs are a prompt's own again (b49eb30a, fa234340, bf154e3e for 100, 150 and 200 tokens), and the reads take 54 and 62 ms against 64 at 100 tokens (a first run 139), 61 and 67 against 76 and 73 at 150, 82 and 67 against 90 and 84 at 200. moeprec, the largest score difference against float32 a token at a time in parts in a million of the RMS: 100 positions 1,771,317 from 64 for 1,921,242 from 512; 150 positions 2,058,377 for 2,583,901 (the same pick false for true); 200 positions 1,564,668 for 926,299. The threshold stays 512 (the owner's choice, s419).

## s423, s424: the experts' tile rows on short reads; the server gets the kept kernels (2026-11-24, task #900)

Not kept, s423: the experts' tiles of 32 or 64 rows for reads below 512 positions (XO_MOE_XT; 16 there by default). Same outputs; 3 rounds, ms: 100 tokens 137, 65, 114 at 16 rows, 65, 72, 72 at 32, 84, 80, 80 at 64; 300 tokens 97, 93, 107 and 93, 94, 99 and 103, 104, 111; 500 tokens 118, 129, 120 and 117, 115, 134 and 124, 136, 142.

A fault found and fixed: the settings of seven kept kernels (XO_MOE_VN, NB2, SG8, SB8, UQ, AT and AS: xvnt8, gmmnb4, nrm8 and xcnt8, xsoftb8, xqmm64hau, xattend8, xasum16) were 0 in load_moe_k's struct and set to their defaults only where a command reads the XO_MOE_* variables (moe, moetimes, moeprec); the server (xlm.xo's load_xlm) reads none of them, so `metal serve` ran without those kernels. The struct's defaults are now the commands'. s424, the server before (489f744006's binary) and after, two rounds, load average 10: guess.py's digest 11acbf39b0c5 in both; the cold read of 9,826 tokens 1202, 1190, 1195, 1187 ms before and 1144, 1136, 1138, 1133 after; one conversation generating (conc26c.py, 397 pieces) 198.4 and 200.2 pieces a second before, 215.6 and 217.4 after.

## s425: the bf16 batch path from 256 positions (2026-11-24, task #900; the default by the owner's choice)

XO_MOE_BFN, the positions from which a batch takes the bf16 mode's bfloat path, is 256 (512 before); with it wq2 takes the 64 position bfloat tiles whenever a or c is bfloat (s422's fault). The server before (9a8d526bf2's binary) and after, two rounds, load average 6: guess.py's digest 11acbf39b0c5 in both (its prompts are 954, 119 and 181 tokens and the like: none read as a batch of 256 to 511); the cold read of a 339 token prompt 99, 92, 98, 91 ms before and 78, 70, 77, 70 after; of a 489 token prompt 113, 112, 114, 113 before and 82, 81, 81, 81 after. The rounding against float32 at 300 and 400 positions is s419's (the largest score difference 1.08 and 0.83 of the scores' RMS for 0.74 and 0.63).

The `moe` command reads a long prompt's first 511 positions as a batch of their own, so its 8000 token nat reference changes: 7cef5283 (97ed2331 before), in 929 ms; rep 960be773 as before, in 906 ms. The server reads a long prompt 2,560 positions a batch from its start, so only a last batch of 256 to 511 positions changes there.

## s426: Xo against mlx-lm after the server fixes (2026-11-24, task #902)

Gemma 4 E2B's and E4B's loader has no such fault as 26B's (s424): gemma.xo's struct defaults are the values main.xo's commands set (split, at, mr, n1, wide, rows_from, rows_from_b, multi_from, kparts, qr, qro).

Xo at 919a77ccf2 (`moe`, whose settings are now the server's) and mlx-lm bfloat16 (~/xo-ai/mlx26nat.py), back to back, 2 rounds, load average 6 to 8, 100 tokens generated by Xo: a 300 token prompt, Xo 123 (the first run) and 72 ms then 226.5 and 228.1 tokens a second, mlx-lm 77 and 75 ms then 164.5 to 168.9; 500 tokens, Xo 94 and 86 ms then 209.0 and 212.2, mlx-lm 102 and 97 ms then 151.7 to 162.1; the 8000 token nat prompt, Xo 934 and 926 ms then 158.2 and 178.3, mlx-lm 1103 and 1077 ms then 126.6 to 137.4; the 8000 rep prompt, Xo 905 and 896 ms then 161.7 and 177.2, mlx-lm 1085 and 1062 ms then 133.1 to 137.8.

## s427 to s429: a batched step for several 26B conversations, the short path (2026-11-24, task #902)

xlm.xo's multi_batch: the next positions of conversations that generate together as one batch, a row a conversation, with xqkvnormm, xscoresm and xattend8m (xqkvnorm, xscores and xattend8 taking each row's slot and position after their own parameters; the cache is addressed whole). From 4 conversations (XO_MOE_MULTI), none with guesses to run that turn, and only while every one holds fewer than 510 positions (the long path's kernels have no such form yet); a step each otherwise.

The check (s427, `moemulti`: ROWS conversations of different prompts as a batch a turn and, in other slots, a step each, 60 turns): with the identical step 240 of 240 picks agree at 4 conversations and 480 of 480 at 8; with the fast step (the server's) the first difference is at turn 40 and at turn 31 (its kernels are not the batch's). A turn: 4 conversations 11,601 and 11,590 us as a batch for 17,435 a fast step each (29,063 identical); 8 conversations 16,994 and 16,953 for 34,948 (58,672).

The server (s428 before the driver's call took the batch, s429 after; conc26c.py, 8 slots of 2,048 positions, 397 pieces a conversation, two rounds, pieces a second in all while all generate): one conversation 221.7, 220.6 and 222.9, 224.6; four 220.9, 220.7 before and 329.3, 329.8 after (82.2 to 82.6 each for 55.1 to 55.4); eight 221.0, 221.9 before and 446.9, 447.1 after (55.8 to 56.1 each for 27.6 to 27.8).

## s430 to s432: the batched step past 510 positions and with guesses (2026-11-24, task #904)

Stage 2 of multi_batch: xscores4m, xssoftm and xattend3m (the long path's xscores4, xssoft and xattend3 with a row's slot and position; the chunk sum is asum as before, a shorter row's last chunks 0); multi_groups, which makes a batch of the conversations on each side of the position the attention changes kernels at where there are XO_MOE_MULTI of them and at most 16 rows, and a batch a conversation otherwise; and a conversation's guessed tokens as rows after its certain one (ahead_k's cut), through multi_ahead.

The check, with the identical step (every pick must agree with a batch a conversation; `moemulti DIR ROWS TURNS BASE SPREAD PER`: prompts of BASE + SPREAD * r tokens, PER rows a conversation a turn): s430, 4 short conversations 160 of 160; 8 beyond the position (520 to 590 tokens) 320 of 320; 8 that cross it during the turns (470 to 554) 480 of 480; 4 at 900 to 1,050 tokens 160 of 160. s431, through multi_ahead: 4 short with 3 rows each 360 of 360; 8 short with 2 rows 480 of 480; 8 beyond with 2 rows 480 of 480; 5 crossing with 3 rows 596 of 596; 8 crossing with 1 row 320 of 320. A turn against the fast step each (us): 8 beyond 18,814 for 39,935; 8 crossing 23,037 for 39,411; 4 at 900 to 1,050 13,593 for 20,423; with rows of guesses 4 by 3 22,861 for 41,845, 8 by 2 28,878 for 76,098, 8 beyond by 2 32,341 for 89,518.

The server (s432, conc26c.py with replies of 897 pieces, 8 slots of 2,048 positions, load average 14, pieces a second in all while all generate), stage 1 (9014c1693e) and stage 2: one conversation 207.2 and 211.8; four 251.5 and 310.8; eight 281.5 and 428.0.

## s433: a served token's time (2026-11-24, task #904; no change)

One conversation on the 26B server (conc26c.py, 397 pieces from 34 to 434 positions held, two rounds, pieces a second): the defaults 211.7, 209.7; with no step in flight (XO_MOE_AHEAD=0) 218.9, 221.0; with no guesses (XO_CHAT_NO_GUESS) 221.1, 220.6. The request's own line (XO_CHAT_TIMES): tokenizing 37 to 45 us, taking the conversation 3 to 19, the reply 1.82 to 1.93 s. By s392 the step alone is 4.1 ms at 32 held and 4.9 at 384 to 448, about 4.5 ms a token over these positions (222 a second): the server adds nothing measurable to the step, and on this essay the step in flight or the guesses cost about 4% (they are for replies that copy their prompt: 869 of 894 guesses held on guess.py's file edit).

## s434 to s436: guesses on prose, small batches' dense form, a batch from 3 conversations (2026-11-24, task #906)

A correction to s433: the 210 to 212 pieces a second of "the defaults" there were with XO_CHAT_TIMES set (as were its other two rows). Without it one conversation's essay runs at 222.5 and 222.6 (s434), so the step in flight and the guesses cost nothing measurable on prose. Not kept, s434: the guesses' cool-down doubling after each miss in a row (8, 16, 32, 64 tokens): the essay 222.6 and 221.4 pieces a second against 222.5 and 222.6 (397 pieces), 206.9 and 205.3 against 207.8 and 207.4 (897 pieces); guess.py's replies and speeds the same (440 tokens a second on the file edit, digest 11acbf39b0c5).

Kept: a batch of 2 positions takes wq9, the 2 position form of the wide product (wq1 works 4 out a thread whatever the batch): s435, moetimes at 300 held, the dense products 5,114 us a batch for 5,406 and the batch 11,247 for 12,373. The 8 position form for 5 to 8 positions is slower (8,046 for 6,895 at 6, 9,074 for 7,728 at 8) and is not used. And XO_MOE_MULTI is 3 (4 before): moemulti (s435, the fast step, us a turn) 2 conversations 9,165 as a batch for 8,962 a step each; 3 conversations 10,388 for 12,821; 4 conversations 11,516 for 17,369; with the identical step every pick agrees at 2, 3, 4, 6 and 8 conversations. The server (s436, conc26c.py, 397 pieces, pieces a second in all), before and after: one 215.0 and 222.2; two 217.5 and 219.8; three 215.8 and 272.7; four 325.5 and 331.2; guess.py's digest 11acbf39b0c5 in both (the file edit 438 and 443 tokens a second).

## s437: the 26B server's memory by slots and positions (2026-11-24, task #906; a measurement)

`metal serve` at 11b122e496 with the 2 byte cache (the default), SLOTS and XO_MOE_POS as given; the process's physical footprint by vmmap --summary after conversations of 300 tokens (it does not count the 13.5 GB of weights, which are mapped from the files): 2 slots of 16,384 positions (the default) 9.4 GB at start and 9.5 after; 2 of 8,192 5.5 GB; 4 of 4,096 5.2 and 5.3 (3 conversations: 274.7 pieces a second in all); 5 of 4,096 6.1 (4 conversations: 335.0); 8 of 2,048 5.1; 9 of 2,048 5.5 and 5.6; 9 of 1,024 3.5 and 3.6. So a position of a slot is 0.24 MB and the rest about 1.6 GB: the default's footprint holds 4 slots of 8,192 positions or 8 of 4,096, and the server keeps one slot fewer conversations than it has slots.

## s438 to s442: slots of different sizes, the 26B server's default (2026-11-24, task #908; owner: several clients by default)

The cache's slots may differ in size: xlm.xo keeps each slot's positions and start (sizes, starts), points the kernels at a slot by its start, runs a call with the slot's own positions as the model's max_pos (the stride between key heads), and gives the batched step's rows their slot's start, position and positions (xqkvnormm and the others take three values a row). take gives a conversation a slot of the smallest size that holds it; grow moves one that outgrows its slot to a larger free one (its keys and values copied); a prompt's first part of 2,048 tokens or more takes the largest slot, or nothing while that is held, so the server gives up kept conversations for room before it reads. serve.xo's take_session takes a kept conversation over (cut) where a fork has no room, where it read the prompt from the start.

The default without SLOTS or XO_MOE_POS: one slot of 16,384 positions and four of 4,096 (two of 16,384 before; the same 32,768 positions).

Checks: moegrow (a conversation read 450 positions at a time with a step and a batch of 3 between, to 4,540 held, then a fork of its first 100): with the default slots it sits in a 4,096 slot for 9 rounds and in the 16,384 one after, and its 51 picks are those of two slots of 8,192 (06e4b711 both). moemulti with the identical step, slots of one size: 180 of 180, 480 of 480 and 596 of 596 picks agree as before.

The server with the default slots (s442, load average 7): guess.py's digest 11acbf39b0c5 twice; a cold prompt of 9,826 tokens 1,132 ms, the same again 6 ms (cut), another question 31 ms, the first again 40 ms (s441's lines); a second long prompt while the first is kept 1,130 ms (4 kept given up for room); conversations generating together (conc26c.py, 397 pieces, pieces a second in all) one 217.6, two 209.0, three 268.9, four 325.5. The process's physical footprint after these 11.0 GB (s437's 9.4 GB was before any long read: the long batch's scratch buffers are counted once touched).

Batched cold reads (two prompts that arrive together read as one batch; task #908): not built. A long prompt's batches of 2,560 positions already run at the batch path's full rate (s382: 5,120 positions a turn read no faster than 2,560), so two long prompts in one batch would take what they take one after the other. Two short prompts would gain (a read is 72 ms at 300 positions and 86 to 94 at 500, s426), but the batch path's attention is a product a key head on one conversation's block of the cache, and rows of two conversations cannot share it; the per row kernels of the batched step are the token at a time ones (6.0 ms a position at 2 rows, s420), slower than either read.
