# An edge threaded past a block skips that block's reference count ops

Status: Observed 2026-12-10 (task #1925)

## Symptom

Golden binary_codecs failed to build under `XO_INLINE_STRICT=1` (the
scheduled free check at main e5ee29bba5): "the inlined arm64 module does
not verify (2 errors; the first: main: b501: edge to b117 holds {v413:1},
another predecessor {})". Without strict mode the build went on uninlined,
so normal tests passed.

## Cause

ssa nonnan.xo `thread_widen_edges` (task #1872, 1c105dd834) sends a
Float32 round trip's fast edge straight to the branch block's target,
skipping the block that branches on ok. It checked that the skipped
block's other values had no uses. A reference count release (or retain)
has no uses either, so the fast path skipped it and the paths into the
target disagreed on what they held.

## Fix

A pass that moves an edge past a block must check that the block holds
nothing with an effect, not only nothing with uses. The fold now lets the
skipped block hold only its branch and dead `p == p` compares (d2e01be9fb;
test internal/arm64 TestF32ThreadKeepsRcOps). Bisect a strict-verify
failure by building one golden with `XO_INLINE_STRICT=1
XO_BACKEND_CACHE=off` at each candidate commit.
