# A Windows CONTEXT must be 16 byte aligned on x86_64

Status: Observed and fixed 2026-12-02 (task #1137).

## Symptom

On windows/amd64, every program run under `XO_PROF=heap` with more than
one allocating thread exited with 0xC0000005 (access violation); #571's
TestHeapProfileRegionBuild found it. The same code passed on
windows/arm64, darwin and linux, and a test whose allocations stayed on
one thread passed on windows/amd64 too.

## Cause

heapprof.xo keeps one unwind record per sampled thread in a pool with a
stride of `PROF_RECORD + 8` (the record, then an 8 byte random state).
PROF_RECORD is a multiple of 16, so every second record, and the CONTEXT
inside it at `W_CX`, sat 8 bytes off a 16 byte boundary. RtlCaptureContext
on x86_64 stores the XMM registers with aligned moves (`movaps`), which
fault on that address; the first thread to sample gets record 0, the
second record 1, so a single threaded run never showed it. ARM64's
RtlCaptureContext has no such rule.

## Fix

Pad the stride to a multiple of 16 (`T_SIZE = PROF_RECORD + 16`). Any
new pool or struct that holds a Windows CONTEXT (unwind.xo `W_CX`) keeps
its base 16 byte aligned: a mapping or `heap_large` start plus offsets
that are multiples of 16. Test with several threads (`XO_THREADS=4` and
spawned tasks), as cmd/xo TestHeapProfileRuns does.
