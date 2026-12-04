# The publish rewrite changes commit hashes inside CHANGELOG text

Status: Observed (2026-12-04, public gate.yml run 47256615705, task #1258)

## Symptom

The public tree's gate failed repo: TestChangelogReleasedSectionsUnchanged
("the released section changed") for v0.38.1 and v0.39.0, while private
main passed.

## Cause

The publish rewrite gives every commit a new hash and translates hashes
inside text too, so public CHANGELOG.md names 3652d1880 where private main
names 3652d1880. The test pinned three sections by the SHA-256 of their raw
text; the two sections that mention commits could not match on both trees.
Unpinned sections compare main with the tag's own CHANGELOG.md, which the
rewrite translates the same way, so they matched.

## Fix

Pins hash the section with each commit hash (7 to 40 lower case hex digits
with at least one digit) replaced by `<commit>` (changelogPinSum). Any
check that pins or compares text holding commit hashes across the two
trees must mask them the same way.
