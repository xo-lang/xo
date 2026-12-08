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

Observed again 2026-12-08 (task #1813): public gate.yml run 48169838193
built on the v0.60.0 seed but failed its targetbr step:
TestWasmNativeOnlyGuarded and TestTargetBranchesExercised failed in
0.00s, and the job log showed only their `--- FAIL` headers. The target
branch sweep read the riscv64 lane's golden list from
scripts/lead/riscv64-tier.sh (`open ../../scripts/lead/riscv64-tier.sh:
no such file or directory` in a clone of the public tree). A test that
public CI runs is an input too, not only the workflow's scripts. Fix: the
list moved to scripts/riscv64-sample.txt, which riscv64-tier.sh reads;
TestTargetLanesPublished fails when a lane reads a removed path, and
publishRemoved gained stdproven. gate.yml now keeps every step's logs
(XO_GATE_LOGS under the runner's temp directory, uploaded with gate.log
on a failure) and prints each failing test's own lines
(scripts/gate-failed-tests.py). To check a public-only failure: clone
../xo-publish, build its xo (`go run ./scripts/xobuild`), and run the test
there with XO_CLI set to that xo (an xo from the private tree reads other
std sources and reports false misses).
