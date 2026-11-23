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
