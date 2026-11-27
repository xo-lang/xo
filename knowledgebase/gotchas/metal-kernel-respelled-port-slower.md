# A Metal kernel ported "in our own words" ran 1.8 times slower than the reference text

Status: Observed (2026-11-27, the Mac Studio, task #1045).

## Symptom

`ikattfa`, a port of mlx-lm's `relative_attention` kernel (the one pass prefill attention: `simdgroup_matrix`
8 by 8 products, threadgroup tiles in half, an online softmax), was written from the method: the same tiling,
fragments, barriers, loop bounds and order of sums, with Xo's names, unsigned indexes and Xo's buffers. Its
unit test passed and the model's text measure was right. It ran 19.4 ms a dispatch (1,024 query rows over
16,384 keys, 24 heads of 128) where mlx-lm's own kernel takes 10.6 ms.

## What it was not

Each of these was measured and moved nothing: the read's batch size (2,048 positions), the caches' layout
(copied into mlx-lm's), the Metal math mode (safe, relaxed, fast), the language version (4, 3.2, 3.1), scalar
against vector loads of the caches, runtime parameters against compile-time constants.

## Cause

Not found. xo-ai's cut settled where it was: mlx-lm's own text, wrapped as a kernel in a scratch file outside
the repository and run through Xo's shim (the same compile options and dispatch), took 10.6 ms. So the
slowness was in the text of the port. Substituting Xo's inputs into the reference text one at a time (the
caches' ring and row layout, float32 queries, a float32 store, runtime sizes) kept it at 10.9 ms each time.
Some spelling inside the block loop compiles to something much slower, and reading the two texts side by
side did not show which.

## Fix

`ikattfa` and `ikattfak` are the reference kernel's text with only its inputs substituted (with its license
notice): 10.9 ms on half caches, 11.9 ms on float32 caches.

When porting a GPU kernel whose speed is the point:

- Start from the reference text verbatim and substitute the inputs, one at a time, timing after each.
- Time the kernel alone on the real shape before any model run (`metal fabench` for this one), next to the
  reference timed the same way; a unit test and a correct model measure say nothing about speed.
- If a port is slower, run the reference text through the same compile and dispatch first: that one run
  separates "the text" from "the build", which a week of reading would not.
- A reference under another license stays in a scratch file outside the repository until the port carries
  its notice.
