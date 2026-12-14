# A gate step that needs one host's tools ran elsewhere and passed

Status: Observed (Xo Lang 1, 2026-12-14, task #2172)

## Symptom

gate.sh's new `riscv64` step needs `/work/riscv64` (qemu-riscv64 and the
sysroot), which hosts 2 and 4 have. Its first gate, `OFF_LANE=pass4`,
was rerouted to host 3 ("offload-arm64d's lane would not start this gate
yet ... rerouting"), where the step found no toolchain, skipped, and the
gate passed with nothing run. A second gate with `OFFGATE_HOSTS` set to
hosts 4 and 2 was placed on host 1 by heavyd.

## Cause

offload-gate.sh reroutes a gate whose lane is busy to the next host of
`OFFGATE_HOSTS` (default hosts 4, 2, 3, 1), and a gate with no memory
step may overflow to host 1, a path that does not read `OFFGATE_HOSTS`;
only `OFF_PIN=1` turns it off. A step that skips when its tools are
missing then reports a pass.

## Fix

The step fails, not skips, on a host without its tools, so a misrouted
gate is seen. offload-gate.sh sets `OFFGATE_HOSTS` to hosts 4 and 2 and
`OFF_PIN=1` for a gate with a `riscv64` step. A new step that needs one
host's tools does both.
