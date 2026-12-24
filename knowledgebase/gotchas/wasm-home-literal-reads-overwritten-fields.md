# A struct literal built in its own variable's memory read new fields (wasm)

Observed and fixed 2026-12-23 (progen.Aggregate seed 1520159, wasm only;
since v0.49.0, 23034b6f07).

## Symptom

A program prints a wrong field on wasm and the right one natively, with
every pass off too. A wide struct variable is updated by a call that takes
it by `var`, then set to a literal that reads its old fields.

## Cause

A literal that defines a local home's value is stored field by field into
the home's block (`add_local_homes` in compiler/wasm/home.xo), and the
field reads it uses load where they are used. It must not be a root when an
argument is a field of a value of the home's type. The check followed the
field reads to their last base and compared only that base's type. The
`var` result of a call is a field of the call's tuple, so the walk ended at
the tuple and passed over the struct.

## Fix

`reads_part_of` compares the type of every value on the walk. Golden:
`struct_literal_reads_var_result`. When a check follows field reads down,
ask what it passes through, not only where it ends.
