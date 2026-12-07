# 0795: Exact Float16 and BFloat16 Arithmetic and Explicit SIMD (`std/simd`)

Status: Accepted 2026-12-07 (owner; proposed 2026-12-07 by agy; amends 0755).

## Context

1. Decision 0755 introduced `Float16` (IEEE 754 binary16) and `BFloat16` (high 16 bits of binary32) as 2-byte packed storage types with exact widening conversions (`Float32(h)`, `Float(h)`) and single-rounding narrowing conversions (`Float16(x)`, `BFloat16(x)`), while leaving arithmetic operators (`+`, `-`, `*`, `/`, `%`, unary `-`) and typed literals disallowed.
2. AI/ML kernels, derived elementwise gradients, quantization loops, and storage-format math in Xo (`std/ndarray`, quantization scaling, tensor debugging) routinely express short scalar arithmetic on `Float16` and `BFloat16` values directly. Writing `Float16(Float32(a) + Float32(b))` at every site obscures intent without changing the mathematical operation.
3. On CPU hotspots outside GPU kernels (`q4.ple_fill` nibble unpack and BF16 scale dequantization, `soup-lora` weighted tensor blending, CPU Q8 quantization `max |x|` + scaling, and BPE tokenizer ASCII/byte-class scanning), scalar loops pay per-element loop and bounds-check overhead. While `std/native/llrt/cpu.xo` already exposes a few internal 16-element helpers (`f32_dot16`, `f32_axpy16`), Xo had no public explicit SIMD module or vector value types (`F32x4`, `I32x4`, `U16x8`, `U8x16`, generic `Vec4`/`Vec8`/`Vec16`).

## Decision

### 1. Exact `Float16` and `BFloat16` Arithmetic (amends 0755)

`Float16` and `BFloat16` remain 2-byte packed `Packed` types, and gain exact single-rounding arithmetic and typed literals across every backend (arm64, amd64, LLVM, wasm):

1. **Literals and Type Inference**: A float literal (`FloatLit`) whose expected type hint is `Float16` or `BFloat16` infers that type directly (`let x: Float16 = 1.5`, `const W: BFloat16 = -0.25`).
2. **Unary `-`**: Unary `-` flips the IEEE sign bit (`bits ^ 0x8000`), preserving exact IEEE signed zero (`-Float16(0.0)`), infinities, normals, subnormals, and NaN payloads bit-identically everywhere.
3. **Binary `+`, `-`, `*`, `/`, `%` and Compound Assignments (`+=`, `-=`, `*=`, `/=`, `%=`)**:
   - Both operands must unify to the same type (`Float16` with `Float16`, or `BFloat16` with `BFloat16`; mixed half/float arithmetic stays a compile error requiring explicit conversion).
   - Lowering widens both operands to `Float` (`binary64`, 53-bit significand via `llrt_f16_float`/`llrt_bf16_float`), evaluates the `Float` operation, and rounds once to nearest, ties to even via `llrt_f16_of`/`llrt_bf16_of`.
   - Because `Float`'s 53-bit significand strictly exceeds `2 * 11 + 2 = 24` (`Float16`) and `2 * 8 + 2 = 18` (`BFloat16`), `+`, `-`, `*`, `/` suffer zero double rounding and match IEEE 754 binary16 / bfloat16 rounded-to-nearest-even results bit-for-bit on every CPU target without depending on optional `FEAT_FP16` or `AVX512-FP16` ISA extensions.

### 2. Explicit SIMD Vector Value Types and Bulk Kernels (`std/simd`)

Add split std module `std/simd` (`std/simd.xo` interface + `std/native/simd.xo` native implementation using `native/llrt/cpu` and `native/llrt/raw`):

