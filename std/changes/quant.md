# std/quant changes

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
