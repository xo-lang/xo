# A golden's failure showed no diff: its output has NUL bytes

Status: Observed (Xo Lang 1, 2026-12-14, tasks #2172 and #2178)

## Symptom

A census of the LLVM output goldens on native riscv64 listed sort_str as
failing with an empty diff, and it read as a flake; 20 runs later it
failed every time, on the bug that broke the other 28.

## Cause

sort_str prints NUL bytes. diff then prints only "Binary files differ",
and a report that keeps diff's `<` and `>` lines keeps nothing.

## Fix

Compare with cmp and, when either side holds a NUL, report the first
differing byte and a hex window of both sides:
`scripts/lead/riscv64-tier.sh --mismatch WANT GOT` (the riscv64 step
uses it; riscv64_tier_test.sh covers it). cmp counts bytes from 1, od's
`-j` from 0.
