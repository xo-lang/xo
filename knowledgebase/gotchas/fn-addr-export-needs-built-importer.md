# rt.fn_addr of a cabi export fails to link where no built module imports its marker

Status: Observed (2026-11-22, task #705)

Symptom: the Linux vfork spawn (std/native/llrt, `rt.sys_clone` with
`rt.fn_addr("spawn_child")`) built and passed bench/perf/pty, but golden
signal_notify failed to link: `xo_x_spawn_child is not defined`.
`spawn_child` was a top level function of cabi_proc.xo.

Cause: a `cabi_<feature>.xo` module's exports are built only when a
module whose code is built imports it (compiler/ssa/build.xo,
importer_built). cabi_proc is imported by procspec, which a program
running a command through the prelude's `os.proc.run` alone does not
build; proc.xo, which calls `rt.fn_addr`, is built. The second try, a
marker cabi_spawn.xo importing proc.xo for the child's body, is an
import cycle (XO0604), since proc.xo must import the marker to build it.

Fix: put the export in a marker imported by the module that takes its
address (proc.xo imports cabi_spawn), and move the code both need into
a third module (spawnchild.xo) that the marker and proc.xo import. Check
with a program that reaches the `rt.fn_addr` call through the smallest
importer (here signal_notify), not only the usual benchmark.
