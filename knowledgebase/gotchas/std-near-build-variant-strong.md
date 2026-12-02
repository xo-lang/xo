# A build after a std edit failed to link: std's build variant was strong

Status: Observed (2026-12-02, task #299).

## Symptom

With the build path that reuses std's stored variant after a std edit
(stdcache.xo std_edited_source and std_variant_near, sepenv.xo
std_near_env), every build that built a std module from source failed
to link:

    xo: link: duplicate symbol _xo_f_base64_2edecode__with in prog-darwin.2.o and .../w-.../prog-darwin.0.o

`prog-darwin.2.o` is a member of std's store, and the other object is
the program's own partition. compiler/xo failed the same way on
`_xo_f_internal_2eheap__region`.

## Cause

`xo test --std-module` builds the tested module and its importers from
source against std's test variant. That variant defines every function
weak (ssa Module.weak_all, decision 0596), so the program's strong copy
replaces it. The build variant set weak_all only for `xo test`, so its
definitions were strong and clashed with the program's from-source
copies.

## Fix

std's build variant is all weak too (main.xo gen_module: `weak_all =
std_obj`; STD_CACHE_VERSION 3 drops the strong stores). A program that
builds std modules from source (check.sep_source not empty) makes no
helper weak, as a `--std-module` program does
(std-module-weak-store-copy-wins.md). Otherwise the store's old
interface thunk, the first of two weak copies, would win. Xo's linkers
resolve weak definitions at the static link, with no dyld weak binding,
so a link without a from-source copy is unchanged.
TestSepcompStdBuildEdit edits a plain function and an interface method.

## How to spot it

`nm -m` on the store's parts and the build's `w-*/prog-*.o` shows the
same external symbol defined in both, neither weak.
