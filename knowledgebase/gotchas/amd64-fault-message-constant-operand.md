# An overflow message on amd64 named the wrong left operand

Observed and fixed 2026-12-23 (progen.Checked seeds 60 and 110 on amd64).

## Symptom

`3 + 9223372036854775807` faulted as it must, but the message said
`9223372036854775807 + 9223372036854775807 does not fit Int`. Only the text
was wrong.

## Cause

`x86_const_imm` (`compiler/arm64/x86.xo`) makes a constant fault argument an
immediate, but went past one that is not in the instruction's uses. The
operand tied to the result is not (`x86_untie_recovered`: the stub gets it
back from the result). The pass had made the tie's copy an immediate too, so
the constant's register was free before the add, went to the other operand,
and the stub read that.

## Fix

Every constant fault argument becomes an immediate, listed or not. Golden:
`fault_constant_operand`.
