# A wasm C object called `__multi3`, which nothing defined

Status: Observed 2026-12-03 (task #1252, xo-lang-2's 0.59 full tier run #1247).

## Symptom

On linux hosts every wasm sqlite golden failed to link: "the wasm backend:
the assembler: sqlite3-HASH.o: undefined C function __multi3". The Mac
passed, so the goldens had never been green on Linux.

## Cause

clang lowers a 128-bit multiply on wasm32, including the one inside
`__builtin_mul_overflow` on 64-bit values, to a call to compiler-rt's
`__multi3`. Xo links no compiler-rt for wasm: its C runtime
(WASM_C_RUNTIME, compiler/xo/wasmc.xo) is all a wasm module gets. Whether
clang emits the call depends on the clang version and its config, so one
host's clang (the Mac's) inlined it and another's (host 2, clang 23.1.3)
called it.

## Fix

WASM_C_RUNTIME defines `__multi3` from 32-bit partial products.
internal/selfhost TestWasmMulti3 (testdata/wasm_multi3) multiplies
`__int128` values and calls `__builtin_mul_overflow` from C. A new
compiler-rt builtin met in a wasm link goes into WASM_C_RUNTIME the same way.
