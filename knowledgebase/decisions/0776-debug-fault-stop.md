# 0776: xo debug stops at an uncaught fault's raise

Status: Accepted (owner, 2026-12-01 9:46pm, xw decision #568; Xo Lang 2, task #245)

## Context

The owner's v0.51.1 Windows evaluation
(`~/xo-lead/notes/lead/eval-v0.51.1/v0.51.1-windows.md`) found that a
fault under `xo debug` printed its traceback and exited with status 70:
the session had no stop, so no frame or variable to look at. Decision
0253 gives the debugger its stops (breakpoint, step, exception), but a
Xo fault is not a hardware exception: the runtime raises it
(std/native/llrt cabi.xo `fault_raise_cur`, which every checked
operation's fault and every re-raise goes through), unwinds it single
phase (`unwind.raise` lands at the first frame's pad, cleanup or catch)
and, when no `task.isolate` catches it, ends in fault.xo `exit`.

By the time `exit` runs, each frame's cleanup pad has already run and
released its locals, so a stop there shows the frames but no variables
(`p n` was `<optimized out>` in the first version of this change).

## Decision

1. Every live session plants a trap of its own at the entries of
   `cabi.fault_raise_cur` and `fault.exit` (found by name in the DWARF
   functions; none in a program without debug information).
2. At the raise, before any unwinding, the session stops ("stopped at a
   fault: MESSAGE at FILE:LINE:COL", JSON stop `"fault"` with `message`
   and `location`, DAP `stopped` with reason `exception`) and selects the
   innermost frame outside the runtime. Variables there are read from
   the fault stub's saved registers (dwvars.xo `DvStub`).
3. It runs past the raise without a stop when:
   - the message argument is 0 (a re-raise from `fault_continue`, already
     reported when first raised), or
   - a frame on the stack is in a function that calls `xo_x_fault_take`
     directly (task.isolate's landing pad, the runtime's only catch;
     compiler/ssa conc.xo). The scan is arm64 `bl` or x86_64 `call
     rel32` to that symbol, kept per function.
4. `fault.exit` stops only a fault the raise trap did not report (a
   fallback, reading the message and location from the context record);
   after a reported raise it runs past, so `continue` prints the
   traceback and exits with status 70 as before.

## Consequences

- A fault is inspectable under the debugger with the faulting function's
  variables, on every target the debugger runs on.
- The catch test is by code, not by the unwinder's tables: an isolate
  catch reached through a call the scan does not see (an indirect call
  to `fault_take`, a backend that calls it through a stub) would stop as
  uncaught; `continue` then goes on as without the debugger.
- A program with many caught faults pays one trap and a stack walk per
  raise under the debugger (none without it).
- Arguments are read with Xo's own convention (arm64 x0 to x4; x86_64
  rdi, rsi, rdx, rcx, r8 on every OS, compiler/arm64 x86emit.xo).

## Alternatives

- Stop only at `fault.exit` (the first version): no variables, since the
  cleanup pads ran.
- Two phase unwinding in the runtime (search, then cleanup) so the
  debugger asks the unwinder whether a catch exists: a runtime change
  with a cost on every fault, for the debugger alone.
- A runtime flag the debugger sets so the raise traps itself: needs a
  runtime change and a protocol between them; the trap needs neither.
