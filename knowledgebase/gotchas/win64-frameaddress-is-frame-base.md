# Win64: a frame address is the frame base, not a frame record

Status: Observed (2026-12-02, task #1142)

## Symptom

On windows/amd64 (LLVM), a deadlock fault and the blocked list named no
source position for a wait outside a fiber: "test blocked in receive on a
channel that no task can send on" where every other target prints
"... at main.xo:45". `TestNoGCTests/native` (cmd/xo) failed only there.

## Cause

`llvm.frameaddress` (the C_PARK_FP that tasks.xo park_mark records) is the
frame base on Win64: the stack pointer after the prologue. The frame
register is set at an offset from it (`leaq 0x30(%rsp), %rbp` in
`x.pool.scope_join`), the offset UNWIND_INFO names. The words at fp and
fp + 8 are spill slots, not a saved rbp and a return address, so a frame
record walk from fp (dump.xo fp_loc, unwind.xo frame_walk) reads nothing
useful; frame_walk returned 0 on Windows.

## Fix

unwind.xo win_park_walk: a CONTEXT with Rip = the park pc (C_PARK_PC),
Rsp = fp and the frame register = fp + 16 times UNWIND_INFO's frame
offset, then win_walk (.pdata and RtlVirtualUnwind) from there. dump.xo
fp_loc skips its frame record walk on windows/amd64 and uses that walk.
windows/arm64's x29 is a frame record as elsewhere.
