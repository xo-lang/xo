# A wasm build bound `use c` headers as the host saw them

Status: Observed 2026-12-03 (task #1251, xo-lang-2's 0.59 full tier run #1247).

## Symptom

On linux hosts the wasm `use c` goldens failed: `use_c_outparams` would not
compile its adapter (`long *` passed to an `int64_t *` parameter), and
`use_c_fails` printed `err 2` where wasi-libc gives 44. The Mac passed.

## Cause

`cbind_cross_flags` (compiler/xo/clang.xo) returned no flags for a wasip
target, so the header's AST dump ran with the host's triple and headers.
glibc's `int64_t` is `long`, which is 32 bits on wasm32; the binding then
disagreed with the wasm32 C compile (wasmc.xo), which reads wasi-libc's
headers. errno values also differ (wasi-libc ENOENT is 44).

A first fix (`--target=wasm32-wasip1` alone) failed every golden on host 2:
its clang.cfg adds `-mcpu=native`, which wasm32 refuses ("unknown target CPU
'native'"), the trap gotchas/clang-cfg-cpu-hid-wasm-failures.md describes
for the compile.

## Fix

`cbind_target_flags` binds a wasip build's headers with the flags the wasm C
compile uses: `--target=wasm32-wasip1 -mcpu=generic`, wasi-libc's include
directory, `-D_Thread_local=`. A golden whose output names errno values
gets a `want_wasm.txt`. Unit test: cffi_test.xo "a wasm build reads use c
headers as wasm32 sees them".
