# std/simd changes

## 2026-12-08: test: a Go-reference property (task #1833)

- Kind: test
- Commit: this push
- random finite float32 bulk add, sub and mul against gonum v0.17.0 blas32.Axpy and the IEEE product (internal/goref/simd); 20,000 cases over seeds 1 to 4 on arm64 and llvm.

## 2026-12-07: feature: explicit 128-bit SIMD vector types and hardware-accelerated CPU kernels

- Kind: feature
- Commit: this commit
- Found by: decision 0795
- Go reference: none (Xo's own API)
- Test: std/simd_test.xo ("Vec4, Vec8, Vec16 generic load, lane, with_lane, store, and round-trip" and four more)
- Shipped in: not yet released

New split module (`std/simd.xo` interface + `std/native/simd.xo` backed by
`std/native/llrt/cpu.xo` and `std/native/rt.xo`). Exposes explicit 128-bit
SIMD vector value types (`Vec4[T]`, `Vec8[T]`, `Vec16[T]`, `F32x4`, `I32x4`,
`U16x8`, `F16x8`, `BF16x8`, `U8x16`) and hardware-accelerated bulk kernels
(`dot_f32`, `axpy_f32`, `blend_f32`, `scale_f32`, `add_f32`, `sub_f32`,
`mul_f32`, `max_abs_f32`, `quantize_q8_sym`, `q4_dequant_row`,
`q4_dequant_groups`, `find_non_ascii`, `find_byte`, `find_any_byte2`,
`count_byte`, `bytes_eq_mask16`) lowered to NEON on arm64, SSE on amd64,
vector IR on LLVM, and portable Xo reference bodies elsewhere.
