# A lineless helper's file is the making state's, not the body's

Status: Observed (2026-12-02, task #299)

## Symptom

A front end cache change that recorded every lineless Map helper
(`xo.map.scan[T]`, `xo.hash[T]`, made from types alone) in the file of
the body whose entry held it passed its own test, but
TestModuleCheckAuto (gate step chkcache) failed for std_default_call and
template_basic: the warm build differed from the cache-off build, with
two extra `main.xo` names in the file table.

## Cause

`b.begin(fi, b.s.file)` gives a helper the file of the state that makes
it. While `main` is lowered, a std generic instance it calls is lowered
in that instance's file, so `xo.map.scan[Str]` made there has file
`std/metrics.xo` even though `main`'s entry records it as made. The
body's own file is the wrong guess.

## Fix

Keep the true file of a helper the body made. For a helper the body only
read, record the state's file at the first read (`fidx` sets
`Module.fe_hfile`), which is where a build without the cache would make
it; helpers that helper's body calls take the same file. Check such a
change with a repro of TestModuleCheckAuto (off, record,
warm builds into one cache, then `cmp`), not only a two-file test.
