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
  tensors lie in the GGUF's files, which `XO_QWEN_GGUF=GGUF_DIR` reads.
- `guard.sh` (`guard_run TAG OUT SECONDS CMD...`): one model run at a time under a
  memory watchdog (free memory, swap growth, seconds), whose process id is the
  model's own and whose stop is TERM then KILL; every run script of these
  results sources it (task #952, knowledgebase/gotchas/watchdog-kills-time-not-model.md).
  `guard_test.sh` checks it with a stand-in model.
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
