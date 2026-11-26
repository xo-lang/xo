# A scratch buffer mapped anew each call costs a page fault a page

Status: Observed (2026-11-26, task #982)

**Symptom.** `read_ranges` on a direct file was correct and kept the file
cache clean, but xo-ai's model runs spent 8.0% (Maya-XS) and 7.2% (MLX
4 bit) more time in reads than its C shim, the same for small and large
ranges: a cost per byte, not per call.

**Cause.** Each call mapped its bounce buffers (std/native/llrt/fsops.xo
ranges_bounce, `heapos.map`) and unmapped them at the end. A new anonymous
mapping is zero-fill on first touch, so every page read through the
bounce buffer was one page fault, on every call. The same batches (1,000
calls of 26 unaligned ranges of 1.6 MB, 41.6 GB) took 2,519,477 page
reclaims against 10,520 for the shim, whose malloc'd buffer is reused
memory: 41.6 GB / 16 KiB a page. Instructions were 42.2e9 against 21.0e9
and system time 8.22 s against 5.14 to 5.68 s.

**Fix.** Keep the mapping between calls (fsops.xo bounce_take and
bounce_put, two kept in static words). cmd/xo TestReadRangesKeepsBounce
counts a child's page faults for 10 and 210 calls and fails over 8 a
call.

**How to find it.** Wall time was too noisy on a shared machine to show a
7% gap. `/usr/bin/time -l` on the two programs did at once: page
reclaims, instructions retired and system time do not move with other
jobs. A runtime path that maps and unmaps per call (a scratch buffer, a
stack, a table) is worth one such run before it ships: compare the page
reclaims with the bytes touched.
