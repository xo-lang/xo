# Inkling 2 Mini: the Xo engine against the better of MLX and llama.cpp (owner target, 2026-11-26)

The owner's target (xw decision #480): the Xo engine ahead of the better of MLX and llama.cpp on every Inkling row
measured on 2026-11-26, prompt read and generation, at each context length. This table is the one place the gap
is tracked: it is updated with each pushed engine change, and a row counts as ahead only on clean rows (a
reserved window, no void mark) of both sides.

Every competitor figure and every Xo figure marked "window", "void" or "first look" is copied from
[smallmodel-2026-11-26.md](smallmodel-2026-11-26.md), which holds the runs, their marks and their conditions; the
Xo figures of the last change are from the pairs below, until a reserved window measures them. The Xo engine runs its own build of the model (oQ4e); llama.cpp runs Q4_K_M and MLX a 4-bit build, so the
three do not share weights. Tokens a second throughout; "gap" is the newest Xo figure over the best competitor.

## State at main 931229c823, the 16:02 window of 2026-11-27: the read within 3% of mlx-lm's (decision 0773)

| row | Xo, 931229c823 | best competitor | gap | Xo at b745ddc9ce (13:36: the flag alone) |
|---|---|---|---|---|
| short prompt, generation | 65.6 | 46.2 llama.cpp; 42.1 MLX | 1.42 | 65.6 |
| 2,782 tokens, read | 3,254 | 3,359 / 3,364 MLX (21:30; 2,783 at 02:39) | 0.97 | 2,137 |
| 2,782 tokens, generation | 62.5 | 45.5 llama.cpp; 44.8 MLX | 1.37 | 61.7 |
| 16,468 tokens, read | 3,223 | 3,233 MLX | 1.00 | 1,911 |
| 16,468 tokens, generation | 58.2 | 43.6 llama.cpp; 43.6 MLX | 1.34 | 57.3 |
| 32,908 tokens, read | 2,842 | 2,909 MLX | 0.98 | 1,638 |
| 32,908 tokens, generation | 54.1 | 42.6 MLX; 42.1 llama.cpp | 1.27 | 53.4 |
| 65,788 tokens, read | 2,247 | 2,288 MLX (2,312 at 02:39, void) | 0.98 | 1,278 |
| 65,788 tokens, generation | 47.0 | 40.7 MLX (40.8 at 02:39, void); 38.7 llama.cpp | 1.15 | 46.4 |
| 131,548 tokens, read | 1,572 | 1,613 MLX (1,607 at 04:19) | 0.97 | 842 |
| 131,548 tokens, generation | 37.4 | 35.8 MLX (04:19; 35.5 before); 33.3 llama.cpp | 1.04 | 37.2 |

Every figure is a row without a void mark in a reserved window (the lower of the clean rows of a length); the
competitors' rows are as before. Ahead on every generation row, by 4 to 42%; on the read rows at 0.97 to 1.00
of mlx-lm, where the 13:36 window was at 0.52 to 0.64. The owner's order of the afternoon (xw #504: match
mlx-lm first, beat it later) is met within 3% on every read row.

What changed in this state (the owner's direction, xw #504 to #506: replicate mlx-lm's read by its methods):
bfloat operands in a batch's expert, dense and gate products and a read batch of 2,048 positions (2ff6bddaae);
a batch's attention as mlx-lm's one-pass kernel (Lang 1's port, 40b1b2706f; default from 0cea989599: the
15:25 window, 0.86 to 0.91 of mlx-lm); and the relative terms, the router's logits and the gate's hidden
numbers as matmul2d products (Lang 1, 931229c823). `XO_INK_MM=1 XO_INK_XMM=1` still gives exact float32 with
the chain of kernels. What the default costs in the answers is in
[inkling-precision-2026-11-27.md](inkling-precision-2026-11-27.md) (on a 20,256-token text perplexity 9.6866
to 9.6536, the same most likely token at 246 of 256 positions; first-look checks of 931229c823's build).

Why exact float32 could not close the read's gap:
[inkling-read-ceiling-2026-11-27.md](inkling-read-ceiling-2026-11-27.md) (matmul2d tops out at 10 to 12e12
multiply-adds a second in exact float32; mlx-lm's kernels run 17.6 to 23.3 with the reduced-precision flag and
16 bit operands).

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
