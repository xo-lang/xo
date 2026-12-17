# std/maphash changes

## 2026-12-17: feature: new module std/maphash, Go's seeded hash/maphash (task #2348, decision #945)

- Kind: feature
- Commit: this commit
- Found by: task #2348, field-audit gaps for prelude (hash/maphash rows)
- Go reference: Go 1.26.1 hash/maphash (maphash.go, maphash_purego.go) and runtime/hash64.go's wyhash
- Test: std/maphash_test.xo (hash grouping, unseeded and seeded, repeat and reset, sum/size/block_size, comparable, set_seed, fixed seed vectors)
- Shipped in: not yet released

New module. `Seed`, `make_seed(rand)`, `new(rand)`, `bytes`, `string`, `comparable[T]`, and `Hash` with `set_seed`, `seed`, `reset`, `write`, `write_string`, `write_byte`, `sum64`, `sum`, `clone`, `size`, `block_size` and `write_comparable[T]`. The wyhash keys are fixed constants rather than per-process random, so a Seed gives the same hash in every process and on every backend; the zero Seed faults as Go panics.
