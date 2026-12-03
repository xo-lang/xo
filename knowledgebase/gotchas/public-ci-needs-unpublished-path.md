# Public CI needs a path the mirror leaves out

Observed 2026-12-03 (task #1238).

Symptom: the first public gate.yml run (47209279545, push
e01dcad..db97779f4d) failed in its needs job with
`scripts/lead/gatelib.sh: No such file or directory`.

Cause: the owner's publish tool (xo-publish-tools/publish.sh prepare())
drops output/, scripts/lead/ and three binaries from the public mirror.
gate.yml sourced scripts/lead/gatelib.sh, and scripts/gate.sh sourced it
too, so both jobs failed there. In the private repository the file
exists, so nothing private noticed.

Fix: gatelib.sh, gate-needs.txt and xo-closure.txt moved to
scripts/gatelib/ (published; scripts/lead/ keeps links). internal/repotest
TestPublicGateNoRemovedPath fails when a workflow, a local action, or a
script they source names a removed path (its list, publishRemoved, follows
publish.sh), and TestPublicGateNeedsRuns runs the needs command in a tree
holding only scripts/gatelib/. Before giving public CI a new input, check
it is outside those paths.
