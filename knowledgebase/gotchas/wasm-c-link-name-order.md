# The wasm C linker must name every C function before it resolves any call

Status: Observed (2026-11-23, Xo Lang 1, task #724, decision 0759 step 3)

Symptom: std/sqlite built for wasip1/wasm ran but corrupted its heap.
CREATE TABLE failed with "too many schema objects", or the program
trapped in the connection pool's `rc_inc` or in sqlite's `SchemaClear`.
A small `use c` program with malloc and free worked. So did an
allocator model of `$alloc` and `$free` run on the same sizes.

Cause: compiler/wasm/obj.xo `link_objs` renamed a C global
function to `$c{oi}.name` when an Xo function had the same name
(sqlite's `free` against the runtime's `$free`). It did that while it
walked the objects in order. An object that called `free` and linked
before the object that defined it was resolved first. At that point
`cnames` had no entry for `free`, so `resolve_c_func` fell through to
Xo's `$free`. That got the malloc shim's pointer, 8 bytes past the
block that `$free` expects, and freed the wrong block.

Fix: a pass after the definitions are collected and before any
relocation gives each global C function its final name in `cnames`.
The loop then reads that name. The test is compiler/wasm/obj_test.xo,
"a C call reaches the renamed C function when its object links before
the definer's" (C4_OBJ calls `helper`, and C2's `helper` is shadowed by
an Xo `$helper`). In any linker, give every symbol its final name
before you resolve the first reference; a one-pass rename depends on
link order.

The same push had a second trap of the cached-build kind
([func-field-lost-on-cached-build.md](func-field-lost-on-cached-build.md)).
`Func.wasm_c` was not in the rc cache's codec. A warm second build
failed with "undefined C function log". internal/selfhost
TestWasmSqliteGoldens/native_sqlite_math_warm builds twice into one
`XO_BACKEND_CACHE_DIR`.
