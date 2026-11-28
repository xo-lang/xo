# Metal: the same iksitu expression gives different bits in a different inlining context

Status: Observed (2026-11-28, task #1051)

Symptom: ikxqfa (the w13 product with the SwiGLU activation as its epilogue) differed from ikxqfn followed by
ikxactn in 128,473 of 4,718,592 outputs, single bfloat steps in about 2.7% of values, though both run the same
`iksitu(c * k, c' * k)` source.

Cause: the Metal compiler compiles the expression differently depending on where it is inlined (what it can
prove about the operands), so the rounding of the exp/tanh steps differs.

Fix tried and rejected: one shared noinline function for ikxacth, ikxactn and ikxqfa made all three equal but
shifted the default path against main (KL 3e-3, 24 of 100 tokens differ).

Fix kept: ikxacth and ikxactn stay as on main; ikxqfa stages its raw accumulator through
`threadgroup volatile float ikxa_s[256]` so its inputs are opaque like ikxactn's loaded values. A non-volatile
staging array does not keep the bits (unit test fails again with the same 128,473 differences).

How to avoid: when fusing an epilogue into a kernel, assert bit equality with the unfused pair in a unit test
(ink_test.xo, "ikxqfa gives the bits of ikxqfn and ikxactn") before any timing.
