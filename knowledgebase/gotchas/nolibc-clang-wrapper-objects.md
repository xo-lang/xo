# A clang wrapper's objects fail a link with no C library

Status: Observed (2026-11-23, task #678; fixed by task #801).

## Symptom

A Linux LLVM build run through scripts/goldsel/trace.sh (its `XO_CLANG`
wrapper adds cov.o to every link) compiled the whole program for 18
minutes, then failed in ld.lld with `undefined symbol: fopen`, `dladdr`
and `ftruncate`, referenced from cov.o.

## Cause

A Linux program with no `use c` links no C library (decision 0206:
`-static -nostdlib`). The wrapper's object calls the C library, which
nothing in that link defines. The link is the last step, so the failure
came after the compile. cov.o is reached only through guards in the IR,
so `--gc-sections` alone does not show it on an empty program.

## Fix

Since task #801 `nolibc_preflight` (compiler/xo/nolibcprobe.xo) links an
empty program through `$XO_CLANG` with the link's own flags and
`--no-gc-sections` before the compile, defining `_start`, cabi_libc's
functions and (arm64) the outline atomics, and fails with XO1521 naming
the object and the symbol. A passed probe is memoized in the backend
cache under `nolibcprobe/`, keyed by the clang path, size and modified
time and the flags. For such a run, set `XO_NOLIBC=0` (the C library is
linked) or keep the wrapper's object out of the link.
