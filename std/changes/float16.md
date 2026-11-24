# std/float16 changes

## 2026-11-23: perf: bf16_bits rounds a normal value with integer steps

- Kind: perf
- Commit: this commit
- Found by: task #788 (stdproven perf, bench/perf/float16 bf16_narrow)
- Go reference: bench/perf/float16's Go twin, which rounds a bfloat16 from the binary32 bits
- Change: `bf16_bits` of a value in bfloat16's normal range (double exponent 897 to 1150) rounds the fraction to 7 bits, nearest even, with a carry stepping the exponent up to the infinity, in a few integer steps on the double's bits; zeros, subnormals, overflow, infinities and NaNs go to the general narrowing as before.
- Measured: host 1 `xo bench --ab` of bench/perf/float16 bf16_narrow repeated 16 times (a single run is 25 ms, "too short"): cpu_ms 173.7 to 158.5, B/A 0.912 (95% interval 0.899 to 0.917); Mac best of 5 of bf16_narrow: 20 ms to 17 ms, Go 18 ms.
- Test: std/float16_test.xo ("bf16_bits rounds as narrow does, ties and carries included": over 500,000 Float32 values, every exponent, ties and carries)
- Shipped in: not yet released

## 2026-11-23: feature: binary16 and bfloat16 conversions over UInt16 bits

- Kind: feature
- Commit: this commit
- Found by: decision 0755, task #638
- Go reference: none (Xo's own API)
- Test: std/float16_test.xo ("binary16 bits of exact values, the ends of the range and ties" and five more)
- Shipped in: not yet released

New module. `half_bits`, `bf16_bits`, `half_value`, `bf16_value` and the list forms `half_values`, `bf16_values`, `half_list`, `bf16_list`: narrowing rounds once to nearest, ties to even, an overflow is an infinity, widening is exact. The `Float16` and `BFloat16` types do the same as conversions.
