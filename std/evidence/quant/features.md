# std/quant feature audit (decision 0691)

Every feature spec/std.md section 100 and decision 0797 item 2 promise for std/quant, each with the test that holds it
(`std/quant_test.xo:NAME` is the `test "NAME"` there). The references are ml_dtypes 0.5.4 for the FP8 formats
(internal/goref/quant, std/evidence/quant/interop.md) and MLX's affine group quantization for Q4, Q5 and Q8 (packed
codes, BF16 scales and biases a group). No Go package maps to the module in scripts/stdaudit/map.txt. Keep this list
current in each std/quant change (0691 item 4). Written 2026-12-17 (xo-1, task #2405).

- [x] Float8E4M3: e4m3_bits and e4m3_value; signed zero, subnormals, saturation, NaN; the type's arithmetic; e4m3_to_f32 and f32_to_e4m3 | 0797 | std/quant_test.xo:quant: Float8E4M3 exact special values, subnormals, saturation, and arithmetic
- [x] e4m3_bits rounds to nearest even on every exponent, at ties and next to them | 0797 | std/quant_test.xo:e4m3_bits rounds as the compare and add form on every exponent, at ties and next to them
- [x] Float8E5M2: e5m2_bits and e5m2_value; Inf, NaN, subnormals; the type's arithmetic; e5m2_to_f32 and f32_to_e5m2 | 0797 | std/quant_test.xo:quant: Float8E5M2 exact IEEE values, Inf/NaN, subnormals, and arithmetic
- [x] float8 decode matches ml_dtypes | 0797 | std/quant_test.xo:quant's float8 decode matches ml_dtypes
- [x] pack and unpack Q4, Q5, Q8; quantize_affine and dequantize_affine (and _f64, _ndarray) round trip within a bound | 0797 | std/quant_test.xo:quant: pack/unpack Q4, Q5, Q8 and affine quantize/dequantize round-trip
- [x] packed_row_bytes; the packers and the affine functions refuse bad shapes with an error | spec 100 | std/quant_test.xo:packed_row_bytes sizes a row, and the packers and affine functions refuse bad shapes
- [x] std/safetensors' floats decodes F8_E4M3 and F8_E5M2 through std/quant | 0797 | std/safetensors_test.xo:floats reads F8_E4M3 and F8_E5M2
- [x] an FP8 round trip stays linear | 0760 | std/quant_test.xo:an FP8 round trip stays linear (scaling guard: roundtrip_e4m3)
- [x] dot-product helpers for affine group-quantized blocks: dot_affine, matvec_affine and dot_affine_f64 equal dequantize then dot, bit for bit; refuse bad rows, lengths and buffers | 0797 | std/quant_test.xo:dot_affine, matvec_affine and dot_affine_f64 equal dequantize then dot, bit for bit, for Q4, Q5 and Q8; std/quant_test.xo:dot_affine works one small Q8 and Q4 row by hand; std/quant_test.xo:dot_affine and matvec_affine refuse a row out of range, a wrong x length and short buffers
