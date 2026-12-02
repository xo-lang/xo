# The devllvm step looks hung when it is only longer than its lease

Observed 2026-12-02 (task #1170).

## Symptom

ctier's devllvm step on host 4 hit its 90 and 95 minute leases on three
runs in a row (cb9bebaea7, a106b48e50, and 84d90b6007 at 96 minutes),
and `devllvm.json` held 4 lines for the whole run: it looked like a hang.

## Cause

Not a hang. A 15-minute probe at 1ccd0f037e found all 6 `xo dev goldens`
workers busy, with new clang and ld.lld processes at every sample. It
built 92 of the 1,037 programs (1,008 internal/llvm goldens and 29
internal/arm64 run programs), all cold, because the cache key is per xo
build. At that rate the step takes about 170 minutes. TestDevGoldensLLVM
reports its subtests only when `xo dev goldens` ends, so the JSON stays
silent until then. Page cache counted as used memory was suspected of
cutting the workers to 1, but was ruled out: inactive_file was 2.4 GB.

## Fix

- ctier runs devllvm in 3 shards (`internal/devgoldens/testdata/devllvm-shards.txt`,
  gate.sh `XO_GATE_DEVLLVM_SHARD=K/N`). TestDevLLVMShards checks that
  every program falls in exactly one shard.
- A push's gate with `XO_GATE_GOLDEN_TRACE` runs only the traced
  programs (gate.sh `devllvm_select`).
- The step logs its worker count at the start (`xo dev goldens: N
  workers`), so a run cut to one worker shows at once.
- The worker sizing leaves inactive_file out of the cgroup's used memory.

To diagnose a step that seems stuck, sample its process tree (new
child PIDs mean progress) before reading its JSON.
