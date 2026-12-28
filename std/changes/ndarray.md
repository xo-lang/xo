# std/ndarray changes

## 2026-12-28: feature: zero-allocation sgemm_into / sgemv_into with Accelerate AMX fast-path on darwin/arm64 (task #2630)

- Kind: feature
- Commit: this push
- Found by: task #2630 (dense CPU BLAS fast-path for `std/ndarray`)
- Reference: Apple Accelerate CBLAS (`cblas_sgemm`, `cblas_sgemv`) and pure-Xo `std/simd.F32x4` fallback
- Test: `std/ndarray_test.xo` ("ndarray: sgemm_into all transpose combinations, alpha/beta, offsets, and SIMD parity", "ndarray: sgemv_into trans/no-trans, strides, offsets, and SIMD parity", "ndarray: matmul accelerated fast-path on normal, transposed, and large 64x64 matrices"), `internal/stdtest/testdata/corpus/ndarray/ndarray_test.xo`
- Shipped in: not yet released

Added `sgemm_into`, `sgemv_into`, and `blas_backend` to `std/ndarray`, plus accelerated `matmul` dispatch for contiguous and transposed `NdArray[Float32]` views. On `darwin/arm64`, `std/native/ndarray_native.xo` lazily loads Apple's system `Accelerate.framework` (`cblas_sgemm` / `cblas_sgemv`) via `dlopen`/`dlsym` and operates directly on `View[Float32]` / `NumBuf[Float32]` backing pointers with zero heap allocations and zero copies (using `obj.scratch()` for the argument block). On Linux, Windows, FreeBSD, and WebAssembly, `sgemm_into` and `sgemv_into` fall back to a zero-allocation pure-Xo `std/simd.F32x4` FMA implementation.

## 2026-12-17: test: the feature audit (std/evidence/ndarray/features.md)

- Kind: test
- Commit: this push
- Found by: task #2405 (decision 0691): the feature audit found promised features with no test
- Reference: NumPy's ndarray model and gonum's blas32
- Measured: no speed claim
- Test: std/ndarray_test.xo "ndarray: full, from_view, from_strided, ones, eye_f64, randn_f32, and the accessors", "ndarray: index_axis, slice, swap_axes, squeeze, unsqueeze, broadcast_to, contiguous, as_view", "ndarray: set, set1, set3, fill and copy_from write a copy, never a shared view", "ndarray: to_f64, to_f32, matmul_f64, scale, add_ip, scale_ip, axpy_ip, sum_last"

## 2026-12-09: perf: a contiguous sum fast path (task #1841)

- Kind: perf
- Commit: this push
- Found by: `stdproven perf`'s profile of bench/perf/ndarray: `sum` called `flat_at`, which repeated `numel` and the contiguity check per element (42% of the case's CPU)
- Go reference: none (the bench twin is Go loops in the same order)
- Test: bench/perf/ndarray's twincheck, rounds 30 on linux/amd64: sum 1.569 to 1.285 Xo / Go (Xo 10.4 to 8.7 ms, Go 6.6 to 6.7 ms); add and mul 1.19; the results are bit-identical
- Timing: `xo bench --ab` on host 1 (linux/arm64), the base before this change against it, sum: wall 7.768 to 5.371 ms, B/A 0.691 (95% 0.66 to 0.719; 6 of 30 rounds used, an early max_rss stop), cpu B/A 0.694
- Shipped in: not yet released

`NdArray[Float32].sum` walks a contiguous buffer once instead of calling
`flat_at` per element, which repeated `numel` and the contiguity check. The
order and the Float accumulation are unchanged, so the bits are the same.
The bench's worst case is now its setup ("none", 1.306 Xo / Go).

## 2026-12-08: test: a Go-reference property (task #1833)

- Kind: test
- Commit: this push
- random finite float32 add, sub and mul against gonum v0.17.0 blas32.Axpy and the IEEE product (internal/goref/ndarray); 20,000 cases over seeds 1 to 4 on arm64 and llvm.

## 2026-12-07: feature: zero-copy NdArray.from_mmap and static from_region constructors

- Kind: feature
- Commit: this commit
- Found by: owner decision #770
- Go reference: none (Xo's own API)
- Test: std/ndarray_test.xo ("ndarray: zero-copy from_mmap and from_region views")
- Shipped in: not yet released

Added `from_mmap[T]` / `NdArray[T].from_mmap` for zero-copy shaped views over
effect-tracked `std/mmap.Mmap` mappings, plus the `NdArray[T].from_region`
static constructor alias.

## 2026-12-07: feature: shaped NdArray tensor views with CoW value semantics and static shape checking

- Kind: feature
- Commit: this commit
- Found by: decision 0794
- Go reference: none (Xo's own API)
- Test: std/ndarray_test.xo ("ndarray: constructors, strides, slices, permute, and reshape" and four more)
- Shipped in: not yet released

New module. `NdArray[T: Packed]` provides shaped N-dimensional views over packed
`View[T]` / `Bytes` / `region.Region` buffers with value semantics via
copy-on-write (`View[T].into_buf()`), zero-copy slicing/transposing/`permute`,
`Float16`/`BFloat16` conversion helpers, `QTensor` descriptors, and reference
tensor ops (`matmul`, broadcasting `add`/`sub`/`mul`, `sum_axis`/`mean_axis`/
`max_axis`/`sum_last`, `silu`, `softmax`, `rmsnorm`). Compiler shape checking
(`@shape` contracts, `XO1530` to `XO1532`) validates static and symbolic shapes
while supporting dynamic dims (`DYN`, `_`, `.dyn()`).

## Performance

### 2026-12-09: `scale`, `add_ip` and `copy_from` test contiguity once (#1869)
- On a contiguous array these loops read the buffer directly instead of
  calling `flat_at` per element (its range and contiguity tests).
  `from_list` and friends share a packed List's elements through
  the prelude's `view_of` instead of copying them.
- Test: `std/ndarray_test.xo` (unchanged, 8 pass); golden `view_of_lend`.

