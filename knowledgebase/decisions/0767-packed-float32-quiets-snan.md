# 0767: Packed Float32 memory quiets a signaling NaN

Status: Accepted (the owner, 2026-11-23, xw ask #349 answered A, lead
decision #352; task #788)

## Context

std/region's fuzz harness (task #788, seed 2 case 2055) read a file's
bytes through `view[Float32]` and compared each element's `to_bits` with
the bytes: one element was a signaling NaN (exponent all ones, quiet bit
clear), and the read gave it back with the quiet bit set. Every load from
packed `Float32` memory (`View.at`, `for x in view`, a `List[Float32]`
index, `NumBuf`) widens the 4 bytes to the backends' register value with
the CPU's convert (fcvt on arm64, cvtss2sd or fpext on x86_64 and LLVM),
and that convert quiets a signaling NaN. A scalar `Float32` keeps its
bits since task #143 (from_bits and to_bits reinterpret).

spec/core.md promised that conversions and from_bits/to_bits keep a
payload on every target, and std.md said the opposite for to_bits on the
native backends; neither described packed memory.

## Decision

Spec the CPU's behavior. Packed `Float32` memory is converted by the CPU:
a signaling NaN stored there comes back quiet (quiet bit set, sign and
the rest of the payload kept); every other value keeps its exact bits.
Code that needs a signaling NaN's bits reads them as `UInt32`
(`View[UInt32]`, `region.f32_le`, a scalar's `to_bits`). No code
generation change.

## Consequences

- spec/core.md (the float NaN paragraph) and spec/std.md (`Float32.to_bits`)
  say so.
- std/region's fuzz reference (internal/stdtest/regionfuzz_test.go
  rgQuiet) quiets a signaling NaN for `view[Float32]` reads; float16's fuzz
  compares lists up to the quiet bit by this rule, not as a bug.
- Loads stay one instruction; a bit-exact store and load would need an
  integer move and a separate widen on every packed read.

## Addendum (2026-11-23, Xo Lang 1)

The golden internal/llvm/testdata/golden/f32_snan_quiet (salvaged from
task #795) checks the rule on arm64 and LLVM. On wasm the run keeps
every bit (its want_wasm.txt): the wasm backend holds a `Float32` as an
f32 and loads and stores it with f32.load and f32.store, which keep a
NaN's bits, so there is no convert to quiet it. The spec says so; the
rule above is the widening backends' behavior, still with no code
generation change.

## Addendum (2026-11-24, Xo Lang 1, task #835)

A scalar's `to_bits` keeps its rule (the bits are exact, a signaling NaN's
too) and is now fast: a value that is not a NaN goes through the CPU's
narrowing convert (`rt.f32_narrow_bits`: arm64 `fcvt` then `fmov w, s`,
x86-64 `cvtsd2ss` then `movd`, LLVM `fptrunc` and `bitcast`, wasm
`f32.demote_f64` and `i32.reinterpret_f32`), which is exact for every such
value; only a NaN takes prelude's software narrowing (`float32_nan_bits`),
which keeps the payload and the signaling bit. The golden
f32_to_bits_edges checks it against an integer reference.

## Alternatives

- Keep the bits through packed memory (task #795's compiler fix): every
  packed Float32 load becomes an integer load plus a reinterpret and
  widen in software or a payload-preserving sequence, on every backend,
  for a value model weights and files almost never hold.
- Leave it unspecified: the spec and std.md disagreed, and fuzz harnesses
  could not state a reference.
