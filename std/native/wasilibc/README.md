# std/native/wasilibc

Origin: wasilibc the wasm32-wasip1 sources and sysroot headers of wasi-libc's wasi-sdk-34 tag (src/, include/, LICENSES/), copied unchanged

The C library xo builds for wasm32 programs that link C (`use c`, a
package's C sources): decision 0759 step 4, owner
decisions #343 (xo builds wasi-libc itself with clang and caches the
archive) and #358 (the pinned tag's source is vendored here, as
std/native/sqlite's amalgamation is: offline, reviewable, licenses
recorded). THIRD_PARTY_NOTICES item 13.

- [VERSION](VERSION): the tag, its commit and the file counts.
- [MANIFEST](MANIFEST): the archives (libc.a, libsetjmp.a, the
  wasi-emulated ones), each object's source and its flags, as the tag's
  CMake build gives them for wasm32-wasip1, one thread, dlmalloc and the
  Release build type. Fields are tab separated; a flag is one argument.
- src/: the sources at their paths in the tag, with every header of the
  directories they include from.
- include/: the sysroot headers at their installed names. Two are
  generated as the tag's CMake generates them: bits/alltypes.h (musl's
  tools/mkalltypes.sed) and wasi/version.h (`__wasip1__` defined).
- LICENSES/: the tag's license files (wasi-libc's Apache-2.0 with the
  LLVM exception, Apache-2.0 and MIT; musl's COPYRIGHT; cloudlibc's
  LICENSE; musl-fts's COPYING).

Nothing here is edited by hand. To update, check out the new tag and run
`go run ./scripts/wasilibc CLONE` (it replaces everything here but this
README), compile every MANIFEST entry with
clang's wasm32 target to check the set is complete, and update VERSION's
tag in THIRD_PARTY_NOTICES in the same commit.
