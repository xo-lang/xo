# amd64 fault message: the operand's register held a later value

Status: Observed (2026-12-27)

## Symptom

On amd64, `v -= xs[v]` in a loop faulted with `m - m` where v was 0: the
left operand printed was the right one (progen.Checked seed 174896, on
Windows; every amd64 target had it). The fault itself was right, and
arm64, riscv64, LLVM and wasm printed the right operand.

## Cause

x86 makes the result of a checked add, sub or neg in a copy of an
operand. x86_untie_recovered takes that operand out of the instruction's
uses, because the fault stub can rebuild it from the result, so it dies
at the copy. When the copy is coalesced away the operand's register is
the result's, and x86_recover_operand rebuilt it. When the copy stays
(here v also was the index of the load), the register is free after it:
the loaded word took it, and the stub read that.

## Fix

x86_recover_operand also rebuilds an operand the instruction no longer
reads (it is not in `inst.us`), wherever it was. A stub may read a
location only of a register its instruction keeps alive. Golden:
`fault_operand_reused` (run it for amd64: the other backends never failed
it).
