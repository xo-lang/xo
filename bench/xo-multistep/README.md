# A multi-step Xo task with a harness that checks every step (task #1010)

The sandbox side of the multi-step eval: a fixed Xo module with two planted defects, three tools, eight
steps, and a command, `xomstep`, that says whether a model's reply at a step passes. The models, the sampling
and the snapshots are the engine's side (examples/llm/metal and a client of llama.cpp's server); both call this
command, so both are held to the same rules.

## The task

`xomstep/task/` (kept as `.txt` so that the planted type error is not a file of this repository's own checks):
`scores.xo` with `total`, `mean`, `top` and `summary`; `scores_test.xo` with four tests; `main.xo` printing two
summaries.

- Defect 1, the type check: `mean` calls `xs.length()`. `xo check` reports XO0601 at `scores.xo:14:9` with a
  note and a fix line naming `len`.
- Defect 2, behaviour: `top` starts from 0, so the highest of scores below zero is reported as 0. The test
  "top of scores below zero" fails with `left: 0`, `right: -2`.

The model is told the eight steps in its task message (`TASK` in `steps.xo`), one tool call a turn:

| step | what the reply must be | checked by |
|---|---|---|
| 1 | `read_file` of `scores.xo` | the call |
| 2 | `read_file` of `scores_test.xo` | the call |
| 3 | `run` with `check` | the call |
| 4 | `edit_file` on `scores.xo` | the edit applied, then `xo check` run: 0 errors |
| 5 | `run` with `test` | the call |
| 6 | `edit_file` on `scores.xo` | the edit applied, then `xo test` run: it passes |
| 7 | `run` with `run` | the call |
| 8 | text, no tool call | the program run: its output's lines are in the reply, in order |

Any fix that makes the check or the tests pass counts at steps 4 and 6; an edit of the test file does not.
The plan for the task listed "say which line is wrong" and "the edit passes" as two steps of one turn, and
"run the program and report" as one: here every step is one turn, so the eight are these.

## Three tasks (task #1016)

`XOMSTEP_TASK` picks the task `xomstep` works on. Unset or `scores` is the task above, the first set: its
conversations (`prompts/step-N.json`) and rules are as its runs used them, and selfcheck.sh checks that they
still come out byte for byte.

- `scores2`: the same module, primer and rules; only the task message's step 7 is reworded: "(7) run the
  program: call the run tool with the command `run` (the edit of step 6 has been checked; do not run the tests
  again)". In the first run 13 of 20 replies ran the tests again at step 7; this says how much of that was the
  wording. The new words tell the model what to do about that habit, which is the point of the variant.
- `words`: a second module, ten steps, three defects that depend on Xo's own rules. `xomstep/words/`:
  `words.xo` (`count_of`, `add`, `frequent` over a list of `Entry`), three tests, a `main.xo`.
  - The type check: `count_of` returns `counts.get(word)`, an `Int?` where an `Int` is declared (XO0401; the
    note lists `??`, `?`, `if let` and `match`, not the edit). Rule: an optional value is unwrapped (spec/core.md
    2.5).
  - A test: `add` copies its list into a local and changes the copy, so the caller's list never grows. The same
    lines work on the caller's list in Python, JavaScript, Go or Java. Rule: lists are values, and only a `var`
    parameter is the caller's own variable (spec/core.md 5.1 and 5.2).
  - A test: `frequent` makes a closure over `limit` and assigns `limit` afterwards. Rule: a closure captures
    values when it is created (spec/core.md 3.3).

  Its system turn is `xomstep/primer2.md`: the first primer plus those three rules, each with a short example
  that is not the task's code (967 words). Both models read the same text, so the task measures using a stated
  rule against a habit from other languages, not recall of Xo.

  | step | what the reply must be | checked by |
  |---|---|---|
  | 1, 2 | `read_file` of `words.xo`, then of `words_test.xo` | the call |
  | 3 | `run` with `check` | the call |
  | 4 | `edit_file` on `words.xo` | the edit applied, then `xo check`: 0 errors |
  | 5 | `run` with `test` | the call |
  | 6 | `edit_file` on `words.xo` | the edit applied: fewer tests fail than before it, and the check still passes |
  | 7 | `run` with `test` | the call |
  | 8 | `edit_file` on `words.xo` | the edit applied, then `xo test`: it passes |
  | 9 | `run` with `run` | the call |
  | 10 | text, no tool call | the program run: its output's lines are in the reply, in order |

  Step 6 passes on either failing test's fix; step 8 starts from the reference path (where `add` was fixed) and
  must fix `frequent`. The task message names the command at steps 7 and 9, as scores2 does at its step 7.

`prompts/scores2/` and `prompts/words/` hold their conversations (made with xo at 70ee7c8b99's tree).

## The tools

`read_file {path}`, `edit_file {path, old_text, new_text}` (the old text must occur exactly once), and
`run {command}` with `check`, `test` or `run`. A path names one of the task's four files (as itself, with `./`,
or under the sandbox directory) or the call fails. `run` is one of three fixed command lines, `xo check .`,
`xo test .`, `xo run .`, with the xo named by `XOMSTEP_XO`, under `sandbox-exec`: no network, writes only
inside the sandbox directory (xo's caches, home and temporary files are set there), 30 s. Nothing a model
writes reaches a shell.

## The command

```
xo build -o xomstep bench/xo-multistep/xomstep
XOMSTEP_XO=/abs/path/of/xo ./xomstep fresh STEP DIR     # DIR: the sandbox at the state before STEP
XOMSTEP_XO=... ./xomstep prompt STEP DIR                # the conversation before STEP, as JSON
XOMSTEP_XO=... ./xomstep check STEP DIR < reply.json    # {"pass": .., "why": .., "result": ..}
XOMSTEP_XO=... ./xomstep reference STEP                 # the reference path's reply at STEP (not the last)
XOMSTEP_TASK=words XOMSTEP_XO=... ./xomstep prompt 10 DIR   # another task of the set (scores2, words)
```

A reply is `{"text": ..., "tool": NAME or null, "args": {...}}`. `check` carries the reply's tool call out in
`DIR`, which must be at the state before the step (`fresh STEP DIR` first: a branch starts exact; the caches in
`DIR` stay, so only a directory's first build is cold). `result` is what the tool gave, for a harness that goes
on along the model's own path. `fresh` refuses a directory that holds anything but the task's files.

`prompts/step-N.json` are `prompt N`'s output with xo at b3399a7683: `{"step", "tools", "messages"}` in
OpenAI's shapes (a call's `arguments` is an object, not a string), the system turn `xomstep/primer.md` (about
700 words of Xo for a model that has not seen it), the task, then each earlier step's reply on the reference
path with its tool's real result. They are the same text for every model; regenerate them only with the task.

## The runner

`xomrun` (bench/xo-multistep/xomrun, task #1015) sends each step's conversation to a served model once a seed
and checks every reply with `xomstep`:

```
xo build -o xomrun bench/xo-multistep/xomrun
XOMSTEP=/abs/xomstep XOMSTEP_XO=/abs/xo XOMRUN_BOX=/abs/sandbox ./xomrun messages http://127.0.0.1:8092 ink2-mini out.jsonl steps=1-8 seeds=1-10 label.engine=COMMIT
XOMSTEP=... ./xomrun chat http://127.0.0.1:8080 qwen out.jsonl temperature=1.0 top_p=0.95 top_k=20
```

- `messages` is Anthropic's `POST /v1/messages` (examples/llm/chat's serve.xo, Inkling). The system turn and
  the conversation's last block carry a `cache_control` mark: the server keeps a state at each, so every branch
  of a step goes back to it and costs only its own tokens. The request asks with `"xo_ids": true` for the
  reply's token ids and the prompt's token count, which that server then adds to its answer.
- `chat` is OpenAI's `POST /v1/chat/completions` (llama.cpp's server started with `--jinja`, Qwen), the tools
  sent as tools, `presence_penalty` 0 and `repeat_penalty` 1.0 said outright.
- One JSON line a branch is appended to the output: `step`, `seed`, `pass`, `cut` (the reply ended at
  `max_tokens`: the model did not get to end, which is counted apart from a failed step), `why`, `error` (the
  server or the sandbox failed: the branch is not judged), `stop`, `calls`, `seconds`, the token counts, the
  sampling settings, `reply` (what xomstep checked), `thinking`, `reply_ids`, and every `label.NAME=VALUE`
  given (the engine's commit and settings, the same on every line of a run).
- The seed is the request's: serve.xo draws from its own generator seeded by it, one number a token, so
  "seed 3" means that server's third stream, not another program's.
- `effort=NAME` asks a `messages` server for a thinking effort (serve.xo takes it as `"xo_effort"` and
  writes Inkling's effort line: none, minimal, low, medium, high, max); every line carries `effort` and
  `thinking_chars`. `steps=1-10` for a task of ten steps (the task itself is xomstep's, by `XOMSTEP_TASK`).
- At the end it prints the table: a row a step with its branches, passes, failures, cuts and unjudged.

Without a model: its unit tests give it scripted servers and a scripted sandbox (the two request shapes, the
two answers, a run with a pass, a failure, a cut and a refused connection); and end to end, chat's `proxy
scenario` playing the reference path's replies, real sandboxes, every branch of the eight steps passes.

## Checked without a model

- `xo test bench/xo-multistep/xomstep`: the rules' shape for every step, paths, edits, the output's report.
- `sh bench/xo-multistep/selfcheck.sh XOMSTEP XO SCRATCH_DIR`: in real sandboxes, for every task the reference
  path passes every step; hand-made wrong replies fail theirs (10 for scores, 1 for scores2, 9 for words) and
  other right fixes pass (one for scores; three for words: a `match` at step 4, the other test first at step 6,
  the closure made after the assignment at step 8); the last conversations hold the errors, the failing tests
  and the output; the first set's eight conversations equal the committed files; and a program that writes
  outside the sandbox and dials a port is refused both.
