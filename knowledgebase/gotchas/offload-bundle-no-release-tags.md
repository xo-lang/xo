# Offload gates skipped the deprecate-before-remove check (no release tags)

Status: Observed (2026-12-01, task #1114; xo-lang-1's #1106 report).

**Symptom**: TestStdChecks passes on an offload host while the
deprecate-before-remove check (ADR 0775, 698de49d28) never ran there: its
log says "no tag v0.56.0 ... the deprecate-before-remove check is skipped".

**Cause**: offload-gate.sh bundled only two branches (the gated HEAD and
origin/main), and offload-gate-remote.sh fetched only `refs/heads/*`. The
hosts' checkout kept the tags of its first clone (v0.37.0), so the tag
`v` + std/VERSION was missing and the check skipped instead of failing.

**Fix**: the bundle carries the release tags (`--tags='v*'`; a thin bundle
adds only the tag objects), the host fetches `+refs/tags/*:refs/tags/*`,
and scripts/gate.sh runs TestStdChecks with XO_GATE_NEED_RELEASE_TAG=1, so
a missing base tag fails the gate (`deprecateBaseTag`,
TestDeprecateBaseTagGate). Outside a gate (a shallow clone) it still skips.
A check that depends on repository state should fail, not skip, where it
is the gate.
Public CI is the exception for the window after a version cut, when the
mirror has main but not yet the tag (public-gate-version-cut-no-tag.md,
task #2290): it compares with the previous release, never skips.
