# 0794: Shaped NdArray tensor views with CoW value semantics and static shape checking

Status: Accepted 2026-12-07 (owner; proposed 2026-12-07 by agy).

## Context

Xo added zero-copy numeric windows (`View[T: Packed]`, `NumBuf[T: Packed]`, and `std/region.Region`, decision 0754), 16-bit float storage types (`Float16` and `BFloat16`, decision 0755), native loop vectorization (decision 0758), and compile-time GPU kernel signature checks (decisions 0766 and 0770).

Inspection of `xo-lang/llm` shows four recurring gaps across `engine/train/tensor.xo`, `engine/metal/fuse_lora.xo`, and `engine/metal/train_q4.xo`:

- `engine/train/tensor.xo` uses `Mat{rows, cols, data: List[Float]}`: 2D only, 64-bit `Float` lists instead of packed `Float32`/`Float16`/`BFloat16` views, eager elementwise copies on `transpose()`, and separate `matmul`, `matmul_nt`, and `matmul_tn` variants because views lack strides.
- `engine/metal/fuse_lora.xo` manually computes flat offsets (`s * d_in * rank + k * rank + r`) over `safetensors` 2D `[d_in, rank]` and 3D `[m_hot, d_in, rank]` tensors, and pairs quantized weights (`UInt32`) with separate `scales` and `biases` tensors (`BF16`/`F16`/`F32`).
- `engine/metal/train_q4.xo` runs triple-nested CPU loops to transpose 3D MoE LoRA tensors between safetensors layout `[M, I, R]` and GPU kernel layout `[M, R, I]` (and `[M, R, H]` vs `[M, H, R]`), and tracks GPU buffer shapes (`[M, R, I]`, `[T, H]`) only in comments (`pub a: Int // GPU f32[M, R, I]`).
- Pure-Xo reference ops and derived GPU kernels (forward and reverse-mode backward) need shaped tensor views with static shape contracts that compose cleanly with `Bytes`, `View[T]`, `Float16`, and `BFloat16`.

## Decision

1. **Standard module `std/ndarray` (`NdArray[T: Packed]`).**
   - `NdArray[T: Packed]` is a shaped N-dimensional view over packed elements of type `T` (`Float`, `Float32`, `Float16`, `BFloat16`, `Int`, and sized integers).
   - **Layout:** `view: View[T]`, `offset: Int` (in elements), `shape: List[Int]`, `strides: List[Int]` (in elements). Row-major C-contiguous strides are the default on allocation.
   - **Value semantics via copy-on-write (CoW):** copying or passing an `NdArray[T]` shares the immutable underlying `Bytes` buffer in O(1). Mutating methods on `var a: NdArray[T]` (`set`, `set1`, `set2`, `set3`, `fill`, `copy_from`, `add_ip`, `scale_ip`, `axpy_ip`) inspect buffer uniqueness via `View[T].into_buf()` (`NumBuf[T]`) when contiguous with `offset == 0`: if uniquely owned and not a read-only file mapping, mutation happens in place with zero copy; if shared, mapped, or non-contiguous, `a` materializes a fresh contiguous buffer on write and leaves all other values unchanged.
   - **Zero-copy views, slices, and transposes:** `transpose()`, `swap_axes(d0, d1)`, `permute(axes)`, `slice_axis(axis, lo, hi)`, `slice(ranges)`, `index_axis(axis, idx)`, `row(i)`, `squeeze(axis)`, `unsqueeze(axis)`, and `broadcast_to(shape)` adjust only `offset`, `shape`, and `strides` in O(rank) without copying element data. `reshape(new_shape)` supports one `-1` inferred dimension and stays zero-copy when memory layout permits (falling back to a contiguous copy only when strides cannot merge; `reshape_view(new_shape)` enforces strict zero-copy and returns an error otherwise). `contiguous()` returns `self` unchanged if already packed row-major at `offset == 0` with exact backing length, or packs the logical elements into a contiguous buffer.
   - **GPU and storage interop:**
     - Zero-copy construction: `from_view(v, shape)`, `from_bytes(b, shape)`, `from_region(r, offset, shape)`, plus `from_list(xs, shape)`, `zeros(shape)`, `ones(shape)`, `full(shape, val)`.
     - Zero-copy export: `as_view()` and `as_bytes()` share the backing bytes when contiguous and exact-span (materializing first otherwise), ready for `mg.xg_buffer` / `vk.xv_buffer`.
     - Explicit half-precision conversions: `to_f32()`, `to_f16()`, and `to_bf16()` convert between `Float16`/`BFloat16` storage arrays and `Float32` compute arrays under decision 0755's exact bit rules.
     - Quantized affine tensor descriptor `QTensor`: groups `w: NdArray[UInt32]`, `scales: NdArray[UInt16]`, `biases: NdArray[UInt16]`, `bits: Int` (`4`, `5`, or `8`), `group_size: Int`, and `logical_shape: List[Int]` (e.g. `[D_out, D_in]` or `[E, D_out, D_in]`) with validated group/word alignment.
   - **Core tensor operations:** `matmul`, `add`, `sub`, `mul`, `scale`, `sum`, `sum_axis`, `mean_axis`, `max_axis`, `rmsnorm`, `silu`, and `softmax` operate directly over strided and transposed views without forcing intermediate transpose copies in `matmul`.

