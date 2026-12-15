# The public gate failed after every version cut (the tag comes later)

Status: Observed (2026-12-15, public gate.yml run 49525531539; task #2290).

**Symptom**: after a version cut reached the mirror, every public gate.yml
run failed its stdchecks pre-check with `no tag v0.62.0 (the release
std/VERSION names) in this checkout, and a gate needs it for the
deprecate-before-remove check (XO_GATE_NEED_RELEASE_TAG=1)`, while every
private gate passed.

**Cause**: the 12-hourly mirror sync (scripts/lead/mirrorsync.sh,
`publish.sh push --auto`) pushes main only, never a tag; tags and GitHub
Releases are the owner's push. Once std/VERSION names the new release, the
mirror has the commit but not its tag until the owner pushes it. gate.sh
ran TestStdChecks with XO_GATE_NEED_RELEASE_TAG=1 everywhere (task #1114,
offload-bundle-no-release-tags.md), so the missing tag was an error there.

**Fix**: gate.yml sets `XO_GATE_NEED_RELEASE_TAG=prev`, and gate.sh
passes it through only on public CI (gatelib `gate_release_tag_mode`:
`prev` when `GITHUB_ACTIONS=true` and gate.yml asked for it, `1`
everywhere else, whatever is exported). Under `prev`, deprecateBaseTag
compares with the newest `v*` tag HEAD descends from (`git describe`),
the release the private gate compared with until the cut, and
TestStdChecks logs which tag it used; no release tag at all is still an
error. Tests: cmd/xo TestDeprecateBaseTagPublicLag (failed before the
fix), scripts/lead/gatelib_test.sh's "release tag mode" cases.
A check that reads repository state must allow for what the mirror gets
later than main: tags, releases.
