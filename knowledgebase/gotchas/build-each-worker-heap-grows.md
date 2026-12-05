# A build-each worker's mapped heap grows while its live heap stays flat

Status: Observed (2026-12-02, Xo Lang 1, task #1177).

## Symptom

The LLVM goldens (`xo dev goldens --backend=llvm`, the gate's devllvm
step) run long-lived `xo dev build-each` workers. Their RSS grows with
the programs they build and never levels off: 1.1 to 2.65 GB over 591
programs on host 4 (#1170 sample 3), about 10 MB a program late in the
run. With 6 workers counted at 3,500 MB each the container peaked at
23,928 MB of 22,290 MB available.

## Cause

Not a leak of live objects: one worker's live heap was 159.96 MB at
build 10 and 166.09 MB at build 40, while the heap it maps (phase-times
`heap_mb`) went from 279 MB at build 1 to 2,218 MB at build 80. The
allocator keeps the pages. `debug.mem_trim()` between builds
(`XO_EACH_TRIM=1` on a test branch) does not return them: 80 builds on
host 4 peaked at 2,192 MB with the trim and 1,861 MB without, heap_mb
2,788 and 2,218 MB at build 80 (trimab1.log in the agent's notes).

## Fix

Size the workers from what a whole run reached, not from one build:
internal/devgoldens counts an LLVM worker at llvmJobMB (4,000 MB from
#1170's cgroup peak of 3,988 MB a worker, which counted page cache; 2,700
MB since task #1179, below), and TestLLVMWorkersFitMeasuredPeak fails when
the workers chosen for a host's free memory pass its measured peak.

The pages stayed for a reason found in task #1179 (2026-12-02): the
checker parses each std file once per process and keeps the parse in
`parse_cache` for the next build (decision 0209). Those parses were made
in the heap region (decision 0633), which build-each releases after each
build; a region unit that still holds a live block never goes back to the
pool, so every build's new std parses pinned units scattered over the
carve and the next build carved more (about 30 MB a build: carved 932 MB
at build 21, 1,544 MB at build 40; units taken 144,631 to 261,009). A
heap snapshot after build 5 and after build 35 (`XO_PROF_HEAP_AT`, `pprof
-base`) put all 64 MB of growth under check.Checker.parse_cached.
`parse_cached` now pauses region mode around a std parse it keeps, as
lexer.string_lit does for string literals; bcache.xo's parse_prefetch
does the same for the std parses it makes ahead, and `xo dev
build-each` runs each build in its own function (dev.xo
build_each_one), so the build's options and result are freed before the
release: freed after it, their blocks went to the normal lists and their
units never pooled. With the three, 80 LLVM goldens in one worker on
host 3 peaked at 2.03 GB, not 2.84, and the region carved 720 MB, not
2,200 (hs12c, hs14 in the agent's notes).

The worker still grows about 17 MB a build (hs17: VmRSS 696 MB at build
8, 1,160 at 39, 1,662 at 79), about half region carve and half normal
heap. The normal heap's trim (heapos.trim_thread) gives back only free
blocks of a page or more; a small class's free blocks stay on its list
for the life of the process and serve no other class (hs15: 896 MB on
the free lists at exit, 131 MB of it 880-byte blocks), and the LLVM
lowering, most of a build's allocation, runs outside the region.

The growth's cause (task #1186, 2026-12-03): region_give puts a
window's leftover free blocks on the main central lists, and region
records that ran out of a class carved a new chunk instead of taking
them back (hs23 on host 2: 956 of 992 MB of free blocks under 16 KiB
sat on the main central lists at build 80). Two changes fix it.
Region records borrow a class's magazine from the main central list
before a new chunk (heapos.region_borrow, page classes included), and
build-each's LLVM emit (build_llvm's generate) runs in region mode, so
the build's release gives its blocks back. The borrow alone was not
enough: of three runs on host 2, two stayed flat (+17 and +4 MB) and
one grew +471 MB, more than either run without it, while the main
heap's chunks went from 125 to 372 over builds 10 to 40. With the emit
window the main heap went from 104 to 118 chunks (host 3). `xo dev
goldens` no longer recycles its build-each workers every 10 builds (the
WORKER_BUILDS recycle of task #1179 and TestLLVMWorkerRecycled are
gone). TestBuildEachHeapFlat builds 40 LLVM goldens in one worker and
bounds the growth of its least resident memory, builds 11 to 20 against
31 to 40 (one build's reading swings by hundreds of MB as the age pass
gives units back: 1,349 MB at build 22, 837 at build 30), and its page
chunks from build 10 to 40: before the fix, two runs on host 2 grew
+271 and +393 MB; with it (and the prune fix below), two runs of 80
different LLVM goldens in one worker on host 3 (hs31, backend cache on)
grew +125 and +84 MB in least resident memory from builds 10 to 19 to
builds 70 to 79 (663 to 788 MB, 709 to 793 MB), about 2 MB a build
against about 17 before; the main heap's chunks still creep (106 to 176
and 104 to 173 over builds 10 to 80). The release line under
XO_HEAP_REGION_STATS=1 now ends with `chunks rgn N main N page N
resident N MB`. llvmJobMB (2,700 MB) was measured with the recycle on
host 4 (2026-12-03, peak5: all
1,037 programs, 6 workers, caches off, 5 s samples): the xo workers and
their clang and ld children peaked at 12,759 MB summed RSS, 2,126 MB a
worker (llvmWorkerPeakMB), the cgroup's anon memory at 12,036 MB, one xo
at 1,578 MB; one worker without the recycle reached 1,333 MB maxrss over
80 builds (hs27). Read a peak from summed RSS or memory.stat anon, never
memory.current or memory.peak: those count page cache, and peak4's
memory.peak was the 24 GB limit 270 s in.
TestBuildEachRegionCarveFlat (internal/devgoldens) holds the carve over
16 different goldens to its budget.

With the backend cache on, the growth came back in some runs (lc3 on
host 3: 2 of 3 runs of 40 builds) for another reason: a fiber parked
inside a region window. bcache.xo's parse_prefetch stores std parses
inside check_program's window, and the store's due prune
(prune_backend_cache) ran `/bin/sh` and waited for it; the std parses
paused the window (`heap_region(5)`), and a parse that met a lazy
constant another task was building (consts.slow) parked on its wait
list. A fiber that resumes on another thread leaves the first one
counted in region mode (pool.held and the region's active count), so
every later release is refused and the region keeps all it carved. The
prune now leaves the window around its child, and the std parses (check
load.xo parse_cached, parse_prefetch) leave and enter it again instead
of pausing it. Under XO_LOCKCHECK=1 a park or a child wait while the
thread holds a runtime lock or a window stops xo (exit 70) with the
parking fiber's stack (pool.park_check, cabi lock_held_park), where
lock_held_switch had printed no stack. TestBuildPruneOutsideRegion
builds twice in one cache with a prune due under XO_LOCKCHECK=1: it
failed 3 of 3 runs at the base (the prune's wait) and passes 3 of 3.

The main heap's creep (task #1208, 2026-12-03): the central lists keep
each prefixed class's free blocks for that class alone (heapos cut_for
cuts a larger class's magazine into a smaller one, never the other way),
and the sweep that gives whole free units to the pool (decision 0676)
runs on the age pass, which waits a pass before it gives a unit back. A
build that needed more of a class than any before carved new chunks while
the classes the last builds needed held their stock, about a chunk a
build. `xo dev build-each` now calls `internal.heap_region(37)`
(heapos.sweep_now) after each build's region release: the sweep of the
central lists and the thread's own, every whole free unit pooled at once,
where heap_grow carves any class from it (pool_take). Linux only, as the
sweep; XO_BUILD_EACH_SWEEP=0 turns it off.
The sweep alone did not stop it with the backend cache on: heap_grow
takes a pooled run of free units before it maps a chunk, but pool_pick
looked only at the pool's last 64 entries, and a one unit need took the
last entry whatever its length, splitting the long runs that the two
unit classes (73 to 76, 5 to 8 KiB) then missed: every new main chunk
from build 10 on was such a miss (hb50 in the agent's notes, 13,491
pool entries and 409 MB pooled at build 80). pool_pick now scans the
whole pool and gives a one unit need a one unit run first. Neither
change works alone: without the sweep the pool stays small (pool_pick
alone grew +78 main chunks over builds 40 to 80 where the base grew
+52, hb55), and without pool_pick the sweep's units are missed.
TestBuildEachHeapFlat builds the same 40 LLVM goldens twice in one
worker and bounds the main chunks mapped in the second pass at
heapMainChunkBudget. Those two still left +52 to +71 (hb58, hb66) with
the backend cache on (task #1311): build-each carries the std parse
cache from one build to the next, and parse_prefetch put each program's
own parses into it, then rebuilt it as a new map of the std entries at
the end of every build, and decoded all of std again each build even
when the cache held it (about 130 MB allocated a build, hb68c). The
program's parses now go to a field of that check only
(Checker.prog_parses), the map is no longer rebuilt, and the prefetch
skips a std file the cache holds with the same source, sig and lazy
mode. Second pass main chunks: +25, +0, +31 (host 3, hb70). The region
then carved its own chunks up to the first pass's high-water instead of
borrowing the main heap's surplus (42 to 73, flat in the second pass,
hb71), so the test measures region and page growth over the second pass
too, and bounds the three together at build 40 (heapPass1ChunkBudget,
220, the base's count). Still open under #1208: resident grows about
+100 MB in the second pass while chunks grow +12, as the main pool's
units are taken and not pooled again (hb71: 30,924 to 2,295).
TestRuntimeHeapSweepNow (internal/llvm) makes and frees 8 MiB of a larger
class in each of 12 rounds: without the sweep the rounds map new chunks,
with it they carve the pool.

The units taken and not pooled again (task #1208, 2026-12-05, hb84 to
hb93): the parse cache was ruled out (flat in the second pass: 266
entries, none added or replaced, hb84). A census of the gaps (memory on
no free list) in units 90 to 99% free, against build 40's, found 16,561
of build 80's 23,170 new gaps all zero: never carved memory right after
a free block. pool_take and chunk moved a record's bump to a new run or
chunk and left the old bump's tail on no list, so its unit was never
whole free and the sweep never pooled it again; every run taken left one
more. heapos.bump_retire now puts the tail on the record's lists as free
blocks of classes 1 to 64 first (normal records only: a region's chunks
go back whole). TestRuntimeHeapBumpTail (internal/llvm) frees one run's
blocks after the bump left it: the sweep gave back 0 of its 1 unit, now
1. Build-each with it on every record (census on): main chunks 56 to 56
over the second pass where they went 57 to 73, resident +59 MB where
+224 (hb85, hb86); single runs without the census vary widely (hb93).

General rule: anything a cache keeps past the region's release (the
parse cache, interned strings) must be allocated outside the region:
paused (`internal.heap_region(5)` and `(6)`) only when nothing between
can park or yield, else left (`(2)`) and entered again (`(1)`), which
stays balanced on whatever thread the fiber resumes on. Never wait for
a child process or park inside a window.
