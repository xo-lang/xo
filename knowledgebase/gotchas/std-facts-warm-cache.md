# A std facts build with a warm cache wrote different facts

Status: Observed and fixed 2026-12-02 (task #299, xo-lang-2)

## Symptom

Keeping `xo dev stdobj`'s backend caches between std builds (lever 1 of
task #299) gave a byte-identical store but different facts:
TestStdVariantKeepsCache failed with "the facts built from the kept caches
differ from the cold build's". Two cold builds were byte-identical, so it
was the cache, not nondeterminism.

## Cause

Two separate causes, found one after the other:

1. A reference counting cache hit is an undecoded shell (a LazyFn) with
   no body facts in `m.facts`; `std_facts` (compiler/ssa/stdfacts.xo)
   writes empty body facts for it. A warm facts build's file was 468 KB
   against 4.3 MB cold (`cache rc 16329/16329 undecoded`).
2. With that fixed, 46 bytes still differed (0 cold, 1 warm): a front end
   cache replay (`cache fe 12924/13551 bodies`) marks more std functions as
   needing concurrency (the conc fact). `xo dev stdfacts` does not compare
   conc, so it reports no difference. With XO_FE_CACHE=off the warm facts
   matched the cold ones byte for byte.

Before task #299 the facts build always ran with an empty cache, so
neither showed.

## Fix

`XO_STD_FACTS_DUMP` decodes the undecoded shells first
(`ssa.force_lazy_unfacted`, compiler/xo/bcache.xo), and `xo dev stdobj
--cache=DIR` runs its facts build with XO_FE_CACHE=off. Test:
internal/arm64 TestStdVariantKeepsCache. Open: why a front end replay
sets conc on more functions than a fresh build (scripts
~/xo-lead/notes/xo-lang-2/scripts/factswarm299b.sh reproduce it).

## Third cause: the program's directory is in the cache keys (2026-12-02, Observed)

Symptom: with both caches kept and matching facts, a std edit miss still
took 8.5 to 9.0 s, the same as with empty caches.

Cause: `xo dev stdobj` wrote its empty program under OUT, which
`std_variant` puts in a fresh `.build-RANDOM` directory each run. The
program's directory goes into the build's cache keys, so no kept entry
ever matched.

Fix: with `--cache=DIR`, stdobj builds the program in `DIR/prog` under
the lock `DIR/prog.lock` (a concurrent build of the same variant falls
back to the per-run directory). It also creates OUT and the facts file's
directory itself, which the program's directory under OUT used to do.
After: 5.5 to 5.8 s per edit miss (lever1time3, the Mac).
