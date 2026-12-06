# A runtime function only a generic std function calls was not in std's object

Observed and fixed 2026-12-06 (task #1625).

## Symptom

`xo test` (and `xo build`) of a program calling `crypto.token` spent most
of a warm edit in the `ssa` phase: 226.6 of 464 ms on the task #1567
reproducer (host 1, bench/results/xo-test-edit-2026-12-06.md).
`--phase-times` printed, on every edit:

```
phase std_trees_rebuild (a std body outside the facts: every tree joined, built again)
std_trees_rebuild first body: native/llrt/digest.b64
```

## Cause

A function with a `Rand` parameter (`crypto.token`, `random_bytes`,
`random_text`, `hash_password`, `hash_password_argon2id`) is generic over
`Rand.fx`. std's roots (`declare_dump_roots` under `XO_STD_ROOTS`, the
build of std's object and facts) skip generic functions, and take the
runtime's modules (`native/llrt/*`) only as a root's body reaches them. So
`native/llrt/digest.b64`, which only `token` calls, was in no root's reach:
absent from std's object and from its facts (`.stdf`). A program
instantiating `token` lowered `b64` from its body, found its tree pending
in std's record, and the driver (compiler/xo main.xo `lower`) joined every
std tree and built the front end a second time.

## Fix

`declare_llrt_named` (compiler/ssa/build.xo): under std's roots, also
declare each runtime function a generic std function's body names through
its file's import (`dg.b64` in `token`'s source). A whole file's names
were too many: they reached the test world's `twrun.start`, whose
`funcaddr @xo_x_tw_end` has no C export outside a test build, and the
inlined module failed to verify. Test: internal/arm64
TestStdRootsHoldGenericCallees (std's roots name `digest.b64`).

## How to find the next one

`--phase-times` names the first body behind a `std_trees_rebuild`; a
missing fact shows as the name absent from the `.stdf` files under
`<XO_CACHE_HOME>/xo/backend/std/`.
