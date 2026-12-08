# std/embed changes

## 2026-12-08: fix: DirFs.glob cleans the pattern and keeps "." as the root (task #1762)

- Kind: fix
- Commit: this push
- Found by: task #1762 (the #1735 path corpus work): an embedded tree's glob("js/../js/lib/*.js") now answers ["js/lib/x.js"], as the real Fs's glob and Go's filepath.Glob
- Go reference: Go's filepath.Glob: the pattern is Clean-ed before matching
- Test: std/embed_test.xo's "js/../js/lib/*.js" row (fails before the fix); the embed module test passes on arm64 and llvm
- Shipped in: not yet released

## 2026-12-05: Dir and its Fs in Go reference properties (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the embed corpus fuzz retired)
- Go reference: io/fs over testing/fstest's MapFS (internal/goref/embed, new)
- Test: std/embed_test.xo, four properties named "(task #1539)": 3000 cases on each of seeds 1 to 4 pass; read finding "a.txt/" as "a.txt" fails on seed 1
- Timing: none
- Shipped in: not yet released

The properties port the corpus generator's paths and patterns, now on
random trees as well: Dir.read and contains against fs.ReadFile, sub's
paths against fs.Sub, and fs().glob and read_dir against fs.Glob and
fs.ReadDir. TestEmbedFuzz and its stdproven line are removed.

## 2026-12-04: test: the Dir and its Fs read as io/fs (task #1278)

- Kind: test
- Commit: this push
- Found by: task #1278 (std test gaps, DeepSeek trial)
- Go reference: Go 1.26.11's embed package and io/fs (embed.FS implements fs.FS; BSD-3-Clause)
- Test: std/embed_test.xo: len, paths, contains, read, read_text (None for invalid UTF-8), sub, and the fs() read, read_text, exists, glob, read_dir and a refused write; 5 tests pass on arm64 and llvm
- Shipped in: not yet released
- Timing: none

Static cases beside the corpus embedfuzz, which compares the rest against Go's io/fs: a directory is not a file for contains, sub shares the files it took off, and every write is FsErr.Denied.

## 2026-11-17: fix: Dir.sub(".") is the whole Dir, and fs().glob(".") the root

- Kind: fix (behavior change)
- Commit: this push
- Found by: the new embed fuzz harness (embedfuzz, task #233), against Go's io/fs
- Go reference: io/fs Sub (Sub(fsys, ".") is fsys); filepath.Glob(".") (the real Fs's glob answers ["."])
- Test: std/embed_test.xo ("sub(\".\") is the whole Dir", "fs().glob(\".\") is the root"); corpus embedfuzz on arm64, llvm and go; TestEmbedFuzz (XO_EMBEDFUZZ_SEED) for fresh seeds
- Timing: none (one comparison per call)
- Shipped in: not yet released

`Dir.sub(".")` returned an empty Dir (it looked under the directory `./`); it is now the Dir itself, as Go's `fs.Sub(fsys, ".")`, natively and on the Go backend (std/rt/embed.go). `Dir.fs().glob(".")` returned no paths; it now returns `["."]`, as the real Fs's glob and Go's `filepath.Glob(".")`.

## 2026-11-16: perf: Dir.sub shares its files instead of copying them

- Kind: perf
- Commit: this push
- Found by: task #88 (performance Early to Proven), the module's first Go twin (bench/perf/embed: sub 2.085 of Go's fs.Sub on the Mac)
- Go reference: io/fs Sub (a wrapper that joins its directory to each name)
- Test: the embed_dir golden (a sub's len, paths, read, read_text, contains, a sub of a sub, its fs(), an empty sub); bench/perf/embed twincheck output matches Go
- Timing: bench/perf/embed on the Mac, Xo over Go: sub 2.085 to 0.268 (twincheck -time 3)
- Shipped in: not yet released

Dir.sub built a new map of every file under the directory. A Dir now keeps the prefix sub took off and shares its parent's map, as Go's fs.Sub wraps its FS: sub is constant time, and a read joins the prefix to the name. The Go backend (std/rt/embed.go) does the same. Two Dirs compare equal when they share the same files and prefix, so subs of different constants holding equal files no longer compare equal.

## 2026-10-21: feature: embed.Dir.fs, a read-only Fs over the files

- Kind: feature
- Commit: a0d510fd
- Found by: decision 0304's plan (Go's embed.FS is an fs.FS)
- Go reference: embed.FS (go1.26): Open, ReadDir, ReadFile, fs.Glob over the embedded tree
- Test: internal/llvm/testdata/golden/embed_dir_fs (arm64, LLVM, Go, amd64, wasm)

`d.fs()` returns an `Fs` over the Dir's files for code written against
`Fs`: reads, stat, read_dir, walk, glob and sub work; every write, open,
and lock is `FsErr.Denied`. On the native backends it is a std struct
converted to `Fs` (decision 0307).

## 2026-10-21: feature: std/embed, files embedded at build time

- Kind: feature
- Commit: 28b3fe3b
- Found by: owner request (Go's embed for Xo)
- Go reference: embed (go1.26): embed.FS keys, `.` and `_` names left out of a directory unless `all:`
- Test: internal/llvm/testdata/golden/embed_dir (arm64, LLVM, Go, amd64, wasm)

New module (decision 0304): `embed.Dir`, the files a constant embeds
with `embed("path or glob")`, and its lookups (read, read_text,
contains, paths, sub, len).
