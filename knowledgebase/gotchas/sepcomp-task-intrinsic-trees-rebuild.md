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

## Third case: a merged std function's native part (2026-12-02, Observed)

Symptom: every edit build of compiler/xo ran `std_trees_rebuild` with
`first body: std/regexp.must`, 7.7 to 9.4 s against Go's 4.5 s.

Cause: `regexp.must` is declared without a body in std/regexp.xo (a
merged module, decision 0597 part 2) and implemented in
std/native/regexp_native.xo. With std's tree pending, `native_part` had
no declaration to read and knew only std/task's functions, so the call
looked for the std function's own body and met the pending tree.

Fix: a pending function of a merged module with an implementation in
its native file (`impl_of`, top-level functions) is a native part. The
native files hold only the fast paths of bodyless declarations; on
2026-12-02 all 13 top-level functions of merged modules with a native
twin were bodyless. Test: TestStdMergedLocNoTreesRebuild. After: 5.8 to
6.2 s per compiler edit build (editrows2, the Mac).

## Guard (task #1172, 2026-12-02)

Three hits in a week (1d5af20281, 1ccd0f037e, 9d7e45fc42), each found
only by timing an edit build. `TestCompilerEditNoTreesRebuild`
(internal/arm64/editguard_test.go) now builds compiler/xo, the largest
std user, then makes two one-line body edits of compiler/ssa/build.xo
and fails on any `std_trees_rebuild` line or a second `phase fe.build`.
It runs in the full internal/arm64 suite (not -short); a new case of the
class shows there with its `first body:` line. Listed in
infrastructure/agent-rules.md.

Fourth case (Observed 2026-12-06, 0.59.1 cut): `xo serve`'s in-process
worker (18e7283826) copied `secrets: os.secrets` into an `Os{...}`
literal, so compiler/xo called RealSecrets' methods through interface
wrappers; std's roots held only the Os-literal records (OsFields,
NoSecrets, NoStdio), and an edit build met userfs.keyring's tree pending.
Fix: declare_dump_roots also roots RealSecrets and the stores it returns
(and the Fake ones in a test build). A new llrt record a program's Os can
hold belongs in that list.
Except for a windows target (25e235c12e, 0.59.1 cut): rooting RealSecrets
there put RealDpapi's CryptProtectData thunk in std's windows store
(RealSecrets.dpapi reaches it through the Dpapi interface), and
TestSepcompWindowsProgramThunks lost the call only a program makes
(task #597); the keyring and keychain are other systems'. A windows edit
of a program with an Os literal still rebuilds that one tree.
