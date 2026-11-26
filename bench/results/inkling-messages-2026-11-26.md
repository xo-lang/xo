# Can Claude Code drive Inkling 2 Mini through the messages endpoint? (task #1006, 2026-11-26)

Question (owner, xw decision #444: Claude Code stays the harness): `examples/llm/chat` serves Anthropic's
messages endpoint over the engines of `examples/llm/metal`. With Inkling 2 Mini behind it (`metal/inklm.xo`),
does a tool-using conversation work, and what stands between that and a Claude Code session?

Answer: the conversation works, and the one thing that stood in the way was not in the server. A request with a
tool gets a thinking block and a `tool_use` block; the tool's result gets a streamed answer that quotes it; the
same request again is answered from a kept state in 1.1 s. Claude Code itself runs against the endpoint. But its
first request is 15,614 tokens in Inkling's format, and the engine read a prompt a token a batch (about 18 ms a
token in the first runs, 20 ms on a 2,949 token prompt), so that first read was about 5 minutes. After it, a
state kept at the request's `cache_control` mark answers: a second conversation on a marked 2,937 token system
prompt took 1.6 s where the first took 61 s. Reading a prompt in batches of positions (task #1012) landed
the same day, and with it a Claude Code session ran on the model: a file read, edited and type checked in five
requests, the first reading 15,671 tokens in 3.4 minutes and the later ones taking 2.5 to 5.8 s each (the last
section).

## The runs

Mac Studio, the Metal engine as of c69bd2a67a (6bf6c02915 for the first run), one model process at a time under
`bench/qwen-lowbit/guard.sh`; peak footprint 16.0 GiB, no swap growth. Not timing runs: seconds are wall time of
one request each, there to show which requests read a prompt and which do not.

### A tool-using conversation (server at 0ab1430c15)

Three requests to `POST /v1/messages`, one tool declared (`Read`), a one line system prompt.

| request | prompt tokens | read now | from the kept conversation | generated | seconds | reply |
|---|---|---|---|---|---|---|
| 1. the question | 162 | 162 | 0 | 58 | 3.93 | a `thinking` block, then `tool_use` `Read` `{"file_path": "/work/notes.txt"}`; `stop_reason` `tool_use` |
| 2. the tool's result, streamed | 253 | 33 | 220 | 48 | 1.51 | 50 events: a `thinking` block, then text "The file says the design meeting moved to Friday at 3pm in room B, and that you should bring the benchmark results."; `end_turn` |
| 3. request 1 again | 162 | 1 | 161 | 58 | 1.11 | the same blocks as request 1 |

Request 3 is the cut back: the conversation held request 2's tokens, and the server went back to the state kept
one token before request 1's end. The first run of this table had the state kept at the prompt's end, one
position past every such cut: request 3 then went back to the empty state, read 161 tokens again and took
3.92 s. That was a bug in `inklm.xo`, fixed with a test that fails on the old keep point (`ink_test.xo`).

### A system prompt with a cache_control mark (server at ca7098eb84)

A system prompt of 156 rules ("when asked about item N, answer with the single word W"), 2,937 tokens with the
format's lines, marked at its end as Claude Code marks its own; three requests, each one question.

| request | prompt tokens | read now | held | newly kept at the mark | generated | seconds | reply |
|---|---|---|---|---|---|---|---|
| A. item 3 | 2,949 | 2,949 | 0 | 2,937 | 51 | 61.36 | thinking, then "delta" (right) |
| B. item 20, another conversation | 2,949 | 3 | 2,946 | 0 | 58 | 1.63 | thinking, then "umber" (right) |
| C. item 3 again | 2,949 | 3 | 2,946 | 0 | 51 | 1.46 | the same blocks as A |

A's read is 20.4 ms a token. B shares the system prompt and the question's first words with A and leaves it
9 tokens after the mark: the state kept at the mark is the only kept state at or before that point (the one kept
for A's end is 2 tokens later), so B went back to it and read 9 tokens again and 3 new ones. Without the mark's
state B would have started from the empty state, as A did. The usage reports it as Anthropic's does:
`cache_creation_input_tokens` 2,937 on A, `cache_read_input_tokens` 2,946 on B and C.

### What Claude Code sends

One `claude -p "say hi"` against `proxy script ink` (no model: a fixed reply; sizes logged, no headers and no
bodies; the owner's decision #459), counted with the model's own tokenizer:

| part of the request | tokens in Inkling's format |
|---|---|
| its 12 tools, declared | 9,011 |
| its system prompt | 6,148 |
| the messages (the question and what Claude Code adds to it) | 443 |
| all, with the format's own lines | 15,614 |

65,140 bytes of JSON, `stream` true, one `cache_control` mark, at the system prompt's end (15,171 tokens before
it). Claude Code printed the scripted reply: the endpoint's events are what it expects.

So: 8,192 positions refuse the request and 16,384 leave 770 for the conversation, hence `XO_INK_POS`'s default
of 32,768. And the mark is where a kept state pays: every conversation Claude Code starts shares those 15,171
tokens, and a state kept there (`Engine.mark`, about 1.4 GB) is what a new conversation starts from.

### A Claude Code session on the model (task #1013; server at b3399a7683, the engine's batched read at 03b30432d8)

One `claude -p` task in a throwaway sandbox (the owner's decision #463), tools limited to Read, Edit and
`xo check`: "main.xo does not pass the type check; read it, fix it with Edit, run xo check, say what you
changed". The file called `os.stdio.prinln`. Before it, the same task against `proxy scenario` (four scripted
replies, no model) showed that Claude Code takes the endpoint's tool loop: Read, Edit, Bash, a last line, the
file fixed.

On Inkling 2 Mini, one run: Claude Code ended with "Fixed: renamed `prinln` to `println` in main.xo:4;
`xo check .` now passes with 0 errors.", the sandbox's main.xo was fixed, and `xo check` there gives 0 errors.
Five requests, 224 s in all, peak footprint 20.4 GiB:

| request | prompt tokens | read now | held | generated | the request's time |
|---|---|---|---|---|---|
| 1 | 15,671 | 15,671 (15,167 kept at the system prompt's mark) | 0 | 69 | 204.8 s, 202.6 s of it the read |
| 2 | 15,885 | 145 | 15,740 | 57 | 4.4 s |
| 3 | 16,061 | 119 | 15,942 | 113 | 5.8 s |
| 4 | 16,273 | 102 | 16,171 | 59 | 5.8 s, 2.0 s of it a cut back to a kept state |
| 5 | 16,389 | 57 | 16,332 | 42 | 2.5 s |

- The first read is 12.9 ms a position. The engine's own row for its batched read is 6.9 ms a position on a
  5,113 token prompt (task #1012): the difference at three times the length is measured here, its cause is
  not (the share of the eight layer steps that attend over every held position grows with length: likely,
  unverified).
- Four of the five replies ended in a tool call and the fifth was the answer. Which tools were called is not
  in this run's log (the server logged sizes; it logs the calls' names since); the task needs three.
- Request 4's cut: the conversation Claude Code sent back differed from the tokens the model had generated
  (a reply is written again from its blocks), so the server went back to a kept state and read from there.

This is one task and one run: it shows that the path works end to end, and what a turn costs. It does not show
how often Inkling 2 Mini gets such a task right (bench/xo-multistep, task #1010, is for that).

## Not shown

- Generation speed by context length as a row of its own: the session's turns give whole request times at
  16,000 positions, not tokens a second.
- Whether Inkling 2 Mini uses Claude Code's tools well. One tool and one file say nothing about twelve tools
  and a real task.
- The other formats (`stop_sequences` and streamed tool calls are for a format read while it is written,
  Inkling's; Gemma and Qwen3 give their calls at the end of a reply as before).

## Source

Run logs outside the repository (the lead's notes for task #1006): `l1006-serve1` and `l1006-serve2` (the first
table; its figures are the second run's, request 3's 3.92 s the first's), `l1006-serve-marks` (the second table),
`l1006-claude1` (the sizes), `l1013-scenario1` and `l1013-session1` (the session). The server's own
tests need no model: `examples/llm/chat/api_test.xo`, `llama_test.xo`, `serve_test.xo` and
`examples/llm/metal/ink_test.xo`.
