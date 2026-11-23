# Gemma 4 batched generation: Xo against mlx-lm (2026-11-23)

Last verified: 2026-11-23

Back to back on one Mac (Apple M5 Ultra), run s267 (log
`xo-ai-s267-cmd.log`), two rounds per model. mlx-lm 0.32.2 (mlx 0.32.4)
`batch_generate`, two passes per round; Xo `metalgen gbatch` from
examples/llm/metal with `XO_GEMMA_BFLY=1 XO_GEMMA_QRO=80769032` (the
batch kernels with the 64-row cap, the default from this change). Same
model weights (gemma-4 E2B and E4B, 4 bit), same story prompt, 100
tokens per conversation, greedy. Figures are generation tokens a second
over all conversations; the ratio is Xo's median over mlx-lm's.

| Model | Conversations | mlx-lm tok/s | Xo tok/s | Xo / mlx-lm |
|---|---|---|---|---|
| E2B | 8 | 1182, 1185, 1184, 1200 | 1200, 1207 | 1.02 |
| E2B | 16 | 1737, 1738, 1758, 1753 | 2128, 2140 | 1.22 |
| E2B | 32 | 2849, 2874, 2916, 2868 | 3188, 3181 | 1.11 |
| E2B | 48 | not run | 3446, 3445 | |
| E2B | 64 | 2944, 2944, 2906, 2844 | 3930, 3930 | 1.34 |
| E4B | 8 | 746, 747, 748, 748 | 751, 750 | 1.00 |
| E4B | 16 | 1119, 1118, 1126, 1125 | 1337, 1336 | 1.19 |
| E4B | 32 | 1857, 1853, 1858, 1855 | 2005, 2006 | 1.08 |
| E4B | 48 | not run | 2075, 2075 | |
| E4B | 64 | 1884, 1873, 1872, 1871 | 2422, 2431 | 1.30 |

Every Xo run made the same token ids for every conversation (E2B hash
35e30b9f, E4B 8ef462fa, all batch sizes and rounds).

The 64-row cap (QRO bit 67108864) against the previous default
13660168 in the same run: equal from 8 to 32 conversations, and at 48
and 64 the previous default fell to 1510 and 1720 tok/s (E2B) and 789
and 1002 (E4B), which the cap fixes.

Not compared: the 26B model in batch (mlx-lm's 26B runs are in the
single conversation results), and replies' text against mlx-lm's (the
kernels differ in summation order, so near ties can pick different
tokens).
