# 0089: Versioning before 1.0

Status: Accepted (2026-10-09, agreed with the user); native TLS, wanted
but not required below, landed with 0105 and 0106 (2026-10-09); amended by 0830 (2026-12-16: the next draft's changes
section opens in spec/changes.md, not spec/core.md)

## Context

Xo had drafts 0.1 to 0.7 of the spec and frozen toolchain binaries
(`.tools/bin/xo-0.4`, `xo-0.6`), but no git tags, no `xo version`, and no
changelog. A spec 1.0 audit showed that 1.0 (a compatibility promise) still
depends on modules (0086), `std/time`, native TLS, and four Appendix B
questions. The owner wants to keep making the language as stable as
possible and decide personally when it is 1.0.

## Decision

- Xo stays on 0.x. Only the owner declares 1.0; agents never tag, announce,
  or freeze 1.0 or the 2026 edition on their own.
- The toolchain version and the spec draft share the minor number: spec
  draft 0.N is implemented by toolchain 0.N.x. `xo version` prints it
  (constant `version` in `cmd/xo/version.go`) with the source revision.
- A minor release closes a spec draft at a milestone: the spec header
  moves to the next draft with an empty "Changes in 0.N+1" section,
  `CHANGELOG.md` gets an entry, and `main` is tagged `v0.N.0`. Patch
  releases (`v0.N.1`) are fixes with no spec change.
  Addendum (2026-11-05): nothing moved the header from draft 0.10
  (2026-10-10) through v0.39.0, so `go run ./scripts/specdraft 0.N.P`
  now does it, run by the release step (relcommit.sh and relmain.sh)
  beside the version bump, and internal/repotest
  TestSpecDraftFollowsVersion (one of pushq's fast checks' package)
  fails when spec/core.md's or spec/std.md's draft is not std/VERSION's
  minor plus one, or core.md lacks its "Changes in" section.
- A breaking change between minors ships an `xo fix --from=draft-0.N`
  rewriter in the same release, as since draft 0.1.
- The stability work continues as if 1.0 were next: the spec audit sorts
  every feature into stable, preview, or gap, which is the input for the
  owner's 1.0 decision.

## Owner's 1.0 criteria (2026-10-09)

- The Go backend is the supported 1.0 path. The native backends (arm64,
  LLVM, `--no-gc`) ship as **preview** at 1.0: what they cannot build yet
  is a precise `XO1201`, and their gaps (listed in
  `bench/results/spec-audit-2026-10-09.md`) do not block 1.0.
- Native TLS is therefore not a 1.0 requirement. Plain HTTP stays first
  class on every backend (TLS terminated at a proxy or load balancer),
  and the Go backend serves and calls HTTPS. Native TLS stays in the
  queue and is revisited once it lands.

## Consequences

- Agents and users can name exactly which toolchain built a program.
- 0.x minors may still break code, but never without a rewriter.
- Tags exist from v0.7.0 on; drafts 0.1 to 0.6 are recorded only in the
  spec's "Changes in" sections.

## Alternatives

- Declare 1.0 once the audit's gap list is empty: rejected, the owner
  decides.
- Calendar versions: the edition (2026) is already the calendar axis;
  semver on the toolchain keeps 0086's checked semver uniform.
