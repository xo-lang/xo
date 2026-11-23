# std/float16 changes

## 2026-11-23: feature: binary16 and bfloat16 conversions over UInt16 bits

- Kind: feature
- Commit: this commit
- Found by: decision 0755, task #638
- Go reference: none (Xo's own API)
- Test: std/float16_test.xo ("binary16 bits of exact values, the ends of the range and ties" and five more)
- Shipped in: not yet released

New module. `half_bits`, `bf16_bits`, `half_value`, `bf16_value` and the list forms `half_values`, `bf16_values`, `half_list`, `bf16_list`: narrowing rounds once to nearest, ties to even, an overflow is an infinity, widening is exact. The `Float16` and `BFloat16` types do the same as conversions.
