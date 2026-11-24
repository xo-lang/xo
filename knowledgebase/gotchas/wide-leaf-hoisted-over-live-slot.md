# A spilled vector value took two slots without looking at the first

Status: Observed (2026-11-24, task #909)

## Symptom

Every `xo build --targets=wasip1/wasm` (and any other wasm build) ended
in `fatal error: SIGSEGV ... at address 0x18` in
`wasm.Gen.coalesce_locals (coalesce.xo:271)`, the line `out[k] = 0` of
`for k in 0..w { out[k] = 0 }`, once a function compiled to wasm had 256
locals or more (w of 4 or more, so the store loop's vector loop ran a
trip). `XO_PASSES=-vec_loops` on the build of xo made it go away. Main
was red for the wasm tests after `vec_loops` became the default
(a6f0fb672e).

## Cause

A store loop's vector loop (compiler/arm64 vecloop.xo, decision 0758)
puts each value made before the loop in every lane with a `dup` in front
of the loop: a wide (V register) value. `hoist_invariants` (opt.xo)
moves that pure instruction to the enclosing loop's preheader, where it
is live across the outer loop's calls; V registers are caller saved, so
the allocator spills it.

regalloc.xo gives a wide value two slots, k and k + 1 with k even, and
its search for a free pair was

    while k + 1 < slot_occ.len() && ... (overlaps(k) || overlaps(k + 1)) { k += 2 }

With an odd number of slots so far the last one is never looked at: with
one slot in use, `k + 1 < 1` is false at once and the value takes slots
0 and 1 whatever slot 0 holds. In coalesce_locals slot 0 held the list
`out` (`ldur q30, [sp, #8]` and `ldr x16, [sp, #8]` read one place): the
spill wrote 16 bytes of zeros over the list, and the scalar loop behind
the vector loop stored through a null list.

Wide values had been spilled only by SLP (decision 0323), block local
and rarely across a call, so the search had not met an odd count with an
occupied last slot before.

## Fix

The search looks at slot k whenever it exists and at k + 1 when that
exists too. Test: internal/llvm/testdata/golden/vec_leaf_hoist, a data
flow loop with a call and `out[k] = 0` in it, reduced from
coalesce_locals: built by the compiler before the fix it faulted (exit
139); after it, it prints what `XO_PASSES=-vec_loops` prints, with the
vector value still hoisted and spilled (`ldur q30` in `xo asm
--fn=flow`).

A first fix kept `hoist_invariants` from moving wide values. It cleared
the fault and hid the cause, and was dropped: whether a vector loop's
leaf should stay in front of its loop (a register) rather than be
hoisted (a spill, reloaded each trip) is a speed question with its own
measurement.

## The trap in checking the fix

`go run ./scripts/xobuild` builds bin/xo from the tree's sources with an
earlier xo (the checkout's earlier bin/xo or the newest cached build).
A code generation bug lives in what that earlier xo emits, so the first
bin/xo after the fix is the fixed sources compiled by the buggy
compiler: it compiles other programs correctly (its logic is fixed) but
its own coalesce_locals is still the bad code, and it still faults on a
wasm build. The fix shows one stage later: `bin/xo build -o bin/xo-s2
compiler/xo`, then use bin/xo-s2 (or `XO_SEED=/path/to/a/release/xo`
with an empty `XO_CHECKOUT_CACHE`). For the same reason a bisect of such
a fault over commits names the builder each commit happened to get, not
a commit: here it pointed at two std commits. Two checks were wrong for
this reason before it was seen (task #909's log).
