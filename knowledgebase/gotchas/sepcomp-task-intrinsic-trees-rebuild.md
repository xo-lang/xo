# A separately compiled build that calls std/task ran its front end twice

Status: Observed and fixed 2026-12-02 (task #299, xo-lang-2)

## Symptom

Every one-file edit build of compiler/xo took about 1.4 s more than it
should have: `--phase-times` showed two `fe.build` passes and a
`phase std_trees_rebuild` line, and `XO_CACHE_STATS=1` printed
`std_trees_rebuild first body: std/task.stopping` (or
`std/task.stop_requested`). Any program whose freshly lowered body (one
the front end cache does not replay) calls `task.stopping()` or
`task.stop_requested()` did the same. With `XO_FE_CACHE=off` there was no
rebuild, which hid the cause.

## Cause

std/task is merged (std/merged.txt), so `is_std_mod` is false for it, and
std's record leaves the tree of each of its functions pending (trees_lazy,
decision 0388), so the function's `fn_decl` is empty and `native_part`
(compiler/ssa/build.xo) returned false. The call lowering
(compiler/ssa/call.xo) then skipped `conc_call`, which lowers std/task's
bodyless concurrency functions itself, and declared the function as one to
build from its body. `Builder.body` met the pending tree, set
trees_missing, and the whole build ran again with every tree joined.

## Fix

`native_part` answers for a function with a pending tree and no
declaration: std/task's bodyless functions (`task_intrinsic`: is_canceled,
with_timeout, with_budget, stop_requested, stopping, isolate) are native,
by name, without the tree. Test: internal/arm64
TestStdTaskNoTreesRebuild. Another merged module's bodyless function with a
pending tree would take the same path; check `std_trees_rebuild first
body:` in `XO_CACHE_STATS=1` output when an edit build shows two fe.build
passes.

## Second case: an Os literal (2026-12-02)

After the fix above, compiler/xo edit builds still ran the front end twice,
now with `std_trees_rebuild first body: native/llrt/userfs.net`. An Os
literal (compiler/xo has four: wholebuild, recorder, cachestats, sepenv)
lowers to native/llrt/userfs records (OsFields; NoSecrets and NoStdio for
omitted fields), and its interface wrappers call their methods. std's
roots (`declare_dump_roots`, XO_STD_ROOTS) skip native/llrt/, so std's
store held no bodies for them and their trees stayed pending. Fix: std's
roots include the methods of OsFields, NoSecrets and NoStdio. Test:
internal/arm64 TestStdOsLiteralNoTreesRebuild (failed with
`userfs.keyring` before). Still open: `os.secrets` lowers RealSecrets
(FakeSecrets in tests), whose methods reach the platform secret stores;
they are not rooted, so a program using `os.secrets` may still rebuild.
