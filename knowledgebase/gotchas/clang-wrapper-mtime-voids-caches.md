# A rewritten clang wrapper voids every LLVM cache

Status: Observed 2026-12-03 (task #1205)

## Symptom

An XO_CLANG wrapper script (a shim that logs or times each clang call)
was written again before each run of an A/B. The "warm" run on host 2
took as long as the cold one (1,652 s against 1,656 s, devllvm): std's
LLVM objects and every program's backend cache entry were built again.

## Cause

xo names a tool by its output and its file (`tool_id`,
compiler/xo/tools.xo): `--version`'s text plus the path's size and
modification time. std's LLVM variant directory (`.llvm-ID`,
stdcache.xo's std_variant_llvm) and the backend cache key take that id,
so a wrapper written again, even with the same bytes, is a new clang to
every cache. This is on purpose: a replaced clang at the same path must
not reuse objects the old one made.

## Fix

Write a wrapper only when its text changes (write a temporary file,
`cmp -s` it with the wrapper, `mv` it over only when they differ), or
make it once outside the measured runs. A warm row after a wrapper was
written is void. Check with `--phase-times`: "cache std llvm ID ...
reused" with the same ID in both runs.
