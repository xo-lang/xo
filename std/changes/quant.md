# std/quant changes

## 2026-12-28: feature: LBF11/DFloat11 lossless ~11-bit BF16 exponent codec (task #2624)

- Kind: feature
- Commit: this push
- Found by: task #2624 (DFloat11/LBF11 lossless BF16 compression for `xollm`)
- Change: added `Lbf11Compressed`, `(Lbf11Compressed).bits_per_weight`, `lbf11_encode_bf16`, and `lbf11_decode_bf16` implementing canonical length-limited Huffman coding (`<= 8` bits + `0xFF` escape) with a 256-entry (512-byte) direct lookup table on BF16 exponents and verbatim sign+mantissa storage for 100% bit-exact BF16 parity.
- Reference: DFloat11 lossless BF16 exponent entropy coding (Zhang et al., 2025)
- Measured: no speed claim
- Test: std/quant_test.xo "quant: LBF11/DFloat11 lossless BF16 exponent codec achieves < 12 bits/weight and 100% bit-exact parity"

## 2026-12-28: feature: OCP MXFP4/NVFP4 pack/unpack/LoRA-fold and SIMD MSE/Hadamard Q4/Q5 (task #2620)

- Kind: feature
- Commit: this push
- Found by: task #2620 (`xollm` quantization speedup & FP4 support)
- Change: added OCP FP4 `e2m1_bits`/`e2m1_value`, `pack_fp4`/`unpack_fp4`, `e8m0_bits`/`e8m0_value`, `MxFp4Quantized` (`quantize_mxfp4`, `dequantize_mxfp4`, `fold_lora_mxfp4`, gs=32), `NvFp4Quantized` (`quantize_nvfp4`, `dequantize_nvfp4`, `fold_lora_nvfp4`, gs=16), orthonormal `fwht`/`fwht_inplace`/`fwht_rows`, and SIMD MSE-optimal clipped scale search (`AffineQuantOpts`, `quantize_affine_opt`, `dequantize_affine_opt`, `snr_db`).
- Reference: OCP Microscaling Formats (MX) v1.0 specification (E2M1, E8M0, E4M3FN) and orthonormal Walsh-Hadamard transform
- Measured: no speed claim
- Test: std/quant_test.xo "quant: OCP E2M1 exact 16 values, ties-to-even, E8M0, and pack/unpack_fp4", "quant: OCP MXFP4 (gs=32) and NVFP4 (gs=16) quantize, dequantize, and LoRA fold", "quant: FWHT is orthonormal self-inverse and MSE-clip + Hadamard improve Q4/Q5 SNR on outliers"

## 2026-12-17: feature: dot products on packed affine rows (task #2437)

- Kind: feature
- Commit: this push
- Found by: the feature audit (task #2405): decision 0797 item 2 promised dot-product helpers for affine group-quantized blocks and none was built; owner decision 2026-12-17 (xw #957, option b)
- Change: `dot_affine(q, row, x)`, `matvec_affine(q, x)` and `dot_affine_f64(q, row, x)`, ported from MLX's CPU quantized product (`_qmm_t` in mlx/backend/cpu/quantized.cpp, MIT License): each term `x * (scale * code + bias)` in Float32, added in order
- Reference: MLX's _qmm_t; dequantize_affine then a sequential dot
- Measured: bench/perf/quant `matvec_q4` (a [512, 4096] Q4 matrix by a vector) against the same loop in Go (twin.go.txt), checksums equal; perf row in std/evidence/quant/perf.md
- Test: std/quant_test.xo "dot_affine, matvec_affine and dot_affine_f64 equal dequantize then dot, bit for bit, for Q4, Q5 and Q8", "dot_affine works one small Q8 and Q4 row by hand", "dot_affine and matvec_affine refuse a row out of range, a wrong x length and short buffers" (arm64, llvm, wasm)

## 2026-12-17: test: the feature audit (std/evidence/quant/features.md)

- Kind: test
- Commit: this push
- Found by: task #2405 (decision 0691): the feature audit found promised features with no test
- Reference: ml_dtypes 0.5.4 and MLX's affine quantization
- Measured: no speed claim
- Test: std/quant_test.xo "packed_row_bytes sizes a row, and the packers and affine functions refuse bad shapes"

## 2026-12-14: perf: Float8E4M3 encoding rounds with no branch (task #2222)

- Kind: perf
- Commit: this push
- Found by: ds-1's perf margin rows (notes/ds-1/2215-perf-margin.md): bench/perf/quant roundtrip 1.049 of Go on linux/amd64, e4m3_bits 49% of the profile at its round-to-nearest-even compare
- Change: e4m3_bits adds half - 1 and the kept bits' lowest bit and shifts, in place of a compare and add; results unchanged
- Measured: xo bench --ab on the linux/amd64 host, roundtrip 40, 16 rounds: wall_ms B/A 0.982 (0.945 to 0.997), better
- Test: std/quant_test.xo "e4m3_bits rounds as the compare and add form on every exponent, at ties and next to them" (the old form as the reference)

## 2026-12-09: fix: every E5M2 NaN widens to the canonical quiet NaN (task #1841)

- Fixed: `e5m2_value` (and so `to_f32`/`to_f64`) left the NaN payload in the binary32 mantissa, so bytes 0x7D and 0x7F decoded to 0x7FE00000 instead of 0x7FC00000. Every E5M2 NaN now widens to the canonical quiet NaN, as ml_dtypes 0.5.4 answers it; the sign bit is kept. The quant stress program's ml_dtypes table caught it at byte 125 (2145386496 want 2143289344). The Go-reference property ignores NaN payloads (internal/goref/quant masks them), so it had not.
- Test: `std/quant_test.xo` pins the bits of bytes 0x7D, 0x7F and 0xFD; `bench/perf/quant/twin.go.txt` keeps the same algorithm so the twin's checksum matches.

## 2026-12-08: test: a Go-reference property (task #1833)

- Kind: test
- Commit: this push
- every finite FP8 E4M3FN and E5M2 byte pattern against ml_dtypes 0.5.4 (internal/goref/quant); 20,000 cases over seeds 1 to 4 on arm64 and llvm.

## Added

### First-class FP8 types and packed sub-byte affine quantization
- OCP `Float8E4M3` (`e4m3_bits`, `e4m3_value`, `from_bits`/`from_f32`/`from_f64`, `to_bits`/`to_f32`/`to_f64`, `is_nan`, `neg`/`add`/`sub`/`mul`/`div`, bulk `e4m3_to_f32`/`f32_to_e4m3`).
- IEEE/OCP `Float8E5M2` (`e5m2_bits`, `e5m2_value`, `from_bits`/`from_f32`/`from_f64`, `to_bits`/`to_f32`/`to_f64`, `is_nan`/`is_inf`, `neg`/`add`/`sub`/`mul`/`div`, bulk `e5m2_to_f32`/`f32_to_e5m2`).
- SIMD-accelerated MLX/Safetensors/Qwen4 affine group quantization (`AffineQuantized`, `packed_row_bytes`, `pack_q4`/`unpack_q4`, `pack_q5`/`unpack_q5`, `pack_q8`/`unpack_q8`, `quantize_affine`/`dequantize_affine`, `quantize_affine_f64`/`dequantize_affine_f64`, `quantize_affine_ndarray`/`dequantize_affine_ndarray`).
- `std/safetensors.File.floats` now also decodes `F8_E4M3` and `F8_E5M2` tensors.
- Test: `std/quant_test.xo`, `internal/stdtest/testdata/corpus/quant/quant_test.xo`.
