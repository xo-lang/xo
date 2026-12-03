# 0783: No per-module std stability marks; all of Xo is experimental until 1.0

Status: Accepted (owner, 2026-12-02, answer to xw ask #566, recorded as
xw decision #605: "no per-module stable/experimental marks. The whole
language, std included, is experimental until 1.0; labeling individual
modules does not matter"). Supersedes item 3 of 0774 only; the rest of
0774 stands.

## Context

Decision 0774 dropped Proven as the release bar and said, in item 3,
that a std module would be stable or experimental by its API's maturity,
decided per module by the owner, with a later record saying where the
mark is shown. xo-lang-2 drafted that per-module scheme
(`~/xo-lead/notes/xo-lang-2/std-stability-proposal.md`, owner question
#566). The 0.56.0 release notes had listed 88 modules as experimental for
missing Proven evidence (decision 0760), so a mark per module was the
open question for the next release.

## Decision

1. **No std module carries a stability mark of its own**: no stable or
   experimental label per module in the spec, std docs, the std coverage
   page, `xo doc`, release notes or tooling.
2. **Xo as a whole, std included, is experimental until 1.0.** The
   existing statements (README "Status: experimental, 0.x", the site's
   home page, FAQ and llms.txt) already say so and are the only stability
   statement. The compatibility rules for 0.x are those of 0567 and spec
   13, which already cover std ("std APIs are never removed within an
   edition") and apply to every module alike.
3. **Release notes say nothing about std stability** beyond that (owner:
   "nothing about std stability goes in the 0.58.0 notes beyond that").
   The 0.56.0 notes' list of experimental modules stays as history.

## Consequences

- 0774 item 3 is marked superseded by this record.
- toolchain.md release step 4 no longer says a module short of Proven
  ships "named as experimental"; `stdcov -release` stays a report.
- The per-module proposal is closed and no task builds a mark.
- At 1.0 the owner declares the whole language, std included, stable
  under the first frozen edition (0567, 0089); no module is promoted on
  its own before then.

## Alternatives

- Per-module marks decided by the owner (0774 item 3, the #566
  proposal): rejected by the owner; marking individual modules does not
  matter while the whole language is experimental.
- Marks derived from evidence (Proven, 0760): already dropped by 0774.