2. **Compile-time shape checking with a dynamic dimension escape hatch (`compiler/check/shapecheck.xo`).**
   - Shape contracts use Xo's doc-comment attribute mechanism (matching decision 0770), plus static shape tracking across `NdArray` expressions:
     - `/// @shape PARAM: [D0, D1, ...]` and `/// @shape return: [D0, ...]` on functions and methods.
     - `/// @shape: [D0, ...]` on struct fields.
     - Optional trailing shape on decision 0770's buffer tag: `/// @kernel_buf: float[T, D]` or `/// @kernel_buf: const half[D_out, D_in]`.
   - Each dimension in a shape spec is one of:
     - a concrete non-negative integer (`4`, `64`);
     - a symbolic dimension identifier (`M`, `R`, `I`, `T`, `D`), unified per call site so `[M, R, I]` cannot silently swap with `[M, I, R]`;
     - `_` or `?`, the **dynamic dimension escape hatch** (`DYN = -1` at runtime), which matches any dimension at compile time and defers validation to runtime bounds/shape checks.
   - The checker propagates known static shapes through `NdArray` constructors (`zeros`, `ones`, `full`, `from_list`, `from_view`, `from_bytes`, `dyn`), layout transforms (`transpose`, `swap_axes`, `permute`, `reshape`, `slice_axis`, `index_axis`, `row`, `squeeze`, `unsqueeze`), and tensor ops (`matmul`, `add`, `sub`, `mul`, `rmsnorm`).
   - Calling `a.dyn()` or constructing with `DYN` / non-constant dimensions erases static constraints cleanly where dimensions vary at runtime.
   - Diagnostics:
     - `XO1530`: static or symbolic shape/dimension mismatch (e.g., `[M, R, I]` passed to `[M, I, R]`, or `matmul` inner dims `[2, 3]` vs `[4, 5]`).
     - `XO1531`: rank mismatch (e.g., 2D array passed where 3D or 1D is required).
     - `XO1532`: invalid static reshape, permute, or axis specification (e.g., duplicate axis in `permute`, out-of-range axis, or product mismatch in `reshape`).

3. **Unblocking kernel checks, AD, and GPU lowering.**
   - Pure-Xo kernels expressed over `@shape`-annotated `NdArray` views carry complete rank, element type, and symbolic dimension relationships at compile time, providing the typed shaped IR boundary required by kernel call checking (decision 0770), reverse-mode autodiff, and MSL/SPIR-V lowering.

## Consequences

- `std/ndarray` lives outside `compiler/xo`'s closure (`scripts/gatelib/xo-closure.txt`), so pure-Xo tensor ops compile everywhere (arm64, x86-64, LLVM, wasm) without changing existing ABIs or breaking seeds.
- Transposing 3D LoRA adapters (`[M, R, I]` <-> `[M, I, R]`) or 2D weights becomes an O(1) `.permute([0, 2, 1])` view, with copies occurring only when `.contiguous()` or `.as_bytes()` is requested for contiguous device upload.
- Static shape checks catch rank errors, transposed-axis mismatches, and `matmul` dimension mismatches at `xo check` time without forbidding dynamic runtime shapes (`_` / `DYN`).
- Adding new `XO1530`-`XO1532` codes requires entries in `compiler/cli/core/explain_data.xo` and `spec/core.md` 10.6.

## Alternatives

- **Const-generic integer dimensions directly inside `Type` brackets (`NdArray[Float32, 2, 4]`, `NdArray[Float32, M, R, I]`).** Requires extending Xo's parser, `astcodec`, `TyKind`, unification, substitution, and all backend name manglers with integer/symbolic type-level expressions, and still cannot express symbolic relationships over runtime `Int` fields without polymorphism over dimension variables. Doc-tag `@shape` contracts plus checker flow cover both concrete literals and symbolic relationships (`[M, R, I]` vs `[M, I, R]`) with zero parser or ABI breakage, and remain compatible with adding explicit type-level dimension syntax later.
- **Runtime-only shape checks (NumPy/PyTorch style).** Simpler, but misses compile-time detection of `[M, R, I]` vs `[M, I, R]` swaps and rank errors before GPU runs.
- **Move-only mutable tensor (like `Buf` / `NumBuf`).** Prevents ergonomic value sharing across forward activation checkpoints and views; CoW over `View[T].into_buf()` gives Xo's standard value semantics while keeping unique mutations in-place.
