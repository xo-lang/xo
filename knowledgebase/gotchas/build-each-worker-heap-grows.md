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
internal/devgoldens counts an LLVM worker at 4,000 MB (llvmJobMB; the
measured 3,988 MB a worker over all 1,037 programs), and
TestLLVMWorkersFitMeasuredPeak fails when the workers chosen for a
host's free memory pass it at that peak. Why freed pages stay mapped
(fragmentation across the build's arenas, or blocks a trim cannot give
back) is still open.
