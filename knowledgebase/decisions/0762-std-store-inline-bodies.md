# 0762: Small std bodies in the std store, inlined across modules with no profile

Status: Proposed (Xo Lang 1, 2026-11-23, task #813; a stub, design in
progress). Asked for by the owner on 2026-11-23 after decision 0757.

## Context

Go writes the bodies of small functions into a package's export data and
inlines them into other packages with no profile. Xo's separately
compiled std (decision 0388) has the field for it, `StdFact.inline`
(compiler/ssa/stdfacts.xo, "its body for the inliner"), but no build
fills it, so the default split build inlines no std callee; decision 0757
inlines hot std callees only with a layout profile and `XO_SEP_PGO=1`.

## Decision

To be written: which std functions get a body in their record (Go's
budget, measured in SSA instructions), how the program's inliner reads
it, what invalidates it, and the measurements against the default
build, 0757 and the whole build (run time, build time, store size,
program size), then a profile-built xo on the self build.

## Consequences

To be written.

## Alternatives

To be written.
