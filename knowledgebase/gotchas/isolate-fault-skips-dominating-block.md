# A caught fault leaves a dominating block half run

Status: Observed (2026-12-07, task #1683)

**Symptom.** On the arm64 backend, `Int.MIN % -1` printed an address
instead of 0 (TestCABIDiff/arm64, every run on linux/arm64 hosts 2 and
3, and on the Mac with the same program shape). The LLVM backend was
right. The failing shape: `a / b` inside one `task.isolate`, then
`a % b` inside a second isolate in the same function.

**Cause.** compiler/arm64/isel.xo reuses the quotient of a dividing block
that dominates the remainder's block (task #1578: `x / q` then `x % q`
is one sdiv and an msub). The division's overflow check faults before its
sdiv on the minimum by -1. `task.isolate` catches that fault and the
program goes on into the later block, but the dominator tree has no edge
for a caught fault, so it still says the division ran. The msub read a
register the sdiv never wrote.

**Fix.** A division whose overflow check can fault does not record its
quotient for reuse; a later remainder divides again. Any other reuse of a
value computed after a check that can fault has the same hazard: a
dominating block is not a block that ran to its end when a fault in it
can be caught.

**Test.** internal/llvm/testdata/golden/isolate_div_fault_rem (arm64
TestGoldenRun, llvm TestGolden).
