# std/region changes

## 2026-12-10: perf: a read in a Region's first piece is one comparison and the load (task #1950)

- Kind: perf
- Commit: this push
- Found by: task #1950 (std/evidence/region/perf.md at 41220e53c: bench/perf/region scalar 1.053 and 1.056 of Go on linux/amd64 in two 30-round runs, bar 1.05)
- Go reference: encoding/binary's LittleEndian getters over a mapped []byte (the twin)
- Change: a Region keeps its bytes from its start to the end of its first mapped piece (all of it for a file under 1 GiB); `u8` and `u16_le` to `f64_le` read there after one comparison, where each read looked up its piece (a bound, the piece's index and its own bound, two loads and the address). A read past the first piece takes the old path.
- Measured: linux/amd64 `xo bench --ab` of bench/perf/region scalar (base a331eadd03 against this change): wall_ms 121.1 to 111.0, B/A 0.916 (95% interval 0.909 to 0.926), stopped early after 24 of 32 rounds; max_rss_kb unchanged (B/A 1.0)
- Test: std/region's tests; bench/perf/region's checksums match its Go twin on every workload; test/codegen/regionread
- Shipped in: not yet released

## 2026-12-10: perf: the readers' bounds test and address carry no overflow branch (task #1888)

- Kind: perf
- Commit: this push
- Found by: task #1888 (ds-2, bench/perf/region scalar 1.10 times Go on the Mac at deafb1c279)
- Go reference: encoding/binary's LittleEndian getters, which have no overflow checks
- Change: `u8` and `u16_le` to `f64_le` compute `r.size - w` and `r.base + i` with wrapping arithmetic: a size is not negative, `i` is checked below it, and base plus size is an offset in the file, so neither can overflow, and each read no longer pays a checked subtract, a checked add and their `b.vs` branches
- Measured: no measurable change. Host 1 `xo bench --ab` of bench/perf/region scalar (base against this change, 6 rounds): wall_ms 71.37 to 70.64, B/A 0.99 (95% interval 0.952 to 1.041). The loop's remaining cost is elsewhere: it reloads its bound and sum from stack slots each element
- Test: test/codegen/regionread (a loop of `u32_le` reads: the address is a plain `add` into the piece mask and the bound a plain `sub`; a read across pieces still checks)
- Shipped in: not yet released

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
