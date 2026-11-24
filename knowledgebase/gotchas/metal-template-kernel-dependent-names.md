# A Metal template kernel needs `.template` before a dependent member template

Status: Observed 2026-11-23 (task #819, decision 0766).

## Symptom

Kernels that compiled as separate copies fail once folded into one
`template <int T0> kernel void ...` with host_name instantiations:

    moe.metal:1502:16: error: use 'template' keyword to treat
    'get_destination_cooperative_tensor' as a dependent template name

Every kernel in the library fails to build (the whole source is one
library), so a single folded kernel breaks model load.

## Cause

C++ rules: inside a template, `op` has a type that depends on a template
parameter (its descriptor uses `T0`), so `op.get_..._cooperative_tensor<
...>()` parses `<` as less-than unless marked as a template.

## Fix

Write `op.template get_destination_cooperative_tensor<...>()` (and the
same for `get_left_input_cooperative_tensor` and
`get_right_input_cooperative_tensor`). The keyword is also valid outside
a template, so the kernels/*.metal files use it everywhere. Two folded
groups can also want the same template name; give each a distinct one
(`redefinition of 'wq_n'`). kernels_test.xo compiles every kernel in
every mode and catches both.
