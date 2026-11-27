# Inkling 2 Mini on the Xo engine: what half precision would buy and what it changes (2026-11-27)

Question (the owner, xw decisions #488 and #489): the Xo engine computes this model in float32 throughout and is
3.2 to 3.4 times behind mlx-lm on the prompt read and 0.85 to 0.93 of it on long-context generation
([inkling-gap-2026-11-26.md](inkling-gap-2026-11-26.md)); mlx-lm computes in half precision. How much of the
gap is the precision, and what does half precision do to the answers?

Answer, from first looks (single runs, not timing rows; nothing here changes a default):

- Read: with a batch's products in half precision everywhere they are matmul2d products, 5,113 tokens read in
  3,169 ms against 4,880 (35% less) and 16,468 in 11,646 ms against 17,270 (33% less, 1,414 tokens a second).
  That is 2.2 times behind mlx-lm's first look at 16,468 (3,199) where float32 is 3.3.
- Generation at long context: the key and value caches as half give 2% at 16,468 tokens and 10% at 131,548
  (30.41 to 33.43 tokens a second; 34.00 with the tiles in half too). mlx-lm's rows are 40.7 at 65,788 (Xo
  38.61) and 35.5 at 131,548 (Xo 34.00): closer, not ahead.
- Answers: on a 20,000-token text that does not repeat, half precision costs 0.33% (read) to 0.53% (caches) of
  perplexity and changes the most likely next token at 10 or 11 of 256 positions; two float32 forms that only
  add in another order differ at none. A task set of 180 sampled replies does not tell the forms apart.

