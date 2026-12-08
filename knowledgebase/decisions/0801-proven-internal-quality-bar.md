# 0801: std Proven is an internal quality bar, not a release-notes label

Status: Accepted (owner, 2026-12-08, xw decision #785; task #1713).
Amends 0760's release clause (item 3), which 0774 had already
superseded as a gate; restates it for the evidence refresh that runs
today (task #1558).

## Context

Decision 0760 (2026-11-23) made every std module a release ships Proven
and let only the owner ship a module short of Proven, named in the
release notes as experimental. Decision 0774 (2026-12-01) took Proven
out of the release gate (continuous testing is the bar; `stdcov
-release` became a report), and 0783 (2026-12-02) removed per-module
stability marks: all of Xo is experimental until 1.0.

Evidence work went on after that: 0789 and 0790 (2026-12-06) made
evidence go stale by a module's executed reach, and task #1558 refreshes
the modules `stdcov -release` lists as short (78 of 104 on 2026-12-07).
With a 0.60.0 cut due, the owner was asked whether those modules would
again be named experimental in the release notes (decision #785).

## Decision

1. Std Proven is an internal quality bar. Release notes do not list
   modules short of Proven as experimental, or name Proven at all
   (0760 item 3 as applied to release notes; 0774 item 1 and 0783
   unchanged).
2. `go run ./scripts/stdcov -release` stays a report for the team
   (toolchain.md release step 4, agent-tools.md), never a gate on a cut.
3. The evidence refresh (task #1558) continues at normal priority: it
   is quality work, not a release blocker. 0.60.0 is cut on schedule
   from the main commit that passes the 2026-12-08 05:00 continuous
   tier.
4. Revisit when Xo has outside users: whether a public, per-module
   quality signal should come back then is the owner's call.

## Consequences

- A release never waits on evidence runs; a module's evidence is
  refreshed when its runs come up in #1558's order.
- Nothing in the release tooling changes: `stdcov -release` was already
  report-only since 0774. This record keeps a later reader from
  reviving 0760's experimental listing from its text.

## Alternatives

- **Name modules short of Proven as experimental in each release's
  notes** (0760 item 3): rejected by the owner; Proven is internal, and
  0783 already makes all of Xo experimental until 1.0.
- **Hold 0.60.0 for the evidence refresh**: rejected; the refresh is
  about 78 modules of race, stress and fuzz runs, and does not gate a
  release since 0774.
