# x86_64 debugger: locals cut short, and a caught fault stopping on Windows

Observed and fixed 2026-12-01 (task #245, Xo Lang 2).

## Symptom

`xo debug` tests that pass on arm64 failed on x86_64:

- TestDebugFloatLocals (linux/amd64, windows/amd64): `p z` at the line
  that reads `z` said `<optimized out>`.
- TestDebugStr (linux/amd64, windows/amd64; already failing on main):
  `heap = Str{obj: 0x..., len: <optimized out>}`.
- TestDebugFaultCaught (windows/amd64 only): a fault caught by
  `task.isolate` stopped the program as uncaught (ADR 0776).

## Cause

- x86_64 tied operands (compiler/arm64/x86.xo) are a parallel move into
  the destination, then the two address op in place. The destination's
  live range starts at the move, which has the op's pc, so its DWARF
  range began before the op computed it; a source whose last use is the
  move had its range end before the op that still reads it.
- x86_64 has five callee saved registers, so regalloc keeps more values
  in a caller saved register stored and loaded around a call (`csave`).
  dwvars ended every caller saved range at a call.
- On Windows, task.isolate's pad calls the internal `cabi.fault_take`
  (COFF `xo_f_cabi_2efault__take`) directly, not the export
  `xo_x_fault_take`, so the debugger's catch scan found no call.

## Fix

compiler/arm64/dwvars.xo: `dv_ties` moves a tied definition's start
after the op and a tied source's end past it; a value in a register a
call saves is described in the register to the return, its slot over the
loads, then the register again. compiler/debug/live.xo scans calls to
both `cabi.fault_take` and `xo_x_fault_take`.

## Avoid

Run the TestDebug* suite on linux/amd64 (`amd64-run.sh REV NAME script
scripts/go-test-host.sh ./cmd/xo '^TestDebug'`) and Windows
(`win-debug-run.sh NAME`) for a debugger or DWARF change, not only on
arm64: the x86 register file and Windows symbol layout differ.
