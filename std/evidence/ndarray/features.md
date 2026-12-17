# std/ndarray feature audit (decision 0691)

Every feature spec/std.md section 97 and decision 0794 promise for std/ndarray, each with the test that holds it
(`std/ndarray_test.xo:NAME` is the `test "NAME"` there). The reference is NumPy's ndarray model (shape, strides,
offset, zero-copy views, broadcasting) and gonum's blas32 for the elementwise ops (internal/goref/ndarray,
std/evidence/ndarray/interop.md). No Go package maps to the module in scripts/stdaudit/map.txt. Keep this list
current in each std/ndarray change (0691 item 4). Written 2026-12-17 (xo-1, task #2405).

- [x] from_list, zeros, eye_f32; ndim, shape, strides, numel, is_contiguous; at, at2, get | 0794 | std/ndarray_test.xo:ndarray: constructors, shape/strides, and element indexing
- [x] full, ones_f32, ones_f64, eye_f64, from_view, from_strided (bounds checked), randn_f32 (deterministic by seed) | spec 97 | std/ndarray_test.xo:ndarray: full, from_view, from_strided, ones, eye_f64, randn_f32, and the accessors
- [x] dim (negative axis), offset, is_empty, dyn, flat_at in logical order | spec 97 | std/ndarray_test.xo:ndarray: full, from_view, from_strided, ones, eye_f64, randn_f32, and the accessors
- [x] zero-copy transpose, permute, slice_axis, row, reshape_view and reshape; from_bytes | 0794 | std/ndarray_test.xo:ndarray: zero-copy transpose, 3D [M, R, I] <-> [M, I, R] permute, slice, and reshape
- [x] zero-copy index_axis, slice, swap_axes, squeeze, unsqueeze, broadcast_to (stride 0); contiguous and as_view | 0794 | std/ndarray_test.xo:ndarray: index_axis, slice, swap_axes, squeeze, unsqueeze, broadcast_to, contiguous, as_view
- [x] value semantics: copy-on-write across shared, sliced and transposed views | 0794 | std/ndarray_test.xo:ndarray: value semantics via copy-on-write across shared, sliced, and transposed views
- [x] set, set1, set2, set3, fill, copy_from (broadcasting) write a copy, never a shared view | 0794 | std/ndarray_test.xo:ndarray: set, set1, set3, fill and copy_from write a copy, never a shared view
- [x] Float16 and BFloat16 conversions, as_bytes, from_region, QTensor (new_qtensor) | 0794 | std/ndarray_test.xo:ndarray: Float16, BFloat16, Bytes, Region, and QTensor interop
- [x] from_mmap: a zero-copy view of a mapped file | 0797 | std/ndarray_test.xo:ndarray: zero-copy NdArray.from_mmap with Float32 and BFloat16
- [x] matmul over transposed views, broadcasting add, rmsnorm, silu, softmax, sum_axis, mean_axis, max_axis | 0794 | std/ndarray_test.xo:ndarray: matmul (with transposed views), broadcasting, and pure-Xo rmsnorm
- [x] to_f64, to_f32, matmul_f64, scale, add_ip, scale_ip, axpy_ip, sum_last | spec 97 | std/ndarray_test.xo:ndarray: to_f64, to_f32, matmul_f64, scale, add_ip, scale_ip, axpy_ip, sum_last
- [x] add, sub, mul answer as gonum's blas32 and the IEEE product | 0794 | std/ndarray_test.xo:ndarray's elementwise ops answer as gonum's blas32 and the IEEE product
- [x] static shape contracts: XO1530 mismatch, XO1531 rank, XO1532 reshape/permute/axis; dyn() erases them | 0794 | test/errorcheck/ndarray_shape/main.xo
- [x] a float32 sum stays linear | 0760 | std/ndarray_test.xo:a float32 sum stays linear (scaling guard: sum)
