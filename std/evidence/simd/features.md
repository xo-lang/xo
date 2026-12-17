# std/simd feature audit (decision 0691)

Every feature spec/std.md section 98 and decision 0795 section 2 promise for std/simd, each with the test that holds
it (`std/simd_test.xo:NAME` is the `test "NAME"` there). The reference is gonum's blas32 for the float32 bulk kernels
and the IEEE operations themselves (the property in internal/goref/simd); the vector and byte kernels are checked
against scalar Xo for the same bits, on NEON arm64, SSE amd64, LLVM vector IR and the portable Xo path. No Go package
maps to the module in scripts/stdaudit/map.txt. Keep this list current in each std/simd change (0691 item 4). Written
2026-12-17 (ds-1, task #2400).

- [x] generic Vec4, Vec8 and Vec16 containers: splat, new, from_halves, load, lane, with_lane, store and to_list | 0795 | std/simd_test.xo:generic vectors: new, splat, from_halves, load, store and to_list
- [x] F32x4: splat, new, load, lane, with_lane, store, to_list, add, sub, mul, div, fma, neg, abs, min, max, clamp, sqrt, sum, dot, max_lane and min_lane | 0795 | std/simd_test.xo:F32x4 min, max, lane and with_lane, and I32x4 bitwise, shifts, load and store
- [x] I32x4: splat, new, load, lane, store, to_list, add, sub, mul, bit_and, bit_or, bit_xor, shl, shr, sum and to_f32x4 | 0795 | std/simd_test.xo:F32x4 min, max, lane and with_lane, and I32x4 bitwise, shifts, load and store
- [x] U16x8, F16x8 and BF16x8: splat, load, from_f32x4, lane, lo_f32, hi_f32, store and to_list | 0795 | std/simd_test.xo:U16x8, F16x8, BF16x8 and U8x16 store, load and to_list
- [x] U8x16: splat, load, load_bytes, lane, store, to_bytes, eq_mask, high_mask, any_eq and any_non_ascii | 0795 | std/simd_test.xo:U8x16 bitmasks and byte scanning kernels match scalar across edge lengths
- [x] dot_f32, axpy_f32, blend_f32, scale_f32, add_f32, sub_f32 and mul_f32 parity across edge lengths, the Float32 operations' exact rounding | 0795 | std/simd_test.xo:blend_f32, scale_f32, add_f32, sub_f32, mul_f32, dot_f32, axpy_f32 parity across edge lengths
- [x] add_f32 and sub_f32 match Float32 + and - bit for bit on signed zeros, infinities, a quiet NaN, subnormals and overflows | 0795 | std/simd_test.xo:add_f32 and sub_f32 match Float32 + and - bit for bit on special values
- [x] the bulk add, sub and mul kernels answer as gonum's blas32 and the IEEE product (reference internal/goref/simd) | 0795 | std/simd_test.xo:the bulk add, sub and mul kernels answer as gonum's blas32 and the IEEE product
- [x] max_abs_f32, quantize_q8_sym and q4_dequant_groups match scalar bit for bit, quantize ties to even | 0795 | std/simd_test.xo:max_abs_f32, quantize_q8_sym, and q4_dequant_groups match scalar bit-for-bit
- [x] quantize_q8_sym ties-to-even parity between the SIMD 16-lane path and the scalar tail | 0795 | std/simd_test.xo:quantize_q8_sym ties-to-even parity between SIMD 16-lane path and scalar tail
- [x] q4_dequant_row: low nibble first, scale times nibble plus bias, across 0 to 73 elements | 0795 | std/simd_test.xo:q4_dequant_row unpacks low nibble first and matches the scalar formula
- [x] find_non_ascii, find_byte, find_any_byte2, count_byte and bytes_eq_mask16 match scalar across edge lengths | 0795 | std/simd_test.xo:U8x16 bitmasks and byte scanning kernels match scalar across edge lengths
- [x] the 16-byte equality mask stays linear (scaling guard: mask16) | 0760 | std/simd_test.xo:the 16-byte equality mask stays linear (scaling guard: mask16)
