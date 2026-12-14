# A golden that builds for wasm and faults there wants want_wasm.txt

Status: Observed (2026-12-14, ADR 0821 step 2, gates mb-rmw-0ec435ba1a
and mb-rmw-9778af9786)

## Symptom

TestSelfhostWasm fails "the wasm module's run differs from want.txt" for
a golden listed in internal/selfhost/testdata/wasm_unsupported.txt
(mutbytes_rmw: got exit 70, "fault: MutBytes.alloc on wasm"). After that
is fixed, TestTargetBranchesExercised fails "target_branches_allow.txt:
... wasi/wasm32 is reached on a lane now (or gone): remove its line".

## Cause

wasm_unsupported.txt lists goldens whose wasm build is refused (the
backend reports "== unsupported"). A golden that builds and then faults
at run time on purpose (every MutBytes call on wasm) is run and compared,
so the list does not cover it. Once the golden runs on the wasm lane, the
wasm branches it reaches are covered, and their allow lines are stale.
TestTargetBranchesExercised skips on the Mac (it needs a lane's coverage
data), so only the gate shows it.

## Fix

Give the golden a want_wasm.txt with the fault's exit and stderr (copy
internal/llvm/testdata/golden/mutbytes_rmw/want_wasm.txt), no
wasm_unsupported.txt line, and remove each allow line the gate's
targetbr step names (it lists all of them at once after the first run).
