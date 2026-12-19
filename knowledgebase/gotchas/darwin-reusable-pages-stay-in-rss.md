# Pages given back on darwin stay in ps's resident size

Status: Observed (2026-12-19, xo-claude-1, task #2495).

Symptom: after the heap gives free pages back on the Mac (decision 0676's
sweep, the large block cache, the page block scavenger), `ps -o rss`,
`top`'s RSIZE and `/usr/bin/time -l`'s maximum resident set size do not
move: a program that freed a 70 MB burst still shows 70 MB resident.

Cause: darwin's allocator advice is MADV_FREE_REUSABLE (as libmalloc's and
Go's), which marks the pages reclaimable and takes them out of the
process's footprint at once, but leaves them resident until the system
needs the memory. MADV_DONTNEED and MADV_FREE change neither number on
darwin. Measured with a 64 MB anonymous mapping, touched then advised
(scratch probe, 2026-12-19): ps rss 81 MB before and after every advice;
footprint 74 MB, then 10 MB after MADV_FREE_REUSABLE and unchanged after
MADV_DONTNEED or MADV_FREE. Only replacing the mapping (mmap MAP_FIXED)
dropped both. Touching reusable pages again without MADV_FREE_REUSE left
the footprint at 10 MB: the pages in use were not counted.

Fix: on darwin judge idle memory by the footprint (`footprint -f bytes
--noCategories PID`, Activity Monitor's Memory column, what memory
pressure and jetsam count), not by rss (internal/llvm
TestRuntimeHeapIdleDarwin). Pair every MADV_FREE_REUSABLE with
MADV_FREE_REUSE before the pages are used again (heapos.xo advise_run and
pool_take; cache_advise), or the footprint undercounts.
