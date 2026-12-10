# Linux ignores an mmap hint that fits the file but not its huge page pad

Status: Observed (2026-12-10, task #1883)

## Symptom

The mapped file header pool (decision 0809) worked on the Mac and in
Docker Desktop, but on hosts 1 and 2 (linuxkit kernels 7.0.14 and 6.12.76)
bench/perf/mmap churn ran 611 times slower at 50,000 maps and its maximum
RSS grew about 4 KB a map. /proc/self/maps showed a new 64 KiB pool page
per map, each 18 MiB below the last. A 1 MiB file did not show it.

## Cause

For a file mapping of 2 MiB or more, Linux 6 asks for the length plus
2 MiB (thp_get_unmapped_area) so it can align the result for huge pages,
and keeps the hint only when that padded length fits there. The pool page
sat just below its file, so the hole a released 16 MiB file left above
the page was 16 MiB, short of 18 MiB: the next map's hint was ignored,
the file went below every page, and a new page was mapped each time.

## Fix

Leave the pad: the new page is hinted 2 MiB further below the file
(mapslot.THP_PAD), and the pool is capped at 64 pages so an unforeseen
placement falls back instead of growing. A hint for a large file mapping
must leave room for length + 2 MiB. Check placement on a Linux host, not
in Docker Desktop on the Mac, and with a file of 2 MiB or more.
