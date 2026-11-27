# Inkling 2 Mini: the Xo engine against the better of MLX and llama.cpp (owner target, 2026-11-26)

The owner's target (xw decision #480): the Xo engine ahead of the better of MLX and llama.cpp on every Inkling row
measured on 2026-11-26, prompt read and generation, at each context length. This table is the one place the gap
is tracked: it is updated with each pushed engine change, and a row counts as ahead only on clean rows (a
reserved window, no void mark) of both sides.

Every competitor figure and every Xo figure marked "window", "void" or "first look" is copied from
[smallmodel-2026-11-26.md](smallmodel-2026-11-26.md), which holds the runs, their marks and their conditions; the
Xo figures of the last change are from the pairs below, until a reserved window measures them. The Xo engine runs its own build of the model (oQ4e); llama.cpp runs Q4_K_M and MLX a 4-bit build, so the
three do not share weights. Tokens a second throughout; "gap" is the newest Xo figure over the best competitor.

## State at main b745ddc9ce, the 13:36 window of 2026-11-27: the default precision is mlx-lm's (decision 0773)

| row | Xo, b745ddc9ce | best competitor | gap | Xo in exact float32 (887e63e9b9, 12:26; 131,548: 80ca0f04d3, 06:35) |
|---|---|---|---|---|
| short prompt, generation | 65.6 | 46.2 llama.cpp; 42.1 MLX | 1.42 | 66.0 |
| 2,782 tokens, read | 2,137 | 3,359 / 3,364 MLX (21:30; 2,783 at 02:39) | 0.64 | 1,381 |
| 2,782 tokens, generation | 61.7 | 45.5 llama.cpp; 44.8 MLX | 1.36 | 61.9 |
| 16,468 tokens, read | 1,911 | 3,233 MLX | 0.59 | 1,267 |
| 16,468 tokens, generation | 57.3 | 43.6 llama.cpp; 43.6 MLX | 1.31 | 57.4 |
| 32,908 tokens, read | 1,638 | 2,909 MLX | 0.56 | 1,121 |
| 32,908 tokens, generation | 53.4 | 42.6 MLX; 42.1 llama.cpp | 1.25 | 53.4 |
| 65,788 tokens, read | 1,278 | 2,288 MLX (2,312 at 02:39, void) | 0.56 | 914 |
| 65,788 tokens, generation | 46.4 | 40.7 MLX (40.8 at 02:39, void); 38.7 llama.cpp | 1.14 | 46.6 |
| 131,548 tokens, read | 842 | 1,613 MLX (1,607 at 04:19) | 0.52 | 547 (638 on void rows at 887e63e9b9) |
| 131,548 tokens, generation | 37.2 | 35.8 MLX (04:19; 35.5 before); 33.3 llama.cpp | 1.04 | 37.3 |

Every Xo and competitor figure is a row without a void mark in a reserved window; the competitors' rows are
the 02:39 window's (131,548: the 04:19 window's), the same shapes on the same Mac the same night, where no
earlier clean row was better. Ahead on six rows of eleven: every generation row, the short prompt to 131,548
tokens, by 4 to 42%. Behind on five: every read row, 1.6 to 1.9 times.

What changed in this state: the owner's decision of 2026-11-27 (xw #501, decision 0773) made mlx-lm's precision
the engine's default: matmul2d's reduced-precision flag on float32 operands in a batch's dense and expert
products, which is what mlx-lm's and llama.cpp's own kernels do. The read gained 40 to 55% over exact float32
at 2,782 to 65,788 tokens (55, 51, 46 and 40%; 842 against void rows' 638 at 131,548); generation is unchanged. `XO_INK_MM=1 XO_INK_XMM=1` gives exact float32, the last
column. What the default costs in the answers is in
[inkling-precision-2026-11-27.md](inkling-precision-2026-11-27.md) (on a 20,256-token text perplexity 9.6866
to 9.7391, the same most likely token at 241 of 256 positions). The rows are also the first under the
guard's sustained-load rule (xw #502): the 131,548 and 65,788 rows had 1 to 3 samples of 33 to 85 with other
processes over 200% CPU, which the rule prints and does not void.

Why exact float32 could not close the read's gap:
[inkling-read-ceiling-2026-11-27.md](inkling-read-ceiling-2026-11-27.md) (matmul2d tops out at 10 to 12e12
multiply-adds a second in exact float32; mlx-lm's kernels run 17.6 to 23.3 with the reduced-precision flag and
16 bit operands).

What the switches that are off by default would add, were the owner to turn them on
([inkling-precision-2026-11-27.md](inkling-precision-2026-11-27.md); first looks on main 3d87b0281f and
80ca0f04d3): half operands in the read's products about a third of the read (9,681 ms where 14,649 at 16,468
tokens), half caches about 7% of generation at 65,788, the router's sums in four chains about 3% of
generation; a read batch of 2,048 positions 6% of the read for 1.04 GB. Strict math in the kernels would cost
1 to 2% of generation.

## The pairs behind the Xo figures (2026-11-26, not a reserved window; the guard's marks as logged)

Alternating, two rows each, 300 tokens generated, through bench/qwen-lowbit/guard.sh. Stage 5 against main
2d29867f5a (21:52 to 22:00, the guard before d99b1eb52d, whose first-sample rule marked every row void):

