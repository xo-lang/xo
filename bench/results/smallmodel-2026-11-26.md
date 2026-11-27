# Two small models on one fixed task set (task #1005, 2026-11-26)

Which model that fits whole in memory is the better base for local agent work on this machine: Inkling 2 Mini
(Thinking Machines, 26.4B parameters, a mixture of experts with a looped core) or Qwen3.8-27B. Both as unsloth's
UD-Q4_K_M GGUF (15 GB each) in llama.cpp's llama-server at commit fa9f928f25, the Mac Studio (96 GB), one model
at a time under bench/qwen-lowbit/guard.sh. The tasks, the settings and the scorer are bench/smallmodel's,
committed before any model ran (00f976f8fa; the settings changed once before any score was read, 52381bf466):
47 tasks, each model's own chat template at its default reasoning, temperature 0, at most 4,096 new tokens, the
reply scored without its thinking.

| | Inkling 2 Mini | Qwen3.8-27B |
|---|---|---|
| code (12; run against tests) | 11 | 11 |
| qa (20; strict) | 15 | 18 |
| doc (7; an answer from a long document) | 7 | 7 |
| tool (8; one tool call as JSON) | 5 | 8 |
| **total of 47 (strict, the headline)** | **38** | **44** |
| total of 47, "value correct" (`--lenient`) | 43 | 46 |
| completion tokens for the 47 tasks | 15,323 | 15,761 |
| characters of thinking | 40,464 | 47,280 |
| seconds for the 47 tasks | 341 | 351 |
| replies cut at the token limit | 0 | 0 |
| peak memory of the server | 18.6 GB | 16.4 GB |

Two more columns, each defined and committed before its run:

| | Inkling 2 Mini | Qwen3.8-27B |
|---|---|---|
| the makers' recommended sampling, strict, seeds 1 / 2 / 3 (`--recommended`, 05faf5633d) | 39 / 37 / 40: mean 38.7 | 44 / 43 / 44: mean 43.7 |
| the same, "value correct" | 43 / 42 / 44: mean 43.0 | 46 / 44 / 45: mean 45.0 |
| replies cut at 8,192 new tokens, any seed | 0 | 0 |
| the 8 tool tasks through the model's own tool format (`--native-tools`, 149b0727a2), greedy | 3 | 5 |

The recommended sampling is each maker's own: Inkling temperature 1.0, top_p 1.0, top_k 0 (its
generation_config.json and unsloth's "Recommended Settings"; the upstream card names none); Qwen temperature 1.0,
top_p 0.95, top_k 20, no penalties (its README, "Best Practices", thinking mode). It moves neither model by
more than a task or two from its greedy score, and the gap between them stays about 5 strict and 2 "value
correct". In the native tool format (the tools in the template, the user turn the request alone, so without the
prompt's "You can call exactly one tool") both models often look first (`ls`, read the file) where the task
wants the one direct call: that column measures how directly a model acts when not told to, and the
plain-prompt row above stays the headline for tool calls.

What the difference is made of:
- qa: every strict qa failure of both models is the right value with a unit or a separator ("205 minutes",
  "720°", "1,679,616") where the task says "the final answer only". Inkling did it five times, Qwen twice.
  Under `--lenient` (added after Inkling's score was seen and before any Qwen reply was read, 7f201d2153) both
  have 20 of 20: the two models know the same answers, Qwen follows the format more often.
- tool: Inkling's three failures are one empty reply, a `read_file` where the request named the edit to make,
  and a `run_command` for "Deploy it." where the task wants a question back. Qwen made all eight calls.
- code: both fail the same task (code-10) and pass the other eleven.

Reading it: on knowledge and code the two are level on this set; Qwen is ahead on doing exactly what the
instruction says (answer format, which tool), which is what an agent harness leans on. The set is 47 tasks: a
difference of 6 strict (3 under the second column) is a direction, not a ranking, and a second quantisation or
seed could move a task or two.

Speed, in the lead's reserved window of 16:00 (rows 16:03 to 16:05, an empty Mac; llama.cpp mainline fa9f928f25,
a fresh server a row, one warm-up request, then the timed request of task doc-01; the server's own timings; a
system indexer, spotlightknowledged, ran at 62% to 100% of a CPU through every row, a confound on all of them):

| | Inkling 2 Mini | Qwen3.8-27B |
|---|---|---|
| prompt read, tokens a second (2,782 and 2,979 prompt tokens) | 1,091 (void) / 1,095 / 1,095 | 929 / 929 (void) / 930 |
| generation, tokens a second (82 and 48 tokens, then the model stopped) | 45.6 (void) / 45.7 / 45.9 | 47.0 / 47.1 (void) / 47.1 |
| server resident size | 16.6 to 16.8 GiB | 17.1 to 17.3 GiB |

("void": other processes used more than 200% of a CPU during the row; its number is shown, not claimed.) In
mainline llama.cpp the two generate at the same speed and Inkling reads a prompt about 18% faster. The
generations are short; a second window measures 300 generated tokens and other runtimes.

Speed across runtimes, in the lead's reserved window of 18:00 (rows 18:03:45 to 18:09:40, an empty Mac, one model
at a time, each runtime's own timings; spotlightknowledged at 0% in every row). The runtimes: llama.cpp
mainline fa9f928f25; unsloth's llama.cpp tree built from source (cb526615e7: their base b12649 with their 43
pinned changes merged by their CI's procedure), both on the same UD-Q4_K_M files; mlx-vlm 0.8.1 on
mlx-community's 4-bit Qwen3.8-27B; and the Xo engine of main 03b30432d8 on its own build of Inkling (oQ4e,
another quantisation, so not the same weights as the llama.cpp rows). Inkling has no MLX row: neither MLX build
of it loads in mlx-vlm 0.8.1.

Task doc-01 (2,782 prompt tokens for Inkling, 2,979 for Qwen), three rounds unless said:

| runtime, model | prompt read, tokens a second | generation, tokens a second |
|---|---|---|
| llama.cpp mainline, Inkling | 1,088 / 1,093 / 1,094 | 45.5 / 45.3 / 45.7 (82 tokens) |
| unsloth's tree, Inkling | 1,231 / 1,236 / 1,234 | 39.3 / 39.4 / 38.7 (82 tokens) |
| mlx-vlm, Qwen | 1,535 / 1,796 / 1,797 | 53.2 / 53.2 / 53.2 (81 tokens; peak 19.1 GB) |
| llama.cpp mainline, Qwen (one row) | 930 | 46.8 (48 tokens) |
| unsloth's tree, Qwen (one row) | 929 | 46.7 (48 tokens) |
| Xo engine, Inkling: ALL VOID (see below) | 108 (2,782 tokens in 25.77 s, each round) | 41.8 / 41.9 / 41.9 (300 tokens) |

A short prompt (27 tokens for Inkling, 64 for Qwen), 300 tokens generated, one row each:

