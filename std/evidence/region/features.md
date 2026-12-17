# std/region feature audit (decision 0691)

Every feature spec/std.md section 92 and decision 0754 items 2 to 5 promise for std/region and the prelude types it is
built with (View[T] and NumBuf[T]) with the test that holds it (`std/region_test.xo:NAME` is the `test "NAME"` there,
and the `region_cross_piece` golden reads across a piece boundary). The reference is the mapping and layout of
decision 0754 and, for the readers' values, Go's encoding/binary (the property in internal/goref/region). No Go package
maps to the module in scripts/stdaudit/map.txt. Keep this list current in each std/region change (0691 item 4).
Written 2026-12-17 (ds-1, task #2400).

- [x] map: the whole file at path as a Region over pieces of CHUNK (1 GiB) bytes mapped with read_mapped_at, a file of any size | 0754 | std/region_test.xo:a region reads the file's values in place
- [x] read_mapped_at: a range of a file (offset, n) as read_mapped gives a whole file, a fault for a negative or past-the-end range | 0754 | std/region_test.xo:read_mapped_at gives a range of a file
- [x] reads across a piece boundary (a file past CHUNK) | 0754 | internal/llvm/testdata/golden/region_cross_piece
- [x] where files cannot be mapped, a file up to CHUNK is read whole | 0754 | std/region_test.xo:a region reads the file's values in place
- [x] len: the number of bytes | spec 92 | std/region_test.xo:a region reads the file's values in place
- [x] slice: a Region sharing the mappings, O(1), bounded by itself and a fault outside it | spec 92 | std/region_test.xo:a slice shares the file and is bounded by itself
- [x] bytes: a view inside one piece, a copy across pieces, a fault outside r or for 4 GiB or more | spec 92 | std/region_test.xo:std/region reads a file's bytes through slices of slices, as a model of the bytes
- [x] view[T: Packed]: count values from a byte offset at any alignment, the mapping's bytes in place | 0754 | std/region_test.xo:a typed view reads unaligned elements
- [x] u8, u16_le, u32_le, u64_le, i32_le, f32_le and f64_le: unaligned reads at every offset as binary reads the bytes | 0754 | std/region_test.xo:every accessor at every offset reads what binary reads from the bytes
- [x] a Region reads the file's values as encoding/binary does (reference internal/goref/region) | 0754 | std/region_test.xo:a region reads the file's values as encoding/binary does
- [x] CHUNK is 1 GiB (1 << 30) | 0754 | std/region_test.xo:a large file reads in linear time (scaling guard: u32_scan)
- [x] packed_bytes, f32_bytes, f32_list, i32_bytes, i32_list, size_of and view_of for Packed elements, little endian | 0754 item 3 | std/region_test.xo:packed bytes, views of lists and their dot product
- [x] NumBuf: zeroed, len, at, set, freeze to a View without a copy, into_buf; dot and axpy with the stated order | 0754 items 4 and 5 | std/region_test.xo:a NumBuf is written in place and freezes to a view
- [x] a large file reads in linear time (scaling guard: u32_scan) | 0760 | std/region_test.xo:a large file reads in linear time (scaling guard: u32_scan)
