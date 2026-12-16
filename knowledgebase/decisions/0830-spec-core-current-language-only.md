# 0830: spec/core.md states the current language only

Status: Accepted 2026-12-16 (owner, xw decision #937; xo-1, task #2377).
Amends 0089 (where a release opens the next draft's changes section).

## Context

spec/core.md is the source of truth for Xo's syntax and semantics, but it
had grown into three documents in one file (5,589 lines at c7fedf1741):

- A change history: 34 "Changes in 0.N" sections (lines 13 to 565),
  above the language itself.
- The language (sections 0 to 9 and 13 to 15), with its rationale woven
  in: 543 references to decisions, 48 dates, 38 task numbers, and 18
  phase tags (`[P1]`, `[P2 replay]`) on its headings.
- Toolchain material that is not the language: section 10 (toolchain and
  diagnostics), 11 (debugging) and 12 (targets and platform code), and
  Appendix B (open questions).

A reader (a person, or an agent writing Xo from the spec, as bench/paper
does) had to read past the history and the rationale to find a rule. The
owner chose Go's specification (go.dev/ref/spec) as the model: one version
line, the current language, no history and no rationale.

## Decision

- spec/core.md describes the current language only: one version line, no
  decision numbers, dates, task numbers or phase tags, and no rationale.
- The "Changes in 0.N" sections move verbatim to spec/changes.md. A
  release opens the next draft's section there (amends 0089; specdraft
  and seed-cut.sh write spec/changes.md).
- Sections 10, 11 and 12 move to spec/toolchain.md. Appendix B (open
  questions) moves to knowledgebase/.
- Links go one way: an ADR links to the spec section it decided; the spec
  never cites an ADR. Where a reference carried meaning, the meaning
  stays in the spec's prose.
- A short "Language versions" appendix stays in core.md: one line per
  feature, the version that added it (from spec/changes.md).
- The repository's rule (CLAUDE.md, agent-workflow.md): a syntax or
  semantics change updates spec/core.md and adds a line to
  spec/changes.md.
- A repotest check keeps core.md free of decision references, dates, task
  numbers and phase tags.
- Later, section by section, each construct gets its EBNF inline as Go's
  spec does, and the informal grammar summary (section 15) retires.

The work lands in steps, each its own push, each diff reviewed by the lead
before the next (task #2377): this ADR; the pure moves with every link and
test updated; the scrub; the repotest check; the versions appendix; the
inline grammar.

## Consequences

- core.md becomes much shorter, and a rule is found where the language
  is described, not behind a history.
- Why a rule is so lives only in knowledgebase/decisions/, reached from
  an ADR's link to the section. A reader of the spec alone no longer sees
  the reasons.
- Links into core.md for the moved sections (`core.md#10-...`) change to
  spec/toolchain.md; tests that read the moved text (the diagnostic and
  fault code lists, the draft version) read the new files.
- The scrub may only remove references; a sentence whose meaning changes
  is listed in its commit message for review.

## Alternatives

- Keep the history and rationale in core.md, folded or at its end: the
  language is still interleaved with rationale, and the owner chose Go's
  model.
- Delete the history: it is the record of what each version changed, used
  by release notes and the versions appendix; it moves instead.
- Keep the toolchain sections in core.md: Go's spec has none; they
  describe the xo command, not the language, and change on a different
  cadence.
