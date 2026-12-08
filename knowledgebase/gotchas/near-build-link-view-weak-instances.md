# A build after a std edit ran std's stored generic instances and helpers

Status: Observed (2026-12-08, task #1726; found under task #1724).

## Symptom

After std/native/llrt/http1.xo's struct H2X gained fields, a program using
std/grpc over std/http faulted (SIGSEGV in the `inc thunk` retain helper,
called from `grpc.Client.call_opened[()]`) on every run of the default
build. The same source was correct with `XO_SEPCOMP=off`, with a fresh
`XO_BACKEND_CACHE_DIR`, or with any `XO_PASSES` value (which changes the
cache id, so no stored std variant matched). `XO_BACKEND_CACHE=verify`
did not flag it, and the debugger's line numbers for the grpc frames were
those of an older grpc.xo. The binary held two copies of each grpc
instance, std's in `__TEXT,__text` and the program's in `_ptext`, and
the program's own code called std's.

## Cause

A build after a std edit (task #299, 9b3f0942f0, 2026-12-02) links a
stored std variant from before the edit and builds the edited modules and
their std importers from source (`c.sep_source`, XO_SEPCOMP_SOURCE). Such
a program must make its generic instances and `xo.*` helpers strong
(compiler/xo gen_module: `weak_shared` is off when `c.sep_source` is not
empty), so they replace the variant's all-weak copies. But gen_module
runs on the checker's link view (decision 0352, `Checker.link_view`),
which did not carry `sep_source`. So `weak_shared` stayed on, the program's
instances were weak too, and of two weak definitions the link keeps the
first one: std's copy from before the edit, with the old bodies and the
old struct layouts. Non-generic functions were strong and won, so
TestSepcompStdBuildEdit (a plain function and a method) passed. This is
the same failure as std-module-weak-store-copy-wins.md, on the build
path instead of `--std-module`.

## Fix

`link_view` keeps `sep_source`, `sep_code` and `sep_code_on` (task
#1726). TestSepcompStdBuildEdit now also edits a recursive generic's body
and adds fields before a Str field of a struct passed through an
instance; both edits failed before the fix.

## Who it reached

Every xo from 9b3f0942f0 (2026-12-02 15:59 EST) up to the fix: v0.58.0,
v0.59.0 and v0.59.1, and every gate, test or build an agent ran on a
warm backend cache after editing std. Gates on warm caches since
2026-12-02 could have passed or failed wrongly after a std edit that
changed a generic function's body, or a struct layout that a generic
instance or helper of std touches. A user hits it only with `XO_STD` or
`--std` pointing at a std tree that differs from the one their cached
variant was built from. A cold cache, `XO_SEPCOMP=off` and
`XO_STD_NEAR=off` were never affected.

Releases: v0.58.0, v0.59.0 and v0.59.1 are in the window, but since users
hit it only with `XO_STD` or `--std` naming another std tree, the 0.60.0
CHANGELOG entry is the whole notice (lead, 2026-12-08); no patch release.

## How to spot it

`nm -m BIN | grep NAME` lists a generic instance or `xo_h` helper in both
`__TEXT,__text` and `__TEXT,_ptext`. The build's `.s` (XO_KEEP_ASM=1, in
the build directory under the user cache) has `.weak_definition` before
the program's copy, and `--phase-times` says "reused, N module(s) from
source".
