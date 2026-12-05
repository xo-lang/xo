# Huge page supply varies by host and by hour

Status: Observed 2026-12-05 (task #1536).

Symptom: a change that maps large blocks on a 2 MiB boundary cut region's
page faults on host 1 (768 to 257) but raised them on host 2 (770 to
16,611), and region looked slower there.

Cause: host 2 had no huge pages to give at the time of the second run
(THP enabled=always, defrag=madvise: no compaction for a fault in an
unadvised mapping). An interleaved rerun gave both builds the full 4 KiB
fault count (16,612 for region, 6,080 for float16) on host 2, while host 1
gave the aligned build 259 and the base 770. A C check of the same
mapping (plain mmap 547 faults, aligned 36) behaved alike on both hosts'
kernels (6.12 and 7.0 linuxkit).

Fix: compare page faults or memory-bound timings with the two builds
interleaved in one job (t1536/ilv.sh pattern), and record
`grep AnonHugePages /proc/meminfo` beside them; never compare runs of one
build made at different times on a host whose huge page supply may change.
Host 1 and host 2 are Docker VMs on Apple silicon (lscpu Vendor Apple, no
hardware counters), not Gravitons.
