# A call added to cabi.xo fault_raise_cur breaks arm64's fault unwind

Status: Observed 2026-12-13 (task #2144)

Symptom: with one extra call in `cabi.xo fault_raise_cur` (a read of the
context's cancellation node, `tasks.node_canceled_of(c)`, its result
even unused), an arm64 program whose task faults crashed after the task
unwound: `fatal error: SIGBUS` in `budget.resume` (tasks.xo run_claimed),
storing to an address inside the program's text (the `saved` context it
restores was a code address); the crash report faulted too. The llvm
backend ran the same program correctly.

Cause (task #2145): the linker, not the code. A build after an llrt edit
in a warm tree links std's cached object (all weak, the old
`fault_raise_cur`) with the program part (`_ptext`), which compiles the
edited std functions from source. The weak copy loses by name, but its
FDE stays and its pc_begin resolves to the winner's address, so that
address has two FDEs. The extra call made the new copy save x19..x26
while the old FDE says x19..x25 with x25 where the new code keeps x26;
`compiler/macho/unwind.xo fde_offsets` took the first FDE (the stale
one), and the unwind restored x25 from x26's slot and left x26
unrestored, so `run_claimed`'s `saved` context became a return address.
Plain builds on main are not hit: std's copy wins and its own FDE comes
first. Diagnosed with lldb and `dwarfdump --eh-frame`; see
[macho-duplicate-fde-shadowed-weak-copy.md](macho-duplicate-fde-shadowed-weak-copy.md).

Fix or workaround: keep `fault_raise_cur` as it is. Work done at raise
time goes before the raise, in `fault.xo fire` (an ordinary frame that
calls the raise through a pointer); task #2144's flag
(`C_FAULT_AFTER_CANCEL`) is set there. Task #2145's linker fix (the
FDE from the object that holds the code wins) removes the trap.
