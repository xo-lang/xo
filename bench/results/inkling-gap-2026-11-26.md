# Inkling 2 Mini: the Xo engine against the better of MLX and llama.cpp (owner target, 2026-11-26)

The owner's target (xw decision #480): the Xo engine ahead of the better of MLX and llama.cpp on every Inkling row
measured on 2026-11-26, prompt read and generation, at each context length. This table is the one place the gap
is tracked: it is updated with each pushed engine change, and a row counts as ahead only on clean rows (a
reserved window, no void mark) of both sides.

Every competitor figure and every Xo figure marked "window", "void" or "first look" is copied from
[smallmodel-2026-11-26.md](smallmodel-2026-11-26.md), which holds the runs, their marks and their conditions; the
Xo figures of the last change are from examples/llm/README.md (stage 5), first looks until a window measures
them. The Xo engine runs its own build of the model (oQ4e); llama.cpp runs Q4_K_M and MLX a 4-bit build, so the
three do not share weights. Tokens a second throughout; "gap" is the newest Xo figure over the best competitor.

## State after task #1020's stage 5 (the batch's products through matmul2d, exact precision)

| row | Xo, main 2d29867f5a | Xo, stage 5 | best competitor | gap |
|---|---|---|---|---|
| short prompt, generation | 51.7 (window) | not measured again | 46.3 llama.cpp (void); 42.95 MLX (window) | 1.12 |
| 2,782 tokens, read | 246 (window, three rounds) | not measured at this length (697 at 5,113, first look) | 3,359 / 3,364 MLX (window) | 0.07 |
| 2,782 tokens, generation | 44.3 / 44.2 / 44.2 (window) | not measured again | 45.0 llama.cpp (window); 44.5 / 43.9 MLX (window) | 0.98 |
| 16,468 tokens, read | 208 (void) | 487 (first look, void) | 3,199 MLX | 0.15 |
| 16,468 tokens, generation | 33.3 (void) | 33.1 (first look, void) | 43.3 llama.cpp | 0.76 |
| 32,908 tokens, read | 171 (void) | not measured | 2,859 MLX | 0.06 |
| 32,908 tokens, generation | 24.8 (void) | not measured | 42.6 MLX | 0.58 |
| 65,788 tokens, read | not measured | not measured | 2,299 MLX (void) | |
| 65,788 tokens, generation | not measured | not measured | 40.9 MLX (void); 38.7 llama.cpp | |
| 131,548 tokens, read | not measured | not measured | 1,608 MLX (void) | |
| 131,548 tokens, generation | not measured | not measured | 35.7 MLX (void); 33.5 llama.cpp | |

Ahead on one row of eleven (the short prompt's generation), level within 2% on one (generation at 2,782
tokens), behind on five, and four not yet measured for Xo. The read is the large gap: 6.6 times at 16,468 tokens
after stage 5, where it was 15 times; 14 times at 2,782 tokens on main and 17 at 32,908, neither measured again
yet.

## History

| date, commit | change | what moved |
|---|---|---|
| 2026-11-26, 03b30432d8 | the batched read's first two stages | the first rows: read 108 at 2,782 tokens, generation 41.8 (all void) |
| 2026-11-26, 70ee7c8b99 and 2d29867f5a | stages 3 and 4 (the attention's scores a thread a key, values in a shared walk, experts decoded once a batch, dense rows 16 weights a step) | read 246 at 2,782 tokens and generation 44.2 (window); read 208 at 16,468 |
| 2026-11-26, task #1020 stage 5 | a batch's dense products, message gate and experts through matmul2d, exact precision; the read's batch 512 | read at 5,113 tokens 235 to 697 and at 16,468 tokens 208 to 487 (an alternating pair, first looks); generation unchanged |

## What is next, by what the read's profile shows

At 5,113 tokens and a batch of 512 the read's 7.3 s is the experts 2.3 s, the attention's values 1.6 s and
scores 1.5 s, the dense products 0.7 s; at 16,468 tokens attention is the larger part (the four layers that
attend over everything grow with the square of the length). Next: attention of a batch through matmul2d
(scores and values in tiles, keys copied a tile at a time from the cache), then the experts' tiles again, then
generation at long context (task #1012: the values in key chunks), then the rows at 65,788 and 131,548 tokens.
