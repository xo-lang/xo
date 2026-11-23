# std/region changes

## 2026-11-23: feature: a read-only range of a file of any size

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/region_test.xo ("a region reads the file's values in place" and five more)
- Shipped in: not yet released

New module. `map(fs, path)` gives a `Region` over a file of any size, mapped in 1 GiB pieces where files can be mapped: `len`, `slice`, `bytes`, `view[T]` and the unaligned readers `u8`, `u16_le`, `u32_le`, `u64_le`, `i32_le`, `f32_le`, `f64_le`. Where files cannot be mapped a file up to 1 GiB is read whole and a larger one is an error.
