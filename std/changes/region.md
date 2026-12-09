# std/region changes

## 2026-12-08: test: a Go-reference property (task #1833)

- Kind: test
- Commit: this push
- a random file, offset and length against Go encoding/binary (internal/goref/region); 20,000 cases over seeds 1 to 4 on arm64 and llvm.

## 2026-11-23: feature: a read-only range of a file of any size

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/region_test.xo ("a region reads the file's values in place" and five more)
- Shipped in: not yet released

New module. `map(fs, path)` gives a `Region` over a file of any size, mapped in 1 GiB pieces where files can be mapped: `len`, `slice`, `bytes`, `view[T]` and the unaligned readers `u8`, `u16_le`, `u32_le`, `u64_le`, `i32_le`, `f32_le`, `f64_le`. Where files cannot be mapped a file up to 1 GiB is read whole and a larger one is an error.

## 2026-11-23: perf: the unaligned readers read their bytes in place

- Kind: perf
- Commit: this commit
- Found by: task #788 (stdproven perf, bench/perf/region scalar 1.87 times Go on the Mac)
- Go reference: encoding/binary's LittleEndian getters, which bench/perf/region's Go twin calls on a mapped file
- Change: `u16_le` to `f64_le` read a value that lies in one 1 GiB piece straight from the piece, with the bounds check inlined and the piece found by a shift and a mask; a value across two pieces, or a fault, goes to a slow path. Before, each read made a `bytes` view and called `binary.get_*`.
- Measured: host 1 `xo bench --ab` of bench/perf/region scalar (0409e45836 against this commit): cpu_ms 124.5 to 71.4, B/A 0.573 (95% interval 0.565 to 0.595); Mac best of 5: 125 ms to 74 ms, Go 69 ms. Same checksum.
- Test: std/region_test.xo ("every accessor at every offset reads what binary reads from the bytes")
- Shipped in: not yet released
