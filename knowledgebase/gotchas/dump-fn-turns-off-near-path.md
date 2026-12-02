# XO_DUMP_FN turns off the std near path, so a near-path miscompile cannot be dumped with it

Status: Observed (2026-12-02, Xo Lang 2, task #1185).

## Symptom

After a std edit, a default build of a program warned "inlined arm64
module does not verify (cbor.read_item: ...)". The same build with
`XO_DUMP_FN=cbor.read_item XO_DUMP_DIR=DIR` printed no warning, and its
dump showed correct code.

## Cause

`XO_DUMP_FN` forces the backend cache mode to "off"
(compiler/xo/bcache.xo, backend_cache_mode). The near path (task #299:
std's stored variant plus the edited modules and their importers from
source) runs only with the backend cache on, so the dumped build was a
whole-program build and took different inlining choices
(cbor.read_text: inlined as "small" on the near path, "no (pads)" in the
whole-program build).

## Fix

Inspect a near-path function with a diagnostic xo that writes the
function from inside the build (for #1185, an uncommitted print in
bcache.xo's verify_after_dce), and run `xo dev stdcache` with that same
xo first: a different xo binary has a different cache ID, so a cache
copied from another xo is not used and the build does not take the near
path. `XO_INLINE_REPORT=NAME` and `XO_INLINE_DENY=NAME` work on the near
path and need no diagnostic build.
