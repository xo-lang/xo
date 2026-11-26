# Does a better rule for the expert put out read fewer experts? (task #999, 2026-11-26)

Question (after `glm5-misses-2026-11-26.md`): a pool of 6,494 experts under least recently used reads 26.5 to
40.1 experts a token, and a rule that knew the future reads 10.7 to 14.7. Does a rule from the cache literature
come nearer that floor?

Answer: a little. In the first 150 tokens of a conversation no rule matters: the floor there is the first uses of
experts that are not in the pool, which no rule avoids. Past the warm-up (logs of 300 tokens, below) the floor
is real and 2.7 times under recency, but the best rule that knows only an expert's own past, segmented LRU,
reads 7% fewer experts than recency and 4% fewer than the engine's rule, and a rule fitted to the conversations
themselves gets no further. The rest of the gap needs what the coming tokens will pick, or more pool: 1,000
more slots are worth four times what the best rule is.

Data: the two pick logs of `glm5-misses-2026-11-26.md` (`XO_G5_PICKLOG`; GLM-5.3-Flash, Maya-XS whole, 288
routed experts a layer, 336 picks a token, 150 generated tokens each), the pool pre-filled with the static
profile's 6,494 most picked experts. Every number is the replay's, over the second 75 tokens, experts read a
token. One size class (this build's pool has one slot size). Two logs of 150 tokens are a small sample, and at
40 reads a token the pool turns over in about 160 tokens, so they show the warm-up more than a steady state:
longer logs are being made.

## The first 150 tokens: the rules

`bench/qwen-lowbit/evict_rules.py 288 6494 PROFILE LOG...`; an expert picked by the current token is never put
out, as in the engine.

| rule | prompt 1 | prompt 2 |
|---|---|---|
| least recently used | 40.1 | 26.7 |
| ARC | 39.9 | 27.4 |
| segmented LRU (80% protected) with a ghost list | 39.9 | 26.7 |
| hyperbolic (uses over tokens since it came in) | 39.8 | 27.9 |
| segmented LRU (80% protected) | 41.2 | 28.0 |
| LRU-2 (the second last use) | 42.1 | 27.0 |
| LIRS (5% of the pool for new experts) | 45.1 | 31.4 |
| 2Q (a quarter of the pool for new experts) | 47.2 | 35.6 |
| the profile as a prior, mixed with recency | 48.7 | 39.9 |
| the profile as a prior (among experts unused for 8 tokens) | 70.0 | 53.3 |
| furthest next use (knows the future) | 14.7 | 10.7 |

(Prompt 2's least recently used is 26.7 here and 26.5 in `evict_sim.py`: the two scripts order the pre-filled
experts of equal standing differently.)

The rules that set part of the pool aside for newly read experts (2Q, LIRS) put them out too soon: an expert
just read is used again within tokens. The rules that add frequency or a ghost list to recency (ARC, segmented
LRU with ghosts, hyperbolic) equal it.

## The first 150 tokens: what the reads are

`bench/qwen-lowbit/evict_parts.py 288 6494 PROFILE LOG...`, least recently used:

| experts read a token, second half | prompt 1 | prompt 2 |
|---|---|---|
| all | 40.1 | 26.7 |
| first use of an expert that is not in the start pool | 14.7 | 10.7 |
| an expert the rule had put out | 25.4 | 16.0 |
| of those: pre-filled, put out before its first use | 11.8 | 11.3 |
| of those: used, put out, used again | 13.6 | 4.7 |

The first row of parts is exactly the clairvoyant rule's count: with the future known, nothing put out is
needed again inside the log, and what is left are the compulsory first uses. So the floor is not a target for a
rule; it is the cost of the start pool.

The logs use 8,615 and 7,660 distinct experts in 150 tokens (of 12,960 places); 5,173 and 4,871 of them are in
the pre-fill, and 1,321 and 1,623 pre-filled experts are never used. Least recently used puts out 6,547 and
5,033 experts in a log: 3,404 and 3,510 that the log had not used yet, 3,143 and 1,523 that it had.

## Protecting the pre-fill by its profile rank: worse

About half of the avoidable reads are pre-filled experts put out before their first use, since a never used
expert is the oldest. `bench/qwen-lowbit/evict_cap.py 288 6494 60,200,600 PROFILE LOG...` caps an expert's age at
A times its rank in the profile (0 the most picked, 1 the 6,494th), so that a well ranked expert is not put out
before one the conversation used long ago:

| A | prompt 1 | prompt 2 |
|---|---|---|
| 60 | 47.7 | 40.3 |
| 200 | 42.8 | 34.2 |
| 600 | 41.6 | 30.3 |
| no cap (least recently used) | 40.1 | 26.7 |

Worse at every A: what the conversation has used is a better guide than the profile, as the router's scores were
in `glm5-misses-2026-11-26.md`.

## At 300 tokens: the steady state

Six more logs (`chat300-p1` to `p6`: six programming questions, 300 generated tokens each, the same build and
pool, engine at e10073da0d), now with the prompt's own positions, which are replayed first as the engine reads
the prompt before it generates. The pool turns over in about 160 tokens, so the second half of these runs is
past the warm-up. Everything below is over the second 150 tokens, experts read a token.

What the reads are, by quarter of the generation (`evict_parts.py`, least recently used; prompt 1, the others
have the same shape):

| | Q1 | Q2 | Q3 | Q4 |
|---|---|---|---|---|
| all | 45.9 | 48.7 | 50.8 | 47.1 |
| not in the pool when generation starts | 20.8 | 13.6 | 5.1 | 3.2 |
| an expert the rule had put out | 25.1 | 35.1 | 45.6 | 43.8 |
| of those: pre-filled, put out before its first use | 21.4 | 8.3 | 3.7 | 2.3 |

The picture of the 150 token logs is the first half of this one. Past it almost every read is a reload: a
conversation uses 9,118 to 10,397 distinct experts in 300 tokens and the pool holds 6,494. Here the floor is a
real one, and far below recency.

The replay follows the engine: its own counts over the same tokens are 47.8, 35.5, 43.2, 28.7, 34.5 and 46.7
(mean 39.4), the replay's least recently used 48.9, 35.9, 45.2, 30.3, 35.5 and 49.2 (mean 40.8); the engine's
rule (a decayed count, then recency, over 24 sampled candidates) is a little better than plain recency.

The rules (`evict_rules.py`):

| rule | p1 | p2 | p3 | p4 | p5 | p6 | mean |
|---|---|---|---|---|---|---|---|
| least recently used | 48.9 | 35.9 | 45.2 | 30.3 | 35.5 | 49.2 | 40.8 |
| segmented LRU, 80% protected | 45.0 | 34.0 | 42.6 | 27.5 | 32.4 | 45.4 | 37.8 |
| segmented LRU, 65% protected | 45.4 | 35.2 | 43.1 | 28.1 | 32.5 | 45.9 | 38.4 |
| LIRS, 20% of the pool for new experts | 45.2 | 34.8 | 43.8 | 27.6 | 32.7 | 46.3 | 38.4 |
| hyperbolic | 45.8 | 35.1 | 42.5 | 28.0 | 34.7 | 45.7 | 38.6 |
| segmented LRU, 90% protected | 47.3 | 34.6 | 42.9 | 27.3 | 33.6 | 47.7 | 38.9 |
| LIRS, 5% | 45.5 | 35.5 | 45.2 | 27.8 | 32.7 | 47.2 | 39.0 |
| segmented LRU with a ghost list | 48.1 | 35.1 | 44.3 | 29.1 | 34.9 | 47.0 | 39.8 |
| ARC | 48.4 | 35.6 | 44.3 | 29.4 | 34.8 | 47.3 | 40.0 |
| 2Q | 50.2 | 37.6 | 46.7 | 31.2 | 36.8 | 50.5 | 42.2 |
| the profile as a prior, mixed with recency | 62.9 | 43.3 | 50.2 | 40.5 | 48.4 | 55.6 | 50.1 |
| LRU-2 | 69.8 | 49.2 | 53.5 | 40.5 | 52.2 | 60.8 | 54.3 |
| the profile as a prior | 79.2 | 58.2 | 64.7 | 56.1 | 61.0 | 69.9 | 64.9 |
| furthest next use (knows the future) | 18.5 | 13.8 | 16.5 | 10.8 | 12.7 | 17.8 | 15.0 |

Segmented LRU is the best of them and flat in its one setting (37.8 to 38.9 between 65 and 90% protected;
41.5 at 95%, 40.0 at 30%): 7% under recency and 4% under the engine's rule.

## How far can any rule that knows only an expert's own past go?

`evict_learn.py`: a learned rule, tested on each log with tables made from the other five. The expert put out
is the one least likely to be used in the next N tokens, given its age and, at its last use, how many tokens of
the conversation had used it, the gap before that use, its layer and whether the pre-fill held it; the chances
are survival curves (Kaplan-Meier) of the gaps the other logs show for the same cell. Mean of the six logs:

| what the rule knows | N = 20 | N = 60 | N = 150 |
|---|---|---|---|
| age alone (a check: this is least recently used) | 40.8 | 40.8 | 40.8 |
| age, count, last gap | 37.7 | 37.3 | 37.4 |
| age, count, last gap, layer, pre-fill | 37.7 | 37.2 | 38.0 |

So a rule fitted to these conversations with everything an expert's own history says reaches 37.2: what
segmented LRU reaches with no fitting. That is the ceiling of this kind of rule, about 5% fewer reads than the
engine has now; reads are about a third of a token's time, so about 1 to 2% of tok/s. The floor at 15.0 is not
reachable from an expert's own past: it takes knowing what the coming tokens will pick.

(Two estimators that lost, kept in the script: ranking by the expected time to the next use, and counting a use
not followed by another inside its log as a long gap. Both read the many experts still in use at a log's end as
experts that never return, and came out at 42.4 to 49.0, worse than recency. The survival curve treats such a
use as cut off at the log's end.)

## Pool size

`evict_curve.py`: least recently used at every pool size in one pass (by each pick's stack distance), and the
floor at three sizes. Experts read a token, second half of 300 tokens:

| slots | p1 | p2 | p3 | p4 | p5 | p6 |
|---|---|---|---|---|---|---|
| 5,000 | 77.4 | 62.3 | 69.2 | 54.3 | 63.3 | 75.4 |
| 6,000 | 57.2 | 43.2 | 53.5 | 37.0 | 43.9 | 58.1 |
| 6,494 (this pool) | 48.9 | 35.9 | 45.2 | 30.3 | 35.5 | 49.2 |
| 7,000 | 39.6 | 29.7 | 38.3 | 23.9 | 27.4 | 40.5 |
| 8,000 | 27.1 | 17.2 | 25.5 | 13.6 | 17.2 | 27.5 |
| 9,000 | 15.3 | 9.7 | 14.8 | 8.2 | 9.4 | 15.7 |
| 10,000 | 8.5 | 5.7 | 7.4 | 5.0 | 5.6 | 8.0 |
| the floor at 5,000 | 31.8 | 23.5 | 26.9 | 20.4 | 23.3 | 33.6 |
| the floor at 6,494 | 18.5 | 13.8 | 16.5 | 10.8 | 12.7 | 17.8 |
| the floor at 8,000 | 9.1 | 4.9 | 8.4 | 3.3 | 4.9 | 8.2 |

Near this pool 1,000 more slots take 10 to 17 reads a token away. The floor at 6,494 slots is what least
recently used reads at about 8,700: a perfect rule would be worth about 2,200 slots, a third of the pool; the
best rule that knows only the past (3.6 reads a token under recency) is worth about 200.

## A first look ahead: later layers' picks from earlier ones, by co-occurrence

`bench/qwen-lowbit/pick_cooc.py`: a table, from the other five logs (1,650 tokens), of how often expert d of
layer L+K was picked when expert s of layer L was; a token's picks at layer L then score the experts of layer
L+K, and the best are named K layers before they are needed. Scored against the pool: of the picks the pool
lacked, the share named, and the names that were neither picked nor in the pool (reads for nothing). The six
logs agree; prompt 1, which lacks 48.1 picks a token:

| names a layer | the layer's most picked (no look at the token) | 1 layer ahead | 4 layers ahead | 8 layers ahead |
|---|---|---|---|---|
| 8 | 2.0% named, 88 wasted a token | 9.9%, 72 | 7.3%, 70 | 4.7%, 62 |
| 16 | 4.5%, 179 | 17.3%, 162 | 13.3%, 155 | 9.5%, 137 |
| 32 | 9.9%, 376 | 27.7%, 361 | 22.2%, 341 | 17.0%, 306 |

The table knows something (four to five times the layer's own most picked), but its names are right one time
in fifteen. Naming only what it is sure of does not help: with a score of at least 2 (of 8) it is right 14% of
the time and names 1.5% of the lacked picks; at 3, 24% and 0.3%; at 4, 62% and 0.1% (one layer ahead). A read
for nothing costs a read and a slot, so this table would lose far more than it saves. It is made from 1,650
tokens; a corpus of 30,000 is being logged, and the picks the pool lacks are by their nature the experts seen
least, so the gain to expect from more text is modest. The hidden state knows more than eight picks do.

## What is left

- Segmented LRU in the engine's search for the expert put out, for its 4%: small, and free.
- More pool, the steepest of the three: every 1,000 slots near this size is worth more than any rule that knows
  only the past.
- A predictor of what the coming tokens and the next layers will pick (from the hidden state, or from this
  token's picks in earlier layers by a table of co-occurrence made from pick logs of a large corpus): the only
  way toward the floor, and the reason for a background reader.
- The prompt's own picks are in the pool when generation starts (the engine reads the prompt first), so a
  pre-fill from them is what already happens; the first quarter's reads of experts not in the pool (16 to 22 a
  token) are experts neither the profile nor the prompt named.
