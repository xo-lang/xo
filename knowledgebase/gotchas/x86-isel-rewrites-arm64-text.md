# A pass matching arm64 instruction text misses on x86_64

Observed and fixed 2026-12-02 (task #1187, Xo Lang 2).

## Symptom

TestDebugSplitInline passed on darwin/arm64 and linux/arm64 and failed
on linux/amd64: `p label` printed `len: <optimized out>` after the
fix for arm64 (task #1149) had landed. The amd64 location list for
`label` described word 1 only in `rdx` for one instruction, while the
code kept it in `r13` (`movl %edx, %r13d`).

## Cause

The x86_64 backend shares compiler/arm64's machine IR: isel writes
arm64 text (`mov $wd0, $wu0`), and x86.xo's `x86_line` rewrites each
instruction to x86 text (`movl $wu0, $wd0`) before register
allocation. `dv_zext_copies` (freshstr.xo), which runs after register
allocation, matched only the arm64 text, so it found no copies on
x86_64.

## Fix

Match both forms (freshstr.xo). Any later pass that recognizes an
instruction by its text must name the x86 form too, or match on
something x86.xo keeps (kind, defs, uses, flags). Test:
compiler/arm64/zextcopies_test.xo.
