# amd64: a load moved below a check that its landing pad needs

Observed, fixed 2026-12-24 (progen.Cleanup, seed 2611714, `--backend=amd64`,
debug and release; arm64 and LLVM were right).

## Symptom

A closure with a `defer` that reads a captured list crashed with SIGSEGV
at the address of its own code when an earlier index check failed
(`out[at[k & 1] & 1]` with `at` too short). The register that should have
held the list still held the caller's value.

## Cause

Two passes, each right alone. `x86_merge_blocks` joins the blocks between
bounds checks, so a check's way to its landing pad starts in the middle of
a block. `x86_sink_loads` then moves a load down to its first reader in the
block, and looked at that block only: the capture's load went below the
first check, and the pad, which reads it too, ran without it. Turning off
either pass hides the bug.

## Fix

`x86_sink_loads` (compiler/arm64/x86.xo) stops at an instruction that can
fault when any other block reads the loaded register. A load read only in
its own block still moves past checks (what the pass is for: bigmod's
rows). Golden `deferred_capture_after_fault`.

## Rule

After `x86_merge_blocks` a block has exits in its middle. A pass that moves
a definition down, or a write up, past an instruction with `IF_HAS_FAULT`
must ask whether another block reads the register. The same family:
[arm64-pad-behind-inlined-no-return.md](arm64-pad-behind-inlined-no-return.md).
