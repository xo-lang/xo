# Two documents' saved states put together (task #1003, 2026-11-26)

Can a model answer from two documents that were each read and saved on their own, their saved states put
together afterwards, as it does when it reads both in one prompt? The test is bench/snapcompose, committed
before any run (082e1c2824): two generated documents (A: who leads each of 60 depots; B: each of 90 people's
city and desk extension) and 20 questions that need one fact from each ("What is the desk extension of the
person who leads depot X?"). Inkling 2 Mini (oQ4e) on the Xo engine (examples/llm/metal/ink.xo at main
03b30432d8), greedy, at most 400 new tokens, the reply ended at the end of sampling token; every run with
`XO_INK_GROUP=0` and `XO_INK_BATCH=64` (the same in all conditions). Run 17:22 to 17:33 through
bench/qwen-lowbit/guard.sh; not timing rows.

| condition | what the model holds before the question | passed of 20 | replies cut at 400 tokens |
|---|---|---|---|
| R, reference | A and B read together in one prompt (restored exactly from one snapshot) | 20 | 0 |
| C, composed | A restored from its own snapshot, then B's own snapshot appended (`XO_INK_SNAP2`) | 18 | 2 |
| S, single | A only | 0 | 20 |

- S is the floor: without B no question can be answered, and every reply runs to the limit looking for it. So
  the questions do need both documents.
- C answers 18 of 20 with the right four digits. Its two misses are not wrong answers: both replies were still
  listing the documents' lines in their thinking when the 400 tokens ran out. Composed replies are longer than
  the reference's (median 206 tokens against 168), so the model works harder from a composed state, and a
  larger limit is the first thing to try (not run: the limit was fixed before the run).
- What "composed" is: B's snapshot was written from a prompt that held B alone, so B's keys and values were
  made without seeing A. Appending puts B's 1,928 positions after A's 1,964 in the four layers that attend over
  everything, and B's recent positions into the 20 windowed layers' rings (Ink.snap_append). Positions in this
  model are relative, which is what lets a document's state be moved.

Sizes and times (the engine's own lines; one run each, not rows): snapshots of 489 MB (A, 1,964 positions),
487 MB (B, 1,942) and 615 MB (A + B, 3,892), float32. Reading A + B whole: 37.3 s (this engine reads a prompt at
about 9 ms a position with these settings). To the first token of an answer: R 0.50 s (restore 0.11 s), C 0.57 s
(restore 0.09 s + append 0.09 s), against 37 s for reading both documents again.

What this does and does not show: on this set, two documents saved separately can be used together at a cost of
at most the two unfinished replies, with nothing trained and no change to the model. It is one model, one pair
of short synthetic documents (about 1,950 tokens each, facts a line), one order (A then B), 20 questions of one
shape, greedy decoding. Not yet tried: the order B then A, three or more documents, long or prose documents,
questions that need reasoning across documents and not a lookup in each, a larger token limit, and whether the
gap grows with the documents' length.
