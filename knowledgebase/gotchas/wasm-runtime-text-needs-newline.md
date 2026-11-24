# Appended wasm runtime text needs a leading newline

Status: Observed 2026-11-23 (task #724, ADR 0759 step 3).

Symptom: a wasip1 build with `use c` failed with C's undefined
`xo_wasm_alloc`, though gen.xo appended its `(func $xo_wasm_alloc ...)`
and listed it in strip_runtime's roots.

Cause: strip_runtime (compiler/wasm/gen.xo) splits the runtime text into
functions at lines that start with `(func $`. The runtime text did not
end with a newline, so the appended text's first `(func` sat on the last
line of the previous function and was dropped with it.

Fix: append runtime text as `rt + "\n" + TEXT`, and add any function
only C calls to `roots`, since no Xo code reaches it.
