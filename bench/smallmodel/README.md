# A fixed task set for comparing small models (task #1005)

`tasks.jsonl` is fixed before any model is run on it, and every candidate gets the same prompts, the same
settings and the same scorer (`score.py`). 47 tasks:

- 12 `code`: a Python function from a one line specification, run against the task's tests in a sandbox.
- 20 `qa`: a question with one right short answer (arithmetic, logic, a few facts of the trade).
- 7 `doc`: a question answered from a made-up handbook of about 1,760 words in the prompt (its facts exist
  nowhere else), two of them needing more than one sentence of it.
- 8 `tool`: one tool call as a JSON object, chosen from five tools, with its arguments checked by pattern (one
  request cannot be done without asking).

`run_openai.py URL tasks.jsonl replies.jsonl` gives the tasks to any server that speaks the OpenAI chat
completions API (llama.cpp's llama-server at a recorded commit is the reference runtime) with these settings.

A run: for every task, the model is given `prompt` as one user turn (its own chat template, no system prompt,
greedy decoding, at most 4,096 new tokens, the template's own default reasoning: no reasoning flag is set), and
the reply's text without its thinking goes into a line `{"id": ..., "text": ...}` with the tokens, the
thinking's length and the seconds as the answer's cost. A reply cut at 4,096 tokens scores by its text (0
without an answer) and is counted.

Changed on 2026-11-26 before any score was read: the first wording was "at most 1,024 new tokens; a reasoning
model's lowest effort setting that still answers". The first run under it (Inkling 2 Mini in llama.cpp with
`--reasoning-budget 0`) was a fault of that setting, not of the model: 20 of its first 26 replies were 1,024
tokens of empty thinking messages opened and closed, with no answer. That run was discarded unscored, and both
models are run under the rule above. The tasks are as committed at 00f976f8fa. `python3 -I score.py tasks.jsonl replies.jsonl
[--detail]` prints the passes a kind. The code tasks' tests were checked against a reference solution, the
answers of the others by hand or by the script that made them.

`--lenient` adds a second column, "value correct": a qa or doc answer also passes with thousands separators or
one trailing unit word or degree sign ("205 minutes", "720°", "1,679,616"). It was added on 2026-11-26 after the
first model's score showed all five of its qa failures to be the right value with a unit, and before any reply
of the second model was read; the strict rule stays the headline and both columns are given for every model.
Checked under both rules: reference answers 47 of 47, wrong answers 0 of 47, a wrong value with the right unit
still fails.

`run_openai.py --only tool --native-tools` asks the 8 tool tasks a second way: the tools in the API's `tools`
field, so each model's template renders them in its own tool format, the user turn the request alone, the
server's parsed call scored by the same rule. It is a column of its own beside the plain-prompt one (where the
tools are JSON in the prompt), added on 2026-11-26 after the plain-prompt scores (Inkling 5, Qwen 8 of 8) and
committed before its first run.

`run_openai.py --recommended qwen|inkling --seed N` runs the tasks with the sampling each model's makers
recommend in place of temperature 0 (Qwen's README, "Best Practices", thinking mode: temperature 1.0, top_p
0.95, top_k 20, min_p 0, no penalties; Inkling's generation_config.json and unsloth's "Recommended Settings":
temperature 1.0, top_p 1.0, top_k 0, min_p 0), 8,192 new tokens at most, one run a seed (1, 2, 3), reported as
the mean and the range beside the greedy column. Added on 2026-11-26 at the owner's word ("make sure we are
giving them the best shots"), after the greedy scores and before its first run.

What it is not: a benchmark to quote. 47 tasks tell two models apart only when they differ by several tasks;
the published tables it is meant to check are in bench/results/model-survey-2026-11-26.md, marked unverified.
