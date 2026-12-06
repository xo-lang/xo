# Copying a list element out and storing it back copied it at every pass

Status: Observed (2026-10-20, release dry run, compiler/macho/pelink.xo)

Symptom: cross-linking xo.exe for windows/amd64 ran for over 24 minutes
and never finished; a sample put the time in the PE writer's `put_le`.
Linking the same objects with the fix took 276 s.

Cause: the relocation loop did `var buf = bufs[p.out]`, patched `buf`
with `put_le`, then `bufs[p.out] = buf`, once per relocation. The copy
shares the section's bytes by count (core 5.1), so the first write to
`buf` copies the whole section while `bufs` still holds it; the store
back then drops the old one. Every relocation copied its whole output
section: quadratic in the section size for a multi-megabyte .text.

Fix: write through the element (`put_le(bufs[p.out], at, v, 4)`), which
changes the list's own value in place (f104cabd). Where a copy-out is
needed, take the element (`xs[i] = []` right after the read) so the
local is the only holder. `xo vet` notes the pattern as `XO0536`
(decision 0294 addendum).

Observed again (2026-11-05, compiler/cli/servers): `Session.resolve` did
`var r = s.res[0]`, called the `var` method `r.resolve(f, site)` and
stored `s.res[0] = r`, once per identifier. Res
holds the whole checker, so each call copied its fields and dropped the
old value: inc and drop were 41% of an LSP references request's CPU
(622 to 733 ms on compiler/ssa/build.xo, 142 to 148 ms with
`s.res[0].resolve(f, site)`). XO0536 did not note it: the write was a
`var` method call on the copy, not an index or field store.

Observed again (2026-12-05, std/native/cli.xo, task #874's scaling
evidence): `run_parse` did `var x = vals[fi]`, passed `x` to
`set_val(f, var x: Val, ...)`, which pushed the value onto `x.l`, then
stored `vals[fi] = x`. A strs flag given n times copied its list n times:
20,000 values took 0.4 s and 200,000 did not finish in a minute. Taking
the element (`vals[fi].l = []` after the read) made 2,000,000 values
95 ms. XO0536 did not note it: the write was through a `var` parameter
of another function. The same push replaced cli's linear flag lookups
(a scan of every declared flag per argument, and validate's pairwise
duplicate check) with maps, as Go's flag package keeps.
