# Inkling 2 Mini: the Xo engine against the better of MLX and llama.cpp (owner target, 2026-11-26)

The owner's target (xw decision #480): the Xo engine ahead of the better of MLX and llama.cpp on every Inkling row
measured on 2026-11-26, prompt read and generation, at each context length. This table is the one place the gap
is tracked: it is updated with each pushed engine change, and a row counts as ahead only on clean rows (a
reserved window, no void mark) of both sides.

Every competitor figure and every Xo figure marked "window", "void" or "first look" is copied from
[smallmodel-2026-11-26.md](smallmodel-2026-11-26.md), which holds the runs, their marks and their conditions; the
Xo figures of the last change are from the pairs below, until a reserved window measures them. The Xo engine runs its own build of the model (oQ4e); llama.cpp runs Q4_K_M and MLX a 4-bit build, so the
three do not share weights. Tokens a second throughout; "gap" is the newest Xo figure over the best competitor.

## State at main 2c24372091 (task #1020's stages 5 and 6), the 22:28 window's rows

| row | Xo, 2c24372091 | best competitor | gap | Xo with task #1012's stage 7 (first looks) |
|---|---|---|---|---|
| short prompt, generation | 51.4 | 46.3 llama.cpp; 42.95 MLX | 1.11 | 52.1 |
| 2,782 tokens, read | 989 to 992 | 3,359 / 3,364 MLX | 0.29 | |
| 2,782 tokens, generation | 43.9 | 45.0 llama.cpp; 44.5 / 43.9 MLX | 0.98 | 45.4 at 5,113 tokens |
| 16,468 tokens, read | 898 | 3,199 MLX (first look) | 0.28 | 953 |
| 16,468 tokens, generation | 33.1 | 43.3 llama.cpp (first look) | 0.76 | 41.8 |
| 32,908 tokens, read | 796 | 2,859 MLX (first look) | 0.28 | |
| 32,908 tokens, generation | 24.8 | 42.6 MLX (first look) | 0.58 | |
| 65,788 tokens, read | 667 | 2,288 MLX | 0.29 | 701 |
| 65,788 tokens, generation | 15.8 | 40.7 MLX | 0.39 | 36.1 |
| 131,548 tokens, read | 480 (void, two rows) | 1,613 MLX | 0.30 | |
| 131,548 tokens, generation | 8.9 (void, two rows) | 35.5 MLX | 0.25 | |

Every Xo and competitor figure of the first three columns is a row without a void mark in a reserved window
unless said (the Xo engine has none yet at 131,548 tokens; the competitors' 16,468 and 32,908 rows are the
first looks of 19:49). Ahead on one row of eleven (the short prompt's generation), level within 2% on one
(generation at 2,782 tokens), behind on nine. The read is 3.4 to 3.6 times behind at every length (14 to 17 in
the morning's engine). Generation falls with the context, to a quarter of mlx-lm's at 131,548 tokens: task
#1012's stage 7 (the last column: one run each through the guard, not window rows, 100 tokens generated)
brings it to 0.97 of llama.cpp's at 16,468 tokens and 0.89 of mlx-lm's at 65,788.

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
| 2026-11-26, task #1012 stage 7 | one position's attention through matmul2d, the relative term a kernel of its own, a long row's softmax by chunk | generation after 16,468 tokens 33.1 to 41.8 and after 65,788 tokens 15.8 to 36.1; the read 5% faster (first looks) |

## What is next

Window rows for stage 7 at every length (131,548 tokens among them, the Xo engine's first clean row there).
Then the read: the experts are 2.35 s of a 5,113-token read's 4.85 s. Then generation's fixed cost a token
(the experts a position 6 ms of 19, the message gate and the mix 4.4): at 65,788 tokens the values and
scores of a token's attention are now 6.3 ms of its 27.7. Under one read of the float32 caches a token lies only a smaller cache (float16 keys
and values), which is a choice of precision and the owner's.
