# A rule on the counted SSA sees std stubs in `xo check`

Status: Observed (2026-12-14, ADR 0821 step 3, XO0210)

## Symptom

A rule that reads the SSA after reference counting (XO0210, a
`with_bytes` body passing its Bytes to `BodyWriter.write`) refused a
program in `xo build` and passed it in `xo check`; a cold check (new xo
binary, empty caches) refused it, the next check passed it.

## Cause

A plain `xo check` lowers no std body (decision 0388: lazy std, std's
declarations from their record, modules checked before skipped). The
SSA builder gives a body it does not have a one-block stub, and the
borrow inference finds a stub borrows every parameter
(`borrowed=[true, true]` for write, whose real body keeps its Bytes).
A build has the real body or std's separately compiled facts, where a
function with no record is not borrowed.

## Fix

Run such a rule only where the bodies exist: compiler/cli/core check.xo
load_walked turns off `mod_skip_on` and `c.lazy` for a root that names
`with_bytes`. Probe the facts in both a cold and a warm check
(`XO_CHK_CACHE=off` alone does not show it, since the cache-off path is
also a full check).
