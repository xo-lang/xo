# A Map written inside Mutex.with keeps the values it replaced

Status: Observed 2026-12-19 (task #2500; xo mcp's in-process tools), fixed
the same day.

## Symptom

`xo mcp` grew by about 1.6 GB each time a file changed on disk and a
lookup tool (refs, hover, symbols, vet) ran again: 1,667 MB after the
first refs on a generated module of 3,000
functions, 9,725 MB after the seventh edit, about
11 GB from the eighth on (heavy.sh c1-2500-smallbefore); on compiler/,
3,070 to 11,296 MB over five edits (c1-2495-mcpgrow). `xo lsp`, the same
engine with the same edits, stayed flat. A heap profile mid-run put every
live byte under the checks (run_job), the Session's views map held only
its two views, and everything was freed at exit. Clearing the map, or
copying it into a new one before the store, kept the server flat;
clearing any one field of it did not.

## Cause

The tools changed the resident McpLsp inside `lsp.with(fn(var m) ...)`.
A `with` closure that can return `Err` or wait keeps the value it was
given, to hand back (core 5.4, compiler/ssa pack_orig;
gotchas/mutex-with-keeps-value-copies-bytes.md), so each Map in the value
is shared while the body runs. The views map's first store then copied
it and the second turned it into decision 0291's log table, for good. A
log table is append-only: an overwritten entry stays in the table until
the view is flattened, and each entry here was a whole check (about
1.6 GB). The xo lsp loop owns its Session, so its map stays in the lists
form and overwrites in place.

## Fix

compiler/cli/servers mcp_lsp.xo take_lsp and put_lsp: the McpLsp moves
out of its mutex for the tool's work (an empty one stays; xo mcp serves
one call at a time) and goes back after, so the tool is its only holder.
On compiler/: 3,070 MB after the first refs and 3,957 MB at each of five
edits (c1-2500-fix1). Test: cmd/xo TestMCPLookupsFlatAcrossEdits.

## Lesson

A long-lived value with a Map of large values should not be written
inside `with` when the closure can fail or wait: besides the copy, the
map's log form holds every replaced value until it flattens. Take the
value out (or do the fallible work outside) and write it as its only
holder. To spot it: memory that grows per update while the map's count
stays flat, and goes flat when the map is rebuilt.
