# 0815: format specs with a base, sign or zero padding on UInt64

Status: Accepted (2026-12-12; lead and xo-ai-2, xw decision #860 and
lead message #712; xo-lang-1, task #2093). Extends decision 0617 A
(format specs) and decision 0410 (the integer width methods).
Implemented in std/prelude.xo and std/native/prelude.xo
(`UInt64.to_str_width`, `uint64_to_str_width`) and compiler/check/expr.xo
(check_spec). Test: internal/llvm/testdata/golden/uint64_format_specs
(Go's fmt output on every line; does not build at the base).

## Context

Decision 0617 A gives interpolation format specs,
`[[fill]align][+][0][width][.prec][type]`, lowered to the decision 0410
methods. An integer type other than `Int` takes a base (`x`, `X`, `o`,
`b`), a sign (`+`) or zero padding (`0`) through `Int(x)`, and `UInt64`
is refused there with `XO0180` ("a base, sign or zero padding formats an
Int; `UInt64` may not fit one", compiler/check/expr.xo check_spec),
since `Int(x)` faults for 2^63 and up.

So `"${pa:x}"` on a `UInt64` physical address, page table entry, hash or
register value, the common case for hex output, does not compile. visor
(xo-ai-2's hypervisor) prints guest physical addresses and page table
entries with bit 63 set (the NX bit) and writes a helper for each. A
width without a base already works on `UInt64` (`${u:>20}` pads its
text, SPEC_INT_TEXT).

Go formats `uint64` with every integer verb: `%x`, `%016x`, `%o`, `%b`,
`%+d` (`+18446744073709551615`) and `%020d`.

## Decision

- `UInt64` takes every integer spec `Int` takes: a base (`x`, `X`, `o`,
  `b`, `d`), `+`, `0` and a width, with Go's `fmt` output for `uint64`:
  `"${u:x}"` for the largest `UInt64` is `"ffffffffffffffff"`, `"${u:016x}"` of
  `0x80000000_00001000` is `"8000000000001000"`, `"${u:+}"` is
  `"+18446744073709551615"`.
- A new prelude method, the unsigned twin of decision 0410's:
  `fn (u: UInt64) to_str_width(width: Int, base: Int = 10, zero: Bool =
  false, plus: Bool = false) -> Str`, the same parameters and padding
  rules as `Int.to_str_width` (a negative width left justifies; `base`
  2 to 36, else a fault as Int's), its digits those of the full unsigned
  value. A spec on `UInt64` lowers to it: the checker gives a
  `UInt64` Int's spec kind (SPEC_INT, compiler/parser/fmtspec.xo), whose
  lowering calls `to_str_width` on the value itself, so no conversion
  and no new kind; on every backend (wasm included: the method is plain
  Xo in the prelude).
- `UInt8`, `UInt16` and `UInt32` keep the `Int(x)` path (they always
  fit, and its output is the same).
- The `XO0180` message for a base on `UInt64` goes; `XO0180` keeps its
  meaning for the specs no integer takes (a precision, `f`, `s`). Its
  toolchain 10.6 row drops "a base on `UInt64`".

## Consequences

- `"${pa:x}"`, `"${pte:016x}"` and `"${h:b}"` compile for any `UInt64`;
  visor's hex helpers can go.
- Code that formats a `UInt64` with `to_bits()` or `Int(u)` first keeps
  working and prints what it printed before (`Int(u)` still faults past
  2^63 - 1; `to_bits()` still prints the signed value).
- One prelude method more (spec/std.md, the prelude table); a
  std/changes/prelude.md entry and a CHANGELOG line ship with it.
- Tests: a golden program printing the largest `UInt64`, `1 << 63`, 0 and a
  small value with `x`, `X`, `o`, `b`, `d`, `+`, `016x`, `<20` and
  `>20`, compared with Go's fmt output (internal/goref) on arm64, LLVM,
  x86-64 and wasm; the `XO0180` errorcheck case for `UInt64` becomes a
  precision misfit (test/errorcheck/interp_spec_misfit).

## Alternatives

- **Keep the refusal and document `to_bits()`**: `${u.to_bits():x}`
  prints a negative number for bit 63 set (`-7ffffffffffff000`), wrong
  for addresses. Rejected: it is the case that prompted the task.
- **Lower a power-of-two base through `to_bits()` and mask the sign**:
  covers `x`, `o`, `b` but not `d` with `+` or `0`, and makes two paths
  where one method does all. Rejected.
- **A general `fmt` style function** (`u.format("%016x")`): a second
  formatting language beside specs (decision 0617 chose specs).
  Rejected.
- **Widen to an `Int128` for the conversion**: Xo has no 128-bit integer
  type. Not available.
