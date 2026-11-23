# 0759: Linking C into a WebAssembly module

Status: Accepted (owner 2026-11-23, xw decision #338: the libc subset
first, steps 1 to 3 with std/sqlite on wasip1 as the proof; step 4,
full wasi-libc, is task #794). Task #724; design written 2026-11-23,
Xo Lang 1; not yet built.

## Context

`use c` (decision 0116) works on the native backends: internal/cbind
writes a C adapter per header, and the native build compiles the
adapters and the `link` sources with clang and links them. compiler/wasm
writes one finished module instead: gen.xo emits WebAssembly text and
asm.xo `assemble` encodes it, so nothing can add a C function to it, and
a program with `use c` cannot target wasip1, wasip2 or the browser. The
first user is std/sqlite (decision 0534, the amalgamation through
`use c`), which xw's storage now depends on (decision 0734).

What clang gives (checked 2026-11-23 with the Mac's /usr/bin/clang,
`--target=wasm32-wasip1 -O2 -c`): a relocatable module with the
standard sections (type, import, function, elem, datacount, code, data)
and the custom sections `linking` (a symbol table, data segment names
and alignments, init functions) and `reloc.CODE` and `reloc.DATA`.
Every relocated operand in code is a 5 byte padded LEB, so a linker
rewrites it in place without moving bytes. The relocations seen in a
small file with a call, a static, a constant, a function pointer and an
undefined function: `R_WASM_FUNCTION_INDEX_LEB`, `R_WASM_MEMORY_ADDR_LEB`,
`R_WASM_TYPE_INDEX_LEB`, `R_WASM_TABLE_NUMBER_LEB` (code) and
`R_WASM_TABLE_INDEX_I32` (data). The stack pointer is the undefined
global `__stack_pointer`; the function table is the undefined table
`__indirect_function_table`. The Mac has no `wasm-ld` and no
wasi-libc sysroot.

The Xo module's layout (gen.xo, rt.xo): Int is i64 and pointers are
i32; low runtime areas up to 2048, literals from 2048 (`data_end`), then
the heap from global `$hp`, grown by `memory.grow`, with the runtime's
own `$alloc` and `$free`. Functions are referred to by name in the text,
so their indices are fixed only when `encode` runs.

## Decision

1. **The linker is in asm.xo, between parse and encode.** `assemble`
   gains a list of C objects. After `parse_module`, each object is read
   (a reader for the sections above, in a new compiler/wasm/obj.xo) and
   merged into the `Asm`: its signatures into `sigs` (deduplicated),
   its defined functions into `funcs` as functions with a pre-encoded
   body, its new imports (WASI calls Xo does not already import) into
   the import list, its data segments into `datas`, and its address
   taken functions into `elems`. `encode` then assigns every index
   once and writes each C body with its relocations patched against the
   final indices. Xo's bodies are encoded from their names after the
   merge, so a new import shifting the function indices costs nothing.
   No second module, no `wasm-ld`, no merging of two finished binaries.
2. **Symbols both ways.** A C undefined function is resolved, in order,
   against another C object's definition, an Xo export of the runtime
   (decision 0204's direction: `xo_x_cffi_str`, the allocator), then a
   WASI import of the same name; anything else is an error naming the
   symbol and the object. Xo calls C through the adapter names
   (`xo_c_<name>_<hash>_<fn>`), as on the native backends. Local (`l`)
   symbols never resolve across objects. Duplicate strong definitions
   are an error; weak ones yield.
3. **Archives.** A `.a` of wasm objects (`!<arch>` with members) is read
   the way a Unix linker reads one: a member is pulled in only when it
   defines a symbol something already needs, repeated until nothing new
   is pulled.
4. **One function table.** Xo's table (index 0) is the table; C's
   `__indirect_function_table` resolves to it. `R_WASM_TABLE_INDEX_*`
   becomes the function's slot in Xo's `elems` (added once per
   function), and `call_indirect` type immediates are rewritten with the
   merged signature index.
5. **Memory.** One linear memory, laid out low to high: Xo's runtime
   areas and literals (to `data_end`), C's data segments (each at its
   alignment), C's stack (64 KiB by default, a link setting; the global
   `__stack_pointer` starts at its top and is defined by the linker),
   then the shared heap: `$hp` and the page count move up past C's
   region. `__heap_base` and `__data_end` are defined for C code that
   reads them.
