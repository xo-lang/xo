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

Not measured here: contexts over 35,000 tokens, multi-step tool use (bench/results/xo-multistep-2026-11-26.md), and the engine's own build of
Inkling (oQ4e), which is another quantisation. Published tables for these models are in
model-survey-2026-11-26.md, marked unverified; this file is the local check of them: the published tie
(an index of 20.1 for both) is not contradicted on knowledge and code, and the instruction-following gap is
something those tables do not show.

Replies: kept outside the tree (cmp1005/inkling-b.replies.jsonl, qwen-b.replies.jsonl). An earlier run of each
plan under a no-reasoning setting was a fault of the setting and was discarded unscored (bench/smallmodel/README.md).
