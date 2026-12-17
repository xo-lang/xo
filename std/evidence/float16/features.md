# std/float16 feature audit (decision 0691)

Every feature spec/std.md section 93 and decision 0755 item 6 promise for std/float16, each with the test that holds it
(`std/float16_test.xo:NAME` is the `test "NAME"` there). The reference is github.com/x448/float16 (its Fromfloat32,
ToFloat32, IsNormal, IsQuietNaN, FromNaN32ps and PrecisionFromfloat32) and, for bfloat16, Go's twin's rounding
(internal/goref/float16). No coverage row names the module in knowledgebase/infrastructure/std-coverage.md (the
float16 rows of scripts/stdaudit/map.txt are the x448/float16 package, not a Go std package). Keep this list current in
each std/float16 change (0691 item 4). Written 2026-12-17 (ds-1, task #2400).

- [x] half_bits: the nearest binary16, one rounding to nearest ties to even, past the largest finite is an infinity | 0755 | std/float16_test.xo:binary16 bits of exact values, the ends of the range and ties
- [x] half_bits of an infinity is 0x7C00 or 0xFC00 (x448/float16, Go's TestInf) | spec 93 | std/float16_test.xo:half_bits of an infinity is 0x7C00 or 0xFC00, as Go's TestInf
- [x] bf16_bits: the high 16 bits of a binary32, ties and carries included | 0755 | std/float16_test.xo:bf16_bits rounds as narrow does, ties and carries included
- [x] half_value and bf16_value: widening to Float32 is exact | 0755 | std/float16_test.xo:binary16 values widen exactly
- [x] bf16_value: the high half of a binary32 | spec 93 | std/float16_test.xo:bfloat16 is the high half of a binary32
- [x] half_values, bf16_values, half_list and bf16_list agree with the scalar forms | spec 93 | std/float16_test.xo:the list forms agree with the single forms
- [x] the list forms' binary32 paths give the Float forms' bits (task #2171) | 0755 | std/float16_test.xo:the list forms' binary32 paths give the Float forms' bits (task #2171)
- [x] is_normal: zero, infinity, NaN and subnormals are not normal | spec 93 | std/float16_test.xo:is_normal: zero, infinity, NaN and subnormals are not normal
- [x] is_quiet_nan: a NaN with its quiet bit set | spec 93 | std/float16_test.xo:is_quiet_nan: a NaN with its quiet bit set
- [x] from_nan32ps keeps a NaN's sign, quiet/signalling bit and payload; a non-NaN is InvalidNaNValue, whose display is x448's text | spec 93 | std/float16_test.xo:from_nan32ps keeps a NaN's sign, quiet bit and payload; a non-NaN is InvalidNaNValue
- [x] precision_from_float32 reports Exact, Unknown, Inexact, Underflow and Overflow without converting | spec 93 | std/float16_test.xo:precision_from_float32 reports exact, unknown, inexact, underflow and overflow without converting
- [x] the Float16 and BFloat16 types convert as the functions do, and a List of either packs 2 bytes an element | 0755 | std/float16_test.xo:the Float16 and BFloat16 types convert as the functions do
- [x] Float16 and BFloat16 arithmetic, literals, negation, compound assignment and exact single rounding | 0795 item 1 | std/float16_test.xo:Float16 and BFloat16 arithmetic, literals, negation, compound assignment, and exact single rounding
- [x] bfloat16 rounds every binary32 class as Go's twin does (task #1401) | 0755 | std/float16_test.xo:bfloat16 rounding of every binary32 class is Go's twin's (task #1401)
- [x] the functions answer as x448/float16 and the documented rule (reference internal/goref/float16) | 0755 | std/float16_test.xo:std/float16 answers as x448/float16 and the documented rule (reference internal/goref/float16)
- [x] a long list converts in linear time (scaling guard: half_list) | 0760 | std/float16_test.xo:a long list converts in linear time (scaling guard: half_list)
