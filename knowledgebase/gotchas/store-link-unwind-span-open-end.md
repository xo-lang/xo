# A fault in a --std-module test never ends after unrelated code moves

Status: Observed (2026-12-04, macOS arm64, task #1438)

Symptom: `xo test --std-module=testing` hung in std/testing_test.xo's
std/task property (case 29, "did not finish within 1m0s"; `xo dump`:
main running). The case is `task.isolate` around `task.semaphore(0)`,
which faults. A sample showed the thread in unwind.xo raise and
lookup_frame, looking up task.semaphore's return address again and
again with the same stack pointer. It needed std's test store: with
`XO_SEPCOMP=0` (the whole program, no store link) or a cache that had
not built the store yet, it passed, so fresh caches hid it until the
background variant build finished. A bisect blamed f95f4f0c76, which
only added a property elsewhere (code moved).

Cause: compiler/macho store.xo uncoalesced_unwind drops a store
object's compact unwind entries for the weak definitions the program
replaced (std's test variant defines every function weak, decision
0596). Each replaced definition's span ran to the next symbol of its
section, and with no next symbol it had no end: every entry at a
higher address in the object went, other sections' too (about 400
functions here). The functions kept their FDEs, but __unwind_info had
no entry for them, so the unwinder used the entry before (here
pool.unlock's frameless one, the return address in LR) and stepped
into the same frame forever. Which entry comes before is layout, so it
worked while that entry was a frame based one.

Fix (2026-12-04): a span ends at its section's end
(store_unwind_test.xo "a replaced weak definition that ends its section
drops only its own compact unwind entry").

How to find it again: `objdump --unwind-info` and `dwarfdump --eh-frame`
on the test binary (copy it from the temporary directory while it
hangs: `ps -o comm= -p PID`); an FDE whose offset no DWARF mode entry
names is a function without an entry.
