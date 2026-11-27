# A landing pad read a register that was saved around the faulting call

Status: Observed (2026-11-26, task #1022; fixed the same day)

## Symptom

`xo test` of a module died with SIGSEGV in `drop Result[Bytes, Str]`, called from a test at a line whose only
work was `r ?? e => fault(e)`. Only on the native backends (LLVM clean), only in a test build (the same code
as a program, even under `task.isolate`, ran), and it went away when any one of five optional passes was off
(inline, ranges, thread_const, call_saves, cold_saves) or when the callee's last expression was written
another way.

## Cause

A landing pad is entered by the unwinder with the callee saved registers of the faulting point and nothing
else (decision 0085), so what a pad reads must be in a slot or a callee saved register. The allocator has two
ways to keep a value in a caller saved register across a call by storing it before and loading it after, and
the load never runs when the call faults:

- call_saves (task #381) refuses a value the call's pad reads (`pad_live`), but it asked the bit of the
  group's leader, and the coalescing of move partners carried `no_caller` to the leader and not `pad_live`. A
  pad-read value merged into another value's group was saved around the call. The repro's shape (an error arm
  as the callee's last expression, inlined, its join threaded by thread_const) makes such a group.
- cold call saves (2026-10-21) store every caller saved value around a call of a runtime slow path and never
  asked about the pad. A slow path that faults (a failed slice check) inside a function with a cleanup is
  that case; it was found by the new check in xo's own runtime (cgroupcpu.unescape), not by a crash.

## Fix

`pad_live` is carried to the leader; what a cold call's pad reads takes no caller saved register at all
(`no_caller`, as for a faulting instruction's pad), while the other values across the cold call keep their
cold saves; and after every allocation the allocator checks each call with a pad: a value live into the pad
and across the call in a caller saved register fails the build (`g.fail`, with the function's IR) instead of
being emitted. A value the call itself defines (its result) is not live across it and is allowed.

## How it was found, for the next one

- The crash report's frames named the drop and the test line; the passes were turned off one at a time
  (`XO_PASSES=-name`, all of them: the list an unknown name prints).
- Small modules did not crash until the second test was kept: cut from the module that crashes, not up from
  nothing.
- `xo dev dump ssa --test --stage=rc --fn=test.1` showed the pad's `release` of the Result; the test binary
  (`<user cache>/xo/testbin/run/`), disassembled around the report's `lr`, showed `str x12; bl fault_raise;
  ldr x12` and the pad passing x12 to the drop.
- A crash that needs several passes on is often one fault in a later stage that the passes only expose.
