# 0809: a mapped file's object header in a pooled slot, the file mapped once

Status: Accepted (owner, 2026-12-10, xw decision #833; proposed 2026-12-09, xo-lang-1, task #1883). Runtime only: no language, std surface or ABI change.

## Context

Fs.read_mapped and std/mmap (decision 0402) give a mapped file as a Str or Bytes view of a heap-like object.
sysio.map_range makes that object by mapping MAP_LEAD (64 KiB) plus the file's size anonymous, mapping the file
over it at +64 KiB with MAP_FIXED, and writing the object's header and the release words (MAPPED_PREFIX,
MAPPED_MAGIC, the region's address and size) in the anonymous page just below the file. Release is one munmap.

bench/perf/mmap churn (200 opens and closes of a 16 MiB file) is 1.13x Go (ds-1, task #1841; profile 61.6%
heapos.unmap_os, 29.5% sysio.map_range). A per-part timing on host 1 (linux/arm64, 2026-12-09, three rounds;
~/xo-lead/notes/xo-lang-1/t1883/notes.md) gives, per map and unmap of the 16 MiB file:

| scheme | ns/op |
|---|---|
| Go: one file mmap | 920 to 1,143 |
| today: reserve + MAP_FIXED file + header write | 4,035 to 5,562 |
| the same without the header write | 2,083 to 2,356 |
| header page pre-faulted (MAP_POPULATE) | 5,246 to 5,540 |
| PROT_NONE reserve + one header page | 4,776 to 8,539 |
| file mapped, then one anonymous page below it | 3,461 to 4,541 |

The header page's first write (a fault that zero-fills a page) is about 2 us and the second mmap about 1.1 us.
No mmap flag removes them: any scheme that puts a fresh anonymous page beside the file pays the fault.

A view is (object, len | off << 32) (llrt/obj.xo), so its offset is 32 bits: the header cannot live just anywhere.

## Decision

1. The header and the release words of a mapped file's object live in a slot from a pool: pages of slots mapped
   once by the runtime and reused (a lock-protected free list in llrt; slots are never returned to the system).
2. map_range maps the file read only, without MAP_FIXED, at a hint just above the pool's first page, then
   takes a slot from a page below the file's address A within reach (A - (the slot's data start) = d, d > 0 and
   d under 4 GiB less 64 KiB, the most read_mapped_at adds); with none, it maps a new page with a hint just
   below A. The object is the slot and the view's offset is d: the bytes are reached as today, object plus
   header plus offset. A new page out of A's reach is kept (up to 64 pages) for the maps after it: macOS places
   a mapping at the first gap from the low end, so the page under a file is taken and the new page lands above
   it, and the next file's hint then puts it above that page; Linux, from the high end, honors a hint below
   the file. When no slot is found the file is unmapped and today's reserve + MAP_FIXED path runs.
   (As built, 2026-12-10: the order is the file first, then the slot, where the Proposed text had the slot
   first and the file hinted above it; std/native/llrt/mapslot.xo, sysio.xo map_slotted.)
3. The slot keeps MAPPED_PREFIX and MAPPED_MAGIC below the object and the file's address and size beside them, so
   heapos.mapped_obj and release find a mapped object as today; release unmaps the file and returns the slot.
4. Everything that reads a mapped object's bytes already adds the view's offset to the object (raw.bytes_addr,
   rt.str_at, the emitters' inline string code); nothing bounds off + len by the object's capacity word except the
   append takeover, which refuses a view (an >> 32 != 0). Building it checks each of these, plus maptab.record,
   XO_LEAKCHECK (alloc.xo) and the external-object count (obj.xo), and keeps Bytes.into_builder copying a mapped
   object (decision 0722).

## Consequences

- A map costs one mmap and a free-list pop, a close one munmap and a push: the same system calls as Go.
- The pool holds at most as many slots as mappings ever open at once, a few bytes each.
- A mapping whose hint the kernel ignores costs what it costs today. Darwin and Linux both honor a free hint.
- Proof: an `xo bench --ab` row of bench/perf/mmap churn on host 1, and llrt tests that a hinted map and a
  fallback map both read their bytes and release (the slot back in the pool, the range unmapped).
- Linux 6 pads a file mapping of 2 MiB or more by 2 MiB to align it for huge pages and honors a hint only
  where the padded length fits (as built, 2026-12-10): a new page goes 2 MiB further below the file than it
  needs (mapslot.THP_PAD), so the hole a released file leaves above it takes the next file. With the page
  just below the file, every map of a 16 MiB file took a new page 18 MiB lower and the pool's walk grew
  with them (host 1: 50,000 maps 611 times main's time). The pool also holds at most 64 pages: a placement
  this does not foresee falls back to the region scheme instead of growing.
- Measured (2026-12-10): `--ab` on host 1, bench/perf/mmap churn 50000: wall B/A 0.445 (0.378 to 0.494);
  scorecard twin churn row (200 maps) 1.272 to 1.179 of Go, the setup row (`none`) 1.19 on both sides.

## Alternatives

- MAP_POPULATE, a PROT_NONE reserve, or a single anonymous page below the file: measured above, none reaches Go.
- A view offset wider than 32 bits: an ABI change in every backend for one bench row.
- Reading small files instead of mapping them: churn maps a 16 MiB file; the cost is per map, not per byte.
