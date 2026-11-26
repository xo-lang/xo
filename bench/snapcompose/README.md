# snapcompose: are two documents' saved states usable together? (task #1003)

A snapshot (examples/llm/metal/ink.xo, `XO_INK_SNAP`) is exact as the prefix it was read as. This test asks what
is lost when two documents are read and saved separately and then put together (`XO_INK_SNAP2`, snap_append: the
second document's long-range keys and values appended after the first's, its recent positions written into the
windowed steps' rings), against the two documents read in one prompt.

- `mk.py`: the fixed test set (seed 1003): `data/doc-a.txt` (who leads each of 60 depots), `data/doc-b.txt` (each
  of 90 people's city and desk extension), `data/questions.jsonl`: 20 questions that need one fact from each
  document ("What is the desk extension of the person who leads depot X?"). Made-up names.
- `mkids.py`: the prompts as token ids for the engine, each part tokenized by itself.
- `score.py`: a reply passes when the text after its last "ANSWER:" is the four digits.

Conditions, the same 20 questions, greedy, at most 400 new tokens, the reply ended at the end of sampling token:
- R (reference): header + A + B + question, the documents restored from one snapshot written after reading them
  together (exact: #1002's check).
- C (composed): A restored from its own snapshot, B's snapshot (written from header + B alone) appended, then
  the question.
- S (single): A restored, no B: the questions must fail here, or they do not need both documents.

The set, the conditions and the scorer were committed before any run of them.