| prompt | engine | read, ms | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| 5,113 tokens | stage 5 | 7,333 / 7,337 | 41.6 / 41.6 | 19,658 MB |
| 5,113 tokens | 2d29867f5a | 21,744 / 21,733 | 41.7 / 41.9 | 19,025 MB |
| 16,468 tokens | stage 5 | 33,788 / 33,803 | 33.1 / 33.0 | 19,649 MB |
| 16,468 tokens | 2d29867f5a | 79,234 / 79,230 | 33.3 / 33.3 | 19,026 MB |

Stage 6 against stage 5 (main c30cf1b8f8), 22:17 to 22:23, the guard of d99b1eb52d; two rows void (other
processes at 274% and 341% of a CPU), six without a mark:

| prompt | engine | read, ms | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| 5,113 tokens | stage 6 | 5,199 (void) / 5,200 | 41.5 (void) / 41.4 | 19,663 MB |
| 5,113 tokens | stage 5 | 7,336 / 7,335 | 41.5 / 41.4 | 19,649 MB |
| 16,468 tokens | stage 6 | 18,358 / 18,349 | 33.1 / 33.1 | 19,664 MB |
| 16,468 tokens | stage 5 | 33,786 / 33,814 (void) | 33.1 / 33.1 (void) | 19,650 MB |

The 300 tokens generated are the same in every row of a prompt, across all three engines.

## History

| date, commit | change | what moved |
|---|---|---|
| 2026-11-26, 03b30432d8 | the batched read's first two stages | the first rows: read 108 at 2,782 tokens, generation 41.8 (all void) |
| 2026-11-26, 70ee7c8b99 and 2d29867f5a | stages 3 and 4 (the attention's scores a thread a key, values in a shared walk, experts decoded once a batch, dense rows 16 weights a step) | read 246 at 2,782 tokens and generation 44.2 (window); read 208 at 16,468 |
| 2026-11-26, c30cf1b8f8 (task #1020 stage 5) | a batch's dense products, message gate and experts through matmul2d, exact precision; the read's batch 512 | read at 5,113 tokens 235 to 697 and at 16,468 tokens 208 to 487; generation unchanged |
| 2026-11-26, 2c24372091 (task #1020 stage 6) | a batch's attention through matmul2d, exact precision | read at 5,113 tokens 697 to 983 and at 16,468 tokens 487 to 897; generation unchanged |
| 2026-11-26, 6cb77b3b95 (task #1012 stage 7) | one position's attention through matmul2d, the relative term a kernel of its own, a long row's softmax by chunk | generation 43.9 to 46.5 at 2,782 tokens, 33.1 to 41.8 at 16,468, 24.8 to 39.5 at 32,908, 15.8 to 36.1 at 65,788, 8.9 to 30.2 at 131,548; the read 3% to 6% faster |
| 2026-11-27, 235310a92e and b448ccc122 (task #1030, Lang 1) | chains of the row kernels as fewer dispatches at the kernels' own widths (a layer step's three gates side by side, the norm inside the mix, the queries' grouping inside ikqkv), every sum in its old order, the default from b448ccc122 | generation 51.5 to 57.5 on the short prompt, 46.5 to 51.8 at 2,782 tokens, 41.8 to 45.8 at 16,468, 39.5 to 43.2 at 32,908, 36.1 to 39.2 at 65,788; the output's bits unchanged |
| 2026-11-27, 2619e5a124, 15ab688425, 533c01b849 | the read: an expert's users listed by a SIMD group an expert, the batch attention's values in tiles of 16 outputs, the read batch 1,024 positions (0.52 GB more footprint) | read 1,048 to 1,250 at 2,782 tokens, 952 to 1,117 at 16,468, 839 to 962 at 32,908, 700 to 782 at 65,788; the output's bits unchanged |
| 2026-11-27, e67743efab, 74f299a955, 8e6abcba8b (tasks #1030 and #1031, Lang 1) | one position's convolutions with their state as one dispatch; above 4,096 keys the softmax a thread a key, then the row's maximum and sum once a head | generation 57.5 to 59.4 on the short prompt, 45.8 to 50.2 at 16,468, 43.2 to 47.1 at 32,908, 39.2 to 42.4 at 65,788; the output's bits unchanged |
| 2026-11-27, f20b6f2a56 and 80ca0f04d3 (tasks #1033 and #1035, Lang 1) | the softmax a threadgroup a row where rows are long, the gates' product in tiles of 16; one position's router, gate values and norm with mix as wider kernels that add in the old order | generation 59.4 to 65.6 on the short prompt, 53.3 to 60.1 at 2,782 tokens, 50.2 to 55.7 at 16,468, 47.1 to 52.0 at 32,908, 42.4 to 46.2 at 65,788; the read 1 to 3%; the output's bits unchanged |
| 2026-11-27, 98c54171b7 | the half precision switches XO_INK_XH and XO_INK_KVH, off by default | nothing by default (the output unchanged in every byte); the owner's choice is a setting |

## What is next

The read, 2.7 to 2.9 times behind at every length: in float32 it runs near matmul2d's rate (the experts' and
the dense products are 58% of a 16,468-token read's kernel time, at 6 to 8e12 multiply-adds a second), so what
is left is the number format (half operands: a third of the read, a setting since 98c54171b7, the owner's) and
the read batch (2,048: the owner's for its memory). Generation: one position's order-keeping forms look used
up (the experts of one position resisted two tries: the same bits, slower); a token's cost that grows with
the context is the two attention products (3.0 of the 3.1 ms a token between the short prompt and 16,468),
Lang 1's task #1037. 131,548 tokens needs a row at the current main and five minutes without Spotlight's
indexer.
