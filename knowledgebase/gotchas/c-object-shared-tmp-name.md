# Two builds at once shared a C object's temporary file

Observed 2026-12-22 (`internal/selfhost` TestWasmSqliteGoldens, a different
subtest each run, on main at 7acef24211 too).

## Symptom

`xo build` of a program that uses C failed now and then with
`cffi/xo_wasm_sqlite-HASH.o.tmp: no such file or directory` when another
build of the same C source ran at the same time.

## Cause

`c_objects` (`compiler/xo/cffi.xo`) compiled into `OBJ.tmp` and renamed it
to `OBJ`. Both builds used the one name, so the first rename took the file
away from the second. A rename while the other compiler was still writing
could also have cached half an object (not seen).

## Fix

A random part in the name, as every other cache of `compiler/xo` has
(`cache_put`). Test: `cffi_test.xo`, "two compiles of one C source write
different temporary files". A temporary file beside a shared cache entry
always needs a name of its own.
