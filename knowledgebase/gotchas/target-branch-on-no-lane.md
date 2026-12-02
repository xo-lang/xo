# A target branch in std/native can run on no lane

Status: Observed (2026-12-01, task #362)

Symptom: a Windows-only fix (b8035bd7d, File.read_at moving the handle
position on Windows) landed after the bug had shipped, though every gate
and tier was green. TestTargetBranchesExercised at b8035bd7d's parent
names the branches: std/native/llrt/fsops.xo pread_fd and write_at,
windows/amd64 and windows/arm64, reached on no lane that builds for them.

Cause: the Windows lane runs only scripts/docker-amd64-sample.txt, which
had no file system, process, pty, DNS or IPv6 golden, so every Windows
arm of fsops.xo (and others) was built and never run. A branch on a
runtime layer variable (`let l = layer()` then `l == 3`) is not folded by
the compiler, so a reachability scan that only folds `target.os` misses
it; the check counts such a branch per layer number.

Fix: gate step `targetbr` (gate-needs.txt, std/native and std/llrt
changes) fails when a target branch of a reached std/native function is
reached on no lane building for it; add a golden that reaches it to the
lane's list, or an allow line with a task. 34 Windows goldens were added
(2026-12-01). The FreeBSD lane is scripts/freebsd-sample.txt (8 goldens
TestTargetPick chose with XO_TARGETBR_PICK=freebsd/arm64; xw schedule
freebsdsched, daily; #1116). Run the check with an xo built at the
tree's HEAD: after a rebase onto a newer main, an older bin/xo's sweep
missed 17 new branches the gate host then flagged (2026-12-01).
windows/arm64's lane is xw schedule job winarmsched since 2026-12-02
(#1118: scripts/winarm-sample.txt on the windows/arm64 VM, native
backend; a VM the owner has not started traps the job).

Dead arms (task #1117, 2026-12-02): a branch taken on target T in a
function no build for T can link is dead there, not unrun. The check roots
every pub std function and prelude method, plus the runtime functions a
build for T calls by name (cabi*.xo's C entry points off wasm only;
compiler/ssa's llrt_fn and prelude_impl names, less those under `!b.wasm`
or build.xo's bufd on wasm), folds target tests, and skips a branch none
of them reach on T. Such a branch needs no allow line, but each target's
count is held to internal/repotest/testdata/target_dead_arms.txt: a count
above its line fails (new dead code), one below asks for the lower line;
XO_TARGETBR_DEAD=1 lists them. A `match target.os` must name every OS
(XO0301), so a dead Wasi arm stays in the source. TestTargetDeadArm shows
that a Wasi arm of a function a pub function reaches is live and must be
covered: the wasm goldens fs_wasi_fallbacks and debug_mem_label_wasi
cover the last 8 such fallbacks (838 of 882 branches covered).