6. **One heap.** C's `malloc`, `calloc`, `realloc` and `free` are a
   small C file in the runtime (std/native/llrt/wasm_malloc.c or the
   like) that call the Xo runtime's `$alloc` and `$free` through
   exported names, with a size word before each block for `realloc`. No
   second allocator and no memory region that only C owns.
7. **The libc subset.** No wasi-libc sysroot is required to start: the
   string and memory functions clang lowers to (`memcpy`, `memset`,
   `memmove`, `memcmp`, `strlen`, `strcmp`, `strncmp`) and the few
   others a library needs come from a small C file compiled with the
   adapters. std/sqlite on wasm builds with `SQLITE_OS_OTHER` and a VFS
   written for Xo's file runtime (journal_mode=DELETE, no locking: one
   process). A prebuilt wasi-libc (an archive read by item 3) is the
   step after, for libraries that need more of libc; it is an install,
   which the owner decides.
8. **The `use c` ABI on wasm32.** The adapters stay as they are: their
   parameters are `int64_t` and `double` words, which are Xo's i64 and
   f64, and pointers pass through `intptr_t` (i32 on wasm32). The SSA
   lowering of a C call is the same `rt.<adapter name>` call; the wasm
   backend emits it as a call to the merged function. The binding
   types follow wasm32's C: `long` is 32 bits there, so cbind reads the
   header with the wasm target to get the right mapping, and a binding
   whose types differ between the native target and wasm32 is checked
   per target. The adapters' `__thread` slots are plain globals on a
   single threaded wasip1 module.
9. **Targets, in order.** wasip1 first (a command, the tests run under
   wasmtime), then wasip2 (the component wraps the same core module),
   then the browser (wasm32-unknown-unknown objects, no WASI imports).

## Consequences

- `use c` and std/sqlite reach wasip1; xw's storage and any program on
  sqlite can be built for wasm.
- asm.xo grows an object reader and a relocation patcher (about the
  size of the Mach-O linker in compiler/macho, decision 0182, but with
  far fewer relocation kinds).
- A wasm build with `use c` needs clang with the wasm32 target (the
  Mac's does), as native builds need clang.
- Module size grows by what C brings; the sqlite wasip1 module's size is
  recorded when it first builds.

## Steps

1. A test helper links a hand compiled `add.o` (and the c2.c above: a
   call, a static, a function pointer, an Xo callback) into a two
   function Xo module and runs it under wasmtime.
2. `use c` with C sources on wasip1: cbind adapters and `link` sources
   compiled with `--target=wasm32-wasip1`, merged, the internal/cbind
   tiny.h test on wasm.
3. The libc subset and the malloc shim; std/sqlite on wasip1 with its
   VFS, its test suite under wasmtime, and the module size.
4. Archives and a prebuilt wasi-libc (owner decides the install).
5. wasip2 and the browser.

## Alternatives

- `wasm-ld`: the standard linker, but it is not on the Mac (Apple's
  clang ships without it), and it would link two finished pieces where
  Xo has the text and the names in hand; installing LLVM's lld is an
  install the owner decides, and every user would need it.
- Two modules linked at instantiation (Xo's module importing C's
  functions): works in a browser, but WASI runners such as wasmtime run
  one module, both sides would need their own memory or a shared one
  exported and imported, and every call crosses an import.
- Merging two finished binaries: needs the relocations that encoding
  throws away; the relocatable object is the format that keeps them.
- Compiling C to WebAssembly text and pasting it into gen.xo's output:
  clang's text output is not a stable input, and the names would clash.
