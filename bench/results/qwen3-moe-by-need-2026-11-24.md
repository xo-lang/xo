# Qwen3 MoE on the Metal kernels, and a model larger than memory by need (2026-11-24, task #916)

Mac Studio, Apple M5 Ultra, 103 GB of memory. examples/llm/metal/qwen.xo and kernels/qwen.metal (a token at a time, plain float32 kernels), MLX's 4 bit files (mlx-community/Qwen3-30B-A3B-4bit, 17.2 GB; mlx-community/Qwen3-235B-A22B-4bit, 132.3 GB, 26 files) copied with 64 byte aligned tensors (mlxgen align) and read in place. The prompt is the chat form of "What is the capital of France? Answer in one sentence." (24 tokens, thinking off; ~/xo-ai/mlxqwen.py makes mlx-lm's reference).

## Qwen3-30B-A3B (fits in memory)

- q5, the first run: "The capital of France is Paris." and the first 23 of 40 greedy picks are mlx-lm's (they part after the end token, float32 here against mlx-lm's bfloat16); 30.9 tokens a second for mlx-lm's 99.7.
- q7: the router as one thread an expert walking all 128 for each of the top 8 was 2,634,451 of 3,392,403 us over 100 tokens. q8, as two SIMD group runs (qwrank, qwsoft): 162.9 tokens a second (136.0 profiled); qwlin 325,884 us of 791,588 over 100 tokens, qwrms 150,273, qwxmlp 99,777, qwxdown 75,255.
- q6, XO_QWEN_STAT: of the 6,144 (layer, expert) places a reply picks 384 (6%) after 1 token, 1,931 (31%) after 10, 3,419 (55%) after 50, 3,757 (61%) after 100, 4,049 (65%) after 200, 4,379 (71%) after 400.

## What the GPU's reads do to memory

- q11 (30B, 300 tokens): the process's own resident size stays 0.05 GB while the system's wired pages go from 8.7 GB to 12.5 GB during the run and 25.8 GB at its end: the pages the GPU reads through a buffer made over the mapped file (newBufferWithBytesNoCopy) are wired, and are not the process's.
- q10 (235B, every tensor a buffer at load, 2 tokens asked): the load did not finish in 300 s; the system paged in about 143 GB and its free pages fell from 4.0 GB to 0.3 GB with the process at 77 MB resident. A model larger than memory cannot be held that way.

## The experts by need

An expert's nine tensors' parts (gate, up and down: words, scales, biases; 2.7 MB an expert on the 30B, 10.6 MB on the 235B) get buffers when the router picks the expert, and are freed oldest first once the live ones pass a budget (XO_QWEN_XMB). The step commits after each layer's router to read its picks; the experts' kernels run once an expert. xometal.m's xg_free now lets go of a freed in-place buffer (its warm list held every one).

- q14, 30B, 200 tokens, the same output at every budget (f6dc58f9): no budget 35.3 tokens a second (4,379 experts made, 11,084 MB alive); 4,096 MB 33.2 (24,208 made, 22,590 freed); 1,024 MB 21.4 (53,533 made); 256 MB 14.9 (85,610 made; a token alone needs 972 MB). The commit a layer and the 16 runs a layer are what the 163 tokens a second of the whole-tensor buffers became 35.
- q15, 235B, 16,000 MB of experts alive, the 24 token prompt and 16 picks: the output is the 30B's ("The capital of France is Paris." and the end tokens: 785, 6722, 315, 9625, 374, 12095, 13, 151645); the prompt took 40.6 s and the 16 tokens ran at 0.2 a second (the slowest 9.7 s); 16,125 experts made and 14,545 freed for about 30,080 picks. The system paged in about 80 GB in 115 s (0.7 GB a second); wired pages stayed between 9.5 and 23.2 GB; free pages were 0.1 to 0.8 GB for most of the run (memory_pressure's free 33% to 89%) and 63.2 GB right after. After 10 tokens 3,872 of the 12,032 expert places had been picked (32%).

## The pool: experts read into memory of the process's own

