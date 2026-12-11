# A value replaced after rc is placed needs one owner per path

Status: Observed (2026-12-10, task #1952)

## Symptom

A pass that runs at inline time (after rc operations are placed) and
replaces one heap value by new ones builds, but the inlined module fails
verification and the build falls back to no inlining:

- `prof.cstr: b14: release of v214, which is not held`
- `main.run: b47: edge to b45 passes v4461, which is not held`

## Cause

The push_reserve pass (compiler/ssa/pushreserve.xo, derive_len) drops a
loop's string builder and rebuilds the string after the loop with
`rt.rs_set_len(r, n)`, which consumes r (every `rt.rs_*` call consumes its
first argument in rc's modes). Two first attempts broke the counts rc had
already placed for the old value:

- One `rs_set_len` per use: a path that borrowed the string and then
  consumed it (`utf8_valid(s)` then `Some(s)`) consumed r twice.
- Textbook SSA repair (a block parameter wherever the reaching values
  meet, after Braun et al.): the parameter was threaded through joins and
  loops far from the uses, including edges on paths that no longer held
  the string, and each edge argument is a consume.

## Fix

Make one new value per way the old value's live range starts (one
`rs_set_len` on each split exit edge), and give each use the value of
the one exit that reaches it. A block parameter goes only on a join that
several exits reach and that a use is reached through, and the pass
gives up when such a join has a predecessor no exit reaches. Releases
and borrows then see one held value per path, as rc placed them for the
old one. Check a pass of this kind with a self build under
`XO_INLINE_STRICT=1` (xobuild's check does it), not only its unit tests:
the unit tests build functions without rc.

## A parameter on a landing pad (2026-12-11)

The repair above puts a block parameter on a shared fault cleanup, which
is a landing pad. The native backend sent a fault's unwinding (a call's
pad, an inline fault stub) straight to the pad's block, so the moves of
the landing branch's pad edge never ran on that path, and the amd64
sample's region_cross_piece failed to build: "check reads virtual
register 200 before it is written". Fix (compiler/arm64 state.xo
pad_label): a pad edge with arguments gets one cold block of its moves,
and both the unwinder and the landing branch enter the pad through it.
Also check every block the repair walks back through, not only the joins:
a block one exit reaches may also be entered from before the loop.
Goldens pushreserve_pad_fault (a fault with the builder live after the
loop) and region_cross_piece cover it.
An argument a later pass makes after the landing, in the landing's block
(std/bcrypt's crypt: a Str.len parameter beside the string), does not
exist when the fault unwinds; for such an edge pad_label keeps the old
target and the landing branch its own edge moves (the std object build
caught it, `xo dev stdobj --conc=0`; the self build did not).
