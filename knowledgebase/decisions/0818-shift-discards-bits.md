# 0818: a shift on a sized integer discards the bits shifted out

Status: Accepted 2026-12-12 for the unsigned sized types (lead and
xo-ai-2, xw decision #768); extended to the signed sized types by ds-1 in
0be897ec47, accepted by the lead and xo-ai-2 on 2026-12-13 (xw decision
#873). Task #2101, ds-1. Amends spec/core.md 2.1 (the sized integer
rows) and compiler/ssa/show.xo (`sized_op`). Test:
internal/llvm/testdata/golden/shift_discards_bits.

## Context

`UInt32(0x8000_0000) << 1` faulted `integer overflow: 2147483648 << 1
does not fit UInt32`. The lowering shifted the 64-bit word and then
faulted when the result left the type's range (`out_of(res, t)`), and for
`UInt64` it detected lost bits by rotating back and comparing. Shift
counts already had their own fault, `shift amount N out of range for T`.
spec/core.md 2.1 said only `Sized unsigned integers. Overflow faults.`;
shifts were named nowhere else.

Go's rule, which the other numeric rules follow: the count must be at
least 0 and under the width, and the bits shifted out are discarded, so
`uint32(0x80000000) << 1` is 0 and `int8(0x40) << 1` is -128. visor
(xo-ai-2) hit the fault writing CIDR masks and flag arithmetic and had to
widen to `UInt64` and mask.

## Decision

For `<<` on the sized integer types, shift the word and keep the type's
low width bits, discarding the rest; a signed type sign extends them. The
shift count fault stays: a count below 0 or at or above the width faults
with the message it had. `>>` is unchanged (it cannot overflow). The
checked `+ - * / %` and the conversions keep their faults; `Int` and
`Float` arithmetic is unchanged.

## Consequences

- Code that faulted now returns a value: `UInt8(0x80) << 1` is 0,
  `UInt32(0x8000_0000) << 1` is 0, `UInt32(0xFFFF_FFFF) << 8` is
  `0xFFFF_FF00`, `Int8(0x40) << 1` is -128, `UInt64(1 << 63) << 1` is 0.
- A count of the width or more still faults: `UInt8(1) << 8` is
  `shift amount 8 out of range for UInt8`.
- No std code or test relied on the fault (searched for the message and
  for shift tests before the change).
- The arm64 and LLVM instruction sequences for a sized `<<` gain a mask
  (unsigned) or a shift pair (signed) where the range test was; the
  typeops codegen matrix names the new cells.

## Alternatives

- Keep the fault and add `wrapping_shl`/`wrapping_shr` methods to the
  sized types: no semantic change, but the sized types have no instance
  methods today, so it is a larger surface for the same visor fix.
- Keep the fault and document it: rejects Go's rule and leaves the
  widening dance in visor.
