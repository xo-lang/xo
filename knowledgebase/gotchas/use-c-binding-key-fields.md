# A `use c` binding key with a new `|` field loses its links

Observed 2026-12-01 (task #736, decision 0748 part 4).

## Symptom

A program with a new `use c` option checked and compiled, then failed
to link: `Undefined symbols ... _fails_open ... referenced from
xo_c_fails_<hash>_fails_raw_fails_open`. The `link "fails.c"` source
was never compiled.

## Cause

The binding's key (`c:HEADER|LINKS|EFFECTS`, or
`c:HEADER_PATH|FILES|LIBS|EFFECTS` for a local header) is also the
module's path, and compiler/xo/cffi.xo splits it at `|` to find the
files and libraries to link, by field count (3 or 4). Appending
`|fails=...` made 4 or 5 fields, so a local header's link files were
read from the wrong field or not at all.

## Fix

A new part of the key extends the last field instead of adding one
(`EFFECTS#fails=...`, bind.fails_key), and the parser refuses `|` in a
`fails` name. Anything new that must change the key does the same; the
binder's key (cbind.xo locate), the checker's (cimport.xo) and
bind.std_key all get it.