The experts live in a pool: buffers of ordinary memory cut into slots of one expert (its nine parts end to end; at most 4 GB a buffer), filled by reads from the files (xometal.m's xg_fread_add and xg_fread_run: pread on the system's threads) when the router picks an expert with no slot; a full pool gives up the least lately used of 24 slots looked at. The 8 picked experts are one kernel again (qwxmlp8, qwxdown8), a slot's first word a parameter. No buffer is made or freed after the load, and the memory is in the process's resident size (the job's tree in heavy.sh).

- q16, 30B, 200 tokens: the whole-tensor form's output at every pool size (f6dc58f9); 63.1 and 62.9 tokens a second with a slot for every expert (4,379 read in), 48.3 with 4,096 MB (21,194 read in, 53.6 GB), 33.0 and 33.6 with 1,024 MB (61,641 read in, 156 GB); 162.1 for the whole-tensor form in the same run. What is left between 63 and 162 is the commit a layer.
- q17, 235B, a pool of 16,000 MB, an essay prompt (30 tokens) and 80 tokens: the reply is an essay ("**The History of Lighthouses: From Antiquity to Automation** Lighthouses have long stood as sentinels along the world's coastlines, ..."); the prompt in 11.6 s, then 4.1 tokens a second (the slowest 0.34 s); 46,036 picks found in the pool and 36,684 read in (371 GB), 44% of the picks; the job's tree 16.4 GB at its peak. q15's 0.2 tokens a second was the per-expert buffers over the mapped file.
- q18, 120 tokens: a pool of 24,000 MB 5.4 tokens a second (34,288 of 112,800 picks read in, 30%; prompt 10.9 s; the job's tree 23.5 GB, the system's wired pages 38.9 GB); 28,000 MB 4.9 (29,459 read in, 26%; prompt 17.2 s; 27.4 GB and 43.7 GB wired). The same output from both (68ea5c18). After 100 tokens 6,635 of the 12,032 expert places had been picked (55%).
- Pool sizes tried on q17's picks (110 tokens, 752 picks a token, a true least-recently-used pool; the last 40 tokens): 8 GB misses 427 picks a token (57%, 4.2 GB read); 16 GB 312 (41%, 3.1 GB); 24 GB 203 (27%, 2.0 GB); 32 GB 134 (18%, 1.3 GB); 48 GB 51 (7%, 0.5 GB); 64 GB 22 (3%, 0.2 GB); 80 GB 15 (2%). The 110 tokens picked 7,914 places in all, 78 GB of experts. Pools over 28 GB were not run: heavy.sh's slot limit is 32 GB.

## A token with no commit a layer; the norm as a threadgroup (task #924)

The experts' kernels find a pick's slot themselves (qwxmlp8 and qwxdown8 take a table of every expert place's slot and the pool's buffers, up to 22 of 4 GB), and a pick with no slot marks its layer. A token is then one batch when the last tokens read nothing, and is run again a layer at a time when a pick had no slot after all (after 2 quiet tokens, doubled to 64 each time that happens). A pool with a slot for every expert is filled before the prompt (XO_QWEN_PRELOAD=0 for by need).

- q20, 30B, by need with a slot for every expert, 200 tokens: 44.4 to 62.4 tokens a second with 8 tokens in one batch and 20 more tried so and run again: a reply keeps picking experts it has not read (4,379 read over 223 tokens), so one batch seldom holds. With a pool smaller than the experts (4,096 MB) no token is tried so: 47 tokens a second as before.
- q21, the pool filled first (6,144 experts, 15.5 GB, in 2.2 s): all 223 tokens one batch, 144.1 and 144.3 tokens a second (the whole-tensor form 160.1 in the same run), the prompt in 0.40 to 0.44 s for 1.2.
- q22, with qwrms1 (the layer's two norms a threadgroup of 1,024, a lane's sum in qwrms's order through threadgroup memory: the same scale): 169.5 and 171.9 tokens a second, the same output (f6dc58f9), the first 23 of 40 picks mlx-lm's.

A 64 GB pool for the 235B was not run: the lead left the limit over 32 GB a job to the owner (question #397).

## Pools of 64 and 48 GB (the owner's window, decision #398, 18:10 to 18:30)

Qwen3-235B-A22B at 2dfc541f1c, the essay prompt (30 tokens) and 200 tokens, one job at a time with the lead's slot limit raised for it, the watchdog on (the run stopped if memory_pressure's free falls under 15 GB).

- q25, a pool of 64,000 MB (6,320 slots): the prompt in 12.0 s, then 14.2 tokens a second (the slowest 0.19 s); 162,487 picks found in the pool and 10,473 read in (106 GB), 6.1% of the picks; the job's tree 64.5 GB at its peak. The watchdog fired as the run ended (free under 15 GB): the output is whole (201 tokens), but 64 GB is the edge of this machine, the system's wired pages running about 15 GB over the pool.
- q26, a pool of 48,000 MB (4,740 slots): the prompt in 10.8 s, then 9.8 tokens a second (the slowest 0.28 s); 18,049 read in (183 GB), 10.4% of the picks; the job's tree 48.1 GB, the system's wired pages 64.3 GB, memory_pressure's free 30 GB during the run.
- The same output from both (ee1891bc). After 200 tokens 7,417 of the 12,032 expert places had been picked (61%).
- With q17, q18 and q23: 4.1 tokens a second at a 16 GB pool (44% of picks read), 5.4 to 5.5 at 24 GB (30%), 4.9 at 28 GB (26%), 9.8 at 48 GB (10%), 14.2 at 64 GB (6%). The trace's least-recently-used pool had said 7% at 48 GB and 3% at 64 GB for its last 40 of 110 tokens; over 230 tokens with the pool's sampled choice it is 10% and 6%.
- heavy.sh admits a job by its declared size against the Mac's 96 GB less 8: `max_gb=85` waited ("11.5 GB in use + 85.0 GB over 88") until stopped, so the runs declared 72 and 56.

## Soft picks, halted batches and a heat file (task #927, 2026-11-24 evening)

What a token cost before, measured (q27, the 235B at a 28 GB pool, 120 tokens): 163.6 ms, of it the GPU 33.2, encoding 3.0, reads 111.9 (1,837 MB at 16 GB a second), a commit a layer (95). The kernels' own time over 40 tokens (XO_METAL_PROF): qwlin 659 ms, qwxmlp8 577, qwxdown8 388 of 1,874.

Tried and dropped (the 30B, output f6dc58f9 kept): the dense products with 2, 4 or 8 rows a SIMD group (q30: 52.2, 49.7 and 38.3 tokens a second against 50.8 to 58.7 with one); an input's group sums made once for the biases and the experts' gate and up in one walk (q31: the GPU 6.0 ms a token against 5.8); 16 bit floats in the products (6.1 to 6.4 ms, another output).

Kept:

- **Halted batches** (the exact step). A token's batch runs `ahead` layers (doubled after a batch that finished, cut after one that halted; XO_QWEN_AHEAD fixes it); a layer with a pick the pool lacks halts the batch (qwxdown8 writes the layer to `halt`, every later kernel returns at once), its experts are read in and the next batch runs on from that layer's experts. The output is the same (30B f6dc58f9, 235B ee1891bc). The 30B at a 12 GB pool: 77.9 tokens a second against 57.5 with a commit a layer (q33); at 6 and 3 GB pools the same as before (32.7 against 32.5, 16.1 against 16.5). The 235B at a 64 GB pool: 15.3 tokens a second (29.1 batches a token, q37) against 14.2 (95 commits, q25).
- **A heat file** (XO_QWEN_HEAT_SAVE writes every expert place's picks, XO_QWEN_HEAT reads the most picked into the pool before the prompt, given up coldest first). The 30B at a 12 GB pool heated by its own run: 169.9 tokens a second, every token one batch, the prompt in 338 ms against 2,597 (q32). The pick trace of q25 (230 tokens of the 235B): the 6,472 most picked expert places (64 GB) hold 97.9% of the picks, 4,854 (48 GB) 93.0%, 2,831 (28 GB) 78.1%; choosing what to give up by picks counted in place of last use changes the misses by under half a point.
- **Soft picks** (XO_QWEN_SOFT=1; not the exact output). The router's kernel picks the top 8 of the experts the pool holds, so a token never lacks an expert and is one batch; the true top 8 go to `want`, and what the pool lacks of them is read in behind the tokens after (xg_fread_start, xg_fread_poll: a token never waits on a read). The prompt is read exactly (it fills the pool). XO_QWEN_FORCE=IDS feeds the exact run's tokens and counts the soft step's picks that agree. XO_QWEN_SOFT_MAX=S (1: always soft) halts a layer whose lacking true picks carry more than S of the true picks' weight and reads them in at once.

| run | pool | exact | soft picks | soft picks, forced: agree | true picks' weight lacking |
|---|---|---|---|---|---|
| 30B, 200 tokens (q35, q38) | 6 GB | 32.6 tok/s | 159.5 | 176 to 186 of 199 | 13% |
| 30B | 3 GB | 16.1 | 160.0 | 134 to 138 of 199 | 44% |
| 235B, 60 tokens (q36) | 12 GB | 4.0 | 36.4 | 13 of 60 | (67% of picks swapped) |
| 235B, 60 tokens (q38) | 24 GB | 5.1 | 33.8 | 45 of 60 | 48% |
| 235B, 200 tokens (q37) | 64 GB | 15.3 | 36.4 | 189 of 200 | 4.1% |

- The 235B at the 64 GB pool with soft picks: 27.4 ms a token, the GPU 26.7 of it, 3.9% of the picks the pool's next best (5,875 of 150,400), 16 experts a token read in behind. With XO_QWEN_SOFT_MAX=0.3: 26.8 tokens a second, 195 of 200 forced picks agree, 2.2% of the weight lacking, one layer a token read in at once. Its free text (no forcing) is a coherent essay that leaves the exact run's wording at its 9th word.
- XO_QWEN_SOFT_MAX on the 30B at 6 GB (q38): 1: 159.6 tokens a second, 186 of 199; 0.3: 52.9, 188; 0.1: 24.0, 198; 0.03: 17.6, 199 (slower than the exact step's 32.6: a soft batch is every layer, and a halted one's later dispatches and their encoding are paid for).
- The watchdog (free under 15 GB by memory_pressure) fired at the end of each of q37's four runs (the least free seen 13 to 14 GB), as in q25: a 64 GB pool is over this machine's edge.

## A 60 GB pool, a heat file from other prompts, and three more arms dropped (task #927, q39 to q42)

Qwen3-235B-A22B at 0d6e45bc2e, a pool of 60,000 MB, 200 tokens, the watchdog on (the least free seen 17 to 20 GB: it never fired; at 64 GB it fired at every run's end).

| run (q39) | tokens a second | a token | notes |
|---|---|---|---|
| the essay, exact | 14.1 | 70.9 ms: the GPU 34.6, reads 30.1 (27.5 experts), 34.4 batches | out ee1891bc |
| the essay, exact, the pool heated by two other prompts (SQL, a story) | 13.8 | 72.5 ms, reads 31.5 (27.9 experts) | the same output; the heat's 5,925 experts took 16.0 s to read in |
| the story, exact, heated by the SQL run | 19.3 | 51.9 ms, reads 15.7 (13.4 experts), 20.0 batches | the SQL run itself: 12.3 |
| the essay, soft picks, forced | 36.4 | 27.5 ms, the GPU 26.7 | 191 of 200 agree; 5.4% of picks the next best |
| the essay, soft picks, forced, heated | 36.0 | 27.8 ms | 188 of 200 agree |
| the essay, soft picks over 0.3 read at once, forced, heated | 24.1 | 41.4 ms, 2.4 batches | 195 of 200 agree |

- Soft picks run at the GPU's own rate whatever the pool: 36 tokens a second at 64 and 60 GB, 33.8 at 24 GB, 36.4 at 12 GB; the pool sets how close the text stays (forced agreement 189 to 191 of 200 at 60 to 64 GB, 45 to 47 of 60 at 24 GB, 13 of 60 at 12 GB).
- A heat file made by other prompts did not help the essay (27.9 experts a token read against 27.5): which experts a text uses is its own. It helped the story after the SQL prompt (19.3 against 12.3 for the SQL run cold), so it pays for repeated work of a kind, not as a general start.

Dropped (q40 to q42, both outputs kept where exact):

- Picks under a weight left out (XO_QWEN_LEAST): the router's top 8 weigh nearly alike. On the 30B with every expert pooled, under 0.05 leaves out 635 of 76,416 picks (167.3 tokens a second against 166.6, 197 of 199 forced picks agree), under 0.08 12,207 (173.7; 186 agree), under 0.11 36,305 (192.8; 171 agree). On the 235B at a 24 GB pool, under 0.05: 1,692 of 45,120.
- A lacking pick left out with the rest sharing its weight, in place of the pool's next best standing in: 177 of 199 against 184 (the 30B, 6 GB), 45 of 60 against 47 (the 235B, 24 GB).
- The attention's and the router's weights copied out of the mapped files into the process's own buffers (xg_clone): the 30B 167.2 to 168.7 tokens a second against 167.3 to 167.4, the 235B with soft picks at a 20 GB pool 34.4 to 34.5 against 34.2 to 35.1. (A first run of it, copying from the wrong offset, read 21.0 ms a token for 26.3 with another output: wrong weights, not a gain.)

## Soft picks over 1,000 tokens, and the prompt (task #927, q43 to q47)

Qwen3-235B-A22B, a pool of 60,000 MB, the essay prompt and 1,000 tokens (XO_QWEN_POS=1100), the watchdog quiet (the least free 17 to 18 GB). Repeats: the share of the text's 4 token and 8 token runs that occur before in it.

| run | tokens a second | forced picks that agree | weight lacking | free text: repeated 4 token, 8 token runs |
|---|---|---|---|---|
| exact (q44) | 14.2 | | | 1.7%, 0.0% |
| soft picks (q45) | 33.5 to 33.6 | 933 to 937 of 1,000 | 3.9% | 8.6%, 7.0% (on the subject) |
| soft picks, the prompt read with them too (q45) | 32.9 | 887 of 1,000 | 8.2% | 0.7%, 0.0%, but the text leaves lighthouses for the history of light |
| soft picks, layers lacking over 0.3 read at once (q46) | 24.6 to 25.5 | 960 of 1,000 | 2.4% | 1.8%, 0.2% (on the subject) |
| the same over 0.15 (q46) | 16.0 | 974 of 1,000 | 1.5% | 2.2%, 0.0% |

- Plain soft picks are the fastest and hold for 200 tokens, but over 1,000 the free text repeats itself (or, with a soft prompt, wanders): the 200 token agreement above overstated them. With layers lacking over 0.3 of their weight read at once the text keeps the exact run's repeat rates at 25 tokens a second, 1.8 times the exact step's 14.2.
- The prompt (30 tokens): exact 11.6 s, of it reads 6.2 (61,084 MB, 6,033 experts), the GPU 4.6, 2,470 batches; with soft picks 6.1 s (28,593 MB read, 131 batches), and at a 24 GB pool 4.0 s against 10.7 (q43). It leaves the pool half as full of what the text wants (8.2% of the weight lacking over the run against 3.9%), so it is not the default.
- A soft pick that stood in no longer counts as used (only what the router wanted does): 9.6% lacking became 8.2% with a soft prompt, 3.85% stayed 3.9% without.
- With layers over 0.3 read at once, a batch of 24 layers in place of all 94 (a halted batch's later layers are dispatched in vain): 27.0 tokens a second against 25.6 over 300 tokens (q47: 47 and 32 layers 26.7, 16 26.7, 12 26.3); it is the default under XO_QWEN_SOFT_MAX below 1.

## A 48 GB pool over 1,000 tokens, and a gate for halted batches dropped (task #927, q48 to q51)

Qwen3-235B-A22B at 3e283ae46c, a pool of 48,000 MB (the job's tree 49.2 GB, the least free 29 GB), the essay prompt and 1,000 tokens (q48):

| run | tokens a second | forced picks that agree | weight lacking | free text: repeated 4 token, 8 token runs |
|---|---|---|---|---|
| exact | 9.9 (54.8 batches, 54.8 experts read a token) | | | 1.7%, 0.0% |
| soft picks, layers lacking over 0.3 read at once | 14.8 to 15.2 (4.0 to 4.3 layers a token) | 940 of 1,000 | 4.7% | 1.2%, 0.0% |
| soft picks | 33.2 | 890 of 1,000 | 9.7% | not run free |

- Over 300 tokens (q51) the 0.3 setting gave 18.5 tokens a second at 48 GB (286 of 300 agree) and 26.4 at 60 GB (291 of 300); the exact step 14.1 at 60 GB.
- Dropped: a gate for the batch (xg_gate: each run's threadgroup counts dispatched from a buffer that a halting kernel clears, so a halted batch's later runs launch no threads). A gated run costs more than a plain one: the 30B with every expert pooled and no halts 155.2 tokens a second against 166.9 (q49, q50, with threadgroups one row tall and as tall as divide the rows alike); the exact step at small pools lost (the 30B at 3 GB 14.7 against 15.4). With soft picks over 0.3 and batches of 24 layers it gave 26.2 against 26.4 at 60 GB and 19.1 against 18.5 at 48 GB (q51).

## Behind the chat server, the lacking picks read by weight, and a scout dropped (task #927, q53 to q55)

- **The chat server** (`metal serve DIR ADDR` on a qwen3_moe model: qlm.xo; one conversation, the pool kept between requests; the tokenizer's ids for the essay prompt are the reference's). The 30B with every expert pooled: a 60 token reply in 0.45 s. The 235B from a 60 GB pool with XO_QWEN_SOFT=1 XO_QWEN_SOFT_MAX=0.3, 200 token replies, the least free 17 GB (q55; q54 with every prompt read exactly in brackets):

| request | in all | the prompt | the reply |
|---|---|---|---|
| the essay (the pool empty) | 19.9 s (19.9) | 30 tokens in 12.3 s | 200 tokens in 7.6 s |
| a SQL question (another subject) | 15.7 s (19.1) | 32 tokens in 4.6 s (6.0) | 11.1 s |
| its follow-up (the reply and a second question) | 25.7 s (40.2) | 256 tokens run in 14.9 s (259 in 29.4) | 10.8 s |
| the essay again | 12.7 s (13.7) | 30 tokens in 5.5 s (6.5) | 7.2 s |

  A prompt is read with the router's own picks until the pool is full, with soft picks after (XO_QWEN_SOFT_PROMPT=0: never): 17 tokens a second for the follow-up's prompt against 8.8. A prompt is still a token at a time.
- **The lacking picks by weight**: a layer over XO_QWEN_SOFT_MAX reads in its heaviest lacking picks until what lacks is at most 0.8 of it, not all of them; the rest go on behind. The 235B at 60 GB over 300 forced tokens (q54): 28.0 tokens a second against 27.0, 288 of 300 picks agreeing against 290. With a flight of reads capped at 16 experts (XO_QWEN_FLIGHT): 29.6, 284 of 300; at 48: 28.6, 285. At a 24 GB pool it changes nothing (6.5 against 6.5, 35 layers a token over 0.3).
- **Dropped: a scout** (the prompt run once with no experts, a layer's output being its attention's, and the experts its routers ask for read in together first): on the 235B's essay prompt it asked for 1,708 experts where the prompt proper reads 8,214, and the prompt took 10.9 s after it against 10.8 (q53). With no shared expert the routers of a run without experts see another text.

## The prompt read 32 positions a batch (task #927, q56 to q58)

The owner's Claude Code request to the 30B's server (a 74 KB body) did not answer in minutes: a prompt was a token at a time, and slower the longer it got (q56, /v1/messages with long system texts): 674 tokens in 5.5 s (122 a second), 1,945 after 649 kept in 21.8 s (89), 7,705 after 2,569 kept in 157.9 s (49).

- **run_many**: a prompt's ids 32 positions a batch through every layer (qwen.metal's kernels for P positions), with the router's own picks. A pool holding every expert runs a batch as one commit; otherwise a layer is committed after its router and the experts all its positions lack are read in together. The outputs are step's (the 30B: 6097c051 for the short prompt, f442392e for one of 544 tokens, at every pool size).
- **A thread a key for the scores** (qwscoresb, also the step's past 256 keys): a SIMD group a key was 32 threads for one dot of 128 floats, 10 million groups a layer's batch at 10,000 keys.

| the 30B (q58; q57 before the scores' change; q56 a token at a time) | a token at a time | 32 a batch | and a thread a key |
|---|---|---|---|
| 544 token prompt, every expert pooled | 3.63 s | 1.44 s | 1.26 s |
| the same, a 6 GB pool | 7.92 s (5,002 batches) | 3.47 s (833) | 3.27 s |
| the same, a 1 GB pool | 56.0 s (395 GB read) | 11.4 s (89 GB read) | 10.1 s |
| the server: 674 tokens | 5.5 s | 1.8 s | 1.6 s |
| the server: 1,945 tokens after 649 kept | 21.8 s | 8.5 s | 4.8 s |
| the server: 7,705 tokens after 2,569 kept | 157.9 s | 94.9 s | 36.5 s (211 a second) |

## Qwen3 tool calls behind the server (task #927, q60)

chat/qwen_chat.xo: the request's tools as JSON function signatures in the system turn, a call parsed from the reply's `<tool_call>` tags into a tool_use block, a tool's result as a `<tool_response>` in a user turn (the model's own chat template). The 30B through /v1/messages with two tools: "What is the weather in Paris right now?" gave a tool_use block (get_weather, {"city": "Paris"}) in 0.9 s; with the result "14 C, light rain" sent back, the text "The current weather in Paris is 14°C with light rain." in 0.2 s (218 of 262 prompt tokens from the kept conversation); streamed, the same call as content_block_start and input_json_delta events; "What is 2 + 2?" answered "4" with no call.

## Self-speculative decoding (task #929, q62 to q64)

XO_QWEN_SPEC=K: K - 1 tokens are drafted with soft picks (the experts the pool holds: no token waits on a read, what the routers wanted is read in behind), then the certain token and the drafts are run as one exact batch (run_many, a layer's lacking experts read in together for all K positions); the batch's picks stand as far as the drafts agreed with them, and one further. The output is the exact run's token for token in every run below.

Qwen3-235B-A22B, a pool of 60,000 MB, the essay prompt and 1,000 tokens (out 33029461, q44's exact run's; the least free 16 to 17 GB):

| run | tokens a second | accepted a verify | a verify | experts read a verify, a token | drafts a verify |
|---|---|---|---|---|---|
| exact (the step) | 14.4 | | | 25.1 a token | |
| 2 a verify | 13.9 | 1.99 | 113.8 ms (reads 49.7) | 28.8, 14.5 | 29.1 ms |
| 4 a verify | 15.6 | 3.85 | 159.3 ms (reads 72.9) | 44.8, 11.7 | 87.2 ms |
| 8 a verify | 16.5 | 7.25 | 237.8 ms (reads 95.7) | 67.8, 9.4 | 200.6 ms |
| 12 a verify | 16.5 | 10.42 | 315.0 ms (reads 115.7) | 92.1, 8.8 | 314.4 ms |
| 16 a verify | 15.8 | 12.99 | 393.1 ms (reads 138.0) | 111.5, 8.6 | 427.9 ms |
| soft picks over 0.3 (q46, not the exact text) | 25 to 27 | | | | |

- The drafts agree with the exact picks nine times in ten, so a verify of 8 keeps 7.25 tokens, and the verify's own reads fall to 9.4 experts a token from the step's 25.1 (the drafts' reads behind fetch most of what the exact pass wants). The gain stops at 1.15 times the exact step because every token is paid for twice on the GPU: 27.6 ms as a draft and 16.6 to 17.8 ms as a verify position, against the exact step's 36.1 ms of GPU and 27.7 ms of reads.
- The 30B (q62, 200 tokens, out f6dc58f9 in every run): at a 6 GB pool 45.8 tokens a second at 4 a verify and 48.6 at 8 against the exact step's 32.4; at 3 GB 18.9 and 15.0 against 16.2; with every expert pooled 121.5 and 122.6 against 168.0 (nothing to wait for, so the drafts are pure cost).
- The prompt (30 tokens) read 32 positions a batch on the 235B: 8.8 to 9.2 s against 11.6 s a token at a time (95 batches for 2,470).

## A request the size of Claude Code's (task #927, q65)

The 30B behind the server at d164ce20bb (XO_QWEN_POS=32768), /v1/messages with a 30 KB system text and 12 tools (a 47 KB body, 10,905 prompt tokens):

- the first request ("List the files in /tmp/demo using the Bash tool."): 47.1 s, the prompt read at 233 tokens a second, a tool_use block (Bash, {"command": "ls /tmp/demo"});
- with the tool's result sent back: 0.9 s (10,901 of 10,953 prompt tokens from the kept conversation), the three files named in text;
- another question on the same system text and tools: 1.1 s (10,883 of 10,902 kept).

The first read's time is the attention's: every position against every earlier one, 32 heads of 128 floats in 48 layers.

## Claude Code against the 30B's server, and the attention at long context (task #927, q66 to q71)

- **The owner's run** (2026-11-24, from the server's log lines as the owner showed them, the binary of 1e0a03f40a): `claude -p "Explain what a mutex is in two sentences."` with ANTHROPIC_BASE_URL at the 30B's server sent a 73,765 byte body of 2 messages and 12 tools; the server read its 15,686 prompt tokens in 86.7 s (a progress line each 2,048 positions) and generated 60 tokens, and Claude Code printed the two sentences. The same request to the binary before the batched prompt read gave no answer in over a minute and was stopped.
- **Where a long prompt's read goes** (q67, the 30B, the last 320 positions' kernels' own GPU time): at 3,924 positions 1,119 ms, of it qwattendb 370, the experts' two kernels 419, qwlinb 194, qwscoresb 110; at 11,984 positions 2,513 ms, of it qwattendb 1,538 (61%), qwscoresb 327, the experts' 419, qwlinb 202.
- **qwexpb** (a head's softmax terms and their sum made once, in place; each of a head's 16 groups took the max and every exp again): qwattendb 1,301 ms and qwexpb 115 for 1,538 (q68). **qwattendb a (position, key head)** (a key's 8 values loaded once for the 8 query heads that share them): 941 ms (q70). The prompt of 11,984 tokens in 47.4 s for 54.2 (q71); the output and the step's rate after it (49.6 tokens a second at 12,000 keys, 94.3 at 4,000) as before.
- Dropped: the scores a thread a (key, key head) for the query heads sharing the key's row (438 ms for 327, q69); the step's values in the (position, key head) form (one position is 64 groups: 17.5 tokens a second for 49.6, q70; the step keeps a group a query head, qwattendh).

## Qwen3-Coder-30B-A3B (task #927, q72 to q77)

mlx-community/Qwen3-Coder-30B-A3B-Instruct-4bit (17.2 GB, Apache-2.0, model_type qwen3_moe), its files aligned as the others. Two things differ from Qwen3-30B-A3B's files: each layer's router (mlp.gate) is quantised to 8 bits, not 4 (the config's quantization entry; read as 4 bits the picks were noise), and the chat template writes tools as XML function blocks and calls as `<function=NAME><parameter=KEY>` (the model often leaves the opening `<tool_call>` out).

- qwlin8 and qwlin8b for an 8 bit router: the first 40 picks after mlx-lm's chat prompt are mlx-lm's (40 of 40), at 166.8 tokens a second (mlx-lm 0.32.2 on the same prompt: 140.4).
- The server: ready 2.6 to 2.7 s after the process starts (the weights mapped, the 6,144 experts read into the pool); "What is the capital of France?" answered in 0.35 s; a 160 token Go function in 1.02 s.
- A request the size of Claude Code's (q65's driver; 12,164 prompt tokens with this template's tools): 49.2 s for the first, a tool_use block (Bash, {"command": "ls -la /tmp/demo"}); 1.2 s with the tool's result sent back (12,164 of 12,222 tokens kept); 1.2 s for another question.

## The Qwen server's saved conversation (task #927, q78)

qlm.xo's snapshot and load (lm.xo's XOKV2 file: a layer's key rows and value rows a part, float32). Qwen3-Coder-30B-A3B, `metal serve DIR ADDR exact 1 0 KVDIR`, q65's request the size of Claude Code's (12,164 prompt tokens):

- the first process: the prompt read, then saved in 0.49 s of copying (49 turns) and 0.97 s of writing: kv0.bin, 2.39 GB (0.197 MB a token);
- a second process: ready in 2.3 s ("loaded 12164 positions"), and the same request answered in 1.6 s (12,163 of 12,164 prompt tokens from the file), its tool round trip in 2.6 s.

(The first process's read took 90.5 s in this run where q77's took 49.1 s: another server on the same GPU was answering a request of the owner's at the time. The times above are from the same shared run.)

## Conversation slots for the Qwen server (task #927, q79)

The owner's interactive Claude Code session against the coder's server (2026-11-24, from the server's log as shown): a request with 12 tools (16,749 prompt tokens, read in 93.9 s while a test of mine shared the GPU), then one of 9 tokens, then one with 14 tools (a 127,920 byte body), each read from nothing: the server kept one conversation, so the 9 token request replaced the prompt just read. Claude Code waited over 3 minutes and began to retry.

qlm.xo now keeps XO_QWEN_SLOTS conversations (3; a layer's key and value buffers hold that many, the kernels read one through aliases, a conversation that shares a kept one's start is copied into a free slot). Qwen3-Coder-30B-A3B, XO_QWEN_POS=16384, the same pattern of requests (q79):

| request | time | prompt tokens run, kept |
|---|---|---|
| A: a long system text and 12 tools | 49.3 s | 12,152, 0 |
| a tiny side request (max_tokens 1) | 0.0 s | 9, 0 |
| B: the same with 14 tools | 7.7 s | 1,107, 11,955 (a fork of A) |
| another tiny one | 0.1 s | 12, 0 |
| B's second turn (a tool call asked for) | 1.0 s | 25, 13,067 |
| A again | 1.5 s | 197, 11,955 |

A slot is 0.197 MB a position on the 30B: 3 slots of 32,768 positions are 19 GB beside the 16 GB of experts.

## mlx-lm's prompt speed on the same GPU, and two arms dropped (task #927, q80 to q82)

Qwen3-Coder-30B-A3B, a repeated paragraph in a system turn, mlx-lm 0.32.2 against qwen.xo at 1f5006f2ee (q80):

| prompt tokens | mlx-lm | qwen.xo's run_many | the tokens after: mlx-lm, qwen.xo |
|---|---|---|---|
| 3,006 | 0.6 s (4,948 a second) | 7.3 s | 159.7, 102.4 a second |
| 11,982 | 1.9 s (6,236) | 47.6 s | 137.9, 49.7 |
| 15,986 | 2.8 s (5,690) | 75.6 s | 130.1, 40.3 |

The batch's kernels here are about 27 times slower than MLX's on this machine, and the step's at a long context 3 times; at a short one the step is the faster (166.8 tokens a second for 140.4, q75). An earlier line in this file that put the read within twice of the arithmetic's floor was wrong.

Dropped (both keep the outputs: the coder's 40 of 40 mlx-lm picks, the 30B's f6dc58f9):

- A whole row's dot in one thread, a thread a (position, row), in place of a SIMD group of 32 lanes (qwlinb, qwxmlpb, qwxdownb, qwlin8b): 3,006 tokens in 8.1 s for 7.3, 11,982 in 49.9 s for 47.6 (q81). Launching threads is not what costs.
- The dense products 8 positions a thread, a row's words loaded and unpacked once for the 8, the biases' group sums made once: qwlinb 627 ms for 310 over 320 positions at 4,000 (q82). Reading the weights is not what costs either.

MLX's kernels for a batch (mlx/backend/metal/kernels/quantized.h, MIT) unpack a block of the weights into threadgroup memory and multiply blocks with Metal's SIMD group matrix operations; qwen.metal's multiply a nibble at a time in scalar and float4 code. That is the form to port next.

## The batch by matmul2d (task #927, q83 to q89)

What closed most of q80's gap is what gemma.xo's long prompts already did: MetalPerformancePrimitives' matmul2d (pmmf, pmmn) on batches of hundreds of positions. Qwen3-Coder-30B-A3B, the kernels' own GPU time over a prompt's last positions at about 4,000:

- A block kernel of my own after MLX's steel form (64 by 64 tiles, a word unpacked a thread into threadgroup memory, 8 by 8 simdgroup fragments): 2,094 ms for qwlinb's 382 over 640 positions (q83). Dropped.
- deq and pmmf for the dense products at 32 positions a batch: 371 ms for 382, and 348 in the relaxed mode (q84, q85): no gain. At 256 positions a batch: 151 ms over 1,280 positions where 32 a batch scales to 742 (q86). The primitive needs the batch.
- The attention as two products a key head with gsoftmax between (qperm, pmmf, pmmn): with the dense products 530 ms over 1,280 positions where qwscoresb, qwexpb and qwattendb took 1,423 (q87).
- The experts by matmul2d: the batch's picks sorted by expert on the GPU (qwxsort, qwxcount), their inputs gathered, the picked experts unpacked to float32 once a layer (qwxdeq, 2.4 GB of scratch on the 30B: where it is over 3 GB, as on the 235B, the batch keeps qwxmlpb and qwxdownb), a product for each expert's block (qwxmm), the results scattered back with the router's weights: 853 ms over 1,280 positions for 1,635 (q88).
- 512 positions a batch (q89), against q80:

| prompt tokens | before (32 a batch, a dot a row) | now | mlx-lm 0.32.2 |
|---|---|---|---|
| 3,974 | 10.5 s | 3.2 s | |
| 11,982 | 47.6 s | 11.9 s | 1.9 s |
| 15,986 | 75.6 s | 17.6 s | 2.8 s |

The outputs are unchanged at every step (the same 20 tokens after each prompt, the coder's 40 of 40 mlx-lm picks, the 30B's f6dc58f9). The step's rate after a long prompt is unchanged (40.5 tokens a second at 16,000 keys; mlx-lm 130.1).

## The night of 2026-11-25: against mlx-lm on prompt read and long-context generation (task #927, q90 to q142)

Qwen3-Coder-30B-A3B (mlx-community's 4 bit), this Mac, the same token ids to both, a new process each run, the files in the file cache (q142; mlx-lm 0.32.2, its default prefill of 2,048 tokens):

| | mlx-lm | qwen.xo |
|---|---|---|
| the model loaded | 1.25 s | 2.5 s (the experts read into the pool 1.7, the kept matrices and the kernels' first use 0.39) |
| 3,008 prompt tokens read | 0.39 to 0.41 s | 0.395 s |
| 12,008 | 1.82 to 1.84 s | 1.98 s |
| 15,986 | 2.74 s | 2.93 s |
| tokens a second after 3,008 | 162 to 164 (10 tokens) | 151 to 152 (99 tokens) |
| after 12,008 | 139 to 140 | 136 to 137 |
| after 15,986 | 130 to 132 | 126 |
| after a 20 token prompt | 183 (8 tokens; 140.4 over 40, q75) | 186 (199 tokens) |
| the process in all, 15,986 tokens and its reply | 4.3 s | 6.4 s |

At 4e7b462027 (the evening's push) the 15,986 tokens took 17.6 s and the tokens after them came at 40 a second; at the start of the evening 75.6 s. The outputs: the coder's first 40 picks are mlx-lm's in every build (40 of 40), the plain 30B's 23 of 40 as before; the 200 tokens after the 30B's prompt are f6dc58f9 with XO_QWEN_EXACT=1 (unchanged) and 6f8ba8f5 by default; the 235B from a 60 GB pool gives ee1891bc with XO_QWEN_EXACT=1 (q136).

What a batch (run_many) does now, each step measured on the 15,986 token prompt:

- 2,048 then 8,192 positions a batch, the ids in a buffer (qwembb): 13.9 s exact, 10.6 s with the products in matmul2d's relaxed precision (the default now; XO_QWEN_EXACT=1 for the exact forms); 16,384 a batch went over this session's 30 GB job limit.
- The attention fused (qwflash, after MLX's steel attention): a threadgroup of 32 rows of queries walks its key head's keys 256 at a time, the round's scores by one matmul2d into threadgroup memory as half, a running softmax (a row's four threads sharing max and sum), the values' product added into a cooperative tensor in the threads' registers, stored once. No scores are kept: whole, they were 2.1 GB a layer's batch and five passes over them. 8.9 s with scores, keys and values as half and two products; 7.6 s fused; 5.6 s with the softmax 4 scores at a time. Its parts at 16,000 keys (q133): the scores' product 121 ms, the softmax 95, the values' product 117 of 369 a batch of 2,048.
- The dense and expert products on half operands (qwdeqh, qwxdeqh, qwxmmh; the inputs copied to half): 6.3 s.
- matmul2d's tile: 64 positions by 128 rows a threadgroup of four SIMD groups is 1.9 times a 32 by 64 tile (39.9 ms for 75.7 on the dense products, q118; 32 or more elements a thread fill its registers): the dense products, the experts' and the fused attention's (a round's 256 keys in one product): 3.8 s.
- Every layer's q, k, v, o and router kept unpacked as half (1.8 GB on the 30B), made at load with the kernels' first use (prepare: a process's first batch took a quarter of a second more than its work): 2.94 s; the 3,008 token prompt 0.40 s for 0.66.
- The picks' places by a table of which position picked which expert and counts a block of 64 positions (qwxhas, qwxblk, qwxrun, qwxplace2): 54 ms a batch of 2,048 to under 3.

The step:

- Past 256 keys its attention is the fused kernel a segment of 512 keys a threadgroup (qwflseg), the segments joined by their maxima and sums (qwflmerge), on half copies of the keys and values that the cache's writers keep (k16, v16; a loaded or copied conversation's are caught up by qwmir): 102 tokens a second after 15,986 tokens for 40.
- Its runs fused (a run costs about 10 us whatever it does): q, k and v in one (qwlin3), the queries', keys' and values' heads in one (qwqkv), the residual's add and the norm after it in one (qwaddrms), the router's softmax inside qwxdown8: 16 runs a layer to 11, the same arithmetic. 186 to 190 tokens a second after a short prompt for 167, 126 after 15,986 tokens.

The server (q137 to q141, the coder, 3 slots): a request the size of Claude Code's (7,207 prompt tokens with 12 tools) in 1.8 s where the evening's build took 49 s for 12,152; the same with 14 tools 0.5 s (7,010 tokens from the first, copied to a free slot); a second turn with a tool call 0.4 s; after a restart with a cache directory the first request 0.2 s. A kept conversation under 256 positions is given up before a long one (serve.xo's victim): a client's one line side requests took the long prompts' places under least recently used alone.

Tried and dropped tonight: a block kernel after MLX's steel form (5.5 times slower than a dot a row, q83); matmul2d at 32 positions a batch (no gain, q84); the attention's two products with the scores kept (8.9 s at best); every key head's product in one run (no change, q99); the output tile in threadgroup memory (the values' product 229 ms for 117); the softmax's exp in half (a token changed, no gain) and by exp2 (no gain); the scores read once (wrong for a thread with no key in range, and slower); matmul2d for the step's attention (9.6 tokens a second, q98); making the scratch buffers' pages at load (no gain, more memory, q130).

Memory: the half copies of the cache add 0.098 MB a position to 0.197 (a slot of 32,768 positions 9.7 GB on the 30B), the kept matrices 1.8 GB, the batch's buffers about 5 GB at 8,192 positions a batch.

### Later the same night (q143 to q161)

- The experts streamed in behind the first prompt (preload_start, stream_need; xg_fread_mark, xg_fread_chain, xg_fread_chain_wait): a pool with a slot for every expert queues its reads a layer a stage and runs them in order while the kept matrices are made and the prompt's batch starts, a layer's experts entering the table when the batch reaches it. The coder (q147, the files in the file cache): the load 0.83 to 0.91 s for 2.5 (mlx-lm 1.25); the whole process for 15,986 prompt tokens and 99 more 4.72 s for 6.4 (mlx-lm 4.3 with 10 tokens; ours spends 0.79 s on its 99); for 3,008 tokens 2.24 s for 3.63 (mlx-lm 1.94). The prompt's own time now holds what is left of the reads (3,008 tokens 0.68 s for 0.40; 15,986 2.96 for 2.93). XO_QWEN_STREAM=0 reads every expert first. The server (q160, q161, 2 slots): ready in 1.0 to 1.4 s for 2.3 to 2.5, its first 7,207 token request 2.5 s for 1.7, the same answers and the same peak (27,669 MB for 27,651). With 3 slots of 8,600 positions the streamed server's job peaked at 30,742 MB where q141's did at 29,717 (q159, over this session's 30 GB limit; not explained).
- The step's norms inside their readers in the default mode (qwlin3n, qwlinadd, qwgaten, qwxmlp8n: a row's SIMD group sums the squares of the residual as it reads it): 11 runs a layer to 9, 189.0 tokens a second for 186.7 on the plain 30B, the same 200 tokens (6f8ba8f5) (q151). XO_QWEN_FOLD=0 for the separate norms.
- The step's fused attention a segment of 256 keys under 6,144 keys held, 512 from there (q146: at 3,008 keys 160.4 tokens a second with 256, 152.5 with 512; at 15,986 keys 118.4 and 126.4).
- The step's time a kernel a layer, each alone (q152, the plain 30B): the experts' gate and up 35 us, their down 22, q, k and v 14, the output projection 12, the router 7, the attention 11, the heads 5, the rank 5: the 4 bit weights read at about 350 GB a second.

Tried and dropped: the router and its rank in one threadgroup (slower, q143); the experts' rows a thread each (45 tokens a second, q145); picks under a share of the router's weight left out (0.05: no gain; 0.1: 215 tokens a second and other tokens, q153); the step's attention with the keys the long side so that every element is a head's (128.5 tokens a second for 126.6 at 15,986 keys, q156); values skipped for segments without weight (none of 252 segments under e^-12 of every head's maximum at 16,000 keys, about half under e^-8, q158). At 15,986 keys the step without the scores' product runs at 141.7 tokens a second and without the values' at 138.7 for 127.2 (q155): past 3,000 keys a step's time grows 0.125 ms a 1,000 keys, the keys and values read at about 770 GB a second.

### The cache as half alone (q162 to q165)

In the default mode the conversations' keys and values are kept as half only (Qw.h16; XO_QWEN_KV16=0 or XO_QWEN_EXACT keep the float32 rows as before): the writers leave the float32 rows unwritten, every attention reads the half rows (the fused kernels past 256 keys, qwscores16 and qwattend16 up to there: the fused segment and merge at short contexts were 166.6 tokens a second for 188.0, q163), and the server's files, copies and loads are of half rows (a file's key differs from a float32 file's). A position is 0.098 MB for 0.295 on the 30B: a slot of 32,768 positions 3.2 GB for 9.7. Measured: the CLI's job with 20,000 positions 24,578 MB for 27,650; the server with 3 slots of 8,600 positions 24,579 MB for 29,717 (q141) with the same answers, a copied prefix and a file loaded after a restart among them (q165). The plain 30B's 200 tokens are the same as with float32 rows (6f8ba8f5) at 188.0 tokens a second (188.3), the coder's 40 picks mlx-lm's, its 99 tokens after 3,008 and 15,994 prompt tokens the same (f1b7ca88, cd6b51d5) at 160.2 and 127.0 a second (q164).

### The 235B's prompt by batches (q166 to q169)

Qwen3-235B-A22B from a 48 GB pool, the default mode, a 2,008 token prompt (no mlx-lm row: its run on this model was not tried, see the note at the end): 30.6 s (the GPU 21.4, 92 GB of experts read in 8.1) where the experts' products ran by the kernels a row a SIMD group, since a layer's 128 experts unpacked are 9.7 GB as float32 and the batch form asked for 3 GB at most. Unpacked a group at a time (xgrp: 32 experts on the 235B, all 128 at once on the 30B as before; qwxdeq, qwxdeqh and the qwxmm kernels take the group's first expert) the same prompt takes 14.0 s (the GPU 5.3, the reads 8.5) with the same 40 tokens after it; the job's peak 56.3 GB for 51.2. A token at a time at the pool's 14 a second it was 143 s. After the prompt the tokens come at 6.8 a second with 91 experts read in a token, the exact picks' rate from this pool: giving the pool the most picked experts after the batch (rewarm, q169) changed nothing (6.5) and is not kept.

### The experts read where the files are mapped (q170 to q173)

A model whose experts all fit (up to 24 GB of them, no XO_QWEN_XMB) has no pool: the kernels read an expert's rows in the layer's nine tensors as the model's files hold them, mapped (Qw.mapx; the pool's 22 buffer places carry the nine, a slot size of 0 tells the kernels; XO_QWEN_MAP=0 for the pool). Nothing is copied at load and the experts' pages are the file cache's. The same tokens in both modes (the plain 30B f6dc58f9 exact and 6f8ba8f5 by default, the coder's 40 picks mlx-lm's, q171).

Qwen3-Coder-30B-A3B against mlx-lm 0.32.2, a new process each run, the same token ids, the files in the file cache (q170 for mlx-lm and the streamed pool, q172 mapped):

| | mlx-lm | the pool, streamed | mapped |
|---|---|---|---|
| the model loaded | 1.23 to 1.27 s | 0.93 to 1.12 s | 1.24 to 1.25 s (1.15 of it the kept matrices and the kernels' first use of the mapped tensors) |
| 20 prompt tokens read | 0.08 s | 0.95 s (the reads still going) | 0.10 s |
| 3,008 | 0.37 to 0.40 s | 0.91 to 0.96 s | 0.40 s |
| 12,008 | 1.82 s | 2.02 s | 1.99 s |
| 15,986 | 2.72 to 2.75 s | 2.96 s | 2.95 s |
| loaded and 3,008 tokens read | 1.60 s | 1.87 s | 1.64 s |
| loaded and 15,986 read | 3.99 s | 4.09 s | 4.19 s |
| tokens a second after 20 tokens | 185 (8 tokens) | 185 (199) | 186 (199) |
| after 3,008 | 160 to 161 (10) | 160 to 162 (99) | 159 to 160 (99) |
| after 12,008 | 139 (10) | 137 to 138 (99) | 136 (99) |
| after 15,986 | 130 to 132 (10) | 128 (99) | 119 (99; its first token 58 to 60 ms, 127 to 128 in q164's and q167's runs of the pool) |
| peak memory | 18.1 to 19.4 GB (mlx-lm's own figure) | 24.6 GB (the job's processes, 20,000 positions held) | 8.8 GB of the job's own, 15.9 GB with the mapped pages the GPU holds (q171) |

The server with 3 slots of 8,600 positions (q173): ready in 1.6 s, the same answers, the job's own memory 9.4 GB where the pool's was 24.6 and the float32 cache's before it 29.7.

### The batch's buffers from a pool smaller than the model (q177 to q179)

The 235B from a 60 GB pool on the build above (q177): the 200 tokens as before (ee1891bc exact; 13.4 a second by default, 26.4 with soft picks over 0.3), but the job's peak 67.6 GB for 62.5 (q136) and the free memory down to 14 GB, where the run's watchdog stopped it at its end: the batch's buffers at 8,192 positions and the experts' unpacking by 32 are 5 GB on the 235B. From a pool smaller than the model a batch is now 2,048 positions and the experts are unpacked 1.3 GB at a time (16 on the 235B). q178: the peak 63.5 GB, 17 GB free, 14.1 tokens a second exact (ee1891bc), 13.6 by default, 26.6 with soft picks (194 of 200 of the exact picks). q179: the 2,008 token prompt from a 48 GB pool 12.8 s (the GPU 4.5, the reads 8.1), the same 40 tokens, the peak 51.2 GB for 56.3.

### The positions a batch, and the server's pieces (q183 to q186)

The coder's prompts by the positions a batch (XO_QWEN_BATCH, q185; a batch unpacks its layers' picked experts once, 45 ms a batch of the 30B's): 12,008 tokens 2.85 s at 1,024 a batch, 2.30 at 2,048, 2.06 at 4,096, 1.98 at 8,192; 15,986 tokens 4.18, 3.42, 3.09 and 2.95 s; the same tokens after each. The server handed a prompt to the model 2,048 positions at a time: its pieces are now 8,192 (main.xo's default), and a 12,152 token request with 12 tools runs in 2.07 s for 2.45 (2.5 s for 2.9 with its 0.3 s of saving the cache file; q186 for q180, 3 slots of 32,768 positions, 16.4 GB of the job's own memory).

The plain 30B's 200 tokens under the switches (q183, q184): 6f8ba8f5 by default and with XO_QWEN_SOFT=1, XO_QWEN_CHUNK=0, XO_QWEN_MAP=0, XO_QWEN_KV16=0, XO_QWEN_HALF=0, XO_QWEN_PRELOAD=0 and 300 positions; 2700e0a8 with XO_QWEN_FLASH=0, XO_QWEN_HMLP=0 or XO_QWEN_SPEC=4 (other roundings: a verify is a batch, whose arithmetic is not the step's in the default mode); f6dc58f9 with XO_QWEN_EXACT=1, with XO_QWEN_SPEC=4 too. XO_QWEN_PRELOAD=0 with mapped experts filled the table a pick at a time (116 tokens a second): mapped, the table is whole from the start (189).

### The 235B's longer prompt, and products from the 4 bit weights (q187, q189)

Qwen3-235B-A22B from a 48 GB pool, an 8,008 token prompt (q189): 24.3 s at 2,048 positions a batch (the GPU 12.9, 139 GB of experts read in 10.8), 19.2 s with XO_QWEN_BATCH=8192 (the GPU 10.8, 92 GB read in 8.2), the same 40 tokens after; the job's peak 56.3 GB with the larger batch's buffers. Beside a pool XO_QWEN_BATCH now sizes the batch's buffers up to 8,192 positions (qw_batch_positions); the default stays 2,048.

Tried and not kept (q187): the batch's expert products straight from the 4 bit weights, after MLX's quantized block loaders (qwxmmq: 64 picks by 128 rows a threadgroup, 64 columns a step, the step's inputs copied and its weights unpacked to half in threadgroup memory, the products added in the registers). The same tokens, and slower than unpacking a layer's experts and qwxmmh: the coder's 3,008 token prompt 428 ms for 403, 12,008 tokens 2.20 s for 1.99, 15,986 tokens 3.26 s for 2.95.

### Correction: memory against mlx-lm, measured one way (q192)

The table above set 8.8 GB "of the job's own" and 15.9 GB "with the mapped pages" beside mlx-lm's 18.1 to 19.4 GB. Those were three figures of three kinds from different runs (the job monitor's samples of q172 and of q171's short prompts, and mlx-lm's own counter), and the first leaves the model out. Measured the same way, `/usr/bin/time -l`'s peak memory footprint, the coder, 100 tokens (q192):

| | 20 token prompt | 15,986 token prompt |
|---|---|---|
| mlx-lm | 16.6 GB | 19.8 GB |
| qwen.xo, mapped experts (20,000 positions held) | 8.6 GB | 8.6 GB |
| qwen.xo, the pool (XO_QWEN_MAP=0) | 23.7 GB | 23.7 GB |

The footprint does not count pages of mapped files. mlx-lm's 19.8 GB holds its copy of the weights; qwen.xo's 8.6 GB holds none, its 16.4 GB of weights being the file cache's pages of the model's files, which must stay in memory while it runs. What has to stay resident is therefore about 25 GB for qwen.xo (8.6 and 16.4) against 19.8 GB for mlx-lm: more, not less. Where qwen.xo is lower is the sum with the file cache: mlx-lm's weights are in memory twice until the cache's copy is given up (19.8 and up to 17 GB), qwen.xo's once. The 8.6 GB is the batch's buffers at 8,192 positions (about 5 GB), the kept matrices (1.8 GB) and the cache of 20,000 positions (2 GB).

### Under mlx-lm's memory (q193 to q209)

After the correction above (about 25 GB resident against mlx-lm's 19.8), what qwen.xo holds beside the mapped weights is made as it is needed. Qwen3-Coder-30B-A3B, `/usr/bin/time -l` peak memory footprint for both, a new process, 100 tokens after the prompt, XO_QWEN_POS=32768; qwen.xo's figure is its footprint and, in brackets, with the 16.02 GiB of the model's files it maps (which must stay resident and are not in a footprint):

| prompt tokens | mlx-lm (q192, q200) | qwen.xo (q209) | the prompt read: mlx-lm, qwen.xo before (q172), now |
|---|---|---|---|
| 20 to 28 | 16.6 GiB | 0.41 GiB (16.43) | 0.08 s, 0.10 s, 0.13 s |
| 3,008 | 17.56 GiB | 1.45 GiB (17.47) | 0.37 to 0.42 s, 0.40 s, 0.45 s |
| 12,008 | 19.14 GiB | 2.86 GiB (18.88) | 1.82 to 1.86 s, 1.99 s, 2.13 s |
| 15,986 | 19.8 GiB | 3.26 GiB (19.28) | 2.72 to 2.75 s, 2.95 s, 3.25 s |

With the pool in place of the mapped files (XO_QWEN_MAP=0), where the footprint holds everything, the 15,986 token run is 18.44 GiB. Generation is as before (186, 159, 131 and 124 tokens a second after the four prompts). The same tokens as before for the plain 30B (6f8ba8f5; f6dc58f9 exact), the coder's 40 picks mlx-lm's, its 3,008 and 12,008 token runs' 100 tokens the same; the 15,986 token run's differ after the half rows below.

What changed, with the footprint of the 15,986 token run (20,000 positions held at first) after each:

- 8.56 GiB before.
- 6.88: every layer's dense matrices are no longer kept unpacked (1.8 GB): the layers share one layer's worth, unpacked a layer a batch. The same products; the prompts' times the same (q194). XO_QWEN_KEEP=1 keeps them.
- 4.35: the batch's buffers are made when a batch first needs them, for its positions (batch_room; 64 to 1,024 by doubling, then by 1,024), not for 8,192 positions at load; the buffers of half values are half the size; the scores of the two product attention (1.3 GB) are made only without the half cache; the experts are unpacked 32 at a time (qwxacthg: the activation only for a group's picks).
- 4.16: the cache of keys and values starts at 256 positions and grows (kv_room): to a prompt's length and 512 more (a sixteenth past 8,192 positions), an eighth at a time in a reply, each conversation's rows copied to the new stride a layer at a time. Made whole, 3 conversations of 32,768 positions were 9.6 GB before a token was read.
- 3.73: the picks' gate, up and down rows as half (qwxmmh2, qwxacthg2, qwxscatterh: 114 KB a position of a batch's 253 were these as float32; XO_QWEN_XHALF=0).
- 3.26: 6,144 positions a batch by default (XO_QWEN_BATCH=8192 for the batch before: 3.12 s and 3.63 GiB at 15,986 tokens, over mlx-lm at 12,008), and the experts' pass as gate and up a group, one activation, then down two groups at a time in the same room (an activation a group launched a thread a pick's value each time).

The cost is in the prompt read, 8 to 10% (the table's last column): about half of it the buffers being made inside the first prompt of a process, the rest the smaller batch and the grouped unpack. The server with 3 slots and 32,768 positions allowed (q208): the same answers, a 12,152 token request 2.9 s for 2.5, later turns 0.3 to 0.5 s, the job's sampled peak 8.5 GB for 16.4 (q186).

### Note: mlx-lm on the 235B is untested

The sections above have no mlx-lm row for Qwen3-235B-A22B, and an earlier wording said mlx-lm cannot hold it on this Mac. That was not measured. What is known: the 4 bit model's weights are 132 GB and the Mac has 96 GB, and stock mlx-lm keeps a model's weights in memory; whether it fails, or runs from swap and compressed memory at some rate, was never run here. The mlx-moe project (github.com/mu-hashmi/mlx-moe) loads a mixture of experts' experts by need on MLX, so MLX can be made to run such a model in less memory than its size; it was not measured here either.

### Correction: the mlx-lm version

The sections above named the reference "mlx-lm 0.32.4". The installed mlx-lm is 0.32.2 (`mlx_lm.__version__`), running on MLX 0.32.4 (`mlx.core.__version__`); the text now says 0.32.2. The measurements are unchanged.
