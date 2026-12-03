# A one line driver edit ran every LLVM golden in a gate

Status: Observed (2026-12-03, task #740's gate; fixed by task #1195)

## Symptom

A std module push (std/proctree, task #740) gated with the llvm step,
and the step ran every golden and every internal/llvm test: 5,600 s and
a 24 GB peak on host 3, for a change whose only golden was new. The log
said `llvm goldens: every golden (the change touches internal/llvm's
tests, internal/xotool, compiler/xo or the LLVM debug information)` and
`llvm areas: every test`.

## Cause

The push also added one line to compiler/xo/wasmskip.xo (xo test's list
of std modules a WASI run skips). gate.sh's llvm_touch_all,
golden-std-deps.py, ir_inputs_changed and gate-areas.txt's `@driver`
treated any compiler/xo path as "what builds and links every golden",
including driver files and _test.xo files no golden's build reaches.
Separately, a golden that is new on the branch has no base IR line, so a
scope of only new goldens built the merge base's xo and IR for nothing.

## Fix

scripts/golden-unreached.txt lists the driver files no golden's build or
run reaches (checked with `xo refs`); gate.sh's drop_unreached and
golden-std-deps.py leave them and _test.xo files out, and `@driver`'s
regex matches neither (scripts/lead/gate_llvm_touch_test.sh checks the
lists agree). A golden the base lacks runs by its directory alone. When
a std push needs a driver line, check `llvm goldens:` in the gate log;
if a driver file reached only from xo test or another non-build
subcommand forces "every golden", add it to golden-unreached.txt.
