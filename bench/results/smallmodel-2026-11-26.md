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

Not measured here: tokens a second (the seconds above are whole runs beside other work, not timing rows; a
timing row needs a reserved window), long contexts, multi-step tool use, and the engine's own build of
Inkling (oQ4e), which is another quantisation. Published tables for these models are in
model-survey-2026-11-26.md, marked unverified; this file is the local check of them: the published tie
(an index of 20.1 for both) is not contradicted on knowledge and code, and the instruction-following gap is
something those tables do not show.

Replies: kept outside the tree (cmp1005/inkling-b.replies.jsonl, qwen-b.replies.jsonl). An earlier run of each
plan under a no-reasoning setting was a fault of the setting and was discarded unscored (bench/smallmodel/README.md).
