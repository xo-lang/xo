# A landing left on a pruned check is a signal cse_at reads

Status: Observed (2026-12-02, task #1134)

**Symptom.** golden-freecheck (host 2, rev 18d735d84d) failed to build
the golden fs_wasi_fallbacks for linux/arm64 under XO_INLINE_STRICT=1:
"the inlined arm64 module does not verify (396 errors; the first:
main.run: b891: v3898 lands on v3212, which is not a check)". The first
fix then broke test/codegen/winx18 for windows/arm64:
"prof.trace_text_at: b266: v1315 can fault while v4.0 is held 1 times
(no landing releases it)".

**Cause.** fsops.link's dead darwin arm inlines sys_darwin.link, whose
body for another OS is `unreachable`. prune_func follows normal
successors only, so the block holding the call's `rt.landing` check goes,
and the values before the call keep a pad on a value in no block.

Clearing every such pad in prune_func (pad -1) fixed that, but cse_at
depends on the dangling pad: when it unlands a check it prunes and then
calls landings_ok, which reports a landing on a value in no block, and
cse_at undoes its merge. With the pads cleared landings_ok passed, the
merge stayed, and prof.trace_text_at kept a reference held across a call
with no landing to release it. A second trap on the way: remove_blocks
gives every value in a removed block block -1, the same as a value that
was in no block before, so "block_of(pad) < 0" is not "the check was
removed".

**Fix.** remove_blocks_gone reports exactly the values of the removed
blocks; prune_func clears a pad only when it names one of them, and
cse_at prunes with prune_blocks(f, false), which keeps the dangling pad
for landings_ok. Test: compiler/ssa/prune_test.xo; winx18 in the codegen
step.

**How to avoid.** A pass that repairs or drops what verify would reject
can be erasing the evidence an earlier pass reads to undo itself. Grep
for checks of the same condition (landings_ok here) before normalizing
it away, and run `xo dev codegen --backend=arm64 test/codegen` under
XO_INLINE_STRICT=1 with a freshly built xo (a worktree's bin/xo is stale
until `go run ./scripts/xobuild`; a stale one passed winx18 falsely).

**Observed again (2026-12-10, task #1944, GitHub xo-lang/xo#10).** The
pad clearing above had its own victim. A never returning callee that
faults (ints.conv_fault, inlined for an `Int32(...)` conversion check)
leaves its call's check reachable only by a fault. prune_func, run after
unroll_small, dropped the check's block and cleared the landing of every
copied value, so the fault message's calls (num.append_int, str.concat)
landed nowhere while the caller held its sql transaction: "Bus.claim:
v1437 can fault while v57 is held 1 times (no landing releases it)". The
module verified until some prune ran after the inlining (the reporter's
program needed std/backoff's delay in another function to get there).

**Fix.** prune_blocks counts a fault as an edge: a reached value's
landing check, while it is still in its block, makes that block reached.
A check cse_at took out of its block still dangles for landings_ok.
Tests: compiler/ssa/prune_test.xo (the #1134 function now keeps its
check and landings) and the golden inline_noreturn_landing (the
reporter's program; fails at the base under XO_INLINE_STRICT=1).
