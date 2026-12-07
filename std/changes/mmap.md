# std/mmap changes

## Added

### Safe, effect-tracked zero-copy file mapping
- `Mmap` handle with `open(fs, path)`, `open_range(fs, path, offset, len)` (`uses fs.read`), `close()`, `is_closed()`, `is_mapped()`, `path()`, `offset()`, `len()`, `is_empty()`, `slice()`, `bytes()`, `all_bytes()`, `view[T: Packed]()`, `u8()`, `u32_le()`, `u64_le()`, `f32_le()`.
- `NdArray.from_mmap[T: Packed]` / `ndarray.from_mmap` interop and `@shape` tracking in `compiler/check/shapecheck.xo`.
- Test: `std/mmap_test.xo`, `std/ndarray_test.xo`, `internal/stdtest/testdata/corpus/mmap/mmap_test.xo`.
