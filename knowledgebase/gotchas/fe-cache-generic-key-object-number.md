# A front end cache entry named a generic instance by check's object number

Status: Observed (2026-12-02, task #299).

## Symptom

A build of compiler/xo after a std edit (the near path: std's stored
variant plus the edited modules and their importers from source) printed

    xo: warning: the front end cache entry ... (closure watch_run.fn10, recorded by xo ...: its entry missed: generic 14358:prelude.llrt_chan_hold[Int]|Int) did not replay in xo ...; building again without it

and built its front end twice (fe.build 3.3 s, then 4.1 s). The next
build with std back to its stored text dropped the same entry again, now
naming `11480:prelude.llrt_chan_hold[Int]|Int`. Each switch between a
near build and a plain one cost one front end.

## Cause

An entry lists the generic instances its body found (fe_greads) by the
builder's key, `FO:NAME|ARGS` (build.xo), where FO is check's object
number of the generic function. Object numbers depend on which std
modules a build declares from source: the near build declares base64 and
its importers from source, the plain build declares them from std's
record, so the prelude's llrt_chan_hold was object 14358 in one and 11480
in the other. The closure's replay looked up the recorded key, found
nothing, and the build was dropped (a closure cannot fall back to its
source).

## Fix

An entry holds a generic's key with fe_ident (module, receiver, name) in
place of the object number (fecache.xo fe_gkey_out), and a replay, the
owner's check of its closures' generics and the seal resolve it through
by_ident (fe_gkey_in). Front end cache v24. The same compiler/xo steps
after the fix: no entry dropped, fe.build 1.04 s after the edit (was
3.30 s and 4.08 s, two front ends) and 0.89 s with std back (was 1.83 s).
TestFeCacheStdEditXo builds compiler/xo through those steps: small
programs did not reproduce it (their reading closure was rebuilt anyway,
or the instance's number did not move).

## How to spot it

A "did not replay" warning naming `generic NNNN:...` where the number
differs between two builds of the same source, usually one with
`XO_SEPCOMP_SOURCE` set (a std edit) and one without.
