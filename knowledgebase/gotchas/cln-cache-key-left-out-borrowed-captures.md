# The cleanup cache gave a closure another program's body

Observed 2026-12-22 (progen.Flow seed 12993 after seed 10906, `arm64`).

## Symptom

A correct program crashed (SIGSEGV), hung in the allocator's lock, or
could print a wrong result, on every run, but only when another program
had been built into the same back-end cache before it. With
`XO_BACKEND_CACHE=off` or an empty cache it was right.
`XO_BACKEND_CACHE=verify` said "1 functions' landings and cleanup differ
from their cache entries".

## Cause

A closure spawned on its own scope borrows its captures (decision 0507,
`Func.cap_borrowed`); one that is stored owns them. The key of the
landings and cleanup cache (`cln_key`, through `key_head`) did not hash
`cap_borrowed`, while the entry stores it. Two programs with the same
closure at the same place, one spawned and one stored, shared an entry,
so the stored one got the borrowing form, which has no retain, and used
its capture after it was freed. Since f702a22bbb (2026-11-05): a build of
main at 7acef24211 crashed on the test's two programs.

## Fix

`key_head` (`compiler/ssa/rccache.xo`) hashes `cap_borrowed`, for the
reference counting's keys too. Tests: `clncache_test.xo` and
`TestClosureCaptureSharedCache`. A field of `Func` that a cache entry
stores must be in that cache's key: `encode_func` is the list to compare
with. See also
[cache-codec-drops-later-pass-fields.md](cache-codec-drops-later-pass-fields.md).

To look for more: build many programs into one private cache with
`XO_BACKEND_CACHE=verify` and `XO_SEPCOMP_BG=0` (a first build in a new
cache otherwise starts a detached std build of 2 to 3 GB; 21 at once
panicked a 96 GB Mac).
