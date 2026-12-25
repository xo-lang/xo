# A std store in the cache can lose some of its part objects

Status: Observed (2026-12-25, main's `sep` check on one Mac)

## Symptom

TestDebugLineInlined, TestDebugLoclistsBudget, TestDebugLineDarwin and
TestDebugVars failed on one Mac at a commit that passed elsewhere, and
again at every later run with the same compiler. An empty private cache
(`XO_BACKEND_CACHE_DIR`) made the line tests pass.

## Cause

A darwin std store keeps its part objects in `KEY.store.parts/`, which a
separately compiled program's debug map names (decision 0401). The
cache's prune takes files one at a time, the least recently used first,
and past the size cap it takes any file idle for 2 minutes. Heavy use of
the shared cache (random program sweeps) took 14 of one store's 100
files. The reuse check looked at `KEY.store` and `KEY.stdf` only, so the
store was used without those parts, and nothing built them again until
the key changed.

## Fix

- The part directory holds `parts.count`, the number of objects it was
  made with. A darwin store whose count is missing or does not match
  counts as missing and is built again (`std_parts_whole`,
  compiler/xo/stdcache.xo). Test: internal/arm64 TestStdPartsEvicted.
- A sweep that builds thousands of programs runs with its own
  `XO_BACKEND_CACHE_DIR` and `XO_CACHE_HOME`.
