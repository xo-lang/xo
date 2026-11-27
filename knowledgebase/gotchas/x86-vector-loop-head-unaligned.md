# An x86-64 vector loop ran 1.41 times as long when unrelated code grew

Status: Observed (2026-11-24, task #713 stage 5, linux/amd64).

## Symptom

`xo bench --ab` of veckern xor_mask on linux/amd64 gave B/A 1.409 (1.398
to 1.422) for a change that did not touch that kernel's loop: the change
added an AVX2 body to Bytes reductions (another template), and xor_mask
is a byte store loop. The store loop's instructions, and the 80 lines
around them, were the same in both builds' `xo asm` output; the function
they are inlined into had about 80 more lines in front of them.

## Cause

The vector loops are single templates (compiler/arm64 vecloop.xo), a
few instructions with the compare and branch at their end, and their
head labels had no alignment. Where a loop's head and its closing branch
fall against 32 and 64 byte boundaries is then decided by whatever code
comes before it, so any change earlier in a function can move a hot
loop's time. Shown by two more `--ab` runs of xor_mask with only
`.p2align 5` added in front of that loop's head:

- against the slow build: 25.43 to 17.78 ms, B/A 0.699 (0.673 to 0.746);
- against the build from before the unrelated change: 17.51 to 17.34
  ms, B/A 0.99 (0.983 to 1.014).

The runs are short (about 20 ms; `--ab` marks them "too short"), but the
intervals are narrow and the three results agree.

## Fix

Every x86-64 vector loop head has `X86_LOOP_HEAD` (`.p2align 5`) in
front of its label; the padding is nops on the way in, never inside the
loop. test/codegen's seven loop fixtures have an amd64 pattern for it.

When a kernel's time moves on a change that did not touch its code:
compare the two builds' `xo asm` for the loop first. Equal code with a
different time is placement, not the change.

Not done: the arm64 templates (fixed 4 byte instructions; no such
effect was measured there), and loops the backend emits outside the
vectorizer's templates.
