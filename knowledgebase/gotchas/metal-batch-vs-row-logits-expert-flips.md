# Inkling nb=8 against one row decode: logit gaps of 1 to 20 are routing flips, not a kernel defect

Status: Observed (2026-11-27, task #1050, notes/xo-lang-1/p1050-logdiff-2026-11-27.md).

Symptom: speculative verify (nb=8 batch, XO_INK_SPEC=1 or 2) and plain one row decode pick different tokens at a
near tie (xo-ai's token 133 at 2,782 tokens: plain margin 0.328, nb=8 gap 0.625), under one engine default and not
another. Over 304 rows the logit gap between the two paths has p99 0.7 to 4.5 and a maximum of 8 to 20 logits,
far above float rounding.

Cause: not a kernel defect. In 149 to 215 of 304 rows at least one of the 44 expert layers picks another expert in
the batch than in the one row step (the router's 8th and 9th scores are close and the two paths sum in another
order and keep other bfloat roundings). A flipped pick moves the logits by whole logits: 228 of 229 rows with a
gap over 1 had a changed pick (the exception, 1.01, is one row at 16,468 tokens). Rows without a changed pick stay
under about 0.5. Changing a kernel on the nb=8 path (the values bits) reshuffles which rows flip, so a divergence
that appears or disappears with a new kernel is not evidence for or against that kernel.

Fix: gate on exactness where it is exact: the speculative run equals the verify-only run (same nb=8 batches, check2).
Against plain one row decode only report the first divergence with the plain margin and the number of layers with
another expert (check1 is informational). Quality is the answer set's job. XO_INK_LOGDIFF=T (ink.xo, with XO_INK_SPEC=1)
measures the gaps and the changed picks per row.
