# 0814: aggregate parameters past the argument registers by reference

Status: Accepted (2026-12-12; xo-lang-1, task #2073; a compiler
performance change within decisions 0151 and 0153, which it narrows).
Implemented in compiler/arm64/byref.xo (`by_ref_of`, `var_by_ref`,
`VAR_BY_REF_WORDS`, `VAR_BY_REF_WORDS_X86`). Test:
test/codegen/byrefsmall (arm64 and x86-64 patterns; both fail at the
base).

## Context

Decisions 0151 and 0153 pass a struct or enum parameter of a direct call
by reference from 256 bytes (32 words, `ssa.WIDE_MIN`), the size LLVM
used, not one measured for the native backends. A smaller one went as
its words: the first in the argument registers, the rest in stack
slots, and a `var` one came back as result words. A `var` aggregate past
8 words already went by reference (2026-11-15, xml.Dec.getc). A read
only one from 9 to 31 words did not, and x86-64 has 6 integer argument
registers, not 8.

std/regexp's `add` (task #2067) takes the compiled program, a 13 word
struct it only reads, and calls itself: on x86-64 each recursive call
copied 8 of its words from the caller's stack arguments to the callee's
(movdqu pairs) and the callee spilled the 6 register words at entry, in
a 408 byte frame.

## Decision

- A struct or enum parameter of a direct call with more words than the
  target's integer argument registers (8 on arm64, 6 on x86-64) is
  passed by reference, read only or `var`, as decision 0151 passes a
  wide one: the callee reads the fields it uses from memory and passes
  the same address on; a caller passes a read only parameter of its own
  in place, or stores the value to its frame. An exported function
  keeps the plain convention below the wide size, as before.
- Wide values (`ssa.WIDE_MIN`) are unchanged: what lives in memory,
  reads in place and returns through memory stays at 256 bytes.

## Consequences

- linux/amd64 instructions (callgrind, bench/perf, identical output):
  regexp replace_all 1928.6M to 1770.8M (-8.2%), find_all -5.1%,
  captures -3.1%, match -2.0%, compile -1.0%; template render -4.9%;
  asn1 parse -3.7%; toml decode -1.8%; url query -0.7%; htmlparse parse
  -0.2%; csv, cbor decode, htmlparse render, toml encode flat; cbor
  encode +0.4%.
- linux/arm64 (host 1, `xo bench --ab`): regexp replace_all 0.713 (70.86
  to 50.56 ms); xo's stage 2 self build wall 0.983, cpu 0.990, within
  noise (a loaded host: 6 of 6 rounds at load 7.7 to 8.2).
- The convention changes only between functions of one program (direct
  calls); exports, entries, closures and functions used as values keep
  theirs, as under 0151.

## Alternatives

- **Lower `ssa.WIDE_MIN`**: moves what lives in memory, the in place
  reads and sret too, for every backend including LLVM's measure; a far
  larger change for the same gain at calls.
- **Copy elision only for self recursive calls passing a parameter on
  unchanged**: fixes regexp's add but not a caller passing a 7 to 31
  word value it holds (template, asn1).
- **x86-64 only**: arm64 regexp replace_all gains 29% too, and its self
  build shows no loss.
