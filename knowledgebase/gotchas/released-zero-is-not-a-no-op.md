# A released zero is not a no-op: a List's drop reads its count at 0

Status: Observed and fixed 2026-12-26

## Symptom

A program ended with SIGSEGV at address 0 in `drop List[...]`, under
`obj.rc_defer`, when a `var self` method called through an interface value
faulted (an overflow, an index, a contract, `fault`) and the value held a
list, a string or a map. `task.isolate` did not catch the fault, and an
uncaught one was reported with a crash of its own. arm64, amd64 and riscv64
(one backend) and LLVM, debug and release. On wasm it was a trap in `rc_dec`:
the slot was not even zeroed there, so the value was released twice.

## Cause

The thunk of a `var self` slot moves the value out of the interface
value's environment (`CapTake`), runs the method, and puts the result back
(`CapPut`). While the method runs the slot held zero, "a released zero is a
no-op" said compiler/ssa/ir.xo. A fault in between releases the environment,
and its drop function releases the slot: a drop function takes a valid
value, and a List's reads its count at address 0. (An empty List is a
pointer to a static object, not zero.)

## Fix

`CapTake` makes the environment's drop word `xo_x_obj_rc_free`, which frees
the environment alone, and keeps the drop word in the slot; `CapPut` puts it
back (wasm: `$free`'s table index in the environment's second word). The
release needs no check of its own. Golden iface_var_fault.

## How it was missed

No generated program raised a runtime fault under a method called through an
interface: progen.Cleanup's faults come from plain functions, and its model
took any runtime message for the same. progen.Faults raises every kind of
fault under calls, closures, mutexes, loops, tasks, interface methods and
recursion, and checks each message.
