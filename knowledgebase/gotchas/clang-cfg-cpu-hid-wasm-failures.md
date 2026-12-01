# A host clang.cfg CPU broke wasm `use c` and hid two real failures

Status: Observed 2026-11-30 (task #1056).

## Symptom

The tier's selfhost step on host 2 failed every TestWasmUseCGoldens case
with `xo: error: unknown target CPU 'native'` (valid: mvp, bleeding-edge,
generic, lime1). On the Mac the same test failed only use_c_mutbytes_fault
and use_c_read_ranges, which had been failing since 2026-11-26 unseen.

## Cause

Host 2's `/opt/llvm/bin/clang.cfg` (since 2026-11-01) holds
`-fuse-ld=lld` and `-mcpu=native`. Clang puts a config file's options
before the command line, and `native` is not a wasm32 CPU. compiler/xo
already overrode it for riscv64 (`-mcpu=generic-rv64`, clang.xo) but not
for the wasm32 C compile (wasmc.xo, wasilibc.xo). With every wasm `use c`
golden failing the same way on the host, the two goldens that fail for
their own reasons (#1063) looked like the same failure.

## Fix

wasmc.xo and wasilibc.xo pass `-mcpu=generic` after the config's CPU
(the last `-mcpu` wins). TestWasmUseCClangConfigCPU stands in for the
config file with an XO_CLANG wrapper that puts `-mcpu=native` first.
When a host-wide failure covers a test, rerun it on another host before
reading its other cases as the same failure.
