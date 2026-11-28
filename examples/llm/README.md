# examples/llm

Language model inference written in Xo, three ways and a reference. Each reads the
model's safetensors file in place with `std/safetensors` and
`std/region` (decision 0754), so a model of any size opens at the cost
of its header.

- `metal/`: the GPU with no ML framework. The kernels are Metal Shading
  Language text built in Xo; `xometal.m` (a small Objective-C library
  bound through `use c`) only compiles them, binds buffers and runs
  them. macOS on Apple silicon.
  - `llama.xo`: SmolLM2. `gemma.xo`: Gemma 4 E2B and E4B. `moe.xo`:
    Gemma 4 26B (a mixture of experts, the picked experts' rows only).
    `lm.xo` and `xlm.xo`: the two engines behind one chat server.
  - Models: 4 bit MLX safetensors (`config.json`, `tokenizer.json`,
    `model.safetensors`), with tensors aligned by
    `safetensors.align(fs, src, dst, 64)`.
- `mlx/`: the same models on Apple's MLX through a C++ shim
  (`xomlx.cpp`), the first form, kept for comparison.
- `chat/`: the tokenizer, the chat templates and the OpenAI and
  Anthropic style HTTP endpoints both forms serve.
- `proxy/`: the Anthropic endpoint of `chat/` in front of llama.cpp's
  server.
- `inkref/`: Inkling 2 Mini on the CPU in plain Xo, no GPU and no
  library: a reference for the model's math (the loop over its core
  layers, attention by distance with a sink, short convolutions, the
  mix over block states, the four bit float experts), not an engine.
  `inkref MODEL_DIR IDS [--dump OUT]` gives one prompt's next token
  and, with `--dump`, every layer step's stream, attention output,
  router scores and picks (`inkref/main.xo` names the files). The
  model is oMLX's oQ4e build; a prompt of 50 tokens takes about 13 s.
  Checked against llama.cpp's graph on six prompts, all 48 layer
  steps: `bench/results/inkref-2026-11-26.md`.

## Build and run (metal)

```
sh examples/llm/metal/build.sh
xo build -o metalgen examples/llm/metal
./metalgen kcheck
./metalgen gen MODEL_DIR "a prompt" 64
./metalgen serve MODEL_DIR 127.0.0.1:8089
```

`kcheck` compiles every kernel of every source variant with no model:
run it after changing a kernel. `serve` picks the engine from
`config.json`. `XO_METAL_PROF=1 ./metalgen moetimes MODEL_DIR 20` (26B)
and `gmarginal MODEL_DIR 20` (E2B, E4B) print each kernel's own time on
the GPU for one token.

## Settings (26B)

- `XO_MOE_MODE`: `bf16` (the server's default, what the model's files
  hold), `tf32`, `exact`, `identical` (a batch gives the bits of a token
  at a time).
- `XO_MOE_KV`: `bf16` (default) or `f32`, the element type of the cached
  keys and values.
- `XO_MOE_STEP`: `fast` (default) or `identical`, the kernels of one
  token.
- `XO_MOE_WIRE=1` holds the weights in memory (off by default).

Other `XO_MOE_*` and `XO_GEMMA_*` variables are probes used while
measuring; their comments in the sources say what each does.

## Settings (Qwen3 mixture of experts, qwen.xo)

- `XO_QWEN_XMB`: the megabytes of a pool for the experts, read in by need
  (a model larger than memory); without it the experts are read where the
  model's files are mapped.
- `XO_QWEN_GGUF=DIR`: the experts from a GGUF's K-quant tensors (gate and
  up Q2_K, down Q3_K or Q4_K, as Unsloth's UD-Q2_K_XL holds them), the
  rest from the MLX model. DIR holds the `.gguf` files and
  `xo-experts.json`, which `bench/qwen-lowbit/gguf_index.py DIR` writes.
- A model whose `config.json` marks the experts 2 bit
  (`bench/qwen-lowbit/pack2.py`) is read by the 2 bit kernels.
- `XO_QWEN_EXACT=1`: float32 arithmetic and cache (4 bit MLX experts only).
- `XO_QWEN_SOFT=1`, `XO_QWEN_SOFT_MAX`: a pick not in the pool is stood in
  for by the next best that is, while it is read in behind.
- `XO_QWEN_MISS=skip`, `XO_QWEN_HEAVY` (0.2): with soft picks, a pick not in
  the pool is skipped, and one that alone carries over that share of its
  layer's weight is waited for (qwen35.xo's default; no gain on the 235B).
- `XO_QWEN_FORCE=IDS`: the generated tokens are these; the run prints how
  many it would have picked and the text's perplexity.

Measurements: `bench/results/qwen3-moe-by-need-2026-11-24.md` and
`bench/results/qwen3-lowbit-experts-2026-11-25.md`.

## Qwen3.5 mixture of experts (qwen35.xo)

`metal qwen35 DIR IDS [N]` runs a Qwen3.5 MoE model (MLX 4 bit:
Qwen3.5-35B-A3B, Qwen3.5-397B-A17B) from prompt token ids and prints the
N greedy tokens. Three layers of four are gated delta nets, every fourth
attention. `metal serve DIR ADDR` serves one conversation of such a
model (q35lm.xo).

- `XO_QWEN_XMB`: the megabytes of a pool for the experts (a model larger
  than memory; the files as downloaded). Without it every tensor is read
  where the files are mapped, which needs them aligned (`mlx align IN OUT`).
- `XO_QWEN_SOFT=1`: soft picks. A pick the pool lacks is skipped and
  read in behind the next tokens, unless it alone carries over
  `XO_Q35_HEAVY` (0.2) of its layer's weight: that one is waited for.
  `XO_Q35_MISS=next` stands the next best held expert in for it as
  qwen.xo does (`XO_QWEN_SOFT_MAX`, 0.3, the share a layer may lack);
  `skip` scales the others' weights to sum to 1.
