# std/ndarray changes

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

