# Deferred code read past a list's end after the index check failed

Status: Observed and fixed (2026-12-24, progen.Cleanup seeds 1051852 and
1050831)

Symptom: on the native backends (arm64, amd64, riscv64 share the code) a
function whose deferred code repeats an index the body had checked,

```
defer { seen.set(xs[k]) }
let a = xs[k]
let b = xs[k + 1]
```

stored a value from past the end of `xs` when `k` was out of range, or
crashed. LLVM and wasm faulted in the deferred code, as they should.
Turning `cse` off hid one case, since it made the two indexes two values.

Cause: the per block memo (compiler/arm64/opt.xo) holds what a block
proved, a passed bounds check among it, and a block starts from the memo
its immediate dominator had at its end. A landing pad's block starts
empty, since the operation that faulted did not finish. Two operations
that can fault have two pads, and the deferred code both run is a join of
them, whose immediate dominator is the block of the first operation. The
join took that block's end memo, "k is below the length" included, though
one way in is the failure of that very check.

Fix (compiler/arm64/isel.xo memo_from, past_landing): a block inherits
from its nearest dominator whose end every way in passes. One that ends in
a landing's branch counts only for the blocks its normal successor
dominates; for others the search goes on above it. The SSA cse pass has
the same rule (passes.xo past_twin_landing).

Test: golden `deferred_index_after_fault`.

Avoid: dominance over blocks does not mean the whole dominating block ran
when a fault can leave it in the middle. Any fact kept per block needs the
question "is this block also reached from a pad of that one?".
