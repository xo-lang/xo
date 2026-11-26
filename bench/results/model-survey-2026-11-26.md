# Newer open-weight models and this engine (task #997, 2026-11-26)

Question (owner): are there models released in the last months that this engine has a better chance of making
fast on the 96 GB Mac than GLM-5.3-Flash. A survey; nothing was downloaded but one model's config.json and
README. What is marked "search summary" was read from search results only, not from the source.

What a good fit looks like, from this week's measurements: the whole model in memory (GLM-5.3-Flash's tokens
wait for experts read from the SSD: 26 a token at a 34,000 MB pool, 6.6 at 52,000 MB, and its speed follows that
number), few sequential GPU runs a token (167 us of each run is not GPU time), and weights in a form the
engine's kernels already unpack.

## Inkling 2 Mini (Thinking Machines): the candidate

From the repository's own files (huggingface.co/thinkingmachines/Inkling-2-Mini, config.json and README.md,
fetched 2026-11-26):

- License: Apache 2.0 (README front matter).
- `inkling2_loop`: hidden size 2,304, 24 layers, of which layers 6 to 17 are run three times (`loop_config`:
  core_start 6, core_end 18, num_passes 3, gate_rank 64): 48 layer steps a token.
- Attention: 24 heads, 8 key-value heads, head dimension 128; 20 layers with a sliding window of 1,024 tokens and
  4 global ones (5, 11, 17, 23); a relative position term (d_rel 16, extent 1,024); a short convolution (kernel 4).
- Feed-forward: 128 routed experts a layer, 8 picked, no shared expert, intermediate size 1,152: an expert is
  three matrices of 1,152 x 2,304.
- Vocabulary 201,024; a next-token-prediction block of 3 layers (`mtp_config`, block size 8); a vision tower.
- The checkpoint's `quantization_config` names NVFP4; the README names Unsloth's GGUF builds and llama.cpp.

From search summaries (not verified): 26.4B parameters, 3.4B active a token (about 5.4B with the loop); an
8 bit build of about 17.5 GB; released about 2026-11-21.

Against the engine:

- It sits whole in memory several times over: no expert pool, no reads a token, no file cache question.
- Its expert math a token is about 8 x 3 x 2.65M x 48 = 3.1G weights against GLM-5.3-Flash's 8.6G.
- Reused: the Metal shim and kernels' structure, the router and expert kernels, the GGUF decoders if a GGUF build
  is taken, the batch prompt reader, the guard. New: the loop and its gate, this attention (sliding window,
  relative positions, the convolution), the tokenizer and template (as task #989 did for the other two), the
  prediction block if drafting is wanted.
- An estimate, nothing measured: two to three times GLM-5.3-Flash's tokens a second at the same kernel
  efficiency, and more if the 48 steps a token can go in few GPU runs (no cut is needed with every expert held).

Needs the owner's word: the download (xw ask #439).

## Others looked at

| model | what was found | fit |
|---|---|---|
| Inkling 2 Small (Thinking Machines) | search summary: 594B parameters, 17B active, 48 layers, 384 experts a layer; announced 2026-11-05, open weights "to follow" | no: about 150 GB at 2 bits |
| Inkling (Thinking Machines, July 2026) | search summary: 975B parameters, 41B active, on Hugging Face | no: far beyond the machine |
| Qwen 3.6 / 3.8 (27B to 35B, named by Mac guides) | search summary only; dense models | fit in memory, but a dense model has no sparsity for this engine to use: MLX and llama.cpp already serve them |
| Kimi K3 | search summary: about 1.4 TB at 4 bits | no |

Not yet looked at: the 20B to 120B mixture-of-experts models of the autumn beyond these names; a second pass
would list them from the model hubs' own pages.
