# A struct's list field passed as a `var` argument is copied on the callee's first write

Status: Observed (2026-11-20, task #271, std/brotli store_range_h5); fixed in the compiler 2026-12-01 (task #470)

Symptom: `store_range_h5(e.buckets, e.h_num, ...)`, both `var`
parameters, gave the right output and ran bench/perf/brotli enc6 at
three times its instructions (1.99 G against 0.71 G, the Mac,
`/usr/bin/time -l`) and five times its cycles.

Cause: a `var` argument is copied in and out (spec 5.2): the callee gets
the list's value and the caller stores the result back through the
place. While the call runs the struct still holds the list too, so it
has two owners and the callee's first write takes the copy-on-write
path: all 2 MB of the hash table, once a call.

Fix: take the field out of the struct first, so the local is the only
owner, and put it back after:

```
var bk = e.buckets
e.buckets = []
fill(bk, ...)        // `var bk` in the callee: written in place
e.buckets = bk
```

`[]` is the shared empty list, so the two stores cost nothing. If the
callee faults, the struct is left with the empty field; std/brotli's
encoder is discarded then. Check a new `var` list parameter fed from a
field with an instruction count (callgrind, or `time -l` on the Mac)
before timing anything.

Fixed (task #470, 2026-12-01): only the second of two fields passed this
way was copied. The write back of the first field was a setfield that
took every other field of the struct, the second field's list too, so
rc retained that list before the call. compiler/ssa/rc.xo `set_holes`
now leaves out of a setfield's operand a field the next setfield in the
block replaces, and std/brotli passes `e.buckets, e.h_num` directly
again (enc6: 487.6M instructions, 488.5M with the hand workaround, same
output). Guard: internal/arm64 TestVarFieldArgsNoCopy (12.16G
instructions before, under the 1G ceiling after).

The holes have to reach the verifier (observed 2026-12-01, the fix's
first gate): the self build under `XO_INLINE_STRICT=1` failed with
"macho.store_prepare_half: b8: v258 consumes v253.1, which is not held".
The verifier found the holes again on the inlined code, where the
inlined `h.objs + prog` loop put the two setfields (`l.prog_from`,
`l.objs`) in different blocks, so it found none while InsertRC had
released the field. InsertRC now records its holes in `Func.holes`
(kept through renumber, the inliner, versioning and the rc cache), and
the verifier's Rc reads them (`holes_given`). Guard: internal/arm64
TestSetHolesInlinedVerify.
