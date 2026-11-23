# 0759: Linking C into a WebAssembly module

Status: Proposed (task #724, owner 2026-11-22; a stub, design in
progress).

## Context

compiler/wasm writes one finished module (asm.xo assembles the
generated text), so `use c` cannot reach the wasm targets.

## Decision

To be written: a wasm linker in Xo for clang wasm32-wasip1 relocatable
objects and archives, the memory split, the `use c` ABI on wasm32, and
a prebuilt wasi-libc.
