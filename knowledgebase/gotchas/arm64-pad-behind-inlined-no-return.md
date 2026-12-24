# Deferred code after a fault in an inlined callee read a wrong register

Status: Observed and fixed (2026-12-24, a table of failing operations
repeated in deferred code; then progen.Cleanup seeds from CleanupRepeats)

Symptom: on the native backends (arm64, amd64 and riscv64 share the code)
deferred code gave a wrong value when the fault came from an inlined
callee. LLVM and wasm were right. Two shapes, both in the golden
`deferred_after_inlined_fault`:

- The callee computes after a call that faults what the deferred code
  computes too (`let p = deep(xs, b)  let q = (a & 255).wrapping_mul(77)`,
  and `defer { seen.set((a & 255).wrapping_mul(77)) }`): the deferred code
  took the callee's register, which was never written.
- The callee's way from the fault never returns (the message and the
  raise of a failed `Int8(a)`, or a loop with no exit): a register that
  only the deferred code still reads (`a`) was used again on that way.

Cause: a call that can fault is followed by its `rt.landing` check, and
the pad (the deferred code) is a successor of the check's block. Inlining
puts the callee's blocks in the call's place, and its faults go to the
same pad, from the middle of their own blocks, which the edges do not
show. So `cse` thought the callee's blocks dominate the pad, and the
register allocator, on a way that never comes to the check, that nothing
reads `a` any more. An earlier case of the same gap:
[arm64-landing-behind-dead-check-block.md](arm64-landing-behind-dead-check-block.md).

Fix: `ssa.dominators` counts a fault's way from its own block to the pad
(`land_outs`), and `cse` and the native memo ask `left_by_fault` before
they use what a dominating block made after a value that may fault.
`pad_edges` (compiler/arm64/padedges.xo) gives a block whose pad no path
reaches an edge to it, taken by the unwinder only.

Avoid: "a dominates b" says that a's block was entered, not that it ran
to its end. A pass that reuses a value of a dominating block, or that
walks edges for liveness, has to count the ways out in a block's middle
(`pad_of`), not just the branch on `rt.landing`.
