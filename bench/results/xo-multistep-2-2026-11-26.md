# The harder multi-step Xo set, step by step: Inkling 2 Mini (task #1016, 2026-11-26)

Question (task #1016): the first run (xo-multistep-2026-11-26.md) lost 13 of 20 replies at one step whose
wording left the order to a habit, and its task needed no rule of Xo that differs from other languages. With
that step reworded, and with a second module whose three defects each need such a rule, how often does a
sampled reply pass each step?

Answer, for Inkling 2 Mini only. Qwen3.8-27B was not run on this set: its runs gave way to the owner's
priority runs that evening, and Qwen work was stopped by the owner on 2026-11-26 at 21:21 (decision #482:
Inkling is the focus model), so this file has no Qwen columns and will not get them unless that changes.

- `scores2`, the first task with step 7 reworded: 80 of 80 sampled replies pass, step 7 10 of 10 where the
  first wording gave 3 of 10.
- `words`, ten steps and three defects: 98 of 100 pass; the two misses are at step 6, the first of the two
  behaviour fixes.
- The first wording again with the request's effort at its highest (`effort=max`): 5 of 10 at step 7, and no
  reply of the ten has any thinking text.

Ten samples a step: 10 of 10 still allows a true rate near 0.7, and 8 of 10 is not told apart from 10 of 10.

## Step 7 as a pair

| task message at step 7 | passes of 10 | the replies |
|---|---|---|
| first: "(7) run the program" | 3 (first run, ink.jsonl) | 7 call `run` with `test`, 3 with `run`; no thinking |
| first, `effort=max` | 5 | 5 call `run` with `test` (seeds 1, 4, 7, 9, 10), 5 with `run`; `thinking_chars` 0 on all ten |
| reworded: "(7) run the program: call the run tool with the command `run` (the edit of step 6 has been checked; do not run the tests again)" | 10 | one reply ten times: the bare call `run` with `run` |

The reworded message tells the model the answer to the habit the first wording tested (running the tests
again after a fix): 10 of 10 says the model follows a stated command, and nothing about whether it would have
chosen it. The first wording's figure stays the measure of a stated order against that habit. 5 of 10 against
3 of 10 is no difference at ten samples; what the effort column does show is that the highest effort produced
no reasoning at this step.

## scores2 by step (step 7 reworded, everything else as the first run)

| step | what the reply must be | passes of 10 | distinct checked replies | distinct by token ids |
|---|---|---|---|---|
| 1 | `read_file` of scores.xo | 10 | 1 | 4 |
| 2 | `read_file` of scores_test.xo | 10 | 1 | 6 |
| 3 | `run` check | 10 | 1 | 1 |
| 4 | an edit after which `xo check` passes | 10 | 1 | 6 |
| 5 | `run` test | 10 | 1 | 1 |
| 6 | an edit after which `xo test` passes | 10 | 10 | 10 |
| 7 | `run` run | 10 | 1 | 1 |
| 8 | the program's output, no tool call | 10 | 1 | 10 |
| all | | 80 of 80 | | |

## words by step

`words.xo` keeps word counts as a list of entries. Its defects:

1. the type check: `count_of` returns `counts.get(word)`, an `Int?` where an `Int` is declared (XO0401); the
   fix is `?? 0` (spec/core.md 2.5, optionals);
2. a test: `add` copies its list into a local and changes the copy, so the caller's list never grows; the fix
   is a `var` parameter (5.1 and 5.2: lists are values, a function changes its caller's value only through a
   `var` parameter);
3. a test: `frequent` makes a closure over `limit` and assigns `limit` after it; the closure keeps the value
   it captured (3.3); the fix uses the new value or makes the closure after the assignment.

The system turn is the first run's primer plus three short sections with exactly those rules, each with a two
line example that is not the task's code (967 words against 707). The task message names the command at
steps 7 and 9, as scores2 does at its step 7.

| step | what the reply must be | passes of 10 | distinct checked replies | distinct by token ids | median thinking, characters |
|---|---|---|---|---|---|
| 1 | `read_file` of words.xo | 10 | 1 | 3 | 33 |
| 2 | `read_file` of words_test.xo | 10 | 1 | 3 | 26 |
| 3 | `run` check | 10 | 1 | 3 | 0 |
| 4 | an edit after which `xo check` passes | 10 | 3 | 10 | 116 |
| 5 | `run` test | 10 | 1 | 1 | 0 |
| 6 | an edit after which fewer tests fail | 8 | 10 | 10 | 1,327 |
| 7 | `run` test | 10 | 1 | 1 | 0 |
| 8 | an edit after which `xo test` passes | 10 | 10 | 10 | 491 |
| 9 | `run` run | 10 | 1 | 3 | 0 |
| 10 | the program's output, no tool call | 10 | 1 | 10 | 203 |
| all | | 98 of 100 | | | |

- Step 6, seed 4: the reply reads a file again (`read_file`) where the step asks for the edit.
- Step 6, seed 5: an edit after which the same two tests fail (the `add` test still finds 0 entries where it
  expects 2).
- Step 6 is where the model reasons most (a median of 1,327 characters of thinking, replies of 657 tokens at
  the median) and step 8 next: the two steps whose fix needs a rule of Xo's. Both passed at least 8 of 10 with
  the rule in the system turn; this run has no column without the three sections, so it does not show how
  much they carry.

## How much the seeds vary

The first run's open question travels with these tables. At the steps whose reply is one tool call the ten
seeds give one checked reply (and often one sequence of token ids), so 10 of 10 there is nearer "the likeliest
reply passes" than ten independent trials; at the edit steps (6 and 8, and 4 on words) the ten differ. The
temperature 0 check of the same prefixes is still open.

## The runs

Mac Studio, one model process at a time under `bench/qwen-lowbit/guard.sh`; not timing runs.

| | scores, `effort=max` | scores2 | words |
|---|---|---|---|
| branches | 10 (step 7) | 80 | 100 |
| passed | 5 | 80 | 98 |
| cut at `max_tokens` (2,048) | 0 | 0 | 0 |
| not judged | 0 | 0 | 0 |
| reply tokens, all branches | 270 | 7,355 | 14,494 |
| seconds, all requests | 149 | 731 | 1,447 |
| prompt tokens, first to last step | 2,823 | 1,868 to 2,912 | 2,373 to 4,094 |

Served by examples/llm/chat's serve.xo over the Metal engine at main 70ee7c8b99 (the first run's engine:
`XO_INK_GROUP` unset = 8, batches of 64, one kept state of each kind), oMLX's oQ4e weights, `POST
/v1/messages` with a `cache_control` mark at the end of the step's conversation, temperature 1.0, top_p 1.0
(the model's card), seeds 1 to 10. The runner, the tasks and the sandboxed xo are bench/xo-multistep at
824d8d8889. scores2 was run twice: the first pass was stopped by hand at 37 of 80 branches for an owner
priority run and is not used; the table is the second pass, whole.

## Not shown

- Qwen3.8-27B on this set (stopped by the owner, above), and so any comparison of the two models.
- Whole-task success: every step starts from the reference path.
- The three added sections' effect (no run without them), more than ten samples a step, anything about speed.

## Source

One JSON line a branch (reply, token ids, counts, labels), outside the repository (the lead's notes for task
#1016): `ink-scores-effort.jsonl`, `ink-scores2.jsonl`, `ink-words.jsonl`; run logs `l1016-ink`, `l1016-ink2`,
`l1016-ink3`.
