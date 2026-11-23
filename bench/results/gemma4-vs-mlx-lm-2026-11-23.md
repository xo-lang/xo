# Gemma 4 on Metal: examples/llm against mlx-lm

Task #765. Measured on 2026-11-23 on the Mac Studio (Apple M5 Ultra, 96
GB), back to back in one job each, with mlx 0.32.4 and mlx-lm 0.32.2.
The Xo side is `examples/llm/metal` (landed in 3e3799b559; the rows were
measured on its working tree before that push), Metal kernels written as
text in Xo and run through a small Objective-C shim, no ML framework.
Both sides read the same 4 bit MLX safetensors weights of Gemma 4 E2B,
E4B and 26B (26B-A4B, a mixture of experts). mlx-lm runs in its default
bfloat16 unless a row says otherwise. The names in the last column are
the jobs' logs (`xo-ai-NAME`), kept on the Mac, not in the repository.

Xo's tokens a second are the tokens generated over the time generating
them; mlx-lm's are `stream_generate`'s `generation_tps`. "A step in
flight" means Xo queues the next token's GPU work before reading the
current one back. The ids Xo generates equal the reference ids (mlx-lm in
float32 for E2B and E4B, Xo's own exact mode for 26B) in every row.

## One conversation, tokens a second

| Measure | Xo | mlx-lm | Log |
|---|---|---|---|
| 26B, 100 tokens after a 28 token prompt, a step in flight | 235.5 to 240.2 | 167.2 to 171.4 | s212 |
| 26B, the same, no step in flight | 223.4 to 224.4 (second round 202.2 to 218.4) | 167.2 to 171.4 | s212 |
| 26B, 40 tokens after an 8000 token prompt (2 byte cache) | 174.6 to 176.2 | 137.8 to 139.1 | s212 |
| E4B, 120 tokens, a step in flight | 185.9 to 188.1 | 166.7 and 167.2 | s208 |
| E2B, 120 tokens, a step in flight | 287.4 to 295.0 | 228.0 (one round 185.6) | s208 |

## Reading a long prompt (26B, 8000 tokens, second pass)

| Mode | Xo | mlx-lm | Log |
|---|---|---|---|
| bfloat16 | 1126 to 1128 ms | 1048 and 1181 ms | s212 |
| float32 (Xo with TF32 products, mlx-lm in float32 at its TF32 default) | 1582 to 1612 ms | 1871 and 1909 ms | s212 |

The bfloat16 read is not ahead: Xo's times sit inside mlx-lm's own
spread.

## Start and memory (a new process to 20 tokens)

The model file in the page cache; runs 2 and 3 of 3 (s221). Peak
footprint is macOS's `phys_footprint`: Xo maps the weights file in place
(read only, file backed), and those pages are not in the footprint;
mlx-lm loads the weights into its own memory. Xo's E2B and E4B
footprints are after the one-conversation mode stopped reserving 16
cache slots (s223; 5.31 and 15.60 GB before, s221).

| Model | Xo wall | mlx-lm wall | Xo peak footprint | mlx-lm peak footprint |
|---|---|---|---|---|
| E2B | 0.47, 0.47 s | 1.73, 1.79 s | 1.08 GB | 3.78 GB |
| E4B | 0.80, 0.78 s | 1.85, 1.88 s | 2.45 GB | 5.36 GB |
| 26B | 1.25, 1.25 s | 2.27, 2.26 s | 5.79 GB | 15.38 GB |

## Several conversations at once: mlx-lm ahead

Xo stepping 8 or 16 conversations together (tokens over all
conversations, over a step's time) against mlx-lm's `batch_generate`
(`generation_tps`), s243. Xo "before" is the product kernel used until
2026-11-23; "now" the one-run kernel for 6 to 32 positions.

| | Xo before | Xo now | mlx-lm |
|---|---|---|---|
| E2B, 8 | 813.2 | 895.0 | 1189.0, 1202.4 |
| E2B, 16 | 1087.1 | 1247.6 | 1765.3, 1762.0 |
| E4B, 8 | 516.7 | 577.0 | 743.4, 745.6 |
| E4B, 16 | 634.2 | 786.9 | 1118.5, 1117.7 |

Later the same night the vocabulary head moved onto that kernel too
(s245, Xo alone, two rounds): E2B 8 908.3 and 930.2, 16 1330.7 and
1322.5; E4B 8 586.8 and 595.0, 16 808.7 and 838.3; the same ids.

## The change that mattered: a kernel's own GPU time

`XO_METAL_PROF=1` runs each kernel in its own compute pass and reads the
GPU's timestamps at the pass boundaries (a token profiled reads about 13
percent over unprofiled). On one 26B token it showed kernels that read no
weights taking 10 to 23 us a run, because every SIMD group computed the
same norm again through a serial chain of loads:

| Kernel (26B, one token) | Before | After (the norm made once) |
|---|---|---|
| xfinal, then xfin1 | 683 us | 246 us |
| mlpnr2, then xnr1 + mlphr2 | 954 us | 194 + 447 us |
| xqkvnorm, then xqkvn1 | 309 us | 181 us |
| the token | 5206 us | 4310 us |

26B generation with a step in flight went from 181 to 186 tok/s before
the change to 219.5 to 222.8 (s208), and E4B from 164 to 165 (level with
mlx-lm) to 185.9 to 188.1.

## Tried, no gain

| Change | Result | Log |
|---|---|---|
| Weights held with mlock (`XO_MOE_WIRE=1`), 26B | load 1247 and 1163 ms against 172 and 219; 167.4 to 169.5 tok/s against 237.3 to 240.8; after 8000 tokens 97.5 to 97.7 against 175.1 to 176.5 | s225 |
| Weights copied into Metal shared memory (`XO_METAL_COPY=1`) | generation the same (E4B 181.1 to 187.6 against 182.0 to 186.7; E2B 291.7 to 293.2 against 295.4 to 297.6); load plus first prompt longer | s226 |
| Expert tiles of two sizes or of 32 rows in the long read | no gain | s214 |
| A layer's four tail runs in one threadgroup (E4B) | 76 to 106 us against 28 | s215, s216b |
| More rows a SIMD group, or a row over more groups (26B experts) | no gain | s217, s218 |
| Reading the mapped weights ahead on other threads | no gain on the first prompt | s222, s224 |
| The next step's weight words loaded before the current product (several conversations) | E2B 16: 1231.7 and 1208.8 against 1330.7 and 1322.5 | s245 |
| A staged weight tile for several conversations (each word loaded once) | E2B 16: 1233.3 and 1257.7 against 1241.6 and 1253.0 | s244 |
