# A borrowed payload outlived the field it borrows from (setfield holes)

Observed and fixed 2026-12-23 (progen.Aggregate seed 100816; since
v0.57.0, e69f47e653).

## Symptom

`xo build` warns `the inlined native module does not verify (...: vN uses
vM, which is not alive), so it is built without inlining`. With
XO_FREE_CHECK=1 the program built without inlining faults too: `a freed
block was written after its free`. The shape is a `match` on a struct's
enum field whose arm sets another field, reads the payload, and then
replaces the enum.

## Cause

Two rules of compiler/ssa that did not know of each other. A setfield
leaves out the fields a later setfield replaces (`set_holes`, task #470):
the old field is released at its last use before the first setfield. A
payload is borrowed from its owner, and the borrow follows the owner
through setfields of other fields (borrow.xo `carries`, decision 0186).
`carries` said a setfield passes on every field it does not set, its holes
too, so the payload borrowed from a field already released.

## Fix

`carries` refuses a path in one of the setfield's holes; the payload is
then counted on its own. Golden: `struct_hole_borrowed_payload`.

The warning is not always about speed. The verifier reads the inlined
module, but the fault can be older than the inlining, and the fallback
then builds the same wrong counts. Treat `is not alive` and `is not held`
as a miscompile until a run with XO_FREE_CHECK=1 of the arm it names says
otherwise.
