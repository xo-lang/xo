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
greedy decoding, at most 1,024 new tokens; a reasoning model's lowest effort setting that still answers), and
the reply's text goes into a line `{"id": ..., "text": ...}`. `python3 -I score.py tasks.jsonl replies.jsonl
[--detail]` prints the passes a kind. The code tasks' tests were checked against a reference solution, the
answers of the others by hand or by the script that made them.

What it is not: a benchmark to quote. 47 tasks tell two models apart only when they differ by several tasks;
the published tables it is meant to check are in bench/results/model-survey-2026-11-26.md, marked unverified.