| runtime, model | generation, tokens a second |
|---|---|
| mlx-vlm, Qwen | 53.3 |
| Xo engine, Inkling: VOID (see below) | 50.5 |
| llama.cpp mainline, Qwen | 47.6 |
| llama.cpp mainline, Inkling: void (other processes at 225% of a CPU) | 46.3 |
| unsloth's tree, Inkling | 38.9 |

The Xo engine's four rows are void by the timing rule (a row counts only when the run's peak resident size is at
least 95% of its footprint, gotcha gpu-weights-not-resident.md): 14.8 GiB resident against a footprint of
16,877 MB (15.7 GiB), 94%, in every one of them; its second doc-01 round also ran beside other processes at 272%
of a CPU. The guard did not mark them, because the engine printed its footprint inside a line and the guard
found no figure; since this change a run without a figure is marked, the figure is found anywhere in a line, and
the engine prints the line the guard reads. Their numbers are shown, not claimed, and are run again in the
next window.

What the valid rows say: unsloth's tree reads a prompt 13% faster than mainline and generates 14% slower on
this Mac with Inkling, and is the same as mainline with Qwen; Qwen in MLX generates 12% to 14% faster than in
llama.cpp and reads a prompt nearly twice as fast.

### The 21:30 window: Inkling in the three runtimes (2026-11-26, 21:30:05 to 21:34:21)

