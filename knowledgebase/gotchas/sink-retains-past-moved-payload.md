# A retain moved past a payload that takes its enum turned inlining off

Observed and fixed 2026-12-23 (progen.Generics seeds 1530, 1597, 1660, 1713
on arm64, 5156 on amd64).

## Symptom

`xo build` warns `the inlined native module does not verify (...: retain of
v0, which is not alive), so it is built without inlining`. The program is
right but slower. A generic enum whose `var self` method matches on itself
and changes the payload (`L(x) => { var z = x  z.add(k)  e = Ei.L(x: z) }`),
inlined into a function that copies the enum first, is enough.

## Cause

A payload in `Func.moved` takes its enum's ownership. `rc_pure`
(compiler/arm64/rcpair.xo) sees only the operation, for which every
`Payload` is a read, so `sink_retains` moved `retain v0` below the payload
that had used `v0` up.

## Fix

`sink_retains` and `cancel_rc_pairs` stop at a value in `f.moved`. A pass
that moves or removes a count asks `Func.moved` by value number: the
operation alone does not say whether a payload consumes. Golden:
`sink_retain_moved_payload`. See also `unroll-lost-released-field-record.md`.
