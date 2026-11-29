# Inkling 2 Mini long context, Xo (NAX attention default) against oMLX (task #1050, 2026-11-28)

Xo: commit 444fcab7cc (`XO_INK_NAX` default 2, oMLX's banded NAX attention on every layer), `metal ink`, greedy, no MTP or speculation,
model inkling2-mini-oq4e. oMLX 0.8.4 (jundot/omlx 633d6cf629), model inkling2-mini-4bit, MTP off. Apple M5 Ultra, nothing else on the
GPU (the other agents' jobs paused for each window). 300 generated tokens each; Xo reports 299 timed. Prompts long-64k.ink.ids and
long-128k.ink.ids (65,788 and 131,548 tokens). The Xo and oMLX runs alternate; rows are tokens per second.

Run conditions: Xo rows include about 6 ms of per-read engine setup (fixed in task #1051's push, which moves kernel setup to model load and times setup apart); the Xo leads above are conservative.

| Tokens | Run | Xo read | oMLX read | Xo gen | oMLX gen |
|---|---|---|---|---|---|
| 65,788 | 1 | 4,489 (14,656 ms) | 4,271 | 80.7 | 79.9 |
| 65,788 | 2 | 4,489 (14,655 ms) | 4,315 | 80.7 | 79.9 |
| 131,548 | 1 | 3,767 (34,924 ms) | 3,667 | 66.8 | 65.6 |
| 131,548 | 2 | 3,770 (34,892 ms) | 3,665 | 66.8 | 65.9 |

Xo read is ahead by 4.0 to 5.1% at 65,788 and 2.7 to 2.9% at 131,548; generation by 1.0% and 1.4 to 1.7%. Before NAX the same Xo read
took 19,178 ms and 46,243 ms (bp1-xo logs). Sources: the Xo logs `notes/xo-lang-1/p1026-run/long-q1-*.txt` and `pair-q1-*.txt`, the
oMLX rows `speed1005/bp2-om0-*` and `lq-om0-*`. Two runs a length, not an `xo bench --ab`.
