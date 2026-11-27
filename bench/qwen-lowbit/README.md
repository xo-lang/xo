# bench/qwen-lowbit

The scripts behind `bench/results/qwen3-lowbit-experts-2026-11-25.md`: low bit
experts for the Qwen3 mixture of experts models that `examples/llm/metal` runs
(tasks #934 and #936). They need Python 3 and numpy and work on model
directories outside the repository.

- `requant.py DIR BITS [HEAT KEEP [BITS2 KEEP2]]`: rewrites, in place, the
  experts of an MLX 4 bit model (work on a clone) as 2 or 3 bit values held in
  the 4 bit layout, so the unchanged engine scores them. `REQUANT_CLIP=1` fits a
  range a group; `REQUANT_SLICE=1` takes the top bits; HEAT and KEEP leave the
  most picked experts at 4 bits; `REQUANT_PART=I/N` splits the layers over N
  processes.
- `pack2.py SRC DST`: packs such a 2 bit copy as MLX packs 2 bit weights (the
  engine reads it when `config.json` marks the experts 2 bit).
- `gguf2mlx4.py GGUF_DIR MLX_DIR [check]`: decodes a GGUF's Q2_K, Q3_K and
  Q4_K expert tensors and fits them into an MLX 4 bit clone (a floor for their
  quality in the unchanged engine); `check` compares a few decoded experts with
  the MLX model's own values.
- `gguf_index.py GGUF_DIR`: writes `xo-experts.json`, where each layer's expert
  tensors lie in the GGUF's files, which `XO_QWEN_GGUF=GGUF_DIR` reads (`metal
  qwen35` and, with the i-quants too, `metal glm5`).
- `g5_dense_index.py GGUF_DIR MLX_DIR`: writes `xo-dense.json`, where a GLM-5.3-Flash GGUF's dense tensors
  lie under the MLX build's names, which `XO_G5_GDENSE=1` reads (the whole model from the GGUF; task #971).
- `g5densemap.py GGUF_DIR MLX_DIR`: the check behind g5_dense_index.py's name map: a row of every dense
  matrix and every vector whole of the GGUF against the MLX build's (correlation, or the largest difference).
- `g5picks_merge.py OUT IN...`: sums pick profiles (`XO_G5_PICKS_OUT`, `XO_DS_PICKS_OUT`) into one for
  `XO_G5_PICKS` / `XO_DS_PICKS`.
- `g5kqvec.py SHARD.gguf...`: as g5iqvec.py for Q4_K, Q5_K, Q6_K and Q8_0 (dense matrices' types).
- `g5iqvec.py SHARD.gguf...`: two real blocks of each i-quant type found (IQ1_S,
  IQ2_XXS, IQ2_XS, IQ2_S, IQ3_XXS, IQ4_XS) with the values the gguf package's
  own dequantize gives: the vectors of glm5_test.xo's decoder checks (task #971).
- `guard.sh` (`guard_run TAG OUT SECONDS CMD...`): one model run at a time under a
  memory watchdog (free memory, swap growth, seconds), whose process id is the
  model's own and whose stop is TERM then KILL; every run script of these
  results sources it (task #952, knowledgebase/gotchas/watchdog-kills-time-not-model.md).
  `guard_test.sh` checks it with a stand-in model. A row also carries the run's highest 1 minute load, and
  `TIMING VOID` when its speed is not the engine's: peak rss under 95% of the footprint, other processes over
  200% of a CPU, or other heavy jobs beside it (knowledgebase/gotchas/gpu-weights-not-resident.md).
  A run that prints no footprint figure is marked too (the check cannot be made; `GUARD_MIN_RSS_PCT=0` turns
  it off): on 2026-11-26 the Inkling engine's figure stood inside a line, was not found, and rows at 94% went
  unmarked. `guard_footprint FILE` finds the last figure anywhere in a line.
  With `GUARD_VMMAP_AT=PATTERN` (the Inkling engine's rows: `'^hold: '` with `XO_INK_HOLD_MS=5000`, which makes
  the engine wait before its prompt's clock starts and after its last line) the residency test is the GPU
  buffers' own: a `vmmap --summary` of the run's process at each such line, outside the timed parts (vmmap stops
  the process), the row void unless both samples show at least 95% of the IOAccelerator regions resident and
  none swapped (ps's rss is 0.8 GiB short for that engine: 94% of the footprint with every buffer resident,
  2026-11-26). The first sample, taken before the read, is tested against the weights: what is
  resident must be at least 95% of the weight total the run printed (`loaded N MB`), since the caches for
  every position are allocated and untouched then (84% of the regions at 34,000 positions with no weight out).
  A row void for other processes' CPU names the three busiest at the first sample over the line (`OUT.others`:
  command name and pid only).
- `ink_batch_check.sh`: the Inkling engine's batched prompt read against the token at a time read (task #1012).
- `ink_snap_check.sh`: a snapshot written with float32 caches restored into bfloat16 caches and the reverse, each against its setting's plain run (task #1045).
- `ink_fuse_check.sh`: the Inkling engine with `XO_INK_FUSE` 15, 7, 1, 2, 4 and 8 against 0, tokens and every generated step's logits byte for byte (task #1030); needs the model.
  A row carries the run's own `peak footprint N MB` line (task #953: the
  runs print it at their end, GPU buffers included; rss leaves those out).
- `guard_serve TAG LOG SECONDS URL CLIENT -- CMD...` (guard.sh, task #954): a
  server run under the same watchdog: the server is started, the client
  (a command line) runs once it answers, the server's footprint is asked
  of /stats, and server and client are stopped with TERM then KILL; none
  may be alive after. Required for every server run of a model.
- `glm5tiny.py OUT [SEED [PROMPT_TOKENS]]`: a tiny random GLM-5.3-Flash under the real MLX build's tensor names,
  types and widths, run through mlx-vlm's glm5_next for a trace (`reference.json`: greedy tokens, each layer's
  streams, the logits, with bf16 and with float32 weights); `g5cmp.py REFERENCE RUN_OUTPUT` puts `metal glm5`'s
  `XO_G5_TRACE=1` lines beside it (task #969, bench/results/glm5-next-2026-11-26.md).
- `dstiny.py OUT [SEED [PROMPT_TOKENS]]`: a tiny random DeepSeek-V4.1-Flash under the oQ2e MLX build's tensor
  names, types and packings, run through mlx-vlm's deepseek_v41 (`reference.json`, or `nofq-reference.json` with
  `DS_NOFQ=1`, the activations' rounding off: greedy tokens, the streams' mean before each layer, the logits);
  `dscmp.py REFERENCE RUN_OUTPUT` puts `metal ds41`'s `XO_DS_TRACE=1` lines beside it; `ds_engram_prep.py DIR`
  writes the n-gram lookup's `engram_token_map.json` and `engram_hash.json` beside a model (task #970,
  bench/results/ds41-2026-11-26.md).
- `expert_compress.py NAME=DIR...`: the ratio and decode speed of LZ4, LZFSE and ZLIB on samples of a build's weight files (task #992; results in bench/results/expert-compress-2026-11-26.md)
- `expert_lowrank.py MODEL_DIR`: the error of rank r and binary-factor forms of a sample of experts against 2 bit and 1 bit quantisers (task #991; results in bench/results/expert-lowrank-2026-11-26.md)
- `pick_predict.py EXPERTS TOPK LOG...`: how many of a token's picks (and of the picks the pool lacked) cheap predictors name ahead, from the engine's XO_G5_PICKLOG files (task #996)
- `evict_sim.py EXPERTS SLOTS PROFILE LOG...`: a pick log replayed against a pool under rules for the expert put out, with the floor of a rule that knows the future (task #996)
- `evict_rules.py EXPERTS SLOTS PROFILE LOG...`: the same replay under rules from the cache literature (LRU-2, 2Q,
  ARC, LIRS, segmented LRU with and without a ghost list, hyperbolic, the profile as a prior), task #999;
  `evict_parts.py` (same arguments): what least recently used's reads are made of (compulsory first uses,
  pre-filled experts lost before their first use, experts used and reloaded); `evict_cap.py EXPERTS SLOTS A,A,...
  PROFILE LOG...`: recency capped by profile rank, a rule that lost; `evict_curve.py EXPERTS PROFILE LOG...`: least
  recently used at every pool size in one pass, and the floor at three; `evict_learn.py EXPERTS SLOTS PROFILE
  LOG LOG...`: a rule learned from the other logs (survival curves of the gaps by an expert's age, count, last
  gap, layer), the ceiling of rules that know only the past (`bench/results/glm5-evict-rules-2026-11-26.md`).
- `pick_cooc.py EXPERTS SLOTS PROFILE [--train] LOG... [--test LOG...]`: a later layer's picks named from the
  same token's picks K layers earlier by a co-occurrence table from other logs; of the picks the pool lacked,
  the share named and the reads for nothing, by names a layer and by the table's score (task #999).
