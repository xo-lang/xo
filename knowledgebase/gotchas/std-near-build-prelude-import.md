# A build after an rt edit fails: "module `task` has no type `Group`" (near std variant)

Status: Observed (2026-12-10, Lang 1, task #1922)

## Symptom

Every `xo build` with the shared backend cache failed with

    std/prelude.xo:1421:31: error XO0601: module `task` has no type `Group`

while `XO_FE_CACHE=off`, a fresh `XO_BACKEND_CACHE_DIR`, or an xo with
another driver key built the same program. `--phase-times` showed
`cache std KEY reused, 319 module(s) from source`. Removing the two
reused variants (`std/KEY.*` in the backend cache) cured it. A clone of
the bad cache failed for one xo and passed for a byte-identical tracing
build, which looked like a flake or a per-binary cache entry: it was the
driver key (std_id), which picks the variants a build may reuse.

## Cause

A build after a std edit takes a stored variant "near" this std
(std_near_env, task #299): the modules whose tree lines differ and their
importers are checked from source, the rest comes from the variant's
record. The stored variant differed from the std in std/native/rt.xo
(and three llrt files), whose importers include std/task. The prelude
(`use std/task`) is never in the source set: std_source_set leaves it
out, as it is declared from the record's block. So the record's prelude
referred to `task.Group` while std/task came from source, not yet
declared: XO0601 on every build, until the variant was pruned. The
same shape as std-module-test-new-module-importers.md (a record module
declared before the source module it uses).

## Fix

std_near_env takes no near variant when the source set holds a module
the prelude imports (std_prelude_import_in, read from prelude.xo's `use
std/` lines): the whole program is built while the background job builds
this std's variant. Test: TestSepcompStdNearPreludeImport (an rt edit
after `xo dev stdcache`; fails at the base with the XO0601 above).

## Avoid

A new way of building std modules from source next to a stored record
must check the prelude's imports too: the prelude is declared first and
from the record.