- `XO_QWEN_BATCH`: the positions a piece of a prompt (4,096).
- `XO_QWEN_POS`: the positions a conversation may reach (4,096; the
  server's 8,192).
- `XO_QWEN_FORCE=IDS`: forced tokens and the text's perplexity.
- `XO_Q35_LFU=0`: the pool gives up the least recently picked expert, not
  the least often picked. `XO_Q35_MARGIN=1`: each pick's margin.
- `XO_Q35_FUSE=0`: the step a kernel a product (the fused kernels' check).
- `XO_Q35_TIMES=1`: a run's GPU and encoding time; in the server, each
  prompt batch's GPU time, reads, experts read and picks skipped.

Measurements: `bench/results/qwen35-moe-2026-11-25.md`.

## GLM-5.3-Flash (glm5.xo)

`metal glm5 DIR IDS [N]` runs a GLM-5.3-Flash model (the MLX build's files as
downloaded: per-expert tensors at 4 and 5 bits, the rest bf16 or float32)
from prompt token ids, a token at a time in float32. The real model (190
GiB) runs from a 34 GB pool at about 6 tokens a second with exact picks,
and from GGUF quants at 12 to 21; there is no server engine for it yet.

- `XO_QWEN_XMB`: the megabytes of a pool for the experts; without it every
  expert is held.
  Pools used on the 96 GB Mac (owner, 2026-11-26): 52,000 MB when no other job
  runs on it (a job tree of up to 60 GB), 34,000 MB beside another job.
  With a pool a GPU run ends after each expert layer's
  router, the picks the pool lacks are read in, and the next run goes on
  from there (exact picks, no layer run twice). `XO_G5_CUT=0`: the older
  way, a scout: a token's first lacked expert lets the run go on without it
  to learn the later layers' picks, they are read in at once and the run
  resumes exactly (`XO_G5_SCOUT=0` turns that off too, `XO_G5_SCOUTS=N`
  follows only a token's first N halts). `XO_QWEN_SOFT=1`, `XO_Q35_HEAVY`
  (0.2): soft picks that skip, as Qwen3.5's; on this model they cost 9 to
  35% of perplexity at a 34 GB pool.
- `XO_QWEN_GGUF=DIR`: the experts from a GGUF quant's stacked tensors
  (`bench/qwen-lowbit/gguf_index.py DIR` writes the index; IQ1_S, IQ2_XXS,
  IQ2_XS, IQ2_S, IQ3_XXS, IQ4_XS, Q2_K, Q3_K, Q4_K). `XO_G5_GDENSE=1`: the
  dense tensors from it too (`g5_dense_index.py DIR MLX_DIR`; Q4_K, Q5_K,
  Q6_K, Q8_0, F32): the whole model from the GGUF, the MLX directory only
  for its config. The pool's slots come in two sizes when the GGUF's
  layers differ in their types.
- `XO_G5_PICKS=FILE`: the pool is filled before the prompt with the most
  picked experts of a saved profile; `XO_G5_PICKS_OUT=FILE` writes a run's
  picks as one (`bench/qwen-lowbit/g5picks_merge.py` sums several).
- `XO_G5_HOT=DIR` with `XO_G5_HOTN=PERCENT` (10): the PERCENT of all
  experts that the profile `XO_G5_PICKS` counts most come from a second
  GGUF, DIR, and are always held; the rest from `XO_QWEN_GGUF`
  (`bench/results/glm5-hybrid-2026-11-26.md`).
- `XO_G5_BATCH` (16): the prompt's tokens but the last are read that many
  positions at a time, a layer at a time: one GPU run and one read of the lacked
  experts a layer for the batch, the dense matrices decoded once for all of it;
  the same values as a position at a time (0).
- `XO_G5_STDREAD=0`: the experts and the GGUF's tensors are read with the
  shim's `xg_fread_*`; the default is the standard library's `open_direct`
  and `read_ranges` (decision 0771), level with the shim on both read shapes
  since c39ed0ac69 (`bench/results/glm5-gguf-2026-11-26.md`). Soft picks
  keep the shim's background reads.
- `XO_G5_MTP=1`: the model's next-token-prediction block is loaded and drafts the
  token after each one picked; the run counts how often the draft was right
  (`bench/results/glm5-draft-2026-11-26.md`). The output is unchanged.
- `XO_G5_PAIR=1` (with `XO_G5_MTP=1`): generation takes the token and its
  draft in one pass over two positions (`step_pair`): a right draft gives two
  tokens for the pass, a wrong one costs the second position. The same tokens
  as without it; measured slower than without (22 against 24 tok/s), so off.
- `XO_G5_LEARN=FILE`: a pick profile that learns: the pool is filled from
  FILE when it is there, and at the run's end FILE is written again with this
  run's picks added to seven eighths of its counts (task #993).
- `XO_G5_SNAP=FILE` with `XO_G5_SNAP_N=K`: the state after the prompt's first
  K tokens is restored from FILE when FILE holds those tokens' state, and
  written to it when the run has read them (a system prompt read once; task
  #994). With the batch prompt reader.
- `XO_G5_PICKLOG=FILE`: every pick of the prompt and the generation, the
  picks the pool lacked, the size classes in FILE.classes, and with
  `XO_G5_PICKLOG_SCORES=1` the router's score of every expert a layer in FILE.scores
  (`bench/qwen-lowbit/pick_predict.py` and `evict_sim.py` read them; task #996).
- `XO_G5_HALT=N`: the generation's GPU runs are N layers long and end early
  by a GPU-side halt at a pick the pool lacks; 0: a run ends after every
  router (the cut). The default, `auto`, takes runs of 4 while few layers a
  token lack an expert and the cut otherwise (+5% at a 52,000 MB pool;
  `bench/results/glm5-halt-2026-11-26.md`). `XO_G5_KPROF=1`: the GPU's
  time by kernel over the generation.
- `XO_G5_SPIN=1`: a GPU run's end is watched for in a loop, not slept for (a
  probe; slower). `XO_G5_CACHED=1`: after the load and the pre-fill the
  experts are read through the OS file cache (task #985; not measured yet).
- `XO_Q35_TIMES=1`: the time on the GPU, encoding and reading, and what
  share of the picks the most picked experts hold. `XO_G5_PROF=1`: the
  GPU's time by part of a layer. `XO_G5_CHUNK=N`: N layers a GPU run
  (slower; kept for measurements). `XO_G5_TRIES`: slots looked at for the
  expert to put out (24).
- `XO_QWEN_POS`: the positions a conversation may reach (2,048).
- `XO_G5_TRACE=1`: the streams after every layer at the prompt's last
  position (`bench/qwen-lowbit/g5cmp.py` compares them with a reference).

Measurements: `bench/results/glm5-next-2026-11-26.md`, `glm5-gguf-2026-11-26.md`,
`glm5-hybrid-2026-11-26.md`. A timing counts only when the run's peak rss is near
its footprint (`knowledgebase/gotchas/gpu-weights-not-resident.md`).

## DeepSeek-V4.1-Flash (ds41.xo)

`metal ds41 DIR IDS [N]` runs a DeepSeek-V4.1-Flash model (the files of
mlx-community/DeepSeek-V4.1-Flash-1017-oQ2e-mtp as downloaded: experts
stacked a layer at 2 bits, the n-gram tables at 4 bits and read a row at
a time from the files) from prompt token ids, a token at a time in
float32. The real model (292 GiB) runs from a 37 GB pool at about 14
tokens a second with exact picks. `bench/qwen-lowbit/ds_engram_prep.py
DIR` writes the two files the n-gram lookup needs beside the model first.
The next-token-prediction layers and the vision tower are left out;
there is no server engine for it yet.

- `XO_QWEN_XMB`: the megabytes of a pool for the experts; without it every
  expert is held.
  Pools used on the 96 GB Mac (owner, 2026-11-26): 48,000 MB when no other job
  runs on it (a job tree of up to 60 GB), 34,000 MB beside another job.
  A GPU run ends after each layer's router and the lacked
  picks are read in, as GLM-5.3-Flash's (`XO_DS_CUT=0`: the scout).
  `XO_DS_PICKS=FILE` fills the pool from a saved pick profile before the
  prompt, `XO_DS_PICKS_OUT=FILE` writes a run's picks.
- `XO_DS_BATCH` (16): the prompt's tokens but the last are read that many
  positions at a time, a layer at a time, as GLM-5.3-Flash's `XO_G5_BATCH`
  (one GPU run and one read of the lacked experts a layer; attention's four
  large matrices once for the batch; the same values). `XO_DS_FUSE=0` takes
  those matrices a position at a time (a check), `XO_DS_STDREAD=0` reads with
  the shim, as `XO_G5_STDREAD`.
- `XO_DS_LEARN=FILE`: a pick profile that learns from run to run, as
  GLM-5.3-Flash's `XO_G5_LEARN`.
- `XO_QWEN_POS`: the positions a conversation may reach (2,048).
- `XO_DS_NOFQ=1`: the activations are not rounded through FP8 and FP4
  (the model was trained seeing them rounded; for comparisons).
- `XO_DS_WIDE` (2): picks more a layer read on the scout's word.
  `XO_DS_PROF=1`: the GPU's time by part of a layer; `=2`: by kernel.
- `XO_DS_TRACE=1`: the streams' mean before every layer, each layer's
  picks and attention at the prompt's last position.

Measurements: `bench/results/ds41-2026-11-26.md`.

## Inkling 2 Mini (ink.xo)

`metal mmbench [ROUNDS]` measures MetalPerformancePrimitives' matmul2d by operand type on Inkling 2 Mini's
shapes, with no model (`metal/mmbench.xo`, task #1040): one product a run with the operands as float, half or
bfloat, exact and with the reduced-precision flag, in the dense kernel's form and the experts' form at tiles of
16 and 64 rows, as a table of GPU microseconds a run and multiply-adds a second. On an M5 Ultra (2026-11-27):
exact float32 10 to 12e12 a second, 17 to 19e12 with the flag, 21 to 26e12 with both operands in 16 bits; the
experts' form at tiles of 16 rows runs at half the rate of tiles of 64
([bench/results/inkling-read-ceiling-2026-11-27.md](../../bench/results/inkling-read-ceiling-2026-11-27.md)).

`metal dispatch [N [ROUNDS [GRID]]]` measures what a run costs through the shim, with no model
(`metal/dispatch.xo`, task #1026): N runs a batch (1,572, Inkling's runs a generated token at 64k positions) of
a kernel that writes one float a thread, issued as the engines issue theirs (`xg_begin`, `xg_add`,
`xg_commit`), and a table of nanoseconds a run: the shim's encode time, the `xg_add` loop seen from Xo, wall,
and the batch's span on the GPU. First a chain of N dependent runs is counted under each ordering, which must
give N. On an M5 Ultra (2026-11-27, GPU otherwise idle, 6 buffers and 11 parameter words a run, 8 kernels in
turn): encode 0.4 to 0.5 us a run (the Xo side adds nothing; parameter words nothing, 16 buffers 0.1 us),
1.3 us a run on the GPU for one kernel and 1.55 with kernels in turn, so about 2.5 ms of a token is dispatch;
of that, about 1 us a run is the serial encoder keeping the runs in order: the concurrent encoder with no
barriers runs the same batch at 0.33 to 0.45 us a run (and gives a wrong chain, 114 of 1,572), with a barrier
before every run at 1.6 to 2.0. `XO_METAL_CONC=7` (a prototype, off by default) is the concurrent encoder with
barriers the shim places itself: each kernel's buffers and which it may write come from the pipeline's own
account (a non-const argument counts as written); a run gets a barrier when it has a buffer a run since the
last barrier wrote, or writes one a run since then read, judged on the Metal buffer whatever range is bound.
Runs writing 16 buffers in turn: 0.52 to 0.60 us a run (49 barriers of 1,572) against 1.57 serial; all on one
buffer: 1.64 against 1.33, worse, so it pays only where enough runs are free of the ones before (more than
about a quarter). `XO_DISPATCH_ROWS=conc` prints those rows; a process that used level 7 says at its end how
many barriers it placed for how many runs. On Inkling 2 Mini (xo-ai, 2026-11-27, single non-timing runs of 47
tokens): 54.1 against 52.2 tokens a second after a short prompt and 46.2 against 44.7 after 5,113 tokens, the
same tokens, with a barrier still at 74% and 76% of the runs, since the model's scratch, caches and stream are
each one buffer bound at many ranges. `xg_ranges` before an `xg_add` states the bytes that run touches at each
binding ((lo, hi) pairs from where the binding starts); two runs then conflict only where their bytes of one
buffer overlap. A wrong range is a data race the shim cannot see. `XO_METAL_CONC_HIST=1` adds the 20 most frequent
causes to the line at exit: the kernel that got the barrier, its binding, and the kernel whose earlier write
or read of that buffer caused it, to tell a true dependency from a range worth stating. The judgment is one
function in the shim with a hook that needs no GPU (`xg_auto_judge`; judge_test.xo: a read after a write, a
write after a read, a write after a write, half open ranges, the whole buffer, what a barrier forgets); the
same test file shows on the GPU that a chain of 1,572 runs with its ranges stated as apart when they are not
gets no barrier and loses its count. Ranges kept since the last barrier are kept once, so many runs reading
the same bytes do not fill the 96 entry list. Not measured yet: a token with ranges stated.

`metal ink DIR IDS [N]` runs Inkling 2 Mini (Thinking Machines, Apache 2.0; oMLX's oQ4e build,
mlx-community/Inkling-2-Mini-oQ4e-mtp: dense matrices at 8 bits, the experts as 4 bit floating point codes or 4
bits affine) from prompt ids (`metal inkids DIR TEXT` makes them), greedy, the text model only. 24 layers of
which 6..17 run three times (48 layer steps a token, each with its own attention cache and convolution
states); 20 layers attend over the last 1,024 positions (their caches are rings of that many), 4 over every
position; 128 experts a layer, 8 a token. Every expert is held (16 GB of weights, no pool), so the router's
picks are made and used on the GPU and a token is one GPU batch. The math is `inkref`'s (the CPU reference,
task #1008); on its 27-token prompt the stream after each of the 48 layer steps and the next token equal the
reference's (`XO_INK_DUMP=1` prints a line a step of the last prompt token).

- `XO_INK_XH=N` and `XO_INK_KVH=N`: 16 bit precision by part (xw decisions #488 and #489 made them
  measurement switches; since 2026-11-27 the defaults in the default precision are mlx-lm's own, decision
  0773: `XO_INK_XH=15` as bfloat and `XO_INK_KVH=3`, the key and value caches as bfloat16; the exact opt-in
  `XO_INK_MM=1 XO_INK_XMM=1` is float32 throughout). `XO_INK_XH` is a sum: 1 the floating point experts, 2 the affine experts,
  4 the dense projections, 8 the message gate's product, 16 the batch attention's scores: each the float32
  `matmul2d` kernel with its operands rounded to half and float32 sums, acting where a batch of 16 positions or
  more is read (one position, generation, stays float32). `XO_INK_KVH=3`, the default, holds the key and value caches as
  bfloat16, mlx-lm's own storage (written rounded; every reader's sums float32; task #1045), 1 as IEEE half
  (a measurement switch), 2 as half with one position's attention tiles in half too, 0 as float32. With 16 bit caches every `XO_INK_FUSE` fusion
  applies and the caches take 2 bytes a value. A snapshot file (`XO_INK_SNAP`) holds values in the file's own
  format whatever the caches' type: one written with float32 caches restores into 16 bit caches and the
  reverse (bench/qwen-lowbit/ink_snap_check.sh). The first run with a new cache type compiles its kernels
  once (about a second). Since 2026-11-27 the half experts and dense products run in tiles of 64 rows where the float32
  ones do (`ikxqf64h`, `ikxqa64h`, `ikmmx64h`, by `XO_INK_FUSE`'s bits 1048576, 16777216 and 536870912): the
  same bits as half in tiles of 16 and 32, and `XO_INK_XH=31` read 16,468 tokens in 7,447 ms where it took
  9,289 (first looks, bench/results/ink-fuse-2026-11-27.md). Measured on main 3d87b0281f (first looks): `XO_INK_XH=31` reads 16,468 tokens in 9,681 ms where
  float32 takes 14,649; `XO_INK_KVH=2` generates 46.0 tokens a second at 65,788 tokens where float32 does
  42.8; on a 20,000-token text that does not repeat either costs 0.3 to 0.5% of perplexity and changes the
  most likely next token at 10 or 11 of 256 positions, where two float32 forms that only add in another order
  differ at none: bench/results/inkling-precision-2026-11-27.md. Tests: ink_test.xo (the dense form against
  the CPU's sums, the fusion mask under half caches).
- `XO_INK_BATCH=N`: the prompt is read N positions a GPU batch (`XO_INK_BX`'s by default and at most: 1,024;
  64 with
  `XO_INK_MM=0` or `XO_INK_XMM=0`; 1 is a token a batch). `Ink.step_many(ids, pos, want)` is the batch, `step` a batch of one: every kernel takes the batch's
  positions side by side; the short convolutions read the inputs before a position from the batch or the
  state, attention sees the keys up to a position's own, and the windowed steps' rings are a batch's slots (1,024) longer than
  the window so a batch's later keys do not replace ones its earlier positions read (snapshot files of an
  earlier build have another ring size and are refused). The tokens are the token at a time engine's (checked
  on the 27-token reference prompt at 1, 4 and 64 a batch with the per-step dump, and on a 5,113-token prompt at
  64; `bench/qwen-lowbit/ink_batch_check.sh` is that check). Stage 2: a dense weight row is read once for the
  whole batch, and from 8 positions a batch the experts run by expert, each read once for every position that
  picked it (`XO_INK_GROUP=0`: never; the two expert forms differ in the last bits of their sums, about 1e-6,
  so only with 0 is a position's result independent of its batch to the bit). Read time at 5,113 tokens: 108 s
  a token a batch, 45 s in batches (stage 1), 51.5 s for stage 2 as committed (03b30432d8, measured alone on
  2026-11-26 19:15; the 35 s this file gave before was a build made before that commit's last change and never
  the committed engine's), 24.8 s (stage 3), 21.7 s (stage 4: the dense rows, `iklin8` and `iklin8m`, take 16
  weights a step where they took 4, so a batch's positions, each a row of its own input, are walked a quarter
  as often; the dense rows' sums change order at every batch size, the tokens of the check prompt do not). Stage 3, from the read's time by
  kernel (`XO_INK_KPROF=2`; at 15,279 tokens, Claude Code's first request, attention was 42% of a 195 s read
  and the experts 38%): the grouped expert kernels decode a block's 16 codes once for the batch, not once a
  position (a batch of 256 took the same total as 64: the cost was arithmetic a position, not the weights'
  read); the attention's scores are a thread a key (a key over 32 threads with a sum across them was a third of
  attention's time); and from 8 positions a batch the attention's values are summed by `ikattvg`, where 8
  positions share one walk of the keys in order (`ikattv`, an output a row, stays for smaller batches: a form
  with few rows left the GPU idle at a batch of one, 503 s for 109, and `ink_attv_grid` with its test keeps
  that from coming back). `ikattvg` sums a position's keys in order where `ikattv` sums 32 strides, so as with
  the experts the last bits differ between the forms and `XO_INK_GROUP=0` keeps the form a position. Read in
  profile mode at 15,279 tokens: 195 s before, 82 s after (73 s with stage 4); generation is unchanged (24.5 ms a token at 5,113
  tokens of context against 25.2).
- Stage 5 (task #1020, the default): a batch of 16 positions or more takes its matrix products through
  MetalPerformancePrimitives' `matmul2d` in exact precision (never its relaxed mode: decision 0287), as
  gemma.xo and qwen.xo do. The dense rows are unpacked to float32 once a batch (`ikdeq8`: a code is 8 bits and
  a bf16 scale 8 significant bits, so a weight is float32(code * scale + bias) to the bit) and multiplied in
  tiles of 32 positions by 64 rows (`ikmmx`); the message gate makes a position's norms once and is one product
  with its down block (`ikctln`, `ikmmn`); and the experts sort the batch's picks by expert into slots, an
  expert's users in tiles of 16 slots, each tile unpacking its expert's 64 by 64 weights in the threadgroup
  inside the product (`ikxslots`, `ikxgath`, `ikxqf` and `ikxqa`, `ikxact`, `ikxsums`). The experts' tiles fill
  with the batch (at 64 positions an expert has about 4 users and the form is slower than stage 4's; at 512
  about 32), so the read's batch is 512, with attention still 64 positions at a time inside it (the score
  buffer's room). `XO_INK_MM=0` and `XO_INK_XMM=0` give stage 4's kernels back (then 64 a batch). Since 2026-11-27 the default precision of
  these products is mlx-lm's and llama.cpp's: matmul2d's reduced-precision flag on float32 operands
  (`XO_INK_MM=2` and `XO_INK_XMM=2`, the owner's decision, xw #501): the 16,468-token read takes 28% less time,
  the answers move a little (perplexity 9.6866 to 9.7391 on a 20,256-token text, the same most likely token at
  241 of 256 positions; bench/results/inkling-precision-2026-11-27.md). `XO_INK_MM=1 XO_INK_XMM=1` is exact
  float32, the engine as it was. Read time at
  5,113 tokens: 21.7 s to 7.3 s (batch 64: 14.1 s; 256: 8.2 s), and at 16,468 tokens 79.2 s to 33.8 s (an
  alternating pair against 2d29867f5a, two rows each, first looks; generation unchanged, 41.6 and 33.1 tokens
  a second against 41.8 and 33.3), the footprint about 0.6 GB more (19,658 MB against 19,025 with room for
  34,000 positions). The 300 tokens generated after either prompt are the same, and
  `bench/qwen-lowbit/ink_batch_check.sh` (the token at a time read against batches of 512, 64 and 16) passes; the last prompt position's stream after each of
  the 48 layer steps is within 5.8e-5 of the norm of the form a position (`XO_INK_GROUP=0`) with the same
  picks at every step, where stage 4's grouped experts are 1.8e-2 from it with other picks from step 27 (task
  #1021 looks at that). A fault found on the way and now a test: the products' input buffer was sized by the
  stream's width and the attention's output projection is wider, so a full batch overran it;
  `ink_mm_room` sizes the three buffers, `step_many` checks every product of a batch against it, and
  ink_test.xo shows the old size failing. In profile at 512: the experts 2.3 s, attention's values 1.6 s and
  scores 1.5 s, the dense products 0.7 s.
- Stage 6 (task #1020, the default): a batch's attention through `matmul2d` too, exact precision. Attention
  runs 64 positions of the batch at a time (a part); the part's score buffer has a row a (head, position), a
  head's 64 positions being two tiles of 32 on one key/value head, and a column a key counted from the part's
  first position's first key, so every position of the part shares a key's column and the scores are tiles of
  32 rows by 64 keys (`ikattqg` puts the queries in that order; `ikattqm` copies a tile's 64 keys from the
  cache into the threadgroup, the ring's slot and the head's block of a row, and adds the products). `ikattsm2`
  adds the relative term and the scale, takes the softmax with the sink, and sets the columns outside a
  position's own keys to 0; `ikattvm` multiplies the probabilities with the values in chunks of 64 keys, and
  `ikattgo` applies the gate. `XO_INK_AMM=0` gives the kernels a key and an output back. Read time at 5,113
  tokens 7.3 s to 5.2 s and at 16,468 tokens 33.8 s to 18.3 s (an alternating pair against stage 5, two rows
  each, six of the eight without a void mark: bench/results/inkling-gap-2026-11-26.md), generation and the
  footprint unchanged (19,664 MB against 19,650). The tokens after either
  prompt are the same, the last prompt position's stream after each layer step equals stage 5's at the printed
  precision at both lengths, and three steps' logits at 5,113 tokens equal stage 5's to 6 decimals: the exact
  product sums in the old kernels' order. In profile at 5,113 tokens (5.2 s): the experts 2.35 s, the dense
  products 0.72 s, attention 1.0 s (`ikattsm2` 0.56, `ikattvm` 0.29, `ikattqm` 0.17).
- Stage 7 (task #1012, the default): generation at long context. One position's attention goes through
  `matmul2d` as a batch's does, exact precision, from 512 keys up (with fewer, a short prompt, the kernels a
  head are as fast): a row tile is a key/value head's heads (8 rows, 3 used), the scores a tile of 64 keys
  copied from the cache (`ikattqg1`, `ikattqm1`), the values the keys in ranges of 512 so the walk is many
  threadgroups, the ranges then added in order (`ikattvm1`, `ikattvr2`). The relative term and the scale of the
  keys nearer than the extent are a kernel a thread a (row, distance) (`ikattrl1`, and `ikattrl2` for a batch:
  inside the softmax's SIMD group those 16 terms a key were 10 ms a token, and 0.56 s of the 5.2 s read), and
  from 4,096 keys a row's softmax is three kernels a thread a (head, chunk of 256 keys) (`ikattsx1` to
  `ikattsx3`; a SIMD group a head over every key was 12.6 ms a token at 65,788 tokens). That last one changes
  the order of the softmax's sum for long rows (chunks, then across them); everything else sums in the old
  order. `XO_INK_GEN1=0` gives the kernels a head back at every length. What the kernels a head cost: at
  131,548 tokens of context a token was 113 ms (8.9 tokens a second), a key and a value read strided, once a
  head. Generation, tokens a second, against stage 6 (first looks, one run each, 100 tokens): after a short
  prompt 52.1 (51.9), after 5,113 tokens 45.4 (41.7), 16,468: 41.8 (33.1), 65,788: 36.1 (15.8); the read
  gains from `ikattrl2`: 5,113 tokens in 4.85 s (5.2), 16,468 in 17.3 s (18.3). The 100 tokens are the same at
  every length and `ink_batch_check.sh` passes. Two forms tried first and dropped: reading a cache row once a
  key/value head with a thread a key (slower: 41.7 to 32.3 tokens a second after 5,113 tokens; a thread
  walking keys one after another is the limit, not the bytes read), and the relative term inside the new
  softmax.
- Fewer dispatches a generated token (task #1030, `XO_INK_FUSE`, bits, 999201931215 by default since 2026-11-27 (2769518479 with the exact opt-in), 0 the
  kernels one by one, also for the chat server's engine): a token's nine kernels
  that read almost nothing cost about 7 us a dispatch each, 7 ms of a 25 ms token. Bit 1 runs a layer step's
  three message gates side by side (`ikctlh2g`, `ikctlog`, `ikrmsg`: three rows of each kernel's grid, 9
  dispatches as 3); bit 2 makes the stream's norm inside the mix over depth that reads it (`ikrmsmixq`, and a
  layer without messages gets its three mixes in that one dispatch); bit 4 lays one position's queries out by
  key head inside `ikqkvg` (for `ikattqg1`). The three keep every sum's order: with `XO_INK_FUSE=7` the last
  position's stream does not differ in a bit and generation went from 51.996 to 58.099 tokens a second after
  a short prompt and 41.649 to 45.833 after 16,468 tokens (xo-ai's first looks, one run each, 99 tokens).
  Bits 16 and 32 split each of the gate's sums over 4 or 8 threads a value (`ikctlos`): another order of the
  sum on purpose, a measurement switch (55.6 and 56.3 tokens a second short alone, the 100 tokens equal, the
  stream up to 3.5e-3 of its norm apart at 16,468). Bit 8 (in the default with the three): one position's
  convolution moves its own state on (`ikconvs` for `ikconv` then `ikconvst`: the thread of a channel reads
  the state, writes the result and then the state; 12 dispatches a layer step as 6), the same bits: with 15
  against 7, 58.545 to 60.476 tokens a second short and 46.004 to 46.764 at 16,468 (xo-ai's first looks).
  Bit 64 (off): a batch's gate values by one more `matmul2d` product (`ikmmn` on the hidden numbers and the
  gate's gain/forget block, then `ikctlom`) where `ikctlo` made 128 loads a thread: the 16,468 token read went
  from 17,234 to 16,888 ms and the 5,113 one from 4,864 to 4,765 (xo-ai's first looks); `matmul2d` orders the
  sums its own way, so it is classed with bits 16 and 32 although the stream did not differ in a bit there.
  Bit 128 (task #1031, in the default): one position's long softmax with a thread a key
  (`ikattsy1` to `ikattsy3` beside `ikattsx1` to `ikattsx3`, whose threads walk 256 keys each): the same bits,
  the sums added in the old order lane by lane (`simd_shuffle_down`, the SIMD groups chained); 143 against
  15: 47.120 to 50.152 tokens a second at 16,468 tokens, 44.434 to 46.964 at 32,908, 40.113 to 41.702 at
  65,788 (xo-ai's first looks).
  Bit 256 with 128 (in the default): the softmax's row maximum and row sum once a head (`ikattsyt`, `ikattsyr`) and not
  in every (head, chunk) threadgroup, the same bits: 399 against 143, 41.649 to 42.453 tokens a second at
  65,788 tokens, 46.964 to 47.165 at 32,908, 50.101 to 50.228 at 16,468 (xo-ai's first looks).
  Bit 512 with 8 (task #1032, in the default): one position's key and value convolutions side by side in one dispatch
  (`ikconvs2`), the same bits: 911 against 399, 60.476 to 60.588 tokens a second short and 50.228 to 50.588 at
  16,468 (xo-ai's first looks).
  Bits 1024, 2048 and 4096 (task #1033, in the default, the same bits): a softmax with a thread a key where a
  SIMD group's lanes each walked every 32nd key (`ikattsn` for a batch's rows of 4,096 keys or more, `ikattsn3`
  for one position below 4,096 keys: a threadgroup of 1,024 threads a row, each old lane's sum kept in its
  order inside one SIMD group), and the gates' hidden numbers for a batch in tiles of 16 rows (`ikmmn16`). The
  16,468 token read went from 14,708 to 14,455 ms with 1024 and 4096, generation at 16,468 from 50.588 to
  51.429 tokens a second with 2048 (xo-ai's first looks). For every row of a batch, short ones too, `ikattsn`
  was slower (14,712 to 14,940 ms), hence its threshold.
  Bits 8192, 16384 and 65536 (tasks #1034 and #1035, in the default, the same bits): shorter runs of loads a thread with
  every sum in its old order. `ikrouterw`: 8 SIMD groups a (position, expert), each lane of `ikrouter` adding 72
  products in a row before; `ikctlogw`: 8 lanes a value of the gate, whose thread added 128 products in a row;
  `ikrmsmixqw`: four threads a lane of the norm and mix. In each the old lane's values sit in the lanes of one
  SIMD group and lane 0 adds them through `simd_shuffle_down`, or a thread makes whole sums of its share. One
  position and small batches only (for a batch of 1,024 the router's form took the 16,468 token read from
  14,460 to 24,297 ms). Generation, xo-ai's first looks, 8079 / with 8192 and 16384 / with 65536 too: 60.773 /
  63.830 / 66.398 tokens a second short, 55.153 / 58.201 / 60.109 at 2,782, 51.482 / 53.951 / 55.743 at
  16,468. Dropped: the experts with a thread a block of 16 codes (5.7 ms a token slower, and other bits on the
  model though its unit test passed: gotchas/metal-add-written-another-way.md).
  Bit 131072 (task #1037, the same bits, in the default): one position's attention products (`ikattqm1d`,
  `ikattvm1d`) take the key and the value cache as matmul2d's second operand directly for every tile of 64 keys
  that lies whole in the cache; only a tile that wraps the ring or holds the tail is still copied through
  threadgroup memory. Generation, xo-ai's first looks, 98191 / 229263: 66.443 / 66.532 tokens a second short,
  59.927 / 61.952 at 2,782, 56.027 / 57.625 at 16,468. Not with half precision caches (`XO_INK_KVH`).
  Bit 1048576 (tasks #1038 and #1043, the same bits, in the default): the read's floating point experts in
  tiles of 64 slots. The slots are as before (a batch's picks sorted by expert, units of 16); `ikxtiles` lists
  every 4 units of one expert in a row as one tile for `ikxqf64`, which unpacks a step's 64 by 64 weights once
  for 64 slots where `ikxqf` unpacks them for 16; the units left over stay with `ikxqf`. xo-ai's single kernel
  bench has the exact float32 product at 5.5e12 multiply-adds a second in tiles of 16 rows and 10.0e12 in
  tiles of 64; the 16,468 token read went from 14,435 to 13,447 ms (first looks), the leftover units now 37% of
  the experts' time.
  Bit 16777216 (task #1043, the same bits, in the default): the affine experts (layers 20 to 23) in tiles of 64
  slots too (`ikxqa64` with `ikxtiles`' list): 0.60 to 0.53 s of the 16,468 token read's kernel time, too small
  to see in the read's own time. An expert's leftover units as one tile of 48 or 32 slots gave nothing and
  were removed: a small dispatch costs its latency, not its work.
  Bit 67108864 (task #1043, the same bits, in the default): the read's attention products take the key and
  value caches as `matmul2d`'s second operand where a tile's 64 keys lie whole in the cache (`ikattqmd`,
  `ikattvmd`; bit 131072's way for one position), with no copy through threadgroup memory: the 16,468 token
  read went from 13,382 to 12,950 ms (first looks). Float32 caches only.
  Bits 536870912 and 2147483648 (task #1043, the same bits, in the default): the read's dense products
  (`ikmmx64`) and its attention values (`ikattvmd64`) in tiles of 64 rows where they ran 32: the 16,468 token
  read went from 12,965 to about 12,480 ms (first looks). The scores in tiles of 64 gave nothing.
  Bit 34359738368 (task #1045, xw #504 to #506; off, a switch): the read's attention in ONE pass, mlx-lm's
  method for this model (`ikattfa`, a port of mlx-lm's `relative_attention` kernel, MIT, Copyright Apple
  Inc.; `ikattrb` writes its table of relative terms): no score matrix, half operands with float32 sums, an
  online softmax from the sink's logit. With `XO_INK_KVH=1` it reads the caches as half (`ikattfak`). Not the
  float32 chain's bits. The kernels are mlx-lm's text with Xo's inputs substituted: alone on the model's shape
  (`metal fabench`) a dispatch of 1,024 rows over 16,384 keys takes 10.9 ms on half caches where mlx-lm's own
  text takes 10.6 ms and a first port in other words took 19.4 ms (bench/results/ink-fuse-2026-11-27.md).
  Bit 549755813888 (task #1045; on by default since 2026-11-27; with bit 34359738368 and 16 bit caches): the same one pass
  attention in the form of mlx's steel attention "nax" kernels (`ikattfnk`; MIT, Copyright Apple Inc.):
  `matmul2d` 16 x 32 x 16 a SIMD group with its operands and results in cooperative tensors and the
  reduced-precision flag. It is mlx's form for its plain scaled dot product attention, not the kernel mlx-lm
  runs for this model. Alone a dispatch takes 4.8 ms where `ikattfak` takes 11.0; the 65,788 token read went
  from 28,562 to 23,036 ms in a first look. With float32 caches (`XO_INK_KVH=0`, the exact opt-in) the
  switch does nothing: the form is slower there, so `ikattfa` runs. `XO_INK_FNFT=1` (the default since 2026-11-27, with the bit and
  bfloat caches; `XO_INK_FNFT=0` the half fragments): the keys' and values' fragments go into `matmul2d` as bfloat, as stored, where the
  default converts each to half (the 65,788 token read 19,630 ms where the bit alone gives 23,047; other
  last bits, since a bfloat outside half's exponent range does not convert exactly); `XO_INK_FNFT=2` the
  queries' fragments too, mlx's own form with a bfloat16 model (no faster: 19,622 ms).
  Tried and dropped: a gate's three kernels in one
  threadgroup (4.5 times as long as the chain: gotchas/metal-fusion-drops-width.md) and the gate's table laid
  out by value (about 5% of a token slower, twice). Rows and a table of a token's kernels against a
  memory-bandwidth floor: bench/results/ink-fuse-2026-11-27.md. Tests: inkfuse_test.xo, each kernel against
  the chain it replaces on the GPU, bit for bit where the order is kept.
- The batched read's lists of an expert's users (task #1020, `ikusers`): a thread an expert walked the batch's
  4,096 picks alone, 357 us a run of a 512-position batch (the read's per-kernel profile, 0.57 s of a
  16,468-token read's 17.3). Now a SIMD group an expert: each lane counts its share of the positions, the
  lanes before it give its place, and it writes its own entries, so the lists are the same lists in the same
  order and the engine's output the same bits (the last prompt position's stream after each of the 48 layer
  steps, and 100 generated tokens, at 5,113 and 16,468 tokens). The read: 4,882 to 4,720 ms at 5,113 tokens
  and 17,291 to 16,768 ms at 16,468 (first looks, single runs). Test: ink_test.xo, the lists against a count
  on the CPU at 500, 512, 8 and 1 positions.
- The batched read's attention values in narrower tiles (task #1020, `ikattvm`): the product of a part's
  probabilities and the cached values ran in tiles of 32 rows by 64 of the 128 outputs, 96 threadgroups a
  part, each walking every key: 2.5 times the product's floor where the scores' product (816 threadgroups) is
  at 1.3. In tiles of 16 outputs it runs 384 threadgroups, copies the same values in all and adds the same
  products a value in the same order, so the output is the same bits (the last prompt position's stream at
  all 48 layer steps and 100 generated tokens, at 5,113 and 16,468 tokens). The read: 4,721 to 4,578 ms at
  5,113 tokens and 16,774 to 16,203 ms at 16,468 (first looks, single runs); the kernel's own time in a
  16,468-token read 1.67 s to 1.16 s. Tiles of 8 outputs gave the gain back. Test: ink_test.xo's batch
  attention against the kernels a key (it fails with the copy's offset off by one).
- The read's batch is 1,024 positions (task #1020; `INK_BX`, 512 until 2026-11-27): an expert has about 64
  users in a batch where it had 32, so half the share of its last tile of 16 slots is padding (rounding an
  expert's slots to 8 with tiles of 8 for the remainder was tried first and was slower: matmul2d takes no tile
  under 8 rows, and tiles of 8 cost more than the padding). The batch does not change a tile's sums, so the
  output is the same bits (the last prompt position's stream at all 48 layer steps and 100 generated tokens,
  at 5,113 and 16,468 tokens). The read: 4,591 to 4,137 ms at 5,113 tokens and 16,234 to 14,751 ms at 16,468
  (first looks, single runs). It costs memory: every per-batch buffer and the windowed steps' rings are a
  batch longer, peak footprint 18,444 to 18,964 MB at 16,468 tokens (17,653 to 18,176 MB at 5,113).
  `XO_INK_BX=512` (a multiple of 64 from 64 to 1,024) sizes them for a smaller batch and gives that memory
  back; a state stored on disk carries the batch size in its key, so one stored at another size is read
  again, not restored. `bench/qwen-lowbit/ink_batch_check.sh` reads a prompt a token at a time and in
  batches of 1,024, 512, 64 and 16, and once with `XO_INK_BX=512` (that last run failed in this change's
  first build: the experts' users lists were sized by the batch while the kernels stride them by `INK_BX`).
- How far a result depends on the order of its sums (task #1021): at about 5,000 tokens of context the last
  prompt position's stream after the 48 layer steps differs by 1.5% to 2% of its norm between forms that
  differ only in the last bits of a sum (the experts by expert, in slots, or a position; the dense rows by row
  kernels or `matmul2d`): the three passes over the core amplify a last bit through a near-tie in a router.
  On one prompt the runs fall into two groups that do not follow the expert form; on a second all three forms
  are that far apart. The generated tokens were the same in every such comparison made (24 to 300 tokens).
  So a difference of that size between two forms is not by itself a fault; the unit tests' bounds (1e-5 of a
  value a kernel) and the tokens are the checks.
- `XO_INK_HOLD_MS=N`: the run waits N ms after loading (before the prompt's clock) and after its last line,
  printing `hold: loaded` and `hold: done`, so `bench/qwen-lowbit/guard.sh` (`GUARD_VMMAP_AT`) can sample the
  process's GPU buffers outside the timed parts.
- `XO_INK_BX`: the read's batch, 2,048 positions by default since 2026-11-27 (mlx-lm's own read step, xw
  #506; decision 0773); `XO_INK_BX=1024` is the batch of before and takes less memory. An expert has twice the
  rows a batch at 2,048, so fewer fall to the leftover tiles of 16.
- `XO_INK_XH`: 16 bit operands in a batch's products, by part (1 and 2 the experts, 4 the dense products, 8
  the gate, 16 the attention scores); 15 by default since 2026-11-27 in the default precision, as bfloat, the
  type of mlx-lm's stream and weight tiles (xw #506). `XO_INK_XH16=half` gives IEEE half, `XO_INK_XH=0`
  float32 operands. With the exact opt-in (`XO_INK_MM=1 XO_INK_XMM=1`) the operands are float32 unless
  `XO_INK_XH` asks.
- `XO_INK_KPROF=1`: the GPU's time by kernel over the generation (each kernel then a batch of its own); `2`: over
  the prompt's read. With `XO_METAL_LABELS=1` each profiled run's encoder carries its kernel's name, so a GPU
  trace (xctrace's Metal instruments) shows the runs by kernel (task #1041). The
  kernels that reduce a whole vector (the norm, the mix over depth, the loop's message gate) run as threadgroups
  of 256 threads whose SIMD groups' sums meet in threadgroup memory: on one SIMD group of 32 threads they were
  half of a token's time.
- `XO_INK_POS`: the positions the caches hold (2,048, or the prompt and its tokens when longer).
- `XO_INK_SNAP=FILE` with `XO_INK_SNAP_N=K` (task #1002): the state after the prompt's first K tokens is
  written to FILE when the read reaches K, and restored from it when a later prompt starts with exactly those
  K tokens. A step with a window writes its ring of 1,024 positions, a step that attends over everything all
  K, so a file is about 340 MB plus 66 KB a token (float32 as the caches are; half of that at 16 bits, not done).

- `XO_INK_SNAP_FMT=f32|f16|q8|q4`: the format a snapshot's key and value caches are written in (float32 by
  default; float16; blocks of 32 values with a float16 scale and 8 or 4 bit codes). A file says its own format
  and is restored from it. `XO_INK_SNAP_DIRECT=1` reads the file past the OS file cache. What a format costs in
  the answers is being measured (task #1002); only float32 is known to give the same tokens.
- `XO_INK_SNAP2=FILE` with `XO_INK_SNAP2_SKIP=H` (task #1003): after the first snapshot is restored, a second
  document's float32 snapshot is put after it without its first H positions (`Ink.snap_append`): its keys and
  values of the steps that attend over everything are appended, its recent positions go into the windowed
  steps' rings. The second document's state was made without seeing the first: what that costs is measured by
  bench/snapcompose. Checked for its mechanics only (a document restored and appended to itself: no error at
  10,170 positions, the same reply).
- `XO_INK_FORCE=IDS` feeds those tokens after the prompt whatever is picked and `XO_INK_LOGITS=FILE` writes
  every generated step's logits, so two runs can be compared on the same next-token distributions.
- `XO_INK_TEMP=T` with `XO_INK_SEED=N`: tokens sampled at temperature T from the whole distribution (the
  recommended top_p 1.0 and top_k 0), the same tokens for the same seed; unset or 0: the most likely token.
  `XO_INK_STOP=1` ends the generation at the end of sampling token. (Built for task #1010; the sampling has unit
  tests of its generator only and has not been run against a reference.)
- In memory, for a server (task #1006): `Ink.snap_keep(k)` keeps the state after k positions, `snap_back(h)`
  puts it back, `snap_drop(h)` frees it, `snap_held(h)` is its bytes. Going back to an earlier position is
  exact only through a kept state or a snapshot: the short convolutions' states and the rings of the windowed
  steps are overwritten as tokens come. `XO_INK_KEEP=1` checks it on a prompt.

For a harness (task #1010): `metal inkmsgs DIR FILE [EFFORT]` prints the ids of a conversation (FILE: a JSON
object with `messages` and `tools` in OpenAI's shapes, rendered by `chat.ink_prompt`), and `metal inkreply DIR
IDS` prints a generated reply as one JSON object (`text`, `thinking`, `tool`, `args`: `chat.ink_reply_json`).

Kernels: `metal/kernels/ink.metal`; tests of the number formats, the convolution and the snapshot formats: `metal/ink_test.xo`.

## Prompts from text (GLM-5.3, DeepSeek-V4.1)

The two commands above take prompt ids. `chat/` also holds both models'
tokenizers and chat formats, so a prompt can be made from text with no
Python:

- `metal glmids DIR TEXT [EFFORT]` and `metal dsids DIR TEXT` print the
  ids of TEXT as one user turn (EFFORT `low`, the default, `high` or
  `max`); `metal glm5chat DIR TEXT [N] [EFFORT]` and `metal ds41chat DIR
  TEXT [N]` run the model on them, after one `PROMPT` line of the ids;
  `metal detok DIR IDS` prints the text of ids (an `OUT` line's). DIR is
  the model's directory with its `tokenizer.json`.
- `chat/tok.xo` reads each `tokenizer.json`'s own word pattern (GLM's
  one Split and `ignore_merges`; DeepSeek's three Splits), and
  `chat/glm_chat.xo` and `chat/ds_chat.xo` write the chat formats
  (GLM's from its `chat_template.jinja`; DeepSeek's from mlx-vlm's
  default template, MIT, since the model ships none).
- They are held to the models' own tools by vectors made once with
  Hugging Face's `tokenizers` and `jinja2` (`chat/testdata/`): the word
  patterns and the rendered prompts in `xo test ./chat` (no model
  needed), and the ids with the model present: `xo run ./tokcheck DIR
  chat/testdata/glm_ids.json` (and `ds_ids.json`).

Inkling 2 Mini (task #1007) has the same three pieces, ahead of its engine: its word pattern in `chat/tok.xo`
(letters cut by case, as its `tokenizer.json` asks), its chat format in `chat/ink_chat.xo` (`ink_prompt`: tools
declared as sorted JSON, the thinking effort line, text, thinking and tool call messages; `ink_reply` reads a
reply back into text, thinking and calls with their JSON arguments), and `metal inkids DIR TEXT [EFFORT]`. Held
the same way: `chat/testdata/ink_words.json`, `ink_ids.json` (`tokcheck`) and `ink_chat.json` (27 conversations
rendered by the model's template, with the ids of each).

The Anthropic messages endpoint (task #1006, for Claude Code as the harness) answers through a text-level
`Backend` (`chat/api.xo`: a prompt in, the reply's raw text out piece by piece), so its own work is tested with a
scripted backend and no model (`chat/api_test.xo`). The backend names its chat format; Inkling's is read while
it is written (`ink_view`): the stream carries a `thinking` block, the text and each tool call as a `tool_use`
block as soon as its message ends, and no marker of the format shows however the reply is cut. A request's
thinking blocks go back into the conversation for a format that keeps them. The other formats stream their text
and give their calls at the end, as before.

`metal serve DIR` on an Inkling 2 Mini directory serves it (`metal/inklm.xo`, one conversation, `XO_INK_POS`
positions, 32,768 unless set). The server hands the engine a prompt 1,024 positions a turn (512 before the
batch of 2026-11-27, `XO_INK_BX`), the
engine's largest batch (`metal serve`'s piece; it was 64 until 2026-11-27, and a served prompt was read at the
old rate: a request of 16,469 tokens took 43.3 s, 18.8 s since, with the same reply), so a harness's long system
prompt takes about 17 s the first time; what makes the next request fast is the state kept one token
before each prompt's end (`XO_INK_KEEPS` of them, 2; about 340 MB each past 1,024 positions and 66 KB a
position more, 1.4 GB at 15,600): a cut back is
exact only at a kept state, and the next request, which is that prompt and more, goes back to it and reads only
what is new. A request's `cache_control` marks are parsed and reach the backend as offsets in the prompt
(`mark_offsets`), with `cache_creation_input_tokens` and `cache_read_input_tokens` in the usage. The engine
backend reads the prompt up to each mark as a part of its own and tells the engine (`Engine.mark`): Inkling keeps
a state there, among the marks' own (`XO_INK_MARKS`, 2), so another conversation on the same system prompt starts
from its end and not from nothing; the other engines' cuts are exact and they do nothing.

A mark's state outlives the process when `XO_INK_STATE_DIR` names a directory (`metal/inkstate.xo`, task #1018;
unset, nothing is written): at a mark of 1,024 positions or more (`XO_INK_STATE_MIN`) the state is written once
to `KEY.xoinksn`, under a temporary name first and then renamed, so a file of that name is whole. A request
whose kept conversations fall short of one of its marks asks the engine for a stored state (`Engine.resume`)
before it reads: a new server process then restores a system prompt it has seen in about the time the file
takes to read, and reads only what follows. KEY is the sha256 of the prefix's token ids, the weights' id
(config.json and each safetensors file's name, size and header), the engine's id and the state's format
(float32, exact). The engine's id is the hash of the sources the binary was built from (the module's Xo files,
its kernels and the Metal shim's source, embedded at build time), so a state written by another build of the
engine is not found: no constant to raise, and a rebuild after any change to the engine reads the prompt once
more. The shim's library is built apart (`build.sh`), so the id also covers the library as loaded: the
sha256 of the file the loader took it from (`xg_self_path`), read once at start; a rebuilt shim misses. The file's own token ids are checked again when it is restored. Limits: the
directory holds at most 8 GB of states (`XO_INK_STATE_MAX_GB`; the one written or restored longest ago goes
first, the one just written never, with a `KEY.used` note written at each restore as the record of use), and
nothing is written unless 60 GB stay free on its volume afterwards (`XO_INK_STATE_FLOOR_GB`). What the store
did is in the server's stats (`state_store`). The other engines store no states: they answer "not supported"
and the prompt is read in full. Tested without a model (`metal/inkstate_test.xo`: the key, the ids, the cap,
the floor, the rename; `chat/engine_test.xo`: the server's use of `Engine.resume` and both fallbacks); that a
restored state gives the same reply as a read one is a measurement on the model, not shown by these tests.

`proxy LLAMA_URL FORMAT [ADDR]` (`proxy/main.xo`) is the same messages endpoint in front of llama.cpp's server
(`chat/llama.xo`, a second `Backend`): the request is written in the model's chat format, sent to `/completion`
as text, and the stream read back into blocks. Start llama-server with `--special` so the format's markers are in
its text. Tested against a scripted server in the test's own process (`chat/llama_test.xo`), no model.
`proxy script FORMAT [ADDR [MODEL_DIR]]` has no model at all: one fixed reply, and with `XO_CHAT_SIZES=1` a log
line of each request's prompt by part. Claude Code's first request (`claude -p`, 2026-11-26) measured that way
in Inkling's format and tokens: 15,614 (its 12 tools 9,011, its system prompt 6,148, the messages 443), one
`cache_control` mark at the system prompt's end. At a token a batch that is about 5 minutes for the first read;
the mark's kept state is what later conversations start from.
`proxy scenario FILE [ADDR [MODEL_DIR]]` plays a list of scripted steps (thinking, text, a tool call with its
arguments), the step chosen by the replies the request's conversation already has: a harness's whole tool loop
runs through the endpoint with replies known beforehand (`chat/api_test.xo` plays the harness's side).

What the endpoint takes: `stream`, system text or blocks, text, `tool_use`, `tool_result` and `thinking` blocks,
`tools`, `max_tokens` (cut to `XO_CHAT_MAX_REPLY`, 1,024 unless set: Claude Code asks for 32,000),
`temperature`, `top_p`, `seed`, `cache_control`, and `stop_sequences` for a format read while it is written (Inkling's:
the reply ends before the stop, none of its start shows, `stop_reason` is `stop_sequence`). What it refuses: image and document blocks (400, naming the type; a
reply about a picture the model never saw would be made up). One member that is not Anthropic's: a request with
`"xo_ids": true` gets `xo_reply_ids` (the reply's token ids, from an engine in the server's process),
`xo_prompt_tokens` and `xo_finish` in its answer, for a harness that records what it sampled
(bench/xo-multistep's runner). `"xo_effort": NAME` sets the thinking effort of a format that has one (Inkling's effort
line; the format's default without it). `tool_choice` none leaves the tools out of the
prompt; a forced tool is not forced (the model decides). Not there yet: `stop_sequences` for the formats read at
the end.
