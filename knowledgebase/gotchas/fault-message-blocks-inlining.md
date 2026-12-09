# A fault message in a small accessor kept it from inlining

Status: Observed (2026-12-09, task #1865, from ds-2's #1841 perf rows).

Symptom: std/simd's bulk add bench ran 2.1 times Go's time on linux/amd64, 57% of it in
prelude `view_at[Float32]`: the bench's `main` called it once per element, while the same loop in a
small function inlined it. A Codegen pattern on a one-loop function passed at the base.

Cause: view_at built its index fault's message inline (`"index ${i} out of range ..."`), which put it
over the arm64 inliner's INLINE_MAX_INSTRS (40). A function over that is inlined into loops only at
the first INLINE_LOOP_SITES (8) loop sites of a caller, and the bench's `main` had more, so its later
loops kept the call (compiler/arm64 inline.xo; the amd64 path shares it).

Fix: the message moved to `view_index_fault(i, n)` (and `numbuf_index_fault` for NumBuf), so the
accessor is a bounds test, a cold call and the load. Write a small hot accessor's fault as a call of a
separate function taking the values, not an interpolated string. Guard: test/codegen/viewatinline (ten
loops in one function, no call of view_at on arm64 and amd64; fails at the base).
