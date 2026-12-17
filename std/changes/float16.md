# std/float16 changes

## 2026-12-16: feature: is_normal, is_quiet_nan, from_nan32ps, Precision and precision_from_float32 (task #2361, decision #931)

- Kind: feature (task #2361, decision #931)
- Commit: this commit
- Go reference: x448/float16 v0.8.4 Float16.IsNormal, Float16.IsQuietNaN, FromNaN32ps, ErrInvalidNaNValue and PrecisionFromfloat32 (TestIsNormal, TestIsQuietNaN, TestFromNaN32ps, TestPrecisionFromfloat32)
- Change: `is_normal` and `is_quiet_nan` test a binary16's bits; `from_nan32ps` converts a binary32 NaN keeping its sign, signalling/quiet bit and payload (an empty payload gets the lowest bit; a non-NaN gives 0x7c01 and `Float16Err.InvalidNaNValue`, whose display is Go's message); `precision_from_float32` returns the `Precision` enum (`Exact`, `Unknown`, `Inexact`, `Underflow`, `Overflow`) without converting.
- Test: std/float16_test.xo "is_normal: zero, infinity, NaN and subnormals are not normal", "is_quiet_nan: a NaN with its quiet bit set", "from_nan32ps keeps a NaN's sign, quiet bit and payload; a non-NaN is InvalidNaNValue", "precision_from_float32 reports exact, unknown, inexact, underflow and overflow without converting"
- Shipped in: not yet released

## 2026-12-14: perf: half_list and bf16_list narrow on each element's 32 bits (task #2171)

- Kind: perf
- Commit: this commit
- Found by: task #2171 (ds-2's v0.60.0 rerun: the perf row at 1.052 and 1.054 of Go on the amd64 host, bar 1.05)
- Go reference: x448/float16 v0.8.4 f32bitsToF16bits; bench/perf/float16's bf16 twin
- Test: "the list forms' binary32 paths give the Float forms' bits" (a sweep of the binary32 patterns and the edges); a one-off run of all 4,294,967,296 patterns matched half_bits and bf16_bits of each Float
- Shipped in: not yet released

half_list and bf16_list widened each Float32 to a Float and narrowed its 64 bit pattern; they now round the binary32's own bits, as Go does. The results are the same bits (widening a Float32 is exact).

## 2026-12-08: test: TestInf row, conversion loops cited (task #1781)

- Kind: test
- Commit: this commit
- Ported: TestInf (half_bits of an Infinity Float: 0x7C00 and 0xFC00).
- Cited: the Fromfloat32/ToFloat32 loops (the existing half and
  widen_half corpora already compare those conversions against x448 via
  goref/float16), TestFrombits (identity on the bits; std has no Half
  object), TestSignbit and TestIsInf (no Half methods).
- Result: gotestparity -module float16 reports 10 of 10 named (was 2 of
  10); the module's tests pass.

## 2026-12-05: test: Go's float16 test table through stdproven gotests (task #1549)

- Kind: test
- Commit: this commit
- Found by: task #1549 (std test gaps: modules with a pinned Go module whose test tables were not run, notes/xo-lang-2/std-gaps-2026-12-05.md)
- Go reference: x448/float16 v0.8.4 float16_test.go wantF32toF16bits
- Test: std/evidence/float16/gotests (f32to16: half_bits of each row's binary32 against Fromfloat32(...).Bits(); f16to32: half_value of each row's half bits against Frombits(...).Float32()); 456 cases, 0 mismatches on arm64 and llvm
- Shipped in: not yet released

The 228 rows of x448/float16's conversion table run through std/float16 in both directions, each result compared with Go's own; the expected values in the table are not used, Go's answer is.

## 2026-12-04: test: bfloat16 rounding of every binary32 class against bench/perf/float16's Go twin

- Kind: test
- Commit: this commit
- Found by: task #1401 (goref-gaps.md rank 32)
- Go reference: bench/perf/float16/twin.go.txt bf16 (go1.26.11), which rounds the binary32 bits
- Test: std/float16_test.xo "bfloat16 rounding of every binary32 class is Go's twin's (task #1401)", 792 rows (each sign; exponents 0, 1, 2, 63, 126, 127, 128, 200, 253, 254, 255; the kept fraction and the dropped half on both sides of the tie; quiet and signalling NaN payloads) through bf16_bits and bf16_list; `xo test --std-module=std/float16` 11 passed
- Shipped in: not yet released
- Timing: none

No difference: bf16_bits, which rounds a Float, gives Go's bits for
every binary32 value, overflow to the infinity and NaN payloads
included.

## 2026-12-04: test: a Go reference property for narrowing and widening

- Kind: test
- Commit: this commit
- Found by: task #1423 (a Go reference property for std/float16 against github.com/x448/float16)
- Go reference: github.com/x448/float16 v0.8.4 Fromfloat32 and Float32 for binary16, plus the rule std/float16 documents for a Float that is not a binary32 and for bfloat16 (nearest, ties to even, a NaN quiet with its top payload bits)
- Test: std/float16_test.xo, 10 tests: one reference property; `xo test --std-module=float16` 10 passed; `xo test --std-module=float16 --fuzz --ref` 5000 cases on each of seeds 1 to 4 pass
- Shipped in: not yet released

internal/goref/float16 narrows and widens the generated values, and
checks that x448's Fromfloat32 agrees with its own single-rounding
narrow64 whenever the value is exactly a binary32 (a Float that is not
one loses bits in a binary32, so x448 would double round it). No
std/float16 behavior changed.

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