A reserved window (the lead's, schedules paused), the Mac otherwise empty, Inkling only (the owner stopped the
Qwen work at 21:21, xw decision #482). The Xo engine is main 2d29867f5a with the guard's two vmmap samples
(`XO_INK_HOLD_MS`); mlx-lm is pull request 2086 (e2b5bbd3bd) in its own environment (mlx 0.32.5, mlx-metal
0.32.5, transformers 5.24.1, tokenizers 0.23.3, safetensors 0.8.0, numpy 2.5.5); llama.cpp mainline fa9f928f25.
Marks as logged.

Task doc-01 (2,782 prompt tokens):

| runtime | prompt read, tokens a second | generation, tokens a second |
|---|---|---|
| llama.cpp (one row) | 1,069 | 45.0 (82 tokens) |
| mlx-lm PR 2086, three rounds (the first void: others at 205% of a CPU) | 2,528 (void) / 3,359 / 3,364 | 43.3 (void) / 44.5 / 43.9 (82 tokens; peak 20.4 GB) |
| Xo engine 2d29867f5a, three rounds | 246 (2,782 tokens in 11,304 / 11,296 / 11,300 ms) | 44.3 / 44.2 / 44.2 (300 tokens; footprint 16,879 MB) |

The short prompt (27 tokens), 300 tokens generated: the Xo engine 51.7, mlx-lm 42.95. llama.cpp at 32,908 tokens
of context once more: read 710, generation 41.8 (the first look gave 709 and 41.9).

The Xo engine's rows have no void mark, the first of the day that count: its generation is level with the
other two at this length (44.2 against 45.0 and 44.5) and ahead on the short prompt; its read is 14 times
slower than mlx-lm's. [inkling-gap-2026-11-26.md](inkling-gap-2026-11-26.md) tracks the rows against the
owner's target.

### The 22:28 window: the Xo engine after task #1020 at every length (2026-11-26, 22:27:49 to 22:53:46)

A reserved window (the lead's, schedules paused, to 23:50), Inkling only. The Xo engine is main 2c24372091 (a
batch's products and attention through matmul2d, the read 512 positions a batch), every row a fresh process
through main's guard.sh (d99b1eb52d: two vmmap samples, the other processes' three busiest named on a void
row); mlx-lm and llama.cpp as in the 21:30 window. 300 tokens generated. A void row was run again in the same
window; both runs are listed. The prompts at 65,788 and 131,548 tokens are doc-01's document 24 and 48 times
(the ids of the 16,468 prompt with its document span repeated: the same counts the competitors' tokenizers
give).

| runtime | context, tokens | prompt read | generation, tokens a second | memory |
|---|---|---|---|---|
| Xo engine | 27 (short) | | 51.3 (void: others at 234%) / 51.4 | footprint 17,517 MB |
| llama.cpp | 27 (short) | | 46.3 | rss 16.3 GiB |
| Xo engine, three rounds | 2,782 | 2,812 / 2,817 (void: 232%) / 2,804 ms: 989 to 992 tokens a second | 43.9 / 44.0 (void) / 43.9 | footprint 17,519 MB |
| Xo engine, two rows | 16,468 | 18,337 / 18,350 ms: 898 | 33.1 / 33.1 | footprint 19,664 MB |
| Xo engine, two rows | 32,908 | 41,316 / 41,314 (void: 320%) ms: 796 | 24.8 / 24.7 (void) | footprint 19,662 MB |
| Xo engine | 65,788 | 98,630 (void: 222%) / 98,585 ms: 667 | 15.8 (void) / 15.8 | footprint 21,979 MB |
| mlx-lm PR 2086 | 65,788 | 2,288 | 40.7 | peak 22.6 GB |
| mlx-lm PR 2086 | 131,548 | 1,616 (void: 224%) / 1,613 | 35.5 (void) / 35.5 | peak 24.9 GB |
| Xo engine | 131,548 | 273,848 (void: 261%) / 273,813 (void: 267%) ms: 480 | 8.85 (void) / 8.87 (void) | footprint 26,706 MB |

The void rows' other processes, as the guard names them: corespotlightd, git and a Claude session, Activity
Monitor, mediaanalysisd, and `top`, which is the job scheduler's own sampling (heavyd; task #1024). The Xo
engine has no row without a mark at 131,548 tokens; its two void rows agree to 0.02%.

Against the morning's engine the read is about four times faster at every length and 3.4 to 3.6 times behind
mlx-lm (it was 14 to 17 times). Generation is ahead on the short prompt (51.4 against 46.3 and mlx-lm's 42.95),
level at 2,782 tokens (43.9 against 45.0 and 44.5), and falls with the context: 33.1 at 16,468 tokens (43.3),
24.8 at 32,908 (42.6), 15.8 at 65,788 (40.7), 8.9 at 131,548 (35.5). Task #1012's stage 7 is the answer to
that fall; its rows are in [inkling-gap-2026-11-26.md](inkling-gap-2026-11-26.md) when a window has measured
them.

### The 23:20 window: the Xo engine with task #1012's generation at long context (2026-11-26, 23:20 to 23:42:17)

A reserved window (the lead's, schedules paused), the Xo engine only: main 6cb77b3b95 (one position's
attention through matmul2d, the relative term a kernel of its own, a long row's softmax by chunk), and beside
it at 5,113 and 16,468 tokens the engine before it (2c24372091), alternating. Every row a fresh process through
main's guard.sh, 300 tokens generated. The 300 tokens equal 2c24372091's at every length.

| engine | context, tokens | prompt read | generation, tokens a second | footprint |
|---|---|---|---|---|
| 6cb77b3b95, two rows | 27 (short) | | 51.5 / 51.4 | 17,515 MB |
| 6cb77b3b95, three rounds | 2,782 | 2,651 / 2,642 / 2,645 ms: 1,049 to 1,053 tokens a second | 46.5 / 46.5 / 46.5 | 17,519 MB |
| 6cb77b3b95 | 5,113 | 4,870 / 4,872 ms | 45.0 / 44.9 | 19,664 MB |
| 2c24372091 | 5,113 | 5,192 / 5,186 ms | 41.5 / 41.6 | 19,661 MB |
| 6cb77b3b95 | 16,468 | 17,235 / 17,260 ms: 955 | 41.8 / 41.7 | 19,664 MB |
| 2c24372091 | 16,468 | 18,339 (void: others at 311%) / 18,351 ms | 33.1 (void) / 33.1 | 19,663 MB |
| 6cb77b3b95 | 32,908 | 39,195 (void: 228%) / 39,214 ms: 839 | 39.6 (void) / 39.5 | 19,665 MB |
| 6cb77b3b95 | 65,788 | 93,873 (void: 248%) / 93,863 ms: 701 | 36.1 (void) / 36.1 | 21,992 MB |
| 6cb77b3b95 | 131,548 | 265,909 (void: 290%) / 265,774 (void: 295%) ms: 495 | 30.2 (void) / 30.2 (void) | 26,716 MB |

At 131,548 tokens the Xo engine still has no row without a mark: four rows of two engines over two windows were
all void for other processes' CPU (corespotlightd each time); a row there takes five minutes. The two of this
window agree to 0.06%.

Rerun on 2026-11-27, 00:09 to 00:19, the build of main 2994d522d2, after `~/xo-ai` was excluded from Spotlight
(owner, decision #486): both rows void again. Row 1: read 266,470 ms, 30.17 tokens a second, footprint 26,718 MB,
other processes at 581% CPU (busiest corespotlightd, spotlightknowledged.updater, BiomeAgent). Row 2: 266,598 ms,
30.22 tokens a second, 26,709 MB, others at 305% (corespotlightd, WindowServer, an agent's claude). The two agree
within 0.2% (read 494 tokens a second, generation 30.2) though the other processes' CPU differed by half; the
exclusion did not quiet the indexer. Six void rows of this engine at this length now lie within 0.3% of each
other.

Generation no longer falls away with the context: 46.5 at 2,782 tokens (llama.cpp 45.0, mlx-lm 44.5: ahead),
41.8 at 16,468 (33.1 before; llama.cpp 43.3), 39.5 at 32,908 (24.8; mlx-lm 42.6), 36.1 at 65,788 (15.8; mlx-lm
40.7), 30.2 at 131,548 (8.9; mlx-lm 35.5). The read is 3% to 6% faster than 2c24372091's.

### The 02:39 window: the Xo engine with the fused kernels as the default, the competitors on the same shapes (2026-11-27, 02:39:09 to 03:03:44)

A reserved window (the lead's schedules paused, no other agent's runs). The Xo engine is the build of main
b448ccc122 (task #1030: `XO_INK_FUSE` 7 by default, fewer dispatches a token with every sum in its old order),
float32, default settings; beside it at 5,113 and 16,468 tokens the same binary with `XO_INK_FUSE=0`,
alternating. llama.cpp (Q4_K_M) and mlx-lm (pull request 2086, 4-bit) ran on the same prompts in the same
window, one row each. 300 tokens generated (the competitors stop at 82 on the 2,782-token task); every row a
fresh process through bench/qwen-lowbit/guard.sh, one model at a time. A row is void when other processes went
over 200% of a CPU at a sample.

| engine | context, tokens | prompt read | generation, tokens a second | memory |
|---|---|---|---|---|
| Xo b448ccc122, two rows | 27 (short) | | 57.5 / 57.6 (void: others at 279%) | footprint 17,520 MB |
| llama.cpp | 27 | | 46.2 | rss 16.3 GiB |
| mlx-lm | 27 | | 42.1 | peak 17.4 GB |
| Xo b448ccc122, three rounds | 2,782 | 2,655 / 2,653 / 2,656 ms: 1,047 to 1,049 tokens a second | 51.8 / 51.7 / 51.8 | 17,518 MB |
| llama.cpp | 2,782 | 1,061 tokens a second | 45.5 | rss 16.8 GiB |
| mlx-lm | 2,782 | 2,783 | 44.8 | peak 20.4 GB |
| Xo b448ccc122 | 5,113 | 4,880 / 4,881 ms | 49.7 / 49.5 | 19,664 MB |
| Xo b448ccc122, `XO_INK_FUSE=0` | 5,113 | 4,876 / 4,881 ms | 45.0 / 45.0 | 19,664 MB |
| Xo b448ccc122 | 16,468 | 17,291 (void: 221%) / 17,291 ms: 952 | 45.8 (void) / 45.8 | 19,664 MB |
| Xo b448ccc122, `XO_INK_FUSE=0` | 16,468 | 17,271 (void: 251%) / 17,286 ms | 41.8 (void) / 41.7 | 19,665 MB |
| llama.cpp | 16,468 | 891 | 43.6 | rss 18.2 GiB |
| mlx-lm | 16,468 | 3,233 | 43.6 | peak 21.0 GB |
| Xo b448ccc122 | 32,908 | 39,222 / 39,240 (void: 308%) ms: 839 | 43.2 / 43.2 (void) | 19,669 MB |
| llama.cpp | 32,908 | 710 | 42.1 | rss 19.0 GiB |
| mlx-lm | 32,908 | 2,909 | 42.6 | peak 21.5 GB |
| Xo b448ccc122 | 65,788 | 93,959 / 93,926 (void: 271%) ms: 700 | 39.2 / 39.2 (void) | 21,994 MB |
| llama.cpp | 65,788 | 498 | 38.7 | rss 22.1 GiB |
| mlx-lm: void (others at 249% at a sample; 6% and 1% around the request) | 65,788 | 2,312 | 40.8 | peak 22.6 GB |

The Xo engine's generation is ahead of both competitors at every length through 32,908 tokens (57.5 against
46.2 on the short prompt, 51.8 against 45.5 at 2,782, 45.8 against 43.6 at 16,468, 43.2 against 42.6 at 32,908)
and 4% behind mlx-lm at 65,788 (39.2 against 40.8; ahead of llama.cpp's 38.7). The fused kernels are 10% of
it: 49.6 against 45.0 at 5,113 tokens and 45.8 against 41.7 at 16,468 in the pair. The read is unchanged and
3.3 to 3.5 times behind mlx-lm from 16,468 tokens up (2.7 at 2,782 against this window's mlx-lm row, which
is slower than the 3,359 of 21:30). The void Xo rows agree with their twins within 0.3%; the busiest other processes were Spotlight's
(corespotlightd) each time and once mediaanalysisd. 131,548 tokens was left out (eleven minutes a row, void
six times so far).

Measurement rows in the same window, a branch that is not on main (xo-ai-h1 at 1b1615c85f, the switches of
[inkling-precision-2026-11-27.md](inkling-precision-2026-11-27.md) on b448ccc122; float32 stays the default):

| setting | context, tokens | prompt read | generation, tokens a second |
|---|---|---|---|
| `XO_INK_XH=31` (a batch's products with half operands) | 16,468 | 11,638 / 11,642 ms: 1,415 tokens a second | 45.8 / 45.8 |
| `XO_INK_KVH=2` (half caches, half tiles) | 65,788 | 92,473 / 92,483 ms | 42.0 / 42.0 |

With half caches the engine would pass mlx-lm at 65,788 tokens (42.0 against 40.8); with half operands the
read would be 2.3 times behind at 16,468 where float32 is 3.4.

### The 04:05 window: the Xo engine at main 8e6abcba8b (2026-11-27, 04:05:15 to 04:14:52)

A reserved window (the lead's schedules paused, no other agent's runs; it began when a cleanup job that had
started before the pause ended). The Xo engine alone, the build of main 8e6abcba8b, float32, default settings:
since the 02:39 window the read's lists of an expert's users a SIMD group an expert (2619e5a124), the batch
attention's values in tiles of 16 outputs (15ab688425), the read batch 1,024 positions (533c01b849), and
generation's long softmax a thread a key with the row's maximum and sum once a head (task #1031, `XO_INK_FUSE`
399 by default), every one of them the same output bits. 300 tokens generated; every row a fresh process
through bench/qwen-lowbit/guard.sh. The competitors were not rerun: their rows are the 02:39 window's.

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| Xo 8e6abcba8b, two rows | 27 (short) | | 59.4 / 59.4 | 18,040 MB |
| Xo 8e6abcba8b, three rounds | 2,782 | 2,225 / 2,226 / 2,226 ms: 1,250 tokens a second | 53.3 / 53.3 / 53.1 | 18,041 MB |
| Xo 8e6abcba8b | 5,113 | 4,111 (void: others at 252%) / 4,116 ms | 53.0 (void) / 53.0 | 20,186 MB |
| Xo 8e6abcba8b | 16,468 | 14,736 / 14,752 ms: 1,117 | 50.3 / 50.1 | 20,187 MB |
| Xo 8e6abcba8b | 32,908 | 34,211 / 34,208 ms: 962 | 47.1 / 47.1 | 20,186 MB |
| Xo 8e6abcba8b | 65,788 | 84,115 (void: 250%) / 84,113 ms: 782 | 42.4 (void) / 42.4 | 22,515 MB |

Against the 02:39 window's rows of main b448ccc122: generation 57.5 to 59.4 on the short prompt, 51.8 to 53.3
at 2,782 tokens, 49.6 to 53.0 at 5,113, 45.8 to 50.2 at 16,468, 43.2 to 47.1 at 32,908 and 39.2 to 42.4 at
65,788, which passes mlx-lm there (40.7 on 2026-11-26, 40.8 with a void mark at 02:39; llama.cpp 38.7): the
engine now generates faster than both competitors at every length measured through 65,788 tokens. The read:
1,048 to 1,250 tokens a second at 2,782 tokens, 952 to 1,117 at 16,468, 839 to 962 at 32,908, 700 to 782 at
65,788: 2.7 to 3.0 times behind mlx-lm where it was 3.2 to 3.5. The footprint is 0.52 GB more than at 02:39
(the read batch's buffers: 20,186 MB against 19,664 with room for 34,000 positions; `XO_INK_BX=512` gives it
back). The two void rows agree with their twins; the busiest other process was Spotlight's each time.

### The 04:19 window: 131,548 tokens, the three runtimes (2026-11-27, 04:19:40 to 04:37:49)

A reserved window (the lead's schedules paused, no other agent's runs) for the tracking table's longest rows:
the Xo engine at main 8e6abcba8b, float32, default settings, two rows; mlx-lm (pull request 2086, 4-bit) and
llama.cpp (Q4_K_M) on the same prompt, one row each. 300 tokens generated, every row a fresh process through
bench/qwen-lowbit/guard.sh.

| engine | context, tokens | prompt read | generation, tokens a second | memory |
|---|---|---|---|---|
| Xo 8e6abcba8b: void (others at 257%) | 131,548 | 244,359 ms: 538 tokens a second | 34.6 | footprint 27,236 MB |
| Xo 8e6abcba8b: void (others at 262%) | 131,548 | 244,240 ms: 539 | 34.6 | 27,237 MB |
| mlx-lm | 131,548 | 1,607 | 35.8 | peak 24.9 GB |
| llama.cpp | 131,548 | 308 | 33.3 | rss 22.4 GiB |

Both Xo rows are void again, for Spotlight's indexer (corespotlightd the busiest other process both times; a
row here takes four minutes and the pause of the lead's schedules does not reach it): eight void rows of the
Xo engine at this length so far, these two agreeing within 0.1%. As they stand: generation 34.6 against
mlx-lm's 35.8 (0.97; it was 30.2, 0.85) and ahead of llama.cpp's 33.3; the read 538 against 1,607 (0.34; it
was 495).

### The 06:23 window: the Xo engine at main 80ca0f04d3 (2026-11-27, 06:23:13 to 06:32:38)

A reserved window (the lead's schedules paused, no other agent's runs). The Xo engine alone, the build of main
80ca0f04d3, float32, default settings: since the 04:05 window generation's dispatches were cut further, every
kernel with the bits of the one it replaces (task #1033: the batch softmax for long rows, one position's
softmax, the gates' product in tiles of 16; task #1035: the router a threadgroup of 256 a (position, expert),
the gate's values a SIMD group a value, the norm and mix with four threads a lane; `XO_INK_FUSE` 98191 by
default). 300 tokens generated; every row a fresh process through bench/qwen-lowbit/guard.sh. The competitors
were not rerun: their rows are the 02:39 window's.

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| Xo 80ca0f04d3, two rows | 27 (short) | | 65.6 / 65.6 | 18,043 MB |
| Xo 80ca0f04d3, three rounds | 2,782 | 2,206 / 2,206 (void: others at 282%) / 2,202 ms: 1,261 tokens a second | 60.1 / 60.0 (void) / 60.1 | 18,043 MB |
| Xo 80ca0f04d3 | 5,113 | 4,083 / 4,088 ms | 59.1 / 59.3 | 20,191 MB |
| Xo 80ca0f04d3 | 16,468 | 14,520 / 14,513 ms: 1,134 | 55.7 / 55.7 | 20,190 MB |
| Xo 80ca0f04d3 | 32,908 | 33,178 / 33,184 ms: 992 | 52.0 / 52.0 | 20,190 MB |
| Xo 80ca0f04d3 | 65,788 | 82,863 (void: 243%) / 82,876 ms: 794 | 46.1 (void) / 46.2 | 22,519 MB |

Against the 04:05 window's rows of main 8e6abcba8b: generation 59.4 to 65.6 on the short prompt, 53.3 to 60.1
at 2,782 tokens, 53.0 to 59.2 at 5,113, 50.2 to 55.7 at 16,468, 47.1 to 52.0 at 32,908 and 42.4 to 46.2 at
65,788: 9 to 13% in two and a half hours, with the output's bits unchanged. Against the competitors' rows of
02:39 it is 1.42 times llama.cpp on the short prompt, 1.32 at 2,782, 1.28 at 16,468, 1.22 times mlx-lm at
32,908 and 1.13 times mlx-lm at 65,788. The read moved 1 to 3% (1,261, 1,134, 992 and 794 tokens a second) and
is 2.7 to 2.9 times behind mlx-lm. The two void rows agree with their twins; the busiest other process was
Spotlight's each time.

### The 06:35 window: 131,548 tokens at main 80ca0f04d3 (2026-11-27, 06:35:39 to 06:44:30)

A reserved window, the Xo engine alone at the tracking table's longest length: the build of main 80ca0f04d3,
float32, default settings, two rows of 300 generated tokens, each a fresh process through
bench/qwen-lowbit/guard.sh.

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| Xo 80ca0f04d3: void (others at 252%) | 131,548 | 240,577 ms: 547 tokens a second | 37.3 | 27,235 MB |
| Xo 80ca0f04d3 | 131,548 | 240,460 ms: 547 | 37.3 | 27,242 MB |

The second row is the engine's first without a mark at this length (nine rows before it were void for
Spotlight's indexer; the void one here agrees with it within 0.1%). Against the 04:19 window's clean rows of
the competitors: generation 37.3 against mlx-lm's 35.8 and llama.cpp's 33.3, so the engine generates faster
than both at every length measured, the short prompt to 131,548 tokens; the read 547 against mlx-lm's 1,607.

### The 16:02 window: every length at main 931229c823, three small kernels as matmul2d products (2026-11-27, 16:02:54 to 16:12:04)

A reserved window, the Xo engine alone after Lang 1's 931229c823 put three more of mlx-lm's methods in the
default (xw #506): the attention's relative terms, the router's logits and the gate's hidden numbers each as
one matmul2d product (`XO_INK_FUSE` 449446117327). The build of main 931229c823, default settings, 300
generated tokens a row, each a fresh process through bench/qwen-lowbit/guard.sh with the short-run floor of
756f49f7ba (under 20 samples a row is void for other processes only with 2 samples over the line, or by the
mean). Float32 key and value caches.

| engine | context, tokens | prompt read (tokens a second) | generation, tokens a second | peak footprint | samples over 200% |
|---|---|---|---|---|---|
| Xo 931229c823 | 27 (short) | 194 ms | 65.6 | 19,127 MB | none |
| Xo 931229c823: void | 27 (short) | 189 ms | 65.6 | 19,124 MB | 3 of 7 (mean 122%) |
| Xo 931229c823 | 2,782 | 839 ms: 3,316 | 62.6 | 19,126 MB | none |
| Xo 931229c823 | 2,782 | 846 ms: 3,288 | 62.5 | 19,125 MB | none |
| Xo 931229c823 | 2,782 | 855 ms: 3,254 | 62.9 | 19,125 MB | none |
| Xo 931229c823 | 16,468 | 5,100 ms: 3,229 | 58.2 | 21,273 MB | none |
| Xo 931229c823 | 16,468 | 5,110 ms: 3,223 | 58.3 | 21,272 MB | none |
| Xo 931229c823 | 32,908 | 11,579 ms: 2,842 | 54.2 | 21,263 MB | none |
| Xo 931229c823 | 32,908 | 11,580 ms: 2,842 | 54.1 | 21,272 MB | none |
| Xo 931229c823 | 65,788 | 29,280 ms: 2,247 | 47.1 | 23,596 MB | none |
| Xo 931229c823 | 65,788 | 29,226 ms: 2,251 | 47.0 | 23,573 MB | none |
| Xo 931229c823 | 131,548 | 83,664 ms: 1,572 | 37.4 | 28,319 MB | 1 of 50 (mean 35%) |
| Xo 931229c823 | 131,548 | 83,705 ms: 1,572 | 37.4 | 28,318 MB | 1 of 50 (mean 30%) |

Against the 15:25 window (0cea989599): the read at 16,468 tokens 2,784 to 3,223 tokens a second, 32,908: 2,494 to
2,842, 65,788: 2,026 to 2,247, 131,548: 1,460 to 1,572; the 2,782-token row, void five times there, is clean
three times here at 3,254 to 3,316. Generation is unchanged (65.6, 62.5, 58.2, 54.1, 47.0, 37.4). Against mlx-lm's
read (3,359, 3,233, 2,909, 2,288, 1,613): 0.97, 1.00, 0.98, 0.98 and 0.97 of it, the lower clean row of each
length. This morning's exact float32 engine was at 0.34 to 0.41.

### The 15:25 window: every length at main 0cea989599, mlx-lm's operand type, read step and attention as the default (2026-11-27, 15:25:26 to 15:37:34)

A reserved window, the Xo engine alone after the default took the rest of mlx-lm's read methods (xw #504 to
#506, decision 0773): 16 bit bfloat operands in a batch's expert, dense and gate products and a read batch of
2,048 positions (2ff6bddaae), and a batch's attention as mlx-lm's own one-pass kernel (Lang 1's port,
40b1b2706f; the default from 0cea989599). The build of main 0cea989599, default settings, 300 generated tokens
a row, each a fresh process through bench/qwen-lowbit/guard.sh under the sustained-load rule (xw #502). Twelve
rows from 15:25:26 to 15:34:42, then six more of the lengths whose rows were void (15:34:56 to 15:37:34).

| engine | context, tokens | prompt read (tokens a second) | generation, tokens a second | peak footprint | samples over 200% |
|---|---|---|---|---|---|
| Xo 0cea989599 | 27 (short) | 179 ms | 65.9 | 19,125 MB | none |
| Xo 0cea989599: void | 27 (short) | 187 ms | 66.0 | 19,120 MB | 1 of 7 (mean 141%) |
| Xo 0cea989599: void | 27 (short) | 199 ms | 65.9 | 19,117 MB | 1 of 7 (mean 173%) |
| Xo 0cea989599: void | 2,782 | 989 ms: 2,813 | 62.8 | 19,128 MB | 1 of 8 (mean 121%) |
| Xo 0cea989599: void | 2,782 | 990 ms: 2,810 | 62.7 | 19,126 MB | 1 of 8 (mean 147%) |
| Xo 0cea989599: void | 2,782 | 988 ms: 2,816 | 62.9 | 19,126 MB | 1 of 8 (mean 135%) |
| Xo 0cea989599: void | 2,782 | 990 ms: 2,810 | 62.9 | 19,125 MB | 2 of 8 (mean 155%) |
| Xo 0cea989599: void | 2,782 | 989 ms: 2,813 | 62.9 | 19,127 MB | 1 of 8 (mean 140%) |
| Xo 0cea989599 | 16,468 | 5,915 ms: 2,784 | 58.6 | 21,271 MB | none |
| Xo 0cea989599 | 16,468 | 5,909 ms: 2,787 | 58.6 | 21,271 MB | 1 of 10 (mean 132%) |
| Xo 0cea989599 | 32,908 | 13,192 ms: 2,495 | 54.4 | 21,274 MB | none |
| Xo 0cea989599: void | 32,908 | 13,201 ms: 2,493 | 54.4 | 21,272 MB | 2 of 14 (mean 159%) |
| Xo 0cea989599: void | 32,908 | 13,191 ms: 2,495 | 54.5 | 21,265 MB | 2 of 14 (mean 133%) |
| Xo 0cea989599: void | 32,908 | 13,195 ms: 2,494 | 54.5 | 21,275 MB | 7 of 14 (mean 188%) |
| Xo 0cea989599 | 65,788 | 32,477 ms: 2,026 | 47.1 | 23,597 MB | 2 of 24 (mean 133%) |
| Xo 0cea989599 | 65,788 | 32,475 ms: 2,026 | 47.1 | 23,592 MB | 2 of 24 (mean 125%) |
| Xo 0cea989599 | 131,548 | 90,084 ms: 1,460 | 37.5 | 28,321 MB | 5 of 54 (mean 136%) |
| Xo 0cea989599 | 131,548 | 90,127 ms: 1,460 | 37.5 | 28,321 MB | 5 of 53 (mean 130%) |

The 2,782-token row has no row without a mark in five tries: each had one sample of 8 with other processes
over 200% CPU (means 121 to 155%), and in a run that short one sample is already more than a tenth. Its reads
were 988 to 990 ms every time. By the lead's ruling the row stays void in this window and the rule gets a
floor for short runs (at least 2 samples over the line in a run of under 20 samples; bench/qwen-lowbit/guard.sh
from this file's commit on); the row is measured again in the next window. The void 32,908 rows (2 of 14 and
7 of 14 samples) read within 0.1% of the clean one.

Against the 13:36 window (b745ddc9ce, the flag on float32 operands, a batch of 1,024, the chain of attention
kernels): the read at 16,468 tokens 1,911 to 2,784 tokens a second, 32,908: 1,638 to 2,495, 65,788: 1,278 to
2,026, 131,548: 842 to 1,460. Generation: 57.3 to 58.6, 53.4 to 54.4, 46.4 to 47.1, 37.2 to 37.5
(1 to 2% more at the long lengths; not explained, the batch's products do not run in generation). Against
mlx-lm's read (3,233, 2,909, 2,288, 1,613): 1.16, 1.17, 1.13 and 1.11 times behind, where the 13:36 window
was 1.6 to 1.9. The peak footprint is about 1.1 GB above the 13:36 window's at every length (the batch of
2,048's buffers).

### The 13:36 window: every length at main b745ddc9ce, the default precision mlx-lm's (2026-11-27, 13:35:59 to 13:48:28)

A reserved window, the Xo engine alone after the owner's decision made matmul2d's reduced-precision flag on
float32 operands the default in a batch's dense and expert products (xw #501, decision 0773; exact float32 is
`XO_INK_MM=1 XO_INK_XMM=1`): the build of main b745ddc9ce, default settings, 300 generated tokens a row, each a
fresh process through bench/qwen-lowbit/guard.sh, whose rule for other processes is the sustained-load one
from 7b37f84e33 on (xw #502: void when they are over 200% CPU in more than a tenth of the samples or on
average; the column says how many samples were over).

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint | samples over 200% |
|---|---|---|---|---|---|
| Xo b745ddc9ce | 27 (short) | 169 ms | 65.6 | 18,042 MB | none |
| Xo b745ddc9ce: void (one sample of a few over, at 312%) | 27 (short) | 168 ms | 65.7 | 18,040 MB | more than a tenth |
| Xo b745ddc9ce | 2,782 | 1,300 ms: 2,140 tokens a second | 61.7 | 18,035 MB | none |
| Xo b745ddc9ce | 2,782 | 1,302 ms: 2,137 | 61.9 | 18,037 MB | none |
| Xo b745ddc9ce | 16,468 | 8,619 ms: 1,911 | 57.3 | 20,188 MB | none |
| Xo b745ddc9ce | 16,468 | 8,616 ms: 1,911 | 57.3 | 20,190 MB | none |
| Xo b745ddc9ce | 32,908 | 20,085 ms: 1,638 | 53.5 | 20,194 MB | none |
| Xo b745ddc9ce | 32,908 | 20,073 ms: 1,639 | 53.4 | 20,189 MB | none |
| Xo b745ddc9ce | 65,788 | 51,456 ms: 1,279 | 46.5 | 22,518 MB | 2 of 33 (mean 89%) |
| Xo b745ddc9ce | 65,788 | 51,481 ms: 1,278 | 46.4 | 22,517 MB | 3 of 33 (mean 91%) |
| Xo b745ddc9ce | 131,548 | 156,108 ms: 843 | 37.2 | 27,241 MB | 3 of 85 (mean 64%) |
| Xo b745ddc9ce | 131,548 | 156,153 ms: 842 | 37.2 | 27,241 MB | 1 of 85 (mean 68%) |

Against exact float32 at 887e63e9b9 (the 12:26 window; the kernels are the same but for ikmmx64 and
ikattvmd64, about 4% of the read): the read at 2,782 tokens 1,381 to 2,137 tokens a second, 16,468: 1,267 to
1,911, 32,908: 1,121 to 1,638, 65,788: 914 to 1,278, 131,548: 638 (void rows) to 842. Generation is unchanged
at every length. Against mlx-lm's read (3,359, 3,233, 2,909, 2,288, 1,613): 1.6 to 1.9 times behind, where
exact float32 was 2.4 to 2.6.

### The 12:26 window: 2,782 to 131,548 tokens at main 887e63e9b9 (2026-11-27, 12:26:29 to 12:50:02)

A reserved window, the Xo engine alone after the batch's attention products took the key and value caches as
matmul2d's operand (XO_INK_FUSE 85163919, task #1038): the build of main 887e63e9b9, float32, default
settings, 300 generated tokens a row, each a fresh process through bench/qwen-lowbit/guard.sh. Rows three and
four of a length are reruns in the same window.

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| Xo 887e63e9b9 | 2,782 | 2,015 ms: 1,381 tokens a second | 62.0 | 18,042 MB |
| Xo 887e63e9b9 | 2,782 | 2,015 ms: 1,381 | 61.9 | 18,045 MB |
| Xo 887e63e9b9: void (others at 267%) | 16,468 | 12,994 ms | 57.4 | 20,188 MB |
| Xo 887e63e9b9 | 16,468 | 12,993 ms: 1,267 | 57.4 | 20,179 MB |
| Xo 887e63e9b9: void (others at 239%) | 32,908 | 29,332 ms | 53.5 | 20,187 MB |
| Xo 887e63e9b9: void (others at 208%, an on-device inference service) | 32,908 | 29,329 ms | 53.4 | 20,187 MB |
| Xo 887e63e9b9 | 32,908 | 29,325 ms: 1,122 | 53.5 | 20,172 MB |
| Xo 887e63e9b9 | 32,908 | 29,366 ms: 1,121 | 53.4 | 20,190 MB |
| Xo 887e63e9b9: void (others at 260%) | 65,788 | 72,028 ms | 46.5 | 22,516 MB |
| Xo 887e63e9b9: void (others at 362%, Photos' image conversion) | 65,788 | 71,998 ms | 46.6 | 22,514 MB |
| Xo 887e63e9b9: void (others at 321%) | 65,788 | 72,000 ms | 46.4 | 22,509 MB |
| Xo 887e63e9b9 | 65,788 | 71,948 ms: 914 | 46.6 | 22,515 MB |
| Xo 887e63e9b9: void (others at 250%, xw and go) | 131,548 | 206,080 ms | 37.0 | 27,238 MB |
| Xo 887e63e9b9: void (others at 282%, an on-device inference service) | 131,548 | 206,102 ms | 37.1 | 27,240 MB |
| Xo 887e63e9b9: void (others at 308%, mediaanalysisd) | 131,548 | 206,185 ms | 37.1 | 27,237 MB |

Against the 11:46 window (01e089d6c9): the read is 1% faster at 2,782 tokens, 3.5% at 16,468 (1,225 to 1,267
tokens a second), 5.5% at 32,908 (1,064 to 1,121), 9% at 65,788 (838 to 914), and on void rows 12% at 131,548
(568 to 638); generation is unchanged. Where a mark names no process, Spotlight's corespotlightd was the
busiest one. Every void row is within 0.1% of its clean twin's read; at 131,548 tokens there is still no clean
row at this commit.

### The 11:46 window: every length at main 01e089d6c9 (2026-11-27, 11:46:34 to 12:10:56)

A reserved window, the Xo engine alone after the experts' tiles of 64 slots became the default (XO_INK_FUSE
1277839 for the floating point experts, 18055055 with the affine ones; task #1038): the build of main
01e089d6c9, float32, default settings, 300 generated tokens a row, each a fresh process through
bench/qwen-lowbit/guard.sh. Rows three and four of a length are reruns in the same window.

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| Xo 01e089d6c9 | 27 (short) | 192 ms | 66.0 | 18,043 MB |
| Xo 01e089d6c9 | 27 (short) | 193 ms | 66.1 | 18,041 MB |
| Xo 01e089d6c9 | 2,782 | 2,038 ms: 1,365 tokens a second | 62.3 | 18,043 MB |
| Xo 01e089d6c9 | 2,782 | 2,032 ms: 1,369 | 62.0 | 18,041 MB |
| Xo 01e089d6c9: void (others at 328%, the weather menu) | 16,468 | 13,403 ms | 57.8 | 20,186 MB |
| Xo 01e089d6c9 | 16,468 | 13,444 ms: 1,225 | 57.6 | 20,189 MB |
| Xo 01e089d6c9 | 32,908 | 30,943 ms: 1,064 | 53.7 | 20,191 MB |
| Xo 01e089d6c9: void (others at 263%) | 32,908 | 30,962 ms | 53.6 | 20,190 MB |
| Xo 01e089d6c9: void (others at 254%, xw) | 65,788 | 78,453 ms | 46.6 | 22,509 MB |
| Xo 01e089d6c9: void (others at 203%) | 65,788 | 78,573 ms | 46.7 | 22,516 MB |
| Xo 01e089d6c9: void (others at 243%) | 65,788 | 78,490 ms | 46.7 | 22,515 MB |
| Xo 01e089d6c9 | 65,788 | 78,469 ms: 838 | 46.6 | 22,515 MB |
| Xo 01e089d6c9: void (others at 309%) | 131,548 | 231,606 ms | 37.1 | 27,240 MB |
| Xo 01e089d6c9: void (others at 277%) | 131,548 | 231,605 ms | 37.2 | 27,239 MB |
| Xo 01e089d6c9: void (others at 255%) | 131,548 | 231,574 ms | 37.2 | 27,238 MB |

Against this morning's rows: the read is 7 to 8% faster at 2,782 to 65,788 tokens (1,261 to 1,365 tokens a
second at 2,782; 1,136 to 1,225 at 16,468; 993 to 1,064 at 32,908; 794 to 838 at 65,788), generation 60.1 to
62.0 at 2,782 tokens and unchanged elsewhere. Where a mark names no process, Spotlight's corespotlightd was
the busiest one; the owner had turned Spotlight's indexing off at 11:37 (`mdutil -a -i off`) and the daemon
kept bursting. A sample of it in a burst (07:45) shows it answering search queries, not indexing. Every void
row is within 0.3% of its clean twin; at 131,548 tokens there is no clean row, and the three void ones read
at 568 tokens a second where the clean row of 80ca0f04d3 had 547.

### The 06:57 window: 16,468 to 131,548 tokens at main 0c0eeb14ca (2026-11-27, 06:57:25 to 07:23:28)

A reserved window, the Xo engine alone after the direct cache operand in one position's attention products
became the default (XO_INK_FUSE 229263, task #1037): the build of main 0c0eeb14ca, float32, default settings,
300 generated tokens a row, each a fresh process through bench/qwen-lowbit/guard.sh. Rows three and four of a
length are reruns in the same window of rows the guard marked.

| engine | context, tokens | prompt read | generation, tokens a second | peak footprint |
|---|---|---|---|---|
| Xo 0c0eeb14ca: void (others at 653%, a build of ours) | 16,468 | 14,505 ms | 57.6 | 20,181 MB |
| Xo 0c0eeb14ca | 16,468 | 14,493 ms: 1,136 tokens a second | 57.5 | 20,188 MB |
| Xo 0c0eeb14ca | 16,468 | 14,487 ms: 1,137 | 57.4 | 20,190 MB |
| Xo 0c0eeb14ca | 32,908 | 33,162 ms: 992 | 53.6 | 20,189 MB |
| Xo 0c0eeb14ca: void (others at 270%) | 32,908 | 33,155 ms | 53.7 | 20,192 MB |
| Xo 0c0eeb14ca | 32,908 | 33,138 ms: 993 | 53.6 | 20,188 MB |
| Xo 0c0eeb14ca | 65,788 | 82,817 ms: 794 | 46.6 | 22,514 MB |
| Xo 0c0eeb14ca | 65,788 | 82,860 ms: 794 | 46.6 | 22,509 MB |
| Xo 0c0eeb14ca: void (others at 275%) | 131,548 | 240,571 ms | 37.1 | 27,240 MB |
| Xo 0c0eeb14ca: void (others at 265%) | 131,548 | 240,522 ms | 37.1 | 27,237 MB |
| Xo 0c0eeb14ca: void (others at 307%) | 131,548 | 240,432 ms | 37.0 | 27,238 MB |
| Xo 0c0eeb14ca: void (others at 280%) | 131,548 | 240,473 ms | 37.1 | 27,240 MB |

Against main 80ca0f04d3 (the 06:23 and 06:35 windows): generation 55.7 to 57.4 at 16,468 tokens, 52.0 to 53.6
at 32,908, 46.2 to 46.6 at 65,788; the reads are unchanged, as the change touches one position's products
only. At 131,548 tokens every row was void (Spotlight's corespotlightd the busiest process each time; it is at
0% of a core the moment a row ends), and the four agree within 0.2% at 37.0 to 37.1, where the clean row of
80ca0f04d3 had 37.3: no gain shown at that length.

### First look: generation at 16,000 and 32,000 tokens of context (2026-11-26, 19:49 to 20:00)

One row each, outside a reserved window (the owner asked for them at once), the Mac otherwise empty, each a fresh
process under the guard; marks as logged. The prompt is doc-01's document 6 and 12 times and then "Write a
summary of the document above in about 400 words"; 300 tokens generated at temperature 0. llama.cpp mainline
fa9f928f25 (-c 40960), mlx-lm at pull request 2086 (e2b5bbd3bd) for Inkling, mlx-vlm 0.8.1 for Qwen, the Xo
engine of main 2d29867f5a.

| runtime, model | context held, tokens | prompt read, tokens a second | generation, tokens a second | memory |
|---|---|---|---|---|
| mlx-vlm, Qwen | 17,479 | 1,704 | 49.2 | peak 20.2 GB |
| llama.cpp, Qwen | 17,479 | 902 | 44.0 | rss 18.6 GiB |
| llama.cpp, Inkling | 16,468 | 887 | 43.3 | rss 18.0 GiB |
| mlx-lm PR 2086, Inkling | 16,468 | 3,199 | 42.9 | peak 21.0 GB |
| Xo engine, Inkling: VOID | 16,468 | 208 (79.2 s) | 33.3 | footprint 19,022 MB |
| mlx-vlm, Qwen | 34,891 | 1,541 | 46.2 | peak 21.6 GB |
| mlx-lm PR 2086, Inkling | 32,908 | 2,859 | 42.6 | peak 21.5 GB |
| llama.cpp, Inkling | 32,908 | 709 | 41.9 | rss 19.0 GiB |
| llama.cpp, Qwen | 34,891 | 836 | 41.0 | rss 18.7 GiB |
| Xo engine, Inkling: VOID | 32,908 | 171 (192.1 s) | 24.8 | footprint 19,024 MB |

The Xo rows are void: the guard's first residency sample read 84% (the caches for 34,000 positions were
allocated and not yet touched; no weight was swapped), and the 32k row also ran beside other processes at 309%
of a CPU. Beside these, Inkling's first MLX rows (19:35, outside a window, doc-01's 2,782 tokens): read 2,050
and 3,432 tokens a second, generation 42.7 and 43.7; the short prompt 42.3 (void, others at 316%).

What one row each can carry is the slope, not a crossover: with context Qwen's generation falls (mlx 53.3 on
the short prompt, 49.2, 46.2; llama.cpp 47.6, 44.0, 41.0), Inkling's holds in MLX (42.9, 42.6) and falls less in
llama.cpp (43.3, 41.9; the 0.9 over Qwen at 32k is inside a row's noise). Qwen in MLX is ahead at every length
measured. The Xo engine's generation falls hardest (50.5 void, 33.3, 24.8): its attention for a batch of one
walks every key an output.

### First look: generation at about 64,000 and 128,000 tokens of context (2026-11-26, 20:24 to 20:47)

The same form as the section above (one row each, outside a window, the Mac otherwise empty, marks as logged),
the document 24 and 48 times; llama.cpp with -c 150000; no Xo engine rows.

| runtime, model | context held, tokens | prompt read, tokens a second | generation, tokens a second | memory |
|---|---|---|---|---|
| mlx-vlm, Qwen | 69,715 | 1,328 | 41.5 | peak 24.3 GB |
| mlx-lm PR 2086, Inkling: void (others at 235% at its start) | 65,788 | 2,299 | 40.9 | peak 22.6 GB |
| llama.cpp, Inkling | 65,788 | 498 | 38.7 | rss 22.1 GiB |
| llama.cpp, Qwen | 69,715 | 713 | 35.8 | rss 25.4 GiB |
| mlx-lm PR 2086, Inkling: guard void (others at 234% at a sample; 6% and 7% around the request) | 131,548 | 1,608 | 35.7 | peak 24.9 GB |
| mlx-vlm, Qwen: guard void (252% at a sample; 22% and 4% around the request) | 139,363 | 1,016 | 34.5 | peak 29.8 GB |
| llama.cpp, Inkling | 131,548 | 308 | 33.5 | rss 22.4 GiB |
| llama.cpp, Qwen | 139,363 | 546 | 27.9 | rss 25.6 GiB |

Generation by context, the short prompt then 16k, 32k, 64k, 128k: llama.cpp Qwen 47.6, 44.0, 41.0, 35.8, 27.9
and Inkling 46 (two windows), 43.3, 41.9, 38.7, 33.5: Inkling passes Qwen with context, a trend over four
lengths (-0.7, +0.9, +2.9, +5.6). MLX Qwen 53.3, 49.2, 46.2, 41.5, 34.5 and Inkling 43 (first look), 42.9,
42.6, 40.9 (void), 35.7 (void): Qwen ahead to 32k, level at 64k, Inkling 1.2 ahead at 128k, which one row each
with void marks cannot call a crossover. Inkling's own speed is not flat past 32k. At 128k Inkling holds 3 to 5
GB less. In MLX Inkling reads a long prompt about 60% faster than Qwen; in llama.cpp Qwen reads faster.

Not measured here: contexts over 140,000 tokens, multi-step tool use (bench/results/xo-multistep-2026-11-26.md), and the engine's own build of
Inkling (oQ4e), which is another quantisation. Published tables for these models are in
model-survey-2026-11-26.md, marked unverified; this file is the local check of them: the published tie
(an index of 20.1 for both) is not contradicted on knowledge and code, and the instruction-following gap is
something those tables do not show.

Replies: kept outside the tree (cmp1005/inkling-b.replies.jsonl, qwen-b.replies.jsonl). An earlier run of each
plan under a no-reasoning setting was a fault of the setting and was discarded unscored (bench/smallmodel/README.md).
