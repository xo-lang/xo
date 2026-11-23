# 0761: xo vet XO0923, Int arithmetic on decoded values without a bound

Status: Accepted (xo-4c, 2026-11-23, task #803: the lead's std lint survey
item 8; a check inside the existing `xo vet`, no language change)

## Context

Int arithmetic faults on overflow (spec/core.md section 8). A decoder
that adds, subtracts, multiplies or shifts a number it read from a file or
a packet, without comparing it with a limit first, stops the whole program
on a hostile input instead of returning an error. Task #788's reviews
found this class in new std parsers (gguf and safetensors: lengths,
alignments and shapes near Int's range), each fixed by hand after a fuzz
or a review read. The survey of 2026-11-23 (item 8) asked for a check
that finds the class before a fuzz does.

## Decision

`xo vet` reports XO0923 (warning) for a `+`, `-`, `*` or `<<` (or
`+=`, `-=`, `*=`, `<<=`) of type Int that can reach 64 bits when an
operand is decoded from input and the function never bounds it.

- Decoded: a byte of a Bytes or region.Region local (8 bits; an index on
  a constant table is not), a call named `get_`/`read_` with `_le`/`_be`
  and u16/i16, u32/i32 or u64/i64 (16, 32, 64 bits), the varint readers
  (`varint`, `uvarint`, `read_varint`, `get_uvarint` and the like: 64).
- Widths flow through locals (by variable, a fixpoint of at most 4
  rounds), conversions (`Int()`, `UInt64()`, `from_bits`, `to_bits`),
  `.0` of a tuple, and the operators: `+` and `-` one bit more, `*` the
  sum, `<<` by a literal or a narrow count, `>>` and `/` by a literal take
  bits off, `&` the narrower side, `%` the divisor's width, `x.min(y)` the
  narrower. `wrapping_*` is never reported.
- Bounded: a variable compared (`<`, `<=`, `>`, `>=`, through `&&`, `||`,
  `!`, parentheses and `Int(x)`) with anything but the literal 0 in an
  `if` condition of the function.
- One diagnostic per line; `// xo:allow XO0923 REASON` on the line or the
  one above keeps it (vet's existing allow rule).
- TestStdChecks runs `xo vet` over std, std/native and std/native/llrt
  and fails on any XO0923, so std stays free of the class.

The first run over std (2026-11-23) gave 15 hits once these rules were in
place:

- 1 real fault: std/native/archive.xo, a zip64 end record whose directory
  size and offset pass Int together faulted the zip reader (Go's int64
  wraps and its check refuses the archive). Fixed with Go's arithmetic,
  test "unzip of a zip64 end record whose directory size and offset pass
  Int together is an error, not a fault".
- 1 unused function with the fault: std/native/llrt/flate.xo get_u64
  (`<<` faults where its comment said the value goes negative), removed.
- 3 false positives the rules then closed: a division by a literal, and
  two zip64 lines the fix rewrote.
- 10 sites bounded where the check cannot see (a count fixed by a match,
  an accumulator loop's condition, a mask), each annotated with its
  reason.

## Consequences

- A new std decoder gets the check at its first push through stdchecks.
- The check is per function and syntactic: a bound in a caller, or a
  loop condition on another variable, needs an annotation. It stays
  silent on values it cannot trace (fields, parameters, calls it does not
  know), so it finds the plain cases, not all of them; fuzz stays the
  evidence (decision 0616).
- User programs get the warning from `xo vet` too.

## Alternatives

- checked_* required on every operation in std: too many sites where the
  bound is plain.
- A dataflow analysis across functions: more precise, much more code in
  vet; per function plus annotations first, revisited if annotations pile
  up.
- Fuzz alone: it found the gguf and safetensors faults, but after the
  code landed and only for inputs its corpus reaches.
