# A moved frame's unwind rules were given at a block that was not written

Observed and fixed 2026-12-23 (progen.Checked seed 6 on amd64, found by
`scripts/progen-props.sh`; v0.65.2 and v0.65.3 have it).

## Symptom

A linux or darwin amd64 program ends with exit 70 on a fault that
`task.isolate` should catch. The traceback stops at the faulting function.
`xo dev bisect-pass --backend=amd64` named `x86_const_imm`, which only made
the function small enough for shrink wrapping.

## Cause

A shrink wrapped function lays out its blocks without the frame first and
gives the unwind rules once, at the first block with the frame (`g.pro`,
`compiler/arm64/shrink.xo`). `reached_order()` leaves out blocks that only
jump. When the first framed block was one, no `.cfi_def_cfa` was written, and
the unwinder read the caller from the wrong place in every framed block and
fault stub. In v0.65.2, 2 of the 22,848 functions of compiler/xo on amd64
(`lexer.parse_hex32`, `dbgwin.unsuspend`), none on arm64, whose emitter had
the same code.

## Fix

Both emitters take the first framed block of those they write
(`first_framed`, `emit.xo`), and give the rules before the fault stubs when
there is none. Golden: `fault_past_moved_frame`. To check a program: a
function in `xo asm` output that pushes a frame has a `.cfi_def_cfa`.
