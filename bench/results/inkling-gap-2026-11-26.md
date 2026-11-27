# Inkling 2 Mini: the Xo engine against the better of MLX and llama.cpp (owner target, 2026-11-26)

The owner's target (xw decision #480): the Xo engine ahead of the better of MLX and llama.cpp on every Inkling row
measured on 2026-11-26, prompt read and generation, at each context length. This table is the one place the gap
is tracked: it is updated with each pushed engine change, and a row counts as ahead only on clean rows (a
reserved window, no void mark) of both sides.

Every competitor figure and every Xo figure marked "window", "void" or "first look" is copied from
[smallmodel-2026-11-26.md](smallmodel-2026-11-26.md), which holds the runs, their marks and their conditions; the
Xo figures of the last change are from the pairs below, until a reserved window measures them. The Xo engine runs its own build of the model (oQ4e); llama.cpp runs Q4_K_M and MLX a 4-bit build, so the
three do not share weights. Tokens a second throughout; "gap" is the newest Xo figure over the best competitor.

## State at main b448ccc122 (task #1030's fused kernels as the default), the 02:39 window of 2026-11-27

| row | Xo, b448ccc122 | best competitor | gap | Xo before (6cb77b3b95) |
|---|---|---|---|---|
| short prompt, generation | 57.5 | 46.2 llama.cpp; 42.1 MLX | 1.24 | 51.5 |
| 2,782 tokens, read | 1,047 to 1,049 | 3,359 / 3,364 MLX (21:30; 2,783 in this window) | 0.31 | 1,049 to 1,053 |
| 2,782 tokens, generation | 51.8 | 45.5 llama.cpp; 44.8 MLX | 1.14 | 46.5 |
| 16,468 tokens, read | 952 | 3,233 MLX | 0.29 | 955 |
| 16,468 tokens, generation | 45.8 | 43.6 llama.cpp; 43.6 MLX | 1.05 | 41.8 |
| 32,908 tokens, read | 839 | 2,909 MLX | 0.29 | 839 |
| 32,908 tokens, generation | 43.2 | 42.6 MLX; 42.1 llama.cpp | 1.01 | 39.5 |
| 65,788 tokens, read | 700 | 2,288 MLX (2,312 in this window, void) | 0.31 | 701 |
| 65,788 tokens, generation | 39.2 | 40.7 MLX (40.8 in this window, void); 38.7 llama.cpp | 0.96 | 36.1 |
| 131,548 tokens, read | not measured at this commit (495, void, four rows at 6cb77b3b95 and 2994d522d2) | 1,613 MLX | 0.31 | 495 (void) |
| 131,548 tokens, generation | not measured at this commit (30.2, void, four rows) | 35.5 MLX | 0.85 | 30.2 (void) |

Every Xo and competitor figure is a row without a void mark in a reserved window unless said; the competitors'
rows are the 02:39 window's own (the same shapes, the same half hour) where no earlier clean row was better.
The Xo engine has no row at 131,548 tokens at this commit and none without a mark at any: six rows there were
void, all for other processes' CPU. Ahead on five rows of eleven (generation on the short prompt and at 2,782,
16,468 and 32,908 tokens, where it was two), 4% behind on one (generation at 65,788), behind on five (every
read, 3.2 to 3.5 times, and generation at 131,548 as last measured).

What the measurement switches would add, were the owner to allow half precision
([inkling-precision-2026-11-27.md](inkling-precision-2026-11-27.md); rows of the same window on a branch):
generation at 65,788 tokens 42.0 (gap 1.03) with half caches, and the read at 16,468 tokens 1,415 (gap 0.44)
with half operands.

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

## What is next

The read, 3.2 to 3.5 times behind at every length: float32 experts run at the GPU's rate, so what is left is
precision (half operands: 33 to 35% of the read, measured, the owner's choice) and smaller float32 items.
Generation at 65,788 and 131,548 tokens: the convolution with its state as one dispatch (bit-equal, measured
46.0 to 46.8 at 16,468, Lang 1's next push), then the items that add in another order (the gate's sums over 8
threads, the router's four chains: 3 to 7% each, the owner's choice with the precision file's measures), and
half caches. A row without a mark at 131,548 tokens needs five minutes without Spotlight's indexer.
