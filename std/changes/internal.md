# std/internal changes

## 2026-12-04: feature: heap_region(37) gives the central lists' whole free units to the pool

- Kind: feature
- Commit: this push
- Found by: task #1208 (host 3: an `xo dev build-each` worker building the same 40 LLVM goldens twice mapped +52 to +71 main chunks in the second pass)
- Go reference: none (runtime/debug.FreeOSMemory returns free spans to the system)
- Test: internal/llvm TestRuntimeHeapSweepNow (and std/native/llrt heapos_test.xo); internal/devgoldens TestBuildEachHeapFlat fails before (+71 over its budget of 45) and passes after
- Shipped in: not yet released

`internal.heap_region(37)` sweeps the calling thread's free lists and the
central lists now and pools their whole free 4 KiB units for any class
to take (Linux; 0 elsewhere), and answers the units. xo's build-each
worker calls it after each build.
