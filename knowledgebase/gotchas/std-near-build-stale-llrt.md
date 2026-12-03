# A build after an llrt edit links the old llrt code (near std variant)

Status: Observed (2026-12-03, Lang 2, task #1202, found in #1198)

## Symptom

After an edit of a file in std/native/llrt (here http1.xo's idle PING
data), an arm64 build with the shared caches still ran the old code
(`strings` showed no new constant; the golden printed the old result),
while the LLVM build and an arm64 build with a private
`XO_BACKEND_CACHE_DIR` or `XO_CACHE_HOME` ran the new code.
`--phase-times` showed `std variant: miss` for the new key, then
`cache std KEY reused, 1 module(s) from source` under another key.

## Cause

A build after a std edit takes a stored variant "near" this std (task
#299, std_variant_near): the edited modules and their importers are
built from source, the rest comes from the store. `tree_top` named
every std/native/llrt file as one unit, `native/llrt`, but each llrt file
is a runtime module of its own (`native/llrt/http1`, decision 0596), the
name std_source_set uses. So the edit's source set was {native/llrt},
which imports nothing and nothing imports, and `tree_without` dropped
every llrt line from both trees: the stored variant matched, and its
compiled llrt (and the importers that inline or call it) linked.

## Fix

`tree_top` names an llrt file by its own module (`native/llrt/NAME`),
so the source set holds the edited module and its importers, and the
other llrt files' lines are still compared. Test:
compiler/xo/stdcache_test.xo (task #1202). Until an xo with the fix is
in use, a build after an llrt edit sets a private
`XO_BACKEND_CACHE_DIR` to see the edit.
