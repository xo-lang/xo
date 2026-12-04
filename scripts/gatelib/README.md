# scripts/gatelib

The gate helpers and tables that the public mirror's CI needs too
(task #1238, 2026-12-03). The owner's publish tool leaves scripts/lead/
out of the public mirror, so the first public gate.yml run (47209279545)
failed sourcing scripts/lead/gatelib.sh. These files live here, published,
and scripts/lead/ keeps links to them, so lead scripts, their tests and
scripts/lead/install.sh (whose cp follows the links into
~/xo-lead/agents/) work as before.

- `gatelib.sh`: gate helpers, sourced by scripts/gate.sh, gate.yml's
  needs job, pushq.sh and offload-gate.sh (scripts/lead/README.md has
  the function list).
- `gate-needs.txt` (#140): the path-to-check table gatelib.sh's
  gate_required_steps reads.
- `beatrun.sh` (#147, moved here by #1262): runs a command with a
  heartbeat line every N seconds; gatelib.sh's gate_corpus_run runs it
  from beside itself.
- `xo-closure.txt`: the std files in xo's closure (`xo build
  --list-inputs compiler/xo`), kept current by internal/repotest's
  TestXoClosureCurrent.

gatelib.sh reads the two tables here, else at scripts/lead/ in a tree
from before the move (gate_lib_file). internal/repotest's
TestPublicGateNoRemovedPath fails when a workflow, a local action, or a
script they source names a path publish.sh removes;
TestPublicGateNeedsRuns runs gate.yml's needs command in a tree holding
only this folder.
