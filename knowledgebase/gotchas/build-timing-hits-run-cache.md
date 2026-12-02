# A timed build with a cold backend cache is a run cache hit

Status: Observed (2026-12-02, task #643).

**Symptom**: a script timing `xo build` as "the second of two builds,
XO_BACKEND_CACHE_DIR emptied before each" reported 0.07 to 0.13 s for
every bench/perf program on every backend, native arm64, LLVM arm64 and
LLVM riscv64 alike (ADR 0727's baseline on the same host: json 2.29 s
native, 14.54 s LLVM).

**Cause**: the whole-build run cache (decision 0360, on by default for
`xo build` and `xo run`) lives in the user cache (`<cache home>/xo/build`),
not in the backend cache directory. The first build stored the finished
binary there and the timed build copied it out. On the Mac with
bench/perf/json and `--backend=llvm`: 0.12 s with the backend cache
emptied, 9.48 s with every cache cold, 8.64 s when an added
XO_PHASE_TIMES changed the run key.

**Fix**: time builds with `XO_WHOLE_BUILD=off` on every build of the
measurement (both the warming build and the timed one), as
gotchas/dump-fn-run-cache.md does for dumps. A build time far under a
second for a whole program is a cache copy; check the run before reading
its numbers.
