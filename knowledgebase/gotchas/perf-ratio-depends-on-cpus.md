# A perf row's Xo / Go depends on how many CPUs the lease gives

Status: Observed (task #2251, 2026-12-14)

## Symptom

Two identical 30-round brotli perf rows on the linux/amd64 host differed by
4 to 5% (chunkall Xo / Go 1.100 vs 1.062, then 1.089 vs 1.049), and a case
eight times longer still differed (1.040 vs 1.091). The Xo binary was
byte-identical across builds, and where the binaries sat (ext4 or tmpfs) made
no difference.

## Cause

The rows ran as half timings (taskset to 14 of the host's 28 CPUs, often
beside another timing on the other half). Measured in one whole-host lease,
three rounds each (notes/xo-lang-2/2251-amd64-noise.md):

| CPUs | Xo ms | Go ms | chunkall Xo / Go |
|---|---|---|---|
| all 28 | 68.3 to 68.6 | 72.9 to 73.2 | 0.933 to 0.935 |
| 14, other half idle | 67.5 to 68.6 | 66.5 to 67.2 | 1.007 to 1.033 |
| 14, a timing on the other half | 70.3 to 71.3 | 66.4 to 69.2 | 1.032 to 1.068 |

Go's program ran about 9% faster on 14 CPUs than on 28 (both runtimes size
themselves from the affinity mask), so the ratio shifts with the lease's
shape, not only with noise; a neighbor on the shared L3 slowed Xo by about 4%
and widened the spread. enc11 did not move. A B/A of one program cancels both
effects; Xo / Go of two programs does not.

## Fix

stdproven-offload.sh asks for the whole host (OFF_TIMING_WHOLE=1) for perf and
serverperf (stdproven_offload_test.sh). Rows taken as half timings on the amd64
host (2026-11-19 to 2026-12-14) are not comparable with whole-host rows: retake
any that failed the 1.05 bar before treating it as a real gap.
