# XO_THP=dense: huge page advice on runs split a long process into tens of thousands of mappings

Status: Observed 2026-12-02 (task #1119).

## Symptom

hourly-short's cross-target goldens (`xo dev goldens --build-only -j 4`
with `--flags="--backend=amd64 --target=..."`, host 2) failed now and
then with `fault: out of memory` (exit 70) on a random golden, though the
host had tens of GB free. The golden built fine alone.

## Cause

`xo dev goldens` builds its programs in long-lived `xo dev build-each`
workers. Under the Linux default XO_THP=dense the heap advised
MADV_NOHUGEPAGE on each run of 4 KiB units it gave back (advise_run, the
scavenger) and MADV_HUGEPAGE on each pooled run it took again
(pool_take). madvise with a THP flag on part of a mapping splits the
mapping (VMA) there, and runs alternate, so a worker's mappings grew with
every build and scavenge: 50,370 mappings in the darwin/amd64 worker
(21,128 of them 4 KiB) against about 750 for one build. Linux refuses
mmap past `vm.max_map_count` (262144 on host 2) with ENOMEM, which
heapos.oom reports as out of memory. A slow or loaded host runs more
scavenge passes per build, so it crossed the limit first.

## Fix

THP advice changes whole huge pages only (heapos.xo half_down,
half_up and huge_in): a given-back run makes its 2 MiB aligned huge page(s)
MADV_NOHUGEPAGE, and a taken run re-advises only the whole huge pages it
covers. A chunk then splits into at most one mapping per half. Guard:
heapos_test.xo "runs given back and taken again split no chunk into many
mappings" (counts /proc/self/maps lines over the chunk).

To check a process: `wc -l /proc/PID/maps` and `sysctl vm.max_map_count`;
an mmap failure with RAM free and no rlimit is the mapping limit.
