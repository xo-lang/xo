# 0780: The near-std code set

Status: Proposed (Xo Lang 2, 2026-12-02, task #299; owner answer to ask
#596, xw decision #597: yes, as a Proposed ADR, default off until its
tests pass, then on by default). Stub: the body is being filled in.

## Context

After a std edit, the near path (task #299, 9b3f0942f0) uses std's
stored variant and builds the edited modules and all their transitive
importers from source. Most importers did not inline an edited body,
so their compiled code in the stored variant is still right.

## Decision

To be filled in. Outline: the code set is the edited modules plus the
importers whose inline record names an edited file; the other
importers are checked but their code comes from the stored variant.
The facts check (StdFact) compares each edited function's facts with
the variant's; on a change, and on every build path that skips the
check, the build falls back to the full code set. Default off
(`XO_STD_NEAR_CODE`) until the folded-constant test (get_u64_be
returns a constant), the inlined-helper test, and
`XO_BACKEND_CACHE=verify` pass; then on by default.

## Consequences

To be filled in.

## Alternatives

To be filled in.
