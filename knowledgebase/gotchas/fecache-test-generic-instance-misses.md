# A new runtime body that makes a generic instance fails the front cache test

Status: Observed (2026-11-24, task #850)

## Symptom

`TestFrontCacheInterfaceEdits` fails at its "again" step (the same
source built twice): `1877 of 1886 bodies from the cache, want nearly
all`, after a change that only added runtime (std/native/llrt) code.

## Cause

A body that makes a new generic instance is never recorded by the front
end cache (fecache.xo `fe_entry`, reason `skip.gen`), so it misses on
every build. 38e69ee63c added `crashbundle.prune`, whose `ks.sort()` is
the runtime's first `List[Str]` sort instance: 7 such bodies became 8,
and the test's fixed allowance of 8 misses (with checked's contract,
`skip.queue`) was exceeded by one.

## Fix

The test builds with `XO_FE_STATS=1` and allows the `skip.gen` count
plus 2 misses (`feStat` in internal/arm64/fcache_test.go), so a growing
runtime no longer fails it and any other lost entry still does. To see
which bodies they are, build an xo whose `fe_skip("gen")` names
`b.m.funcs[fi].name` and run it with `XO_FE_STATS=1` (with `XO_STD`
set when the binary is outside a checkout).