1. **Explicit Fixed-Width 128-bit Vector Value Types** (mapping cleanly to ARM NEON `v0-v31` and x86-64 XMM registers):
   - Generic explicit-lane containers `Vec4[T: Packed]`, `Vec8[T: Packed]`, `Vec16[T: Packed]` with `splat`, `from_list`, `load(View[T], offset)`, `store(var NumBuf[T], offset)`, `lane(i)`, `to_list()`.
   - Concrete typed SIMD value vectors:
     - `F32x4`: 4 x `Float32` lanes (`splat`, `new`, `load`, `store`, `lane`, `add`, `sub`, `mul`, `div`, `fma`, `neg`, `abs`, `min`, `max`, `sqrt`, `sum`, `dot`, `max_lane`, `min_lane`, `clamp`).
     - `I32x4`: 4 x `Int32` lanes (`splat`, `new`, `load`, `store`, `lane`, `add`, `sub`, `mul`, `bit_and`, `bit_or`, `bit_xor`, `shl`, `shr`, `sum`, `to_f32x4`).
     - `U16x8`, `F16x8`, `BF16x8`: 8 x 16-bit lanes (`splat`, `load`, `store`, `lane`, with `lo_f32() -> F32x4`, `hi_f32() -> F32x4`, `from_f32x4(lo, hi)` for `F16x8`/`BF16x8`).
     - `U8x16`: 16 x `UInt8` lanes (`splat`, `load`, `load_bytes`, `store`, `lane`, `eq_mask(byte) -> Int`, `high_mask() -> Int`, `any_eq(byte) -> Bool`, `any_non_ascii() -> Bool`).
2. **Hardware-Accelerated Bulk Slice Kernels in `std/simd` + `std/native/llrt/cpu.xo`**:
   - Bounds-checked safe slice APIs (`View[T]`, `NumBuf[T]`, `Bytes`) dispatching 16-element or 4-element SIMD blocks to `cpu.*` intrinsics on arm64 (NEON) and amd64 (SSE) and LLVM vector IR, with scalar fallback tails inside `std/native/simd.xo` and pure-Xo reference bodies on Wasm and RISC-V:
     - Linear algebra & `soup-lora`: `dot_f32`, `axpy_f32`, `blend_f32` (`out[i] = w0 * a[i] + w1 * b[i]`, backed by `cpu.f32_blend16`), `scale_f32`, `add_f32`, `mul_f32`, `mul_acc_f32`.
     - Quantization (`q4.ple_fill` & CPU Q8): `max_abs_f32` (`cpu.f32_max_abs16`), `quantize_q8` (`cpu.f32_quant_q8_16`), `q4_dequant_row` & `q4_dequant_f32` (`cpu.q4_dequant16`).
     - Byte/BPE tokenizer scanning: `find_non_ascii`, `find_byte`, `find_any_byte2`, `count_byte`, `bytes_eq_mask16` (using `rt.bytes_high16_bits`, `rt.bytes_eq16_bits`, `rt.bytes_any_eq32`, `rt.bytes_count_eq32`).

## Consequences

- Scalar `Float16` and `BFloat16` code no longer requires manual `Float32(a) + Float32(b)` noise while preserving deterministic bit-exact semantics everywhere.
- `Float16(x) * y` typechecks as invalid mixed arithmetic unless both operands are converted explicitly, preventing accidental precision loss.
- Explicit SIMD vector types give ML and systems code predictable 128-bit vector layouts and safe bounds-checked loads/stores, while bulk kernels accelerate dot/blend/quantize/dequantize/tokenize loops without unsafe caller pointer arithmetic.
- Adding new `rt.*` intrinsics only when reached by `std/native/simd.xo` (outside `compiler/xo`'s own closure) preserves existing bootstrap seeds.

## Alternatives

1. **Keep `Float16`/`BFloat16` storage-only and expose helper functions only**: Rejected because elementwise math and gradient derivation expressions become unreadable and inconsistent with `Float32`.
2. **Auto-vectorization only without explicit `std/simd` types**: Rejected because Xo's strict float associativity rule (decision 0287) forbids reordering arbitrary float reductions automatically; explicit `F32x4` and bulk SIMD kernels opt into 4-way/16-way reduction order explicitly.
3. **Target AVX2/AVX-512 256-bit/512-bit widths as the base vector types**: Deferred; 128-bit (`F32x4`, `I32x4`, `U16x8`, `U8x16`) matches baseline NEON on all arm64 targets, SSE2 on all x86-64 targets, and Wasm SIMD128 uniformly.
