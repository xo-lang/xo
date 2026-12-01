# A Metal kernel that added the same numbers in the same order gave other bits, and its unit test passed

Status: Observed (2026-11-27, task #1035, Inkling 2 Mini on an Apple M5 Ultra).

## Symptom

`ikx13fw` and `ikx2fw` (never in the repository) were twins of the experts' kernels `ikx13f` and `ikx2f`: a
thread made one block of 16 codes with the same function (`ikfpblk`), stored the block's value to threadgroup
memory, and each lane then added its own blocks' values in the old order before the same `simd_sum`. A unit
test compared them with the old kernels on made-up rows, 2,304 and 1,280 codes wide: not one differing bit.

On the model the last position's stream differed from the default's by 2.9e-7 of its norm at layer step 13 of
48 (the 100 generated tokens were equal; xo-ai's `xw2.sh` rows, 2026-11-27). It was also 5.7 ms a token
slower, 60.6 to 45.1 tokens a second, so it was dropped; but with a gain it would have looked ready.

## Cause (a reading, not proven by a disassembly)

The old kernel adds a block's value where it is made, `acc += ikfpblk(...)`, with `ikfpblk` ending in
`return es * d`. The shim compiles kernels with Metal's default math mode (`xometal.m`: `MTLCompileOptions`
with `mathMode` left alone unless `XO_METAL_MATH=safe` or `relaxed` is set), under which the compiler may fuse
a product with the add that follows it and reorder a sum. The twin's block value went through memory first, so
`es * d` was rounded to a float before the add: another operation, although the source "adds the same numbers
in the same order".

The forms that did hold on the model (stream difference 0 at every step: the router `ikrouterw`, the gate
`ikctlogw`, the softmax kernels) write each add as the old kernel writes it: `a += w * x` with both factors in
registers, or a plain `sum += e`.

A second twin (2026-11-27, also dropped: it was 4% to 17% slower) handed each block's sum and scale to the
adding lane in registers (`simd_shuffle_down`) and wrote the add as the old kernel does, `acc += scale * sum`:
its logits equalled the default's in every byte on the model. So the memory round trip was the difference.

## Fix

- When a kernel is rewritten to keep its bits, write every add as the old kernel writes it, product and add in
  one expression where the old one has them so; do not pass a product through memory or a function result that
  the old kernel fuses.
- A unit test on made-up data is necessary and not enough: before a rewritten kernel becomes a default, compare
  the model's stream at every layer step (`XO_INK_DUMP=1`) or every generated step's logits byte for byte
  (`xo-lang/llm:bench/qwen-lowbit/ink_fuse_check.sh`) at a short and a long prompt.
- Make the unit test able to see a sum's order: made-up values built with divisors that are powers of two
  (`/ 8.0`, `/ 4096.0`) give sums that are exact in float32, so any order has the same bits. The router's
  rewritten kernel passed its test with a deliberately reversed order until the test's divisors were changed
  to 7, 13, 4099 and the like (inkfuse_test.xo); then the reversed order failed and the right one passed.
- Whether the engine should compile its kernels in the safe math mode at all is the owner's question (it
  changes the output of every kernel and their speed); see the task's report.
