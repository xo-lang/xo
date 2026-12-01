# LLVM code keeps no frame records: a frame-pointer walk stops at the first Xo frame

Status: Observed 2026-11-24 (task #842)

## Symptom

The native deadlock report named the parked main task's location on the
arm64 backend (`main blocked in scope end at main.xo:8`) but not on the
LLVM backend (`main blocked in scope end for task 2`), and the fault line
lost its ` at LOC`.

## Cause

The report read the location by following frame pointers from the frame
record the runtime saved at the park (C_PARK_FP, a function built with
`"frame-pointer"="all"`, decision 0233). The first return address is in
an llrt wrapper (std code, skipped); the next frame pointer is the
caller's, and LLVM builds the program's functions without frame
pointers, so the chain is garbage past the first record. The arm64
backend keeps a frame record in every function, so the walk worked there.

## Fix

Fall back to the unwind tables from that first record: unwind.frame_walk
(llrt/unwind.xo) sets pc = [fp + 8], fp = [fp], sp = fp + 16 and walks
by DWARF CFI, as fiber_walk does from a switch frame. dump.xo fp_loc
tries the chain first, then frame_walk. Any new walk that starts from a
saved frame pointer must do the same on LLVM.

## Second trap: where the frame record sits (Observed 2026-11-24, the gate on linux/arm64)

The first version of frame_walk took `fp + 16` for the caller's stack
pointer. That holds on darwin, where the frame record is at the top of
every frame, and the darwin goldens passed; clang's linux/arm64 frames
keep the record below the other saved registers, so the unwind rule of
the record's caller got a wrong stack pointer and the walk found nothing
(the linux LLVM report had no location: staleref failed on deadlock_real,
test_deadlock and test_runner). Fix: the park sites also keep a return
address in the parking function (ctx.xo C_PARK_PC, `ret_pc()`), and off
darwin the walk starts in that function, whose own unwind rule gives the
caller's stack pointer from the frame pointer. On darwin the walk still
starts at the record's caller: the parking function's entry can be a
DWARF mode one, which the compact step does not take (the walk stopped
after one frame when it started there). A check on one platform says
nothing about the other: run a walk change on both.


## Third trap: a stripped build has no line table (Observed 2026-11-30, task #1056)

The locations come from dwline (the dSYM on darwin, the ELF's DWARF on
linux), which an LLVM build without debug information (`-s`, plain
`--release`) does not have: deadlock_real printed the report without its
`at main.xo:8` positions, and TestDebugInfoSameOutputLLVM (stripped output
must be want.txt) failed in the first full llvm run after #842 (the full
tier was paused, and gates select only goldens whose IR changed). The
test now accepts want.txt with exactly the line-table positions removed
(deadlockNoLines; `spawned at` is compiled in and must stay), and the spec
says so. A report detail read from the line table needs that rule too.
