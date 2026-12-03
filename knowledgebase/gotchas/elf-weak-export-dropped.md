# std's C ABI exports linked twice on linux: the weak definition was dropped

Status: Observed (2026-12-02, task #1191).

## Symptom

On linux/arm64 (host 2, #1188's sweep of every std module on one cache)
`xo test --std-module=log` and native/sys_c, sys_darwin, sys_windows
failed to link:

    xo: link: xo_x_log_free is defined in prog-linux.100.o and in .../arm64/w-...
    xo: link: xo_x_any_free is defined in prog-linux.91.o and in .../arm64/w-...

The same tests passed on the Mac, and on host 2 with a cold private cache.

## Cause

std's test and build variants (ssa Module.weak_all) define every function
and C ABI export weak, so a program's from-source copy replaces them
(gotchas/std-module-weak-store-copy-wins.md). compiler/arm64 gen.xo
exports() writes the export's weak definition with weak_def, which on
ELF is `.weak NAME`. drop_own_weak (calls.xo) removes the module's weak
references to its own exports, and on ELF a weak reference is the same
`.weak NAME` line, so it removed the weak definition too and left the
`.globl`: the variant's export was strong. A program that builds the
export's module from source (cabi_log through std/log's importer) then
defined it a second time. Darwin's weak definition is `.weak_definition`,
which the drop never matches.

## Fix

own_exports is empty in a weak_all module on linux and freebsd, so
nothing is dropped there; its references to its exports stay weak, as the
definitions are. Test: compiler/arm64/ownexports_test.xo.

## How to avoid

A pass that removes directives by text must know which ones mean a
definition on each object format: ELF has one `.weak` for both a weak
reference and a weak definition.
