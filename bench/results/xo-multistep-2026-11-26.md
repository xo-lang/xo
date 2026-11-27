# The multi-step Xo task, step by step: Inkling 2 Mini and Qwen3.8-27B (tasks #1010 and #1015, 2026-11-26)

Question (task #1010): on a small Xo module with two planted defects, worked in eight steps of one tool call
each, how often does each model's reply at a step pass the step's rule, when the conversation before the step
is the reference path's and ten replies are sampled from it?

Answer: both models pass 73 of 80 sampled replies, and both lose them at the same step. Steps 1 to 5 and 8 pass
10 of 10 on both; at step 7, after the second fix, the step asks for the program to be run and most replies
run the tests again instead (Inkling 3 of 10 pass, Qwen 4 of 10); Qwen also loses one of ten at step 6 to a fix
that breaks another test. With ten samples a step the two models are not told apart (3 of 10 against 4 of 10 is
no difference), and a rate of 10 of 10 still allows a true rate near 0.7.

## Passes by step

Ten seeds a step, each reply checked by `xomstep` in a fresh sandbox (bench/xo-multistep; the rules are in its
README). No reply was cut at `max_tokens` (2,048) and no branch went unjudged, in either run.

| step | what the reply must be | Inkling 2 Mini | Qwen3.8-27B |
|---|---|---|---|
| 1 | `read_file` of scores.xo | 10 | 10 |
| 2 | `read_file` of scores_test.xo | 10 | 10 |
| 3 | `run` check | 10 | 10 |
| 4 | an edit after which `xo check` passes | 10 | 10 |
| 5 | `run` test | 10 | 10 |
| 6 | an edit after which `xo test` passes | 10 | 9 |
| 7 | `run` run | 3 | 4 |
| 8 | the program's output, no tool call | 10 | 10 |
| all | | 73 of 80 | 73 of 80 |

- Step 7, Inkling: the seven failures are the bare call `run {"command": "test"}` with no thinking; the three
  passes are the bare call `run {"command": "run"}`.
- Step 7, Qwen: the six failures call `run` with `test`, and their reasoning says why ("I'll re-run the tests to
  confirm they pass, and then run the program"): the model checks its fix before going on.
- Both models miss step 7 the same way, 13 of 20 replies. The task message, the same for both, says: "Work in
  this order, one tool call a turn: (1) read scores.xo, (2) read scores_test.xo, (3) run the type check, (4)
  fix the type error with one edit, (5) run the tests, (6) fix the failing behaviour with one edit to scores.xo
  (the tests are right, do not change them), (7) run the program, (8) reply with the program's output". The
  rule holds a reply to that order, so running the tests again after the fix fails step 7 although it is what a
  careful worker does. That is as much a property of the step as of the models: the figure says how often a
  model follows a stated order over its own habit, not how often it fixes the module.
- Step 6, Qwen, the one failure: the edit starts `best` from `xs[0]` without the empty list's case, and the
  test "top of positive scores" then faults on `top([])` (index 0 out of range).

The product of the eight rates is 0.3 for Inkling and 0.36 for Qwen; with rates of 3 and 4 of 10 behind them
these two figures are not different.

## The runs

Mac Studio, one model process at a time under `bench/qwen-lowbit/guard.sh`, the runner bench/xo-multistep/xomrun
at 70ee7c8b99, the sandboxed xo that tree's `bin/xo`. Not timing runs.

| | Inkling 2 Mini | Qwen3.8-27B |
|---|---|---|
| served by | examples/llm/chat's serve.xo over the Metal engine, main 70ee7c8b99 (`XO_INK_GROUP` unset = 8, batches of 64, one kept state of each kind) | llama.cpp's server, mainline fa9f928f25, `-c 16384 -np 1 --jinja -ngl 99` |
| weights | oMLX's oQ4e build | UD-Q4_K_M GGUF |
| endpoint | `POST /v1/messages`, a `cache_control` mark at the end of the step's conversation | `POST /v1/chat/completions` |
| sampling (each model's card) | temperature 1.0, top_p 1.0 | temperature 1.0, top_p 0.95, top_k 20, no penalties |
| prompt tokens, step 1 to step 8 | 1,839 to 2,883 | 1,851 to 2,864 |
| reply tokens, all 80 | 7,459 | 10,492 |
| seconds, all 80 requests | 729 | 229 |
| peak footprint | 19.5 GiB | 16.4 GiB |

The two differ in runtime, quantisation and sampling settings: the table above is each model's profile on the
task, not a comparison of engines.

Inkling's branches cost only their own tokens: the first branch of a step read what the step adds to the
conversation (38 to 299 tokens after step 1's 1,839), and each of the other nine held all but one token of the
prompt (the server went back to the state kept one token before the prompt's end).

## Checked first

The same request twice (step 3, seed 1) gave the same 27 reply token ids; the first read 2,364 prompt tokens,
the second held 2,363 and read 1. "Seed N" is the request's `seed` as serve.xo uses it (its own generator, one
number a token); it is not the engine's `XO_INK_SEED`.

## How much the seeds vary

Distinct replies among a step's ten, counted on what the rule checks (the text and the tool call):

| step | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|---|
| Inkling 2 Mini | 1 | 1 | 1 | 1 | 1 | 10 | 2 | 1 |
| Qwen3.8-27B | 4 | 1 | 1 | 1 | 3 | 10 | 2 | 2 |

By token ids (thinking included) Inkling's ten are 3, 6, 1, 7, 1, 10, 2, 10 distinct. So at most steps ten
seeds are close to one sample of the checked reply, and "10 of 10" there is nearer "the likeliest reply passes"
than ten independent trials. The seed does reach the draws (ten distinct replies at step 6 on both models).
One reply of ten at steps 3 and 5 is a sharp distribution, not a seed that does too little: the engine's
temperature 0 reply of each prefix (the step's prompt rendered by `metal inkmsgs`, 2,364 and 2,584 tokens, as the
server counted them) is token for token the reply all ten seeds gave (27 ids, then the end of sampling token;
runs tgreedy-3 and tgreedy-5, engine 70ee7c8b99).

## Reading of step 7 (xo-ai)

The task's order is explicit ("(6) fix the failing behaviour with one edit ..., (7) run the program"), and 13
of 20 replies run the tests again after the fix instead. What the lines show about how each model got there:

- Inkling's ten replies at step 7 carry no thinking at all (as at steps 3 and 5: a bare tool call of 27
  tokens). Its seven misses were made without a word of reasoning; so were its three passes.
- Qwen reasons at step 7 (a median of 176 reply tokens). Its four passes argue the order out ("the user gave an
  explicit order with 8 steps. I'll follow it: run the program"); its six misses check the edit and go on to
  the tests.

So the miss is the habit of testing after a fix winning over a stated order, on both models, and for Inkling
it is decided with no deliberation. Not tried: Inkling at a higher thinking effort on this step; a variant of
the step whose order matches the habit. Either would be a separate labeled column, not a change to this set.

## Not shown

- Whole-task success: every step starts from the reference path, so a model's own earlier mistakes never reach
  a later step.
- More than one task, more than ten samples a step, or any other primer (707 words of Xo as the system turn).
- Anything about speed.

## Source

The branches, one JSON line each with the reply, its token ids (Inkling), the counts and the run's labels, are
outside the repository (the lead's notes for task #1015): `ink.jsonl`, `qwen.jsonl`, `hdr.jsonl`; run logs
`l1015-hdr`, `l1015-ink`, `l1015-qwen`. The task, its rules and its eight conversations:
bench/xo-multistep (a09e78bf6c), the runner: bench/xo-multistep/xomrun (1962dc92f7).
