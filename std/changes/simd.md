# std/simd changes

## 2026-12-29: feature: U8x16 lane comparisons, bitmask, tbl/shuffle, and simd.is_ascii (#2651)

- Kind: feature
- Commit: this push
- Found by: task #2651 (0.69.0 P1: SIMD byte classification and table lookup for tokenizers/UTF-8 scanning)
- Reference: ARM NEON (`CMEQ`/`CMHS`/`CMLS`/`TBL`), x86 SSE2/SSSE3 (`PCMPEQB`/`PMOVMSKB`/`PSHUFB`), WASM SIMD (`i8x16.swizzle`)
- Measured: no speed claim
- Added `U8x16.eq`, `U8x16.ge`, `U8x16.le`, `U8x16.bit_and`, `U8x16.bit_or`, `U8x16.bit_xor`, `U8x16.bit_not`, `U8x16.bitmask`, `U8x16.tbl`, `U8x16.shuffle`, and `simd.is_ascii(bs: Bytes) -> Bool` across arm64/amd64/wasm/llvm; also fixed `U8x16.splat(b)` signed overflow for `b >= 0x80` via `wrapping_mul`.
- Test: `std/simd_test.xo` ("U8x16 splat (>= 0x80), eq, ge, le, bitwise, bitmask, tbl/shuffle, and is_ascii (#2651)" and "Rune Unicode General Categories: is_upper, is_lower, is_title, is_mark >= U+0100 (#2651)").

## 2026-12-14: perf: add_f32 and sub_f32 run one lane operation a step (task #2220)

- Kind: perf
- Commit: this push
- Found by: ds-2's simd perf row (std/evidence/simd/perf.md at 9274c8c29, linux/amd64 host): add and sub 1.041 of Go's time, mul 1.020; add_f32 and sub_f32 were blend_f32 with weights 1 and 1 or -1, two multiplies a lane more than mul_f32's one
- Change: new kernels cpu.f32_add16 and f32_sub16 (fadd/fsub on arm64 NEON, addps/subps on amd64, LLVM's fadd/fsub on <4 x float>; the portable loop on riscv64 and wasm); results unchanged (a product by 1 or -1 is exact)
- Measured: ds-2 reruns the perf row
- Test: std/simd_test.xo "add_f32 and sub_f32 match Float32 + and - bit for bit on special values"; the Go-reference property and the edge length parity test as before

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
