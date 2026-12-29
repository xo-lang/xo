# std/mmap changes

## 2026-12-29: added: contiguous 64-bit `MappedRegion` (> 4 GiB) for zero-copy FFI/GPU interop (#2650)

- Kind: added
- Commit: this push
- Found by: task #2650 (0.69.0 P0: Metal `newBufferWithBytesNoCopy` for multi-GiB model weights)
- Reference: POSIX `mmap`/`munmap`/`madvise(MADV_WILLNEED)` and macOS `fcntl(F_RDADVISE)`
- Measured: no speed claim
- Added `MappedRegion`, `open_region(fs, path)`, `open_region_range(fs, path, offset, len)`, `raw_ptr() -> UInt64`, `len() -> Int`, `is_empty()`, `is_closed()`, `path()`, `offset()`, `advise_willneed(fs)`, `advise_willneed_range(fs, offset, len)`, `read_bytes(offset, len)`, and `close()`. Maps a single contiguous 64-bit read-only OS window with no 4 GiB cap on 64-bit macOS and Linux; returns `FsErr` cleanly on wasm, Windows, FreeBSD, and virtual/mock `Fs`.
- Test: `std/mmap_test.xo` ("mmap: MappedRegion contiguous raw_ptr, advise_willneed, range, and close (#2650)").

## 2026-12-17: test: the feature audit (std/evidence/mmap/features.md)

- Kind: test
- Commit: this push
- Found by: task #2405 (decision 0691): the feature audit
- Reference: Go's syscall.Mmap
- Measured: no speed claim
- Test: none new: the existing std/mmap_test.xo cases and std/ndarray_test.xo's from_mmap case hold every feature

## Added

### Safe, effect-tracked zero-copy file mapping
- `Mmap` handle with `open(fs, path)`, `open_range(fs, path, offset, len)` (`uses fs.read`), `close()`, `is_closed()`, `is_mapped()`, `path()`, `offset()`, `len()`, `is_empty()`, `slice()`, `bytes()`, `all_bytes()`, `view[T: Packed]()`, `u8()`, `u32_le()`, `u64_le()`, `f32_le()`.
- `NdArray.from_mmap[T: Packed]` / `ndarray.from_mmap` interop and `@shape` tracking in `compiler/check/shapecheck.xo`.
- Test: `std/mmap_test.xo`, `std/ndarray_test.xo`, `internal/stdtest/testdata/corpus/mmap/mmap_test.xo`.

## Performance

### 2026-12-10: a map is one mmap of the file (#1883, decision 0809)
- `open` and `open_range` (through `read_mapped` and `read_mapped_at`)
  mapped 64 KiB of anonymous memory plus the file's size, mapped the file
  over it with MAP_FIXED and wrote the object header in the page below
  (a page fault): about 4 to 5.6 us a map on host 1 against Go's 1 us. The
  runtime now maps the file alone and keeps the header in a slot from a
  pool of pages mapped once (std/native/llrt/mapslot.xo).
- `--ab` on host 1 (linux/arm64), bench/perf/mmap `churn 50000`: wall
  B/A 0.445 (0.378 to 0.494), 232.6 ms to 103.5 ms; the twin's churn row
  (200 maps) 1.272 to 1.179 of Go's time, the setup row 1.19.
- Tests: `std/native/llrt/heapos_test.xo` (a slot taken and given back),
  `std/native/llrt/fsops_test.xo` (Linux: the pool's first page leaves the
  huge page pad below a 16 MiB file; 300 maps grow the pool by at most
  two pages).

## Fixed

### 2026-12-12: a map whose header slot is 2 GiB or more below the file (#2062)
- `open`, `open_range` and `fs.read_mapped` faulted "integer overflow:
  N << 32 does not fit Int" when the view's offset from its header slot
  (since #1883) had bit 31 set, as XO_HEAP_GUARD's placement made on
  linux/arm64 (scheduled golden-freecheck, fs_read_mapped, at 5f2444d51a).
  The offset is read unsigned and reaches 4 GiB; the view word now packs
  it with a wrapping shift.
- Test: `std/native/llrt/sysio_test.xo` (an offset of 2240106376 and the
  reach's end; before: the same fault).

### 2026-12-09: the bounds message no longer overflows Int (#1851)
- `Mmap.check_range`'s out-of-range error computed `offset + len` in its
  message, so a range at Int's ends (Int.min/Int.min, Int.max/1, read as
  Int from a u64) faulted with "integer overflow" instead of returning the
  bounds `Err`. The message says "past Int's range" when the sum would
  overflow.
- Regression rows in `std/mmap_test.xo`; found by std/mmap's 2,000-case
  interop property. The interop's scaling program also compiled only with
  `var m` now (XO0501).

## Performance

### 2026-12-09: `open` maps a file with one open and fstat (#1869)
- `open(fs, path)` stat'ed the path, then `open_range` stat'ed it again
  before the runtime opened, fstat'ed and mapped it; on a file system that
  maps (`maps_files`), a file of at most 1 GiB is now mapped by the
  prelude's `read_mapped`, its length the mapping's: two stat calls fewer
  per open (std/mmap's open and close churn was 1.16 of Go's time, Go
  mapping after one fstat). Larger files and the read fallback are
  unchanged; a missing file is still `FsErr.NotFound`.
- Test: `std/mmap_test.xo` ("open maps the whole file in one call").

### 2026-12-09: the read fallback and `open_range` stat once (#1841)
- After #1869, `open`'s read fallback still stat'ed the path and then
  `open_range` stat'ed it again; both now share `open_at_size` with the size
  their one stat read. A file system that does not map, and every
  `open_range` caller, touch the path once; the map path is unchanged. The
  bounds check and its error are the same.
- Found by: task #1841's perf profile of std/mmap's open and close churn
  (28% of it in statx, three stats a cycle).
- Test: `std/mmap_test.xo` (the open and range cases, including the bounds
  errors).
