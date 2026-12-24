# A struct read from its frame home after the home held a newer one

Observed and fixed 2026-12-24 (progen.Aggregate seed 1341645; since
v0.24.0, cdf27a8f4d).

## Symptom

The native backends are wrong in debug and release builds, and no single
optional pass turned off makes it go away; LLVM is right. A copy of a
struct's field, taken before the original is changed, has the change:

    var p = w.part
    w.part.xs = w.part.xs + p.xs
    p.add(2)              // `var p`: p.xs had w's new list, or freed memory

`w` must have a home in the frame (it is passed by `var` to a function
that is not inlined), and `Part` must be past the argument registers.

## Cause

A `var` argument that is a field of a local is passed at its address in
the local's home (compiler/arm64 byref.xo, field homes). When the home does
not hold that local, the call stores the whole local there first
(`Held.fstore`). That is a read of the whole struct by the call, but the
call's SSA argument is only the field. `find_mem_only` looks at arguments,
so it said the old `w` is in its home at every use and gave it no
registers. At the call the home held the new `w`, and the "old" one was
read from there and stored back.

## Fix

`find_mem_only` marks the base of every `fstore` as not in memory only, and
compute_held adds the call to that base's uses (`Held.us`), which
read_in_place, elem_in_place and words_read (it loads only the words its
uses read) go by. Golden: `byref_home_stale_base`.

A lowering that reads a value its instruction does not name as an argument
must add itself to `Held.us`.
