# std/mmap feature audit (decision 0691)

Every feature spec/std.md section 99 and decision 0797 item 1 promise for std/mmap, each with the test that holds it
(`std/mmap_test.xo:NAME` is the `test "NAME"` there). The reference is Go's syscall.Mmap view of a file's bytes
(internal/goref/mmap, std/evidence/mmap/interop.md). 0797 names the whole-view reader `as_bytes()`; spec/std.md and
the code call it `all_bytes()`. `xo test` runs these cases on the in-memory MemFs, which has no OS mapping (the
buffered fallback), and `--real` on the native file system (the mapping). No Go package maps to the module in
scripts/stdaudit/map.txt. Keep this list current in each std/mmap change (0691 item 4). Written 2026-12-17 (xo-1,
task #2405).

- [x] open and open_range: a read-only view of a file or of a range of it | 0797 | std/mmap_test.xo:mmap: open, open_range, slice, view, scalar readers, and close
- [x] path, offset, len, is_empty | spec 99 | std/mmap_test.xo:mmap: open, open_range, slice, view, scalar readers, and close
- [x] slice, bytes, all_bytes: bounds checked, an error and not a fault out of range (Int's ends included) | spec 99 | std/mmap_test.xo:mmap: open, open_range, slice, view, scalar readers, and close
- [x] view[T: Packed]: a typed zero-copy view | 0797 | std/mmap_test.xo:mmap: open, open_range, slice, view, scalar readers, and close
- [x] u8, u32_le, u64_le, f32_le | spec 99 | std/mmap_test.xo:mmap: open, open_range, slice, view, scalar readers, and close
- [x] close: deterministic, twice is no error, a read after it is an error | 0797 | std/mmap_test.xo:mmap: open, open_range, slice, view, scalar readers, and close
- [x] open maps the whole file in one call; is_mapped is maps_files(fs) (mapping or buffered fallback); an empty file; a missing file NotFound | 0797 | std/mmap_test.xo:mmap: open maps the whole file in one call, as open_range does (task #1869)
- [x] a mapped slice reads the file's bytes, as Go's syscall.Mmap view holds them | 0797 | std/mmap_test.xo:a mapped slice reads the file's bytes, as Go's syscall.Mmap view holds them
- [x] NdArray.from_mmap and from_mmap[T]: a zero-copy shaped view; a write copies, the mapping stays | 0797 | std/ndarray_test.xo:ndarray: zero-copy NdArray.from_mmap with Float32 and BFloat16
- [x] many slice views stay linear | 0760 | std/mmap_test.xo:many slice views stay linear (scaling guard: slices)
