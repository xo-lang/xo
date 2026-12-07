# std/ndarray changes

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
