# A Metal buffer sized by a runtime batch while the kernel strides it by a compile-time constant

Status: Observed (2026-11-27, xo-lang/llm:engine/metal, task #1020).

## Symptom

The Inkling engine's read batch became settable (`XO_INK_BX`, 1,024 by default, 512 to take less memory).
With `XO_INK_BX=512` a 16,468-token prompt was read "faster" than at 1,024 (12,366 ms against 14,751), its first
token was wrong (167238 where every other run gives 200001) and the last position's stream was nowhere near
the reference. Nothing failed or warned: a kernel that writes past a buffer writes into whatever lies there.
The default run was right, so only a run with the override showed it.

## Cause

The experts' users lists are one buffer of `experts * IKU` values, a count and up to a batch's positions an
expert, and the kernels reach expert e's list at `users[e * IKU]`, with `IKU` a `#define` of the kernel source
(1,025, `INK_BX + 1`). When the per-batch buffers were changed from "sized by the constant" to "sized by the
batch a load asks for", this one went with them: `experts * (bx + 1)`. At `bx` 512 the buffer had 513 values an
expert under a stride of 1,025, so the lists of the upper half of the experts lay past its end.

A buffer's size and the stride a kernel walks it by have to come from the same place. Sizes passed to a kernel
as a parameter (rows, slots, the ring's length) can follow a runtime value; a size the kernel source fixes
(a `#define`, a threadgroup array) cannot, and the allocation must use that same constant.

## Fix and how to avoid it

- The room is one function, `ink_users_room(experts, bx)`, which ignores the batch and says why; a unit test
  reads `IKU` out of the kernel source and checks the room against it for several batches (ink_test.xo).
- `xo-lang/llm:bench/qwen-lowbit/ink_batch_check.sh` ends with a run at `XO_INK_BX=512` whose tokens must be those of the
  token at a time read: the model-level check that caught it.
- When a constant becomes a runtime value, list every kernel-side use of the constant (`grep` the kernel
  sources for the `#define` and for literals derived from it) before changing the allocations, and run the
  model once at a value other than the default.