Extended the same day (xw #504 to #506): the default also has bfloat operands in the experts', dense and gate
products and a read batch of 2,048 positions, mlx-lm's own ("The default follows mlx-lm's operand type and read
step" below).

Decision (the owner, 2026-11-27, xw #501): the engine's default precision follows mlx-lm's method:
matmul2d's reduced-precision flag on float32 operands in a batch's dense and expert products (`XO_INK_MM=2`
and `XO_INK_XMM=2`, the defaults from this file's commit on; "The reduced-precision flag on the model" below
has its measurements, and "The default changed" the checks of the change). Exact float32, the engine as it
was, is `XO_INK_MM=1 XO_INK_XMM=1`. Half operands and half caches stay measurement switches, off. Up to that
decision the default was float32 (decisions 0287, #473), which is how every section before it was measured.

## The switches

Branch `xo-ai-h1`, commit an unpublished commit (not pushed; main 13f140932c plus the switches), examples/llm/metal:

- `XO_INK_XH`, a sum: 1 the floating point experts (layers 0 to 19), 2 the affine experts (20 to 23), 4 the
  dense projections, 8 the message gate's product, 16 the batch attention's scores. Each is the float32 matmul2d
  kernel with half operands (weights and inputs rounded to half) and float32 sums. It acts where a batch of 16
  positions or more is read; one position (generation) is float32 whatever it says.
- `XO_INK_KVH`: 1 holds the key and value caches as half (written rounded, every reader's sums float32); 2 also
  takes one position's attention tiles in half (no conversion at the copy). It acts on the read and on
  generation.

Not in half: the batch attention's values product (its left operand is the float32 softmax, in place), the
softmax, the norms, the router, and everything a single position computes outside attention.

## Read speed by part (first looks)

`XO_INK_XH` cumulative, 5,113 tokens (ink1001/doc-q1.ids), one run each, 100 tokens generated:

| half operands in | read, ms | generation, tokens a second |
|---|---|---|
| none (float32) | 4,880 | 44.8 |
| 1: floating point experts | 3,860 | 44.7 |
| 3: + affine experts | 3,724 | 44.8 |
| 7: + dense projections | 3,280 | 44.7 |
| 15: + message gate | 3,211 | 44.8 |
| 31: + attention scores | 3,169 | 44.7 |

16,468 tokens: 17,270 ms float32, 11,646 ms with 31.

## Generation at long context (first looks)

One run each, 100 tokens generated; tokens a second:

| context, tokens | float32 | `XO_INK_KVH=1` | `XO_INK_KVH=2` | best competitor (smallmodel-2026-11-26.md) |
|---|---|---|---|---|
| 16,468 | 41.84 | 42.76 | | 43.3 llama.cpp (first look) |
| 32,908 | 39.54 | 41.11 | | 42.6 mlx-lm (first look) |
| 65,788 | 36.14 | 38.39 | 38.61 | 40.7 mlx-lm |
| 131,548 | 30.41 | 33.43 | 34.00 | 35.5 mlx-lm |

The read at 131,548 tokens is 265.9 s float32 and 259.9 s with half caches. The switch does not shrink the
caches' allocation, so the footprint is the same (26,718 MB); a form meant to ship would halve the caches'
2 x 4 bytes a value.

Where a token's time goes at 65,788 tokens (per-kernel GPU time, 24 tokens, each kernel a batch of its own, ms a
token): float32 29.1 in all, attention 9.8 (8.1 with `XO_INK_KVH=2`), the message gate with the norm and the mix
7.1, the experts 6.0, the dense projections 2.5, the two convolutions 1.6, the router 1.2. Half tiles add little
because attention is a third of the token: the rest is the same in every form.

## What it does to the answers

### Teacher-forced distributions

A fixed text's first tokens are the prompt, read in batches; its last 256 tokens are then fed one at a time
whatever the engine picks, and every step's logits are kept. So the 256 positions are float32 steps over a
context that was read in half (`XO_INK_XH`) or held in half (`XO_INK_KVH`): the engine as it would ship with the
switch on, not half arithmetic at every position. The model's soft cap (30 tanh(x / 30)) is applied as its
sampler applies it, temperature 1. KL is KL(float32 || form) a position, in nats.

The floor is float32 against float32 with the experts by the kernels a expert (`XO_INK_XMM=0`): the same
arithmetic, sums in another order (task #1021). Reading 64 positions a batch instead of 512 is not a floor: it
gives float32's logits to the last bit.

A 20,256-token slice of this repository's prose and code (no window of 64 tokens repeats), 20,000 read:

| form | perplexity | mean KL | largest KL | same most likely token |
|---|---|---|---|---|
| float32 | 9.6866 | | | |
| float32, other sum order (floor) | 9.6867 | 2.2e-5 | 1.1e-3 | 256 of 256 |
| `XO_INK_XH=31` | 9.7189 | 2.05e-3 | 1.9e-2 | 245 of 256 |
| `XO_INK_KVH=2` | 9.7383 | 1.78e-3 | 1.8e-2 | 246 of 256 |

A 5,113-token chat prompt (a document and a question; the forced tokens are its end), 4,857 read:

| form | perplexity | mean KL | largest KL | same most likely token |
|---|---|---|---|---|
| float32 | 20.3131 | | | |
| float32, other sum order (floor) | 20.1851 | 3.9e-3 | 0.29 | 252 of 256 |
| `XO_INK_XH=1` | 20.1683 | 1.43e-2 | 1.70 | 245 of 256 |
| `XO_INK_XH=31` | 21.0586 | 1.34e-2 | 0.43 | 244 of 256 |
| `XO_INK_KVH=1` | 21.0140 | 1.86e-2 | 2.03 | 242 of 256 |
| `XO_INK_KVH=2` | 21.1731 | 2.34e-2 | 1.86 | 241 of 256 |

A 16,468-token prompt made of one document repeated (so the forced tokens are easy), 16,212 read:

| form | perplexity | mean KL | largest KL | same most likely token |
|---|---|---|---|---|
| float32 | 1.2507 | | | |
| float32, other sum order (floor) | 1.2501 | 5.3e-4 | 0.11 | 256 of 256 |
| `XO_INK_XH=1` | 1.2499 | 8.7e-4 | 0.07 | 256 of 256 |
| `XO_INK_XH=31` | 1.2683 | 1.38e-3 | 0.08 | 256 of 256 |
| `XO_INK_KVH=1` | 1.2507 | 1.83e-3 | 0.22 | 255 of 256 |
| `XO_INK_KVH=2` | 1.2517 | 1.75e-3 | 0.22 | 256 of 256 |

Read together: half precision moves the next-token distributions 3 to 90 times as far as a float32 change of
sum order does, most on the text that does not repeat, where the floor is smallest; perplexity moves by under
1% there and by up to 4% on the chat prompt, whose forced tokens are few and hard (perplexity 20), so that 4%
is the less certain figure. 256 positions a text is a small sample.

### Free-running greedy text

How many of 100 greedy tokens equal float32's from the first: `XO_INK_XH` 1 to 15: 54, and 31: 41, at 5,113
tokens; 31 at 16,468: 17. `XO_INK_KVH=1`: 17, 25, 30 and 75 at 16,468, 32,908, 65,788 and 131,548. One early
other token changes all that follow, so this says only that the text is not the same text.

### A task set

bench/xo-multistep's two harder tasks as task #1016 ran them (scores2, 8 steps, and words, 10 steps; 10 sampled
replies a step at temperature 1.0, each checked in a sandbox), one server a form on the same engine:

| form | scores2, of 80 | words, of 100 | the misses |
|---|---|---|---|
| float32 | 80 | 95 | words step 6: 5 of 10 |
| `XO_INK_XH=1` | 80 | 99 | words step 6: 9 of 10 |
| `XO_INK_XH=31` | 80 | 100 | |

Task #1016's own float32 run on an earlier engine had 8 of 10 at that step
([xo-multistep-2-2026-11-26.md](xo-multistep-2-2026-11-26.md)). The set saturates and its one open step swings
between 5 and 10 of 10 across float32 runs, so it shows no loss from half precision and cannot rank the forms.

## Remeasured on the engine of the end of the night (main 3d87b0281f; first looks, 04:42 to 05:10)

By then main read a prompt 1,024 positions a batch and generated with fewer dispatches a token (`XO_INK_FUSE`
911), all of it the same output bits as before, so the switches were measured again on a branch of that commit
(xo-ai-h1 at 60369291ff). One run each, 100 tokens generated, not timing rows:

| context, tokens | | float32 | `XO_INK_XH=31` | `XO_INK_KVH=2` |
|---|---|---|---|---|
| 27 (short) | read, ms | 170 | 140 | 175 |
| | generation, tokens a second | 60.9 | 60.8 | 60.8 |
| 16,468 | read, ms | 14,649 | 9,681 | 14,598 |
| | generation | 50.7 | 50.5 | 51.8 |
| 65,788 | read, ms | 84,005 | 62,407 | 83,493 |
| | generation | 42.8 | 42.6 | 46.0 |

Half operands take the read from 1,124 to 1,701 tokens a second at 16,468 tokens (mlx-lm 3,233: 1.9 times
behind where float32 is 2.9) and from 783 to 1,054 at 65,788 (mlx-lm 2,288); half caches take generation at
65,788 tokens from 42.8 to 46.0 (mlx-lm 40.8) and 2% at 16,468. The teacher-forced figures on the 20,256-token
text came out as before to every digit (float32 9.6866; `XO_INK_XH=31` 9.7189, mean KL 2.05e-3, 245 of 256;
`XO_INK_KVH=2` 9.7383, 1.78e-3, 246 of 256), as they should: main's changes kept the bits, so what half
precision does to the answers is what the tables above say. The greedy text leaves float32's after 17 (XH 31)
and 17 (KVH 2) of 100 tokens at 16,468, 19 and 30 at 65,788, and not at all on the short prompt.

Both switches at once (`XO_INK_XH=31 XO_INK_KVH=2`, one run each): 16,468 tokens read in 9,840 ms and
generated at 51.7 tokens a second; 65,788 read in 64,851 ms and generated at 46.0: the two gains add, the read
a little short of `XO_INK_XH` alone because under half caches the attention's scores do not take its half
operands. Teacher-forced on the 20,256-token text: perplexity 9.7383, mean KL 2.04e-3, 246 of 256: the cost of
the half caches alone, to four places of the perplexity.

Since 2026-11-27 the two switches are on main, off by default (the commit after f20b6f2a56), so these rows can
be made with main's own binary; with both unset the engine's output is main's in every byte.

(A first pass of these rows had the half caches' generation slower than float32's: the branch switched off
every fusion bit but two under `XO_INK_KVH` where only the fused key writer had to go. Fixed on the branch
with a unit test; the rows above are the second pass. The 02:39 window's `XO_INK_KVH` rows were made when that
mask lost only the one bit, and stand.)

## Two neighbouring questions: strict math in the kernels, and sums in another order (main 80ca0f04d3; first looks)

Both were sized the same morning for the owner; nothing here changed a default. Single guarded runs, 100
tokens generated, not timing rows.

Strict math. The Metal compiler builds every kernel of examples/llm with its fast math (reordering and
contraction of float operations allowed; decision 0287's strictness was made for Xo's own compiler), and
`XO_METAL_MATH=safe` compiles them strict with precise functions. Default against safe:

| | default (fast math) | `XO_METAL_MATH=safe` |
|---|---|---|
| short prompt, generation, tokens a second | 66.6 | 65.9 |
| 16,468 tokens, read, ms | 14,497 | 14,552 |
| 16,468 tokens, generation | 56.1 | 55.1 |
| the 20,256-token text, perplexity | 9.6866 | 9.7076 |

Strict costs 1 to 2% of generation and under 1% of the read. The 100 generated tokens are the same at both
prompts; the last prompt position's stream differs by 3.5e-7 of its norm on the short prompt and 1.2e-2 after
a 16,468-token read. Teacher-forced on the 20,256-token text safe is mean KL 4.0e-4 nats from the default
(largest 8.5e-3) with the same most likely token at 252 of 256 positions: between the float32 floor of a
changed sum order (2.2e-5, 256 of 256) and half precision (2.0e-3, 245 of 256). Neither build is the
reference, and 256 positions do not tell 9.6866 from 9.7076.

Sums in another order, on top of main's default (`XO_INK_FUSE` 98191: every fusion in it keeps the order of
its sums, and the engine's bits). Generation, tokens a second, at the short prompt / 2,782 / 16,468 tokens:

| setting | short | 2,782 | 16,468 |
|---|---|---|---|
| default | 66.5 | 60.2 | 55.8 |
| the gate's sums over 4 threads (+16) | 66.7 | 60.0 | 56.3 |
| the gate's sums over 8 threads (+32) | 67.3 | 60.4 | 56.4 |
| the default without its order-keeping router (89999) | 65.4 | 59.0 | 55.2 |
| the router's sums in four chains a lane (`XO_INK_RT4=1`, a branch) | 68.8 | 61.7 | 57.4 |

The 100 generated tokens equal the default's in every row; the streams differ in last bits on the short
prompt and by 1.4e-3 to 1.4e-2 of the norm after a 16,468-token read. The gate's reordering is now about 1%
(the order-keeping form of its sums took the rest); the router's four chains are 2.5 to 3.3% over the default,
which already has an order-keeping router.

## The reduced-precision flag on the model (main 887e63e9b9 with `XO_INK_XMM=2`; first looks, 12:52 to 13:00)

The other setting mlx-lm's and llama.cpp's kernels use ([inkling-read-ceiling-2026-11-27.md](inkling-read-ceiling-2026-11-27.md)):
matmul2d's reduced-precision flag with float32 operands, in the dense products (`XO_INK_MM=2`) and in the
experts' products (`XO_INK_XMM=2`, new with this file's commit; both off by default). One guarded run each,
not rows of a reserved window; the engine is main 887e63e9b9 (the experts in tiles of 64 slots, the batch's
attention on the caches), so float32 itself reads faster here than in the sections above.

| form | read, ms: short | 16,468 tokens | 65,788 tokens | generation at 16,468 | at 65,788 |
|---|---|---|---|---|---|
| float32 (the default) | 165 | 12,960 | 71,958 | 57.6 | 46.5 |
| the flag: `XO_INK_MM=2 XO_INK_XMM=2` | 161 | 9,283 | 57,235 | 57.4 | 46.5 |
| half operands: `XO_INK_XH=31` | 144 | 9,427 | 57,764 | 57.3 | 46.5 |
| the flag and half operands | 161 | 9,856 | 59,486 | 57.4 | 46.6 |

The text that does not repeat (20,256 tokens, 256 forced; as "What it does to the answers" above):

| form | read of its 20,000 tokens, ms | perplexity | mean KL | largest KL | same most likely token |
|---|---|---|---|---|---|
| float32 (the default) | 16,157 | 9.6866 |  |  |  |
| the flag: `XO_INK_MM=2 XO_INK_XMM=2` | 12,585 | 9.7391 | 3.07e-03 | 4.3e-02 | 241 of 256 |
| half operands: `XO_INK_XH=31` | 11,852 | 9.7189 | 2.05e-03 | 1.9e-02 | 245 of 256 |
| the flag and half operands | 12,351 | 9.7216 | 3.05e-03 | 2.6e-02 | 245 of 256 |

- The flag takes 28% off the read at 16,468 tokens (12,960 to 9,283 ms: 1,774 tokens a second, where mlx-lm
  reads at 3,233) and half operands 27%; generation does not change with either.
- Both move the answers by the same order: the flag a little more than half operands on this text. The two
  together are no faster than either and no closer to float32.
- The half operands' experts still run in tiles of 16 slots (ikxqfh; the tiles of 64 came later and only for
  float32), so `XO_INK_XH` has a step left that the flag's rows already have.
- Neither is a default: float32 exact stays (decision 0287, xw #488); the choice is the owner's.

## The default changed (xw #501, decision 0773; the checks of this file's commit, 13:26 to 13:33)

On the build of this commit (main 4b1a2e1488's kernels with the flag as the default), guarded first looks:

| check | result |
|---|---|
| the exact opt-in (`XO_INK_MM=1 XO_INK_XMM=1`) against main before the change, 24 tokens and their logits after 5,113 and after 16,468 tokens | equal in every byte, both |
| read of 5,113 tokens, exact and default | 3,578 ms and 2,376 ms |
| read of 16,468 tokens, exact and default | 12,480 ms and 8,587 ms (1,918 tokens a second) |
| tokens generated after the read, default against exact | 24 of 24 the same after 5,113 tokens; the first 10 of 24 after 16,468 |
| the 20,256-token text, default against exact | perplexity 9.6866 to 9.7391; mean KL 3.07e-03, largest 4.3e-02; same most likely token at 241 of 256 |
| read of that text's 20,000 tokens, exact and default | 15,498 ms and 10,785 ms |
| the batched read against a token at a time (bench/qwen-lowbit/ink_batch_check.sh: batches of 1,024, 512, 64, 16 and `XO_INK_BX=512`, 5,113 tokens) | the same tokens in the exact opt-in and in the default |

The default reads faster here than "the flag" did in the section above (9,283 ms at 16,468 tokens) because the
dense products now run the flag in tiles of 64 positions (ikmmx64), where `XO_INK_MM=2` had tiles of 32.
metal's suite (104) and chat's (40) pass; the kernels' unit tests compile the exact source.

## The default follows mlx-lm's operand type and read step (xw #504 to #506, decision 0773's extension; 15:00 to 15:08)

The owner's direction of the same afternoon: replicate mlx-lm's read by its own methods. mlx-lm runs every
product with 16 bit operands (a bfloat16 stream and bfloat weight tiles) and reads a prompt 2,048 positions a
step (~/xo-lead/notes/xo-ai/mlx-kernel-map.md has the source lines). From this file's commit on, in the default
precision a batch's expert, dense and gate products take bfloat operands (`XO_INK_XH=15`; `XO_INK_XH16=half`
for IEEE half, `XO_INK_XH=0` for float32 operands with the flag) and the read's batch is 2,048 positions
(`XO_INK_BX=1024` for the batch of before). The checks of the change, guarded first looks, against main
40b1b2706f before it:

| check | result |
|---|---|
| the exact opt-in (`XO_INK_MM=1 XO_INK_XMM=1`) against main's exact opt-in, 24 tokens and their logits after 5,113 and after 16,468 tokens | equal in every byte, both |
| read of 5,113 tokens: exact before, exact now, the default before, the default now | 3,574, 3,334, 2,384 and 1,845 ms |
| read of 16,468 tokens, the same four | 12,466, 11,506, 8,604 and 6,709 ms (2,455 tokens a second; mlx-lm 3,233) |
| peak footprint at 16,468 tokens, the default before and now | 18,087 and 18,918 MB (0.8 GB more; at 5,113 tokens 17,335 and 18,166) |
| tokens generated after the read, default against exact | 24 of 24 the same after 5,113 tokens; the first 17 of 24 after 16,468 |
| the 20,256-token text, default against exact | perplexity 9.6866 to 9.7123; mean KL 3.29e-03, largest 2.8e-02; same most likely token at 241 of 256 |
| read of that text's 20,000 tokens, exact and default | 14,181 and 8,419 ms |
| the batched read against a token at a time (ink_batch_check.sh: batches of 2,048, 1,024, 512, 64, 16 and `XO_INK_BX=512`, 5,113 tokens) | the same tokens, in the exact opt-in and in the default |

The exact opt-in also reads faster than before, the batch of 2,048 being its batch too. In the answers the new
default is in the class of the flag alone (KL 3.07e-3, 241 of 256): bfloat keeps 7 bits of fraction where
float32 with the flag was rounded inside the product. metal's suite (111) and chat's (40) pass.

## The default's attention is mlx-lm's one-pass kernel (xw #506, on the lead's word; 15:12 to 15:20)

The third piece of mlx-lm's read: a batch's attention in one pass (`ikattfa`, Lang 1's port of mlx-lm's
`relative_attention` as that kernel's own text with our inputs, 40b1b2706f: half operands inside, float32
sums, an online softmax, no score buffer; `XO_INK_FUSE` bit 34359738368). From this file's commit on the bit
is in the default (`XO_INK_FUSE` 37129256847) in the default precision; the exact opt-in keeps the chain of
kernels (2769518479), since the one-pass kernel is not a float32 computation. The caches stay float32
(`XO_INK_KVH` unset). The checks, guarded first looks, against main 2ff6bddaae before it:

| check | result |
|---|---|
| the exact opt-in against main's exact opt-in, 24 tokens and their logits after 5,113 and after 16,468 tokens | equal in every byte, both |
| read of 5,113 tokens: exact, the default before, the default now | 3,339, 1,855 and 1,712 ms |
| read of 16,468 tokens, the same three | 11,482, 6,710 and 5,896 ms (2,793 tokens a second; mlx-lm 3,233) |
| peak footprint at 16,468 tokens, the default before and now | 18,899 and 19,139 MB (at 5,113 tokens 18,152 and 18,389) |
| tokens generated after the read, default against exact | 24 of 24 the same after 5,113 tokens; the first 17 of 24 after 16,468 |
| the 20,256-token text, default against exact | perplexity 9.6866 to 9.6076; mean KL 2.77e-03, largest 2.8e-02; same most likely token at 245 of 256 |
| read of that text's 20,000 tokens, exact and default | 14,160 and 7,284 ms |
| the batched read against a token at a time (ink_batch_check.sh, 5,113 tokens) | the same tokens, in the exact opt-in and in the default |

The kernel's GPU time on the model at 16,468 tokens is 1.41 s (`XO_INK_KPROF=2`, m12.out; mlx-lm's own
attention there 1.47 s, mmb/mlxparts.py), and the 65,788-token read was 39,995 ms profiled where 51,445.
metal's suite (112) and chat's (40) pass; the kernel's own tests and planted bugs are Lang 1's (40b1b2706f).

## Three small kernels as matmul2d products in the default (Lang 1, 931229c823; the checks 15:51 to 15:59)

The attention's relative terms (`ikattrbm`), the router's logits (`ikmmx` and `iksig`) and the gate's hidden
numbers (`ikmmn` and `ikctlom`) each as one matmul2d product, mlx-lm's way; `XO_INK_FUSE` 449446117327 in the
default precision, the exact opt-in unchanged. The changed-default checks on the build of that tree before
its rebase (ink1045w), guarded first looks, against main 0cea989599:

| check | result |
|---|---|
| the exact opt-in against main's exact opt-in, 24 tokens and their logits after 5,113 and after 16,468 tokens | equal in every byte, both |
| read of 5,113 tokens: exact, the default before, the default now | 3,346, 1,709 and 1,460 ms |
| read of 16,468 tokens, the same three | 11,509, 5,893 and 5,083 ms |
| peak footprint at 16,468 tokens, the default before and now | 19,121 and 19,139 MB |
| tokens generated after the read, default against exact | 24 of 24 the same after 5,113 tokens and after 16,468 |
| the 20,256-token text, default against exact | perplexity 9.6866 to 9.6536; mean KL 3.23e-03, largest 2.4e-02; same most likely token at 246 of 256 |
| read of that text's 20,000 tokens, exact and default | 14,175 and 6,298 ms |
| the batched read against a token at a time (ink_batch_check.sh, 5,113 tokens) | the same tokens, in the exact opt-in and in the default |

By kernel at 16,468 tokens (`XO_INK_KPROF=2`, m13.out and m14.out): the relative terms 346 to 46 ms, the
router 290 to 39 ms, the gate's sums 376 to 102 ms.

## Not shown

- Clean timing rows: every figure is a single guarded run outside a reserved window.
- mlx-lm's own answers against float32 (its build of the model is another quantization, so its distributions
  differ from the Xo engine's for that reason first).
- Half precision at a single position (generation's experts, gate and projections), and a cache form that
  shrinks memory.
- The answers under `XO_INK_KVH` on a task set.

## Source

The fourth default's checks: `~/xo-ai/ink1001/pd4.out` (`pd4.sh ink1045wmg d3bmg`).

The third default's checks: `~/xo-ai/ink1001/pd3.out` (`pd3.sh d3amg d2bmg`); the kernel's rows `m12.out`.

The second default's checks: `~/xo-ai/ink1001/pd2.out` (`pd2.sh d2bmg ink1045qmg`).

The default's checks: `~/xo-ai/ink1001/pd.out` (`pd.sh pd1mg ink1043jmg`).

The flag's section: `~/xo-ai/ink1001/rd1.out` (`rd1.sh xr1mg`: tinkenv.sh through bench/qwen-lowbit/guard.sh;
tfcmp.py on `tf488/rd1-xo20k-*.logits`), the binary built at this file's commit.

Mac Studio (M5 Ultra), every run one model process through bench/qwen-lowbit/guard.sh. Outside the repository
under ~/xo-ai: ink1001/h1runs.out (read by part), ink1001/k489.out and k489b.out (long context), ink1001/kp64.out
(the profile), tf488/tf488.out, tf488b.out, tf488c.out, tf488d.out (teacher-forced; tfcmp.py computes the
tables), q488/*.jsonl (the task set, one line a reply). Weights: oMLX's oQ4e build.
