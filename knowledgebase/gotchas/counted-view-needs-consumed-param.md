# A view that takes a count of a borrowed list does not stop in-place writes

Status: Observed (2026-12-09, task #1869)

## Symptom

A zero-copy `view_of` that took one more count of the List's object
(`rc.inc`) and returned a Bytes view of its elements showed later writes
to the list: `var xs = mk(1000); let v = view_of(xs); xs[0] = 77` left
`v[0] == 77` on arm64 and LLVM. The leak check stayed clean.

## Cause

Borrow inference (compiler/ssa rc.xo `infer_borrows`) marked `view_of`'s
parameter borrowed, since no path of its body consumed the list. A caller
that lends a list it proved unique (decision 0322's facts: `mk` returns a
new list) keeps it unique (rc.xo `uniq`), so `xs[0] = 77` is a plain store
with no count test, whatever counts the callee added at run time.

## Fix

The callee must consume the parameter on every path, so the caller
retains a list it uses again and its next write sees a shared list and
copies: `view_of` stores the list in a `ListHold[T]` struct on both of its
paths (std/native/prelude.xo). A last use is moved, so no count and no
copy. Guard: golden `view_of_lend` (writes after the view: local, `var`
parameter, borrowed, struct field, tasks).
