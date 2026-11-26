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
XOMSTEP_XO=... ./xomstep reference STEP                 # the reference path's reply at STEP (1..7)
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
- At the end it prints the table: a row a step with its branches, passes, failures, cuts and unjudged.

Without a model: its unit tests give it scripted servers and a scripted sandbox (the two request shapes, the
two answers, a run with a pass, a failure, a cut and a refused connection); and end to end, chat's `proxy
scenario` playing the reference path's replies, real sandboxes, every branch of the eight steps passes.

## Checked without a model

- `xo test bench/xo-multistep/xomstep`: the rules' shape for every step, paths, edits, the output's report.
- `sh bench/xo-multistep/selfcheck.sh XOMSTEP XO SCRATCH_DIR`: in real sandboxes, the reference path passes
  every step, 10 hand-made wrong replies fail theirs (and a second right fix passes step 6), the conversation
  before step 8 holds the check's error, the failing test and the output, and a program that writes outside
  the sandbox and dials a port is refused both.
