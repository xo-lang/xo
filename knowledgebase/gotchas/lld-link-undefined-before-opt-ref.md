# lld-link reports an undefined import before /OPT:REF drops its caller

Status: Observed and fixed 2026-12-02 (task #736)

## Symptom

A windows/amd64 program with `use c "w.h"` (an umbrella of
`<windows.h>`) failed its link on the Windows host:

    lld-link: error: undefined symbol: __declspec(dllimport) AbortDoc
    lld-link: error: undefined symbol: __declspec(dllimport) AcceptEx
    ...

though the program called neither. The same program linked on
windows/arm64 (Xo's PE linker) and on darwin (ld64 dead strips first).

## Cause

The `use c` adapter (cffi/xo_c_*.c) holds a C wrapper for every function
the header declares, so windows.h's adapter imports from gdi32, mswsock
and every other DLL. lld-link resolves every symbol of every object
before /OPT:REF removes unreferenced sections, so an import the linked
libraries lack is an error even in a section /OPT:REF would drop.
`-ffunction-sections` does not help.

A first fix read the used adapter symbols from the program's `.s` files
only; the default assembler (Xo's COFF writer) hands the link `.obj`
files, so the used set was empty and every adapter was dropped
(`undefined symbol: xo_c_w_*_close_handle`). A second one scanned the
objects but wanted no identifier character before `xo_c_`: the program
calls an adapter through its Win64 thunk `xo_w64_xo_c_...`, so it still
found none.

## Fix

bind's adapter_file puts each function's adapter between
`// xo:cgc SYM` and `// xo:cgc end`; compiler/xo cffi.xo cgc_srcs (the
win_amd64_link path) compiles a copy of each adapter that keeps only the
blocks whose SYM the program's `.s`, `.obj` or `.o` files name
anywhere in a longer name (a COFF string table holds each long name). A function the program calls keeps
its real link error. Test: compiler/xo cffi_test.xo "windows/amd64
compiles only the adapters the program calls".
