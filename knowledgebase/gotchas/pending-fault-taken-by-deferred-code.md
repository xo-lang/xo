# Deferred code that looks for a fault of its own found the one unwinding

Status: Observed and fixed (2026-12-26).

## Symptom

A fault disappears: the function that faulted returns a zero, and the
program ends with exit 0. Before that, a `task.isolate` in deferred code
reports a fault the isolated code never raised:

    defer { os.stdio.println(attempt(5)) }   // attempt: task.isolate of 10 / n
    fault("the original fault")              // printed: caught the original fault

Every backend did this. On WebAssembly a second way: a fault of a scope's
task, in a function called from deferred code, was lost when the function
has deferred code that makes a runtime call.

## Cause

One context has one fault record and one unwinding flag. Whatever asks
"did the code I called fault?" by reading them (task.isolate's landing,
the entry function of a constant, a scope's close, `Mutex.with`) gets yes
in deferred code that runs because of a fault, whatever its own code did.

On WebAssembly `$prop` says that a fault is passing through frames, and
every call tests it. `$scope_close` replaced the body's fault by the
task's through `$fault_rethrow`, which sets `$prop`, in code that is
already the function's cleanup and does not test it there. The next call,
in the function's `defer`, returned at once.

## Fix

The pending fault is put aside while such code runs and put back after
(`fault.hide` and `fault.unhide` in std/native/llrt/fault.xo,
`$fault_hide` and `$fault_unhide` in compiler/wasm/rt.xo):

- a program with tasks: the shield of deferred code does it
  (`shield_begin`, `shield_end`, `shield_abort`);
- a program without tasks has no shields (`b.conc` is false in
  compiler/ssa): `task.isolate` puts a shield around its call. A new
  runtime export would do too, but then this xo cannot build the std
  before it, which the gate's darwin step does;
- a constant's first read: `const_once` does it around the initializer.

When the code faulted meanwhile, its fault goes on and the one put aside
is dropped, or kept as the report's first (core 3.5).

New runtime code that catches faults, or reads the fault record after a
call, needs the same. WAT that raises in cleanup code clears `$prop`.

Goldens fault_defer_isolate (no tasks) and fault_defer_isolate_tasks;
found by internal/progen faults (scripts/progen-props.sh, kind faults).
