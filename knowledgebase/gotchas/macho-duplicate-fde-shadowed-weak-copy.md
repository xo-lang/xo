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
