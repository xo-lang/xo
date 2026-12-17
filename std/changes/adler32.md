# std/adler32 changes

## 2026-12-17: perf: the eight byte loop uses wrapping adds and a byte-sum multiply (task #2424)

- Kind: perf
- Commit: this push
- Found by: task #2424 (linux/amd64 host perf row failed at 1.182 worst: sum 1.139, keys 1.182, update 1.146)
- Go reference: hash/adler32 (adler32.go of go1.26.1): the same two sums mod 65521, nmax blocks; no behavior change
- Test: std/adler32_test.xo "a 128 MiB checksum stays within its time budget" and the module's fuzz property
- Timing: bench/perf/adler32 on the linux/amd64 host: sum 0.515, keys 0.861, update 0.529 (worst 0.855); ab-host on the amd64 host, 4 rounds: sum 0.45, keys 0.719, update 0.455

The inner loop computes the word's byte sum and weighted byte sum by
multiply and mask and adds with wrapping arithmetic, so the checked-add
overflow branches leave the loop: the same two sums mod 65521, faster than
Go's hash/adler32 on every workload.

## 2026-12-04: test: Go's hash/adler32 TestGolden block boundary rows

- Kind: test
- Commit: this commit
- Found by: task #1271 (test gaps; the corpus carries Go's golden strings but not these long rows)
- Go reference: hash/adler32 adler32_test.go golden (go1.26.1)
- Test: std/adler32_test.xo "as Go's hash/adler32 TestGolden: the 5,552 byte block boundary and the long runs"

The rows of a run of 0xff bytes of 5,548 to 5,555 bytes and a digit, and the
three long runs, are module tests now: the checksums at the block boundary,
and update from 1 and from a split.

## 2026-11-11: refactor: std/adler32's checksum is Xo on every backend (decision 0597 part 2)

- Kind: refactor
- Commit: this push
- Found by: decision 0597 part 2 (merge std modules with their native code)
- Go reference: none (no behavior change)
- Test: TestStdCorpora adler32 on go, arm64, llvm
- Shipped in: not yet released

checksum is `update(1, data)` in std/adler32.xo on every backend. update
stays the fast path: bodyless, std/native/adler32_native.xo's word loop on
the native backends (a byte by byte loop measured 1.085x the time), Go's
hash/adler32 on the Go backend.

## 2026-11-03: port: std/adler32, Go's hash/adler32

- Kind: port
- Commit: this commit
- Found by: the lead's roadmap (priority 2: the hash packages), std-coverage.md planned row
- Go reference: hash/adler32 (adler32.go: two sums mod 65521, nmax blocks) of go1.26.1
- Test: internal/stdtest/testdata/corpus/adler32 (Go's values: its golden strings and pseudo random buffers of lengths that cross the word step and the block, split at several points) on arm64, LLVM and the Go backend; bench/perf/hash twincheck
- Timing: see bench/results/std-twin-rows9-2026-11-03.md

`adler32.checksum` and `adler32.update` (spec/std.md 52). With 64 bit sums the modulus is taken once a megabyte, not every 5,552 bytes.
