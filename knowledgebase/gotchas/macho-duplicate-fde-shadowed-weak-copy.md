# A shadowed weak copy's FDE can describe the copy that shadows it

Status: Observed (2026-12-13, task #2145)

## Symptom

A darwin/arm64 build after a std edit (or an `--std-module` test build)
crashed with SIGBUS while raising a fault: the unwinder restored the wrong
registers for a std function compiled from source over the std store's
copy.

## Cause

Such builds compile the edited std modules and their importers from
source as strong definitions over the store's all-weak copies (task #299).
The losing weak copy's code stays in `__text` and keeps its FDE, whose
pc begin is an extern relocation: it resolves by name to the winning copy
in `_ptext`. That address then has two FDEs, and the first one
(`fde_offsets` took the first) may be the store copy's, whose rules belong
to different code. On origin/main a sample of 177 LLVM goldens had 114
programs with duplicate FDE starts and 22 with differing rules; the one
inspected (log_error) picked the right FDE by luck of order.

## Fix

`fde_offsets` (compiler/macho/unwind.xo) takes the FDE of the object whose
code is at the address, and fails the link when two FDEs with different
rules both come from other objects. `unwind_info` gives every compact
entry of one address the code owner's entry. Tests:
compiler/macho/fde_dup_test.xo.

## Follow-up: FDEs of dead code (Observed 2026-12-16, task #2302)

Symptom: std's facts build (`xo dev stdobj`, conc=0) failed at 01008574a1
with "two FDEs with different rules for the function at 2140 (no symbol at
or below it)", and the darwin gate step with it. Cause: dead code removal
drops an FDE only when its pc begin names a function's own symbol
(strip.xo `eh_live`); one that points into an atom stays, and when the
atom is dead its pc is the offset alone, an address no code is at. A std
edit moved two such FDEs, with different rules, onto one offset. Fix:
`fde_offsets` skips the check when no code is at the address (no unwind
can use either FDE).

## Root cause fixed (2026-12-16, task #2373)

`eh_live` (compiler/macho/strip.xo) now decides an FDE by the liveness of
the atom of the symbol its pc begin names, at any offset, as the ELF
linker's `eh_live` (elfstrip.xo) already did: the pc resolves through that
symbol (`sym_addr`, 0 for a stripped atom), so a dead atom's FDE never
names code. Test: "dead code removal drops the FDE of a dead function that
points into its atom" in compiler/macho/fde_dup_test.xo (two FDEs in the
output before, one after). The `own < 0` skip in `fde_offsets` stays for
x86_64 objects, whose `__eh_frame` is never rewritten (dead functions'
FDEs point to 0); two differing FDEs of live code still fail the link.
