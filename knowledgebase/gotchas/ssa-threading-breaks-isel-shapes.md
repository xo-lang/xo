# Jump threading early in SSA breaks the arm64 back end's shape matchers

Status: Observed (2026-12-02, xo-lang-1, task #395).

Symptom: a new pass threading a constant Bool join before cse (ssa
thread_const_bools, for mandel's escape test) made test/codegen fail in
programs it was not aimed at: arith digit_or, condinc count_in and strs
end_trim lost their single-instruction forms (csinc, a range compare,
a `j - 1` load fold), and the scorecard showed strs cut_len 78 to 97
instructions.

Cause: arm64 isel matches whole shapes (range_or_join, cond_inc, the
`j - 1` load fold) that expect the join a `&&`, `||` or `if` expression
makes. Threading the join duplicates the compare into each predecessor,
so the shape is gone before isel sees it.

Fix: thread only where it pays: thread_const_bools threads a join whose
other predecessor computes Float arithmetic that is computed again
elsewhere (the cse it enables), and leaves Int and compare-only joins
alone. Bisect a codegen failure after a new SSA pass with
`XO_PASSES=-NAME` before reading asm.
