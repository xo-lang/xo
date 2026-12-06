# Added WAT runtime text: start it with a newline, pass objects

Status: Observed 2026-12-06 (task #1627, function coverage on wasm)

## Symptom

A WAT function appended to the wasm runtime text (`rt = rt + g.cover_text()`
in compiler/wasm/gen.xo module_text) was missing from the module: wat2wasm
refused it with "call of unknown function $cover_dump", although its data
segments were placed. Once kept, it ran and wrote nothing: no file, exit 0.

## Cause

1. Xo's `"""` string drops its leading newline, so `(func $cover_dump` was
   joined onto the last line of the text before it. `strip_runtime` splits
   the runtime into functions by their `(func $NAME` lines, so the new
   function became part of the previous one and was dropped with it when
   nothing called that one.
2. The runtime's helpers (`$fs_write`, `$wpath`, `$env_real_at`) take
   string and buffer objects and read the bytes at `addr + 8`, past the
   header. Raw bytes (a placed C string, a static buffer) passed as is made
   the path read wrong, and `$fs_write` failed quietly.

## Fix

Join with `"\n" + ...`, root the new function in `strip_runtime`'s roots
(`called_names("call $NAME", roots)`), place constant strings with
`g.str_obj`, and pass raw memory as `addr - 8`. `XO_KEEP_WAT=1 xo build
--target=wasip1/wasm32` keeps a refused module's WAT as OUT.wat for reading.
