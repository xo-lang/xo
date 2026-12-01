# Two Metal kernels with the same sum give different last bits

Status: Observed (2026-11-26, task #974, xo-lang/llm:engine/metal/kernels/ds41.metal).

## Symptom

DeepSeek-V4.1-Flash's prompt batch got a kernel (`dsqlinp`) that computed, for 16 inputs at once, the row dot
the single-input kernel (`dsqlin`, through the inline `dsqdot`) computes: the same terms, written in the same
order, with a row's codes unpacked once and reused for every input. The tiny model's tokens were the same in 36
runs. The real model's 30 tokens differed from the 10th on.

## Cause

The Metal compiler is free to contract `a * b + c * d` into fused multiply-adds, and it chose differently in the
two kernels (the loop shapes differ), so the sums differ in their last bits. This model rounds its activations
to coarse grids right after these matrices (the fake quantisation steps), which turns a last-bit difference at a
rounding border into a different value, and that into a different token a few steps later.

## Fix

Have the batch kernel call the very function the single kernel calls (`dsqdot`), once an input, instead of a
re-derivation of its sum: the row is read again from the cache, most of the batch's gain stays (one dispatch and
one pass over the weights from memory), and the values are the same by construction. Check a batch kernel on
the real model, not only the tiny one, and keep a switch that runs the batch through the single kernel
(`XO_DS_FUSE=0`) to tell an ordering bug from a numeric one. GLM-5.3-Flash's `g5qlinp` unpacks once and did give
the same tokens; that engine has no rounding step after its matrices.
