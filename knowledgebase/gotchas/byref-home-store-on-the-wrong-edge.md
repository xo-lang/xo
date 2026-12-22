# A frame home written where its old value was still counted on

Observed 2026-12-22, fixed the same day (progen.Aggregate seeds 1695,
2331 and a test written beside them).

Symptom: a program with large structs passed to `var` parameters printed
another value's fields, garbage list elements, or crashed; `--check=free`
reported `a freed block was written after its free`. LLVM was right.

Cause: compiler/arm64/byref.xo keeps one memory (a home) for each large
type in the frame, and a dataflow (`compute_held`) says which value it
holds at each instruction. Three places wrote a home the dataflow did not
know about, or read it past a write:

- a call with a whole value and a field of another value of that type as
  `var` arguments gave both the same home (`slot_mems` and `fslot`);
- a by value argument was passed at the home when a `var` argument was a
  field of the same value (`by_ref_call` looked only at `slot_mems`);
- `edge` ran the stores of a conditional branch's edge in the block before
  the branch, so the other successor's path ran them too; `pad_label` ran
  those of a fault path before the call.

Fix: `call_writes` covers both kinds of `var` argument, and `edge_moves`
returns the stores for the caller to put in the edge's own block.

How to avoid: code for one edge goes in a block only that edge enters.
Anything that writes a home must appear in `compute_held`, and
`g.held.fslot` must be looked at wherever `slot_mems` is. Goldens:
`byref_home_two_args`, `byref_home_overlap`, `byref_home_edge_store`,
`byref_home_settles` (the dataflow itself never settled).
