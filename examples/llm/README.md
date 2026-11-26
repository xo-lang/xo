# examples/llm

Language model inference written in Xo, three ways. Each reads the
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
