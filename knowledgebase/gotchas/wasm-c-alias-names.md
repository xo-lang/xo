# The wasm C linker must give every name of an aliased function one function

Status: Observed (2026-11-23, Xo Lang 1, task #794, decision 0759 step 4)

Symptom: a wasip1 `use c` program calling wasi-libc's strftime linked,
but wasmtime refused the module: "failed to compile:
wasm[0]::function[369]::__strftime_fmt_1 ... type mismatch: expected
i32 but nothing on stack". The disassembly (`llvm-objdump -d`) showed
`call 0`, a call of the first import, where strftime calls
`__nl_langinfo_l`.

Cause: musl defines a function under two global names with
`weak_alias` (langinfo.c: `__nl_langinfo_l`, strong, and
`nl_langinfo_l`, weak): two symbols with the same function index.
compiler/wasm/obj.xo `link_objs` mapped each global name to itself in
`cnames`, but named the function after whichever symbol came last, so
`$__nl_langinfo_l` named no function and the relocation took
`func_at`'s `?? 0` fallback.

Fix: `cnames` maps every global name of a function to its first
defining symbol's name, the name the function itself takes. obj_test.xo
"both names of a C function with an alias reach it from another object"
(objects from clang: a function with a weak alias, called by both names
from another object) fails before the fix; internal/selfhost
TestWasmWasiLibc runs strftime under wasmtime.

Avoid: a call relocation whose target names no function now fails the
link (`reloc_func`) instead of encoding index 0.
