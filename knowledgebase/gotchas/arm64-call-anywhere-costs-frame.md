# arm64: one call anywhere gives an Xo function a frame and saved registers

Status: Observed (2026-10-13, decision 0207 stage 3, the heap in Xo)

Symptom: the first version of std/native/llrt/alloc.xo's `alloc`
compiled by the arm64 emitters saved x29, x30, x19, x20, and x21 on
every call (seven extra instructions on the free list pop), though the
pop path calls nothing: only the rare chunk refill called
`rt.heap_chunk` and then kept using h, the size, and the class.

Cause: the arm64 emitters (internal/arm64, compiler/arm64) make a
function a leaf only when it has no call at all, and a value live
across a call goes to a callee saved register that the prologue saves
on every path (no shrink wrapping, no tail calls).

Fix: make each call last, with nothing live after it, so no value
needs a callee saved register: alloc.xo returns `rt.heap_grow(h, n)`
(C installs a new chunk and calls the export again) instead of
carving after the call. The frame record (three instructions) stays
while any call remains; the C path has the same frame. Also: constant
offsets of `rt.mem_load`/`mem_store` and constant addends of
`rt.int_wrap` were a `mov` plus a register form until both emitters
learned the immediate forms (same commit). A tail call in the
emitters (a call whose result is returned, in a function that is
otherwise a leaf, as `b`) would remove the remaining frame of `free`.

Seen again (2026-10-14, zero-C audit B13,
bench/results/string-list-objects-2026-10-14.md): the list and string
objects in Xo missed the bar on arm64 (alloc small 1.266, nested walk
1.115, text split 1.098) mostly through this: rl_free's drop loop saved
five register pairs on the path with no drop, and an inlined
alloc.refill five pairs on every allocation. Two workarounds, both
measured: test the cheap case in the C entry before calling Xo, and
keep a rare large path out of the arm64 inliner with a call of itself
on a path never taken (compiler/arm64/inline.xo does not inline a
function on a call cycle). The fix is shrink wrapping in the emitters (below).

Update (2026-10-14, decision 0224): compiler/arm64 now shrink wraps
(the frame made only in the region of blocks that need it, entered and
left through save and restore blocks) and emits tail calls (`b sym`
after the epilogue). alloc.alloc and alloc.free have no frame at all;
a rare call still costs the frame on its own path. The rules above
still help where shrink wrapping does not apply: functions with landing
pads, stack arguments or results, more than six region edges, or a
value kept across a call on the common path.

Update (2026-12-02, task #1151): landing pads no longer keep the frame
at the entry when the pad and every block and call that reaches it are
in the region, and a block reached from the region that never returns
(the brk after a Never call) joins the region. A sized integer check's
fault path (the message built by ints.op_message, released on a
cancellation through a pad) now makes the frame on that path only:
add_i8's hot path is four instructions and a ret, and a sized integer
function called through a function value runs 0.832 of its time
(bench/perf/sizedcall, host 1; callgrind 8,900,063,492 to 6,900,062,767
instructions).

Update (2026-10-14, decision 0226): B13's list objects meet the bar
once arm64 generated code calls obj.xo directly (no C level) and its
common cases make no call; a new caller of a large function can undo
an inlining elsewhere (gotchas/arm64-inline-few-sites-new-callers.md).

Seen again (2026-10-15, the zero-c perf sweep): `mutex.held_add`
(std/native/llrt/mutex.xo) built XO-F004's fault message inline in its
scan loop. A call inside a loop is not covered by shrink wrapping, so
every Mutex.with saved nine registers. Moving the message into
`held_fault`, and adding a call-free fast path (no Mutex held yet,
room for one) that calls `held_add_slow` otherwise, took ctx's `mutex`
workload on arm64 from 1.121G to 1.000G instructions. `held_del`'s
single-entry fast path took it to 0.972G (main: 0.934G).

Seen again (2026-10-16, the heap profile, decision 0238): obj.xo `hfree`
with `if hk != 0 { hfree_prof(h, p, hk); return }` before its
`alloc.free_mt` saved five registers on every free, single threaded
ones too: a unit call followed by `return` is not emitted as a tail
call, and once the call was the function's last statement the small
`hfree_prof` was inlined back, leaving its own call (the hook through
rt.call_c2) mid function. bench/perf/alloc tasks took 1.061 times the
instructions with the profile off. Fix: the rare call last, and the
helper kept out of line with a call of itself on a path never taken
(1.026, the two instructions of the check itself).

Seen again (2026-10-16, the heap profile's second design): a call (a
tail call through rt.heap_grow) in alloc.xo alloc_fast's counting
branch, taken only while counting, gave obj.xo rl_new_n and rs_new_n,
which inline alloc_fast, a frame on every call (bench/perf/alloc small
1.014 with the profile off): shrink wrapping did not keep it to that
branch. alloc_fast stays without a call (a due sample returns 0 and the
slow path samples).
