# 0759: Linking C into a WebAssembly module

Status: Accepted (owner 2026-11-23, xw decision #338: the libc subset
first, steps 1 to 3 with std/sqlite on wasip1 as the proof; step 4,
full wasi-libc, is task #794). Task #724; design written 2026-11-23,
Xo Lang 1; steps 1 to 3 built (std/sqlite on wasip1 2026-11-23).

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
   process). wasi-libc (an archive read by item 3) is the step after,
   for libraries that need more of libc. Owner, 2026-11-23 (xw ask
   #340, decision #343): xo builds wasi-libc itself from a pinned
   source tag with clang, and the archive is cached like other build
   inputs, so the build is reproducible and the user installs nothing
   (no prebuilt sysroot, no system package).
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

1. Done 2026-11-23: compiler/wasm/obj.xo reads the objects and
   `assemble_with` links them (the wasm tool's `--asm=IN.wat --obj=C.o`);
   obj_test.xo links two clang objects (a call, a static, a constant, a
   function pointer through the table, a frame on `__stack_pointer`, a
   callback into Xo) and checks the merged indices, and the linked
   module exits with the expected 76 under wasmtime.
2. Done 2026-11-23 (Int and Float parameters and results): `xo build
   --target=wasip1/wasm` of a program with `use c` compiles its cbind
   adapters, its `link` sources and a runtime file (compiler/xo/wasmc.xo:
   `xo_tlocal`, `abort`, the string functions; headers stdlib.h and
   string.h) with clang's wasm32 target and links them; an `rt.c_*` call
   whose adapter C defines calls it (compiler/wasm/call.xo
   c_adapter_call, which fails on a signature that differs from the
   adapter's). A C function named as an Xo function (the runtime's
   `$strlen`) takes its object's name; C's calls still reach it. DWARF's
   relocations are dropped with the debug sections. The golden
   use_c_add prints its "42 42" and "task 2" under wasmtime. Not yet:
   wasip2, reactors (`--lib`), Str, Bytes and pointer parameters (step
   3, they need malloc), libraries (step 4).
3. The libc subset and the malloc shim; std/sqlite on wasip1 with its
   VFS, its test suite under wasmtime, and the module size. Built
   2026-11-23 (all but sqlite): wasmc.xo's runtime file adds malloc,
   calloc, realloc and free over `$alloc` and `$free` (a size word before
   each block), the str and mem functions, strtol's family, abs, qsort,
   and headers stdlib.h, string.h, ctype.h and stdio.h; printf's family
   is FreeBSD's freestanding one (fbsdstdio.xo, decision 0573, its `l`
   and `z` lengths now read by `sizeof`), writing through the runtime's
   unbuffered `$write`. gen.xo exports `xo_wasm_alloc`, `xo_wasm_free`,
   `xo_wasm_write` and `xo_x_cffi_str` (C_EXPORTS_TEXT) when a module
   has C. call.xo passes a Str or Bytes as (pointer, i64 length) and
   takes one back from the adapter's pointer plus `$cffi_n`. The thread
   slots compile as plain globals (`-D_Thread_local=`). All 7 `use_c_*`
   goldens run under wasmtime (internal/selfhost TestWasmUseCGoldens;
   use_c_libc and use_c_stdio have a want_wasm.txt for 32 bit `long`).
   std/sqlite on wasip1 (2026-11-23): the amalgamation builds with
   `SQLITE_OS_OTHER`, `SQLITE_MUTEX_NOOP`, `SQLITE_OMIT_WAL`,
   `SQLITE_TEMP_STORE=3` and no worker threads, and a VFS in wasmc.xo
   (WASM_SQLITE_VFS) over WASI's files; the C math it calls comes from
   cabi_winmath and cabi_wincrt's fmod (build.xo declare_wasm_c_math,
   `Func.wasm_c`). The goldens native_sqlite, native_sqlite_math and
   native_sqlite_file run under wasmtime (internal/selfhost
   TestWasmSqliteGoldens; native_sqlite_file's want_wasm.txt has
   journal_mode wal answer delete). Modules: 2,498,607 bytes
   (native_sqlite), 2,220,907 (math), 2,477,512 (file). The link now
   names every C function before resolving any call
   (gotchas/wasm-c-link-name-order.md).
4. Archives, and wasi-libc built by xo from a pinned source tag with
   clang and cached (owner, 2026-11-23, decision #343). Part 1 done
   2026-11-23 (d9b5d40f1e): compiler/wasm/archive.xo reads ar archives
   (GNU and BSD long names, the symbol index skipped) for the link.
   Part 2 done 2026-11-23: the source is vendored in
   std/native/wasilibc (owner, decision #358: offline, reviewable,
   licenses recorded, as std/native/sqlite is), tag wasi-sdk-34 (commit
   2e6fb9d8ee0c), written by scripts/wasilibc from the tag's
   CMakeLists.txt rules (wasm32-wasip1, one thread, dlmalloc, Release):
   871 objects in 7 archives (libc 862, setjmp, the four wasi-emulated
   ones), their flags in MANIFEST, 205 sysroot headers in include/
   (bits/alltypes.h and wasi/version.h generated as CMake does). The
   tag's build needs cmake and ninja, which no host has; the tool
   needs only Go and sed. All 871 compile with Apple clang 21's
   wasm32-wasip1 target from the vendored tree alone. Part 3 done
   2026-11-23: when a module's C leaves a name undefined
   (`wasm.undefined_c`, Xo's C exports and `wasm_c` functions counted
   as defined), xo compiles libc's MANIFEST objects (dlmalloc left out:
   the heap is Xo's) with the wasm clang into
   `<user cache>/xo/wasilibc/KEY` (KEY from `clang --version`, VERSION,
   MANIFEST and the skip list; about 2.6 s on the Mac with every core,
   built in a temporary directory and renamed into place) and the link
   takes the members the C needs, transitively, in archive order
   (`wasm.select_members`). The program's C sees wasi-libc's headers
   after two shims: stdio.h (printf's family stays fbsdstdio.xo's,
   unbuffered) and assert.h. The runtime file's struct tm has
   wasi-libc's layout. The linker defines `__global_base` (1024, as
   wasm-ld does) and gives every global name of an aliased function
   (musl's `weak_alias`) the same function
   (gotchas/wasm-c-alias-names.md). internal/selfhost TestWasmWasiLibc
   runs strftime, gmtime_r, strtod with errno, bsearch, strtok_r and
   strcasecmp under wasmtime (a 96,322 byte module). Not yet: a symbol
   index cached with the objects (every link reads all 862), and
   compiler-rt's builtins (none needed so far).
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
