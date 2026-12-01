# A `let` that reused a parameter's name made a GPU test compare garbage with garbage

Status: Observed (2026-11-27, task #1045).

## Symptom

`inkt_attdk_pair(kh, d, keys, first, ring)` in xo-lang/llm:engine/metal/inkfuse_test.xo compares two kernels bit
for bit. A copy of it for half caches added two buffers named `kh` and `vh`. The test passed for IEEE half
and was pushed. The same test with bfloat16 caches failed, but only in some orders of the suite, and passed
with any tolerance.

## Cause

`kh` was already the function's parameter, the number of key and value heads. `let kh = mg.xg_alloc(...)`
shadowed it with a buffer handle, and the lines after it used `kh` both as the buffer and as the head count
(the dispatch's grid and a kernel parameter). Both kernels then ran with a wrong head count over memory past
their inputs. They agreed whenever that memory held the same bytes for both, which it did for half and did
not always for bfloat.

Xo allows a `let` to shadow a parameter of another type without a diagnostic.

## Fix

The buffers are `khb` and `vhb`. When copying a test helper and adding names to it, check each new name
against the parameter list; a bit-for-bit test that passes proves nothing if both sides read the same
garbage, so keep the "how many values are not zero" count in the result and expect it.
