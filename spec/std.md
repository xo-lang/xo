# Xo standard library and prelude

Status: draft 0.71 (2026-12-31; the same draft number as `spec/core.md`, decision 0089)
Companion to `spec/core.md`.

Signatures are written in Xo syntax. `[var]` before a receiver means the method
mutates and needs a `var` binding (core 3.4). Effects are listed with `uses`.
Everything here joins the compatibility promise with the first frozen
edition, named at 1.0 (core 13); until then the only edition is `preview`
(decision 0155), which may still change.

The Go backend (std/rt) was removed in 0.56 (decision 0746 stage 4,
2026-11-23). What this document says about it, std/rt or
`std/go_compiled.txt` (deleted in 0.56 with go_optional.txt and
go_proto_free.txt) records how a module was built before then, not a
backend a program can choose now.

In 0.68 (ADR 0842 Stage B, 2026-12-28), 17 Tier-2 packages were migrated out of
`std/` into independent first-party modules under `github.com/xo-lang/x/<pkg>`:
`amqp` (+ `amqptest` -> `x/amqp`), `gguf` (`x/gguf`), `grpc` (+ `grpchealth`,
`grpcreflect` -> `x/grpc`), `otlp` (`x/otlp`), `protobuf` (+ `protodesc`,
`protojson`, `protoparse`, `prototext`, `protowire`, `protowkt` ->
`x/protobuf`), `safetensors` (`x/safetensors`), `ui` (`x/ui`), and `yaml`
(`x/yaml`). `derive Proto` and `derive Yaml` now target
`github.com/xo-lang/x/protobuf` and `github.com/xo-lang/x/yaml`.

In 0.70 (ADR 0842 Wave 2 Stage B, 2026-12-30), 45 additional non-core packages
were migrated out of `std/` into 25 first-party modules under
`github.com/xo-lang/x/<pkg>`: `asn1`, `charset` (`x/asn1`); `backoff`
(`x/backoff`); `brotli` (`x/brotli`); `cbor` (`x/cbor`); `deque`, `heap`
(`x/collections`); `cron` (`x/cron`); `bcrypt`, `hpke`, `otp` (`x/crypto`);
`csv` (`x/csv`); `adler32`, `base32`, `crc64`, `fnv`, `maphash` (`x/hash`);
`html`, `htmlent`, `htmlparse`, `htmltok` (`x/html`); `cookiejar`, `httpproxy`,
`idna`, `norm`, `publicsuffix` (`x/httpext`); `gif`, `image`, `jpeg`, `png`
(`x/image`); `jwt` (`x/jwt`); `mail`, `smtp` (`x/mail`); `migrate`
(`x/migrate`); `ndarray` (`x/ndarray`); `quant` (`x/quant`); `rate` (`x/rate`);
`sse` (`x/sse`); `tabwriter` (`x/tabwriter`); `template` (`x/template`);
`timego` (`x/timego`); `toml` (`x/toml`); `websocket` (`x/websocket`); `xml`,
`xmlcodec` (`x/xml`). `derive Xml`, `derive Cbor`, and `derive Asn1` now target
`github.com/xo-lang/x/{xml,cbor,asn1}`, static shape checking recognizes
`github.com/xo-lang/x/ndarray`, and `std/tls` ECH retains a private HPKE
implementation in `std/native/llrt/hpke.xo`.

## 0. Conventions

- **Capabilities and fakes are handles.** Copying a `Net`, `Fs`, `Clock`, ...
  or a test fake shares the same underlying resource. They can be captured in
  closures and stored in structs.
- **Every error type implements `Display`.** So any std error converts to
  `Error` at a `?` site.
- **Every error type returned by a blocking operation has a `Canceled`
  variant** (core 7.2).
- Functions that cannot fail have no `!`. Lookups that may miss return `T?`.
- Braces are literal in plain strings (interpolation is `${x}`), so route
  patterns are ordinary strings: `"GET /users/{id}"`.
- Fields of std structs are `pub`: they can be read and the structs can be
  constructed (useful for testing pure functions).
- **Outside text is valid UTF-8** (decision 0259). Every std API that makes a
  `Str` from bytes it read keeps `Str` valid UTF-8: each byte of an invalid
  sequence becomes U+FFFD (as a decoder counts it, one per byte). That covers
  `Fs.read_text`, `File.read_line`, file names (`read_dir`, `glob`,
  `read_link`, `cwd_path`), `Stdio.read_line`, `read_all`, `lines`,
  `Child.read_line`, `Env.get`, `vars`, `args`, `program`, `home`, CLI values,
  archive entry names, HTTP header names and values (requests and responses),
  and JSON strings. URL parts keep the byte instead, as a percent escape:
  `Request.path`, `url.path`, `url.host`, and query keys and values (a request
  for `/a/\x82` has the path `/a/%82`, and a query escape that decodes to an
  invalid byte stays escaped). `Bytes.to_str()` and `Response.text()` return
  None instead; the exact bytes stay available where an API returns `Bytes`
  (`Fs.read`, `Response.body`, `Request.body`).

---

## 1. Prelude interfaces

Available everywhere without `use`.

```
interface Display { fn display(self) -> Str }
interface Error   { fn display(self) -> Str }   // any Display type is an Error
interface Debug   { fn debug(self) -> Str }     // implemented for every type
```

`Eq`, `Hash`, and `Ord` are builtin interfaces with no user written methods.
`Eq` and `Hash` are automatic when all fields implement them (handles and
function values never do, so a value holding one is not comparable: core
2.9, decision 0112); `Ord` comes from
`derive Ord` (field order, then variant order; a newtype's value's order,
core 2.8, decision 0390). Builtin scalar types, `Str`,
`Duration`, and `Time` are `Ord`. `Float` is `Ord` with a total order in which
NaN sorts after every other value (all NaNs are equal in the order) and
`-0.0` and `0.0` are equal: `-Inf < ... < -0.0 = 0.0 < ... < +Inf < NaN`
(decision 0053). This order drives `<`, `<=`, `>`, `>=` on Float (core
2.1), `sort` and `sort_by` (stable, so `-0.0` and `0.0` keep their input
order and NaNs end up last), derived `Ord` on types with Float fields,
`T: Ord` generic code, and `min`, `max`, `clamp`. `==` on Float is IEEE
(NaN differs from itself), not this order.

`Int`, the sized integers, `Float`, `Bool`, `Rune`, `Str`, `Duration`, `Time`,
and every std error type implement `Display`, and so does every type with
`derive Display`: `e.display()` is callable on each of them (the same text
as `"${e}"`), as well as through a `T: Display` bound or an `Error` value.
`List[T]`, `Map[K, V]` and `Set[T]` do when every type argument does, with their Debug text (`[1, 2]`, `{"a": 1}`, `#{"x"}`; decision 0525). `Bytes` does not (use `to_str()`). `Json` is implemented by `derive Json` and by
builtin types (section 5). `SqlRow` is implemented only by `derive SqlRow`
(section 10.4).

Every `Ord` type has `a.min(b)`, `a.max(b)`, `a.clamp(lo, hi)`. `a.min(b)`
is `b` when `b < a` and otherwise `a`; `a.max(b)` is `b` when `b > a` and
otherwise `a`: on a tie the receiver is kept (`(-0.0).min(0.0)` is
`-0.0`, `(0.0).min(-0.0)` is `0.0`). Under the Float order `x.min(NaN)` is
`x` and `x.max(NaN)` is NaN. `a.clamp(lo, hi)` is `a.max(lo).min(hi)`.

When a value is passed where an interface type is expected (for example a
`Map[Str, Debug]` literal), it is converted to that interface implicitly
(core 2.10).

---

## 2. Prelude methods on builtin types

### 2.1 Numbers

```
Int.max: Int                         // 9223372036854775807, a type constant (no parentheses)
Int.min: Int                         // -9223372036854775808
Int8.max: Int8 ... Int64.min: Int64  // every sized type's bounds, each of its own type
UInt8.max: UInt8 ... UInt64.max: UInt64, UInt8.min ... UInt64.min (0)
Int.parse(s: Str) -> Int?
Int.parse_base(s: Str, base: Int) -> Int?   // base 2 to 36, or 0 for 0b, 0o, 0x, 0 prefixes and _ separators
Float.parse(s: Str) -> Float?
Bool.parse(s: Str) -> Bool?                 // 1 t T TRUE true True, 0 f F FALSE false False
Int(x: Float) -> Int                 // truncates toward zero; faults on NaN or out of range
Float(x: Int) -> Float
Int32(x: Int) -> Int32               // faults out of range; same for every sized type
Int32.try(x: Int) -> Int32?
Int8.wrapping_from(x: Int) -> Int8       // Go's conversion T(x): the low bits kept, sign extended for a signed T, no fault;
                                         // also Int16, Int32, UInt8, UInt16, UInt32 (Int8.wrapping_from(300) is 44, UInt8.wrapping_from(-1) is 255)
UInt64.from_bits(b: Int) -> UInt64       // the same 64 bits (Go's uint64(x)): -1 is 2^64 - 1; UInt64.wrapping_from(x) is the same
fn (u: UInt64) to_bits() -> Int          // the same 64 bits back (Go's int64(u)): 2^63 and up are negative
fn (u: UInt64) to_str_width(width: Int, base: Int = 10, zero: Bool = false, plus: Bool = false) -> Str  // Int.to_str_width's padding, the whole unsigned value (Go's %x, %016x, %+d on a uint64); format specs on a UInt64 use it (decision 0815)
Int(r: Rune) -> Int                  // the code point; every integer type (core 2.1)
Rune(n: Int) -> Rune                 // faults unless n is a Unicode scalar value
Rune.try(n: Int) -> Rune?

fn (n: Int) abs() -> Int
fn (n: Int) pow(e: Int) -> Int
fn (n: Int) wrapping_add(m: Int) -> Int      // also wrapping_sub, wrapping_mul
fn (n: Int) wrapping_shl(k: Int) -> Int      // k mod 64, the bits shifted out dropped
fn (n: Int) shr_logical(k: Int) -> Int       // the 64 bits shifted right by k mod 64, zeros in (`>>` keeps the sign)
fn (n: Int) rotate_right(k: Int) -> Int      // also rotate_right32: the low 32 bits by k mod 32, zero extended
fn (n: Int) swap_bytes() -> Int              // the 8 bytes reversed
fn (n: Int) reverse_bits() -> Int            // the 64 bits reversed (Go's bits.Reverse64)
fn (n: Int) div_wide_unsigned(lo: Int, y: Int) -> (Int, Int)   // Go's bits.Div64: (n, lo) / y as unsigned words, quotient and remainder; a fault for y 0 or y <= n
fn (n: Int) mul_hi_unsigned(m: Int) -> Int   // the high word of the 128 bit product as unsigned words
fn (n: Int) lt_unsigned(m: Int) -> Bool      // also le_unsigned: compared as unsigned 64 bit words
fn (n: Int) saturating_add(m: Int) -> Int    // also saturating_sub, saturating_mul
fn (n: Int) checked_add(m: Int) -> Int?      // also checked_sub, checked_mul, checked_div
fn (n: Int) to_str_base(base: Int) -> Str    // base 2 to 36, lower case digits
fn (n: Int) to_str_width(width: Int, base: Int = 10, zero: Bool = false, plus: Bool = false) -> Str  // Go's %8d, %08d, %-8d, %+d, %x (decision 0410)
fn (n: Int) leading_zeros() -> Int           // also trailing_zeros, ones_count: math/bits on the word

fn (f: Float) floor() -> Float               // also ceil, round, trunc, abs, sqrt
fn (f: Float) to_fixed(prec: Int, width: Int = 0, zero: Bool = false, plus: Bool = false) -> Str  // strconv.FormatFloat 'f'; also to_exp ('e'), to_general ('g'); prec below 0 is the shortest (decision 0410)
fn (f: Float) is_nan() -> Bool               // also is_inf
fn (f: Float) exp() -> Float                 // also exp2, expm1, log, log2, log10, log1p, sin, cos, tan,
                                             // asin, acos, atan, sinh, cosh, tanh, cbrt, acosh, asinh,
                                             // atanh, erf, erfc, erfinv, erfcinv, gamma, round_to_even
fn (f: Float) lgamma() -> (Float, Int)       // Go's Lgamma: ln|Gamma(f)| and Gamma(f)'s sign
fn (f: Float) modf() -> (Float, Float)       // Go's Modf: integer part and fraction, both with f's sign
fn (f: Float) signbit() -> Bool              // Go's Signbit: true for -0.0
fn (f: Float) next_after(y: Float) -> Float  // Go's Nextafter
fn (f: Float) remainder(y: Float) -> Float   // Go's Remainder: IEEE 754, the quotient rounded to even
fn (f: Float) pow(y: Float) -> Float
fn (f: Float) atan2(x: Float) -> Float       // Go's Atan2(f, x)
fn (f: Float) hypot(y: Float) -> Float
fn (f: Float) mod(y: Float) -> Float         // Go's Mod: the remainder with the sign of f
fn (f: Float) copysign(sign: Float) -> Float // Go's Copysign
fn (f: Float) frexp() -> (Float, Int)        // Go's Frexp: frac in [0.5, 1) and exp, f == frac * 2^exp
fn (f: Float) ldexp(exp: Int) -> Float       // Go's Ldexp: f * 2^exp (an exp near Int.max or Int.min as Go's int wraps)
fn (f: Float) to_bits() -> Int               // the IEEE 754 bits; Float.from_bits(b) back
fn (f: Float32) to_bits() -> UInt32          // the binary32 bits (Go's Float32bits); Float32.from_bits(b: UInt32) back (Float32frombits).
                                             // keeps a signaling NaN's bits; one loaded from packed Float32 memory (List, View, NumBuf) comes back quiet (core.md, decision 0767)
```

Int's word methods (decision 0260) treat an `Int` as a 64 bit word for
hashes, checksums, and protocol and crypto code: none faults, and the
native backends compile each to its instruction (a shift, `ror`, `rev`,
`umulh`, an unsigned compare), not a call.

`Int.parse(s)` is Go's `strconv.ParseInt(s, 10, 64)` and `Float.parse(s)`
is `strconv.ParseFloat(s, 64)`, None where they return an error: decimal
and hexadecimal (`0x1.8p1`) text, underscores between digits (`1_000`),
`inf`, `infinity` (either sign), and `nan`, any case; None when the
value is out of range. The text of a Float (interpolation, Display,
Debug) is the shortest that reads back the same value
(`strconv.FormatFloat(f, 'g', -1, 64)`) with `.0` added to whole
numbers: `1.0`, `0.1`, `1e+21`, `-0.0`, `+Inf`, `NaN`.

`Int.parse_base`, `to_str_base`, and `Bool.parse` are Go's `ParseInt(s,
base, 64)`, `FormatInt`, and `ParseBool` (decision 0287), None where Go
returns an error; a base outside 0 and 2 to 36 faults (Go panics for
FormatInt). Float's math functions (decision 0287) are Go's math package
on every backend, bit for bit and on every architecture: Go's portable
algorithms (exp.go, log.go, sin.go, ...) with every operation rounded,
the same in a native build and on the Go backend (which runs a copy of
them with each product rounded, not Go's package: Go fuses
multiply-adds on arm64 and runs other assembly algorithms on amd64).
Every Float operation in Xo rounds, on every backend: no backend fuses a
multiply and an add (golden float_no_fma). A fused multiply-add is asked
for by name: `x.fma(y, z)` is `x * y + z` computed exactly and rounded
once (IEEE 754 fusedMultiplyAdd, Go's `math.FMA`), the same bits on every
backend (decision 0385, golden float_fma). Special values are Go's:
`(-1.0).log()` is NaN, `(0.0).log()` is -Inf, `x.pow(0.0)` is 1.0.
`Float.parse("inf")` gives infinity.

Float's type constants (decision 0592), as the integer bounds below:
`Float.inf` (positive infinity; `-Float.inf` is negative), `Float.nan` (a
NaN, unequal to every Float, itself too: test with `is_nan`), `Float.pi`,
`Float.e`, `Float.ln2`, `Float.ln10`, `Float.log2e`, `Float.log10e`,
`Float.sqrt2`, `Float.max` (the largest finite Float), `Float.min`
(`-Float.max`) and `Float.smallest_nonzero` (the smallest positive
subnormal), Go's math.Inf(1), NaN(), Pi, E, Ln2, Ln10, Log2E, Log10E,
Sqrt2, MaxFloat64 and SmallestNonzeroFloat64. `Float32.max` and `Float32.smallest_nonzero` are
Go's MaxFloat32 and SmallestNonzeroFloat32, as Float32 values.

The integer bounds `Int.max`, `Int.min`, `Int8.max` ... `UInt64.max` are
type constants (decision 0587): written without parentheses, constant
expressions (usable in a `const`, a pattern, a range), each of its own
type. They are not the Ord methods: `a.max(b)` is still the larger of two
values, and `Int.max(a, b)` is XO0407 naming `a.max(b)`. `-Int.min`
overflows and faults, as any Int arithmetic does. The prelude declares
them as constants documented `@static Int.max` (core 4.6), so the
constants' own names (`INT_MAX`) are not in scope.

A conversion is a call on the type name, `Float(n)`, not an associated
function: there is no `Float.from(n)`. XO0601 for an unknown associated
function of a numeric type called with one numeric argument (`Float.from(n)`,
`Int.from(x)`, `Int64.new(n)`) carries the note `convert with Float(x)` and,
as its first fix, the edit to `Float(n)`.

### 2.2 Str, Rune, Bytes

`Str` is UTF-8. `+` concatenates `Str` and `Bytes`. `Bytes` holds any bytes;
build one piece by piece with `BytesBuilder` (2.7), whose appends are
amortized O(1) where `out = out + more` copies `out` each time.

```
fn (s: Str) len() -> Int                     // bytes
fn (s: Str) rune_count() -> Int
fn (s: Str) is_empty() -> Bool
fn (s: Str) contains(sub: Str) -> Bool
fn (s: Str) starts_with(p: Str) -> Bool
fn (s: Str) ends_with(p: Str) -> Bool
fn (s: Str) equal_fold(other: Str) -> Bool   // Unicode simple case folding (strings.EqualFold), not only ASCII
fn (s: Str) find(sub: Str) -> Int?           // byte offset
fn (s: Str) rfind(sub: Str) -> Int?          // the last sub's byte offset (strings.LastIndex); Some(s.len()) for ""
fn (s: Str) count(sub: Str) -> Int           // non-overlapping copies (strings.Count); rune_count() + 1 for ""
fn (s: Str) find_any(chars: Str) -> Int?     // the first rune of chars (strings.IndexAny); None for "" and no match
fn (s: Str) rfind_any(chars: Str) -> Int?    // the last rune of chars (strings.LastIndexAny)
fn (s: Str) contains_any(chars: Str) -> Bool // strings.ContainsAny
fn (s: Str) contains_rune(r: Rune) -> Bool   // strings.ContainsRune; an invalid byte of s reads as U+FFFD
fn (s: Str) find_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx   // the first rune f accepts (strings.IndexFunc)
fn (s: Str) rfind_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx  // the last one (strings.LastIndexFunc)
fn (s: Str) contains_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bool ! E uses fx     // whether one exists (strings.ContainsFunc)
// a predicate is a closure (`s.trim_where(fn(r) { r.is_space() })`), a named function or a bound
// method value; an unbound reference such as `Rune.is_space` is no value (XO0601)
fn (s: Str) cut(sep: Str) -> (Str, Str)?     // before and after the first sep (strings.Cut); None when absent
fn (s: Str) cut_prefix(prefix: Str) -> Str?  // the rest after a prefix (strings.CutPrefix); None when absent
fn (s: Str) cut_suffix(suffix: Str) -> Str?   // s up to a suffix (strings.CutSuffix); None when absent
fn (s: Str) split(sep: Str) -> List[Str]
fn (s: Str) split_n(sep: Str, n: Int) -> List[Str]  // at most n pieces, the unsplit rest in the last (strings.SplitN); n below 0 is split, 0 is no piece
fn (s: Str) split_after(sep: Str) -> List[Str]      // like split, each piece keeping its separator (strings.SplitAfter)
fn (s: Str) split_after_n(sep: Str, n: Int) -> List[Str] // strings.SplitAfterN
fn (s: Str) fields() -> List[Str]            // runs of non-white-space text (strings.Fields, unicode.IsSpace)
fn (s: Str) split_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> List[Str] ! E uses fx // the runs f rejects (strings.FieldsFunc); views of s like split
fn (s: Str) lines() -> List[Str]             // splits on \n, strips \r
fn (s: Str) trim() -> Str                    // also trim_start, trim_end
fn (s: Str) trim_prefix(p: Str) -> Str       // also trim_suffix
fn (s: Str) trim_chars(chars: Str) -> Str    // also trim_start_chars, trim_end_chars (strings.Trim, TrimLeft, TrimRight)
fn (s: Str) trim_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Str ! E uses fx       // strings.TrimFunc; also trim_start_where, trim_end_where
// split, split_n, split_after, split_after_n, fields, split_where, lines, trim, trim_start, trim_end, trim_chars,
// trim_start_chars, trim_end_chars, trim_where, trim_start_where, trim_end_where, trim_prefix and trim_suffix
// return views of s on native targets (O(1) per piece, no copy; a piece keeps s alive), as slices do (core 3.6)
fn (s: Str) to_lower() -> Str                // also to_upper (Unicode aware)
fn (s: Str) to_title() -> Str                // strings.ToTitle: Rune.to_title on each rune
fn (s: Str) map_runes[E, fx: Effects](f: fn(Rune) -> Rune? ! E uses fx) -> Str ! E uses fx        // strings.Map; None drops the rune, and s itself when nothing changes
fn (s: Str) expand[E, fx: Effects](f: fn(Str) -> Str ! E uses fx) -> Str ! E uses fx   // os.Expand: $name and ${name} replaced by f(name)
fn (s: Str) replace(old: Str, new: Str) -> Str
fn (s: Str) replace_n(old: Str, new: Str, n: Int) -> Str  // the first n copies (strings.Replace); n below 0 for every one, 0 for none
fn (s: Str) repeat(n: Int) -> Str            // strings.Repeat; empty for 0, a fault below 0
fn (s: Str) pad_left(width: Int, fill: Str = " ") -> Str   // to width runes (a minimum, as Go's %*s); also pad_right, center (decision 0410)
fn (s: Str) clone() -> Str                   // an explicit copy in a buffer of its own (a slice or split piece shares its source on native targets)
fn (s: Str) runes() -> List[Rune]
fn (s: Str) bytes() -> Bytes                 // no copy: s's own bytes (a short inline Str is boxed once), so s.bytes()[i] is byte i in O(1)

fn (b: Bytes) len() -> Int                   // b[i] is the byte at i, a UInt8
fn (b: Bytes) is_empty() -> Bool             // `for x in b` yields each byte (core 3.5)
fn (b: Bytes) to_str() -> Str?               // None if not valid UTF-8
fn (b: Bytes) to_str_lossy() -> Str          // each byte of an invalid sequence U+FFFD (the outside text rule; Go's string([]rune(s)))
fn (b: Bytes) to_valid_utf8(replacement: Str) -> Str  // bytes.ToValidUTF8: each run of invalid bytes becomes one replacement
fn (b: Bytes) to_hex() -> Str                // lowercase
fn (b: Bytes) to_base64() -> Str             // standard encoding, padded
Bytes.from_hex(s: Str) -> Bytes?
Bytes.from_base64(s: Str) -> Bytes?
fn (b: Bytes) rune_count() -> Int            // an invalid byte counts as one rune
fn (b: Bytes) decode_rune(i: Int) -> (Rune, Int)  // the rune at byte i and its size
fn (b: Bytes) quote() -> Str                 // also on Str: a quoted literal
fn (b: Bytes) find(sub: Bytes) -> Int?       // bytes.Index; Some(0) for an empty sub
fn (b: Bytes) rfind(sub: Bytes) -> Int?      // bytes.LastIndex; Some(b.len()) for an empty sub
fn (b: Bytes) contains(sub: Bytes) -> Bool   // bytes.Contains; true for an empty sub
fn (b: Bytes) starts_with(p: Bytes) -> Bool  // bytes.HasPrefix; true for an empty p
fn (b: Bytes) ends_with(p: Bytes) -> Bool    // bytes.HasSuffix; true for an empty p
fn (b: Bytes) count(sub: Bytes) -> Int       // bytes.Count, non-overlapping; the rune count plus one for an empty sub
fn (b: Bytes) find_any(chars: Str) -> Int?   // the first rune of chars (bytes.IndexAny); None for "" and no match
fn (b: Bytes) rfind_any(chars: Str) -> Int?  // the last rune of chars (bytes.LastIndexAny)
fn (b: Bytes) contains_any(chars: Str) -> Bool // bytes.ContainsAny
fn (b: Bytes) contains_rune(r: Rune) -> Bool // bytes.ContainsRune; an invalid byte of b reads as U+FFFD
fn (b: Bytes) find_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx   // the first rune f accepts (bytes.IndexFunc)
fn (b: Bytes) rfind_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx  // the last one (bytes.LastIndexFunc)
fn (b: Bytes) contains_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bool ! E uses fx     // whether one exists (bytes.ContainsFunc)
// a predicate is a closure (`b.split_where(fn(r) { r.is_space() })`), a named function or a bound
// one, as Str's find_where takes it (strings.IndexFunc there)
fn (b: Bytes) split(sep: Bytes) -> List[Bytes]     // bytes.Split; an empty sep splits after each UTF-8 sequence (Go's explode), and an empty b gives no piece
fn (b: Bytes) split_n(sep: Bytes, n: Int) -> List[Bytes]  // at most n pieces, the unsplit rest in the last (bytes.SplitN); n below 0 is split, 0 is no piece
fn (b: Bytes) split_after(sep: Bytes) -> List[Bytes]      // like split, each piece keeping its separator (bytes.SplitAfter)
fn (b: Bytes) split_after_n(sep: Bytes, n: Int) -> List[Bytes] // bytes.SplitAfterN
fn (b: Bytes) cut(sep: Bytes) -> (Bytes, Bytes)?  // before and after the first sep (bytes.Cut); None when absent
fn (b: Bytes) cut_prefix(prefix: Bytes) -> Bytes? // the rest after a prefix (bytes.CutPrefix); None when absent
fn (b: Bytes) cut_suffix(suffix: Bytes) -> Bytes? // b up to a suffix (bytes.CutSuffix); None when absent
fn (b: Bytes) fields() -> List[Bytes]        // runs of non-white-space bytes (bytes.Fields, unicode.IsSpace)
fn (b: Bytes) split_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> List[Bytes] ! E uses fx // the runs f rejects (bytes.FieldsFunc)
fn (b: Bytes) trim() -> Bytes                // white space at both ends (bytes.TrimSpace)
fn (b: Bytes) trim_prefix(p: Bytes) -> Bytes // also trim_suffix (bytes.TrimPrefix, TrimSuffix)
fn (b: Bytes) trim_start_chars(chars: Str) -> Bytes // also trim_end_chars (bytes.TrimLeft, TrimRight)
fn (b: Bytes) trim_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bytes ! E uses fx       // bytes.TrimFunc; also trim_start_where, trim_end_where (TrimLeftFunc, TrimRightFunc)
// split, split_n, split_after, split_after_n, cut, cut_prefix, cut_suffix, fields, split_where, trim,
// trim_prefix, trim_suffix, trim_start_chars, trim_end_chars, trim_where, trim_start_where and trim_end_where return views of b on native
// targets (O(1) per piece, no copy; a piece keeps b alive), as slices do (core 3.6)
fn (b: Bytes) replace(old: Bytes, new: Bytes) -> Bytes  // bytes.ReplaceAll; b itself when nothing changes
fn (b: Bytes) replace_n(old: Bytes, new: Bytes, n: Int) -> Bytes  // the first n copies (bytes.Replace); n below 0 for every one, 0 for none
fn (b: Bytes) to_lower() -> Bytes            // bytes.ToLower; an invalid byte becomes U+FFFD, as Go maps it
fn (b: Bytes) to_upper() -> Bytes            // bytes.ToUpper
fn (b: Bytes) to_title() -> Bytes            // bytes.ToTitle
fn (b: Bytes) runes() -> List[Rune]          // bytes.Runes; each byte of an invalid sequence U+FFFD
fn (b: Bytes) lines() -> List[Bytes]         // as Str.lines (bufio.ScanLines; Go's bytes.Lines keeps the newlines)
fn (static: Bytes) join(parts: List[Bytes], sep: Bytes) -> Bytes   // bytes.Join
fn (b: Bytes) hex_dump() -> Str              // hex.Dump: hexdump -C's layout
fn (b: Bytes) map_runes[E, fx: Effects](f: fn(Rune) -> Rune? ! E uses fx) -> Bytes ! E uses fx      // bytes.Map; None drops the rune, and b itself when nothing changes
fn (b: Bytes) equal_fold(other: Bytes) -> Bool  // bytes.EqualFold, Unicode simple case folding
fn (b: Bytes) repeat(n: Int) -> Bytes        // bytes.Repeat; empty for 0, a fault below 0
fn (b: Bytes) clone() -> Bytes               // an explicit copy in a buffer of its own
fn (b: Bytes) into_builder() -> BytesBuilder // decision 0722: a builder starting with b's bytes, b's buffer when nothing else holds it (2.7)
fn (var b: Bytes) put_le(at: Int, v: Int, n: Int) // decision 0806: v's n (1, 2, 4, 8) low bytes at at, lowest first; in place when b holds its buffer alone, else b gets a copy first (other holders keep their bytes)
fn (var b: Bytes) put_be(at: Int, v: Int, n: Int) // put_le, highest first
fn (var b: Bytes) put(at: Int, data: Bytes)       // data's bytes at at, copy on write as put_le; never grows b
fn (b: Bytes) indexed() -> List[(Int, UInt8)]  // each byte with its offset, as List.indexed
fn (static: Bytes) zeroed(n: Int) -> Bytes   // n zero bytes (make([]byte, n)); a fault for n < 0
fn (static: Bytes) from_list(l: List[UInt8]) -> Bytes // l's elements, copied once (decision 0667)
fn (s: Str) unquote() -> Str?                // Go's Unquote (decision 0287); None when s is not a literal or the text is not UTF-8

fn (r: Rune) is_digit() -> Bool              // also is_letter, is_space
fn (r: Rune) is_upper() -> Bool              // also is_lower, is_title
fn (r: Rune) is_punct() -> Bool              // also is_control, is_graphic, is_mark, is_symbol, is_number
fn (r: Rune) to_lower() -> Rune              // also to_upper, to_title
fn (r: Rune) utf8_len() -> Int               // 1, 2, 3 or 4 bytes (utf8.RuneLen; a Rune is a scalar value, so Go's -1 cannot happen)
fn (r: Rune) is_print() -> Bool              // strconv.IsPrint
fn (r: Rune) quote() -> Str                  // 'a', '\n', '\u2028'
```

Unicode and quoting follow Go's `unicode`, `unicode/utf8`, and `strconv`
packages exactly (decision 0079), so text a Go program prints can be
reproduced:

- `is_letter` is a letter (category L), `is_digit` a decimal digit (Nd),
  `is_space` white space (`\t \n \v \f \r`, space, U+0085, U+00A0, and
  category Zs, plus U+2028 and U+2029), `is_print` `strconv.IsPrint` (a
  letter, mark, number, punctuation, symbol, or the ASCII space).
- The other classes are Go's `IsUpper`, `IsLower` and `IsTitle` (the
  cased letters), and `IsPunct`, `IsControl`, `IsGraphic`, `IsMark`,
  `IsSymbol` and `IsNumber` (the categories P, C, L+M+N+P+S+Zs, M, S and
  N). `to_title` is `unicode.ToTitle`: the upper case of an ASCII letter,
  and the title case of a digraph (`ǅ` for `Ǆ` and `ǆ`).
- `utf8_len` is `utf8.RuneLen` of the rune: 1, 2, 3 or 4 bytes. A `Rune`
  is a Unicode scalar value (core 2.4), so Go's -1 for an invalid rune
  cannot happen; `Rune.try(n)` is `utf8.ValidRune` for an `Int`.
- `decode_rune(i)` reads the UTF-8 sequence at byte `i`: `(U+FFFD, 1)`
  for an invalid or short sequence, `(U+FFFD, 0)` at `i == len()`, and a
  fault when `i` is negative or past the end.
- `r.quote()` is `strconv.QuoteRune`: single quotes, `\'` and `\\`
  escaped, printable runes as they are, `\a \b \f \n \r \t \v`, then
  `\xHH` below U+0080, `\uHHHH`, or `\UHHHHHHHH`.
- `s.quote()` and `b.quote()` are `strconv.Quote`: double quotes, the same
  escapes with `\"` in place of `\'`, and every byte of an invalid UTF-8
  sequence as `\xHH`.

`trim_chars(chars)`, `trim_start_chars(chars)` and `trim_end_chars(chars)`
remove the leading, the trailing, or both kinds of runes of `s` that are
in `chars`, as Go's `strings.Trim`, `TrimLeft` and `TrimRight` do (an
empty `chars` returns `s`); `trim`, `trim_start` and `trim_end` remove
Unicode white space instead. All are views of `s`.

Slicing (`s[a..b]`) is in core 3.6.

### 2.2a View[T], NumBuf[T] and packed numbers

Decision 0754. `Packed` is the bound of the number types with a packed
size: `Int`, the sized integers, `Float`, `Float32`, `Float16` and
`BFloat16` (decision 0755, spec/core.md 2.1). A `View[T]` is a read-only
window of numbers over bytes that are not copied (a mapped file, a
`Bytes`), little endian, at any alignment; it is a value, as `Bytes` is.
A `NumBuf[T]` is its mutable form, move only as `Buf` is.

```xo
fn size_of[T: Packed]() -> Int                       // 2 for Float16, 4 for Float32, 8 for Int
fn (b: Bytes) view[T: Packed]() -> View[T]           // shares b; a fault when b.len() is not a multiple of T's size
fn view_of[T: Packed](xs: List[T]) -> View[T]        // shares the list's elements where a List[T] holds them packed (native targets), else one copy; a later write to the list copies the list, never the view
fn packed_bytes[T: Packed](xs: List[T]) -> Bytes     // the elements' little endian bytes, one copy
fn f32_bytes(xs: List[Float32]) -> Bytes             // and f32_list, i32_bytes, i32_list
fn (v: View[T]) len() -> Int
fn (v: View[T]) at(i: Int) -> T                      // a fault outside the view
fn (v: View[T]) get(i: Int) -> T?
fn (v: View[T]) slice(lo: Int, hi: Int) -> View[T]   // shares the bytes
fn (v: View[T]) to_list() -> List[T]                 // one copy
fn (v: View[T]) as_bytes() -> Bytes                  // shared
fn (v: View[T]) into_buf() -> NumBuf[T]              // v's memory when nothing else holds it, else a copy
fn (v: View[Float32]) dot(w: View[Float32]) -> Float
fn (static: NumBuf[T]) zeroed(n: Int) -> NumBuf[T]
fn (b: NumBuf[T]) len() -> Int
fn (b: NumBuf[T]) at(i: Int) -> T
fn (var b: NumBuf[T]) set(i: Int, x: T)
fn (b: NumBuf[T]) freeze() -> View[T]                // no copy; moves b
struct MutBytes {}                                   // move only; made by a `use c` binding alone (core 4.5)
fn (b: MutBytes) len() -> Int                        // any size (not a Bytes: no 4 GiB bound)
fn (b: MutBytes) slice(at: Int, n: Int) -> MutBytes  // the same memory; a fault outside b
fn (b: MutBytes) load_acquire_u8(at: Int) -> Int     // also _u16, _u32; _u64 -> UInt64 (decision 0817)
fn (b: MutBytes) load_relaxed_u8(at: Int) -> Int     // also _u16, _u32; _u64 -> UInt64
fn (b: MutBytes) store_release_u8(at: Int, v: Int)   // also _u16, _u32; _u64 takes a UInt64
fn (b: MutBytes) store_relaxed_u8(at: Int, v: Int)   // also _u16, _u32; _u64 takes a UInt64
fn (static: MutBytes) fence()                        // a full fence
fn (b: MutBytes) copy_from_mut(src: MutBytes) -> Int  // min of the lengths, from offset 0; overlap allowed (decision 0819)
fn (b: MutBytes) copy_from(src: Bytes) -> Int        // min of the lengths, from offset 0
fn (b: MutBytes) fill(v: Int)                        // every byte v's low 8 bits
fn (static: MutBytes) alloc(n: Int) -> MutBytes      // n zero bytes Xo owns (decision 0821); page aligned from 4096 up, under 4 GiB
fn (b: MutBytes) to_bytes() -> Bytes                 // one copy of the window
fn (b: MutBytes) is_zero() -> Bool                   // every byte 0, a word at a time
fn (b: MutBytes) with_bytes[T, E, fx: Effects](f: fn(Bytes) -> T ! E uses fx) -> T ! E uses fx  // f reads the window as Bytes, no copy (decision 0821 (c))
fn (b: NumBuf[UInt8]) into_mut_bytes() -> MutBytes   // b's memory as a window, no copy; moves b
fn open_direct(fs: Fs, path: Str) -> File ! FsErr uses fs.read   // fs.open; reads bypass the OS file cache (macOS, Linux; decision 0771)
struct ReadReq { file: File, offset: Int, dst: MutBytes }
fn read_ranges(reqs: List[ReadReq]) -> () ! FsErr uses fs.read   // every range in full into its window, concurrently
struct Reads {}                                      // move only: reads started and not waited for
fn start_ranges(reqs: List[ReadReq]) -> Reads uses fs.read
fn (r: Reads) done() -> Bool                         // never blocks
fn (r: Reads) join() -> () ! FsErr                   // waits; ends r
struct WriteReq { file: File, offset: Int, src: MutBytes }
fn write_ranges(reqs: List[WriteReq]) -> () ! FsErr uses fs.write   // every window in full to its file at its offset, concurrently
struct Writes {}                                     // move only: writes started and not waited for
fn start_write_ranges(reqs: List[WriteReq]) -> Writes uses fs.write
fn (w: Writes) done() -> Bool                        // never blocks
fn (w: Writes) join() -> () ! FsErr                  // waits; ends w
fn clone_file(fs: Fs, src: Str, dst: Str) -> () ! FsErr uses fs.write   // dst a copy on write clone of src; never a copy
fn (var b: NumBuf[Float32]) axpy(a: Float32, x: View[Float32])
fn (b: NumBuf[Float32]) dot(w: View[Float32]) -> Float
```

`dot` and `axpy` have a stated order, so every target gives the same
bits and nothing is fused (decisions 0287, 0385). `dot` sums each whole
16 elements in four `Float32` lanes (lane j takes elements j, j + 4,
j + 8, j + 12; then (lane 0 + lane 1) + (lane 2 + lane 3)) and adds the
blocks, then the last elements' `Float32` products, to a `Float` in
order. `axpy` is `b[i] = b[i] + a * x[i]`, each product and sum rounded
to `Float32`. Both fault when the lengths differ, and use SIMD where the
target has it (NEON on arm64, SSE on amd64).

A `MutBytes` (decision 0771) is a writable window over memory the
program does not own: the address and length a C library handed out
through a `use c` binding (a GPU buffer's contents, a shared mapping).
No Xo code makes one from numbers, it is not a `Bytes` and cannot
become one: its uses are its length, a narrower window, being the
destination of a read, and the atomic accesses below.

The atomic accesses (decision 0817; VirtIO rings and other memory
another thread or a device reads at the same time) are each one untorn
little endian access of 1, 2, 4 or 8 bytes at offset `at` of the
window. An acquire load keeps every later load and store of the thread
after it, a release store every earlier one before it, in the compiler
as on the machine; a relaxed one orders nothing. The `u8` to `u32`
loads read zero extended and the stores write the low bits of `v`; the
`u64` forms take and give a `UInt64`. An access outside the window
faults as `slice` does, and one whose address is not a multiple of its
width faults with `XO-F011` (a split access is not atomic; a `u8` is
always aligned). `MutBytes.fence()` is a sequentially consistent fence
(`dmb ish`, `mfence`). They are `ldar`/`stlr` and `ldr`/`str` on arm64,
plain moves on amd64 (an amd64 32 and 64 bit release store is an
`xchg`), and LLVM's `load atomic`/`store atomic`. No `MutBytes` exists
on wasm.

The bulk methods (decision 0819) copy and fill with plain, non-atomic
accesses: `b.copy_from_mut(src)` and `b.copy_from(src)` copy
`min(b.len(), src.len())` bytes from the start of `src` to the start of
`b` and return that count, as Go's `copy` (narrow either side with
`slice` first); `copy_from_mut` is a memmove, so the two windows may
overlap, and `copy_from` a memcpy (a `Bytes` never shares a window's
memory). `b.fill(v)` sets every byte to `v`'s low 8 bits (memset). None
is a cancellation point. Memory another thread or a device reads needs
the 0817 accesses or a fence around them for its order.

Xo-owned windows (decision 0821): `MutBytes.alloc(n)` gives `n` zero
bytes that Xo owns behind a window, and `NumBuf[UInt8].into_mut_bytes()`
a buffer's memory, without a copy (there is no way back to a `NumBuf`).
The memory lives while any window over it does (a `slice` keeps it)
and is freed with the last; a C window owns nothing, as before.
`alloc` aligns a window of 4096 bytes or more to the host's page (16
KiB on darwin/arm64), is under 4 GiB (a `Bytes`'s bound: larger memory
is several windows), and leaves memory fresh from the system
uncommitted until it is touched.
`b.with_bytes(f)` gives `f` the window's own memory as a `Bytes`, with
no copy, and returns `f`'s result. The `Bytes` must not outlive the
call: a function that returns, stores, captures or sends it (or a slice
or `to_str` of it, which are views of the same memory), or passes it to
a function that takes it owned, an interface method or a function value,
is error `XO0210`, in `xo check` and in a build (the rule reads the
program after reference counting). `b.clone()` is a copy that may go
anywhere. Memory another thread writes while `f` runs is read with plain
loads. A C window faults (its memory has no object a `Bytes` can view):
copy it with `to_bytes`. An HTTP body write keeps its bytes until the
connection sends them, so `w.write(b.clone())`.
`b.to_bytes()` copies the window out and `b.is_zero()` tests it, both
with plain accesses like 0819's copies: memory another thread writes
meanwhile gives some mix of old and new bytes, never a fault. On wasm
each faults, as every `MutBytes` call does.

`read_ranges` (decision 0771) reads `dst.len()` bytes at `offset` of
each request's file into its window: in full (a short read is
continued; the file ending first is an error naming the request by its
index), with no order among the requests, all done at return. In a real
run on a native target nothing passes through a `Bytes`: the ranges are
read straight into the windows by as many threads as the machine has
processors (one a request at most), the caller's among them. In a
recorded or replayed run and on wasm each range is read with
`File.read_at`'s reads and copied, as is a file of a test's `MemFs`
(under `xo test` these three functions are the test file system's, as
an `Fs` method is). Two requests whose windows overlap give some mix of
the two.

`open_direct(fs, path)` is `fs.open` for a file whose reads should not
fill the OS file cache: bytes the program keeps its own copy of. On
macOS the descriptor gets `F_NOCACHE`, and `read_ranges` keeps each of
its reads page aligned, which is what makes that flag hold: a range
whose offset, length and window address are all multiples of 16384 is
read straight to its place, any other as the aligned span around it,
8 MiB at a time, into an aligned buffer and copied. On Linux the
descriptor gets `O_DIRECT`, which the system itself holds to block
aligned reads: `read_ranges`' aligned reads satisfy it, and any other
read of such a file (`read`, `read_at`) may be refused with "invalid
argument", as is the open on a file system with no direct reads
(tmpfs). On another system `open_direct` is an error, never a cached
read. In a test world it
opens the test's `MemFs` file as `fs.open` does (there is no cache to
bypass, and the real file system is not reached); for a program's own
`Fs` it is that value's `open`. It is a function because `Fs` is an
interface.

`start_ranges` is `read_ranges` not waited for. The `Reads` it returns
can be kept in a struct; `done()` tells without blocking whether every
request has finished or one has failed, and `join()` waits and gives
`read_ranges`'s result. A `Reads` must be joined: until then its
threads write into the windows, and its memory is freed there. A
blocking `read_ranges` may run while a `Reads` is in flight, on the
same files.

`write_ranges` (task #2225) is `read_ranges` the other way: each
request's `src.len()` bytes are written at its `offset` of its file, in
full (a short write is continued), on the same threads and with nothing
copied through a `Bytes` in a real run on a native target; a recorded or
replayed run, and wasm, write each window through `File.write_at` a
piece at a time. Every file must be open for writing (`create`,
`open_rw`, `create_new`); one opened by `open_append`, a negative
offset or a closed file is an error found before any byte is written.
An error after that names the request, and the other requests may or
may not have been written. Nothing is synced: `File.sync` does that.
`start_write_ranges` and `Writes` are `start_ranges` and `Reads` for
writes: the windows must stay valid and unchanged until `join`.

`clone_file(fs, src, dst)` makes `dst` a copy on write clone of the
file `src`: the two share their data until one is written. `dst` must
not exist (`Exists`); `src` must be a file (`IsDir` for a directory).
macOS clones on APFS (clonefile), Linux on btrfs, xfs and bcachefs
(`FICLONE`), both files on one volume. Anywhere else, and through a
program's own `Fs`, it is an `Io` error that says it cannot clone, and
nothing is left at `dst`; it never copies the bytes (`Fs.copy` does,
cloning on macOS when it can). In a test world it copies the MemFs file.

`read_mapped_at(fs, path, offset, n)` (section 3.1) gives the bytes a
view of a file range is taken over, and `std/region` (section 92) a
file of any size.

### 2.3 List[T]

```
List[T].with_capacity(n: Int) -> List[T]     // empty, room for n elements
fn (xs: List[T]) len() -> Int
fn (xs: List[T]) is_empty() -> Bool
fn (xs: List[T]) get(i: Int) -> T?
fn (xs: List[T]) first() -> T?               // also last
fn (xs: List[T]) contains(x: T) -> Bool      // T: Eq
fn (xs: List[T]) index_of(x: T) -> Int?      // T: Eq
fn (xs: List[T]) indexed() -> List[(Int, T)]
fn (xs: List[T]) map[U](f: fn(T) -> U) -> List[U]
fn (xs: List[T]) filter(f: fn(T) -> Bool) -> List[T]
fn (xs: List[T]) filter_map[U](f: fn(T) -> U?) -> List[U]   // f's Some values, in order
fn (xs: List[T]) fold[A](init: A, f: fn(A, T) -> A) -> A
fn (xs: List[T]) find(f: fn(T) -> Bool) -> T?
fn (xs: List[T]) any(f: fn(T) -> Bool) -> Bool   // also all
fn (xs: List[T]) sort() -> List[T]           // T: Ord, stable
fn (xs: List[T]) sort_by[K: Ord](key: fn(T) -> K) -> List[T]
fn (xs: List[T]) sort_by_desc[K: Ord](key: fn(T) -> K) -> List[T]   // greatest key first, stable
fn (xs: List[T]) sort_with(cmp: fn(T, T) -> Ordering) -> List[T]     // stable (decision 0586)
fn (xs: List[T]) group_by[K: Hash](key: fn(T) -> K) -> List[(K, List[T])]   // keys in first appearance order, each group in input order
fn (xs: List[T]) reverse() -> List[T]
fn (xs: List[T]) clone() -> List[T]          // decision 0592: a buffer of its own (slices.Clone)
List.concat(lists: List[List[T]]) -> List[T] // slices.Concat, sized once
List[T].filled(n: Int, x: T) -> List[T]      // n copies of x (make([]T, n) and a fill, decision 0671); a fault for n < 0
fn (xs: List[T]) binary_search(x: T) -> (Int, Bool) // T Ord, xs sorted: the first index not below x, and whether x is there
fn (xs: List[T]) max() -> T?                 // T Ord; None when empty; the first of equals; a NaN is the result (slices.Max)
fn (xs: List[T]) min() -> T?                 // as max (slices.Min)
fn (xs: List[T]) is_sorted() -> Bool         // slices.IsSorted, by Xo's Ord (a NaN Float last, as sort)
fn (xs: List[T]) is_sorted_by(cmp: fn(T, T) -> Ordering) -> Bool   // slices.IsSortedFunc
fn (xs: List[T]) max_by(cmp: fn(T, T) -> Ordering) -> T?           // slices.MaxFunc: the first greatest; None when empty
fn (xs: List[T]) min_by(cmp: fn(T, T) -> Ordering) -> T?           // slices.MinFunc: the first least
fn (xs: List[T]) binary_search_by(cmp: fn(T) -> Ordering) -> (Int, Bool)   // slices.BinarySearchFunc: cmp compares an element to the target
fn (xs: List[T]) position(f: fn(T) -> Bool) -> Int?               // slices.IndexFunc
fn (xs: List[T]) chunks(n: Int) -> List[List[T]]                  // slices.Chunk; a fault for n < 1
fn (xs: List[T]) dedup() -> List[T]                               // slices.Compact: runs of equal elements once
fn (xs: List[T]) dedup_by(eq: fn(T, T) -> Bool) -> List[T]        // slices.CompactFunc: eq(x, the element before x)
fn (xs: List[T]) repeat(n: Int) -> List[T]                        // slices.Repeat; a fault for n < 0
fn (xs: List[T]) splice(i: Int, j: Int, ys: List[T]) -> List[T]   // slices.Replace on a copy; a fault unless 0 <= i <= j <= len
fn (xs: List[T]) equal_by(ys: List[U], eq: fn(T, U) -> Bool) -> Bool        // slices.EqualFunc
fn (xs: List[T]) compare_by(ys: List[U], cmp: fn(T, U) -> Ordering) -> Ordering   // slices.CompareFunc
fn (xs: List[T]) to_set() -> Set[T]
(0..n).to_list()                             // Range[Int] to List[Int]
fn (xs: List[Str]) join(sep: Str) -> Str
xs + ys                                      // concatenation

fn ([var] xs: List[T]) push(x: T)
fn ([var] xs: List[T]) pop() -> T?           // removes the last element
fn (var xs: List[T]) truncate(n: Int)        // keeps the first n elements and the capacity (Go s[:n]); a fault for n < 0 (decision 0823)
fn (var xs: List[T]) clear()                 // truncate(0): empty, the capacity kept (decision 0823)
fn ([var] xs: List[T]) insert(i: Int, x: T)
fn ([var] xs: List[T]) remove_at(i: Int) -> T
fn (var xs: List[T]) heap_push(x: T)           // T: Ord; a binary min heap in the list (decision 0410)
fn (var xs: List[T]) heap_pop() -> T?           // the least element, None for an empty list
fn (var xs: List[T]) heap_remove(i: Int) -> T   // the element at i; a fault outside the list
fn (var xs: List[T]) heap_fix(i: Int)           // after the element at i changed (set, then fix)
fn (var xs: List[T]) heapify()                  // make any list a heap
fn ([var] xs: List[T]) set(i: Int, x: T)     // also xs[i] = x on a var list
fn (var xs: List[T]) sort_in_place()         // T: Ord, stable, sorts the receiver
fn (var xs: List[T]) sort_in_place_by[K: Ord](key: fn(T) -> K)   // stable
fn (var xs: List[T]) sort_in_place_by_desc[K: Ord](key: fn(T) -> K)
fn (var xs: List[T]) sort_in_place_with(cmp: fn(T, T) -> Ordering)

enum Ordering { Less, Equal, Greater }
a.cmp(b) -> Ordering                         // every Ord type, built in as min and max are
fn (o: Ordering) reverse() -> Ordering
fn (o: Ordering) then(next: Ordering) -> Ordering   // o, or next when o is Equal
```

A comparator sort (decision 0586): `sort_with(cmp)` orders by a function
of two elements returning an `Ordering`, stable like Go's
`slices.SortStableFunc`: equal elements keep their input order, and a
comparator that is not a strict weak order gives some permutation, never a
fault. Its errors and effects propagate as `sort_by`'s do: the first error
stops the sort and is returned, and `sort_in_place_with` leaves the
receiver unchanged then. A multi-key order chains `then`:
`ws.sort_with(fn(a, b) { b.count.cmp(a.count).then(a.name.cmp(b.name)) })`
is count descending, then name ascending. `sort_by_desc(key)` orders by key
from greatest to least, stable, without negating the key (so `Int.min` and
`Str` keys work). `a.cmp(b)` is `Less` when `a < b`, `Greater` when `b < a`,
else `Equal`, in Xo's order for a Float (decision 0053): a NaN is
`Greater` than every other value and `Equal` to every NaN; `cmp` is a method name, so a type's own
`cmp` shadows it as any method does.

`sort` of a `List[Int]` runs Go's pattern-defeating quicksort (the
algorithm of `slices.Sort`), which does not keep equal elements in input
order; equal Ints cannot be told apart, so the result is the stable sort's.
Every other element type, `Float` included (`-0.0` and `0.0` compare
equal), keeps the stable merge.

`sort_in_place` and `sort_in_place_by` order the receiver itself and return
nothing (decision 0374); they are stable exactly like `sort` and `sort_by`. A
list another binding shares is copied first, the way `push` and `set` copy
one, so the other holder keeps its own order; a uniquely owned list is sorted
in its own array with a scratch under one list. A `List[Int]` receiver is
sorted by the same pattern-defeating quicksort as `sort`, in its own array
with no scratch.

A builder whose receiver nothing else holds reuses the receiver's array
(decision 0508): `sort` of a list passed at its last use (a temporary such
as `xs.freeze().sort()`, or a binding not read again) sorts that list's own
array, and `map` of a list of 256 or more elements to its own element type
writes each result over its element. A list another binding holds is copied
first, so results never change, only allocation.

Higher order methods (`map`, `filter`, ...) pass through the callback's effects
and errors through effect variables (core 6.2); `map` with a failing callback
returns `List[U] ! E`.

`truncate(n)` and `clear()` (decision 0823) shorten a list in place and keep
its array, so the pushes that follow fill it again without growing it (Go's
`s = s[:0]`; `xs = []` drops the array). n at or above `len()` changes
nothing; n below 0 faults. A list another binding holds is copied first,
as `push` copies one, so the other holder keeps its elements.

`List[T].with_capacity(n)` (also `List.with_capacity(n)` where the type is
known) is an empty list, equal to `[]`, whose first `n` pushes append
without growing it; `n` below 0 counts as 0. Capacity is not observable
(decision 0170). A new list has room for at least 4 elements, 2 when its
elements are 8 bytes or less, or 1 when they are over 256 bytes (decision
0452's addendum: a list of one connection's state held four);
`with_capacity(n)` with `n` of 1 or more has room for exactly `n`
(decision 0448, 2026-11-12, for elements of 8 bytes or less; every
element size since 2026-12-05, task #1509).

Decision 0595 adds `Rune.max` (U+10FFFF) and `Rune.max_ascii` (U+007F) as
type constants, `r.simple_fold()` (unicode.SimpleFold), `n.bit_len()`
(bits.Len64), and `n.add_carry(m, c)` / `n.sub_borrow(m, b)` returning the
word and the carry or borrow (bits.Add64, bits.Sub64).

### 2.4 Map[K, V] and Set[T]

Insertion ordered. `put` on an existing key keeps its position.
`m.extend(other)` puts every entry of other into m (Go's maps.Copy):
other's value wins, a key m had keeps its position, new keys follow in
other's order. `m.clone()` is a copy with a table of its own (maps.Clone);
assignment already copies a Map, shared until one is written (core 5.1),
so clone only gives the copy its storage at once (decision 0592).

```
fn (m: Map[K, V]) len() -> Int
fn (m: Map[K, V]) is_empty() -> Bool
fn (m: Map[K, V]) get(k: K) -> V?
fn (m: Map[K, V]) get_or_fault(k: K, reason: Str) -> V   // faults with the key and reason when missing
fn (m: Map[K, V]) equal_by(other: Map[K, V2], eq: fn(V, V2) -> Bool) -> Bool   // maps.EqualFunc
fn (m: Map[K, V]) contains(k: K) -> Bool
fn (m: Map[K, V]) keys() -> List[K]
fn (m: Map[K, V]) values() -> List[V]
fn (m: Map[K, V]) entries() -> List[(K, V)]
fn (m: Map[K, V]) filter(f: fn(K, V) -> Bool) -> Map[K, V]
fn (m: Map[K, V]) map[U](f: fn(K, V) -> U) -> Map[K, U]   // every key, in insertion order
fn (m: Map[K, V]) any(f: fn(K, V) -> Bool) -> Bool        // insertion order; stops at the first true
fn (m: Map[K, V]) all(f: fn(K, V) -> Bool) -> Bool        // insertion order; stops at the first false

fn ([var] m: Map[K, V]) put(k: K, v: V)
fn ([var] m: Map[K, V]) remove(k: K) -> V?
fn ([var] m: Map[K, V]) update[R](k: K, init: V, f: fn(var V) -> R) -> R
    // reads k (or init if missing), runs f, stores the result, returns f's value
    // in place of copy-modify-store (`var ids = by.get(n) ?? []; ids.push(i); by[n] = ids`):
    //   by.update(n, [], fn(var ids) { ids.push(i) })   (xo vet XO0532, decision 0266)

fn (s: Set[T]) len() -> Int
fn (s: Set[T]) contains(x: T) -> Bool
fn (s: Set[T]) union(o: Set[T]) -> Set[T]    // also intersect, difference
fn (s: Set[T]) is_subset(o: Set[T]) -> Bool   // every element of s is in o
fn (s: Set[T]) intersects(o: Set[T]) -> Bool  // a shared element; stops at the first, allocates nothing
fn (s: Set[T]) to_list() -> List[T]
fn (s: Set[T]) is_empty() -> Bool
fn (s: Set[T]) any(f: fn(T) -> Bool) -> Bool   // also all
fn (s: Set[T]) filter(f: fn(T) -> Bool) -> Set[T]
fn (s: Set[T]) map[U](f: fn(T) -> U) -> Set[U]
fn ([var] s: Set[T]) add(x: T)
fn ([var] s: Set[T]) remove(x: T) -> Bool
```

A `Set` literal is `#{1, 2, 3}`, and `#{}` is an empty one whose element
type the context gives (`let seen: Set[Str] = #{}`; core 1.6); a list
converts with `to_set()`. `[]` alone is a `List`, not a `Set`.

Iterating a `var` collection while mutating it iterates the value as it was
when the loop started.

### 2.5 Option[T] and Result[T, E]

```
fn (o: T?) is_some() -> Bool                 // also is_none
fn (o: T?) or_err[E](e: E) -> Result[T, E]
fn (o: T?) map[U](f: fn(T) -> U) -> U?
fn (o: T?) and_then[U](f: fn(T) -> U?) -> U?
fn (o: T?) or_fault(msg: Str) -> T           // faults on None
o ?? default                                 // T

fn (r: Result[T, E]) is_ok() -> Bool         // also is_err
fn (r: Result[T, E]) map[U](f: fn(T) -> U) -> Result[U, E]
fn (r: Result[T, E]) map_err[F](f: fn(E) -> F) -> Result[T, F]
fn (r: Result[T, E]) ok() -> T?
fn (r: Result[T, E]) err() -> E?
fn (r: Result[T, E]) or_fault(msg: Str) -> T // faults on Err, message includes the error
fn (r: Result[T, E]) ignore_err(reason: Str) -> T?
    // the only way to discard an error (core 2.6); logs the error and reason at debug level
```

### 2.6 Duration and Time

Operators are in core 2.1. `Duration` displays as `1.5s`, `250ms`; `Time`
displays as RFC 3339 in UTC.

```
Duration.from_secs(s: Float) -> Duration      // rounds to the nearest nanosecond
Duration.from_secs_int(s: Int) -> Duration    // the same as `1s * s`; faults on overflow
Duration.from_millis(ms: Int) -> Duration
Duration.from_nanos(ns: Int) -> Duration
Duration.parse(s: Str) -> Duration ! DurationErr
fn (d: Duration) seconds() -> Float          // Go's Duration.Seconds to the bit: whole seconds plus the rest over 1e9 (decision 0503)
fn (d: Duration) millis() -> Int             // truncated
fn (d: Duration) micros() -> Int             // truncated (Go's Microseconds)
fn (d: Duration) minutes() -> Float          // Go's Minutes, to the bit
fn (d: Duration) hours() -> Float            // Go's Hours, to the bit
fn (d: Duration) nanos() -> Int
fn (d: Duration) scale(f: Float) -> Duration // rounds to the nearest nanosecond
fn (d: Duration) ceil_seconds() -> Int
fn (d: Duration) abs() -> Duration           // durations may be negative; the smallest Duration's absolute value is the largest (Go's Duration.Abs)
fn (d: Duration) round(m: Duration) -> Duration     // Duration.Round: nearest multiple, halves away from zero, saturating; d when m <= 0
fn (d: Duration) truncate(m: Duration) -> Duration  // Duration.Truncate: toward zero; d when m <= 0

struct DurationErr { input: Str }  // displays as `invalid duration "1x": expected numbers with units ...`

Time.UNIX_EPOCH: Time
Time.from_unix(secs: Int) -> Time
Time.from_unix_millis(ms: Int) -> Time
Time.from_unix_micros(us: Int) -> Time        // decision 0595
Time.from_unix_nanos(ns: Int) -> Time         // decision 0595
Time.rfc3339_offset(s: Str) -> Duration?   // the offset the text carries (Go's Zone() of time.Parse; Z is zero), None when parse_rfc3339 is None
Time.parse_rfc3339(s: Str) -> Time?   // None for text that is not RFC 3339 or a time outside Time's range (1677-09-21 to 2262-04-11, int64 nanoseconds since 1970; decision 0364)
fn (t: Time) unix() -> Int
fn (t: Time) unix_millis() -> Int
fn (t: Time) unix_micros() -> Int             // decision 0595: rounded down (UnixMicro)
fn (t: Time) unix_nanos() -> Int              // UnixNano
fn (t: Time) nanosecond() -> Int              // 0 to 999999999, the same in every zone
fn (t: Time) format_rfc3339() -> Str
```

`Duration.parse` accepts Go's `time.ParseDuration` syntax after trimming
white space: an optional sign, then one or more decimal numbers (with an
optional fraction) each followed by a unit `ns`, `us` (or `µs`), `ms`,
`s`, `m`, `h`: `"1.5s"`, `"-2h45m"`, `"300ms"`. `"0"` alone is zero. A
number without a unit, an unknown unit, or a value past about 292 years
is `Err(DurationErr{input: s})`. It is the form JSON decoding of a
`Duration` accepts, and it reads back what `Duration` displays (decision
0088). Unlike `Int.parse`, it returns a `Result`: the error says what a
duration looks like.

A `Time` from `Clock.now()` of the OS clock also carries a reading of the
monotonic clock the timers use (decision 0778, as Go's time.Now).
`clock.since(t)` and `a - b` of two Times use the readings when both
operands have one, else the wall times, so a duration between two
`now()` values is elapsed time even when the wall clock is stepped or
runs slow. `t + d` and `t - d` keep the reading, moved by d. Every other
`Time` has no reading: `Time.UNIX_EPOCH`, the `from_unix*` constructors,
`parse_rfc3339`, decoded Times (JSON and every codec), and the times of
`time.Virtual`, a `FakeClock`, or a recorded or replayed run. `==`, the
order operators, `compare`, hashing and derived Eq, Ord and Hash look at
the wall time only (Go's Time.Equal; Go's `==` compares the readings
too), and display, text and every encoding write the wall time only.

### 2.7 Concurrency and state types

```
Chan[T].new(cap: Int = 0) -> Chan[T]
fn (c: Chan[T]) send(x: T)                   // blocks; cancellation point
fn (c: Chan[T]) recv() -> T?                 // None when closed and drained
fn (c: Chan[T]) try_send(x: T) -> Bool         // false if full or closed; never blocks
fn (c: Chan[T]) try_recv() -> T?             // None if empty; never blocks
fn (c: Chan[T]) close()
fn (c: Chan[T]) len() -> Int

Mutex[T].new(v: T) -> Mutex[T]
fn (m: Mutex[T]) with[R, E, fx: Effects](f: fn(var T) -> R ! E uses fx) -> R ! E uses fx
fn (m: Mutex[T]) with_read[R, E, fx: Effects](f: fn(T) -> R ! E uses fx) -> R ! E uses fx
fn (m: Mutex[T]) try_with[R, fx: Effects](f: fn(var T) -> R uses fx) -> R?  // never waits (decision 0698)
fn (m: Mutex[T]) reset(v: T)                 // stores v, clears the poison (decision 0482)

Atomic[T].new(v: T) -> Atomic[T]             // T is Int or Bool
fn (a: Atomic[T]) get() -> T
fn (a: Atomic[T]) set(v: T)
fn (a: Atomic[Int]) add(n: Int) -> Int       // returns the new value
fn (a: Atomic[Int]) max(n: Int) -> Int       // stores the larger value, returns it
fn (a: Atomic[Int]) and(mask: Int) -> Int    // stores value & mask, returns the old value
fn (a: Atomic[Int]) or(mask: Int) -> Int     // stores value | mask, returns the old value
fn (a: Atomic[T]) swap(v: T) -> T
fn (a: Atomic[T]) compare_and_swap(old: T, new: T) -> Bool

fn (t: Task[T, E]) await() -> T ! E          // written `t.await`

Buf[T].new() -> Buf[T]                       // also with_capacity(n)
fn ([var] b: Buf[T]) push(x: T)
fn (b: Buf[T]) len() -> Int
fn (b: Buf[T]) freeze() -> List[T]           // moves b
StrBuilder.new() -> StrBuilder
fn ([var] b: StrBuilder) write(s: Str)
fn (b: StrBuilder) freeze() -> Str           // moves b
BytesBuilder.new() -> BytesBuilder           // also with_capacity(n)
fn ([var] b: BytesBuilder) write(data: Bytes)
fn ([var] b: BytesBuilder) write_byte(x: UInt8)
fn ([var] b: BytesBuilder) write_str(s: Str)  // its UTF-8 bytes
fn ([var] b: BytesBuilder) write_rune(r: Rune) // its UTF-8 encoding
fn ([var] b: BytesBuilder) put_le(at: Int, v: Int, n: Int) // overwrite n (1, 2, 4, 8) bytes in place; put_be too
fn ([var] b: BytesBuilder) put(at: Int, data: Bytes) // decision 0722: data over at..at + data.len() in place; a fault outside 0..len()
fn ([var] b: BytesBuilder) write_list(l: List[UInt8], from: Int, to: Int) // l[from..to] in one copy (decision 0667); a fault outside l
fn (b: BytesBuilder) len() -> Int            // also on StrBuilder
fn (b: BytesBuilder) at(i: Int) -> UInt8      // decision 0722: the byte at i; a fault outside 0..len()
fn (b: BytesBuilder) get_le(at: Int, n: Int) -> Int // decision 0722: the n (1 to 8) bytes at at, as put_le stores them; get_be too
fn (b: BytesBuilder) freeze() -> Bytes       // moves b
Replacer.new(pairs: List[(Str, Str)]) -> Replacer // decision 0594: Go's strings.NewReplacer
fn (r: Replacer) replace(s: Str) -> Str      // one pass: at each position the first pair whose old starts there; s itself when nothing changes
ByteBuffer.new() -> ByteBuffer               // also with_capacity(n); move only
fn ([var] b: ByteBuffer) write(data: Bytes)  // appended at the back
fn (b: ByteBuffer) len() -> Int              // the unread bytes
fn (b: ByteBuffer) peek(n: Int) -> Bytes     // up to n unread bytes, not consumed
fn ([var] b: ByteBuffer) next(n: Int) -> Bytes // up to n bytes, consumed
fn ([var] b: ByteBuffer) read_until(delim: UInt8) -> Bytes? // through delim, consumed; None: nothing consumed
fn ([var] b: ByteBuffer) discard(n: Int)     // up to n bytes
fn (b: ByteBuffer) find(sub: Bytes) -> Int?  // offset in the unread bytes

Secret[T].new(v: T) -> Secret[T]
fn (s: Secret[T]) reveal() -> T
```

`ByteBuffer` (decision 0480) is Go's bytes.Buffer for cutting records from
bytes that arrive in pieces: the loop `b.write(piece)` then `while let
Some(rec) = b.read_until(0x0A)` costs time linear in the bytes, since
`read_until` resumes its search where the last call with the same
delimiter stopped, and a write keeps its bytes without copying them (a
record inside one written piece is a view of it; one that spans pieces is
joined once). `peek`, `next` and `read_until` return views that stay
valid after later writes (Go's `Next` is valid only until the next
write); `peek` and `find` copy when the bytes they cover span pieces. A count `n` below 0 is 0 and above `len()` is `len()`.

`BytesBuilder.write_list(l, from, to)` (decision 0667) appends `l[from..to]`
of a `List[UInt8]` (Go's `b.Write(l[from:to])`) and `Bytes.from_list(l)`
makes `Bytes` of all of `l`: one copy, where a `write_byte` per element
pushes each byte, and neither aliases `l` afterwards. `from..to` must be a
range of `l`; otherwise `write_list` faults at the caller's line.

`BytesBuilder.put_le` and `put_be` (decision 0399) overwrite the `n` bytes
`at..at + n` of what has been written, in place (Go's
`binary.LittleEndian.PutUint32` on a slice): the low `n` bytes of `v`, lowest
first (`put_le`) or highest first (`put_be`), the rest of `v` dropped. `n` is
1, 2, 4 or 8 and the range must lie within `len()`; any other `n`, or a range
outside, is a fault. The length does not change and nothing is copied.
`get_le` and `get_be` read them back: the `n` bytes `at..at + n` (n is 1 to
8) as an Int, lowest first or highest first, the high bytes zero; `at(i)` is
one byte. Any other `n`, or a range outside `len()`, is a fault at the
caller's line. `put(at, data)` (decision 0722) overwrites `at..at +
data.len()` with `data` in place, as Go's `copy(b[at:], data)`; the range
must lie within `len()` (`put` never grows the builder), else a fault.

`Bytes.into_builder()` (decision 0722) gives a BytesBuilder that starts with
the bytes of `b`, to overwrite them with `put_le` and `put_be` or append to
them. When nothing else holds `b`'s buffer and `b` is the whole buffer (not
a slice of a larger Bytes, not mapped from a file by `Fs.read_mapped`), the
builder takes the buffer without a copy; otherwise the bytes are copied, as
`BytesBuilder.with_capacity(b.len())` then `write(b)`. The result is the same
either way. The shape is `let p = img.pix`, `img.pix = b""`,
`var w = p.into_builder()`, the writes, then `img.pix = w.freeze()`: a field
read leaves the struct holding the buffer too unless the field is replaced
first (or the method's receiver is the struct itself, `var w =
img.pix.into_builder()` in a `var img` method). The Go backend always
copies.
`write_le` and `write_be` (decision 0561) append the low `n` bytes of `v`
instead (Go's `binary.LittleEndian.AppendUint64` cut to `n`), lowest or
highest first; `n` is 0 to 8, any other is a fault.

A fault that unwinds out of a `with` closure poisons the mutex (core 5.4,
decision 0482): from then on `with` and `with_read` fault with `XO-F010`.
`m.reset(v)` takes the mutex whether or not it is poisoned (waiting is a
cancellation point), stores `v`, clears the poison, and drops the value it
held. An `Err` from the closure, or a cancellation while it waits, leaves the
value unchanged and does not poison. Like Rust's `Mutex` poisoning, it keeps
a half changed value from being used silently; unlike Go's `sync.Mutex` with
a deferred `Unlock`, which leaves it in place.

`m.try_with(f)` (decision 0698, Go's `TryLock`) never waits: when no
writer holds or waits for `m` and no reader shares it, `f` runs as in
`with` (its writes kept, a fault in it poisons `m`) and its result comes
back as `Some`; otherwise `f` does not run and the call is `None`, also
when this task holds `m` itself (no `XO-F004`). A poisoned `m` faults with
`XO-F010` as `with` does. `f` returns its result directly (no `! E`); a
body that can fail returns a `Result` as its value. It is not a
cancellation point.

`Mutex.with_read` (decision 0063) is shared read only access: many readers
or one writer. `f` gets the value read only (mutating it is an error, and
its parameter cannot be declared `var`); nothing is written back. Readers
run at the same time as each other; `with` waits until no reader is
inside, and readers wait while a writer is inside.

- Writers are preferred: while a `with` waits, a new `with_read` waits
  behind it, so a stream of readers cannot starve a writer. So a reader
  must not wait (on a channel, a task, or another lock) for a reader that
  has not entered yet: with a writer queued in between that is a deadlock
  (XO-F001, reported with the readers that hold the mutex).
- In a real run the order among waiters is not fixed (as for `with`,
  decision 0047). Under `xo test` and `--seed` it is first come, first
  served, with the readers at the head of the queue entering together;
  readers inside together interleave at scheduling points like any tasks,
  and `--explore` enumerates those interleavings.
- Waiting is a cancellation point; a canceled waiter leaves the queue
  (readers queued behind a canceled writer enter at once).
- Calling `with` or `with_read` on a mutex the task already holds in
  either mode faults (`XO-F004`).
- A value read in `with_read` and used in a later `with` on the same mutex
  gets the split critical section warning `XO0804` (core 5.4).

```
struct Stats {
  hits: Int
  last: Str
}

fn record(m: Mutex[Stats], path: Str) {
  m.with(fn(var s) {
    s.hits += 1
    s.last = path
  })
}

fn report(m: Mutex[Stats]) -> Str {
  m.with_read(fn(s) { "${s.hits} hits, last ${s.last}" })
}
```

---

### 2.8 CallSite (decision 0800)

`struct CallSite { function: Str, file: Str, line: Int }`: the call site a
function marked `uses caller` receives (core 6.6). `CallSite.caller()`,
written in such a function, gives it; anywhere else it is `XO1406`.
`function` is the declared function the call is written in, `file` the
path relative to the module's root (`/`-separated), `line` the call's
line.

---

### 2.9 ExitCode (decision 0826)

A program's exit status, which `main` returns (core 2.6): main's
deferred code and the runtime's end (the leak check, the atexit hooks)
run, then the process exits with it.

```
type ExitCode struct(Int)    // 0 to 255; ExitCode(n) of a constant outside them is XO0611, of a computed one a fault
ExitCode.OK: ExitCode        // status 0, success
```

```
fn main(os: Os) -> ExitCode {
  if os.env.args().len() < 2 {
    os.stdio.eprintln("usage: tool FILE")
    return ExitCode(2)
  }
  ExitCode.OK
}
```

`fn main(os: Os) -> ExitCode ! E` exits with the ExitCode on success and
1 when main fails. A wasip2 component exits ok for 0 and err for any
other status (wasi:cli/exit has only those two).

## 3. Capabilities

Predeclared interfaces. `main(os: Os)` receives the real ones; tests receive
fakes (section 8).

A program's own type that implements one (a wrapper that prefixes every
line, a clock that runs ahead, a read-only view) is used wherever the
capability is expected (core 2.10, rule 2), and a program may
build an `Os` with a literal, `Os{net: ..., fs: ..., stdio: ...}`, to
hand code written against `Os` attenuated or wrapped capabilities. Both
work the same on every backend (decision 0307). A field the literal
leaves out denies everything (core 6.3, decision 0585): `fs`, `net`,
`env`, `proc` and `stdio` may be omitted; `clock`, `rand` and `tasks`
may not.

### 3.1 Fs (`uses fs.read` / `fs.write`)

Paths use `/` on every OS. `os.fs` is rooted at the filesystem root, accepts
absolute paths (`/home/me`, `C:/data`), and resolves relative paths against
the working directory. In a sub capability, paths are relative to its root,
`"."` and `"/"` both mean the root, and a path that escapes it (`..`) fails
with `Denied`.

On Windows (decision 0197, stage 4) `os.fs`, `sub`, and the other
operations also take the forms the OS writes, so a path read from a
variable or an argument works as it is: `\` separates as `/` does; a
drive path (`C:/data`, `C:\data`) and a UNC path (`//server/share/x`,
`\\server\share\x`) are absolute; a path rooted at `/` without a drive
is on the working directory's drive. Every path std gives back uses `/`
only: `FileInfo.path`, `create_temp`, `read_link`, `glob`, and
`Env.program`, `home`, `config_dir`, and `cache_dir` (3.5). On other OSes
`\` is an ordinary character of a name, as before.

`cwd_path` (decision 0218) is the working directory as an absolute path
with `/` separators, the directory `cwd()` is rooted at, asked of the OS
(getcwd; `GetCurrentDirectoryW` on Windows) and never taken from `$PWD`
alone: `$PWD` is used only when it names the same directory (it keeps
the links the shell's path has, as Go's `os.Getwd` does), so a stale
`$PWD` from a parent that started the program without a shell (`PWD=/`
from the macOS Dock) is ignored. It is the same on every capability
derived from `os.fs`. It fails with `Io` when the OS cannot give it
(a removed directory). WASI has no working directory: there it fails
with `Io` (planned: the wasm backend reports the call as unsupported
today, as it does `cwd()`).
A test's `MemFs` gives `/`, its root, where its `cwd()` is rooted.

```
enum FsErr {
  NotFound(path: Str)
  Exists(path: Str)
  NotEmpty(path: Str)
  NotDir(path: Str)
  IsDir(path: Str)
  Denied(path: Str)
  Io(path: Str, msg: Str)
  Canceled
}

`display` prints plain messages (decision 0358): `PATH: no such file or
directory`, `PATH: file exists`, `PATH: directory not empty`, `PATH: not a
directory`, `PATH: is a directory`, `PATH: permission denied`, `PATH: MSG`
for `Io` (the text alone when the path is empty), and `canceled`. `Debug`
keeps the variant form.

struct FileInfo {
  name: Str              // last path segment
  path: Str              // relative to the capability root
  is_dir: Bool
  size: Int
  modified: Time
  is_symlink: Bool = false  // a link itself: read_dir and walk report links, stat follows them
}

struct DirEntry {          // read_dir_entries, walk_entries, walk_dir_entries (decision 0483): no stat
  name: Str
  path: Str                // relative to the capability root
  is_dir: Bool             // from the directory entry; a link is not followed
  is_symlink: Bool = false
}                          // fn (e: DirEntry) info(fs: Fs) -> FileInfo ! FsErr uses fs.read: the lstat now

struct DiskUsage {         // the file system holding a path (decision 0426)
  total: Int               // bytes
  free: Int                // bytes free, a superuser's reserve included
  available: Int           // bytes free to this user
  files: Int               // inodes (0 on Windows)
  files_free: Int          // free inodes (0 on Windows)
}

fn (f: Fs) sub(dir: Str) -> Fs                               // lazy: dir need not exist yet
fn (f: Fs) cwd() -> Fs                                       // sub capability at the working directory
fn (f: Fs) cwd_path() -> Str ! FsErr                         // the working directory's absolute path, from the OS
fn (f: Fs) read_only() -> Fs
fn (f: Fs) write_only() -> Fs                // reads fail with Denied
fn (f: Fs) case_sensitive() -> Bool                          // of the underlying filesystem
fn (f: Fs) stat(path: Str) -> FileInfo? ! FsErr  uses fs.read // None when missing
fn (f: Fs) exists(path: Str) -> Bool ! FsErr     uses fs.read
fn (f: Fs) disk_usage(path: Str) -> DiskUsage ! FsErr uses fs.read // statfs of path's file system
fn (f: Fs) read(path: Str) -> Bytes ! FsErr      uses fs.read
fn (f: Fs) read_text(path: Str) -> Str ! FsErr   uses fs.read
fn read_text_or(fs: Fs, path: Str, default: Str) -> Str ! FsErr uses fs.read   // default when missing
fn read_or(fs: Fs, path: Str, default: Bytes) -> Bytes ! FsErr uses fs.read     // the same for bytes
fn read_mapped(fs: Fs, path: Str) -> Bytes ! FsErr uses fs.read                  // read, maybe sharing the file's pages
fn read_mapped_at(fs: Fs, path: Str, offset: Int, n: Int) -> Bytes ! FsErr uses fs.read   // n bytes at offset, the same way
fn maps_files(fs: Fs) -> Bool                                                    // whether read_mapped maps through fs
fn write_atomic(fs: Fs, path: Str, data: Bytes) -> () ! FsErr uses fs            // old or new, never a part
fn (f: Fs) read_dir(dir: Str) -> List[FileInfo] ! FsErr uses fs.read   // sorted by name
fn (f: Fs) walk(dir: Str) -> List[FileInfo] ! FsErr     uses fs.read
    // recursive, parents before children, siblings by name; excludes `dir` itself;
    // fails with NotFound if `dir` does not exist;
    // paths are relative to the capability root with no "./" prefix
enum WalkStep { Continue, SkipDir, Stop }
fn walk_dir[fx: Effects](fs: Fs, dir: Str, visit: fn(FileInfo) -> WalkStep uses fx)
    -> List[FileInfo] ! FsErr uses (fs.read, fx)
    // walk's order, visit decides: SkipDir (on a file: the rest of its directory), Stop
fn (f: Fs) write(path: Str, data: Bytes) -> () ! FsErr  uses fs.write  // create or truncate
fn (f: Fs) create_temp(dir: Str, prefix: Str) -> Str ! FsErr uses fs.write
    // returns the new file's path, relative to the capability root
fn create_temp_dir(fs: Fs, dir: Str, prefix: Str) -> Str ! FsErr uses fs
    // a new directory, prefix + a random number (os.MkdirTemp), path as create_temp's;
    // real file system: one exclusive mkdir, mode 0o700; any other Fs: stat + create_dir_all
fn (f: Fs) rename(from: Str, to: Str) -> () ! FsErr     uses fs.write  // atomic, replaces a file
fn (f: Fs) remove(path: Str) -> () ! FsErr              uses fs.write  // file or empty dir
fn (f: Fs) remove_all(path: Str) -> () ! FsErr          uses fs.write
fn (f: Fs) create_dir_all(dir: Str) -> () ! FsErr       uses fs.write
fn create_dir_all_mode(fs: Fs, dir: Str, mode: Int) -> () ! FsErr uses fs  // made ones get mode
fn (f: Fs) set_modified(path: Str, t: Time) -> () ! FsErr uses fs.write
```

On Windows a path of 248 bytes or more (with the working directory when it
is relative) is passed to the system in the extended form (`\\?\C:\...`,
`\\?\UNC\server\share\...`) after GetFullPathNameW made it absolute, as Go's
os package does (fixLongPath; task #864), so file calls are not limited to
MAX_PATH (260 characters; 248 for a directory). A path already in that form
or a device path (`\\.\`) is passed as written.

`disk_usage(path)` (decision 0426; Go's `syscall.Statfs`, and
`GetDiskFreeSpaceEx` on Windows) is the space of the file system that
holds `path`, a file or a directory resolved inside the Fs like `stat`:
`NotFound` when it is missing. Byte counts are the block counts times
the fragment size (`f_frsize`); Windows reports no inodes (`files` and
`files_free` are 0); WASI and embedded files (`embed.dir`) answer `Io`.
A test's MemFs answers what `set_disk_usage` set, all zero before.
Record and replay record it (`fs.disk_usage`).

`read_text_or` and `read_or` (approved by the owner, 2026-10-21) give
the file, or `default` when it does not exist (`FsErr.NotFound`, Go's
`errors.Is(err, fs.ErrNotExist)`). Any other error is still the result
(`IsDir`, `Denied` under `sub` or `only`), so a typo in a path to an
unreadable file is not silently a default. They are free functions, not
methods of `Fs`: an `Fs` is any type with its methods (core 2.4), and a
new interface method would stop every such type from satisfying it. They
call `read_text` and `read`, so MemFs, FakeFs and attenuated capabilities
answer as they do for those.

`read_mapped_at` (decision 0754) is `read_mapped` for the n bytes at
offset: n is under 4 GiB (a `Bytes` holds no more) and offset is any
size, so a file of any size is reachable a piece at a time. Where the
file cannot be mapped it is read whole and sliced. A fault when offset
or n is negative or the range ends past the file. `maps_files(fs)` is
true on the native linux and darwin backends with a real `Fs`.

`read_mapped` (decision 0402) returns the file's bytes like `read`, with
the same errors. On the native darwin and linux backends it may share
the file's pages instead of copying them (mmap, read only and private):
only the pages the program touches are read. The program must not
truncate the file or change it in place while the `Bytes` (or a slice
of it) is alive: a truncation makes a later read of the cut pages fault,
and a change in place shows through. Replacing the file by rename is
safe (the mapping keeps the old file). Where mapping is not possible
(wasm, the Go backend, Windows, an empty file or one of 4 GiB or more, a
pipe or device, mmap failing, a user value converted to `Fs`, any `Fs`
in a test) it is `read`. Use `read` for a file other processes may
change in place. A free function, as `read_or`.

`create_dir_all_mode` (std survey gap 16, Go's `os.MkdirAll(dir, perm)`)
is `create_dir_all`, then `set_mode(d, mode)` on each directory it
created, deepest first, so a mode without write or search permission
(0o500) still reaches the inner ones. Unlike Go the umask does not
apply: the mode is exact. A directory already there keeps its mode, as
in Go, and a file in the way is create_dir_all's error. A free function
over `exists`, `create_dir_all` and `set_mode`, so any `Fs` answers.

`write_atomic(fs, path, data)` replaces the file at path so that a
reader, or the file after a crash, holds the old contents or the new,
never a part: it writes a temporary file `.NAME.NNNNNN` in path's
directory, syncs it, gives it path's permission bits (0o644 for a new
file), renames it over path, and syncs the directory where the OS allows
it (not Windows). A failure removes the temporary file. Atomic only
within one file system, which the temporary file beside path ensures.
`File.sync` commits an open file's writes to stable storage (Go's
File.Sync); a MemFs file has nothing to sync.

`walk_dir` (std survey gap 16, Go's `filepath.WalkDir`) calls `visit`
on each entry under `dir` in `walk`'s order, without following symbolic
links. `visit` returns `Continue`, `SkipDir` (a directory's entries are
not visited; on a file, the rest of the file's directory is skipped, as
Go's `SkipDir`) or `Stop` (Go's `SkipAll`). The result is every entry
`visit` was called on, in order, since a closure cannot add to a
captured list (core 3.7): on a huge tree, return `SkipDir` or `Stop`, or
do the work in `visit` and drop the result. Two differences from Go:
`dir` itself is not visited (as `walk`), and the first error (a
directory that cannot be read) ends the walk with that error, where Go
passes it to the function. A free function, so any `Fs` answers.

`DirEntry` (decision 0483, Go's `fs.DirEntry`) is an entry with its
`name`, `path`, `is_dir` and `is_symlink` from the directory entry itself
and no stat. `read_dir_entries(fs, dir)` is `read_dir`, `walk_entries(fs,
dir)` is `walk`, and `walk_dir_entries(fs, dir, visit)` is `walk_dir`,
each returning `DirEntry` in the same order; `entry.info(fs)` is the stat
now (an lstat, Go's `DirEntry.Info`) and fails with NotFound when the entry
was removed since the listing. Where the file system reports no type
(`DT_UNKNOWN`) the entry is stat'ed when listed, as in Go; a user `Fs` and
a MemFs answer through `read_dir`. Free functions, so any `Fs` answers.

Handles, links, globs, and locks (decision 0163; the Go backend and
MemFs, and native builds on the real filesystem, decision 0172; a native
test binary's MemFs has all of them, as on the Go backend, since
2026-10-15):

```
fn (f: Fs) open(path: Str) -> File ! FsErr        uses fs.read   // read as a stream
fn (f: Fs) create(path: Str) -> File ! FsErr      uses fs.write  // write; created or truncated
fn (f: Fs) open_append(path: Str) -> File ! FsErr uses fs.write  // write at the end; created if missing
fn (f: Fs) open_rw(path: Str) -> File ! FsErr     uses fs.write  // read and write; created if missing, not truncated (Go's O_RDWR|O_CREATE)
fn (f: Fs) create_new(path: Str) -> File ! FsErr  uses fs.write  // write a new file: Exists(path) if anything is there (O_EXCL; a symbolic link counts)
fn (f: Fs) append(path: Str, data: Bytes) -> () ! FsErr uses fs.write
fn (f: Fs) copy(from: Str, to: Str) -> () ! FsErr uses fs        // contents and permission bits
fn (f: Fs) mode(path: Str) -> Int ! FsErr         uses fs.read   // permission bits: 0o644
fn (f: Fs) set_mode(path: Str, mode: Int) -> () ! FsErr uses fs.write
fn (f: Fs) symlink(target: Str, link: Str) -> () ! FsErr uses fs.write
fn (f: Fs) read_link(path: Str) -> Str? ! FsErr   uses fs.read   // None when not a link
fn (f: Fs) glob(pattern: Str) -> List[Str] ! FsErr uses fs.read
fn (f: Fs) lock(path: Str) -> FileLock ! FsErr    uses fs.write  // waits; a cancellation point
fn (f: Fs) try_lock(path: Str) -> FileLock? ! FsErr uses fs.write

enum Whence { Start, Current, End }               // decision 0600: io.SeekStart, SeekCurrent, SeekEnd
struct File {}                                    // handle
fn (f: File) read(max: Int) -> Bytes? ! FsErr     uses fs.read   // None at the end
fn (f: File) read_line() -> Str? ! FsErr          uses fs.read   // without \n or \r\n
fn (f: File) read_at(offset: Int, max: Int) -> Bytes? ! FsErr uses fs.read   // decision 0479: Go's ReadAt: max bytes, fewer only at the end; position untouched; None at the end
fn (f: File) write(data: Bytes) -> () ! FsErr     uses fs.write
fn (f: File) write_at(offset: Int, data: Bytes) -> () ! FsErr uses fs.write   // Go's WriteAt: every byte, position untouched, a gap reads as zeros; an open_append file is an error
fn (f: File) seek(offset: Int, whence: Whence = Whence.Start) -> Int ! FsErr uses fs.read   // decision 0600: Go's Seek; Current counts from what was read; the new offset
fn (f: File) truncate(size: Int) -> () ! FsErr    uses fs.write   // Go's Truncate: cut or zero padded, position unchanged
fn (f: File) stat() -> FileInfo ! FsErr           uses fs.read    // Go's File.Stat: from the handle
fn (f: File) sync() -> () ! FsErr                 uses fs.write   // fsync (F_FULLFSYNC on macOS)
fn (f: File) close() -> () ! FsErr                               // closing again does nothing
fn (f: File) copy_to(dst: Stream) -> Int ! CopyErr[FsErr, NetErr] uses (fs.read, net)
    // from the position to the end into dst, 32 KiB reads (io.Copy); the bytes copied
fn (f: File) copy_from(src: Stream) -> Int ! CopyErr[NetErr, FsErr] uses (fs.write, net)
    // src until it ends into the file at its position; the bytes copied
struct FileLock {}                                // handle
fn (l: FileLock) unlock()                                        // unlocking again does nothing
```

```
fn count_errors(fs: Fs, path: Str) -> Int ! FsErr uses fs.read {
  let f = fs.open(path)?
  defer { f.close().ignore_err("read only") }
  var n = 0
  while let Some(line) = f.read_line()? {
    if line.contains("ERROR") {
      n += 1
    }
  }
  n
}
```

- A `File` is opened for reading (`open`) or writing (`create`,
  `open_append`); the other kind of operation is `Io(path, "file is open
  for reading")` (or writing). `read` returns at most `max` bytes (at
  most 1 MiB), `None` at the end. `open_rw` opens for both: its reads are
  not buffered, so `read`, `read_line` and `write` share one position as
  Go's `os.File` (a wasm build buffers reads, so there a read after a
  write on one handle should be a `read_at`); on MemFs its reads see the
  file's current contents. A custom `Fs` implements `open_rw` too.
  Operations after `close` are `Io(path,
  "file already closed")`. Writes are not buffered by Xo: each `write`
  reaches the OS. Handles are not recorded by record and replay yet.
- `open` of a directory is `IsDir`. `create` and `open_append` do not
  create missing parent directories on the real filesystem (MemFs does,
  as its `write` does).
- `read_dir` and `walk` fail with the error of a failed directory read
  (never a list cut short) and of an entry whose stat fails (`Denied`
  for an entry of a directory without search permission), naming that
  entry, as Go's os.File.Readdir and filepath.WalkDir; an entry removed
  between the listing and its stat is left out. `walk` lists each
  directory in name order and stops at the first error.
- `copy` reads `from` and writes `to` (created or truncated) with
  `from`'s permission bits; a directory is `IsDir(from)`.
- `mode` and `set_mode` are the permission bits (`0o777` mask). Windows
  reports and sets what it can (read only or not).
- On WebAssembly (WASI preview1), which has no permission bits or
  advisory locks, `mode`, `set_mode`, and `lock` are `Io(path,
  "operation not supported (WASI has no file modes or locks)")` (after
  `NotFound` and the other errors of the path itself), and
  `set_modified` before 1970 is `Io(path, "WASI has no times before
  1970")`. `case_sensitive` is probed once in the working directory: an
  entry whose name has a letter, looked up with its letters' case
  flipped (found as the same file: not case sensitive; not found: case
  sensitive), else a probe file created and removed; `true` when neither
  is possible.
- `symlink(target, link)` stores `target` as written; a relative target
  is relative to the link's directory. In a sub capability a target that
  is absolute or leaves the root (`..` past it) is `Denied(link)`: a sub
  capability is a lexical boundary, and links created through it must
  not escape it. Links that already exist are followed by the OS as
  before (the boundary is lexical, decision 0024).
- `glob(pattern)` lists the paths matching `pattern`, sorted, relative to
  the capability root as the pattern is written: `*` (any run of
  characters but `/`), `?`, `[abc]`, `[a-z]`, `[^a]` in a segment, and a
  segment `**` for any number of directories (zero included); off Windows
  `\\` escapes the next character (`\\*` is a literal `*`), as in Go's
  `filepath.Glob`, and on Windows it separates as `/` does. Names that
  start with `.` match only a segment that starts with `.`. A missing
  directory matches nothing; a malformed pattern is `Io(pattern, "bad
  pattern: ...")`. It works through `read_dir`, so attenuation applies.
- `lock(path)` takes an exclusive advisory lock on `path` (created if
  missing), waiting until no other holder has it; waiting is a
  cancellation point (`Canceled`). `try_lock` returns `None` at once when
  the lock is held. The lock is the OS's (`flock` on Unix, `LockFileEx`
  on Windows), so it excludes other processes that lock the same file,
  and other `lock` calls in the same program. It is advisory: reads and
  writes are not blocked. A program that exits releases its locks.
- A `FileLock` dropped while held is released: natively at the drop, on
  the Go backend when a `lock` or `try_lock` of a lock that is held runs
  the collector, which finds the dropped handle (within a poll, 10 ms).
  So locking a path again after dropping its lock works on every backend
  (golden lock_drop_relock). A `File` dropped open is closed at the drop
  natively and at a collection on the Go backend. `unlock()` and
  `close()` (or `defer`) release at once everywhere and say what is
  meant (gotchas/go-backend-dropped-lock-held.md).

### 3.2 Net (`uses net.dial` / `net.listen`)

```
enum NetErr { InvalidAddr(msg: Str), Refused, Timeout, Io(msg: Str), Canceled, Denied(addr: Str) }

`display` prints `invalid address: MSG`, `connection refused`, `i/o timeout`,
MSG for `Io`, `canceled`, and `denied by Net.only: ADDR` (decision 0358).
`is_not_found()` is true for a DNS failure that says the host does not
exist (an `Io` whose Go text ends with `no such host`, as Go's
`*net.DNSError.IsNotFound`), and false for every other error.

fn (n: Net) listen(addr: Str) -> Listener ! NetErr uses net.listen
fn (n: Net) dial(addr: Str) -> Conn ! NetErr       uses net.dial
fn (n: Net) dial_timeout(addr: Str, d: Duration) -> Conn ! NetErr uses net.dial   // decision 0406
fn (n: Net) dial_opts(addr: Str, opts: DialOpts = DialOpts{}) -> Conn ! NetErr uses net.dial   // decision #945
fn (n: Net) listen_opts(addr: Str, opts: ListenOpts = ListenOpts{}) -> Listener ! NetErr uses net.listen   // decision #945
fn (n: Net) lookup_host(host: Str) -> List[Str] ! NetErr uses net.dial            // decision 0406
fn (n: Net) interfaces() -> List[NetInterface] ! NetErr uses net.listen           // decision 0426
fn (n: Net) only(hosts: List[Str]) -> Net          // attenuation (below)
fn (e: NetErr) is_not_found() -> Bool              // decision #945: Go's *net.DNSError.IsNotFound

struct KeepAliveConfig { enable: Bool = true, idle: Duration = 0s, interval: Duration = 0s, count: Int = 0 }
struct DialOpts { timeout: Duration = 0s, local_addr: Str = "", keep_alive: Duration? = None, keep_alive_config: KeepAliveConfig? = None }
struct ListenOpts { keep_alive: Duration? = None, keep_alive_config: KeepAliveConfig? = None }
fn (l: Listener) addr() -> Str                     // "host:port" actually bound
fn (l: Listener) accept() -> ServerConn ! NetErr   uses net.listen
fn (l: Listener) close()
fn (c: Conn) read(max: Int) -> Bytes? ! NetErr     uses net.dial    // None at the end of the stream
fn (c: Conn) write(data: Bytes) -> () ! NetErr     uses net.dial    // writes every byte
fn (c: Conn) close()
fn (c: ServerConn) read(max: Int) -> Bytes? ! NetErr uses net.listen   // the same, on an accepted connection
fn (c: ServerConn) write(data: Bytes) -> () ! NetErr uses net.listen
fn (c: ServerConn) close()
fn (c: Conn) set_deadline(clock: Clock, t: Time?) uses clock         // decision 0430: Go's SetDeadline
fn (c: Conn) set_read_deadline(clock: Clock, t: Time?) uses clock    // Go's SetReadDeadline
fn (c: Conn) set_write_deadline(clock: Clock, t: Time?) uses clock   // Go's SetWriteDeadline
// ServerConn has the same three
fn (c: Conn) local_addr() -> Str                    // decision 0644 T11: Go's LocalAddr, "host:port"
fn (c: Conn) remote_addr() -> Str                   // Go's RemoteAddr
fn (c: Conn) close_write() -> () ! NetErr uses net.dial   // Go's TCPConn.CloseWrite: shuts the sending half
fn (c: Conn) set_linger(d: Duration?) -> () ! NetErr uses net.dial   // Go's TCPConn.SetLinger: Some(0s) resets on close
// ServerConn has the same four (close_write and set_linger use net.listen)

interface Stream {                                 // either kind of connection
  fn read(self, max: Int) -> Bytes? ! NetErr uses net
  fn write(self, data: Bytes) -> () ! NetErr uses net
  fn close(self)
}
enum CopyErr[R, W] {                               // decision 0593: the side that failed
  Read(err: R)                                     // reading the source
  Write(err: W)                                    // writing the destination
} derive Display
fn copy_stream(dst: Stream, src: Stream) -> Int ! CopyErr[NetErr, NetErr] uses net
    // Go's io.Copy: src until it ends into dst, 32 KiB reads, each written in full; the bytes copied
interface NetConn {                                // decision 0481: Go's net.Conn
  fn read(self, max: Int) -> Bytes? ! NetErr uses net
  fn write(self, data: Bytes) -> () ! NetErr uses net
  fn close(self)
  fn set_deadline(self, clock: Clock, t: Time?) uses clock
  fn set_read_deadline(self, clock: Clock, t: Time?) uses clock
  fn set_write_deadline(self, clock: Clock, t: Time?) uses clock
}
```

`NetConn` (decision 0481) is a connection with deadlines: `Conn`,
`ServerConn` and `tls.TlsConn` satisfy it, and every NetConn is also a
Stream. Code that talks over plain TCP or TLS chosen at run time writes
the type on the join, `let c: NetConn = if tls { tls_conn } else { conn
}` (core 2.10; without it the arms are `XO0401`), then sets deadlines
through `c`. `Stream` keeps its three methods, so user types that
implement it are unaffected.

`local_addr` and `remote_addr` (decision 0644 T11) are the two ends of
the connection as `host:port` (`[host]:port` for IPv6; the socket's path
for a Unix domain socket, empty for an unnamed end), the values Go's
`LocalAddr().String()` and `RemoteAddr().String()` give; after `close`
either the address or "". On FakeNet's memory connections the dialing
end is `127.0.0.1:N` and the far end the listener's address.
`close_write` shuts down the sending half (Go's `TCPConn.CloseWrite`,
`shutdown(SHUT_WR)`; wasip2's `tcp-socket.shutdown(send)`): the peer
reads the end of the stream while this end still reads; a later `write`
fails. On a memory connection the peer reads `None`.
`set_linger` sets how `close` (and dropping the connection) ends it (Go's
`TCPConn.SetLinger`, `SO_LINGER`): `None`, the default, closes at once and
the system sends what is left in the background; `Some(0s)` discards
unsent data and resets the connection, so the peer's reads fail rather
than read the end of the stream and neither end waits in TIME_WAIT (no
FIN goes before the reset); `Some(d)` waits up to d, in whole seconds
rounded up, for unsent data on systems that do. A negative d is `None`.
It fails with `Io` on a closed connection and on WASI (wasi:sockets has
no linger); a memory connection has nothing to linger and returns `Ok`.

```
struct NetInterface {
  index: Int                  // the system's index, 1 and up
  name: Str                   // "lo", "eth0", "en0"; Windows: the friendly name
  mtu: Int                    // -1 when Windows reports none
  hardware_addr: Str          // "aa:bb:cc:dd:ee:ff"; "" when none
  flags: InterfaceFlags
  addrs: List[Str]            // CIDR text: "192.168.1.5/24", "fe80::1/64"
}
struct InterfaceFlags { up: Bool, broadcast: Bool, loopback: Bool, point_to_point: Bool, multicast: Bool, running: Bool }
```

`interfaces()` (decision 0426) is Go's `net.Interfaces` with each
interface's `Addrs`, sorted by index: Linux asks the kernel over a
`NETLINK_ROUTE` socket, macOS reads `getifaddrs`, Windows
`GetAdaptersAddresses` (flags as Go's: an adapter that is up is also
running; Ethernet and Wi-Fi broadcast; PPP and tunnels are point to
point). An address is CIDR text without a zone (Go's `IPNet.String`);
`std/netip` parses it. A hardware address of all zeros is "". An
attenuated `Net` (`only`) answers it too: the list names no remote host.
A test's FakeNet answers one loopback interface (`lo`, index 1,
`127.0.0.1/8` and `::1/128`); WASI is `Io`. Record and replay record it
(`net.interfaces`).

A connection's reads and writes perform the effect of how it was made
(decision 0280): a `Conn` from `dial` is `net.dial`, a `ServerConn` from
`accept` is `net.listen`. So a client library declares `uses net.dial`
alone though it reads and writes, and a function given only a
`ServerConn` cannot dial. Both are handles with the same behavior;
`Stream` takes either, under `net`.

`dial` of a name with IPv6 and IPv4 addresses (decision 0462) races them
as Go's dual stack dial does: the addresses of the first one's family in
order, and, 300 ms after the first started or once those failed, the
other family's beside them; the first connection wins and the other
attempt is dropped. An error is the first family's when it got one. A
name of one family dials its addresses one at a time, as before.

TCP connections (decision 0071): `accept` waits for the next connection;
`read` returns at most `max` bytes (at most 1 MiB; fewer when fewer are
there) and `None` at the end of the stream; `write` returns when every
byte is written. All three are cancellation points that report
cancellation as `Canceled` (core 7.2). `close` is idempotent and makes a
waiting `accept`, `read`, or `write` on the same listener or connection
fail with `Io`. A connection or listener dropped open (its last use
passed, core 5.5) is closed at the drop natively, so its peer reads the
end of the stream; on the Go backend only when it is collected (a
FakeNet one never). Keep the value used, or `close` it, while the peer
should see it open. A refused `dial` is `Refused`. `dial` gives up after 30
seconds with `Io` (`dial tcp ADDR: i/o timeout`); `dial_timeout(addr, d)`
gives up after `d`, over the lookup and the connect, with `Timeout`
(decision 0406).

Deadlines (decision 0430) are Go's net.Conn deadlines.
- `set_deadline(clock, t)` sets both directions; `set_read_deadline` and
  `set_write_deadline` set one.
- A read or write that would wait past `t` fails with `Timeout`
  (`i/o timeout`), and so does every later one until the deadline moves.
  One whose deadline has already passed fails at once, even with data
  waiting.
- The connection stays open: a later `t`, or `None` (no deadline), lets
  operations run again. A deadline set while a read or write waits
  applies to that wait.
- `t` is on `clock`, and the wait is measured from now.
- A write that times out may have written part of its data.
- Deadlines never cancel: cancellation stays `Canceled` (core 7.2), and
  a `task.with_timeout` around the call still cancels it.
- On FakeNet's in-memory connections, a deadline already passed fails at
  once, and a waiting read or write is woken by its deadline, on every
  backend: the test's virtual clock moves to it (native reads since
  2026-11-05; Go backend reads and writes and native writes since
  2026-11-07, which before deadlocked with "no timer is pending" or never
  woke).
- They are on the concrete types, not on `Stream` (decision 0430).

Dial and listen options (task #2348, decision #945) follow Go's
`net.Dialer` and `net.ListenConfig`: `dial_opts` takes `DialOpts`: a
`timeout` over lookup and connect (`0s` no caller limit beyond the
system's; `dial_timeout` keeps its own), a `local_addr` to bind before
connecting (`ip:port`, `ip` or `:port`; TCP only), and TCP keep-alive
probes through `keep_alive` or `keep_alive_config` (Go's
`net.KeepAliveConfig`: `enable` false turns probes off; otherwise `0`
values take the OS defaults, 15 s idle and interval and 9 probes, and a
negative interval leaves that socket option unchanged). `listen_opts`
takes `ListenOpts` and gives every accepted connection those keep-alive
settings. The options are fields of `DialOpts`, `ListenOpts` and
`KeepAliveConfig` in the prelude, and the `Net` interface adds both
methods, so a type implementing `Net` implements them (FakeNet's accept
and ignore socket options, validating a bad `local_addr` as
`InvalidAddr`). On WASI `local_addr` is `InvalidAddr` and keep-alive
settings are ignored, as wasi:sockets has neither.

Names (decision 0406): `lookup_host(host)` returns host's addresses as
text, in the order `dial` tries them, from the resolver `dial` uses (the
system's getaddrinfo on macOS and Windows, Xo's own reading /etc/hosts
and resolv.conf on Linux); an IP literal returns itself and a name no
source knows is `Io` (`lookup NAME: no such host`, Go's text). An
attenuated `Net` refuses a host it does not admit (`Denied`). FakeNet
answers `localhost` and IP literals. `netip.lookup(net, host)` (section
28) is the typed form.

`addr` reports the port the system chose for `listen(":0")`. An unspecified
host (`:0`, `0.0.0.0`, `[::]`) is reported as the loopback address
(`127.0.0.1`, `::1`), so the result can be dialed locally:
`"http://${l.addr()}/health"`. The fake network of tests gives
`127.0.0.1:49152`, `127.0.0.1:49153`, ... for `:0`. Under record and
replay (toolchain 11.3) the recorded address is returned (decision 0055).

### 3.2a std/udp (decision 0406)

```
struct UdpConn {}
pub fn listen(n: Net, addr: Str) -> UdpConn ! NetErr uses net.listen   // Go's net.ListenPacket("udp", addr)
pub fn dial(n: Net, addr: Str) -> UdpConn ! NetErr uses net.dial       // Go's net.DialUDP
fn (c: UdpConn) read_from(max: Int = 65535) -> (Bytes, Str) ! NetErr uses net   // a datagram and its sender
fn (c: UdpConn) write_to(data: Bytes, addr: Str) -> () ! NetErr uses net
fn (c: UdpConn) read(max: Int = 65535) -> Bytes ! NetErr uses net      // a dialed socket's peer
fn (c: UdpConn) write(data: Bytes) -> () ! NetErr uses net
fn (c: UdpConn) local_addr() -> Str
fn (c: UdpConn) close()
```

One call sends or receives one datagram. A datagram longer than
`read_from`'s `max` is cut to `max` and the rest discarded, as Go's
ReadFrom. `read` and `write` need a socket from `dial` (`Io("read udp:
not connected")`, `Io("write udp: destination address required")`
otherwise). An attenuated `Net` checks `dial`'s address and each
`write_to` destination (`Denied`). `local_addr` reports the port the
system chose for `:0` (an unspecified host as the loopback address, as
`Listener.addr`). The reads and writes are cancellation points
(`Canceled`); `close` makes a waiting read fail with `Io`. The fake
network of tests has no UDP yet (`Io`; run with `xo test --real`). A
UdpConn is a std module's handle rather than the prelude's because a
prelude handle is a compiler list (decision 0406).

**Unix domain sockets** (decision 0190): an address `unix:PATH` listens
on or dials the socket file PATH (`os.net.listen("unix:/tmp/app.sock")`).
`addr` returns the address as given; closing the listener removes the
socket file (once), as Go's does; a listen on an existing file fails
with `Io` (`listen unix PATH: bind: address already in use`); a dial of
a missing file is `Io` (`dial unix PATH: connect: no such file or
directory`) and of a file nobody listens on is `Refused`. In an
attenuated `Net` an entry `unix:PATH` admits exactly that address (the
path keeps its case); host entries never admit a socket and `unix:`
entries never admit a host. FakeNet listens on them in memory. Used by `xo serve`.

**vsock** (decision 0824): on Linux, an address `vsock:CID:PORT` (both
decimal 32 bit numbers) dials an AF_VSOCK stream to port PORT of context
CID: `os.net.dial_timeout("vsock:2:5500", 5s)` reaches the host from a
VM guest. The result is the same `Conn` as a TCP dial's (reads, writes,
`close`, deadlines); its `local_addr` and `remote_addr` are
`vsock:CID:PORT`. Nothing listening on the port is `Refused`; the limit
passing is as for TCP. On other targets the program compiles and the dial
is `Io` (`dial vsock CID:PORT: AF_VSOCK is Linux only`); a malformed
address is `Io` naming the wanted form. `listen` refuses a vsock address
(`Io`). In an attenuated `Net` an entry `vsock:CID:PORT` admits exactly
that address, as `unix:` entries do.

Most code uses `std/http` instead of raw connections.

**Attenuation** (decision 0156): `n.only(hosts)` is a `Net` whose `dial`
and `listen` succeed only for an address whose host matches an entry:
an exact host or IP (`api.example.com`, `127.0.0.1`, compared without
case), `*.example.com` (any subdomain, not `example.com` itself), or
`host:port` (that host and port only). A listen address without a host
(`:8080`) has the host `0.0.0.0`. Any other address fails with
`Denied(addr)` before a name is looked up. An HTTP client made from it
(`http.client(n)`, 4.5) checks each request's host and port (80 or 443
by scheme when the URL has none), and each redirect, failing with
`ClientErr.Connect("denied by Net.only: <host:port>")`; `sql.open` with
an attenuated `Net` fails with `SqlErr.Conn` (the driver dials by
itself, so the list cannot be enforced). `only` on an attenuated `Net`
keeps both lists: an address must pass each. Names are checked as
written, not as resolved: an allowed name that resolves to another
address is allowed. Native builds (`--no-gc`) have it too (decision
0175): a `Net` there is the lists of its attenuations; hosts in dial and
listen addresses and in redirects are lowered ASCII only.

```
let api = os.net.only(["api.example.com"])
let weather = weather.client(api)   // the library can reach api.example.com only
```

### 3.3 Clock (`uses clock`)

`interface Clock[fx: Effects]`: each method `uses fx`, so the effect is
the value's (decision 0652, core 6.3): `os.clock` and a test's fake clock
perform `clock` (`Clock[clock]`); `time.virtual(start)` (section 13) is a
`Clock[()]` and keeps its caller pure.

```
fn (c: Clock) now() -> Time
enum ClockErr { Canceled }

`display` prints `canceled` (decision 0358).

fn (c: Clock) sleep(d: Duration)             // cancellation point; unwinds when cancelled
fn (c: Clock) sleep_or_cancel(d: Duration) -> () ! ClockErr
    // like sleep, but cancellation is Err(Canceled) instead of an unwind
fn (c: Clock) since(t: Time) -> Duration
```

`sleep_or_cancel` lets a function return cancellation as its own error
(core 7.2, decision 0088):

```
fn backoff(clock: Clock, d: Duration) -> () ! FetchErr uses clock {
  match clock.sleep_or_cancel(d) {
    Ok(_) => Ok(())
    Err(Canceled) => Err(FetchErr.Cancelled)
  }
}
```

### 3.4 Rand (`uses rand`)

Cryptographically secure for real capabilities, seeded and deterministic in
tests. `interface Rand[fx: Effects]`: each method `uses fx`, so the
effect is the value's (decision 0652, core 6.3): `os.rand` and a test's
`t.rand` are `Rand[rand]`; a program's own Rand whose methods perform
nothing is a `Rand[()]` and keeps its caller pure.

```
fn (r: Rand) int(lo: Int, hi: Int) -> Int    // in [lo, hi)
fn (r: Rand) float() -> Float                // in [0, 1)
fn (r: Rand) bool() -> Bool
fn (r: Rand) bytes(n: Int) -> Bytes
fn (r: Rand) shuffle[T](xs: List[T]) -> List[T]
```

Native builds (`--no-gc`, decision 0083) draw `int`, `float`, `bool` and
`bytes` from a ChaCha8 keystream per worker thread (Go's chacha8rand, with fast
key erasure), seeded from the operating system's generator (`getentropy`,
`getrandom`) and never repeated in a forked child (decision 0669);
`bytes` takes 8 bytes a word and zeroes each word it takes in the buffer
(decision 0700), so std/crypto's keys and nonces need no system call
either. `shuffle` draws one `int` per
step as on the Go backend, so a test's seeded shuffle is the same
(decision 0107). `shuffle` is derived from `int` on every backend, for a
program's own Rand too: Fisher-Yates from the end with that value's
`int`; a `shuffle` method the type declares is not called (decision
0307).

### 3.5 Env (`uses env`)

```
enum EnvErr { Missing(name: Str) }

`display` prints `NAME is not set` (decision 0358).

fn (e: Env) get(name: Str) -> Str?
fn (e: Env) vars() -> Map[Str, Str]
fn (e: Env) args() -> List[Str]              // without the program name
fn (e: Env) program() -> Str
fn (e: Env) home() -> Str ! EnvErr
fn (e: Env) only(names: List[Str]) -> Env   // attenuation (below)
fn (e: Env) config_dir() -> Str ! EnvErr     // where configuration goes (below)
fn (e: Env) cache_dir() -> Str ! EnvErr
fn (e: Env) hostname() -> Str              // Go's os.Hostname; "" where the system cannot say (WASI)
fn (e: Env) local_app_data() -> Str ! EnvErr // Windows' FOLDERID_LocalAppData (below)
```

`local_app_data()` (decision 0584) is Windows' local application data
folder from SHGetKnownFolderPath(FOLDERID_LocalAppData), as Go's
`windows.KnownFolderPath`, not the `%LOCALAPPDATA%` variable, with `/`
separators; `Missing("LocalAppData")` on other OSes. `only` does not narrow
it (it is not a variable); a FakeEnv answers its `LOCALAPPDATA`.

`program()` is the name the program was started with (argv[0]), and
`home()` the home directory (`HOME`; on Windows `USERPROFILE`, read when
the `Env` admits `HOME`); on Windows both use `/` separators (3.1).

`config_dir()` and `cache_dir()` (decision 0163) are read through the
`Env`, so attenuation and fakes apply: `XDG_CONFIG_HOME` (or
`XDG_CACHE_HOME`) when it holds an absolute path (`/x`, or `C:/x`), on
every OS; else
`<home>/.config` (`<home>/.cache`) on Linux and other Unix systems,
`<home>/Library/Application Support` (`<home>/Library/Caches`) on macOS,
`%AppData%` (`%LocalAppData%`) on Windows, with `/` separators. A
missing home is `Err(Missing("HOME"))` (as `home()`), a missing Windows
variable `Err(Missing("AppData"))`. The program adds its own directory:
`os.fs.sub(os.env.config_dir()? + "/mytool")`. Every backend (the
native ones read `HOME` for the home directory).

`e.only(names)` (decision 0156) is an `Env` that reads only the listed
variables: `get` of another name is `None`, `vars` holds only listed
names, and `home` is `Err(Missing("HOME"))` unless `HOME` is listed;
`args` and `program` are unchanged. Attenuating again keeps both lists.
On Windows names match without ASCII case, as its environment compares
them (`only(["PATH"])` admits `Path`). Native builds have it too
(decision 0172).

### 3.6 Stdio (`uses stdio`)

```
enum IoErr { Closed, Io(msg: Str), Canceled, Timeout }

`display` prints `closed`, MSG for `Io`, and `canceled` (decision 0358).

fn (s: Stdio) print(text: Str)               // write errors are ignored
fn (s: Stdio) println(text: Str)
fn (s: Stdio) eprint(text: Str)
fn (s: Stdio) eprintln(text: Str)
fn (s: Stdio) write(data: Bytes) -> () ! IoErr
fn (s: Stdio) read_line() -> Str? ! IoErr    // None at end of input
fn (s: Stdio) read_all() -> Str ! IoErr
fn (s: Stdio) lines() -> List[Str] ! IoErr   // reads all input

// terminals and binary input (decision 0162)
fn (s: Stdio) stdin_is_tty() -> Bool         // also stdout_is_tty, stderr_is_tty
fn (s: Stdio) width() -> Int?                // columns of the terminal; None without one
fn (s: Stdio) read_secret(prompt: Str) -> Str? ! IoErr   // a line without echo (passwords)
fn (s: Stdio) raw_input(on: Bool) -> Bool              // keys as typed (decision 0581)
fn (s: Stdio) read_bytes(max: Int) -> Bytes? ! IoErr     // any bytes; None at end of input
fn (s: Stdio) read_all_bytes() -> Bytes ! IoErr
fn (s: Stdio) size() -> TermSize?                        // rows and columns (task #2226)
fn (s: Stdio) set_read_deadline(clock: Clock, t: Time?)  // reads past t: IoErr.Timeout
fn (s: Stdio) screen_mode(alt: Bool, cursor: Bool) -> Bool  // restored on every way out
fn (s: Stdio) mouse_mode(mode: Int, focus: Bool) -> Bool    // 1000, 1002, 1003 or 0; restored too
fn (s: Stdio) pause_modes(paused: Bool) -> Bool             // std/term's suspend
```

The reads of standard input are cancellation points while they wait: a
cancelled task, and every reader once a stop is requested (core 7.5), gets
`Err(IoErr.Canceled)` at once. Input read after a reader gave up is kept
for the next read (decision 0088). The native backends read standard
input the same way (decision 0102); a test binary's standard input is
empty there.

Terminals (decision 0162), on every backend:

- `stdin_is_tty`, `stdout_is_tty`, `stderr_is_tty` tell whether the
  stream is a terminal (a terminal's settings can be read: termios on
  Unix, a console mode on Windows); a pipe, a file, or `/dev/null` is not.
- `width()` is the columns of the terminal on standard output, else
  standard error, else standard input; `None` when none is a terminal.
  `COLUMNS` is not read (it is a variable: read it through `Env`).
- `read_secret(prompt)` writes `prompt` to standard error, turns the
  terminal's echo off while it reads a line of standard input (as
  `read_line`), restores it (also when the read is cancelled), and then
  writes the newline the user typed, which was not echoed. When standard
  input is not a terminal it reads a line without touching anything.
- `raw_input(true)` sets standard input's terminal to raw input
  (decision 0581): each byte arrives as it is typed (`read_bytes(1)`
  returns a key with no Enter), nothing is echoed, the terminal does no
  line editing, and ctrl-c and ctrl-z arrive as bytes 3 and 26 instead of
  signals; output is unchanged (`println` still starts the next line at
  its first column). `raw_input(false)` restores the settings. It returns
  true when standard input is a terminal it set, false otherwise (a
  pipe, a file, a test's `FakeStdio`, WASI, FreeBSD for now). The
  settings are also restored when the program exits, returns from
  `main`, faults or crashes, so no way out leaves the terminal raw (a
  signal sent from outside, such as SIGKILL, is not covered). Arrow and
  function keys arrive as the terminal's escape sequences (`ESC [ A` for
  up); decoding them is the program's (Windows: the console's virtual
  terminal input sends the same sequences).
- `size()` is the terminal's `TermSize{rows, cols}`, found as `width()`
  finds its terminal; `None` when none is. A program that redraws on a
  resize subscribes to `Signal.WindowChange` with `Proc.notify` (3.7)
  and calls `size()` again when it arrives (Go's x/term GetSize with
  signal.Notify(SIGWINCH)).
- `set_read_deadline(clock, t)` bounds every read of standard input
  (task #2226; Go's SetReadDeadline, as `Pty.set_read_deadline`): a read
  that would wait past `t` fails with `Err(IoErr.Timeout)` (`i/o
  timeout`), and so does every later one until the deadline moves;
  input already there is returned first, and input that arrives later
  stays for the next read. A time already past polls: a read returns
  what is there or times out at once. `None` removes the deadline. With
  `raw_input(true)` it reads keys with a timeout (an escape key alone
  against the start of an escape sequence).
- `mouse_mode(mode, focus)` (decision 0822 stage 3, task #2232) turns on
  mouse reports, mode 1000 (presses, releases, the wheel), 1002 (and
  drags) or 1003 (and every move), each in SGR's encoding (`CSI ?1006h`),
  or off with 0, and focus events (`CSI ?1004h`), writing only what
  changes. The runtime turns them off on every way out, as screen_mode's.
  `pause_modes(true)` keeps raw input or echo off and the screen and
  mouse modes, then restores the terminal as a way out does;
  `pause_modes(false)` puts them back (std/term's `suspend`, 15.5). Both
  return false when there is no terminal; FakeStdio writes mouse_mode's
  sequences to its output and never pauses.
- `screen_mode(alt, cursor)` (decision 0822 stage 2, task #2231) puts
  standard output's terminal on the alternate screen (`CSI ?1049h`) or
  back on the main one (`CSI ?1049l`) and hides (`CSI ?25l`) or shows
  (`CSI ?25h`) the cursor, writing only what changes, after what print
  buffered. The runtime puts back the main screen and the cursor on
  every way out (main returning, `Proc.exit`, a fault, a crash, a
  SIGTERM), as it restores raw input; `raw_input(false)` leaves the
  screen mode alone. On Windows it turns on the console's VT output
  (ENABLE_VIRTUAL_TERMINAL_PROCESSING) first and restores the console's
  mode on the way out. It returns false and writes nothing when standard
  output is not a terminal. FakeStdio writes the sequences to its
  output while its streams are terminals (`set_tty`, `set_size`).
- `read_bytes(max)` returns at most `max` bytes (at most 1 MiB) of
  standard input as they arrive, any bytes, `None` at the end;
  `read_all_bytes()` the rest of the input. They share the input buffer
  of `read_line` and `read_all`, so text and binary reads can be mixed.
- Targets without terminal support (wasip1, js, plan9, Linux on mips and
  ppc) report no terminal and read secrets with echo on.

### 3.6a Secrets (`uses secrets.read` / `secrets.write`)

`os.secrets` is the user's secret stores (decision 0584), one member per
OS store, `None` on an OS without it:

```
interface Secrets {
  fn keyring(self) -> Keyring?                // the Linux kernel keyring
  fn keychain(self) -> Keychain?              // the macOS login keychain
  fn dpapi(self) -> Dpapi?                    // Windows' Data Protection API
  fn only(self, stores: List[Str]) -> Secrets // keep the named stores
}
```

`only(["keyring"])` keeps the keyring, `only(["keychain"])` the keychain,
`only(["dpapi"])` DPAPI; an `Os` literal without `secrets`
holds `only([])`, so every store is `None` (decision 0585).

`Keyring` (keyrings(7)) names keyrings and keys by serial number:
`user_persistent()` is the keyring Go's azidentity uses (the persistent
keyring linked to the user keyring, else the user keyring);
`add(ring, kind, desc, payload)` adds or updates a key and returns its id;
`search(ring, kind, desc)` finds one; `read(id)` is its payload;
`unlink(id, ring)` removes it from the ring. Errors are `KeyErr`:
`NotFound` (ENOKEY, ENOENT), `Expired`, `Revoked`, `Denied` (EACCES,
EPERM), `Io(msg)`. A container whose seccomp profile blocks keyctl reports
`Denied` or `Io`.

`Keychain` (macOS, Security.framework's SecItem calls, as Go's
keybase/go-keychain) holds generic passwords by service and account:
`get_generic(service, account)` is the data or `None`;
`set_generic(service, account, data)` updates the item's data, or adds the
item when there is none; `delete_generic(service, account)` removes it (a
missing item or keychain is not an error). Errors are
`KeychainErr { status, msg }`: the OSStatus and SecCopyErrorMessageString's
text, displayed as `keychain: MSG (STATUS)`. It is `None` off macOS and on
the Go backend (no cgo). The framework is loaded at the first call, so a
program that reads no keychain does not load it.

`Dpapi` (Windows, crypt32's CryptProtectData and CryptUnprotectData for
the current user, no description, no prompt, CRYPTPROTECT_UI_FORBIDDEN, as
Go's callers of golang.org/x/sys/windows) protects blobs the caller keeps:
`protect(data, entropy = b"")` is the blob, `unprotect(blob, entropy =
b"")` the data, which only the same user on the same machine can recover,
with the same entropy. Errors are `DpapiErr { code, msg }`: the Win32 error
(GetLastError) and its system text, displayed as `dpapi: MSG (CODE)`. It is
`None` off Windows; the Go backend calls the same functions through
syscall's lazy DLLs.

### 3.7 Proc (`uses proc`)

```
struct ProcOutput { code: Int, stdout: Bytes, stderr: Bytes, usage: ProcUsage = ProcUsage{user: 0s, system: 0s, max_rss: 0} }
enum ProcErr { NotFound(cmd: Str), Io(msg: Str), Canceled, Denied(cmd: Str), Timeout }

`display` prints `CMD: executable file not found`, MSG for `Io`, `canceled`,
and `denied by Proc.only: CMD` (decision 0358).

fn (p: Proc) exit(code: Int) -> Never        // exits immediately; defer blocks do not run
fn (p: Proc) set_grace(d: Duration)          // time between stop requested and cancel (default 30s)
fn (p: Proc) run(cmd: Str, args: List[Str]) -> ProcOutput ! ProcErr
fn (p: Proc) only(cmds: List[Str]) -> Proc   // attenuation (below)
fn (p: Proc) cmd(name: Str, args: List[Str] = []) -> Cmd       // a command, not started (3.8)
fn (p: Proc) pipeline(cmds: List[Cmd]) -> ProcOutput ! ProcErr // (3.8)
fn (p: Proc) kill(pid: Int, signal: Str = "TERM") -> () ! ProcErr  // signals another process
fn (p: Proc) notify(signals: List[Signal]) -> Chan[Signal]    // decision 0407
fn (p: Proc) stop_notify(c: Chan[Signal])
fn (p: Proc) ignore(signals: List[Signal])   // Go's signal.Ignore; none: every signal
fn (p: Proc) ignored(s: Signal) -> Bool      // Go's signal.Ignored
fn (p: Proc) reset(signals: List[Signal])    // Go's signal.Reset; none: every signal
fn (p: Proc) request_stop()
fn (p: Proc) detach() -> () ! ProcErr         // setsid(2) of this process; EPERM is success; no-op on Windows/WASI (decision 0829)
fn (p: Proc) pid() -> Int                    // this process's ID (0 under WASI); decision 0410
fn (p: Proc) ppid() -> Int                   // the parent's ID (0 under WASI)
fn (p: Proc) usage() -> ProcUsage            // this process's CPU time and peak memory; decision 0426
fn (p: Proc) children_usage() -> ProcUsage   // the waited children's
fn look_path(env: Env, fs: Fs, name: Str) -> Str ! ProcErr uses (env, fs.read)
    // Go's exec.LookPath through env's PATH and fs (decision 0606), below
fn expand_env(env: Env, s: Str) -> Str uses env   // os.ExpandEnv through env: s.expand with env's values, "" when unset
fn temp_dir(env: Env) -> Str uses env        // os.TempDir through env: TMPDIR, else /tmp (Windows: TMP, TEMP, USERPROFILE, C:/Windows)

struct ProcUsage { user: Duration, system: Duration, max_rss: Int }
enum Signal { Hangup, Interrupt, Quit, Terminate, User1, User2, WindowChange, Continue, TerminalStop }
```

**look_path** (decision 0606, Go's `exec.LookPath`) finds a command
without running it: a name with a `/` (or `\` on Windows) is tried as
it is; otherwise each entry of `env`'s PATH (split on `:`, `;` on
Windows; an empty entry is `.`) joined with the name, and the first
regular file with an execute bit wins (on Windows the name with an
extension, then each of `.com`, `.exe`, `.bat`, `.cmd`, with no execute
bit). A miss is `NotFound(name)`, and so is a result relative to the
working directory, as Go's ErrDot refuses it. It is a free function
over `Env` and `Fs`, not a `Proc` method, so no program's own `Proc`
type changes, and an attenuated `Fs` limits what it sees.

**Signals** (decision 0407, Go's `os/signal`): `notify(signals)` returns a
channel that receives each listed signal as it arrives; it holds one
pending signal of each listed kind and drops a repeat while one is
pending, as Go drops a send to a full channel. Several subscriptions to
one signal each receive it. While any subscription lists `Interrupt`
(or `Terminate`), that signal no longer starts the shutdown of core 7.5:
the program decides, and other signals keep their default (a `Hangup`
subscription leaves Ctrl-C alone). A subscribed `Quit` replaces the task
dump. `stop_notify(c)` ends c's subscription, closes c, and gives each
signal with no subscription left its default back (Hangup, User1 and
User2 end the program then, as they do unsubscribed). `ignore(signals)`
(Go's `signal.Ignore`) takes the listed signals out of every
subscription and ignores them, so an ignored `Interrupt` or `Terminate`
no longer starts the shutdown; a later `notify` listing one takes it
again. `ignored(s)` says whether `s` is ignored now, by `ignore` or
inherited (a program started under `nohup`). `reset(signals)` (Go's
`signal.Reset`) takes them out of every subscription and gives them
their default back, an ignore undone. An empty list names every
signal. On Windows and WASI `ignore` and `reset` do nothing and
`ignored` answers false. `request_stop()`
starts core 7.5's phase 1 as the first signal does, so a program that
took over Interrupt shuts down the same way (on wasm, which has no
signals, it is the only way to start it; decision 0447 R2j):

```xo
let sigs = os.proc.notify([Signal.Interrupt, Signal.Terminate, Signal.Hangup])
loop: while true {
  match sigs.recv() {
    Some(Signal.Hangup) => reload(os)
    Some(_) => {
      log.info("shutting down")
      os.proc.request_stop()       // servers stop accepting and drain
      break loop
    }
    None => break loop
  }
}
```

On Windows Ctrl-C and Ctrl-Break are `Interrupt`, and the console's close,
a logoff and a system shutdown are `Terminate` (Go's mapping); the other
kinds are accepted and never arrive. A test's FakeProc gives a channel
that receives nothing.

`usage()` (decision 0426; Go's `syscall.Getrusage(RUSAGE_SELF)`) is
this process's CPU time in user mode and in the kernel and its peak
resident set in bytes on every system (Linux reports KiB, converted);
`children_usage()` is the same for the children the program has waited
for (`run`, `pipeline`, `Child.wait`; `RUSAGE_CHILDREN`), the largest
child's peak as `max_rss`. On Windows `usage` reads `GetProcessTimes` and
the peak working set, and the runtime adds each waited child's times
and peak to the children's totals, which Windows does not keep (the Go
backend's totals have the times only: `max_rss` 0). WASI answers zeros.
FreeBSD samples the resident set on clock ticks, so a process that exits
before its first tick reports `max_rss` 0.
An attenuated `Proc` answers as the real one: it is the process's own
state, as `pid`. A test's FakeProc answers with the real process's.

A child's own usage (decision 0426's addendum; Go's
`ProcessState.UserTime`, `SystemTime` and `SysUsage`) is
`ProcOutput.usage` of `run`, `pipeline` and `Cmd.output`, and
`Child.wait_usage()`'s: its CPU time in user mode and in the kernel and
its peak resident set in bytes, read as it is waited for (`wait4`'s
rusage; on Windows `GetProcessTimes` and the peak working set of its
handle). A pipeline's adds its commands' times and keeps the largest
peak. Unlike `children_usage`, whose `max_rss` is the largest of every
child waited for, each child's is its own. A ProcOutput built as a
literal, a FakeProc's output, and WASI have zeros; the Go backend's
`max_rss` is 0 on Windows (os/exec closes the handle first).

`detach()` (decision 0829) starts a new session with no controlling
terminal from inside the running program (setsid(2)): the process becomes
a session leader. EPERM (it is already a process group leader) is
success, another failure is `ProcErr.Io` with the system's text, and it
is a no-op on Windows and WASI. A test's FakeProc succeeds.

`kill` (decision 0190) sends the named signal to the process `pid`: one
of `HUP`, `INT`, `QUIT`, `KILL`, `TERM`, `USR1`, `USR2`, `CONT`, `STOP`
(the names of `kill -l` without `SIG`; another name is
`Io("unknown signal \"NAME\"")`). A `pid` of 0 or less (a process group
for kill(2)) is `Io("invalid process id N")` and nothing is sent. A
failure is `Io` with the system's text (`no such process`, `operation
not permitted`). An attenuated `Proc` sends signals only when every list
names `"kill"` (`os.proc.only(["kill"])`), else `Denied("kill")`. Record
and replay record it (`proc.kill`). Where the system has no signals
(Windows), only `KILL` is sent: it ends the process with the status
137 (128 plus SIGKILL's number, as on Unix), and another name is
`Io("signal NAME is not supported on this system")`. Used by `xo dump` (toolchain 11.4) to ask a
running program for its task tree.

`p.only(cmds)` (decision 0156) is a `Proc` whose `run` fails with
`Denied(cmd)` for a command not listed (compared as written: `git` and
`/usr/bin/git` are different entries); `exit` and `set_grace` are
unchanged. A `Cmd` made by an attenuated `Proc` keeps its lists (3.8).
Native builds have it too (decision 0172).

The native backends run commands with `posix_spawn` (on Windows
`CreateProcessW`, decision 0197), reading the output on the event loop;
cancelling the task kills the command (decision 0107). On Windows a
command name without `\`, `/`, or `:` is looked up in `PATH` (`;`
separated) with the extensions of `PATHEXT`, as Go's exec.LookPath; the
arguments are quoted for the command line as Go's syscall.EscapeArg
does, and also when they hold a line end or another space character
(the MSYS2 and Cygwin runtimes split there).
A program that resolves to a `.bat` or `.cmd` file (either case; the name
Windows opens, so `a.bat .. ` is one) runs as `cmd.exe /e:ON /v:OFF /d /c`
from the system directory with a command line quoted for cmd.exe (task
#872, Rust's fix of CVE-2024-24576): every argument reaches the batch
file's program as written, a `"`, `&`, `|`, `<`, `>` or `^` in it runs
nothing, and `%VAR%` is not expanded (`!VAR!` neither: delayed expansion
is off). An argument with a line end or a NUL, which cmd.exe cannot be
given safely, is `ProcErr.Io` ("batch file arguments are invalid") and
nothing runs. A `"` in an argument is written as two, which the Microsoft
C runtime (2008 and later) reads back as one inside a quoted argument; a
program that splits its command line by the older rule
(CommandLineToArgvW, a Go program) can see such an argument split.
An Xo program on Windows splits its own command line (`Env.args`) by the C
runtime's rules: two quotes inside a quoted part are one quote and the
quoted part goes on (it was CommandLineToArgvW's rule, where it ended).

Returning `Err` from `main` prints the error with its frames to standard error
and exits with status 1. Prefer that over `exit` for failures.

### 3.8 Commands, children, and pipelines

Status: implemented on the Go backend and its fakes (decision 0161,
2026-10-11) and natively (decision 0172, 2026-10-11: `posix_spawn` in
the C runtime, pipes on the event loop; FakeProc in native test
binaries).

```
struct Cmd {}                                 // a command that has not run; a value
fn (c: Cmd) dir(path: Str) -> Cmd             // working directory (relative: to the program's)
fn (c: Cmd) env(e: Env) -> Cmd uses env       // the child's environment is exactly e.vars()
fn (c: Cmd) set_env(name: Str, value: Str) -> Cmd
fn (c: Cmd) stdin(data: Bytes) -> Cmd         // its standard input
fn (c: Cmd) stdin_null() -> Cmd               // standard input is the null device (decision 0829)
fn (c: Cmd) stdin_file(path: Str) -> Cmd      // standard input streams from a file (decision 0829)
fn (c: Cmd) stdout_file(path: Str, append: Bool) -> Cmd // standard output is a file, truncated or appended (decision 0829)
fn (c: Cmd) stderr_file(path: Str, append: Bool) -> Cmd // standard error is a file, truncated or appended (decision 0829)
fn (c: Cmd) wait_delay(d: Duration) -> Cmd    // bounds draining output pipes after the child exits (decision 0829)
fn (c: Cmd) kill_on_parent_exit() -> Cmd      // SIGKILL the child when the parent thread exits: Linux, FreeBSD (decision 0829)
fn (c: Cmd) inherit() -> Cmd                  // standard streams are the program's (the terminal)
fn (c: Cmd) merge_stderr() -> Cmd             // standard error into the standard output stream
fn (c: Cmd) new_group() -> Cmd                // start in its own process group (decision 0739)
fn (c: Cmd) output() -> ProcOutput ! ProcErr uses proc   // run to the end, collect the streams
fn (c: Cmd) run() -> Int ! ProcErr uses proc            // run on the terminal; the exit status
fn (c: Cmd) spawn() -> Child ! ProcErr uses proc        // start; returns at once

struct Child {}                               // a started command; a handle
fn (c: Child) pid() -> Int
fn (c: Child) write(data: Bytes) -> () ! ProcErr uses proc        // to its standard input
fn (c: Child) close_stdin()
fn (c: Child) read(max: Int) -> Bytes? ! ProcErr uses proc        // its output; None at the end
fn (c: Child) read_err(max: Int) -> Bytes? ! ProcErr uses proc    // its error stream
fn (c: Child) read_line() -> Str? ! ProcErr uses proc             // a line of its output
fn (c: Child) set_read_deadline(clock: Clock, t: Time?) uses clock // decision 0611: Go's SetReadDeadline on its pipes
fn (c: Child) wait() -> Int ! ProcErr uses proc                   // closes its input; the status
fn (c: Child) wait_usage() -> (Int, ProcUsage) ! ProcErr uses proc // wait, and the child's own usage
fn (c: Child) kill()
fn (c: Child) kill_group(signal: Str = "TERM") -> () ! ProcErr uses proc // its group; needs new_group (0739)
```

```
fn changed_files(p: Proc, repo: Str) -> List[Str] ! ProcErr uses proc {
  let out = p.cmd("git", ["status", "--porcelain"]).dir(repo).output()?
  (out.stdout.to_str() ?? "").lines().filter(fn(l) { !l.is_empty() })
}

fn edit(p: Proc, env: Env, path: Str) -> Int ! ProcErr uses (proc, env) {
  let editor = env.get("EDITOR") ?? "vi"
  p.cmd(editor, [path]).run()?   // the editor gets the terminal
}

fn follow(p: Proc, out: Stdio) -> () ! ProcErr uses (proc, stdio) {
  let child = p.cmd("tail", ["-f", "app.log"]).spawn()?
  while let Some(line) = child.read_line()? {
    out.println("log: ${line}")
  }
}
```

- `cmd` builds; nothing runs until `output`, `run`, `spawn`, or
  `pipeline`. The builder methods return a changed copy, so a `Cmd`
  can be prepared once and run several times.
- Environment: without `env`, the child inherits the program's
  environment (as `run`). `env(e)` replaces it with exactly the
  variables `e.vars()` shows when `env` is called, so an attenuated
  `Env` narrows it: `p.cmd("make").env(os.env.only(["PATH", "HOME"]))`.
  `set_env` adds or replaces one variable on top of either.
- Standard input: the `stdin` data, else the file at `stdin_file`
  (opened read-only before the child starts and read by the child
  directly, no bytes held in memory; an open failure is `ProcErr.Io`
  "open PATH: ..." and nothing runs), else the program's own with
  `inherit`, else the null device with `stdin_null`, else empty for
  `output` and `run`'s terminal, and a pipe written with `Child.write`
  for `spawn` (closed by `close_stdin` or `wait`). Standard output and
  error: collected by `output`, the program's own with `run` or
  `inherit`, a file with `stdout_file` or `stderr_file` (parent opens
  path before the child starts: truncated, or appended when `append` is
  true, mode 0666 before the umask; a failure is `ProcErr.Io` "open
  PATH: ..." and nothing runs), pipes read with `Child.read` and
  `read_err` for `spawn`. A redirected stream is not collected and is
  not a pipe (`Child.read`/`read_err` give the not-a-pipe `Io` error).
  `merge_stderr` sends the error stream into the output stream
  (`output`'s `stderr` is then empty) or into the `stdout_file`;
  `stderr_file` takes precedence over `merge_stderr` (decision 0829).
- `wait_delay(d)` bounds how long `output`, `run` and `pipeline` drain a
  child's output pipes after the child has exited (Go's `Cmd.WaitDelay`):
  when all the children have exited and the pipes are still open (a
  grandchild inherited them, for example), they are closed after `d` and
  what was read is returned; `0s`, the default, waits until they close.
  A canceled task still kills its children and closes the pipes at once
  (decision 0744). `Proc.set_grace` is the program's stop grace, not a
  per-command delay.
- `kill_on_parent_exit()` asks the kernel to send SIGKILL to the child
  when the parent thread exits (Go's `SysProcAttr.Pdeathsig`): Linux
  `prctl(PR_SET_PDEATHSIG, SIGKILL)` and FreeBSD `procctl(P_PID, 0,
  PROC_PDEATHSIG_CTL, SIGKILL)`. On macOS, Windows and WASI the command
  does not start: it fails with `ProcErr.Io("kill_on_parent_exit is not
  supported on this system")`.
- Exit status: the child's exit code; a child ended by a signal is 128
  plus the signal number. On Windows `Child.kill` (and cancellation)
  ends the child with the status 137, as SIGKILL does on Unix.
- Process groups (decision 0739): `new_group` starts the child in a new
  process group whose id is its pid, and `kill_group(signal)` signals
  every process in it (`kill(-pid)`), so a shell's own children stop
  with it. `kill_group` fails with `ProcErr.Io` for a child started
  without `new_group`, for an unknown signal name (`Child.kill`'s), and
  on Windows (no process groups). The group stays signalable after
  `wait`. `Proc.kill` still refuses a pid of 0 or less (decision 0190).
  A group child started with `inherit` is not the terminal's foreground
  group, so the terminal's Ctrl-C does not reach it.
- `read` returns at most `max` bytes (at most 1 MiB) as they arrive and
  `None` at the end of the stream; `read_line` strips `\n` and `\r\n`.
  Reads and `wait` are cancellation points; cancelling the task that
  spawned a child kills it. Reading a stream that is not a pipe
  (inherited or merged) is `Io`. A child that fills one pipe while the
  program waits on the other stops: read both from separate tasks, or
  merge them.
- Read deadline (decision 0611; Go's `os.File.SetReadDeadline` on the
  child's pipes, the shape of `Conn.set_read_deadline`, decision 0430):
  `set_read_deadline(clock, Some(t))` makes `read`, `read_err` and
  `read_line` fail with `Timeout` (`i/o timeout`) when they would wait
  past `t`, and every later read too until the deadline moves; one whose
  deadline has already passed fails at once, even with output waiting in
  the pipe. Bytes `read_line` already read ahead (a whole line, or the
  start of one read before a timeout) are still returned, so a timed out
  `read_line` loses nothing. `None` removes the deadline; a deadline set
  while a read waits applies to it. The child keeps running: a barge in
  (stop a child that stays silent) is `Err(Timeout)` then `kill`. A
  `FakeProc` child's reads never wait and ignore the deadline.
- `pipeline(cmds)` connects each command's standard output to the next
  one's input, runs them together, and returns the last one's output,
  the error streams of all of them in command order, and the status of
  the rightmost command that failed (bash's `pipefail`), else 0. The
  first command's `stdin` data feeds the pipeline; `merge_stderr` on a
  command sends its errors down the pipe. An empty list is an empty
  output.
- Attenuation (decision 0156): every command is checked against the
  lists of the `Proc` that made it before it starts (`Denied(name)`);
  for a pipeline, every command before any starts.
- Tests: `FakeProc.cmd` builds commands answered by `on_run(name, out)`,
  as `run` is (the standard input is ignored): `output` returns it,
  `run` writes its streams to the test's `FakeStdio` and returns its
  code, `spawn` gives a `Child` reading it (`pid` is 0, `write` and
  `kill` do nothing), and `pipeline` gives the last command's output
  with the error streams and failing statuses of all. A command with no
  `on_run` is `NotFound`.
- Record and replay (toolchain 11.3) record `output`, `run`, and `pipeline`;
  a `Child`'s reads are not recorded yet.
- Native builds (decision 0172) differ in what cancellation does to a
  running command: the command is killed when the cancelled task waits
  on it (`output`, `run`, `pipeline`, `Child.wait`, `Child.read`), and
  that call is `Canceled` (the Go backend kills it at once and its
  `wait` gives the status 137). An attenuated `Proc` or `Env` debugs as
  `<proc>` or `<env>`, without its lists.

---

## 4. std/http

### 4.1 Routing

```
pub fn router() -> Router
fn ([var] r: Router) handle[E: Error, fx: Effects](pattern: Str, h: fn(Request) -> Response ! E uses fx) uses fx
fn ([var] r: Router) handle_stream[E: Error, fx: Effects](pattern: Str, h: fn(Request, BodyReader) -> Response ! E uses fx) uses fx
    // the body read as h asks (decision 0310); req.body is empty
fn ([var] r: Router) wrap[E: Error, fx: Effects](m: fn(Request, Next) -> Response ! E uses fx) uses fx
fn ([var] r: Router) mount(prefix: Str, sub: Router)   // sub's routes under prefix, behind sub's middleware
fn ([var] r: Router) not_found[E: Error, fx: Effects](h: fn(Request) -> Response ! E uses fx) uses fx            // the 404's response
fn ([var] r: Router) method_not_allowed[E: Error, fx: Effects](h: fn(Request) -> Response ! E uses fx) uses fx   // the 405's; Allow added when missing
fn (r: Router) call(req: Request) -> Response      // in process dispatch, for tests
fn serve_component(r: Router)                      // answers a wasi:http component's request; on the wasm backend the build's output is that component (decision 0447); faults elsewhere
    // a wasi:http component's Client (decision 0447): send and open go through the host; the whole request and response are held, so a request
    // blocks the instance, a piped body is read first, trailers are refused, and with_roots and with_cert fail because the host does TLS
    // in a component a handle_stream route reads the request body from the host as it arrives, and BodyReader.trailers has the
    // request's declared trailers; http.stream's body goes to the host as it is written (the head with the first write or flush,
    // its Content-Type detected from those bytes when missing), and its set_trailer trailers follow it
type Next = fn(Request) -> Response
```

- Registering a handler or middleware counts as performing its effects, so the
  function that builds the router declares them. This is where capabilities
  are captured.
- Pattern: `"[METHOD ]/path"`. Segments: literal, `{name}` (any non-empty
  segment), `{name:Int}` (must parse as `Int`, else 400 before the handler
  runs), `{name...}` (the rest of the path, from its segment on, a trailing
  slash included; it needs that segment, so `/f/{p...}` does not match
  `/f`). Without a method, any method matches. A pattern ending in `/` is a
  subtree (`/dir/` matches `/dir/` and everything below it); `{$}` as the
  last segment matches only the path ending there (`/{$}` is `/` alone).
  Any other pattern is an exact path: `GET /healthz` does not match
  `/healthz/`. A `GET` pattern also takes `HEAD` requests (the handler sees
  the method `HEAD`; the server sends the headers and no body). Matching is
  Go 1.22's ServeMux (std/changes/http.md
  2026-11-10): a route of the request's method wins over a `GET` route
  for a `HEAD` request, which wins over a route of any method; among
  those, the most specific route wins (`GET /{id}/` over `GET /`, in
  either order). Methods are case-sensitive, as Go's: `get /a` and
  `GET /a` are two routes, and `new_request` keeps the method it is
  given. An empty segment in a pattern without a method (`/a//b`) is
  Go's reading of it, a segment matching any one non-empty segment
  (`/a/x/b`, not `/a/b`); a pattern drops one leading slash, so `//foo`
  is that empty segment and then `foo`, a route beside `/foo`. A request
  path is cleaned (`/a/../b`, `//b`) and answered with a 307 to the clean
  path, except a `CONNECT`'s, which is matched as sent (the 307 that adds
  a trailing slash still applies; an empty path, `CONNECT h:443`, matches
  no route and is 404); there an empty segment between two
  slashes matches a `{name}` or empty segment, as Go's ServeMux. A conflict's message names each pattern as it
  was written. A request
  target `*` is 400 with `Connection: close` (the server answers
  `OPTIONS *` itself, before the Router). Registering a route that
  conflicts with one already registered faults, as Go's `Handle`
  panics: `http: pattern "P" conflicts with pattern "Q":` and Go's
  reason, for two patterns matching the same requests (`/a/{x}` and
  `/a/{y}`), or some requests each with neither more specific
  (`/a/{x}` and `/{y}/b`; `GET /` and `/any/{v}`, whose method is more
  general but path more specific). `mount` checks the mounted routes
  the same way.
  Plain strings: `"GET /users/{id:Int}"`; a space or tab ends the method.
  The path matched is the request's escaped path (Go's
  `URL.EscapedPath`), each segment unescaped once, so `%2F` stays inside
  its segment (`/files/a%2Fb` gives `name` `a/b`) and `%2561` is `%61`; a
  `{name...}` value is unescaped once.
- `handle` and `handle_stream` fault on a pattern Go's ServeMux refuses
  (as Go's `Handle` panics), with `http: parsing "PATTERN": ` and Go's
  reason: an empty pattern, a method that is not a token, a path without
  `/`, a method with an unclean path (`GET /a//b`), a wildcard segment
  not `{...}` as a whole, an empty or non-identifier name, a duplicate
  name, `{name...}` or `{$}` not last, a host with `{`. They fault too on a
  pattern that conflicts with one already added, with Go's `http: pattern
  "P1" conflicts with pattern "P2":` text. `try_handle` and
  `try_handle_stream` return both as `Err(http.PatternErr)` with the same
  text and add nothing; `http.check_pattern(pattern)` returns the parse
  error alone (ADR 0798).
- Host patterns (ADR 0798, Go's ServeMux): `[METHOD ][HOST]/[PATH]`, such
  as `example.com/a` or `GET api.example.com/{id}`. A request routes on its
  Host without the port (the URL's host and port for a request built with
  `new_request`; a CONNECT's Host with its port, as Go): the routes of its
  host first, and only when none matches the path and method, the routes
  without a host; a 405's Allow lists the methods of both. A host route
  never conflicts with a hostless one or another host's. The trailing
  slash redirect follows the same order. A `handle_stream` route of any
  host makes a request of its method and path stream its body, since the
  server decides before it reads the Host.
- Path cleaning and redirects (Go 1.26's ServeMux): the request path is
  cleaned (`//`, `.`, `..` resolved, a trailing slash kept); when the
  cleaned path differs, the answer is a 307 with the cleaned path (and the
  request's query) in `Location`, whatever routes match. When no route
  matches the path exactly but a subtree route (`/dir/`) or `{name...}`
  route matches the path with a trailing slash exactly, the answer is a 307
  to the path with the slash (`/dir` to `/dir/`). A redirect carries the
  body Go's `http.Redirect` writes for a GET.
- Unmatched path: 404 (`{"error":"not found"}`), or the `not_found`
  hook's response. Path matched with another method: 405 (`{"error":"method
  not allowed"}`), or the `method_not_allowed` hook's response; either
  carries `Allow` listing the methods of the routes that match the path (or
  the path with a trailing slash), sorted, `HEAD` after a `GET` route
  (Go's ServeMux), unless the hook's response has one. A hook runs as a handler does (inside the
  middleware, its error a response, a fault a 500); a mounted router's
  hooks are not copied (its misses are `r`'s).
- Streamed request bodies (decision 0310): for a `handle_stream` route the
  server calls the handler before reading the body (Go's `r.Body`):
  `req.body` is empty and `BodyReader.read(max)` gives the next bytes (at
  most `max`, default 32 KiB; `None` at the end) of a Content-Length or
  chunked body as they arrive, `read_all()` the rest. `Expect:
  100-continue` is answered on the first read. A body cut short is
  `IoErr.Io("unexpected EOF")`; a malformed chunked body's error is
  net/http's (`invalid byte in chunk length`, `malformed chunked
  encoding`) and sticks. What the handler leaves unread is discarded
  when less than 256 KiB (the connection stays open), else the response
  says `Connection: close` (net/http's `maxPostHandlerReadBytes`); an
  `Expect: 100-continue` body not read to its end closes the connection.
  `XO_HTTP_MAX_BODY` does not apply. `Router.call` streams `req.body`.
  Middleware see the request without its body. Over HTTP/2 the body
  comes as DATA frames bring it, and the stream's flow control window
  is given back as the handler reads (the connection's at once); a body
  the client is still sending when the handler returns ends with
  RST_STREAM NO_ERROR after the response, as net/http's.
  `BodyReader.multipart(req)` reads a multipart/form-data body part by
  part as it arrives (4.4). Not yet: a recording server (decision 0219)
  reads the body first and streams it from memory. A body is discarded when the
  handler returns, so a streamed response's function (`http.stream`)
  cannot read it on the native backends.
- Middleware run in registration order, outermost first, and see the final
  response after error mapping.
- Middleware may fail: `Err(e)` from a middleware is mapped to a response
  exactly like a handler's (section 4.2), and the middleware registered
  before it see that response. A middleware that cannot fail has
  `E = Never`. `Next` itself cannot fail: it returns the mapped response
  of everything inside.
- Scoped middleware: `r.mount(prefix, sub)` adds every route of `sub` to
  `r` with `prefix` (a path, segments as in patterns) in front of its
  pattern. A mounted route runs `r`'s middleware, then `sub`'s, then the
  handler. A request no route of `sub` matches never reaches `sub`'s
  middleware (it is a 404 or 405 of `r`). The routes are copied (`Router`
  is a value): registering on `sub` after `mount` does not change `r`. To
  guard one route, mount a router holding only that route. `mount` has no
  effects of its own; they were counted where `sub` registered them.
- `Router`, `Next`, `call`, and `serve` carry no effects in their types:
  effects are accounted where handlers and middleware are registered, which
  is where their capabilities are captured.

```
// public routes on r, authenticated routes on api, no path comparison
fn routes(db: sql.Db) -> http.Router uses net.dial {
  var api = http.router()
  api.wrap(fn(req, next) -> http.Response ! AuthErr {
    let user = authenticate(db, req)?
    next(req.with_value(user_key(), user))
  })
  api.handle("GET /notes", fn(req) { list(db, req.value(user_key()).or_fault("set by auth")) })
  var r = http.router()
  r.handle("GET /health", fn(_req) { http.text(200, "ok") })
  r.mount("/api", api)
  r
}
```

### 4.2 Error to status mapping

```
interface StatusError {
  fn status(self) -> Int
  fn display(self) -> Str
}
```

When a handler returns `Err(e)`:

- if `e` implements `StatusError`, the response is `e.status()` with JSON body
  `{"error": e.display()}`;
- otherwise the response is 500 with `{"error": "internal error"}` and the
  error is logged with its frames.

A fault in a handler or a middleware is isolated: 500, logged, crash
bundle written (the middleware registered before a faulting one sees no
response: the 500 replaces the whole chain's). A fault in the server's
own code for a connection ends that connection alone (HTTP/2: a fault
in a stream's handling resets the stream), logged as `http: panic
serving` with the fault's message, as net/http recovers per connection;
the server serves on. On the
native backends (`--no-gc`, decisions 0074, 0083, and 0085) it is isolated
the same way (the handler unwinds, the server keeps serving) but no crash
bundle is written, and the error of a 500 is logged without frames.
Streamed bodies (`http.stream`) are sent natively as net/http sends them.

#### 4.2.1 Status codes (decision 0269, stage A)

```
type Status struct(Int)        // a distinct integer type
const OK: Status = Status(200)
const CREATED: Status = Status(201)
const NOT_FOUND: Status = Status(404)
...                            // every code Go's net/http names
```

`http.Status` is a newtype over `Int` (core 2.8) with a constant for each
code Go's net/http names (`http.OK` to `http.NETWORK_AUTHENTICATION_REQUIRED`,
62 of them, Go's names in upper case). A constant is a compile time value,
so it is a pattern: `match s { http.OK | http.CREATED => ... http.Status(500..=599) => ... _ => ... }`
(a `_` or binding arm is needed: the set is open). Stage A is additive: the
status parameters and fields stay `Int` (`json`, `text`, `Response.status`,
`StatusError.status`); the move to `Status`, its methods and `xo fix`'s
rewrite of integer literals are the later step of decision 0269.

### 4.3 Requests and responses

```
struct Request {
  method: Str
  path: Str
  url: Url
  headers: Map[Str, Str]     // canonical header keys, e.g. "Retry-After"
  body: Bytes
  remote_ip: Str
}
fn (r: Request) param(name: Str) -> Str             // faults if the pattern has no such segment
fn (r: Request) param_opt(name: Str) -> Str?        // None if the pattern has no such segment
fn (r: Request) param_int(name: Str) -> Int         // segment must be declared {name:Int}
fn (r: Request) query(name: Str) -> Str?
fn (r: Request) query_all(name: Str) -> List[Str]   // every value of a repeated key, in order
fn (r: Request) gone() -> Chan[()]   // closed when a server HTTP/2 request's client is gone (decision 0718)
fn (r: Request) form() -> url.Values ! url.EscapeErr   // an urlencoded POST, PUT, or PATCH body (20)
fn (r: Request) multipart_form() -> multipart.Form ! multipart.MultipartErr   // decision 0282
fn (r: Request) header(name: Str) -> Str?           // case insensitive for a token name; any other name matches only exactly
fn (r: Request) json[T: Json]() -> T ! json.DecodeErr   // does not check Content-Type (as Go's json.NewDecoder on r.Body); a key given twice takes the last value (as encoding/json)
fn (r: Request) with_header(name: Str, value: Str) -> Request
fn (r: Request) without_header(name: Str) -> Request              // Header.Del: every value of the name
fn (r: Request) basic_auth() -> (Str, Str)?                       // BasicAuth: user and password, None when absent or malformed
fn (r: Request) with_basic_auth(user: Str, password: Str) -> Request  // SetBasicAuth
fn (r: Request) header_values(name: Str) -> List[Str]
fn (r: Request) host() -> Str                 // Go's Request.Host: the Host header as sent (HTTP/2's :authority)
fn (r: Request) protocol() -> Str             // RFC 8441's :protocol of an HTTP/2 extended CONNECT (Go's r.Header[":protocol"]); "" otherwise
fn (r: Request) proto() -> Str                // Go's r.Proto: the version the request came over, "HTTP/1.1", "HTTP/1.0", "HTTP/2.0"; "HTTP/1.1" for one the program built
fn (r: Request) proto_major() -> Int          // Go's r.ProtoMajor
fn (r: Request) proto_minor() -> Int          // Go's r.ProtoMinor
fn (r: Request) pattern() -> Str              // Go's r.Pattern: the Router pattern that matched, as registered (a mounted route's with its prefix); "" outside a Router's handler
fn (r: Request) tls() -> Bool                 // Go's r.TLS != nil; url.scheme is then "https"
fn (r: Request) tls_state() -> TlsState?      // Go's r.TLS: what the handshake negotiated; None for a plain connection
struct TlsState {                             // Go's tls.ConnectionState
  version: Str                                // "TLS 1.2" or "TLS 1.3"
  cipher_suite: Str                           // Go's CipherSuiteName, e.g. "TLS_AES_128_GCM_SHA256"
  server_name: Str                            // the SNI the client sent, "" for none (an IP address)
  resumed: Bool                               // the handshake resumed a session
  peer_certificates: List[x509.Certificate]   // the client's certificates, leaf first: empty unless with_client_auth asked (4.6)
  verified_chains: List[List[x509.Certificate]] // the chains that verified them (decision 0433)
}
fn (r: Request) raw_query() -> Str            // Go's URL.RawQuery
fn (r: Request) escaped_path() -> Str         // Go's URL.EscapedPath
pub fn redirect(req: Request, url: Str, status: Int) -> Response   // Go's Redirect: Location resolved against the path, an HTML body on GET
pub fn status_text(code: Int) -> Str   // Go's http.StatusText: `Not Found` for 404; empty for a code Go does not name
pub fn error_page(status: Int, msg: Str) -> Response                // Go's Error: text/plain, nosniff, msg and a newline
pub fn error_html(status: Int, title: Str, detail: Str) -> Response   // text/html (nosniff): the title in <title> and <h1>, the detail in <p>, both escaped
pub fn not_found() -> Response                                      // Go's NotFound   // every field of name, in order (decision 0288); found the way header is
fn (r: Request) add_header(name: Str, value: Str) -> Request   // one more field of name
fn (r: Request) cookie(name: Str) -> Cookie?        // the first Cookie pair of that name (Go's Request.Cookie)
fn (r: Request) cookies() -> List[Cookie]           // every Cookie pair that parses
fn (r: Request) with_cookie(c: Cookie) -> Request   // name=value appended to Cookie (Go's AddCookie)

struct Cookie {
  name: Str
  value: Str
  quoted: Bool = false      // the value is (or was) in double quotes
  path: Str = ""
  domain: Str = ""
  expires: Time? = None
  max_age: Int = 0          // seconds; 0 unset, < 0 delete now (Max-Age=0)
  secure: Bool = false
  http_only: Bool = false
  same_site: SameSite = SameSite.Default
  partitioned: Bool = false
}
enum SameSite { Default, Lax, Strict, None }
struct CookieErr { msg: Str }
fn (c: Cookie) display() -> Str                     // the Set-Cookie value (Go's Cookie.String)
pub fn parse_cookie(line: Str) -> List[Cookie] ! CookieErr      // Go's ParseCookie
pub fn parse_set_cookie(line: Str) -> Cookie ! CookieErr        // Go's ParseSetCookie

struct Key[T] {}                                   // handle
pub fn key[T](name: Str) -> Key[T]
fn (k: Key[T]) name() -> Str
fn (r: Request) with_value[T](k: Key[T], v: T) -> Request
fn (r: Request) value[T](k: Key[T]) -> T?

pub fn new_request(method: Str, url: Str, headers: Map[Str, Str] = {}, body: Bytes = b"") -> Request
    // remote_ip is "127.0.0.1"; for tests and clients
pub fn dump_request(req: Request, body: Bool = true) -> Bytes
pub fn dump_request_out(req: Request, body: Bool = true) -> Bytes ! ClientErr
pub fn dump_response(resp: Response, body: Bool = true) -> Bytes
    // Go's httputil.DumpRequest, DumpRequestOut and DumpResponse byte for
    // byte, for debugging: dump_request is the request as a server read
    // it (request line, Host, the fields sorted by name, the body);
    // dump_request_out adds what the client sends (User-Agent
    // Go-http-client/1.1 unless set, Content-Length, Accept-Encoding: gzip
    // unless set, a Range or HEAD); dump_response writes the status line,
    // Content-Length (none for 1xx, 204, 304 with no body), the fields
    // sorted. body: false leaves the body out. ClientErr.Protocol for a
    // URL dump_request_out cannot send (another scheme, no host).
pub fn timeout_handler(clock: Clock, d: Duration, msg: Str = "") -> fn(Request, Next) -> Response uses clock
    // Go's TimeoutHandler as middleware: the rest of the chain runs under
    // task.with_timeout(clock, d); one that has not returned its Response
    // by then is canceled and the client gets 503 with msg (Go's Timeout
    // page when empty), the Content-Type sniffed. A stream's body is
    // written after the handler returns and is not timed. Cancellation
    // comes at the handler's next cancellation point (core 7.2), so a
    // handler computing without blocking answers late where Go answers
    // at the deadline.

struct Response {
  status: Int
  headers: Map[Str, Str]
  body: Bytes
}
pub fn json[T: Json](status: Int, v: T) -> Response   // sets Content-Type
pub fn text(status: Int, s: Str) -> Response
pub fn empty(status: Int) -> Response
pub fn stream[fx: Effects](status: Int, f: fn(BodyWriter) -> () ! IoErr uses fx) -> Response uses fx
    // the body is produced by `f` while the response is sent (for large exports)
pub fn serve_content(req: Request, name: Str, modtime: Time?, content: Bytes, headers: Map[Str, Str] = {}) -> Response
    // Go's ServeContent (decision 0306): Range (206, multipart/byteranges), the
    // conditional requests against modtime and the ETag in headers (304, 412),
    // 416, Content-Type from headers, name's extension, or the content
pub fn file_server(fs: Fs, strip: Str = "") -> fn(Request) -> Response uses fs.read
    // Go's FileServer behind StripPrefix(strip) (decision 0607): the cleaned path read through fs
    // (the sandbox), index.html, Go's redirects (301, local) and directory listing, files through
    // serve_content (read whole), errors `404 page not found`, `403 Forbidden`, `500 Internal Server Error`
fn (w: BodyWriter) write(data: Bytes) -> () ! IoErr
fn (w: BodyWriter) flush() -> () ! IoErr
fn (w: BodyWriter) set_trailer(name: Str, value: Str)   // a trailer after the body (decision 0433)
fn (w: BodyWriter) set_header(name: Str, value: Str) -> Bool   // a header while the head has not gone out (decision 0699): it goes at the first write or flush, or when the function returns; false after, or for a value with CR or LF
fn (r: Response) with_trailer_names(names: List[Str]) -> Response   // the `Trailer` header (HTTP/1.1)
fn (r: Response) with_full_duplex() -> Response   // the stream may read the request body while it writes (decision 0433); the head goes at once
fn (r: Response) with_late_head() -> Response   // full duplex, the head left to the first write or flush, so set_header works (decision 0699)
pub fn pipe() -> (PipeWriter, BodyReader)          // a body one task writes while the client sends it (Go's io.Pipe)
struct PipeWriter {}
fn (w: PipeWriter) write(data: Bytes) -> () ! IoErr   // held before the reader's first read (up to 64 KiB), then waits for the reader; Io("io: read/write on closed pipe") after close
fn (w: PipeWriter) close()                            // the reader's next read is None
fn (w: PipeWriter) close_with_error(e: IoErr)         // the reader's next read is Err(e)
    // a response with status 101 made by std/websocket's upgrade hands its
    // connection over: the server writes nothing itself (decision 0313)
fn (b: BodyReader) read(max: Int = 32768) -> Bytes? ! IoErr   // a handle_stream body's next bytes, None at its end
fn (b: BodyReader) read_all() -> Bytes ! IoErr                // the rest of it
fn (b: BodyReader) multipart(req: Request) -> PartReader ! multipart.MultipartErr   // the body's multipart/form-data parts as they arrive (decision 0310)
fn (b: BodyReader) trailers() -> Map[Str, Str]   // the request's trailers, empty until read returned None (decision 0433)
fn (p: PartReader) next() -> StreamPart? ! multipart.MultipartErr   // the next part (the open one's unread rest dropped), None after the last
fn (p: PartReader) read(max: Int = 32768) -> Bytes? ! multipart.MultipartErr   // the open part's next bytes, None at its end
fn (p: StreamPart) header_values(name: Str) -> List[Str]   // every value of a part's header, in order
fn (r: Response) with_header(name: Str, value: Str) -> Response
fn (r: Response) without_header(name: Str) -> Response            // Header.Del
fn (r: Response) tls_state() -> TlsState?   // Go's resp.TLS: a client's response over TLS, what its handshake negotiated (the server's certificates, verified chains); None over a plain connection and for a Response built by hand
fn (r: Response) proto() -> Str              // Go's resp.Proto: a client's response's version, "HTTP/2.0" over HTTP/2, else the status line's; "HTTP/1.1" for one the program built
fn (r: Response) proto_major() -> Int        // Go's resp.ProtoMajor
fn (r: Response) proto_minor() -> Int        // Go's resp.ProtoMinor
fn (r: Response) uncompressed() -> Bool      // Go's resp.Uncompressed: the client asked for gzip and decoded the body (Content-Encoding and Content-Length gone)
fn (r: Response) header(name: Str) -> Str?          // case insensitive for a token name; any other name matches only exactly
fn (r: Response) header_values(name: Str) -> List[Str]   // every field of name, in order (decision 0288); found the way header is
fn (r: Response) add_header(name: Str, value: Str) -> Response   // one more field of name
fn (r: Response) with_cookie(c: Cookie) -> Response     // one more Set-Cookie field (Go's SetCookie); none for an invalid name
fn (r: Response) cookies() -> List[Cookie]              // every Set-Cookie field that parses (Go's Response.Cookies)
fn (r: Response) text() -> Str?                     // the body as text; None if not valid UTF-8
fn (r: Response) decode_json[T: Json]() -> T ! json.DecodeErr
```

`text` and `decode_json` read the whole body, collecting a streamed one
first; `text` is `r.body.to_str()` for a body that is not streamed. In
tests: `expect(resp.text()) == Some("ok")`, or `resp.text() ?? ""`.

Typed request values (decision 0055) let a middleware hand a value to the
handlers behind it without encoding it in a header. `with_value` returns a
copy of the request carrying `v` under `k`; `value` returns the latest value
set under `k`, or `None`. A key is identified by its name and its type
`T`: `http.key[User]("user")` called twice gives the same key, and
`http.key[Int]("user")` is a different one, so a value is always read back
at the type it was stored with. Values are local to the process: they are
not headers, are never sent by a client or read from the network, take no
part in `==`, `hash`, or `debug` of a `Request`, and a fresh request
(`new_request`, or one received by `serve`) has none. So a client cannot
forge one. Declare a key once as a function or pass it around:

```
fn user_key() -> http.Key[User] { http.key("user") }

fn me(req: http.Request) -> http.Response ! ApiErr {
  let user = req.value(user_key()).or_err(ApiErr.Unauthorized)?
  http.json(200, user)
}
```

Cookies (decision 0288) are net/http's cookie.go: `display()` is
`""` for a name that is not a token, quotes a value with a space or a
comma (or `quoted`), drops the bytes a value or path may not hold, drops
a domain that is not a domain name or IPv4 address (a leading dot is not
sent), writes `Expires` in GMT (`Wed, 10 Nov 2010 23:00:00 GMT`) for a
year from 1601, `Max-Age=0` for a negative `max_age`, and `SameSite`
only when not `Default`. Go logs each dropped byte or domain; Xo drops
them silently. `parse_set_cookie` reads every attribute Go does
(`Expires` in RFC 1123 or `Mon, 02-Jan-2006 15:04:05 MST` form, the
weekday and zone name not checked, as UTC), ignoring unknown ones; its
errors are Go's (`http: blank cookie`, `http: '=' not found in cookie`,
`http: invalid cookie name`, `http: invalid cookie value`); Go's `Raw`,
`RawExpires` and `Unparsed` are not kept. `Request.cookies()` reads the
`Cookie` field as Go's readCookies (invalid pairs skipped, at most 3000).
**Fields with repeated names** (decision 0288): a Request or Response
keeps its header fields in order behind `headers`, which is their view:
a name's values joined with ", ", except `Set-Cookie`, whose view is its
first field (cookies are never joined). `header_values(name)` returns
each field of the name (case insensitive), as received or as added;
`add_header` appends one; `with_header` replaces every field of the name
with one. A struct literal or a direct change of `headers` sets that
name to the one value written (a Map entry that is not the view of the
name's fields wins), so code that only uses the Map works as before. A
response or a client request sends one field per value (HTTP/1.1 and
HTTP/2), so two `with_cookie` calls send two `Set-Cookie` fields. The
server and the client keep each received field (an HTTP/2 request's
`Cookie` fields arrive as one, joined with `; `, as net/http's).

`with_header` returns a copy with the header set (canonical key), like
`Response.with_header`.

`query(name)` is the first value of a key and `query_all(name)` every
value, in order (Go's `URL.Query()`; a pair with a `;` or a bad escape
is skipped). `form()` (decision 0279) is Go's `PostForm`: the body of a
POST, PUT, or PATCH whose `Content-Type` media type
(`mime.parse_media_type`, 23; no header is `application/octet-stream`)
is `application/x-www-form-urlencoded`, parsed with `url.parse_query`;
any other request gives empty `Values`. A Content-Type that does not
parse is `EscapeErr` with mime's text (`mime: invalid media parameter`
for `text/plain; boundary=`, whatever the type, as Go's `ParseForm`),
and a bad escape or `;` is `EscapeErr` with no values (Go's `ParseForm`
keeps the pairs parsed around the error; Xo returns the error alone).
Its size is the body's, which the server already limits
(`XO_HTTP_MAX_BODY`, 4.6). A request built as a struct literal has no raw query:
`query_all` gives its `url.query` value.

`multipart_form()` (decision 0282) is Go's `ParseMultipartForm`: the
`Content-Type` must parse (`mime.parse_media_type`) as
`multipart/form-data` (else `request Content-Type isn't
multipart/form-data`, any method; `multipart/mixed`, which Go accepts only
in `MultipartReader`, is refused too) with a `boundary` (else `no multipart
boundary param in Content-Type`); the body is read with
`multipart.parse_form` (26), whose files stay in memory: the body is
already limited by the server.

`BodyReader.multipart(req)` (decision 0310 phase 3) is Go's
`Request.MultipartReader` for a `handle_stream` route: the same
Content-Type checks and errors as `multipart_form()`, then the parts as
the body arrives, none of it held in memory beyond the part being read.
`next()` is `NextPart`: a `StreamPart{name, filename: Str?, headers}`
read as `multipart.Part` reads (form name, file name's last element,
each header's first value; `header_values(name)` gives every value, as
textproto's `MIMEHeader`), the previous part's unread data dropped, a
quoted-printable part decoded and its Content-Transfer-Encoding header
removed; `None` after the closing boundary. `read(max)` is `Part.Read`
(at most `max` bytes, at least 1; `None` at the part's end and before
the first `next()`). Errors are Go's texts (`multipart: NextPart: EOF`,
`unexpected EOF` for a body cut inside a part, quoted-printable errors)
and stick.

#### The client's address behind proxies

```
fn (r: Request) client_ip(trusted: List[netip.Prefix] = [], header: ProxyHeader = ProxyHeader.XForwardedFor) -> netip.Addr?
enum ProxyHeader { XForwardedFor, Forwarded }
```

- No trusted prefixes: the peer (`remote_ip`). A peer outside every
  trusted prefix: the peer, whatever the headers say (a client can write
  them).
- Otherwise the chain of the one header named (`header`: the header the
  server's own proxies write; the other is never read, since a proxy that
  writes one passes a client's copy of the other through): every field of
  it in order, split on commas (`X-Forwarded-For`), or RFC 7239 elements
  (`Forwarded`: commas and semicolons outside quoted strings, the `for=`
  parameter, quoted values unquoted). Walked from the right, the first
  hop that is not a trusted address ends the walk: the client when it
  parses, else None: a hidden (`for=_hidden`), unknown, or missing hop
  means the client is unknown and every hop on its left came from that
  client, and garbage would let a client shift the walk. When every hop
  is trusted the leftmost is the client (a trusted proxy appended it);
  with no hops, the peer.
- Addresses parse bare, as `[v6]`, `[v6%zone]:port`, or `v4:port`, and
  are unmapped before matching: `::ffff:10.0.0.1` is inside
  `10.0.0.0/8` and is returned as `10.0.0.1`.
- Golden `http_client_ip` (every backend).

### 4.4 Server

```
pub fn server(l: Listener, r: Router) -> Server
fn (s: Server) serve() -> () ! HttpErr uses net.listen
fn (s: Server) addr() -> Str                       // the listener's addr()
fn (s: Server) with_tls(certs: List[TlsCert]) -> Server   // HTTPS (4.6)
fn (s: Server) with_read_timeout(d: Duration) -> Server          // Go's ReadTimeout: a request's head and body, from its first byte
fn (s: Server) with_read_header_timeout(d: Duration) -> Server   // Go's ReadHeaderTimeout
fn (s: Server) with_idle_timeout(d: Duration) -> Server          // Go's IdleTimeout: the wait for a kept alive connection's next request
fn (s: Server) with_write_timeout(d: Duration) -> Server     // Go's WriteTimeout: a response's writes from its request's head on, each request anew; HTTP/1.1; <= 0 none
fn stopper() -> Stopper                                             // decision 0802 item 5: stops servers from another task
fn (s: Stopper) stop()                                              // as a process stop request (core 7.5) for its servers: no new connections, GOAWAY, in flight finish; again: nothing
fn (s: Stopper) stopped() -> Bool
fn (s: Server) with_stopper(st: Stopper) -> Server                  // serve after stop(): Err(Io "http: Server closed") (Go's ErrServerClosed)
fn (s: Server) with_max_header_bytes(n: Int) -> Server           // Go's MaxHeaderBytes (plus 4096 of slack; 1 MB when 0): a longer head is 431; HTTP/2's header list limit is n plus 320 (Go's maxHeaderListSize)
fn (s: Server) with_max_body(n: Int) -> Server                   // the body read before a handler (64 MB when 0): a longer one is 413
fn (s: Server) with_protocols(p: Set[Protocol]) -> Server        // Go's Server.Protocols (4.6, decision 0434)
fn (s: Server) with_h2_config(c: H2Config) -> Server             // Go's Server.HTTP2 (4.6)
pub fn max_body(n: Int) -> fn(Request, Next) -> Response         // Go's MaxBytesReader as a middleware: 413 `http: request body too large`
struct CrossOrigin { trusted: Set[Str], bypass: List[Str] }       // Go's CrossOriginProtection (Go 1.25)
struct CrossOriginErr { msg: Str }                                 // Go's texts
pub fn cross_origin(trusted: List[Str] = [], bypass: List[Str] = []) -> CrossOrigin ! CrossOriginErr
    // trusted: origins `scheme://host[:port]` (AddTrustedOrigin's checks and errors);
    // bypass: Router patterns whose requests pass (AddInsecureBypassPattern)
fn (c: CrossOrigin) check(req: Request) -> () ! CrossOriginErr  // Check: GET, HEAD, OPTIONS pass; Sec-Fetch-Site same-origin or none
    // passes, another value fails; without it, an Origin whose host is not req.host() fails;
    // a trusted Origin or a bypass match passes either failure
fn (c: CrossOrigin) middleware() -> fn(Request, Next) -> Response // 403, check's text as http.Error writes it
enum HttpErr { Io(msg: Str), Canceled }
```

- Timeouts (Go's): a connection whose request's head or body is not
  complete when the read or head timeout passes closes without a reply
  (net/http's conn.serve treats a timeout as a common read error); the
  idle timeout (the read timeout when 0) closes a kept alive connection
  waiting for its next request. Until its first response a connection
  waits for a request at most the smaller of the read and header
  timeouts (net/http starts both at accept), so one that sends nothing
  closes after them. The header cap has net/http's 4096 bytes
  of slack over `with_max_header_bytes`. A TLS connection's record reads
  take the same deadlines, and its handshake the smaller of the read and
  header timeouts (net/http's handshake deadline), so a client that
  connects and sends nothing, or a slow one, cannot hold an HTTPS
  connection past them; a handshake past its deadline closes the
  connection without a reply.
- A field line with whitespace between the field name and its colon
  (`X-A : v`) is refused (400), where net/http's `ReadRequest` accepts it
  and stores the name with the space. RFC 9112 section 5.1 makes the
  refusal what a server MUST do (task #1489: a deliberate divergence from
  Go, kept as the safe side for a proxy).
- A body over the cap (`with_max_body`'s, else the default: 64 MB, or
  `XO_HTTP_MAX_BODY` bytes) is `413` with MaxBytesReader's text and the
  connection closes, before the handler runs, whether the body has a
  Content-Length or is chunked (a chunked body is read no further than
  the cap). Until 0.55 a body over the default cap reached the handler
  cut to the cap with status 200, and a chunked body was not capped at
  all (task #870).

`serve` runs until its scope is cancelled, then stops accepting, waits for
in flight requests, and returns `Ok(())`. A connection handed over by a
101 (std/websocket's `upgrade`, a proxied upgrade) is in flight until its
function returns (decision 0429): on a stop `serve` waits for it within
the grace period (core 7.5), so a long lived handler watches
`task.stopping()` and closes, a WebSocket with 1001. Each request runs as an isolated
task with its own span and request id. Its memory may come from a request
scoped arena (core 5.5, decision 0066), which no program can observe. A
response with a body (not 1xx, 204, or 304) that is not a stream is sent
with a `Content-Length` header unless the handler set one; only streamed
bodies use chunked transfer encoding. Every response gets a `Date` unless the
handler set one; a `Date` set to the empty string sends none (net/http's
`Header["Date"] = nil`). To run a server alongside background
work:

```
scope s {
  s.spawn_background(fn() { run_evictor(limiter, os.clock) })
  srv.serve()?
}
```

### 4.5 Client

```
pub fn client(net: Net, timeout: Duration = 30s) -> Client
fn (c: Client) get(url: Str) -> Response ! ClientErr uses net.dial
fn (c: Client) send(req: Request) -> Response ! ClientErr uses net.dial
    // new_request keeps any method and URL (it is infallible); send and
    // open refuse an invalid method token (a protocol error, Go's
    // `net/http: invalid method "..."`) and a URL with no scheme or host
    // (`invalid URL: ...`) before dialing. An empty method sends GET, as
    // Go's Transport (decision 0814).
fn (c: Client) post_json[T: Json](url: Str, v: T) -> Response ! ClientErr uses net.dial
fn (c: Client) with_roots(pem: Bytes) -> Client ! TlsErr   // 4.6
fn (c: Client) with_redirects(max: Int) -> Client          // decision 0404
fn (c: Client) with_max_idle_per_host(n: Int) -> Client     // Go's MaxIdleConnsPerHost
fn (c: Client) with_max_conns_per_host(n: Int) -> Client    // Go's MaxConnsPerHost: at most n connections per host (dialing, in use, idle; every client's, as the idle pool is shared), a request past it waits within its timeout; <= 0 none; native backends
fn (c: Client) with_compression(on: Bool) -> Client        // false: Go's DisableCompression (no Accept-Encoding: gzip of its own, no gzip body decoded); true the default
fn (c: Client) with_keep_alives(on: Bool) -> Client        // false: Go's DisableKeepAlives (each request sends Connection: close unless it names a Connection; no connection reused)
fn (c: Client) with_response_header_timeout(d: Duration) -> Client  // Go's ResponseHeaderTimeout: the wait for the head once the request is written (Timeout past it); HTTP/1.1; <= 0 none
fn (c: Client) with_tls_handshake_timeout(d: Duration) -> Client    // Go's TLSHandshakeTimeout: a new connection's handshake (Timeout past it); <= 0 none
fn (c: Client) with_idle_conn_timeout(d: Duration) -> Client      // Go's IdleConnTimeout (HTTP/1.1 and HTTP/2): a pooled connection idle longer is not reused; <= 0 or > 90 s: the pool's 90 s
fn (c: Client) with_proxy_connect_header(h: Map[Str, Str]) -> Client   // Go's ProxyConnectHeader: a proxy CONNECT's fields after Host and User-Agent (h's User-Agent replaces Go-http-client/1.1), sorted; the proxy URL's user sets Proxy-Authorization over h's
fn (c: Client) with_proxy_connect_header_func(f: fn(Url, Str) -> Map[Str, Str] ! Str) -> Client   // Go's GetProxyConnectHeader: f(proxy URL without its user, target host:port) wins over the map; its Err fails the request
fn (c: Client) with_max_response_header_bytes(n: Int) -> Client  // Go's Transport.MaxResponseHeaderBytes for HTTP/1: a response head (status line, fields, the blank line) over n bytes fails the request with `net/http: server response headers exceeded N bytes; aborted`; 0 or less the default, 1052672 (1 MiB plus 4096, the server's cap), a deliberate difference from Go's 10 MiB (decision #764); on HTTP/2, n plus 320 caps the response's header list (name, value and 32 a field, Go's maxHeaderListSize), sent as SETTINGS_MAX_HEADER_LIST_SIZE, and a larger list fails with `stream error: stream ID N; PROTOCOL_ERROR; http2: response header list larger than advertised limit` (10 MiB when unset, as Go)
fn (c: Client) with_dial_addr(addr: Str) -> Client          // Go's Transport.DialContext to one address: host:port or unix:PATH; the URL keeps Host, :authority and the TLS name; no proxy; Net.only must admit addr
fn (c: Client) with_proxy(url: Url) -> Client              // decision 0617 B
fn (c: Client) with_proxy_for(f: fn(Url) -> Url?) -> Client  // None: direct
fn (c: Client) with_proxy_func(f: fn(Url) -> Url? ! Str) -> Client  // decision 0685; Err: Connect
fn (c: Client) with_jar(store: CookieStore, clock: Clock) -> Client uses clock   // and store's fx
interface CookieStore[fx: Effects] {                          // cookiejar.Jar is one
  fn set_cookies(self, url: Url, cookies: List[Cookie], now: Time) uses fx
  fn cookies(self, url: Url, now: Time) -> List[Cookie] uses fx
}
fn (c: Client) with_protocols(p: Set[Protocol]) -> Client  // Go's Transport.Protocols (4.6, decision 0434)
fn (c: Client) with_h2_config(cfg: H2Config) -> Client     // Go's Transport.HTTP2 (4.6)
fn (c: Client) h2_config() -> H2Config   // its HTTP/2 settings, the defaults when none were set
fn (c: Client) h2_connect(url: Str, timeout: Duration? = None) -> () ! ClientErr uses net.dial   // an HTTP/2 connection to url's host ready (the server's SETTINGS came), no request; later requests share it (ADR 0802 item 4)
fn (c: Client) with_idle_pings(tasks: task.Group, clock: Clock) -> Client uses clock  // idle HTTP/2 connections pinged too (Go's ReadIdleTimeout)
fn (r: Request) with_timeout(d: Duration) -> Request       // decision 0404
fn (r: Request) with_idle_timeout(d: Duration) -> Request  // decision 0404
fn (r: Request) with_expect_continue(timeout: Duration = 1s) -> Request  // Go's Transport.ExpectContinueTimeout: sets `Expect: 100-continue`; an HTTP/1.1 client sends the head, waits up to timeout for `100 Continue`, then sends the body; a final response first is the result and the body is never sent (the connection is not reused); other 1xx are skipped. A with_body_reader body is not read before the 100. No effect without a body, over HTTP/2 or for Client.open
fn (r: Request) with_body_reader(b: BodyReader) -> Request // decision 0404
fn (r: Request) with_trailers(names: List[Str], f: fn() -> Map[Str, Str]) -> Request   // names declared up front, f's values sent after the body (decision 0433)
fn (r: Request) with_trace(on: fn(TraceEvent) uses sync) -> Request   // Go's httptrace.WithClientTrace (decision 0677): the events recorded as the transport reaches them, on called for them in order when send returns or open returns the head (or either fails), the rest (PutIdleConn last) when an opened body ends or closes; redirects' exchanges too
enum TraceEvent {   // Go's ClientTrace hooks; err None for success, else Go's text; at: when the transport saw it
  GetConn(host_port: Str, at: Time)          // the first hop (a proxy's, through one)
  GotConn(reused: Bool, was_idle: Bool, idle: Duration, at: Time)
  DnsStart(host: Str, at: Time)              // none for an IP address
  DnsDone(addrs: List[Str], err: Str?, coalesced: Bool, at: Time)   // coalesced: Go's DNSDoneInfo.Coalesced, the answer shared with a concurrent lookup of the name
  ConnectStart(network: Str, addr: Str, at: Time)
  ConnectDone(network: Str, addr: Str, err: Str?, at: Time)
  TlsHandshakeStart(at: Time)
  TlsHandshakeDone(version: Str, alpn: Str, err: Str?, at: Time)
  WroteHeaders(at: Time)
  WroteRequest(err: Str?, at: Time)
  GotFirstResponseByte(at: Time)
  Got100Continue(at: Time)
  Got1xxResponse(code: Int, headers: Map[Str, List[Str]], at: Time)  // each 1xx but 101, a 100 too; HTTP/1.1
  Wait100Continue(at: Time)                  // an expect-continue head written, its body held
  WroteHeaderField(key: Str, values: List[Str], at: Time)  // each head field in write order, before WroteHeaders; HTTP/1.1
  PutIdleConn(err: Str?, at: Time)           // none for a connection the response closes, or an HTTP/2 one
}
fn (e: TraceEvent) at() -> Time
fn (e: TraceEvent) name() -> Str             // Go's hook name: "GetConn", "DNSStart", "TLSHandshakeDone", ...

pub fn reverse_proxy(client: Client, target: Url) -> ReverseProxy   // decision 0404
struct ReverseProxy {}
fn (p: ReverseProxy) with_rewrite(f: fn(Request, Request) -> Request uses sync) -> ReverseProxy
fn (p: ReverseProxy) with_error_handler(f: fn(Request, ClientErr) -> Response uses sync) -> ReverseProxy  // Go's ErrorHandler: f(the outgoing request, the error) answers an unreachable target (a client's invalid Upgrade as Protocol) in place of the logged 502 (504 on a timeout)
fn (p: ReverseProxy) serve(req: Request, body: BodyReader) -> Response uses net.dial

fn (c: Client) open(req: Request) -> ClientStream ! ClientErr uses net.dial
struct ResponseHead { status: Int, headers: Map[Str, Str] }
struct ClientStream {}
fn (s: ClientStream) head() -> ResponseHead
fn (s: ClientStream) read(max: Int = 32768) -> Bytes? ! ClientErr uses net.dial
fn (s: ClientStream) read_all(max_size: Int = 1073741824) -> Bytes ! ClientErr uses net.dial
fn (s: ClientStream) close()
fn (s: ClientStream) trailers() -> Map[Str, Str]   // the response's trailers, empty until read returned None (decision 0433)
fn (s: ClientStream) tls_state() -> TlsState?   // as Response.tls_state, for an opened response

enum ClientErr {
  InvalidUrl(msg: Str)
  Connect(msg: Str)
  Timeout
  Protocol(msg: Str)
  Canceled
  Tls(err: tls.TlsErr)     // a failed TLS handshake, typed (decision 0644 T12)
}

pub fn parse_url(s: Str) -> Url ! UrlErr
struct Url { scheme: Str, host: Str, port: Int?, path: Str, query: Map[Str, Str], user: Str = "", password: Str? = None }
fn (u: Url) display() -> Str     // the URL with its userinfo escaped (Go's URL.String)
fn (u: Url) redacted() -> Str    // display with a set password as xxxxx (Go's URL.Redacted)
fn (u: Url) to_url() -> url.Url  // the full url.Url (20.1), as Go's Request.URL holds it
struct UrlErr { msg: Str }
```

A URL's userinfo (decision 0606): `parse_url` reads `user:password@`
percent decoded into `user` and `password` (`Some("")` for `user:@`; an
empty userinfo, `http://@host`, is none). `display` writes them back
escaped as Go's `Userinfo.String` (letters, digits, `-_.~` and
`$&+,;=` stay), `redacted` shows a set password as `xxxxx`; logs
should use `redacted`. `to_url` gives the URL as std/url's `Url`
(section 20.1): the host bracketed when IPv6 with `:port` when set,
`user` and `password` as its `Userinfo` (none when both are unset), the
decoded path with an empty `raw_path`, and the query as `raw_query`,
`Values.encode` of its pairs (keys sorted). A client request to a URL with a user sends
`Authorization: Basic` of `user:password` unless the request sets
`Authorization` itself, as Go's Client does.

Full duplex (decision 0433): inside a `handle_stream` route's
`http.stream` function the request's BodyReader stays readable, so a
handler reads request pieces while it writes response pieces. Over
HTTP/2 a stream always allows it; over HTTP/1.1 only a response made
`with_full_duplex()` does (Go's `ResponseController.EnableFullDuplex`,
since many HTTP/1 clients read nothing until they finish writing): its
head goes out at once, and a request that asked for `100-continue` gets
it before the first read. `http.pipe()` gives a BodyReader that a
PipeWriter fills as a task writes; with `Request.with_body_reader` and
`Client.open`, which returns at the response's head, one task writes a
request while another reads the response (a gRPC style bidirectional
stream). A read takes at most `max` bytes of a written piece. Until the
reader's first read the pipe holds what is written, up to 64 KiB, and
each write returns at once, so a task may write a request's first
pieces and then open it (decision 0444); a write past 64 KiB held, and
from the first read on each write, waits until the reader has taken
it, as Go's io.Pipe does.
A client that is done with the request (its response ended or failed,
or the stream was closed) closes the pipe's reading end, as net/http
closes a request body: a write waiting then, and any after, fails with
`Io("io: read/write on closed pipe")`. The native backend's HTTP/1.1
server and client do it (the client sends the body from a task and the
connection is not reused afterwards); the native HTTP/2 client's
duplex pipe follows (until then its pump waits for a piped piece
before it reads the response).

Trailers (decision 0433) are fields sent after a body, as net/http sends
them: a streamed response's `set_trailer` (Go's `TrailerPrefix`; declared
in advance or not), a request's `with_trailers`, read by
`ClientStream.trailers` and `BodyReader.trailers` once the body has
ended, each name canonical and the names in sorted order. A request's
trailer names are declared in its head (`with_trailers(names, f)`; an
HTTP/2 server keeps only declared names, as Go's does), and f's values
for other names are dropped. Over HTTP/1.1 they follow the last chunk
(a body with a Content-Length carries none, and a streamed response
that writes no body is sent with `Content-Length: 0`, so it carries
only the trailers it declared with `with_trailer_names`, as net/http
does, while one that writes a body and sets a trailer is sent chunked
on every backend, so its trailers follow declared or not);
over HTTP/2 they are a HEADERS frame ending the stream, after the
response's HEADERS and DATA (with no body, two HEADERS frames; never
merged into the first). Names a trailer may not carry are dropped when
set and when received: Go's list, Authorization, Cache-Control,
Connection, Content-Encoding, Content-Length, Content-Range,
Content-Type, Expect, Host, Keep-Alive, Max-Forwards, Pragma,
Proxy-Authenticate, Proxy-Authorization, Proxy-Connection, Range, Realm,
Te, Trailer, Transfer-Encoding and Www-Authenticate. Every backend sends
and receives them (the native one since e0444461a); golden http_trailers
checks the native and Go backends agree.

`display` of these errors prints plain text (decision 0358): `HttpErr` the
message of an `Io` or `canceled`; `ClientErr` `invalid URL: MSG`, MSG for a
`Connect`, `request timed out`, `protocol error: MSG` (a `Tls` error's
`protocol error: ` and its msg), `canceled`; `UrlErr`,
`CookieErr` and `TlsErr` their message.

Any HTTP status is a successful `Response`; only transport failures are
`ClientErr`. A request's query is sent as it was given (Go's `URL.RawQuery`:
repeated keys and their order kept) unless its `url.query` was changed,
then as `url.query` builds it. The client does not retry. It follows up to 10 redirects for
`GET` and `HEAD` (Go's Client counts requests, so it follows 9), or as
many as `with_redirects(max)` says: `with_redirects(0)` returns a 3xx
response as it came, its `Location` as the server sent it (Go's
`ErrUseLastResponse`), and past `max` the request fails with `Protocol`
(`stopped after MAX redirects`). Between requests the client keeps
idle HTTP/1.1 connections for reuse: up to 2 per host (its address, and
for https its server name) as Go's `DefaultMaxIdleConnsPerHost`, or
`n` with `with_max_idle_per_host(n)` (0 the default, negative none), and
at most 100 in all (Go's `MaxIdleConns`). A redirect to another host does not
carry `Authorization`, `Cookie`, or their proxy forms (Go drops them
only for a host that is not the same or a subdomain). A request's
`with_timeout(d)` limits its whole exchange, the body included, in place
of the client's `timeout` (Go's `Client.Timeout`); it is a client side
builder, and a handler's own Request ignores it. `ClientErr.Connect`
means the request did not reach the server (no connection or no TLS
handshake), so any method may be retried; `Timeout` and `Protocol` may
have reached it.

`c.open(req)` sends the request as `send` does (the same redirects,
header and Net checks) and returns once the head of the response has
arrived; the body is read from the stream as it arrives (decision 0404).
`read(max)` returns the next bytes, at most `max`, and `None` at the end;
a body cut short (a connection closed before its `Content-Length`, a
chunked body without its last chunk) is `Protocol` (`unexpected EOF`),
never an end. Errors after `open` are never `Connect`. `read_all(max_size)`
returns the rest, `Protocol` past `max_size` bytes. A gzip body is decoded
as it is read, on `send`'s terms. Timeouts: the head must arrive within
the request's or the client's timeout, and then each `read` within
`with_idle_timeout(d)` (the same timeout when unset); a stream has no
limit over its whole body, and a `Timeout` from `read` means the head was
received. `close` releases the connection and again does nothing; a
stream dropped without `close` is released when its last copy goes. A
body read to its end gives its connection back to the client's pool; any
other HTTP/1.1 connection is closed. Over HTTP/2 each `read` takes the
next DATA frame's bytes as it arrives (the window updated as they are
received), `close` before the end resets the stream (RST_STREAM CANCEL)
and the connection stays pooled, and a stream dropped without `close`
before its end closes its connection.

`req.with_body_reader(b)` sends a `handle_stream` route's body (or any
BodyReader) as it is read, in place of `body`: with the request's own
`Content-Length` field when it has one, else chunked (HTTP/1.1) or as
DATA frames up to the end of the source (HTTP/2). Such a body is read
once: a 307 or 308 is returned as it came instead of followed, a 301,
302 or 303 is followed as a GET without a body, and a request that fails
on a dead pooled connection is not sent again. An error reading the
source fails the request with `Protocol` and the source's text. It is a
client side builder.

`reverse_proxy(client, target)` forwards a `handle_stream` route's
requests (`r.handle_stream("/api/{rest...}", fn(req, body) { p.serve(req,
body) })`) as Go's `httputil.ReverseProxy` with `Rewrite`, `SetURL` and
`SetXForwarded` does: the target's scheme and host, its path joined
before the request's (one slash between), the target's query merged with
the request's; the hop-by-hop fields (`Connection` and the names it lists,
`Proxy-Connection`, `Keep-Alive`, `Proxy-Authenticate`,
`Proxy-Authorization`, `Te`, `Trailer`, `Transfer-Encoding`, `Upgrade`)
removed from the request and the response; `X-Forwarded-For`
set to the peer's `remote_ip` after the client's own `X-Forwarded-*`
fields are dropped (Go's Rewrite: a client cannot forge the chain; behind
a trusted proxy the `with_rewrite(f)` hook, which gets the received
request and the outgoing one, copies the chain from the first),
`X-Forwarded-Host` the request's `Host`,
`X-Forwarded-Proto` its scheme (`http` when unknown); then the
`with_rewrite` hook. The request body is sent as it is read
(`with_body_reader`), redirects are returned as they came, and the
response body is streamed back, flushed after each piece when it has no
`Content-Length` or is `text/event-stream`. A failure to reach the
target is an empty 502, a timeout 504, each logged as `http: proxy
error` with the error. A protocol switch (WebSocket, decision 0404 stage
E) goes through as httputil's: the `Upgrade` the client asks for (with
`Connection: upgrade`) is kept on the outgoing request, the target's 101
is written back with its header as it came, and the bytes are copied
both ways over the client's connection (handed over as std/websocket's
upgrade hands it, decision 0313) until either side ends. A target that
switches to another protocol than the one asked for is a 502 (`backend
tried to switch protocol "X" when "Y" was requested`); a requested
protocol that is not printable ASCII is a 400. Over HTTP/1.1 only.

Behind a trusted proxy, the hook keeps the chain it received:

```xo
let p = http.reverse_proxy(client, target).with_rewrite(fn(inb: http.Request, out: http.Request) -> http.Request {
  match inb.header("X-Forwarded-For") {
    Some(prior) => out.with_header("X-Forwarded-For", "${prior}, ${inb.remote_ip}")
    None => out
  }
})
```

Cookies (decision 0617 B, Go's `Client.Jar`): `with_jar(store, clock)`
keeps cookies in `store` between requests. Each request, each redirect
hop included, carries the store's cookies for its URL after the
request's own `Cookie` field (which a redirect to another host drops,
as without a jar), and every response's `Set-Cookie` fields, a
redirect's included, are stored at the clock's time before the next
hop. The installer pays (core 6.3): `with_jar` performs `clock` and the
store's effects; `send`, `get` and `open` stay `uses net.dial`. A
client without a jar keeps no cookies.
`http.client(os.net).with_jar(cookiejar.new_with(), os.clock)` is the usual
form (section 59). Golden `http_client_jar` (every backend, Go parity).

Proxies (decision 0617 B): `with_proxy(url)` sends every request
through the proxy at `url`, `with_proxy_for(f)` asks `f` for each
request's proxy and again for each redirect's URL (`None` connects
directly), and `with_proxy_func(f)` does the same with a chooser that can
fail (Go's Transport.Proxy, decision 0685): an `Err` fails the request as
`Connect` with `proxyconnect: MESSAGE`; `httpproxy.proxy_from_env(env)`,
section 82, is Go's ProxyFromEnvironment. A plain http request goes to the proxy with the
absolute URL as its target; an https one opens a `CONNECT host:port`
tunnel and runs TLS to the server inside it, verifying the server's
certificate as without a proxy, and HTTP/2 when the server's ALPN picks
it. The proxy URL's user and password become `Proxy-Authorization:
Basic`. A proxy may be http or https: an https proxy is reached over TLS,
its certificate verified against the proxy URL's host with the client's
roots, and for an https request the CONNECT and then the server's TLS run
inside that TLS connection (Go's Transport since 1.10). An
attenuated Net (`Net.only`) must admit the proxy's address as well as
the request's target, so a proxy cannot carry a request the Net refuses:
`Connect` with `denied by Net.only: proxy host:port`. A proxy answering
CONNECT with another status than 200 is `Connect` with the status's
reason text (Go's, `Proxy Authentication Required`). Without either
method a client connects directly: the environment's HTTP_PROXY is not
read (Go's DefaultTransport reads it). A CONNECT tunnel is not supported
on wasm.

`parse_url` accepts absolute RFC 3986 URLs with an
`http` or `https` scheme and a host; anything else is a `UrlErr`. An
`https` URL is requested over TLS (4.6).

Compression is net/http's Transport's: a request without its own
`Accept-Encoding` or `Range` field (and not `HEAD`) is sent with
`Accept-Encoding: gzip`, and a non-empty response body whose
`Content-Encoding` is `gzip` (any case) is decoded, with
`Content-Encoding` and `Content-Length` removed from its headers; a
body that does not decode is `Protocol` with gzip's text (`gzip: invalid
header`, `unexpected EOF`). A request that sets `Accept-Encoding` or
`Range` itself gets the body and headers as the server sent them.

### 4.6 TLS (HTTPS)

```
type TlsCert = tls.TlsCert                         // handle: a certificate chain with its private key (27)
pub fn tls_cert(cert_pem: Bytes, key_pem: Bytes) -> TlsCert ! TlsErr
struct TlsErr { msg: Str }
fn (s: Server) with_tls(certs: List[TlsCert]) -> Server
fn (s: Server) with_client_auth(mode: tls.ClientAuth, roots: tls.Roots? = None) -> Server
fn (c: Client) with_roots(pem: Bytes) -> Client ! TlsErr
fn (c: Client) with_cert(cert: TlsCert) -> Client
fn (c: Client) with_server_name(name: Str) -> Client
fn (c: Client) with_verify_conn(f: fn(List[x509.Certificate]) -> () ! Str uses sync) -> Client
fn (c: Client) with_verify(v: tls.Verify) -> Client
struct TlsOptions { server_name: Str, verify_conn: Bool, custom_roots: Bool, client_cert: Bool, verify: tls.Verify }
fn (c: Client) tls_options() -> TlsOptions
fn (r: Request) with_host(host: Str) -> Request
```

`with_server_name(name)` is Go's `tls.Config.ServerName`: the SNI and the name the certificate is verified against, in
place of the URL's host ("" keeps the URL's). `with_verify_conn(f)` is `tls.Config.VerifyConnection`: `f` gets the server's
certificates (leaf first) after the handshake and the verification mode's own check, before any request byte; an `Err`
text fails the connection with that text; it runs once per new connection. A client with a server name or hook is its own
pool key. `Request.with_host(host)` is Go's `Request.Host`: the Host of HTTP/1.1 and the `:authority` of HTTP/2 for the
request and each redirect whose `Location` is relative (an absolute `Location` drops it, as Go's `Client.Do`), while the
connection and the TLS name stay the URL's (decisions 0541 and 0792).

`with_verify(v)` selects how https checks the server's certificate (Go's `InsecureSkipVerify` for `Verify.None`;
`Verify.ChainOnly` checks the chain against the roots but not the name; the default is `Verify.Full`). It is UNSAFE
alone: `Verify.None` accepts any certificate, so a request on a `Verify.None` client without a `with_verify_conn` fails
("tls: Verify.None needs a verify_conn (an unverified connection must be pinned)"); pair it with a pin
(`tls.pin_sha256`, `tls.pin_sha1`) for a self signed server whose certificate is known only by its digest. A client with a
mode has its own pool key; `with_roots` keeps the server name, hook and mode, so the call order of the four does not
matter. A wasi:http component's host does TLS, so there `with_verify` has no effect.

```
fn serve_https(os: Os, r: http.Router) -> () ! Error uses (fs.read, net.listen) {
  let cert = http.tls_cert(os.fs.read("cert.pem")?, os.fs.read("key.pem")?)?
  http.server(os.net.listen(":8443")?, r).with_tls([cert]).serve()?
}
```

- `tls_cert` takes a PEM certificate chain (leaf first) and the PEM private
  key of its leaf (PKCS #1, PKCS #8, or SEC 1; RSA or ECDSA), and checks
  that they match. Its errors are Go's `tls.X509KeyPair` texts, for example
  `tls: private key does not match public key`. Reading the files is the
  caller's (with `Fs`), so no capability is hidden in the call.
- `with_tls` returns the server speaking HTTPS on its listener: TLS 1.2
  and 1.3 with Go's default cipher suites and ECDHE, `certs[0]` unless the
  client's server name (SNI) is one of another certificate's DNS names
  (wildcards in the leftmost label). An empty list makes `serve` fail with
  `Io("http: with_tls needs a certificate")`. Everything else in 4.4 holds
  (shutdown, the arena, `Content-Length`); a client that sends plain HTTP
  gets `400` with the body `Client sent an HTTP request to an HTTPS
  server.` and the connection closes. Failed handshakes are not logged.
- Protocols and HTTP/2 settings (decision 0434, Go 1.24's shape):

  ```
  enum Protocol { Http1, Http2, UnencryptedHttp2 }
  struct H2Config {                     // Go's HTTP2Config; 0: the default, out of range values clamped as Go
    max_concurrent_streams: Int = 0     // 250
    max_read_frame_size: Int = 0        // 1 MiB (16384 to 16 MiB)
    max_receive_buffer_per_connection: Int = 0   // 1 MiB
    max_receive_buffer_per_stream: Int = 0       // 1 MiB
    max_decoder_header_table_size: Int = 0       // 4096
    max_encoder_header_table_size: Int = 0       // 4096
    send_ping_timeout: Duration = 0s    // read silence before a PING; none
    ping_timeout: Duration = 0s         // the wait for its ack; 15 s
    write_byte_timeout: Duration = 0s   // no write progress closes the connection; none
    extended_connect: Bool = false      // RFC 8441 extended CONNECT (decision 0687; Go's GODEBUG=http2xconnect=1)
    min_ping_interval: Duration = 0s    // least time between a client's PINGs; not enforced
    ping_without_stream: Bool = false   // PINGs may come with no stream open
    max_connection_age: Duration = 0s   // a connection's age limit (+-10%); none
    max_connection_age_grace: Duration = 0s   // after it, the streams' time before the close; until they end
    strict_max_concurrent_streams: Bool = false   // a client waits for a stream at the server's cap instead of dialing (ADR 0803)
    conns_per_host: Int = 1             // a client spreads concurrent requests over up to this many connections (ADR 0803)
  }
  ```

  With `min_ping_interval` the server counts a client's PINGs as
  grpc-go's keepalive enforcement (http2_server.go handlePing): a PING
  sooner than it after the last one (2 hours while no stream is open,
  unless `ping_without_stream`), with no HEADERS or DATA sent between
  them, is a strike, and the third ends the connection with GOAWAY
  ENHANCE_YOUR_CALM, debug data "too_many_pings"; every PING is acked
  first. The native servers only: the Go backend's net/http has no
  such check and ignores both fields.

  With `max_connection_age` (grpc-go's MaxConnectionAge, the same
  +-10% jitter) a connection that old gets GOAWAY NO_ERROR, debug data
  "max_age", takes no new stream, and closes when its streams are done,
  or after `max_connection_age_grace` under them (a client then reads
  "http2: server sent GOAWAY and closed the connection"). The native
  servers only; the Go backend ignores both fields.

  With `extended_connect` the server's SETTINGS carry
  ENABLE_CONNECT_PROTOCOL 1 and a request may carry `:protocol`
  (`Request.protocol()`): a CONNECT with one needs a `:path` and is
  routed by it like any request. Off, as in Go, a `:protocol` is a
  stream error (PROTOCOL_ERROR). The Go backend turns it on only with
  `GODEBUG=http2xconnect=1` in the program's environment (decision 0687
  stage 4 sets it); the handler still starts once the request's body is
  complete (the tunnel handler is stage 2).

  Without `with_protocols` a server and a client speak `#{Http1,
  Http2}`. A server with `UnencryptedHttp2` serves HTTP/2 with prior
  knowledge (h2c: the client opens with the HTTP/2 preface) on a plain
  listener, and HTTP/1.1 on the same port when `Http1` is in the set;
  without `Http1` an HTTP/1.1 connection closes. A client with
  `UnencryptedHttp2` and not `Http1` opens an `http://` URL with HTTP/2
  prior knowledge; with both it uses HTTP/1.1 (it cannot know the server
  speaks h2c). Over TLS, a set without `Http2` leaves `h2` out of ALPN
  and one without `Http1` leaves out `http/1.1`. `serve` fails with
  `Io("http: with_protocols needs a protocol the listener can speak")`
  for an empty set, or a TLS server with neither `Http1` nor `Http2`.
  There is no `Upgrade: h2c` (RFC 9113 deprecates it; net/http has none).
  The native backends store the set and the config; the h2c server and
  client and the per connection settings land with decision 0434's
  native step.
- Mutual TLS (decision 0433): `with_client_auth(mode, roots)` makes the
  server ask for a client certificate in `mode` (std/tls's `ClientAuth`,
  Go's `tls.Config.ClientAuth`): `None` asks for none (the default);
  `Request` asks and checks nothing; `RequireAny` requires one and checks
  nothing; `VerifyIfGiven` checks one if given; `RequireAndVerify`
  requires one and checks it. A check verifies the client's chain against
  `roots` (Go's `ClientCAs`; the system's when `None`) with the
  `clientAuth` extended key usage and no host name. A client that fails
  the mode gets Go's alert (`remote error: tls: certificate required`,
  `remote error: tls: bad certificate`, ...) and the server logs nothing.
  A request's `tls_state()` has the client's certificates in
  `peer_certificates` and the chains that verified them in
  `verified_chains` (each leaf first, ending in a root; empty when the
  mode checked none). `with_cert(cert)` makes a client present `cert`
  when a server asks for one; without it, it presents none. The native
  backends do this over TLS 1.3 (a client presents a certificate only
  when one of the request's certificate authorities issued it, as Go's
  does) and over TLS 1.2.
- HTTP/2 (decision 0121): over TLS a server offers `h2` and `http/1.1`
  by ALPN and prefers `h2`, and the client offers both; plain `http` is
  HTTP/1.1 unless `with_protocols` says otherwise (below). Nothing else in the API changes, and every backend
  behaves as net/http's HTTP/2 does: a request from Go's client (or Xo's)
  carries `User-Agent: Go-http-client/2.0` and no `Connection` field,
  several `Cookie` fields arrive joined with `; `, and a response's
  `Connection` field is not sent (`close` ends the connection after its
  streams). Each request runs as a task of its own, many at once on a
  connection. Limits per connection: 250 concurrent streams, a header
  list of 1048896 bytes counting 32 per field (a larger one is answered
  `431`), 1 MiB flow control windows and frames; a client that resets
  streams faster than their handlers end is disconnected. A fault in a
  streamed body resets its stream, so the client gets
  `Protocol("stream error: stream ID 3; INTERNAL_ERROR; received from
  peer")` (a failure while a response body is read has no method and
  URL in its text, as on Go). When `serve` stops, streams in flight
  finish. The client keeps an HTTP/2 connection for later requests to
  the same host, as Go's Transport does (stream ids go up on it).
- The client verifies an `https` server's certificate chain and its host
  name (an IP address against the certificate's IP addresses) against the
  system's roots: macOS's trust settings, the CA bundle and directories of
  Linux (`SSL_CERT_FILE` and `SSL_CERT_DIR` override them there).
  `with_roots` returns a client that trusts the certificates of `pem`
  instead (for a private CA or a test certificate); `TlsErr("tls: no
  certificates found in PEM input")` when it has none. The TLS handshake
  must finish within 10 seconds and within the client's `timeout`, else
  `Timeout`.
- TLS failures are `ClientErr`s with Go's texts. A failure the TLS
  client reports itself is `Tls(err)` (decision 0644 T12, owner
  2026-11-15): `err.kind` is the tls error's type as Go's errors.As finds
  it inside net/http's error (`CertificateVerification` with the x509
  kind, `RecordHeader`, `EchRejection`, else `Other`), and `err.msg` the
  request's text, so the display is the `protocol error: ...` it was. A
  certificate that does not verify is `Tls` with the msg `Get
  \"https://...\": tls: failed to verify certificate: x509: ...`
  (`certificate signed by unknown authority`,
  `certificate is valid for a, b, not c`, `certificate has expired or is
  not yet valid: ...`, whose current time is in the local zone, as Go's,
  and in UTC on wasm), a server answering plain HTTP is `Protocol("...:
  http: server gave HTTP response to HTTPS client")`, and an alert of the
  server (no shared cipher suite, a required client certificate) is
  `Connect("remote error: tls: handshake failure")` (Go's net.OpError).
  A wasi:http component's host does the TLS, so its failures stay
  `Protocol`.
- Tests: `FakeNet` (8.1) and in memory listeners serve `https` URLs and
  `with_tls` servers in process, without TLS.
- The native backends (`--no-gc`) implement this in Xo (decision 0202):
  TLS 1.3 and 1.2, client and server, Go 1.26's defaults and texts.
  The client offers Go 1.26's groups in its order (the post quantum
  hybrids `X25519MLKEM768`, `SecP256r1MLKEM768` and
  `SecP384r1MLKEM1024`, then X25519, P-256, P-384 and P-521) and takes
  ECDSA certificates on P-256, P-384 and P-521 (P-224 too in chains and
  on TLS 1.2, as Go); the server takes `X25519MLKEM768`, X25519, P-256
  and P-384, and P-256 and P-384 ECDSA certificate keys. On macOS the
  system's roots are checked by the Security framework through the same
  calls Go makes. (Mbed TLS, decision 0105, was removed on 2026-10-15;
  `XO_LLRT_C=tlsio` and `tlssrv` are gone with it.)
- Environment switches, for compatibility and debugging (read by the
  runtime, every backend unless noted):
  - `XO_TLS_MLKEM=0`: the client offers none of the ML-KEM hybrids, so
    X25519 is its first and only key share (groups X25519, P-256, P-384,
    P-521), as Go's `GODEBUG=tlsmlkem=0`; for a server that mishandles a large
    ClientHello, and for handshake measurements without ML-KEM.
  - `XO_HTTP_MAX_BODY=<bytes>` (native backends): the largest request
    body the server reads (default 64 MiB; a longer one is cut short as
    a body whose client went away). Go has no such limit. A
    `handle_stream` route's body has none either (decision 0310). On
    HTTP/2 the unfinished bodies one connection buffers for streams not
    yet handed to a handler, plus the connection window the client
    holds, are capped together at four times this limit: the window
    comes back only within the cap. A stream is reset with
    REFUSED_STREAM before any handler sees it, so a client may retry
    it, when the client has no window left and no buffered body can
    end, or when its data would cross the cap (a connection window
    larger than the cap).

### 4.7 Response compression

```
fn gzip_responses(min_size: Int = 1024, level: compress.Level = compress.Level.Default) -> fn(Request, Next) -> Response
// r.wrap(http.gzip_responses())
```

A middleware that compresses responses with gzip (decision 0305, an Xo
addition: Go's standard library has none). It follows the rules of
klauspost/compress's gzhttp:

- **Passed through unchanged:**
  - a status below 200, 204, 304, or 206;
  - a response with its own Content-Encoding or a Content-Range;
  - a Content-Type that is compressed already: `image/*`, `video/*`,
    `application/zip`, `application/gzip`, `font/woff2`.
- **Vary.** Every other response gets `Vary: Accept-Encoding`, because
  its body could depend on that header.
- **When it compresses.** The request's Accept-Encoding must allow it: a
  `gzip` or `*` element whose q is not 0. A body must be `min_size`
  bytes or more; a streamed body needs a Content-Type of its own (its
  bytes are not sniffed). It then:
  - compresses the body with `compress.gzip` at `level`;
  - sets `Content-Encoding: gzip`;
  - drops Content-Length;
  - makes a strong ETag weak (`W/"..."`);
  - sets the Content-Type sniffed from the uncompressed body
    (`mime.detect_content_type`) when the response had none, so the
    server does not sniff the gzip bytes.
- **Streamed responses** run through a `compress.Compressor`. Each
  `BodyWriter.flush` flushes it (Go's `Writer.Flush`), so the client can
  decode what has been sent.
- Tests: golden http_gzip_responses (go, arm64, LLVM).

```
struct BodyCoder {                         // a streamed body's encoder
  write: fn(Bytes) -> Bytes uses sync
  flush: fn() -> Bytes uses sync
  finish: fn() -> Bytes uses sync
}
fn encoded_responses(token: Str, min_size: Int, whole: fn(Bytes) -> Bytes, stream: fn() -> BodyCoder) -> fn(Request, Next) -> Response
```

`encoded_responses` is gzip_responses for any Content-Encoding (decision
0674): the same rules, with `token` (lower cased) in place of `gzip` in
Accept-Encoding and Content-Encoding. `whole` encodes a buffered body;
`stream` makes a BodyCoder for each streamed response, whose `write`
output goes to the client, whose `flush` runs before the connection's
flush, and whose `finish` ends the body. gzip_responses is
`encoded_responses("gzip", ...)`, std/brotli's `responses` is
`encoded_responses("br", ...)`. Of two such middlewares the later `wrap`
(the inner one) encodes first and the outer passes a body with a
Content-Encoding: `r.wrap(http.gzip_responses()).wrap(brotli.responses())`
serves `br` to a client that takes it and gzip to the rest. Tests: golden
http_brotli_responses (go, arm64, LLVM; a token of its own included).

---

## 5. std/json

```
/// encode does not escape `<`, `>` and `&` (Go's Marshal does: Xo writes
/// what Go's Encoder writes with SetEscapeHTML(false)); JSON put into an
/// HTML `<script>` element by hand goes through html_escape first
/// (std/template's html mode escapes JSON data itself).
///
/// Security (owner, 2026-11-13; the decision 0616 json review, R1): the
/// minimal escaping is the default on purpose, as Go's encoding/json/v2
/// (HTML escaping is opt-in there, jsontext.EscapeForHTML; v1's Marshal
/// escapes only for compatibility). A JSON text embedded in an HTML
/// `<script>` element must be written with `json_writer()` (escape_html
/// is true by default), passed through `html_escape`, or put in through
/// std/template's HTML mode; written raw, a value holding `</script>`
/// closes the element.
/// `public: true` leaves every struct's server fields out, at any depth
/// (core 6.1, decision 0719): the text a client may see. The call is
/// pure; reading the fields is the encoder's, not the caller's.
pub fn encode[T: Json](v: T, public: Bool = false) -> Bytes
pub fn encode_str[T: Json](v: T, public: Bool = false) -> Str
pub fn decode[T: Json](data: Bytes) -> T ! DecodeErr
pub fn decode_str[T: Json](s: Str) -> T ! DecodeErr
/// decode with encoding/json's rules for null and missing fields (decision
/// 0553): a null leaves the value at its zero (Option, json.Patch and
/// json.Value keep their own null), and a missing field takes its zero
/// value (a declared default still wins). Other errors are decode's.
pub fn decode_go[T: Json](data: Bytes) -> T ! DecodeErr
pub fn decode_go_str[T: Json](s: Str) -> T ! DecodeErr
pub fn encode_indent[T: Json](v: T, prefix: Str = "", indent: Str = "  ", public: Bool = false) -> Bytes      // Go's MarshalIndent
pub fn encode_indent_str[T: Json](v: T, prefix: Str = "", indent: Str = "  ", public: Bool = false) -> Str
pub fn indent(text: Str, prefix: Str = "", indent: Str = "  ") -> Str ! DecodeErr      // Go's Indent over a text (the whitespace after the value is kept)
pub fn compact(text: Str) -> Str ! DecodeErr                                            // Go's Compact
pub fn html_escape(text: Str) -> Str                                                    // Go's HTMLEscape: < > & U+2028 U+2029 as \u escapes

struct DecodeErr { path: Str, msg: Str, go: Str = "" }    // go: encoding/json's text where go_text cannot derive it from msg, else ""; it displays as "at $.user.email: expected string"; a Map key's segment is ["KEY"], quoted (decision 0725): "at $.users[\"ann\"].age: expected integer"
fn (e: DecodeErr) go_text() -> Str    // encoding/json's text of a syntax error (decision 0553): "unexpected end of JSON input", "invalid character '}' looking for beginning of value"; a text that ends inside a literal, number or escape gives "invalid character ' ' in literal null (expecting 'l')" (msg keeps "invalid JSON: unexpected EOF", Decoder's text); a number past Float's range outside a struct field gives "json: cannot unmarshal number 1e400 into Go value of type float64" (task #1355); any other error returns msg

enum Patch[T] { Absent, Null, Value(v: T) } derive Json
fn (p: Patch[T]) apply_to(current: T) -> T    // Value(v) gives v; Absent and Null keep current
fn (p: Patch[T]) apply_opt(current: T?) -> T? // Absent keeps, Null clears, Value(v) sets
```

`derive Json` rules:

| Xo | JSON |
|---|---|
| struct | object, keys are field names, or a field's wire name (`kind as "type": Str`), or the `derive Json(case: camel \| pascal \| kebab \| snake)` rule (core 2.2, decision 0277) |
| `derive Json(match: fold)` struct or enum | keys matched as Go's encoding/json does: an exact key, else the first declared field whose key folds equal; the last selecting member wins; errors in Go's document order (core 2.2, decision 0550) |
| newtype (`type Email struct(Str)`) | its underlying value's JSON (core 2.8) |
| `T?` field | missing key or `null` decodes to `None`; `None` encodes as `null` |
| field with a default | missing key decodes to the default |
| other missing field | `DecodeErr` |
| `Patch[T]` field | missing key is `Absent`, `null` is `Null`, value is `Value(v)` |
| unknown keys | ignored |
| `Int`, `Float`, `Bool`, `Str` | number, number, boolean, string |
| `Int8`, `Int16`, `Int32`, `UInt8`, `UInt16`, `UInt32`, `UInt64`, `Float32` | number; decoding refuses a number out of the type's range (`expected integer` for a signed type, `expected non negative integer` for an unsigned one, `cannot unmarshal number 1e39 into Float32` for a Float32 past its largest value, Go's words with Xo's type), on every backend |
| `List[T]`, `Set[T]` | array |
| `Map[Str, V]` | object, keys sorted by their bytes as Go's encoding/json writes them (decision 0543; a `json.Value` object keeps its order) |
| valued enum (`enum E: Int` or `enum E: Str`, decision 0269) | the variant's value: a number or a string; decoding refuses a value no variant has (`unknown value 7 of enum Weekday`), or, with a catch-all variant (`Unknown(value: Str)`, decision 0493), keeps it there and writes it back unchanged |
| enum unit variant | string `"Variant"` (its wire name: `as "name"` or `case:`, decision 0478, core 2.3) |
| enum variant with fields | object `{"Variant": {fields}}`, the name and the fields' keys as above |
| tagged enum, `derive Json(tag: "type")` | object `{"type": "Variant", fields...}`, a wrapped struct's fields beside the tag; with `content: "data"`, `{"type": "Variant", "data": payload}` (decision 0478, core 2.3) |
| a type with its own form, `derive Json(via: P, to: f, from: g)` | P's encoding of `f(v)`; decoding decodes a P at the same path and calls `g`, whose error's Display text is the `DecodeErr` message (decision 0478, core 2.3) |
| tuple `(A, B, ...)` | array `[a, b, ...]`; decodes only from an array of exactly that length (decision 0088) |
| `()` | `null` |
| `Duration` | string `"1.5s"` (any `Duration.parse` form decodes) |
| `Time` | RFC 3339 string (decoding refuses a time outside the range of `Time`, decision 0364) |
| `Bytes` | base64 string |
| `json.Value` | any JSON value as it is (Go's `any` and `RawMessage`; decision 0408 S3): encodes to its own text, decodes to the node (a `null` is `Value.Null`) |
| `json.Number` | a JSON number kept as its text (Go's `json.Number`, decision 0673): decodes a number token exactly as written (a string, bool or `null` is "expected number"; `Number?` reads `null` as None), encodes the text (an empty text as `0`, a text that is not a JSON number as `null`); `int()`, `float()` with strconv's error texts |

Builtin types listed above implement `Json`, so `http.json(200, {"msg": "hi"})`
works without a struct.

- `encode_indent` is `encode` then `indent` (Go's MarshalIndent): every
  element and member on its own line, prefixed by `prefix` and one
  `indent` per level, `: ` after a key, an empty `[]` or `{}` as it is;
  `indent` over a text keeps every number's and string's spelling (the
  escapes of a string too) and drops the text's own whitespace; `compact`
  drops it and nothing else. A text that is not JSON is `parse_value`'s
  `DecodeErr`.

---

### 5.1 Values of any shape (decision 0299)

```
enum Value { Null, Bool(b: Bool), Int(n: Int), Num(n: Float), Str(s: Str), Trusted(kind: Str, s: Str), List(items: List[Value]), Object(fields: List[(Str, Value)]) }
pub fn to_value[T: Json](v: T) -> Value      // v's encoding as a Value
pub fn parse_value(text: Str) -> Value ! DecodeErr
fn (v: Value) encode() -> Str
fn (v: Value) get(key: Str) -> Value?        // an object's field
struct Number { text: Str } derive Eq, Hash  // a number's text (decision 0673)
fn (n: Number) int() -> Int ! DecodeErr      // Go's Int64
fn (n: Number) float() -> Float ! DecodeErr  // Go's Float64
```

- A number out of Float's range (`1e999`, `-1e309`) is an error at its
  path, `cannot unmarshal number 1e999 into Float` (Go's words with Xo's
  type), as `decode` of a Float gives; an underflow (`1e-999`) is `0.0`.
- Go's decoding into `any`, with two differences: a number without a
  fraction or exponent that fits an Int is `Int` (Go gives float64, which
  loses ids above 2^53), any other `Num`, except `-0`, which is
  `Num(-0.0)` so a Float keeps the sign of zero and `encode` writes `-0`
  as Go's encoding/json writes a float64 -0 (xo-lang/xo#8); an object
  keeps its keys in the order of the text, each key once at its first
  position with its last value (as `decode` reads objects; Go's map has
  no order).
- Errors are `decode`'s (`at $: invalid JSON: ...`, Go's texts).
- Arrays and objects nest at most 10,000 deep (Go's limit, also a bound on
  hostile input): the 10,001st opening bracket is `invalid character '['
  exceeded max depth` (`'{'` for an object), on every backend. Golden
  `json_depth`.
- `encode` writes the parts as `encode` does (strings escaped, numbers,
  objects in their order); `parse_value(v.encode())` gives `v` back.
- Uses: JSON whose shape varies (webhook bodies), and std/template's data
  (decision 0299).
- Golden `json_value` (every backend).

### 5.2 Streams of values (decision 0309)

```
struct Decoder {}                                   // move only
pub fn decoder(max_value: Int = 67108864) -> Decoder
fn (var d: Decoder) write(data: Bytes) -> List[Value] ! DecodeErr   // the values completed so far
fn (var d: Decoder) finish() -> List[Value] ! DecodeErr            // the rest
pub fn from_value[T: Json](v: Value) -> T ! DecodeErr
```

- Go's json.Decoder reading `any`, push style (as std/compress's
  Decompressor, decision 0305): bytes go in, finished values come out.
  The input is JSON values one after another with optional whitespace
  between them: NDJSON, concatenated objects, numbers separated by
  spaces.
- Values end where Go's scanner ends them: `01` is the values 0 and 1,
  `truex` is `true` and then an error. A value that the bytes so far do
  not finish (a number at the very end may still go on) waits for more,
  or for `finish`, where it is `invalid JSON: unexpected EOF`.
- Each value is read as `parse_value` reads it, with its errors; invalid
  UTF-8 in a string is U+FFFD, as in Go. As Go's Decoder returns the
  values before an error first, a `write` that finds an error after some
  values returns them, and the next call returns the error.
- A value longer than `max_value` bytes is `invalid JSON: value exceeds
  max_value (N bytes)`, so a stream that never closes a value is bounded
  (Go has no bound).
- Tested against Go's json.Decoder on 1,200 generated streams, some cut
  short or with a byte changed, written in random pieces
  (internal/stdtest/testdata/corpus/json, scripts/stdcorpus).
- `from_value` decodes a Value into T as `decode` decodes its text.
- `derive Json` fields marked `as "key,omitempty"` (core 2.2) are left
  out of `encode`'s output when empty.
- Goldens `json_stream` and `json_omitempty` (every backend).
- A field whose wire string is exactly `-` (`as "-"`, `json "-"`) is
  left out of `encode` and `decode`, as Go's `json:"-"` (core 2.2,
  decision 0622); `-,` is the key `-`. Golden `derive_skip`.
- The wire option `string` (decision 0555, core 2.2), `as "n,string"`,
  writes a scalar field (`Bool`, an integer, `Float`, `Float32`, `Str`,
  or an `Option` of one) as a JSON string holding its literal, as Go's
  `json:",string"` does: `5` as `"5"`, `true` as `"true"`, a `Str` quoted
  twice (`"\"abc\""`), `None` as `null`. `omitempty` is decided before
  quoting. Decoding wants a JSON string or `null`: its text, with no
  space around it, must be exactly a JSON literal of the field's type;
  otherwise `DecodeErr` with `invalid use of ,string struct tag, trying to
  unmarshal "TEXT" into T` (an unquoted value: `... unquoted value into
  T`), a number out of range keeping its own message. `null`, or the
  string `"null"`, goes to the field's own decoder as `null` does (an
  `Option` becomes `None`). `to_value` and `from_value` follow.
  Golden `json_string` (every backend).

### 5.3 Tokens (decision 0495)

```
enum Token { ObjectStart, ObjectEnd, ArrayStart, ArrayEnd, Key(s: Str), Str(s: Str),
             Number(text: Str), Bool(b: Bool), Null }
struct TokenReader {}                               // move only
pub fn token_reader(max_token: Int = 67108864) -> TokenReader
pub fn tokens(data: Bytes) -> TokenReader           // a whole text, read by next
fn (var r: TokenReader) write(data: Bytes) -> List[Token] ! DecodeErr
fn (var r: TokenReader) finish() -> List[Token] ! DecodeErr
fn (var r: TokenReader) next() -> Token? ! DecodeErr
fn (var r: TokenReader) more() -> Bool
fn (r: TokenReader) offset() -> Int
fn (var r: TokenReader) skip() -> () ! DecodeErr
fn (var r: TokenReader) value() -> Value ! DecodeErr

struct JsonWriter {}                                // move only
pub fn json_writer(escape_html: Bool = true) -> JsonWriter
fn (var w: JsonWriter) object_start() / object_end() / array_start() / array_end()
fn (var w: JsonWriter) key(name: Str) / str(s: Str) / int(n: Int) / bool(b: Bool) / null()
fn (var w: JsonWriter) float(f: Float) / number(text: Str) / raw(text: Str) / value(v: Value) -> () ! DecodeErr
fn (var w: JsonWriter) finish() -> Bytes
```

- The reader is the state machine of Go's `Decoder.Token` (stream.go:
  tokenState, tokenStack, tokenError), so tokens, errors (`invalid
  character ',' after array element`), `more` (Decoder.More) and `offset`
  (Decoder.InputOffset) are Go's. Differences: an object member's name
  is `Key`, a number is its text as written (Go's UseNumber), and the
  input that ends inside an array or object is `invalid JSON: unexpected
  EOF` (Go returns io.EOF there, as at a clean end). The empty text and
  white space give None. Values follow one another, as in 5.2.
- `tokens(data)` reads a text in memory with `next`; `write` and `finish`
  take bytes in pieces, as `Decoder` does, with the same rule for an error
  after some tokens (the next call returns it) and `max_token` bounding a
  string or number that is not complete.
- Strings are read as `decode` reads them (invalid UTF-8 and lone
  surrogate escapes are U+FFFD). `skip` steps over the next value (an
  array or object whole, found by its brackets and then checked) and
  `value` reads it as `parse_value` does, on a reader made by `tokens`;
  on a `token_reader`, whose `write` and `finish` return every token,
  both are `DecodeErr` `skip and value read a text given to json.tokens;
  a token_reader's write returns every token`.
- The writer inserts commas and colons and writes strings as encoding/json
  does (`"`, `\`, control characters, U+2028, U+2029 and invalid
  UTF-8 escaped; `<`, `>`, `&` as `\u003c`, `\u003e`, `\u0026` when `escape_html`) and
  floats as Go's floatEncoder (shortest form, exponent below 1e-6 or from
  1e21). `float` refuses NaN and infinities, `number` text that is not a
  JSON number, `raw` text that is not JSON (it is written compacted). A call
  out of order (a value where a key is due, `array_end` with no open
  array, `finish` with one open) faults. Top level values are separated by
  a newline.
- Tested against Go's Decoder.Token, More and InputOffset on 1,200
  generated streams and 55 hand picked ones, read whole and in random
  pieces, and against Marshal's strings and floats
  (internal/stdtest/testdata/corpus/jsontoken, scripts/stdcorpus);
  twin bench/perf/jsontoken.

## 6. std/log

The log functions perform the `log` effect (core 6.1, decision 0156): no
capability (there is nothing to pass from `main`), but a `pub` function
that logs declares `uses log`. `configure` performs `stdio`, not `log`.

```
pub fn debug(msg: Str, fields: Map[Str, Debug] = {}) uses log, caller   // also info, warn, error, and Logger's; caller: core 6.6
pub fn configure(out: Stdio, level: Level = Level.Info, format: Format = Format.Text) uses stdio
enum Level { Debug, Info, Warn, Error }
enum Format { Text, Json }
struct Record { level: Level, msg: Str, fields: Map[Str, Str], module: Str }   // as captured in tests (8.6)
```

```
log.info("listening", {"addr": addr, "port": port})
```

`enabled(level: Level) -> Bool` (decision 0558) says whether a record of
`level` would be written under the configured level. A call to `debug`,
`info`, `warn` or `error` (and the same methods of a `Logger`) is compiled
as `if enabled(level) { call }`: below the configured level its arguments
(the message, the fields and everything inside them) are not evaluated,
so an argument's side effect does not run, unlike Go's `log/slog`. A call
through a function value is not guarded (the callee's own check drops the
record). Golden `log_lazy` (every backend).

A `Logger` carries fields onto every record it writes (decision 0413,
log/slog's `Logger.With`):

```
struct Logger {}
pub fn with(fields: Map[Str, Debug]) -> Logger
fn (l: Logger) with(fields: Map[Str, Debug]) -> Logger         // the logger's fields plus these
fn (l: Logger) info(msg: Str, fields: Map[Str, Debug] = {}) uses log   // also debug, warn, error
```

```
let rl = log.with({"req": req_id})
rl.info("start")                       // ... INFO start req=r1
rl.warn("slow", {"ms": 120})           // ... WARN slow req=r1 ms=120
```

A record has the logger's fields first, in the order they were given
(a derived logger's after its parent's), then its own; a record's field
replaces the logger's value of the same name in the logger's place. A `Logger` is
a value: copies are independent and it is safe to share between tasks.
Records go to the same sink, level and format as the module functions'
(`configure` applies to both). A logger made in a dependency's code
names that dependency (below), wherever its methods are called.

Groups (decision 0678, log/slog's `Group` and `Logger.WithGroup`) put
fields under a name: text writes dotted keys, JSON a nested object.

```
struct Group {}
pub fn group(fields: Map[Str, Debug]) -> Group                 // a field value
pub interface LogValuer { fn log_value(self) -> Value }
pub fn valuer[T: LogValuer](v: T) -> Valued                    // a field value: v.log_value(), resolved at the call (decision 0799); a LogValuer without Display text needs no valuer: passed as a field it is written as its log_value(), called where it becomes Debug
fn (l: Logger) with_group(name: Str) -> Logger                 // later fields go under name
```

```
log.info("served", {"req": log.group({"method": "GET", "status": 200})})
                         // text: ... INFO served req.method=GET req.status=200
                         // JSON: {..., "req":{"method":"GET","status":200}}
log.with({"app": "demo"}).with_group("http").warn("slow", {"ms": 120})
                         // ... WARN slow app=demo http.ms=120
```

As in Go, a group under an empty key puts its members beside the other
fields, an empty group (or a `with_group` no field reaches) is left out,
and `with_group("")` changes nothing. A handler sees a group in
`Record.values` as `Value.Group` and its members in `Record.fields`
under their dotted keys. A `Group`'s Debug text is its dotted form
(`method=GET status=200`); its Display text is an encoding the log
functions read back on the native backends, not meant for people.

A key in both a logger's `with` fields and the call's is written twice,
`with`'s first, as log/slog's handlers write it:
`log.with({"a": 1}).info("m", {"a": 2})` gives `... INFO m a=1 a=2` and
`{..., "a":1,"a":2}` (owner, 2026-12-11, task #1980). A handler finds
these in `Record.attrs: List[(Str, Value)]`, in that order;
`Record.fields` and `Record.values` stay maps, holding the call's value
for such a key. `attrs` is empty for a record of the package functions
(`log.info`), whose fields are one map.

Every record includes the time. A record written by the code of a
dependency (a required module version, not the main module or a
workspace module) names it, `<module path>@<version>` (decision 0173):
text records put it in brackets after the level
(`2026-10-11T09:00:00Z WARN [github.com/acme/billing@v1.2.0] retrying`),
JSON records as the key `"module"`, which replaces a field of the same
name (a dependency cannot attribute its record to another module), and
`Record.module` holds it in tests (`""` for the main module's records).
The call's source file decides: a closure of the main module run by a
dependency logs as the main module. Records of the main module carry no
attribution, on every backend (cmd/xo TestLogAttribution checks the
text and JSON records and `Record.module` on Go, arm64, and LLVM).
`xo audit` lists each dependency's log
call sites with the attribution its records carry.

**Handlers** (decision 0617 C). A handler receives every record in place
of `configure`'s standard error:

```
interface Handler[fx: Effects] {
  fn enabled(self, level: Level) -> Bool
  fn handle(self, r: Record) uses fx
}
pub fn configure_handler(h: Handler) uses stdio      // and h's fx (core 6.3)
interface Sink[fx: Effects] { fn write_line(self, line: Str) -> () ! Str uses fx }
pub fn stderr_sink(out: Stdio) -> Sink[stdio]        // also stdout_sink
pub fn file_sink(f: File) -> Sink[fs.write]
pub fn conn_sink(c: Conn) -> Sink[net.dial]
pub fn func_sink[fx: Effects](f: fn(Str) uses fx) -> Sink[fx]
pub fn text_handler[fx: Effects](out: Sink[fx], level: Level = Level.Info, level_var: LevelVar? = None, replace: (fn(List[Str], Str, Value) -> (Str, Value)?)? = None, add_source: Bool = false) -> Handler[fx]   // also json_handler; level_var read per record; replace is slog's ReplaceAttr: (groups, key, value) to (key, value), None drops (decision 0799); add_source writes Record.source
struct Source { function: Str, file: Str, line: Int }   // Record.source: Source? (None for a record a handler or test made): the log call's site (core 6.6 CallSite)
pub fn level_var(l: Level = Level.Info) -> LevelVar   // log/slog's LevelVar: level(), set(l), text(), parse_set(s); copies share one cell
pub fn multi[fx: Effects](hs: List[Handler[fx]]) -> Handler[fx]
pub fn level_range[fx: Effects](h: Handler[fx], min: Level, max: Level) -> Handler[fx]
pub fn dropped() -> Int uses log
pub fn discard() -> Handler                          // enabled for no level (log/slog's DiscardHandler; decision 0799)
fn (l: Level) text() -> Str                          // DEBUG, INFO, WARN, ERROR; also its Display (decision 0799)
fn (static: Level) parse(s: Str) -> Level ! LevelErr // a name in any case; an offset (INFO+2) is an error (owner, xw #780)
fn (r: Record) with_fields(fields: Map[Str, Debug]) -> Record   // log/slog's Record.AddAttrs
fn (v: Value) text() -> Str                          // also kind() (slog's Kind names) and equal(other) (decision 0799)
enum Value { Str(s: Str), Int(n: Int), UInt(n: UInt64), Float(f: Float), Bool(b: Bool), Time(t: Time), Dur(d: Duration), Any(text: Str), Group(fields: Map[Str, Value]) }
```

```
let errs = log.level_range(log.text_handler(log.stderr_sink(os.stdio)), log.Level.Error, log.Level.Error)
let all = log.json_handler(log.file_sink(f), log.Level.Debug)
log.configure_handler(log.multi([errs, all]))   // main declares uses stdio, fs.write
```

The installer pays (core 6.3): `configure_handler` performs the
handler's effects, and code that logs keeps `uses log`. `text_handler`
and `json_handler` write the lines `configure` writes, except that
`text_handler` quotes a key, or a string or `Any` value, with
strconv.Quote where log/slog's TextHandler would (empty, a byte below a
space, a space, `=`, `"`, or a rune that is invalid, a space or not
printable: `a="x y"`, `"x y"=1`) and writes a whole-number `Float`
as slog does, strconv's `'g'` without Xo's `.0` (`f=1`, `f=0`,
`f=1e+21`; decision #693, owner 2026-12-04) and a `Time` as slog's
appendRFC3339Millis does (RFC 3339 with three fraction digits,
truncated, in UTC: `t=2026-12-04T10:20:30.123Z`). In JSON, from
`json_handler` and `configure` alike, a `Time` is an RFC 3339 string
with the nanoseconds' trailing zeros removed and a `Duration` an
integer of nanoseconds (`"d":1500000000`), as encoding/json and
slog's JSONHandler write them (owner decision #709, task #1437), and
the keys are `time`, `level` and `msg` first, then the fields in the
order the record gives, a group nested where its field was, as
log/slog's JSONHandler writes them (task #1651); a sink's error is
not raised: the line is dropped and counted (`dropped()`), as Go's slog
drops a handler's errors. With `add_source`, a record with a call
site gets slog's `source` attribute after `level`: in JSON a group
`"source":{"function":...,"file":...,"line":N}`, in text
`source=FILE:LINE` after the message; `file` is the path relative to
the module root (core 6.6), a record without a site writes none, and
`replace` sees it under the key `source`. A handled record carries `time` and
`values`, each field as a `Value` (log/slog's `Value`): `Int`, `UInt`,
`Float` and `Bool` by the field's static type, a string as `Str`, any
a `Time` as `Time` and a `Duration` as `Dur`, any other type as `Any`
with its text.
`configure` replaces a handler, and the handler is released at exit.
Under `xo test` the records are still kept for `testing.logs()`. Golden
`log_handlers` (every backend, Go parity).

**[later]** The current span and the
request id (toolchain 11.6) are not attached yet. Without `configure`, logs go
to standard error as text at `Info`.

Under `xo test` (decision 0057) each test has its own log sink, starting at
`Info` with no output configured. Records that would go to standard error
are buffered instead and printed under the test's result only when the
test fails (or with `xo test -v`), like `t.Log` in Go; `--json` adds them
as a `log` array to the test's line. `log.configure(os.stdio, ...)` in a
test (or in a `main` run by `testing.run_main`) sends records to the fake
standard error instead, as in a program. Either way every record that
passes the level is also kept for `testing.logs()` (section 8.6). Nothing
logged in a test reaches the real standard error.

---

## 7. std/task

**Resource budgets** (decision 0173). `task.with_budget` bounds the work
of a call, typically a dependency's, against compute and memory denial of
service: `cpu` is the CPU time its tasks use
(user and system, on each thread's CPU clock, outside blocking waits,
also under a `FakeClock`; on wasm running time on the monotonic clock;
Windows' thread times move in 15.6 ms ticks; decision 0805),
`alloc` is bytes allocated, and `steps` counts loop iterations and calls,
a deterministic unit. The budget covers every task started inside the
call, wherever it is started, and nested budgets all apply. Code polls
the budget at the start of every loop iteration and at the entry of
every function that calls user code, so under a budget a pure loop or a
recursion is a cancellation point. The polls are compiled only into a
program that calls `with_budget` somewhere (one without a budget is
unchanged); there they cost a nil check outside a budget. Ceilings are checked every 1024 steps of a thread (the last
quantum before a `steps` ceiling is shortened to hit it exactly). A ceiling passed
after the last check (a body that ends within a quantum, or std code,
which is not polled) is still reported: when the body ends,
`with_budget` returns `Err(Exceeded(...))`.
Deferred code runs shielded and is not unwound; budgeted shielded code
that goes past twice a ceiling faults (`XO-F008`). Limits: on the Go
backend `alloc` is the process wide allocation since the budget started
(Go keeps no count per goroutine), an upper bound that also counts other
tasks running at the same time; one std operation (a large `repeat`, a
sort) is not interrupted. The native backends (`--no-gc`, decision 0175) poll at
every loop iteration and at the entry of every function of the
program's own modules (leaf functions too, so a step count runs a little
higher than on the Go backend) and count `alloc` exactly per task (the
bytes each task allocated); `XO-F008` there names the `with_budget` call
as its location.

```
enum Timed[E] { TimedOut, Failed(from E) } derive Display
enum Isolated[E] { Faulted(info: Fault), Failed(from E) } derive Display
struct Fault { msg: Str, location: Str, frames: List[Str] } derive Display

pub fn with_timeout[T, E, fx: Effects](clock: Clock, d: Duration, f: fn() -> T ! E uses fx) -> T ! Timed[E]
    uses (clock, fx)
    // runs f in a child scope; on expiry cancels it, waits for it to unwind, returns Err(TimedOut)

pub fn isolate[T, E, fx: Effects](f: fn() -> T ! E uses fx) -> T ! Isolated[E] uses fx

enum Budgeted[E] { Exceeded(resource: Str), Failed(from E) } derive Display
struct Budget { cpu: Duration, alloc: Int, steps: Int }    // 0: no ceiling
pub fn budget(cpu: Duration = 0s, alloc: Int = 0, steps: Int = 0) -> Budget
pub fn with_budget[T, E, fx: Effects](clock: Clock, b: Budget, f: fn() -> T ! E uses fx) -> T ! Budgeted[E]
    uses (clock, fx)
    // runs f in a child scope under the budget; when a ceiling is passed cancels
    // the scope, waits for it to unwind, returns Err(Exceeded("cpu" | "alloc" | "steps"))

pub fn is_canceled() -> Bool
pub fn stop_requested() -> Bool          // the first shutdown signal arrived (core 7.5)
pub fn stopping() -> Chan[()]            // closed when a stop is requested
pub fn deadline(clock: Clock) -> Time? uses clock   // decision 0430: Go's ctx.Deadline()
    // the nearest with_timeout deadline the current task works under, on clock;
    // None outside every with_timeout. A spawned task keeps the deadline in force
    // where it was spawned, also after that with_timeout's body returned

pub fn map_concurrent[T, R, E, fx: Effects](items: List[T], limit: Int, f: fn(T) -> R ! E uses fx)
    -> List[Result[R, E]] uses fx
    // runs f on every item with at most `limit` at once; results are in input order;
    // one failure does not stop the others (use with_timeout for a deadline)

struct Group {}                              // handle; see core 7.1
fn (g: Group) spawn[T, E, fx: Effects](f: fn() -> T ! E uses fx) -> Task[T, E] uses fx
fn (g: Group) spawn_background[E, fx: Effects](f: fn() -> () ! E uses fx) uses fx
fn (g: Group) spawn_pinned[T, E, fx: Effects](f: fn() -> T ! E uses fx) -> Task[T, E] uses fx
    // g.spawn on an OS thread of its own (core 7.1, decision 0816's addendum);
    // foreground only; send it requests on channels

pub fn map_concurrent_until[T, R, E, fx: Effects](clock: Clock, d: Duration, items: List[T], limit: Int,
    f: fn(T) -> R ! E uses fx) -> List[Result[R, Timed[E]]] uses (clock, fx)
    // like map_concurrent, but items not finished after d are cancelled and give
    // Err(TimedOut); finished results are kept, in input order

pub fn once[T, E]() -> Once[T, E]           // Once is a handle: copies share it
fn (o: Once[T, E]) get[fx: Effects](f: fn() -> T ! E uses fx) -> T ! E uses fx
    // the first caller runs f; concurrent and later callers wait for and share its
    // result. If the running caller is cancelled before f finishes, the next
    // waiter runs f instead. A failed result is shared too; use a new Once to retry.
    // A fault in f is shared with every waiter as well.

pub fn semaphore(permits: Int) -> Semaphore  // Semaphore is a handle: copies share permits
fn (s: Semaphore) with[R, E, fx: Effects](f: fn() -> R ! E uses fx) -> R ! E uses fx
    // waits for a permit (cancellation point), runs f, releases the permit
```

When `f` cannot fail, `E` is `Never` and the `Failed` variant can be left out of
a `match` (core 2.3).

**From Go's sync and context** (task #1741). Go's concurrency API maps
onto Xo's structured concurrency as below. Every row is by design, not a
gap: a Go test of the left column has no Xo port of its own, and cites
this table.

| Go | Xo | Why |
|---|---|---|
| `sync.Mutex` | `Mutex[T].with` (core 5.4) | the lock owns the data it guards; no unlock to forget |
| `sync.RWMutex` | `Mutex[T].with_read` | shared reads on the same `Mutex`, writers preferred |
| `sync.Cond` | `Chan` (`send`, `recv`, `close`) | a wait for a state change is a message |
| `sync.Map` | `Mutex[Map[K, V]]` | one map type; the lock is explicit |
| `sync.Pool` | none | reference counting frees a value when its last use ends, so there is no collector pressure for a pool to relieve |
| `sync.Once`, `OnceValue` | `task.once()`, `Once.get` | |
| `sync.WaitGroup`, `errgroup.Group` | `scope s { ... }`, `Group`, `Task.await` | a scope joins every task it started before it returns |
| `sync/atomic` | `Atomic[T]` (core 5.4) | |
| `semaphore.Weighted` | `task.semaphore(n).with` | |
| `context.WithCancel`, `CancelFunc` | `s.cancel()` on a scope (core 7.1); `task.is_canceled()` | cancellation follows the scope tree, not a value passed down |
| `context.WithTimeout`, `WithDeadline`, `ctx.Deadline()` | `task.with_timeout`, `task.deadline` | |
| `context.AfterFunc` | `defer` in the scope, or a task that waits on `task.stopping()` | cleanup runs when the scope ends, shielded (core 3.5) |
| `context.Cause`, `WithCancelCause` | the error the cancelling call returns (`Timed.TimedOut`, `Budgeted.Exceeded(resource)`) | the reason is a typed value, not a side channel |
| `ctx.Done()` on shutdown | `task.stopping()`, `task.stop_requested()` | |
| `context.WithValue`, `ctx.Value` | explicit parameters and capabilities | no hidden, untyped values; what a function needs is in its signature |

---

## 8. std/testing

`os`, `expect`, and `testing` are predeclared in test blocks; `expect` and
`testing` are also available anywhere in `_test.xo` files (core 9.2).

Native test binaries (`xo test --no-gc`, decision 0083) give the same fakes:
the same virtual clock (from 2026-01-01T00:00:00Z), the same seeded `Rand`
values, in memory listeners on ports from 49152, FakeNet handlers and
failures, captured streams and log records, MemFs (decision 0108),
`set_input` and reading standard input, FakeProc's `run` and `on_run`
(decision 0107), and `os.tasks` (canceled when the test ends, decision
0109). `os.proc.exit` ends the test (it passes), and inside `run_main`
unwinds main back to it. `testing.gen` and property tests make the Go
backend's values for a seed, and a failing property test reports the
same case and shrunk input (decision 0120). With `xo test --real` a test
gets real capabilities for the effects it declares (with `clock`, `net`,
or `proc` its clock is the real one). Many tests share a process, the
fakes starting over for each, and a test the process does not survive
runs again alone (decision 0235). `xo test --timeout=D` limits each
test's CPU time on every backend, with 10 times D of real time for a
test that waits (default 60s, 0 for none, core 9.2);
natively the harness kills the process of a test past it.

```
struct TestOs {
  net: FakeNet
  fs: MemFs
  clock: FakeClock
  rand: Rand          // seeded from the test seed
  env: FakeEnv
  stdio: FakeStdio
  proc: FakeProc
  secrets: Secrets    // an in-memory keyring on every OS (decision 0584)
  tasks: task.Group   // lives for the test; cancelled when the test ends
}
```

Each fake satisfies its capability interface and adds control methods.
`only` on `FakeNet`, `FakeEnv`, and `FakeProc` attenuates the fake as
on the real capability (3.2, 3.5, 3.7): a test can check that a
library given `os.net.only([...])` fails with `Denied` elsewhere.

A test's `os.secrets.keyring()` is `Some` on every OS: an in-memory
keyring, empty when each test starts, whose `user_persistent()` is ring 7
and whose keys behave as the kernel's (an `add` of an existing ring, kind
and description replaces the payload; `search`, `read` and `unlink` of a
missing key fail with `NotFound`). `testing.run_main`'s Os shares it.
`only([])` drops it as on the real Secrets. `os.secrets.keychain()` is
`Some` on every OS too, an in-memory keychain kept with the test's keys
(apart from every keyring), with the real keychain's semantics.
`os.secrets.dpapi()` is `Some` on every OS: not encryption, a reversible
wrap (a prefix, the entropy, the data XOR 0x5A) whose `unprotect` fails
with code 13 (ERROR_INVALID_DATA) for a blob it did not make or another
entropy.

### 8.1 FakeNet

```
fn (n: FakeNet) handle(pattern: Str, h: fn(http.Request) -> http.Response uses sync)
    // pattern: "[METHOD ]<absolute url pattern>", e.g. "GET https://api.test/users/{id}"
    // a second handle with the same method, URL prefix and path pattern replaces the first (last wins; Go's ServeMux panics)
fn (n: FakeNet) handle_tls(pattern: Str, cert: tls.TlsCert, h: fn(http.Request) -> http.Response uses sync)
    // handle for https with the server's certificate: the client's checks run first (decision 0544)
fn (n: FakeNet) fail(pattern: Str, err: http.ClientErr)       // every matching request, until clear_failures
fn (n: FakeNet) fail_next(pattern: Str, err: http.ClientErr)  // the next matching request only
fn (n: FakeNet) clear_failures()
fn (n: FakeNet) requests() -> List[http.Request]     // every request seen, including failed ones
```

- `handle_tls` runs, for an `https` request it matches, the checks of a real handshake for the client against `cert`
  before the handler: the chain against the client's roots (`with_roots`, else the system's) and the name against the
  leaf (the URL's host, or `with_server_name`), as `with_verify` allows (`Verify.None` skips both and needs a
  `with_verify_conn`, `ChainOnly` skips the name), then `with_verify_conn`. A refusal fails the request with
  `ClientErr.Connect` and the handshake's text before the handler runs. The handler's `req.tls_state()` is `Some` with
  version "TLS 1.3", the cipher suite and `server_name` (the SNI the client sent, "" for an IP address); a plain `handle`
  on an `https` URL is not checked. A FakeNet handler's `req.host()` is the request's own (`with_host`), else the URL's
  host and port as written (Go's `Request.Host`; decision 0544).
- `http.client(os.net)` calls registered handlers in process. Unhandled
  requests fail with `ClientErr.Connect("no fake handler for GET ...")`.
- `os.net.listen(":0")` gives an in memory listener, so a real `http.server`
  can be tested end to end with `http.client(os.net)`. Its `addr()` is
  `127.0.0.1:49152`, then `:49153`, ... A request to a listener whose
  `serve` has not started yet waits until it starts, like a connection in
  a real socket's backlog (a test that never serves it reports a deadlock
  naming the wait); after `serve` returns, requests fail with
  `ClientErr.Connect`. A serving `http.server` also accepts the raw
  connections `os.net.dial` makes to its listener and serves each as a
  real connection (HTTP/1.1 requests, an upgrade's hand-off included, so
  `websocket.dial` reaches a `websocket.upgrade` route), as net/http's
  Server serves every connection its listener accepts (task #120). On the
  Go backend these connections are served in tasks of the server's scope,
  not net/http's goroutines, since an in memory connection is read through
  its task.
- `Client.send` reaches a handler or a served router as one call, and
  the whole response comes back, an `http.stream` body made in full
  (2026-11-07: a `handle` handler's stream came back empty natively).
  `Client.open` runs the handler in its own task (2026-11-07 for every
  request; from 2026-11-04 for one whose body is a source, `http.pipe` or
  `with_body_reader`, which is then full duplex): the request body is the
  source or the whole body, the head comes back when the handler returns
  its response, and a streamed response's writes reach `read` as they are
  flushed, so a test can read one server-sent event before the handler
  writes the next, or write, read the answer and write again before it
  closes the pipe. Only tasks and channels carry it, so the test
  scheduler's seed and replay hold.
- Raw connections (decision 0292): `os.net.dial(addr)` connects to the
  open in memory listener at `addr` and returns at once, the connection
  waiting in the listener's backlog until `accept()` returns its other
  end; without one it fails with `Refused`. `listen` takes a host name
  too (`listen("db.test:5432")` listens at exactly that address, so a
  program dialing its configured host reaches the fake), and fails with
  `Io("address already in use")` while another listener has the
  address. What one end writes the other reads, in order; a read returns
  what is buffered (at most the size asked) and waits while nothing is;
  each direction buffers 64 KiB and a write waits for room. Closing one
  end ends the other's reads (`None` after the bytes it holds) and fails
  its writes (`Io("write tcp: connection reset by peer")`); closing the
  listener resets the connections still in its backlog. Reads, writes,
  and accept are task waits (cancellation, the virtual clock, the
  deadlock report), and `tls.client` passes the bytes through as on
  every FakeNet connection (27).

### 8.2 FakeClock

Virtual time starting at `2026-01-01T00:00:00Z`. When every task in the test is
blocked, time jumps to the next timer. Timers due at the same instant fire in
the order they were scheduled. Time does not move while cancelled tasks
unwind. `advance(d)` fires every timer due within `d`, in order, and lets the
woken tasks run before returning.

```
fn (c: FakeClock) advance(d: Duration)
fn (c: FakeClock) set(t: Time)
fn (c: FakeClock) sleeps() -> List[Duration]          // every sleep requested, in order
// FakeClock also has sleep_or_cancel (3.3), on virtual time
```

### 8.3 MemFs

In memory, case sensitive by default. `write` creates missing parent
directories. `write` sets the modified time to the
virtual clock's now; `rename` keeps the source's modified time. Paths in
`fail_next` and `files` are relative to the test's `os.fs` root; `fail_next`
matches an operation if any of its path arguments equals the given path
(for `rename`, either the source or the target).

```
enum FsOp { Read, Write, Rename, Remove, CreateDir, ReadDir }
fn (f: MemFs) fail_next(op: FsOp, path: Str, err: FsErr)   // next matching op fails once; `*` matches any run of characters within a segment
fn (f: MemFs) set_case_sensitive(on: Bool)
fn (f: MemFs) set_disk_usage(u: DiskUsage)       // what disk_usage answers (decision 0426); all zero before
fn (f: MemFs) files() -> Map[Str, Bytes]                  // every file, by path
```

MemFs implements the handles, links, globs, and locks of 3.1: a read
handle reads the contents as they were at `open`; a write handle writes
through at once; permission bits default to `0o644` for a file and
`0o755` for a directory; `read`, `read_text`, `open`, `copy`, `stat`, and
`exists` follow symbolic links (a chain of more than 40 is `Io`); a lock
held by one task makes another task's `lock` wait (deadlocks are
reported as for a `Mutex`). `fail_next` applies with `Read` (open, copy)
and `Write` (create, open_append, append, set_mode, symlink, lock).


`check_fs(fs, expected)` is Go's `fstest.TestFS` (task #1554): it walks
`fs` from its root and checks that the ways of listing and reading agree,
for any `Fs` (MemFs, an attenuated capability, or a type of the program's
own): `read_dir` twice (names valid, sorted, `path` the joined path),
`read_dir_entries`, `stat` of each entry against its listing (a link
through `read_link`, not followed), `glob` of a pattern that only matches
the directory (and a malformed one refused), and each file read whole,
through a handle in pieces of one and two bytes to its end, with
`read_at`, `seek` and the handle's `stat`, and closed twice. `fs` must hold
at least the `expected` paths (none at all when `expected` is empty);
when one has a directory, `fs.sub` of the first such directory is checked
too. The result is every error found, one a line (Go joins them into one
error). Xo's `Fs` cleans paths, so Go's checks that `a//b` or `/a` fail
have no counterpart, and a directory with a glob character in its path
gets no `glob` check (Xo's glob has no escape).

```
fn check_fs(fs: Fs, expected: List[Str]) -> () ! List[Str] uses fs.read
```

### 8.4 FakeEnv, FakeStdio, FakeProc

```
fn (e: FakeEnv) set(name: Str, value: Str)
fn (e: FakeEnv) set_args(args: List[Str])
fn (s: FakeStdio) set_input(text: Str)
fn (s: FakeStdio) set_input_bytes(data: Bytes)        // set_input for any bytes
fn (s: FakeStdio) set_tty(width: Int)                 // the streams are terminals of width columns (0: not), 24 rows
fn (s: FakeStdio) set_size(rows: Int, cols: Int)      // terminals of that size; a change sends Signal.WindowChange
fn (s: FakeStdio) hold_input()                        // input stays open: a read past it is Timeout under a deadline
fn (s: FakeStdio) output() -> Str                     // everything printed to stdout
fn (s: FakeStdio) errors() -> Str                     // everything printed to stderr
fn (p: FakeProc) exit_code() -> Int?                  // set when exit was called
fn (p: FakeProc) signal_after(d: Duration)            // next run_main gets SIGTERM after d (virtual time)
fn (p: FakeProc) on_run(cmd: Str, out: ProcOutput)    // also answers Cmd runs (3.8)
fn (p: FakeProc) killed() -> List[Str]                // the signals kill recorded, "NAME PID" (3.7)
fn (p: FakeProc) runs() -> List[Str]                  // the commands asked to run, oldest first, found or not
```

`runs` lists every command the test's code asked to run (`Proc.run`, `Cmd.output`, `Cmd.run`, `Cmd.spawn`, a pipeline's
commands), in order, whether or not `on_run` answered it (an unanswered one is listed and fails with NotFound, so a test tells
"not run" from "run and missing"). An entry is the program and then each argument, separated by single spaces; the program or
an argument that is empty, contains a space, or that Go's `strconv.Quote` writes differently from its plain text is written as
`strconv.Quote` writes it (`"my sub"`, `"a\"b"`), so a test can rebuild the arguments. Real processes (`--real`) record nothing.

`FakeProc.kill(pid, signal)` checks its arguments as `Proc.kill` does and
records the signal instead of sending it (decision 0190).

In a test, `os.proc.exit(code)` records the code and unwinds the code under
test back to the test block, which continues.

```
pub fn run_main[fx: Effects](main: fn(Os) -> () ! Error uses fx, os: TestOs, args: List[Str] = []) -> Int
    uses fx
    // runs a program's main against fakes and returns its exit status
    // (0, 1 for an error returned from main, or the code passed to exit)
```

Std enums are named with their module (`testing.FsOp.Rename`); the prefix may
be omitted when the expected type is known (`fail_next(Rename, ...)`).

### 8.5 Generators

Property tests (`test "x" for v: T`) generate values for any type built from
builtin types, structs, and enums. `testing.gen[T](seed: Int) -> T` produces
one value directly.

A property test parameter of type `testing.Gen` is the case's generator
itself (decision 0764): the body builds its input by hand and every draw
is one of the case's recorded choices, so it replays, shrinks and is
reported (`g = testing.Gen`, then `(N choices drawn)`) like a generated
value. Each draw shrinks toward its first value. A replay draws its
recorded choices, then the first value of each draw: while shrinking, a
case that draws more than the smallest failing case so far is not smaller
and stops there; a saved case replayed with 65,536 draws past its
choices fails (a loop that ends only on a draw above the first value
would not end, task #848).

```
struct Gen {}
fn (g: Gen) int() -> Int                    // the property tests' Int (small values and edges)
fn (g: Gen) int_in(lo: Int, hi: Int) -> Int // lo..=hi; a fault when hi < lo
fn (g: Gen) bool() -> Bool
fn (g: Gen) chance(n: Int) -> Bool          // true one time in n (always for n <= 1)
fn (g: Gen) bytes(max: Int) -> Bytes        // up to max bytes
fn (g: Gen) str(max: Int) -> Str            // up to max runes of the generated alphabet
fn (g: Gen) pick[T](xs: List[T]) -> T       // a fault when xs is empty
fn (g: Gen) value[T]() -> T                 // what a parameter of type T would be
fn (g: Gen) expect(kind: Str, input: Bytes, answer: Str) // an answer the Go reference checks
fn reference(module: Str)                   // names the test's Go reference program
```

`g.expect(kind, input, answer)` records an answer for the test's Go
reference program to check (decision 0764 items 7 and 8): kind is a word
(no space), answer one line, a fault otherwise. `testing.reference("M")`
names that program, `internal/goref/M` in the test's directory or one
above it, a Go package main that reads `ID KIND HEX` lines and prints
`ID ANSWER`. `xo test --fuzz --ref` builds it once, sends it the expects
of each batch of 1,000 passing cases, and fails a case whose answer
differs (shrunk with the reference asked on each step); the saved file
stores Go's answers as `want KIND HEX ANSWER` lines, and plain `xo test`
compares the replayed case's expects with them by kind and input, with
no Go. Without `--ref` an expect is only recorded.

Hostile values for parsers and arithmetic (ported from internal/hostile),
drawn with `g.pick`:

```
fn hostile_ints() -> List[Int]              // 0, ±1, the extremes, ±2^b and its neighbors
fn hostile_uints() -> List[Int]             // unsigned 64 bit edges as Int bit patterns
fn hostile_lengths(width: Int) -> List[Int] // over-long length prefixes of width (1 to 64) bits
fn hostile_digits() -> List[Str]            // decimal texts at and past Int's and UInt64's range
fn hostile_hex() -> List[Str]               // hexadecimal texts at and past 64 bits
fn hostile_utf8() -> List[Bytes]            // invalid and edge UTF-8
fn hostile_cut_utf8(s: Str) -> List[Bytes]  // each cut of s inside a rune, both halves
fn hostile_depths() -> List[Int]            // 1000, 10000, 100000
fn hostile_nest(open: Str, close: Str, n: Int) -> Str // open n times, then close n times
```

### 8.6 Captured logs

```
pub fn logs() -> List[log.Record]     // records logged so far in this test, oldest first
```

A record's `fields` hold each value's text form, in the order given. Only
records at or above the sink's level are kept (`Info` unless the test
calls `log.configure`). Each test, and each case of a property test,
starts with none; tasks of the test and a `main` run by `run_main` log to
the same list. Outside a test, `logs()` is empty.

```
test "a failed purge is logged" {
  purge_once(broken_db(), os.clock)
  let recs = testing.logs()
  expect(recs.map(fn(r) { r.msg })) == ["purge failed"]
  expect(recs[0].level) == log.Level.Warn
}
```

### 8.7 Scaling guards

```
pub fn growth[T, E, fx: Effects](n: Int, f: fn(Int) -> T ! E uses fx, limit: Float = 24.0) -> Float ! E uses fx
```

- `growth(n, f)` is how many times longer `f(n)` takes than `f(n / 8)`:
  about 8 for linear work, 64 for quadratic, so a scaling guard expects
  it under 24 (`expect(testing.growth(20000, fn(n: Int) -> Int ! Str {
  ... }).or_fault("growth")) < 24.0`). A round runs both sizes; a round
  at or over `limit` is run again, up to 8 rounds, keeping each size's
  fastest time. Times are the monotonic clock's, also in a test on the
  FakeClock. When `f(n)` ran under 20 ms the answer is 0.0 (too short to
  tell). An error of `f` is the answer's. With `XO_TEST_GUARDS=off` in
  the process's environment `f(n)` runs once and the answer is 0.0: a
  run that checks something else (a cache, a build) under load turns
  the timing guards off and keeps what they check.
- A std test asserts no fixed wall or CPU budget (`task.budget(cpu:)`,
  `now() - start < 2s`), which `--race`, `--check=free,guard` or a
  loaded host break: TestStdChecks refuses one unless its line or the
  line before carries `// wall budget: REASON` (a blocked call ends
  promptly, a speed guard at one size; task #1976).

### 8.8 Hostile peers

For a property that compares a module's client with the Go reference
client against one server (decision 0764 item 9, task #1519).
`peer_listen` is a loopback listener both clients dial, and `peer_serve`
answers its n connections in turn through a script that speaks the
protocol (it reads the request and writes the answer) and returns what
the test wants kept; the property closes over its own Mutex in the script
to keep what each connection sent, and the reference's KIND client dials
the same address, so both meet the same answer and their results (and,
where the protocol's requests are comparable, their bytes) can be
compared. The serve task runs beside the clients.

```
fn peer_listen(net: Net) -> Listener ! NetErr
fn peer_serve(n: Int, l: Listener, script: fn(ServerConn, Int) -> Bytes uses (net.listen, sync)) -> () ! NetErr
```

A test that uses a peer declares `uses (net, clock)`; without `--real`
the fake listener and connections serve it in memory, and the reference
client needs `--real`. A datagram peer (DNS, UDP) has no in-memory
socket: its property binds `std/udp` on loopback, declares `uses net`,
and runs under `--fuzz --real`, which serves its cases in the test's
serving binary (decision 0764's addendum, task #1505).

---

## 9. std/path

Pure helpers for `/` separated paths, the form every `Fs` capability uses on
every OS (section 3.1).

```
pub fn join(a: Str, b: Str) -> Str   // joins and cleans
pub fn split(p: Str) -> (Str, Str)   // dir, to and including the last "/", and file
pub fn dir(p: Str) -> Str            // all but the last element, "." if none
pub fn base(p: Str) -> Str           // the last element
pub fn ext(p: Str) -> Str            // extension with the dot, or ""
pub fn clean(p: Str) -> Str          // removes `.`, `..`, repeated `/`
pub fn is_abs(p: Str) -> Bool        // starts with "/"
pub fn rel(base: Str, target: Str) -> Str?   // filepath.Rel, lexical
pub fn is_local(p: Str) -> Bool      // filepath.IsLocal (Unix rules)
pub fn split_list(p: Str) -> List[Str]   // filepath.SplitList: ":" off Windows, ";" on it
pub fn to_slash(p: Str) -> Str       // filepath.ToSlash: "\" to "/" on Windows
pub fn from_slash(p: Str) -> Str     // filepath.FromSlash: "/" to "\" on Windows
pub fn abs(fs: Fs, p: Str) -> Str ! FsErr uses fs.read   // filepath.Abs
pub fn eval_symlinks(fs: Fs, p: Str) -> Str ! FsErr uses fs.read   // filepath.EvalSymlinks

struct PathErr { pattern: Str }      // a pattern `match` cannot parse
pub fn is_match(pattern: Str, name: Str) -> Bool ! PathErr
                                     // `*` any run of non-`/`, `?` one non-`/`,
                                     // `[a-z]` and `[^a-z]` a byte class, `\c` c
```

`is_match` matches the whole of `name`, and a malformed pattern is `PathErr`
(Go's `path.ErrBadPattern`), reported even when `name` cannot match.

`rel(base, target)` is Go's filepath.Rel on `/` paths (2026-11-15): the
path that joined to `base` cleans to `clean(target)` (`"."` for the same
path, `../c` for a sibling), None where Go errors: one path absolute and
the other not, or `base` leaving `..` elements that only the file system
could resolve. `is_local(p)` is filepath.IsLocal with the Unix rules:
false for "", an absolute path, or one whose cleaned form is `..` or
starts with `../`.

`split_list(p)` is filepath.SplitList with the target's separator (2026-12-04):
`:` elsewhere and `;` on Windows, where a quoted span keeps its `;` and
every `"` is then removed; `""` is no path, and the other pieces are kept as
they are (an empty piece included). `to_slash(p)` is filepath.ToSlash: on
Windows `\` becomes `/`, elsewhere p is returned unchanged (`\` is an
ordinary byte of a name, section 3.1). `from_slash(p)` is filepath.FromSlash,
the reverse, for a path an OS level program takes.

`abs(fs, p)` is filepath.Abs through an Fs, which gives the working
directory: an absolute p is cleaned (on Windows a drive path `C:/x` or a UNC
path is absolute, and a path rooted at `/` without a drive is on the working
directory's drive), and a relative p is joined with `fs.cwd_path()`. A
Windows drive-relative path (`C:foo`, resolved by Go against that drive's
working directory, which an Fs does not hold) is joined with `fs.cwd_path()`
when it names wd's drive and with that drive's root otherwise (`C:/foo`).

`eval_symlinks(fs, p)` is filepath.EvalSymlinks through an Fs: each
component of p is looked up in turn and a symbolic link replaced by its
target (relative to the link's directory, or absolute), `..` applied to
what is resolved so far, and the result cleaned; a relative p stays
relative. A missing component is `NotFound`, a file before more
components `NotDir`, and more than 255 links an `Io` error with Go's
text `EvalSymlinks: too many links`.

Go's path package's results on every backend. Every backend runs one
implementation, std/path.xo, and `clean` is Go's algorithm.

---

## 10. std/sql

Status: draft (2026-10-08), implemented on every backend: the in memory
driver (`sql.memory`, ported to Xo for native builds, decision 0083, with
the same results and error texts; `max_open` does not bound it, as it
runs one statement at a time) and drivers written in Xo (decision 0278,
10.7). `sql.open(net, "postgres", dsn)` opens Postgres natively (10.8),
`sql.open(net, "mysql", dsn)` MySQL (10.10);
on the Go backend, and for any other driver name on every backend,
`sql.open` reports an unknown driver. A `Row`'s Debug text is its
columns and values on every backend, `Row(a: 1, b: "x", c: null)`;
`value` gives each column's value.

### 10.1 Opening

```
struct Db {}                                 // handle: copies share the database

pub fn open(net: Net, driver: Str, dsn: Str,
            max_open: Int = 10, max_idle: Int = 2, max_lifetime: Duration = 30m,
            max_idle_time: Duration = 0s,                     // Go's DB.SetMaxIdleTime
            roots: Bytes = b"", loc: time.Zone = time.utc(),   // roots: 10.8, 10.10; loc: 10.10
            server_pub_key: Bytes = b"",                      // 10.10
            on_notice: (fn(Notice) uses sync)? = None,                  // 10.12
            on_trace: (fn(TraceRecord) uses sync)? = None,              // 10.13
            allowed_keys: List[Str]? = None,                   // Postgres connection string allow list; 10.8
            max_lifetime_jitter: Duration = 0s,                // random 0..this added to max_lifetime
            min_conns: Int = 0, min_idle_conns: Int = 0,       // pool minimums; pgxpool's
            oauth_token: (fn() -> Str ! Str uses sync)? = None) // Postgres OAUTHBEARER provider; 10.8
    -> Db ! SqlErr uses net.dial
pub fn memory(schema: Str = "") -> Db ! SqlErr         // no capability, no effect
// std/testing: fake_db(schema: Str) -> Db ! SqlErr    // same as memory(schema)
```

A network driver is opened from the `Net` capability, so a function that is not
given a `Net` (or an already opened `Db`) cannot reach a database. The in
memory driver performs no I/O and needs no capability; it is what tests use.
`schema` is a `;` separated list of statements run on the fresh database.

Pooling: `max_open` bounds the operations and open transactions in flight on a
`Db`; a task over the limit waits (a cancellation point, it gets `Canceled`).
`max_idle` and `max_lifetime` are passed to the driver (the in memory driver
ignores them); a connection idle longer than `max_idle_time` (0 for none) is
closed instead of reused, as Go's `DB.SetMaxIdleTime`. `max_open` below 1 or a
negative `min_conns` or `min_idle_conns` is `Param`. `max_lifetime_jitter` adds
a random duration in 0 to it to each connection's `max_lifetime`, so a pool's
connections do not all close at once (pgxpool's `MaxConnLifetimeJitter`).
`min_conns` and `min_idle_conns` are the minimum open and idle connections the
pool opens at once and keeps (`pgxpool.Config.MinConns` and `MinIdleConns`).
`allowed_keys` restricts the keys a Postgres connection string may set: `None`
allows every key, `Some(keys)` refuses any key not listed as `Param`
(`connection string key "k" is not in ConnStringAllowedKeys`) before any setting
is used, with `dbname` and `database` interchangeable, the URI `ssl=true` alias
accepted as `ssl` or `sslmode`, and an implied multi-host port list exempt
(pgconn's `ParseConfigOptions.ConnStringAllowedKeys`); another driver refuses
it as `Param`.

Every operation on a `Db` or `Tx` declares `uses net.dial`, because the `Db`
may be network backed. Declaring more than the in memory driver performs is
allowed (core 6.2), so the same code runs against both.

### 10.2 Parameters and values

```
enum SqlValue {
  Null, Integer(n: Int), Text(s: Str), Real(f: Float), Flag(b: Bool), At(t: Time),
  Blob(b: Bytes),                    // bytea, BLOB (decision 0278)
  JsonText(s: Str),                  // json, jsonb: the JSON text
  Array(items: List[SqlValue], dims: List[ArrayDimension]),  // flat row-major elements and their dimensions
}
struct ArrayDimension { length: Int, lower_bound: Int }  // pgx's ArrayDimension; lower_bound is 1 unless explicit
pub fn null() -> SqlValue
pub fn int(n: Int) -> SqlValue       // also str, float, bool, time
pub fn bytes(b: Bytes) -> SqlValue
pub fn json[T: Json](v: T) -> SqlValue             // JsonText of json.encode_str(v)
pub fn array(items: List[SqlValue]) -> SqlValue      // one dimensional, lower bound 1; [] for empty
pub fn array_dims(items: List[SqlValue], dims: List[ArrayDimension]) -> SqlValue
```

Parameters are written `$1`, `$2`, ... and passed as a `List[SqlValue]`
(`[sql.str(name), sql.int(age)]`). Decision: a closed enum rather than
`List[Display]`, because the driver needs the type of each value (an `Int` and
its text look the same through `Display`), and the five variants cover the
column types every driver has. The count must equal the highest placeholder
number, else `Param`. Values are never interpolated into the statement by the
library; build the statement text from constants.

### 10.3 Queries

```
fn (d: Db) query(q: Str, args: List[SqlValue] = []) -> List[Row] ! SqlErr uses net.dial
fn (d: Db) query_one(q: Str, args: List[SqlValue] = []) -> Row ! SqlErr uses net.dial   // NoRows if empty; extra rows ignored
fn (d: Db) exec(q: Str, args: List[SqlValue] = []) -> ExecResult ! SqlErr uses net.dial
fn (d: Db) ping() -> () ! SqlErr uses net.dial
fn (d: Db) close() -> () ! SqlErr               // later operations fail with Closed; idempotent

struct ExecResult { rows_affected: Int, last_insert_id: Int }   // id is 0 when the driver has none
```

`query` runs a statement that returns rows, `exec` one that does not. A
write with a `RETURNING` clause returns rows, so it goes through `query`
(or `query_one`); through `exec` its rows are dropped.

A result is read as a cursor with `rows` (decision 0479, Go's
`*sql.Rows`):

```
fn (d: Db) rows(q: Str, args: List[SqlValue] = []) -> Rows ! SqlErr uses net.dial
fn (t: Tx) rows(q: Str, args: List[SqlValue] = []) -> Rows ! SqlErr uses net.dial
fn (r: Rows) columns() -> List[Str]
fn (r: Rows) column_types() -> List[ColumnType]   // Go's Rows.ColumnTypes (decision 0609), below
fn (r: Rows) next() -> Row? ! SqlErr uses net.dial          // None after the last row
fn (r: Rows) next_as[T: SqlRow]() -> T? ! SqlErr uses net.dial
fn (r: Rows) close() uses net.dial                          // idempotent
fn (d: Db) each(q: Str, args: List[SqlValue], f: fn(Row) -> () ! SqlErr uses sync) -> () ! SqlErr uses net.dial
```

The Postgres driver reads the rows off the socket as `next` asks, so a
result larger than memory can be walked (the server waits while the
client does not read); the in memory database and the Go backend read the
result whole and hand it out row by row. `rows` holds a pool connection
from the first row to the end: `next` returning `None` or an error
releases it, and `close` before the end reads and discards the rest and
releases it. A `Rows` that is neither read to the end nor closed keeps the
connection, so use `defer rows.close()` or `each`, which closes in every
path (an error from `f` ends the walk and is returned). On a `Tx` the
transaction's connection is busy until the cursor ends or is closed.
`query` and `query_as` are `rows` read to the end.

**Prepared statements** (decision 0648 item 6, Go's `*sql.Stmt`):

```
fn (d: Db) prepare(q: Str) -> Stmt ! SqlErr uses net.dial
fn (t: Tx) prepare(q: Str) -> Stmt ! SqlErr uses net.dial
fn (s: Stmt) query(args: List[SqlValue] = []) -> List[Row] ! SqlErr uses net.dial   // also query_one, exec, rows
fn (s: Stmt) query_as[T: SqlRow](args: List[SqlValue] = []) -> List[T] ! SqlErr uses net.dial  // and query_one_as
fn (s: Stmt) text() -> Str
fn (s: Stmt) describe() -> StatementDescription ! SqlErr uses net.dial   // pgconn's StatementDescription
fn (s: Stmt) close() uses net.dial                 // idempotent

struct StatementDescription {
  fields: List[ColumnType] = []   // the result columns a query returns, before it runs
  param_oids: List[Int] = []      // the Postgres type OIDs of $1, $2, ..., in order
}
```

`describe` gives the statement's result columns and parameter types from
the server's Describe (Postgres's ParameterDescription and RowDescription,
`pgconn`'s `StatementDescription`), preparing the statement on a pool
connection when it is not prepared there yet; a driver with no server
statement (the in memory database, std/sqlite) returns empty lists.

`Db.prepare` prepares `q` on one pool connection at once, so an error
in it is the call's; a `Stmt` then runs on any connection, preparing
again on each it first runs on, as Go's database/sql does (10.7). The
Postgres driver uses a named statement (`xo_s1`, `xo_s2`, ... per
connection: Parse and Describe, then Bind and Execute per run, Close at
the end), the MySQL driver COM_STMT_PREPARE, COM_STMT_EXECUTE and
COM_STMT_CLOSE whatever `interpolateParams` says. Both refuse a count of
arguments that is not the statement's placeholders with `Param` (`the
statement has N placeholders and M arguments`) before sending it. The
in memory database, std/sqlite and the Go backend's drivers bound with
`use go` run the text each time. `Tx.prepare` prepares on the
transaction's connection; the statement ends with the transaction
(later runs are `TxDone`). After `close`, runs are `Closed`.

**Several result sets** (decision 0648 item 7, Go's
`Rows.NextResultSet`):

```
fn (d: Db) query_all(q: Str, args: List[SqlValue] = []) -> List[ResultSet] ! SqlErr uses net.dial
fn (t: Tx) query_all(q: Str, args: List[SqlValue] = []) -> List[ResultSet] ! SqlErr uses net.dial
fn (s: ResultSet) columns() -> List[Str]
fn (s: ResultSet) column_types() -> List[ColumnType]
fn (s: ResultSet) rows() -> List[Row]
fn (s: ResultSet) rows_affected() -> Int   // a batch query's count (10.13); 0 here
```

A `;` separated script (MySQL with `multiStatements=true`, Postgres's
simple query protocol, the in memory database) gives one set per
statement that returns columns, in order (a SELECT that matches nothing
is a set with no rows); the other statements run and give none. The
first error is the call's. `query` and `rows` of a script give its
first set. On the in memory database the statements run in order and
the tables change only when all succeed (as `exec`'s script); a script
of more than one statement takes no arguments (`Param`).

`named` (pgx's `NamedArgs` and `StrictNamedArgs`, decision 0679) rewrites
`@name` placeholders to `$n` for any query method:

```
fn named(q: Str, args: Map[Str, SqlValue], strict: Bool = false) -> (Str, List[SqlValue]) ! SqlErr
fn named_args[T: SqlRow](v: T) -> Map[Str, SqlValue]   // pgx StructArgs (decision 0682): each field but `-` under its decode column name
let (q, a) = sql.named("SELECT * FROM t WHERE id = @id OR parent = @id", {"id": sql.int(7)})?
db.query(q, a)?                                   // "... id = $1 OR parent = $1", [Integer(n: 7)]
```

A name starts with a letter or `_` and goes on with letters, digits and
`_`, matched exactly; numbers follow first use. `@` inside a quoted
string (`'...'`, `E'...'`), a quoted identifier, a dollar quoted string
or a comment is left alone. A name with no argument is NULL, and an
unused argument is ignored; with `strict` either is a `Param` error.

`copy_from` (decision 0479, pgx's `CopyFrom`) loads rows with COPY FROM
STDIN in the text format:

```
fn (d: Db) copy_from(table: Str, columns: List[Str], rows: fn() -> List[SqlValue]? ! SqlErr uses sync) -> Int ! SqlErr uses net.dial
fn (t: Tx) copy_from(...) -> Int ! SqlErr uses net.dial
fn quote_ident(name: Str) -> Str                   // "name", a double quote doubled, U+0000 dropped (pgx's Identifier.Sanitize)
```

`rows` is called until it returns `None`; each row is a list of values in
the order of `columns`, sent in CopyData messages of about 64 KiB; the
result is the number of rows copied. An error from `rows` sends CopyFail
(the server rolls the COPY back) and is returned. `table` and `columns`
are identifiers, quoted by the driver; values are never interpolated. The
in memory database and the Go backend insert the rows one by one (rows
copied before an error from `rows` stay; use a transaction). A driver
without COPY returns `Driver` from `DriverConn.copy_from`, which every
driver implements since decision 0479.

`copy_to` (decision 0679, pgconn's `CopyTo`) runs a `COPY ... TO STDOUT`
statement and gives the data to `out` as the server sends it, in the
COPY's own format (text by default: tab separated, `\N` for NULL, a
newline per row; `WITH (FORMAT csv)` for CSV). The result is the rows
copied. Data sent before a server error has reached `out` when the error
returns. An error from `out` stops the copy and is returned, and the
connection is dropped (the server is still sending), as pgconn closes
it. MySQL, SQLite, the in memory database and the Go backend's bound
drivers return `Driver`; a Xo driver implements `DriverConn.copy_to`.

```
fn (d: Db) copy_to(q: Str, out: fn(Bytes) -> () ! SqlErr uses sync) -> Int ! SqlErr uses net.dial
fn (c: Conn) copy_to(...) -> Int ! SqlErr uses net.dial
fn (t: Tx) copy_to(...) -> Int ! SqlErr uses net.dial
```

Large objects (decision 0679, pgx's `LargeObjects`) live in a
transaction and go through the server's `lo_*` functions, so they work
on any driver whose server has them:

```
enum LoMode { Read, Write, ReadWrite }                           // INV_READ, INV_WRITE
struct LargeObject { fd: Int }                                   // an open object's descriptor
fn (t: Tx) lo_create(oid: Int = 0) -> Int ! SqlErr uses net.dial  // 0: the server picks the oid
fn (t: Tx) lo_open(oid: Int, mode: LoMode = LoMode.ReadWrite) -> LargeObject ! SqlErr uses net.dial
fn (t: Tx) lo_write(o: LargeObject, b: Bytes) -> Int ! SqlErr uses net.dial
fn (t: Tx) lo_read(o: LargeObject, n: Int) -> Bytes ! SqlErr uses net.dial
fn (t: Tx) lo_seek(o: LargeObject, offset: Int, whence: Int = 0) -> Int ! SqlErr uses net.dial
fn (t: Tx) lo_tell(o: LargeObject) -> Int ! SqlErr uses net.dial
fn (t: Tx) lo_truncate(o: LargeObject, size: Int) -> () ! SqlErr uses net.dial
fn (t: Tx) lo_close(o: LargeObject) -> () ! SqlErr uses net.dial
fn (t: Tx) lo_unlink(oid: Int) -> () ! SqlErr uses net.dial
```

`lo_write` and `lo_read` split at 1 GiB less 1 KiB per call as pgx
does; a short write, a read longer than asked, and an unlink the server
reports as not done are `Driver` errors with pgx's messages. `lo_read`
returns fewer than `n` bytes at the end of the object (pgx's `io.EOF`).
A missing object is the server's error (`Server`, code 42704).

### 10.4 Rows

```
struct Row {}
fn (r: Row) columns() -> List[Str]
fn (r: Row) column_types() -> List[ColumnType]    // the result's, as Rows.column_types
fn (r: Row) values() -> List[SqlValue]            // in column order (Go's Rows.Scan into []any, pgx's Rows.Values); two columns of one name: the accessors by name read the first
fn (r: Row) value(name: Str) -> SqlValue ! SqlErr  // the column's value as read (pgx's Rows.Values)
fn (r: Row) is_null(name: Str) -> Bool ! SqlErr
fn (r: Row) int(name: Str) -> Int ! SqlErr       // also str, float, bool, time
fn (r: Row) int_opt(name: Str) -> Int? ! SqlErr  // also str_opt, float_opt, bool_opt, time_opt
fn (r: Row) bytes(name: Str) -> Bytes ! SqlErr   // also bytes_opt
fn (r: Row) json[T: Json](name: Str) -> T ! SqlErr   // a json column (or text) decoded; a decode error is Mismatch
fn (r: Row) ints(name: Str) -> List[Int] ! SqlErr    // an array of integers; also strs; a NULL element is Mismatch
fn (r: Row) items(name: Str) -> List[SqlValue] ! SqlErr  // an array's elements
```

Accessors read by column name (the first column of that name). A missing
column is `NoColumn`; a value of another type, or NULL read by a non optional
accessor, is `Mismatch(column, msg)`. `float` also accepts an integer. The
`_opt` forms map NULL to `None`.

Rows into structs (decision 0061):

```
interface SqlRow {}                              // prelude marker; only `derive SqlRow` implements it
fn (r: Row) decode[T: SqlRow]() -> T ! SqlErr
fn (d: Db) query_as[T: SqlRow](q: Str, args: List[SqlValue] = []) -> List[T] ! SqlErr uses net.dial
fn (d: Db) query_one_as[T: SqlRow](q: Str, args: List[SqlValue] = []) -> T ! SqlErr uses net.dial
fn (t: Tx) query_as[T: SqlRow](q: Str, args: List[SqlValue] = []) -> List[T] ! SqlErr uses net.dial
fn (t: Tx) query_one_as[T: SqlRow](q: Str, args: List[SqlValue] = []) -> T ! SqlErr uses net.dial
```

`derive SqlRow` is allowed on a struct without type parameters whose fields
are `Int`, `Float`, `Str`, `Bool`, `Time`, `Bytes`, or an `Option` of one
of them, or `List[Int]` or `List[Str]` (array columns, read with `ints`
and `strs`; decision 0278), else XO0404 at the derive. `decode` reads
each field from the column of the same name, or of its wire name
(`created as "created_at": Time`), or under `derive SqlRow(case: ...)`
(core 2.2, decision 0277), with the rules of the accessors above: a
missing column is
`NoColumn(name)`, a value of another type is `Mismatch(column, msg)`, NULL is
`None` for an `Option` field and `Mismatch` for any other. Fields are read in
declaration order and the first failure is returned. Columns without a field
are ignored, so `SELECT *` works with a struct naming some of the columns.
Field defaults do not apply: every field needs its column. `query_as` is
`query` followed by `decode` of every row; `query_one_as` is `query_one`
followed by `decode` (`NoRows` when there is no row).

```
struct Note {
  id: Int
  owner: Int
  body: Str
  expires: Time
  tag: Str?
} derive SqlRow, Json

fn notes(db: sql.Db, owner: Int) -> List[Note] ! sql.SqlErr uses net.dial {
  db.query_as[Note]("SELECT * FROM notes WHERE owner = $1 ORDER BY id", [sql.int(owner)])
}

fn add(db: sql.Db, owner: Int, body: Str, at: Time) -> Note ! sql.SqlErr uses net.dial {
  db.query_one_as[Note]("INSERT INTO notes (owner, body, expires) VALUES ($1, $2, $3) RETURNING *",
    [sql.int(owner), sql.str(body), sql.time(at)])
}
```

### 10.5 Transactions

```
enum Isolation { Default, ReadUncommitted, ReadCommitted, RepeatableRead, Serializable }
fn (d: Db) begin(isolation: Isolation = Isolation.Default, read_only: Bool = false, deferrable: Bool = false) -> Tx ! SqlErr uses net.dial
fn (t: Tx) begin() -> Tx ! SqlErr uses net.dial    // a savepoint
fn (t: Tx) query(q: Str, args: List[SqlValue] = []) -> List[Row] ! SqlErr uses net.dial
fn (t: Tx) query_one(q: Str, args: List[SqlValue] = []) -> Row ! SqlErr uses net.dial
fn (t: Tx) exec(q: Str, args: List[SqlValue] = []) -> ExecResult ! SqlErr uses net.dial
fn (t: Tx) commit() -> () ! SqlErr uses net.dial
fn (t: Tx) rollback() -> () ! SqlErr uses net.dial
```

A transaction holds one pool permit from `begin` until `commit` or
`rollback`; a driver that is a single writer (the in memory one) also allows
one open transaction at a time, later `begin` calls wait. Commit a second time,
or use a finished `Tx`, and you get `TxDone`. `rollback` on a finished `Tx`
does nothing and succeeds, so the cleanup pattern is:

```
let tx = db.begin()?
defer { tx.rollback().ignore_err("nothing to undo if the commit ran") }
tx.exec(...)?
tx.commit()?
```

`defer` blocks are shielded (core 3.5), so the rollback still runs when the
task is cancelled or the function returns an error. A statement that fails
inside a transaction leaves the transaction usable and its earlier work intact.
A `Tx` is a handle: copies share the transaction.

`isolation` and `read_only` are Go's `sql.TxOptions`. A driver's
connection runs `SET TRANSACTION ISOLATION LEVEL ..., READ ONLY` (the
modes asked for, in that order) right after `begin`, nothing for the
defaults; an error there rolls back and is `begin`'s error. The in memory
driver is serializable whatever the level, and in a read only transaction
refuses every statement but a SELECT with
`Server(err: PgError{code: "25006", msg: "cannot execute INSERT in a read-only transaction"})`,
as Postgres does. `deferrable` (pgx's `TxOptions.DeferrableMode`, decision
0648 item 14) adds `DEFERRABLE` last; Postgres uses it for a serializable
read only transaction, MySQL's server refuses it, the in memory driver
ignores it.

**Savepoints** (decision 0648 item 14, pgx's `Tx.Begin`): `t.begin()` is a
pseudo nested transaction. On a driver's connection it runs `savepoint
sp_N`, N counting the savepoints of the outermost transaction from 1; its
`commit` runs `release savepoint sp_N` and its `rollback` `rollback to
savepoint sp_N`, and the connection stays the outer transaction's. On the
in memory driver it works on a copy of the outer transaction's tables
that its `commit` writes back to the outer one (a later rollback of the
outer one drops them). Once an outer transaction ends, the nested one is
`TxDone` (its `rollback` succeeds and does nothing).

### 10.6 Errors and the in memory driver

```
struct PgError {
  code: Str, msg: Str, detail: Str = "", severity: Str = "", severity_unlocalized: Str = "",
  hint: Str = "", position: Int = 0, internal_position: Int = 0, internal_query: Str = "",
  where: Str = "", schema: Str = "", table: Str = "", column: Str = "",
  data_type: Str = "", constraint: Str = "", system_errno: Int = 0
}
enum SqlErr {
  Syntax(msg: Str), Constraint(msg: Str, code: Str, name: Str), Param(msg: Str), NoTable(name: Str),
  NoRows, NoColumn(name: Str), Mismatch(column: Str, msg: Str),
  Conn(msg: Str), Driver(msg: Str), Server(err: PgError), TxDone, Closed, Canceled
}
```

`PgError` (pgconn's `PgError`) is a server error's fields: `code` the
SQLSTATE, `msg` the message, `detail`, the localized and unlocalized
`severity`, `hint`, the 1-based `position` in the statement and
`internal_position` in `internal_query` (0 when absent), `where` (the
context), and the `schema`, `table`, `column`, `data_type` and
`constraint` names ("" when absent). Postgres fills every field its
ErrorResponse carries; other drivers set `code` and `msg` and the
`detail` or `constraint` when they have one. `system_errno` is SQLite's:
the OS errno SQLite keeps behind an `SQLITE_IOERR` (not
`SQLITE_IOERR_NOMEM`) or `SQLITE_CANTOPEN` (`sqlite3_system_errno`;
go-sqlite3's `Error.SystemErrno`), 0 when not applicable. `Server` is a breaking
change: construct it as `SqlErr.Server(err: PgError{code: ..., msg: ...})`
and match `Server(err)`, reading `err.code`, `err.msg`, `err.detail`, ...

`display` prints plain messages (decision 0358): `syntax error: MSG`, MSG for
`Constraint`, `Param` and `Driver`, `no such table: NAME`, `no rows in result
set`, `no such column: NAME`, `column COL: MSG`, `connection: MSG`, `MSG
(SQLSTATE CODE)` for `Server` (with the detail on a line after MSG when it
has one), `transaction already committed or rolled back`,
`database is closed`, and `canceled`. `Debug` keeps the variant form.

`Conn` is a lost or refused connection, `Driver` any other driver failure
(including an unknown driver name), `Constraint` a key, uniqueness, NOT NULL,
check, or type violation, and `Server` any other error a server reports
with an SQLSTATE code. `Constraint`'s `code` is the SQLSTATE (decision
0278): `23505` unique, `23503` foreign key, `23502` not null, `23514`
check, `42804` a value of another type; `name` is the constraint's name,
`""` when the driver gives none (the in memory driver never does).

The in memory driver (`memory`, `testing.fake_db`) supports: `CREATE TABLE [IF
NOT EXISTS]` (types `INT`/`INTEGER`/`BIGINT`, `TEXT`/`VARCHAR`, `REAL`/`FLOAT`,
`BOOL`, `TIMESTAMP`, `SERIAL`, `BYTEA`/`BLOB` (`Blob` values), `JSON`/`JSONB`
(`JsonText` values), and an array of any of them written `TYPE[]` (`Array`
values whose elements are of TYPE or NULL); `PRIMARY KEY` on a single integer column
auto-assigns keys; `NOT NULL`, `UNIQUE`, `DEFAULT literal`), `DROP TABLE`,
`CREATE INDEX [IF NOT EXISTS] [name] ON table (column)` (one column; unnamed
it is `table_column_idx`; a `WHERE column = value` on an `INT` or `TEXT`
column then looks the rows up instead of scanning, in the scan's order;
`CREATE UNIQUE INDEX` is not supported, declare the column `UNIQUE`),
`DROP INDEX [IF EXISTS] name`,
`INSERT ... VALUES` (several tuples), `SELECT` of `*`, expressions with `AS`,
or aggregates (`COUNT(*)`, and `count`, `sum`, `avg`, `min`, `max` of an
expression, as SQLite's: NULLs skipped, `sum` an `Integer` until a `Real`,
`avg` a `Real`, NULL over no rows but `count`'s 0; not mixed with plain
columns, and `LIMIT`/`OFFSET` apply to the one result row) from one table with `WHERE`, `ORDER BY` (several keys, `ASC`/`DESC`),
`LIMIT`/`OFFSET`, `UPDATE ... SET ... WHERE`, and `DELETE ... WHERE`.
`INSERT`, `UPDATE`, and `DELETE` take `RETURNING` with the items of
`SELECT` (`*`, expressions, `AS`; no aggregates), yielding the inserted
rows, the updated rows with their new values, or the deleted rows, in table
order; generated keys and defaults are filled in.
Expressions: columns, literals, `$n`, `+ - * /`, `= != <> < <= > >=`, `AND`,
`OR`, `NOT`, `IS [NOT] NULL`, `[NOT] IN (...)`, `[NOT] LIKE`. No joins,
grouping, or subqueries. Reads inside a transaction see its own
writes; reads outside see the last commit. A write through `query` that
fails changes nothing, like one through `exec`.
Results of a `Db` are not recorded by record and replay (toolchain 11.3) yet.

### 10.7 Drivers written in Xo

Status: implemented natively and on the Go backend (decision 0278 stage
B, 2026-10-20); the Postgres driver (10.8) uses it.

```
interface Driver[fx: Effects] {
  fn connect(self, net: Net, dsn: Str) -> DriverConn[fx] ! SqlErr uses (net.dial, fx)
}
interface DriverConn[fx: Effects] {
  fn query(self, q: Str, args: List[SqlValue]) -> DriverRows[fx] ! SqlErr uses (net.dial, fx)
  fn exec(self, q: Str, args: List[SqlValue]) -> ExecResult ! SqlErr uses (net.dial, fx)
  fn begin(self) -> () ! SqlErr uses (net.dial, fx)      // also commit, rollback, ping
  fn copy_from(self, table: Str, columns: List[Str], rows: fn() -> List[SqlValue]? ! SqlErr uses sync) -> Int ! SqlErr uses (net.dial, fx)
  fn prepare(self, q: Str) -> DriverStmt[fx]? ! SqlErr uses (net.dial, fx)   // None: no server statements
  fn close(self) uses (net.dial, fx)
  fn is_broken(self) -> Bool uses fx                // dropped from the pool when true (broken or not idle)
  fn wait_notification(self) -> Notification ! SqlErr uses (net.dial, fx)   // 10.12; Driver when none
  fn notices(self) -> List[Notice]                 // 10.12; the notices since the last call
  fn pipeline(self, batches: List[List[BatchQuery]], in_tx: Bool) -> List[Result[List[DriverResult], SqlErr]] ! SqlErr uses (net.dial, fx)   // 10.13; Driver when none
}
interface DriverStmt[fx: Effects] {               // a statement prepared on one connection (decision 0648 item 6)
  fn query(self, args: List[SqlValue]) -> DriverRows[fx] ! SqlErr uses (net.dial, fx)
  fn exec(self, args: List[SqlValue]) -> ExecResult ! SqlErr uses (net.dial, fx)
  fn describe(self) -> StatementDescription      // result columns and parameter types from the server's Describe
  fn close(self) uses (net.dial, fx)             // frees it on the server; the connection stays usable
}
struct DriverRows[fx: Effects] {
  columns: List[Str], rows: List[List[SqlValue]], cursor: DriverCursor[fx]? = None, column_types: List[ColumnType] = [],
  more: List[DriverResult] = [],                 // a script's later result sets, read whole (decision 0648 item 7)
}
struct DriverResult { columns: List[Str], rows: List[List[SqlValue]], column_types: List[ColumnType] = [] }
struct ColumnType {                              // Go's sql.ColumnType (decision 0609)
  name: Str
  database_type: Str = ""                        // DatabaseTypeName, upper case; "" when unknown
  length: Int? = None                            // Length
  precision: Int? = None                         // DecimalSize
  scale: Int? = None
  nullable: Bool? = None                         // None when the driver cannot tell
  kind: Str = ""                                 // the SqlValue variant the column decodes to; "" when unknown
}
interface DriverCursor[fx: Effects] {            // the rest of a result on the connection (decision 0479)
  fn next(self) -> List[SqlValue]? ! SqlErr uses (net.dial, fx)   // None after the last row
  fn rest(self) -> List[List[SqlValue]] ! SqlErr uses (net.dial, fx)
  fn close(self) uses (net.dial, fx)             // reads and discards the remaining rows
}

pub fn open_driver[fx: Effects](net: Net, d: Driver[fx], dsn: Str, max_open: Int = 10, max_idle: Int = 2,
                   max_lifetime: Duration = 30m, max_idle_time: Duration = 0s,
                   on_notice: (fn(Notice) uses sync)? = None) -> Db[fx] ! SqlErr uses (net.dial, fx)
```

**Column types** (decision 0609, Go's `Rows.ColumnTypes`):
`column_types()` gives each column's `ColumnType` as the driver reports
it in `DriverRows.column_types`; a driver that leaves it empty gives
`ColumnType{name}` per column. Postgres reports pgx's stdlib values: the
type map's name upper case (else the OID in decimal), length for text
and bytea (`Int.max`), varchar and bpchar (the modifier less 4, `-5`
for an unbounded varchar as pgx gives it) and varbit, precision and
scale for numeric, nullable None. sqlite reports the declared type upper
cased (mattn's `ColumnTypeDatabaseTypeName`, `""` for an expression) and
nothing else, since a column's values may be of any storage class. The
in memory database reports a table column's declared type, its `NOT
NULL` as nullable and its kind; `COUNT(*)` and `count` an `Integer`
never null, `avg` a nullable `Real`, and `sum`, `min` and `max` of a
column its kind, nullable. On
the Go backend a driver bound with `use go` reports none.

- The effect parameter (decision 0534): a driver's operations may perform
  effects beyond `net.dial`, named by its `fx`, and `Db`, `Tx` and `Rows`
  carry them: std/sqlite's driver is a `Driver[fs]`, so its Db's
  operations perform fs. The Postgres driver and the in memory one add
  none (`Db[()]`). A `sql.Db` written without the argument is an implicit
  effect variable (core 6.2), so most code is unchanged; a function that
  captures a Db in a closure whose type fixes its effects (a handler or
  middleware returned as `fn(...) uses net.dial`) names the argument,
  `sql.Db[()]` for Postgres or `memory`, and so do the functions that
  pass that Db along (stability/notes). An interface's effect argument is
  not inferred from the struct that implements it, so a driver's
  constructor returns `sql.Driver[fx]` with its effects written.

- A driver is a value passed to `open_driver`; there is no registry of
  names (a package global). std/sql gives it the pool: `max_open`
  permits (each operation and open transaction holds one; waiting is a
  cancellation point), at most `max_idle` idle connections, each closed
  once older than `max_lifetime` or idle longer than `max_idle_time` (on
  the monotonic clock). An operation
  takes an idle connection or connects, runs, and gives it back; a
  connection whose `is_broken` is true is closed instead, and an idle
  one is asked again before it is reused (the MySQL driver then checks
  that nothing, not even the end of the stream, waits on its socket, as
  go-sql-driver's connCheck, so a connection the server closed after
  `wait_timeout` is dropped and another taken). A transaction
  holds one connection from `begin` to `commit` or `rollback`. Closing a
  `Conn` with a cursor's rows unread or a transaction still open destroys
  its connection rather than returning it idle, as pgxpool's
  `Conn.Release`: the next acquire connects anew.
- `open_driver` connects once (a `ping`) before it returns, so a wrong
  password or host fails there. `close` closes the idle connections;
  later operations are `Closed`.
- A `DriverConn` is used by one task at a time; the driver's waits are
  cancellation points that return `Canceled`.
- **Statements** (decision 0648 item 6). std/sql keeps each pool
  connection's prepared statements: a `Stmt` calls `DriverConn.prepare`
  the first time it runs on a connection, then the `DriverStmt`'s
  `query` and `exec` there. A driver whose `prepare` returns `None` (no
  server statements, std/sqlite's) has the text run with
  `DriverConn.query` and `exec` each time. A closed `Stmt`'s
  `DriverStmt` is closed on an idle connection at once, and on one in
  use when it is given back; a connection closed for any reason takes
  its statements with it. `prepare` is required since decision 0648
  stage D: a driver adds `fn prepare(self, q: Str) -> sql.DriverStmt? !
  sql.SqlErr { None }` (and renames a method of its own of that name).
- **Result sets** (decision 0648 item 7): a driver puts the first result
  set that has columns in `DriverRows` and the later ones in `more`;
  `query`, `rows` and `query_one` use the first, `query_all` all of
  them. A cursor and `more` are not used together.
- **Notifications and notices** (decision 0648 item 14): `wait_notification`
  and `notices` are required since then. A driver without them adds `fn
  wait_notification(self) -> sql.Notification ! sql.SqlErr {
  Err(sql.SqlErr.Driver(msg: "LISTEN/NOTIFY is Postgres only")) }` and `fn
  notices(self) -> List[sql.Notice] { [] }` (mysql and sqlite do).
- **Batches** (decision 0648 item 15): `pipeline` is required since
  then, and `DriverResult` has `rows_affected: Int = 0`. A driver without
  batches adds `fn pipeline(self, batches: List[List[sql.BatchQuery]],
  in_tx: Bool) -> List[Result[List[sql.DriverResult], sql.SqlErr]] !
  sql.SqlErr { Err(sql.SqlErr.Driver(msg: "no batches")) }`; one that
  runs the queries one by one wraps each batch in `begin` and `commit`
  when `in_tx` is false and rolls back at its first error, as mysql and
  sqlite do.

### 10.8 Postgres

Status: implemented natively (decision 0278 stage C, 2026-10-20), TLS
through std/tls's `tls.client` (decision 0281); checked against pgx on
PostgreSQL 17 and 14, and 17 with TLS (scripts/pg-diff.sh). The Go
backend reports an unknown driver.

```
let db = sql.open(os.net, "postgres", "postgres://app:${pw}@db.internal:5432/app?sslmode=verify-full")?
```

`sql.open(net, "postgres", dsn, ...)` opens a PostgreSQL database
(version 13 or later) through `net`; the driver is written in Xo and
works on every native target. It dials through `net`, so an attenuated
`Net` (3.2) limits which database hosts it can reach (an address
outside the lists fails with `Conn("dial ...: denied by Net.only")`).

`open` takes one more argument for this driver:

```
pub fn open(net: Net, driver: Str, dsn: Str, max_open: Int = 10, max_idle: Int = 2,
            max_lifetime: Duration = 30m, max_idle_time: Duration = 0s,
            roots: Bytes = b"", on_notice: ..., on_trace: ...,
            allowed_keys: List[Str]? = None, max_lifetime_jitter: Duration = 0s,
            min_conns: Int = 0, min_idle_conns: Int = 0,
            oauth_token: (fn() -> Str ! Str uses sync)? = None) -> Db ! SqlErr uses net.dial
```

`roots` is PEM: the certificates trusted instead of the system's for
`verify-ca` and `verify-full` (a managed database's CA bundle, read by
the caller with `Fs`). `allowed_keys` (10.1) and the pool arguments apply to
this driver. `oauth_token` (Postgres only) is a token provider: when the
server offers `OAUTHBEARER` and it is given, the driver sends RFC 7628's
initial response (`n,,`, then `auth=Bearer TOKEN` with `\x01`
separators) and expects `AuthenticationOk`; an `Err` from the provider is
`Conn("failed SASL auth: failed to obtain OAuth token: ...")`, and a SASL
continue JSON error's `status` is in the `Conn` message. Without a
provider the driver uses SCRAM-SHA-256(-PLUS) when offered. `open` connects once and checks the server
(`ping`) before it returns, so a wrong password or host fails at `open`.

**Connection strings** (pgx's `ParseConfig`): a URL
`postgres://user:password@host:port/database?key=value&...` (also
`postgresql://`; percent escapes decoded; several `host:port` pairs
separated by `,` are tried in order) or keyword form `host=db
port=5432 user=app password='x y' dbname=app sslmode=require`. Keys:
`host` (a name, an IP, or an absolute directory for a Unix socket:
`/var/run/postgresql` dials `unix:/var/run/postgresql/.s.PGSQL.5432`),
`port` (5432), `user` (required: no environment is read), `password`,
`dbname` (the user name), `sslmode`, `connect_timeout` (seconds, 0 for
none), `sslnegotiation`, `channel_binding`, `require_auth`, `min_protocol_version`, `max_protocol_version`, `application_name`, `search_path`, `timezone`, and
`options`, and any other key are sent as startup parameters (run time
settings, as pgx does: `statement_timeout=5s`). `sslrootcert`, `sslcert`,
`sslkey`, `sslpassword`, `sslcrl`, `passfile`, `service`, and
`servicefile` name files or secrets kept elsewhere and are `Param`. The
driver also sends `client_encoding=UTF8`, `TimeZone=UTC`, and
`DateStyle=ISO`. `channel_binding` is `disable`, `prefer` (default) or
`require`; `require_auth` is libpq's list of accepted authentication
methods (`password`, `md5`, `gss`, `sspi`, `scram-sha-256`, `oauth`,
`none`, comma separated, or negated with `!`); `sslnegotiation=direct`
starts TLS at once with no SSLRequest (PostgreSQL 17), offering ALPN
`postgresql`. `min_protocol_version` and `max_protocol_version` accept
`3.0`, `3.2` or `latest` (3.2); `min_protocol_version` defaults to 3.0
and `max_protocol_version` to 3.0, raised to latest when the minimum is
above 3.0, and a maximum explicitly below the minimum is `Param`. The
startup packet asks for the maximum; a server's
`NegotiateProtocolVersion` whose newest minor version is below the
minimum fails with `Conn("server protocol version too low")`. Postgres
18 speaks 3.2, whose cancellation key is 32 bytes (both lengths are
kept).
Nothing comes from `PG*` variables or `~/.pgpass`: configuration is the
string and the arguments (read variables with `Env` and build the
string). The password never appears in errors, logs, or `Debug` of a
`Db`.

**TLS** (std/tls's `tls.client`, 27: SSLRequest in plain text, then the
handshake on the same connection), by `sslmode`:

| sslmode | TLS | Verification |
|---|---|---|
| `disable` | never | none |
| `allow` | only when a plain connection is refused | none |
| `prefer` | when the server accepts SSLRequest | none |
| `require` | always (else `Conn("server refused TLS connection")`) | none: encrypted, server not authenticated; the chain when `roots` is given (libpq's rule, as pgx) |
| `verify-ca` | always | the chain, against `roots` or the system roots |
| `verify-full` (default) | always | the chain and the host name |

A Unix socket never uses TLS, whatever `sslmode` says (pgx). Authentication: trust, cleartext password, MD5, OAUTHBEARER (with `oauth_token`, PostgreSQL 18), and
SCRAM-SHA-256, and over TLS SCRAM-SHA-256-PLUS with the
`tls-server-end-point` channel binding (RFC 5929: the hash of the
server's leaf certificate under its signature algorithm, SHA-256 for
MD5 or SHA-1 signatures): `channel_binding=require` refuses plaintext,
a method other than SCRAM-PLUS, or a certificate whose signature
algorithm has no hash, and `prefer` upgrades to SCRAM-PLUS when the
server offers it; `disable` sends ordinary SCRAM-SHA-256. `require_auth`
refuses any method not on its list before credentials are sent and
requires an authentication exchange unless `none` is allowed, and
`oauth` is the method OAUTHBEARER checks; a server that asks for another
method (GSSAPI, SSPI) is `Conn("unsupported authentication method ...")`.

**Statements.** `$1`, `$2`, ... are Postgres's own placeholders. A
statement without arguments runs with the simple query protocol, so
`exec` takes a `;` separated script (a schema); with arguments it is
one statement on the extended protocol (Parse, Bind, Execute, Sync, an
unnamed statement each time; `prepare` makes a named one, 10.3). The
Bind message's parameter count is 16 bits, so a call with more than
65535 arguments fails with `Driver("extended protocol limited to 65535
parameters")` before anything is sent, as pgconn's, and the connection
stays usable.
Results are read whole into `List[Row]`. `query` of a script gives its
first result set and `query_all` every one (before decision 0648 stage
D, `query` gave the last).
`exec`'s `rows_affected` is the count of the command tag (`INSERT 0
3` is 3); `last_insert_id` is 0: use `RETURNING id` with `query_one`.
Transactions run `BEGIN`, `COMMIT`, and `ROLLBACK` on one connection
held from `begin` to its end; a statement that fails inside a
Postgres transaction aborts it (later statements are
`Server(err: PgError{code: "25P02", ...})` until `rollback`), unlike the in memory driver.

**Pool.** `max_open` operations in flight at most, `max_idle` kept open when
unused, each closed after `max_lifetime` plus a random `max_lifetime_jitter`,
with at least `min_conns` open and `min_idle_conns` idle opened at start and
after closures (pgxpool's `MinConns`, `MinIdleConns`, `MaxConnLifetimeJitter`).
A connection that fails at
the socket or protocol level is dropped, and the operation fails with
`Conn`; operations are not retried (a write may have run).

**Cancellation.** When the task waiting on a statement is cancelled, the
statement returns `Canceled` and the connection is dropped, after a
CancelRequest with the connection's BackendKeyData on a second
connection to the same address, as pgx's CancelRequest (in plain text,
as pgx and libpq before 17), so the server stops the statement: shielded
from the cancellation, its dial limited to 1 s and the exchange to 2 s
after it, its failure ignored. Deadlines are `task.with_timeout`.
A COMMIT of a transaction that had failed is
`Server(err: PgError{code: "25P02", msg: "commit unexpectedly resulted in rollback"})` (pgx's
ErrTxCommitRollback).

### 10.9 Values by Postgres type

Results are read in text format and decoded by the column's type:

| Postgres type | SqlValue | Read with |
|---|---|---|
| `int2`, `int4`, `int8`, `oid`, `xid`, `cid`, `xid8` | `Integer` (an `xid8` past Int's range: `Text`) | `int` |
| `float4`, `float8` | `Real` | `float` |
| `bool` | `Flag` | `bool` |
| `text`, `varchar`, `bpchar`, `name`, `citext` | `Text` | `str` |
| `timestamptz` | `At` (outside a `Time`, about 1677-09-21 to 2262-04-11: `Text`) | `time` |
| `timestamp` | `At`, the wall clock read as UTC (outside a `Time`: `Text`) | `time` |
| `bytea` | `Blob` | `bytes` |
| `json`, `jsonb` | `JsonText` | `json[T]`, `str` |
| arrays of the types above (one dimension) | `Array` | `ints`, `strs`, `items` |
| `uuid` | `Text` | `uuid` (a `uuid.Uuid`), `str` |
| `date` | `Text` | `date` (a `time.Date`), `time` (its midnight in UTC), `str` |
| `time` | `Text` | `time_of_day` (a `time.ClockTime`), `str` |
| `interval` | `Text` | `interval` (an `sql.Interval`), `str` |
| `inet`, `cidr` | `Text` | `prefix` (a `netip.Prefix`), `str` |
| `macaddr`, `macaddr8` | `Text` | `mac` (6 or 8 bytes), `str` |
| `hstore` | `Text` | `hstore` (a `Map[Str, Str?]`), `str` |
| `int4range`, `int8range`, `daterange`, `tsrange`, `tstzrange` | `Text` | `range_int`, `range_date`, `range_time` (a `Range[T]`), `str` |
| a composite type, a table's row type, `record` | `Text` | `fields` (each field's text, `None` for NULL), `str` |
| the matching multiranges (Postgres 14 and later) | `Text` | `multirange_int`, `multirange_date`, `multirange_time` (a `List[Range[T]]`), `str` |
| `numeric` | `Text` | `numeric` (a `Numeric`, decision 0681), `float`, `str` |
| `numrange`, `nummultirange` | `Text` | `range_num`, `multirange_num`, `str` |
| every other type (`timetz`, enums, ...) | `Text`, the server's text | `str` |

NULL is `Null` everywhere. Accessors convert where no information is
lost: `float` reads `Integer` and a `numeric` Text that parses as a
Float; `time` reads a `date` Text as its midnight in UTC; `str` reads
`JsonText`. Anything else is `Mismatch` as before.

Parameters are sent in text format with the type left to the server
(OID 0), except `Blob`, which is sent as binary `bytea`: `Integer` and
`Real` as their decimal text (`NaN`, `Infinity`), `Flag` as `true` or
`false`, `At` as RFC 3339 with nanoseconds, `JsonText` as is, `Array`
as an array literal (`{1,2,NULL}`, elements quoted as Postgres
requires; its `dims` nest the braces and write an explicit bounds
prefix when a lower bound is not 1, `{{1,2},{3,4}}`, `[0:1]={1,2}`). A
multi-dimensional array column or one with explicit bounds reads as one
`Array` whose `items` are flat row-major and whose `dims` hold each
dimension's length and lower bound (decision 0831, pgx's `Array.Elements`
and `Array.Dims`); a malformed or ragged literal stays Text. By design,
arrays use the comma: the
custom element delimiter pgx supports is only Postgres's `box` type's,
which std/sql has no type for. A UUID parameter is `sql.str(id)` or `sql.uuid(u)`: the server converts it.

The typed readers (decision 0679) parse the server's text as pgx's
pgtype does, each with an `_opt` form for NULL, and their parameters
write the Postgres text:

```
fn (r: Row) uuid(name: Str) -> uuid.Uuid ! SqlErr               // also uuid_opt
fn (r: Row) date(name: Str) -> time.Date ! SqlErr               // also date_opt; BC years as 1 - n (1 BC is year 0)
fn (r: Row) time_of_day(name: Str) -> time.ClockTime ! SqlErr   // also _opt; 24:00:00 is hour 24
fn (r: Row) interval(name: Str) -> Interval ! SqlErr            // also interval_opt
fn (r: Row) prefix(name: Str) -> netip.Prefix ! SqlErr          // also prefix_opt; an inet with no mask is a full length prefix
struct Interval { months: Int, days: Int, micros: Int }         // pgx's Interval: kept apart, as Postgres keeps them
fn (i: Interval) duration() -> Duration?                        // when it has no months and no days
pub fn uuid(u: uuid.Uuid) -> SqlValue                           // also date, time_of_day, interval, prefix, mac, hstore
fn (r: Row) date_bound(name: Str) -> Bound[time.Date] ! SqlErr  // also _opt; infinity and -infinity
fn (r: Row) time_bound(name: Str) -> Bound[Time] ! SqlErr       // also _opt; a timestamp or timestamptz
fn (r: Row) civil(name: Str) -> time.Civil ! SqlErr             // also _opt, civil_bound(_opt); any year, in UTC (0614)
enum Bound[T] { Finite(v: T), Infinity, NegInfinity }          // pgx's InfinityModifier
pub fn date_bound(b: Bound[time.Date]) -> SqlValue              // also time_bound
fn (r: Row) mac(name: Str) -> Bytes ! SqlErr                    // also mac_opt: macaddr (6 bytes), macaddr8 (8)
fn (r: Row) hstore(name: Str) -> Map[Str, Str?] ! SqlErr        // also hstore_opt; None for a NULL value
enum Edge[T] { Inclusive(v: T), Exclusive(v: T), Unbounded }   // pgx's BoundType
enum Range[T] { Empty, Span(lower: Edge[T], upper: Edge[T]) }  // pgx's Range[T]
fn (r: Row) range_int(name: Str) -> Range[Int] ! SqlErr         // also _opt, range_date, range_time
fn (r: Row) multirange_int(name: Str) -> List[Range[Int]] ! SqlErr // also _opt, multirange_date, multirange_time
pub fn range_int(r: Range[Int]) -> SqlValue                     // also range_date, range_time, multirange_int, ...
fn (r: Row) fields(name: Str) -> List[Str?] ! SqlErr            // also fields_opt: a composite's fields' texts
fn (r: Row) elements(name: Str) -> List[Row] ! SqlErr           // also elements_opt: flat elements, each a one column Row
fn (r: Row) items(name: Str) -> List[SqlValue] ! SqlErr        // flat row-major elements (pgx's Elements)
fn (r: Row) dims(name: Str) -> List[ArrayDimension] ! SqlErr    // also dims_opt: each dimension's length and lower bound
enum Numeric { Finite(coef: big.BigInt, exp: Int), NaN, Infinity, NegInfinity }  // pgx's Numeric; JSON: a bare number, NaN and infinities null
fn (r: Row) numeric(name: Str) -> Numeric ! SqlErr              // also numeric_opt, range_num, multirange_num
pub fn parse_numeric(s: Str) -> Numeric ! SqlErr                // 1.50, 1e-3, NaN, Infinity; Syntax error otherwise
pub fn numeric(n: Numeric) -> SqlValue                          // also range_num, multirange_num
fn (n: Numeric) display() -> Str                                // also to_rat, to_float, to_int
pub fn parse_composite(s: Str) -> List[Str?] ! SqlErr           // a nested composite field's text; Syntax error otherwise
pub fn composite(fields: List[Str?]) -> SqlValue                // `(1,"a b",)`, quoting as Postgres reads it
```

`date` reads `infinity` and `-infinity` as Mismatch; `date_bound` and
`time_bound` read them. A timestamp past Time's range (1677-09-21 to
2262-04-11) comes back as the server's text; `civil` reads it, and any
other timestamp, as a UTC `time.Civil` (moved by the text's offset; no
offset is UTC), and `civil_bound` reads infinity too (decision 0614). A range keeps the edges the server sent (an
int4range or daterange comes back as `[a,b)`); a range bound that is
`infinity` is a Mismatch (read the column with `str`), and a `tsrange`
reads as UTC, as a `timestamp` column does. A `Numeric` keeps the
scale the server sent (`1.50` is 150 and -2, an integer's trailing zeros
go into the exponent as pgx does), so equality is structural and
`to_rat` compares values; an integer column reads as `Finite(n, 0)`.

Arrays of these types (uuid[], numeric[], date[], inet[], int4range[],
a composite's array, ...) read through `Row.elements`: each element is
a Row of one column with the array's column name, so the element's
reader applies (`for e in row.elements("ids")? { ids.push(e.uuid("ids")?) }`;
`_opt` readers for NULL elements). An array the driver sent as text is
split as Postgres writes it (quotes, backslash escapes, `NULL` against
`"NULL"`); several dimensions and explicit bounds flatten in row-major
order, as pgx's `FlatArray` scans them, and `Row.dims` gives the
dimensions (decision 0831). A `timetz`'s offset is read with `str`.

The values and accessors are 10.2 and 10.4's.

`derive SqlRow` accepts `Bytes`, `List[Int]`, and `List[Str]` fields
too. Column names that are not field names use the field's wire name
(decision 0277, planned): `kind as "type": Str`.

### 10.10 MySQL

Status: stage A implemented natively (decision 0648, 2026-11-15): the
wire protocol, authentication, go-sql-driver's DSN and the text
protocol, TLS through std/tls's `tls.client`; checked against
go-sql-driver v1.10.1 on MySQL 8.4 and 8.0 (scripts/mysql-diff.sh).
Arguments are prepared on the server over the binary protocol, `loc` is
a zone, and full authentication over plain TCP uses RSA (stage B,
2026-11-15). The Go backend reports an
unknown driver.

```
let db = sql.open(os.net, "mysql", "app:${pw}@tcp(db.internal:3306)/shop?parseTime=true", roots: ca)?
let ny = sql.open(os.net, "mysql", "app:${pw}@tcp(db.internal:3306)/shop?parseTime=true&loc=America%2FNew_York",
                  roots: ca, loc: time.zone("America/New_York")?)?
```

`sql.open(net, "mysql", dsn, ...)` opens a MySQL database (5.7, 8.0 or
later; MariaDB speaks the same protocol) through `net`, with 10.8's
`roots` argument: PEM certificates trusted instead of the system's, and
`loc`, the zone DATE, DATETIME and TIMESTAMP are wall times in
(go-sql-driver's `Loc`, UTC by default). The zone is a value, not looked
up from the DSN: a name known only at run time would embed the whole
zone database (about 400 KB, 13.1) in every std/sql program, and a
constant name embeds one zone (a program opening MySQL measured 5,666,225
bytes with no zone, 5,715,409 with `time.zone("Europe/Berlin")`, and
6,112,129 with one run time `time.zone(name)`; darwin/arm64, 2026-11-15).
The DSN's `loc`, when present, must name `loc`'s zone (`Param` error
otherwise, never a silent pick). Any other driver refuses a `loc` other
than UTC (`Param`): Postgres's `timestamptz` is an instant and its
`timestamp` reads as UTC, as pgx, which has no zone setting.
`open` connects and pings once before it returns.

**Connection strings** are go-sql-driver's:
`[user[:password]@][net[(addr)]]/dbname[?param=value&...]`, `net` `tcp`
(`host:port`, port 3306; `[::1]:3306` for IPv6; 127.0.0.1:3306 when
empty) or `unix` (a socket path, /tmp/mysql.sock when empty). The
password runs to the last `@`, so it may hold `@` and `:`. Parameters:

- `tls`: `true` (the default: the chain and host name verified against
  `roots`, else the system's), `custom` (the same, `roots` required),
  `skip-verify` (TLS, nothing verified), `preferred` (TLS when the
  server offers it, unverified) or `false`. go-sql-driver's default is
  `false`; Xo's is verified TLS, as 10.8 chose `verify-full`. A Unix
  socket never uses TLS. MySQL's auto generated certificate is self
  signed, so `tls=true` fails against a default install with a `Conn`
  error that names `tls=custom` (with `roots:`) and `tls=skip-verify`.
- `parseTime` (`false`): DATE, DATETIME and TIMESTAMP as `At`, else
  `Text`. `loc` (`UTC`): the name of `open`'s `loc` zone (`Local` is
  refused: there is no process time zone without `env`; pass
  `time.local(os.env)`'s zone and its name). A wall time is read by Go's
  `time.Date` rule: in a daylight saving gap it moves by the gap, in an
  overlap it takes the first offset Go meets. An `At` argument is written
  as its wall clock in the zone, its fraction to microseconds with
  trailing zeros dropped, as go-sql-driver.
- `charset`, `collation` (`utf8mb4_general_ci`), `allowNativePasswords`
  (`true`), `allowCleartextPasswords`, `allowPublicKeyRetrieval`,
  `multiStatements`, `interpolateParams`, `clientFoundRows`,
  `columnsWithAlias`, `rejectReadOnly`, `maxAllowedPacket` (64 MiB),
  `connectionAttributes`. `compress=true` speaks the compressed protocol after authentication when the server
  offers it (CLIENT_COMPRESS: 7 byte compressed packet headers, a payload of 150 bytes or more zlib compressed when
  that makes it smaller, as go-sql-driver). `timeTruncate` (Go's duration syntax) truncates every `At` argument to a multiple of it
  before it is sent, as Go's `Time.Truncate` (counted from January 1 of year 1). `timeout` (Go's duration syntax, `30s`) limits
  the dial, and `readTimeout` and `writeTimeout` each packet's read and
  write, as go-sql-driver's I/O deadlines: one that passes is a `Conn`
  error `i/o timeout` and the connection is dropped. A call's own limit
  is a `task.with_timeout` around it. `allowOldPasswords` is
  refused (the pre 4.1 hash is broken). `serverPubKey` names `open`'s
  `server_pub_key` (go-sql-driver's RegisterServerPubKey name), which it
  requires.
- Any other name is a system variable, set with `SET name=value` after
  connecting, as go-sql-driver does.

No file or environment variable is read (no `~/.my.cnf`, no
`MYSQL_PWD`).

**Authentication** follows the server's plugin and its switch requests:
`caching_sha2_password` (MySQL 8's default: the SHA-256 scramble, and on
the server's request for full authentication the password in clear over
TLS or a Unix socket, and over plain TCP under RSA-OAEP with SHA-1, as
MySQL decrypts it), `mysql_native_password` (refused with
`allowNativePasswords=false`), `sha256_password` (the same rules) and
`mysql_clear_password` (only with `allowCleartextPasswords=true`). The
RSA key is `open`'s `server_pub_key` (PEM, `PUBLIC KEY` or `RSA PUBLIC
KEY`: the server's public_key.pem), else the server's own, fetched only
with `allowPublicKeyRetrieval=true`, as MySQL's own clients: a key
fetched over plain TCP can be a man in the middle's, who then reads the
password. Without either the connection fails with a `Conn` error
naming both. go-sql-driver has no such setting and always fetches the
key (and would send `allowPublicKeyRetrieval` to the server as a system
variable).

**Statements.** A statement without arguments runs as text
(COM_QUERY). With arguments it is prepared on the server, run once and
closed (COM_STMT_PREPARE, COM_STMT_EXECUTE, COM_STMT_CLOSE), its rows in
the binary protocol and decoded to the same values as text rows. A
text row's value converts as go-sql-driver's readRow: integers by
ParseInt (BIGINT UNSIGNED by ParseUint, `Text` of its digits above
`Int.max`), FLOAT as a float32, DOUBLE as a double, and with
`parseTime` dates by parseDateTime; a value that does not convert is
the statement's `Driver` error (strconv's text), read after the rest of
its rows; bytes after a row's last value are a malformed packet
(go-sql-driver master since 96884ae; v1.10.1 ignored them). Arguments take
go-sql-driver's types (`Integer` a BIGINT, `Real` a
DOUBLE, `Flag` a TINYINT, `Text`, `JsonText`, `Blob` and `At` strings);
a count of arguments that is not the statement's placeholders is
`Param`. With `interpolateParams=true` the arguments are escaped into
the text instead: `?` outside quotes and comments is the next argument, `Flag` as 1 or 0, `At` as a quoted DATETIME in UTC
(microseconds when it has them), `Blob` as a `_binary'...'` literal,
`Real` NaN and infinities and `Array` refused (`Param`), the server's
NO_BACKSLASH_ESCAPES mode honoured. With
`multiStatements=true` a statement may hold several; `query` and `rows`
return the first result set and read the rest, an error in any of them
being the call's error (go-sql-driver drops it), `query_all` returns each
set with columns (go-sql-driver's NextResultSet skips the others), and
`exec` counts the last. `prepare` is a server statement (10.3).
**Cancellation** while waiting for the server drops the connection (it
is out of step) and returns `Canceled`, as go-sql-driver, and first runs
`KILL QUERY` with the connection's id on a second connection, so the
server stops the statement too: shielded from the cancellation, its dial
limited to 1 s (or `timeout`, if shorter) and the exchange to 2 s after
it, its failure ignored. go-sql-driver only closes the connection, and
the server runs the statement on until it next writes to it. `LOAD DATA LOCAL INFILE` is refused. `begin` is `START
TRANSACTION`. `copy_from` sends batched multi row INSERTs, each under
`maxAllowedPacket`. `ExecResult.last_insert_id` is the AUTO_INCREMENT
value.

**Errors** carry MySQL's number in the message, go-sql-driver's text
`Error 1062 (23000): Duplicate entry 'a' for key 't.name'`:
`Constraint(msg, code, name)` (code the SQLSTATE) for 1062 and 1586
(name the key), 1451, 1452, 1216 and 1217 (the foreign key), 1048 and
1364 (not null) and 3819 (the check); `Syntax` for 1064 and 1149;
`NoTable(name)` for 1146 (`schema.table`); `Canceled` for 1317 and 3024;
`Server(err: PgError{code: ..., msg: ...})` for the rest.

### 10.11 Values by MySQL type

| MySQL type | SqlValue | Read with |
|---|---|---|
| TINYINT to BIGINT, YEAR | `Integer` | `int` |
| BIGINT UNSIGNED above Int.max | `Text`, its digits | `str` |
| FLOAT, DOUBLE | `Real` | `float` |
| DECIMAL | `Text`, the server's digits | `str` |
| CHAR, VARCHAR, TEXT, ENUM, SET | `Text` | `str` |
| BINARY, VARBINARY, BLOB, BIT, GEOMETRY | `Blob` | `bytes` |
| JSON | `JsonText` | `json[T]`, `str` |
| DATE, DATETIME, TIMESTAMP | `At` (a wall time in `loc`) with `parseTime=true`, else `Text` | `time`, `str` |
| TIME | `Text` (a duration up to 838 hours) | `str` |

NULL is `Null`. A zero date (`0000-00-00 00:00:00`) and a year outside
`Time`'s range (MySQL allows 1000 to 9999) stay the server's `Text`
with `parseTime=true` too: go-sql-driver's Go zero time is not a `Time`.
`column_types` (decision 0609) gives go-sql-driver's
`DatabaseTypeName` (`UNSIGNED INT`, `VARBINARY`, `TEXT`, `ENUM`, ...),
a DECIMAL's precision and scale, and nullability from the NOT NULL flag.

### 10.12 Connections, LISTEN/NOTIFY and notices

Status: implemented natively and on the Go backend (decision 0648 item
14, 2026-11-15).

```
struct Conn {}                                   // handle: copies share the connection
struct Notification { pid: Int, channel: Str, payload: Str }
struct Notice { severity: Str, code: Str, message: Str, detail: Str = "", hint: Str = "" }

fn (d: Db) conn() -> Conn ! SqlErr uses net.dial
// query, rows, each, copy_from, query_one, exec, query_as, query_one_as,
// prepare, query_all and ping as on Db (10.3), and:
fn (c: Conn) begin(isolation: Isolation = Isolation.Default, read_only: Bool = false, deferrable: Bool = false) -> Tx ! SqlErr uses net.dial
fn (c: Conn) listen(channel: Str) -> () ! SqlErr uses net.dial
fn (c: Conn) unlisten(channel: Str) -> () ! SqlErr uses net.dial
fn (c: Conn) wait_notification() -> Notification ! SqlErr uses net.dial
fn (c: Conn) close() uses net.dial
```

`conn` takes one pool connection and a `max_open` permit (waiting is a
cancellation point) and holds them until `close` (Go's `DB.Conn`, pgxpool's
`Acquire` and `Release`): every call runs on that connection, so session
state (`SET`, temporary tables, `LISTEN`) stays from one call to the next.
A transaction begun on it keeps the connection when it ends; a statement
prepared on it is closed with it. `close` gives the connection back: one
still in a transaction begun on the Conn, or with a cursor's rows unread,
is destroyed rather than pooled, as pgxpool's `Release` destroys it, and
its `Release` trace record carries the statement that left it (`query`)
and the error `not idle` (decision xw #815 C), and
an idle one runs `UNLISTEN *` first when the Conn listened; a second `close` does nothing, and any other
call after it is `Closed` (Go's `ErrConnDone`; as a closed `Stmt`'s, not
a new variant that would break an exhaustive match). On the in memory driver a `Conn` runs on the
`Db`. A `Conn` is used by one task at a time, as pgx's.
A raw `BEGIN` through `Db.exec` does not hold a transaction: the
connection is closed at release and the server rolls the transaction back,
so the next statement runs in autocommit; use `Db.begin` or a `Conn`.

`listen` and `unlisten` run `LISTEN` and `UNLISTEN` with the channel quoted
(`quote_ident`). `wait_notification` (pgx's `Conn.WaitForNotification`)
returns the oldest notification the connection received during an earlier
call (Postgres sends them at any time, inside a result or after it), else
waits for the server. The wait is a cancellation point that leaves the
connection usable (no CancelRequest: nothing is in flight); a timeout is
the caller's (`task.with_timeout`). A driver without LISTEN/NOTIFY (mysql,
sqlite) and the in memory driver return `Driver`.

`on_notice` (`open`, `open_driver`; pgconn's `OnNotice`) is called with
each notice the server sends (NoticeResponse: `RAISE NOTICE`, a WARNING),
in order, after the driver call that received it. `severity` is the
unlocalized one (`V`, else `S`), `code` the SQLSTATE. A handler is a pure
function: it keeps notices through a `Mutex` or a `Chan` it captured.

### 10.13 Batches and pipelines

Status: implemented natively and on the Go backend (decision 0648 item
15, 2026-11-15).

```
struct BatchQuery { query: Str, args: List[SqlValue] = [] }

fn (d: Db) batch(queries: List[BatchQuery]) -> List[ResultSet] ! SqlErr uses net.dial
fn (d: Db) pipeline(batches: List[List[BatchQuery]]) -> List[Result[List[ResultSet], SqlErr]] ! SqlErr uses net.dial
fn (c: Conn) batch(queries: List[BatchQuery]) -> List[ResultSet] ! SqlErr uses net.dial
fn (c: Conn) pipeline(batches: List[List[BatchQuery]]) -> List[Result[List[ResultSet], SqlErr]] ! SqlErr uses net.dial
fn (t: Tx) batch(queries: List[BatchQuery]) -> List[ResultSet] ! SqlErr uses net.dial
```

`batch` (pgx's `SendBatch`) sends its queries at once on one connection
and reads their results in order: one `ResultSet` per query, with its
rows (none for a statement without) and `rows_affected` (the rows
written, or read by a SELECT; pgconn's `CommandTag.RowsAffected`). Each
query is one statement. Outside a transaction a batch is atomic: Postgres
runs it as the implicit transaction of one Sync, MySQL and SQLite in
`START TRANSACTION` (or `BEGIN`) and `COMMIT`, the in memory database on
a copy of its tables; an error rolls back the queries before it and is
the call's. MySQL commits implicitly at DDL (its rule), so a batch with
DDL is not atomic there. Inside a transaction (`Tx.batch`) the queries
before a failing one stay in it, and Postgres refuses the transaction's
next statements (25P02) until a rollback; on the in memory database a
failed batch changes nothing. An empty batch sends nothing.

`pipeline` (pgconn's `Pipeline`, a Sync after each batch) sends several
batches at once: each is atomic as `batch`, and a failed one does not stop
the ones after it. The result per batch is its sets or its first error;
the call's own error is a failure of the connection or `Canceled`. On a
`Conn` each batch is a transaction of its own as on the Db.

The Postgres driver sends each query as Parse, Bind, Describe and Execute
of the unnamed statement with text results, in windows of about 32 KiB:
a window inside the pipeline ends with a Flush, and its results are read
before the next is sent, so neither side waits on a full socket buffer.
After an error the server skips the rest of the batch to its Sync, and the
driver neither sends that rest nor waits for it; an error at the Sync (a
deferred constraint at the implicit commit) fails the batch. MySQL
(go-sql-driver has no batches) and SQLite run the queries one by one.

### 10.14 Pool statistics and tracing

Status: implemented natively and on the Go backend (decision 0648 item
16, 2026-11-15).

```
struct PoolStats {
  max_open: Int, open: Int, in_use: Int, idle: Int, connecting: Int,
  acquire_count: Int, acquire_time: Duration,
  wait_count: Int, wait_time: Duration, canceled_acquire_count: Int,
  new_conns: Int, max_idle_closed: Int, max_lifetime_closed: Int,
  max_idle_time_closed: Int,
}
enum TraceOp { Connect, Acquire, Release, Query, Exec, Prepare, BatchQuery, Batch, CopyFrom }
struct TraceRecord {
  op: TraceOp, query: Str = "", args: List[SqlValue] = [], rows_affected: Int = 0,
  err: SqlErr? = None, start_ns: Int = 0, elapsed: Duration = 0s,
}

fn (d: Db) stats() -> PoolStats
// open(..., on_trace: (fn(TraceRecord) uses sync)? = None), open_driver(..., on_trace: ...)
```

`stats` (Go's `DB.Stats`, pgxpool's `Pool.Stat`) reads the pool's counts
now: `open` is the connections in use, idle and being connected;
`acquire_count` and `acquire_time` the permits taken and the time they
took (connecting included); `wait_count` the acquires that found every
permit taken, counted as the wait starts (Go's `WaitCount`), `wait_time`
the total of the waits that ended, and `canceled_acquire_count` those
ended by a cancellation; `max_idle_closed` and `max_lifetime_closed` the
connections closed because `max_idle` were idle already or they reached
`max_lifetime`. The in memory database counts nothing (every field 0).

`on_trace` (pgx's `QueryTracer`, `BatchTracer`, `CopyFromTracer`,
`PrepareTracer` and `ConnectTracer`, pgxpool's `AcquireTracer` and
`ReleaseTracer`) is called with a `TraceRecord` as each operation of a
pool connection ends, with when it started (Unix nanoseconds, std/trace's
`Span.start_ns`) and how long it took. A query's record comes when it
returns, or for a cursor (`rows`) at its last row, its error or its
close, with the rows read in `rows_affected`. BEGIN, COMMIT and ROLLBACK
are `Exec` records, as pgx traces them. A batch or pipeline gives a
`BatchQuery` record per query of each batch that succeeded (pipelined, so
each has the call's start and length), then one `Batch` with the sum of
the counts and the first failed batch's error. Like `on_notice` the
handler is pure and keeps records through a Mutex or a Chan; it runs on
the task of the operation. A `Release` record's `query` is "" and its
`err` None, except when the pool destroys the connection for not being
idle (a transaction open or a cursor's rows unread): then `query` is the
last statement that finished on it and `err` is `not idle` (decision xw
#815 C). A backend registered from Go (the Go backend's
`sql.open` drivers) counts and traces nothing.

---

## 11. std/crypto

Status: draft (2026-10-08, decisions 0056 and 0059). Go standard library
underneath, plus Argon2id and BLAKE2b vendored from `golang.org/x/crypto`
into the runtime (no module dependency). Native builds (`--no-gc`,
decision 0083) compute the same results in Xo (std/native/llrt: SHA-256,
HMAC, PBKDF2, BLAKE2b, Argon2, SHA-512 and Ed25519), with random bytes
from `Rand.bytes`: a ChaCha8 keystream per worker thread seeded from the
operating system (`getentropy` on macOS, `getrandom` on Linux; decisions
0669 and 0700).

```
pub fn sha256(data: Bytes) -> Bytes                     // 32 bytes
pub fn hmac_sha256(key: Bytes, msg: Bytes) -> Bytes     // 32 bytes
pub fn equal(a: Bytes, b: Bytes) -> Bool                // constant time in the contents
pub fn xor(a: Bytes, b: Bytes) -> Bytes                 // a[i] ^ b[i] below the shorter length (subtle.XORBytes)
pub fn ct_byte_eq(x: Int, y: Int) -> Int                // 1 when the low bytes are equal (subtle.ConstantTimeByteEq)
pub fn ct_eq(x: Int, y: Int) -> Int                     // 1 when x == y, 64 bits (subtle.ConstantTimeEq)
pub fn ct_select(v: Int, x: Int, y: Int) -> Int         // x when v's low bit is 1, else y (subtle.ConstantTimeSelect)
pub fn ct_copy(v: Int, x: Bytes, y: Bytes) -> Bytes     // y when v's low bit is 1, else x; faults on lengths that differ
pub fn ct_less_or_eq(x: Int, y: Int) -> Int             // 1 when x <= y, for x, y >= 0 (subtle.ConstantTimeLessOrEq)
pub fn with_data_independent_timing[T, fx: Effects](f: fn() -> T uses fx) -> T uses fx // f with Arm's DIT set (subtle.WithDataIndependentTiming; XO0704)
pub fn random_bytes(r: Rand, n: Int) -> Bytes uses rand // faults when n < 0
pub fn token(r: Rand, n: Int = 32) -> Str uses rand     // n random bytes, unpadded URL safe base64
pub fn random_text(r: Rand) -> Str uses rand            // Go's rand.Text: 26 base32 characters, 130 bits
pub fn hash_password_argon2id(r: Rand, password: Str, memory_kib: Int = 19456,
                              iterations: Int = 2, parallelism: Int = 1) -> Str uses rand
pub fn hash_password(r: Rand, password: Str, iterations: Int = 600000) -> Str uses rand
pub fn verify_password(password: Str, hash: Str) -> Bool
pub fn ed25519_public_key(seed: Bytes) -> Bytes                   // 32 bytes; faults unless seed is 32 bytes
pub fn ed25519_private_key(seed: Bytes) -> Bytes                  // 64 bytes (seed, then public key); faults unless seed is 32 bytes
pub fn ed25519_sign(seed: Bytes, msg: Bytes) -> Bytes             // 64 bytes; faults unless seed is 32 or 64 bytes
pub fn ed25519_verify(public_key: Bytes, msg: Bytes, sig: Bytes) -> Bool
pub fn ed25519_sign_with(seed: Bytes, msg: Bytes, prehashed: Bool = false,
                         context: Bytes = b"") -> Bytes ! KeyErr      // Ed25519ph (msg is SHA-512 of the message) and Ed25519ctx (context of 1 to 255 bytes), RFC 8032 5.1; Go's ed25519.Options
pub fn ed25519_verify_with(public_key: Bytes, msg: Bytes, sig: Bytes, prehashed: Bool = false,
                           context: Bytes = b"") -> Bool ! KeyErr      // Go's VerifyWithOptions; Err only for a hash or context of the wrong length
```

- Hashing, signing, and comparison are pure: no capability, no effect.
- Native builds compute SHA-256 (`sha256`, `hmac_sha256`, `hash_password`'s
  PBKDF2, and the TLS stack's SHA-256) with the CPU's SHA-256
  instructions where it has them (arm64's SHA2 extension: always on
  macOS, by `AT_HWCAP` on Linux) and in portable Xo elsewhere; the
  results are the same bytes either way (decision 0231, owner
  2026-10-16). Not observable from programs: it is an internal
  intrinsic (std/native/llrt/cpu.xo `sha256_block`), not API. SHA-1
  (`digest(Sha1, ...)`, `hmac(Sha1, ...)`, the TLS 1.2 CBC suites' MAC)
  likewise takes the CPU's SHA-1 instructions (arm64's SHA1 extension,
  x86-64's SHA-NI; `sha1_block`, decision 0231's SHA-1 addendum,
  2026-11-03), and SHA-512 and SHA-384 (`digest`, `hmac`, `Hasher`,
  Ed25519) arm64's SHA512 instructions (always on macOS, by `AT_HWCAP`
  on Linux; `sha512_block`, decision 0231's SHA-512 addendum,
  2026-11-03; portable Xo on x86-64).
- Randomness comes only from the `Rand` capability (section 3.4), as
  everywhere else: cryptographically secure in programs, seeded from the
  test seed in tests, so a test that creates tokens or salts is
  reproducible. A function that makes tokens takes a `Rand` and declares
  `uses rand`.
- `equal` takes time that depends on the lengths but not on the contents;
  compare digests of equal length (for example two `sha256` results) when
  the length is secret too.
- `hash_password_argon2id` is the recommended password hash: Argon2id
  (RFC 9106, version 0x13) with a 16 byte salt from `r` and a 32 byte key,
  encoded in the PHC string format
  `$argon2id$v=19$m=<memory_kib>,t=<iterations>,p=<parallelism>$<salt>$<key>`
  (salt and key in unpadded standard base64), which other Argon2 libraries
  read. The defaults, 19456 KiB (19 MiB), 2 passes, 1 lane, are the OWASP
  minimum for Argon2id (Password Storage Cheat Sheet); raise `memory_kib`
  first when the host allows. One hash at the defaults takes about 20 ms
  on an Apple M series core. It faults when `parallelism` is outside
  `1..=255`, `memory_kib` outside `8 * parallelism..=4194304` (4 GiB), or
  `iterations` outside `1..=1000`. Tests may pass small values
  (`memory_kib: 64, iterations: 1`).
- `hash_password` is PBKDF2-HMAC-SHA256 with a 16 byte salt from `r` and a
  32 byte key, encoded as `pbkdf2-sha256$<iterations>$<salt>$<key>`
  (salt and key in unpadded standard base64). It faults when `iterations`
  is outside `1..=100000000`. The default, 600000, follows the OWASP 2023
  guidance for PBKDF2-HMAC-SHA256; tests may pass a small count.
  PBKDF2 stays supported for existing hashes and for hosts that need a
  FIPS approved function; it is not memory hard, so prefer Argon2id for new
  code.
- `verify_password` tells the formats apart by prefix (`$argon2id$` or
  `pbkdf2-sha256$`), recomputes the key with the stored salt and
  parameters, and compares in constant time. A malformed hash, another
  Argon2 variant or version, or parameters outside the bounds above is
  `false`, never an error. To move users to Argon2id, rehash on the next
  successful login when the stored hash starts with `pbkdf2-sha256$`.
- Ed25519 (RFC 8032, decision 0189; added 2026-10-12): the private key is
  a 32 byte seed; make one with `random_bytes(r, 32)`, keep it secret, and
  publish `ed25519_public_key(seed)`. `ed25519_sign` also takes Go's 64
  byte private key, the seed followed by its public key (added
  2026-10-29); it signs with that public key as stored, as Go's
  `ed25519.Sign` does, and skips computing it, so a signer that keeps
  `seed + public_key` signs faster: `ed25519_private_key(seed)` makes
  it (Go's `ed25519.NewKeyFromSeed`; added 2026-11-15), one base point
  multiplication per signature where the seed alone takes two.
  `ed25519_sign` is deterministic (the
  same seed and message give the same 64 byte signature, so signing needs
  no `Rand`). `ed25519_verify` is `false`, never a fault, for a key that is
  not 32 bytes, a signature that is not 64, an encoding that is no point
  of the curve, or a signature scalar S that is not below the group order;
  it accepts exactly what Go's `crypto/ed25519.Verify` accepts (the
  cofactorless equation compared byte for byte, the non canonical point
  encodings Go accepts). Native builds compute it in C (SHA-512 and the
  curve arithmetic in xo_crypto.c), checked against Go on random inputs
  and the RFC 8032 vectors. The checksum log of the module commands
  (decision 0124) signs and verifies tree heads with it.

**Hashes and HMAC** (decision 0279, 2026-10-20; every backend):

```
enum Hash { Md5, Sha1, Sha224, Sha256, Sha384, Sha512, Sha3_256, Sha3_512, Sha3_224, Sha3_384, Sha512_224, Sha512_256,
            Blake2b_256, Blake2b_384, Blake2b_512, Keccak256, Keccak512 }
fn (h: Hash) size() -> Int                     // digest bytes: 16, 20, 28, 32, 48, 64, 32, 64, 28, 48, 28, 32, 32, 48, 64, 32, 64
pub fn digest(h: Hash, data: Bytes) -> Bytes
pub fn hmac(h: Hash, key: Bytes, msg: Bytes) -> Bytes

struct Hasher {}                               // a value: a copy is a clone (Go's hash.Cloner), each goes on alone
pub fn hasher(h: Hash) -> Hasher
pub fn hmac_hasher(h: Hash, key: Bytes) -> Hasher
fn ([var] x: Hasher) write(data: Bytes)
fn (x: Hasher) sum() -> Bytes                  // the digest so far; writing may continue
fn (x: Hasher) written() -> Int
fn (x: Hasher) block_size() -> Int             // Go's BlockSize (the rate for SHA-3 and Keccak; 128 for BLAKE2b)
fn (x: Hasher) size() -> Int                   // Go's Size (a blake2b_hasher's size)
fn (var x: Hasher) reset()                     // to the state hasher or hmac_hasher made; the HMAC key kept
fn (x: Hasher) marshal_binary() -> Bytes ! HashErr                 // Go's MarshalBinary format; Err for an HMAC and a keyed BLAKE2b
fn (x: Hasher) unmarshal_binary(state: Bytes) -> Hasher ! HashErr  // Go's UnmarshalBinary and its errors; written() is the state's length (0 for SHA-3 and Keccak)
struct HashErr { msg: Str }
pub fn blake2b_hasher(size: Int, key: Bytes = b"") -> Hasher ! KeyErr  // x/crypto's blake2b.New: 1 to 64 bytes, a key of up to 64 (a MAC)

const BLAKE2B_OUTPUT_LENGTH_UNKNOWN: Int = 0   // x/crypto's OutputLengthUnknown
struct Blake2bXof {}                           // BLAKE2Xb (x/crypto's blake2b.XOF); a value: a copy is its Clone
pub fn blake2b_xof(size: Int, key: Bytes = b"") -> Blake2bXof ! KeyErr  // x/crypto's NewXOF and its errors
fn (var x: Blake2bXof) write(data: Bytes)      // faults "blake2b: write to XOF after read" once output was read
fn (var x: Blake2bXof) read(n: Int) -> Bytes ! KeyErr  // up to n bytes, fewer at the end of the size; Err "EOF" (io.EOF) after it
fn (var x: Blake2bXof) reset()                 // the key kept

struct Shake {}                                // SHAKE and cSHAKE (Go's sha3.SHAKE); a value, copies independent
pub fn shake128() -> Shake
pub fn shake256() -> Shake
pub fn cshake128(n: Bytes, s: Bytes) -> Shake  // NIST SP 800-185; plain SHAKE when n and s are empty
pub fn cshake256(n: Bytes, s: Bytes) -> Shake
fn (var x: Shake) write(data: Bytes)           // faults "sha3: Write after Read" once output was read
fn (var x: Shake) read(n: Int) -> Bytes        // the next n bytes of one output stream
fn (var x: Shake) reset()                      // cSHAKE keeps its n and s
fn (x: Shake) block_size() -> Int              // the rate: 168 or 136
fn (x: Shake) marshal_binary() -> Bytes        // Go's SHAKE.MarshalBinary: the sponge, then cSHAKE's init block
fn (x: Shake) unmarshal_binary(state: Bytes) -> Shake ! HashErr  // Go's UnmarshalBinary; reset then goes to the state's init block
pub fn sum_shake128(data: Bytes, n: Int) -> Bytes
pub fn sum_shake256(data: Bytes, n: Int) -> Bytes
```

- The results are Go's (`md5.Sum`, `sha1.Sum`, `sha256.Sum224`, ...,
  `sha3.Sum512`, `crypto/hmac`); `sha256(d)` and `hmac_sha256(k, m)`
  are `digest(Sha256, d)` and `hmac(Sha256, k, m)`. HMAC hashes a key
  longer than the hash's block first (the block is the rate for SHA-3,
  as Go's).
- `Md5` and `Sha1` are broken for collision resistance; they are for
  protocols that require them (HMAC-SHA1 webhook signatures, TOTP,
  Postgres MD5 authentication, Content-MD5). An `xo vet` note for them
  outside an HMAC is planned.
- A `Hasher` takes a large body a piece at a time (`var x =
  crypto.hasher(Sha256)`, `x.write(chunk)` per chunk read from a `File`
  or a `Conn`, then `x.sum()`). Natively the hashes are the TLS stack's
  (std/native/llrt sha1.xo, sha256.xo, sha3.xo; SHA-256 with the CPU's
  instructions) and MD5 is ported from Go's crypto/md5; Go's vectors for
  each are in std/native/crypto_test.xo and llrt/md5_test.xo.
- BLAKE2b (RFC 7693), BLAKE2Xb and legacy Keccak (Keccak before FIPS
  202's padding, Ethereum's Keccak-256) are golang.org/x/crypto
  v0.58.0's blake2b and sha3.NewLegacyKeccak256/512: natively
  std/native/llrt blake2b.xo (with x/crypto's blake2b_test.go vectors
  in blake2b_test.xo) and sha3.xo, on the Go backend x/crypto's code
  vendored into std/rt; the corpus xcrypto checks every backend against
  x/crypto. RSA PKCS #1 v1.5 (`sign`, `verify`, the `_pkcs1v15_digest`
  pair) refuses the five with Go's `crypto/rsa: unsupported hash
  function` (verify is false): Go's hashPrefixes has no DigestInfo for
  them. PSS takes BLAKE2b, as Go's SignPSS does once x/crypto registers
  it, and refuses Keccak, which has no crypto.Hash. OAEP takes all five
  (Go's EncryptOAEP and DecryptOAEP take a hash.Hash), Keccak only as
  its own MGF1 hash (an `mgf_hash` apart from `h` is Go's
  OAEPOptions.MGFHash, a crypto.Hash). ECDSA and Ed25519 sign with any
  Hash.

**Authenticated encryption and key derivation** (milestone 0.35; Go's
`cipher.AEAD` and `crypto/hkdf`; every backend; Go's `aesGCMTests` and
`hkdfTests` and Wycheproof's AES-GCM, ChaCha20-Poly1305 and HKDF vectors
in the corpus `internal/stdtest/testdata/corpus/aead`):

```
// seal a cookie, a token, or a row: a random nonce, kept with the message
let k = crypto.aead_key(crypto.Aead.AesGcm, key)?        // key from a KDF or a secret store
let sealed = k.seal_random(rand, b"user=42", b"session")
let plain = k.open_random(sealed, b"session")?           // Err if anything changed

enum Aead { AesGcm, ChaCha20Poly1305, Aes128CbcHmacSha256, XChaCha20Poly1305 }
fn (a: Aead) nonce_size() -> Int                         // 12; 16 for Aes128CbcHmacSha256 (the IV); 24 for XChaCha20Poly1305
fn (a: Aead) overhead() -> Int                           // 16: the tag; at most 32 for Aes128CbcHmacSha256 (padding, then the tag)
struct AeadKey {}                                        // Debug text `<aeadkey>`: never key material
struct AeadErr { msg: Str }
fn aead_key(alg: Aead, key: Bytes) -> AeadKey ! AeadErr  // AES: 16, 24, 32 bytes; ChaCha20-Poly1305 and XChaCha20-Poly1305 (x/crypto's NewX: HChaCha20 subkey, draft-irtf-cfrg-xchacha): 32; Aes128CbcHmacSha256: 32 (MAC key, then AES key; RFC 7518 5.2.3, JWE A128CBC-HS256; seal gives ciphertext || tag; every open failure is the one error)
fn aes_gcm_key_with_nonce_size(key: Bytes, size: Int) -> AeadKey ! AeadErr  // Go's NewGCMWithNonceSize: any nonce size above 0 (NIST SP 800-38D's J0 by GHASH for sizes other than 12)
fn aes_gcm_key_with_tag_size(key: Bytes, size: Int) -> AeadKey ! AeadErr    // Go's NewGCMWithTagSize: tags of 12 to 16 bytes
fn (k: AeadKey) nonce_size() -> Int                                      // Go's NonceSize
fn (k: AeadKey) overhead() -> Int                                        // Go's Overhead: the tag size (32 for Aes128CbcHmacSha256)
fn (k: AeadKey) alg() -> Aead
fn (k: AeadKey) seal_random(r: Rand, plaintext: Bytes, aad: Bytes = b"") -> Bytes uses rand
fn (k: AeadKey) open_random(sealed: Bytes, aad: Bytes = b"") -> Bytes ! AeadErr
fn (k: AeadKey) seal(nonce: Bytes, plaintext: Bytes, aad: Bytes = b"") -> Bytes
fn (k: AeadKey) open(nonce: Bytes, sealed: Bytes, aad: Bytes = b"") -> Bytes ! AeadErr
pub fn hkdf_extract(h: Hash, secret: Bytes, salt: Bytes = b"") -> Bytes          // h.size() bytes
pub fn hkdf_expand(h: Hash, prk: Bytes, info: Bytes, n: Int) -> Bytes
pub fn hkdf(h: Hash, secret: Bytes, salt: Bytes, info: Bytes, n: Int) -> Bytes  // Go's hkdf.Key
pub fn pbkdf2(h: Hash, password: Bytes, salt: Bytes, iterations: Int, key_len: Int) -> Bytes ! KeyErr  // Go's pbkdf2.Key, HMAC over h
```

- **Nonces.** A nonce must never be used twice with one key: a repeated
  AES-GCM or ChaCha20-Poly1305 nonce breaks both the confidentiality and
  the authenticity of every message under that key. `seal_random` and
  `open_random` take a fresh 12 byte random nonce from `r` and keep it as
  the sealed message's first 12 bytes (Go's
  `cipher.NewGCMWithRandomNonce`): use them unless a protocol counts its
  nonces (TLS records, a numbered stream), which is what `seal` and
  `open` with an explicit nonce are for. With random nonces, rotate a key
  well before 2^32 messages.
- `seal` returns the ciphertext followed by the 16 byte tag, as Go's
  `Seal(nil, ...)`; `open` checks the tag before it returns anything. Every
  failure to open (a changed byte, another nonce or `aad`, a sealed text
  shorter than the tag) is the same `AeadErr`, `cipher: message
  authentication failed`, on every backend. A nonce that is not 12 bytes
  is a fault (a programmer error, as Go panics); a key of another length
  is an `Err` from `aead_key`.
- An `AeadKey` is made once per key (AES's key schedule and GHASH's table)
  and is pure to use: seal and open need no capability. It has no
  `Display` and derives nothing: it cannot be printed, logged, or encoded
  as JSON, as `Secret[T]`.
- Natively AES-GCM and ChaCha20-Poly1305 are the TLS stack's
  (std/native/llrt aesgcm.xo with the CPU's AES and carry-less multiply
  instructions, chacha.xo with NEON or SSE); the Go backend uses Go's
  crypto/cipher for AES-GCM.
- `hkdf_extract`, `hkdf_expand` and `hkdf` are HKDF (RFC 5869) over HMAC
  with any `Hash`. An empty salt is `h.size()` zero bytes, as Go's.
  `hkdf_expand` faults when `n` is negative or more than 255 times
  `h.size()` (Go returns an error; the length is a constant in practice).

**Public key signatures, keys, and PEM** (decision 0285, Accepted by
the owner 2026-10-20; every backend; Go's results on generated keys,
signatures, and mutations in std/native/crypto_test.xo, golden
`crypto_keys`):

```
enum KeyAlg { Rsa, EcdsaP224, EcdsaP256, EcdsaP384, EcdsaP521, Ed25519 }
struct PublicKey {}          // a value: ==; Debug text `<publickey>`
struct PrivateKey {}         // Debug text `<privatekey>`: never key material
struct KeyErr { msg: Str }
struct PemBlock { kind: Str, headers: Map[Str, Str], bytes: Bytes }

pub fn pem_decode(text: Str) -> List[PemBlock]
pub fn pem_encode(b: PemBlock) -> Str ! KeyErr
pub fn parse_public_key(der: Bytes) -> PublicKey ! KeyErr
pub fn parse_private_key(der: Bytes) -> PrivateKey ! KeyErr
pub fn jwk_public_key(jwk: Str) -> PublicKey ! KeyErr
pub fn marshal_public_key(k: PublicKey) -> Bytes
fn (k: PublicKey) alg() -> KeyAlg
fn (k: PrivateKey) alg() -> KeyAlg
fn (k: PrivateKey) public_key() -> PublicKey
fn (k: PrivateKey) bytes() -> Bytes ! KeyErr   // ECDSA's d (Go's PrivateKey.Bytes), Ed25519's seed; Err for RSA
fn (k: PublicKey) bytes() -> Bytes ! KeyErr    // ECDSA's uncompressed point (Go's PublicKey.Bytes), Ed25519's 32 bytes; Err for RSA
fn (k: PrivateKey) ecdh() -> EcdhPrivateKey ! KeyErr  // Go's ECDH: P-256, P-384, P-521
fn (k: PublicKey) ecdh() -> EcdhPublicKey ! KeyErr
pub fn ecdsa_public_key(alg: KeyAlg, point: Bytes) -> PublicKey ! KeyErr  // Go's ParseUncompressedPublicKey and its errors
struct RsaParts { n: Bytes, e: Int, size: Int, d: Bytes, primes: List[Bytes], dp: Bytes, dq: Bytes, qinv: Bytes }  // big endian, no leading zeros
fn (k: PublicKey) rsa_parts() -> RsaParts ! KeyErr    // Go's N, E, Size; Err for a key not RSA
fn (k: PrivateKey) rsa_parts() -> RsaParts ! KeyErr   // and D, Primes, Precomputed
pub fn rsa_public_key(n: Bytes, e: Int) -> PublicKey ! KeyErr
pub fn rsa_private_key(n: Bytes, e: Int, d: Bytes, primes: List[Bytes]) -> PrivateKey ! KeyErr  // Validate and Precompute, Go's errors; two primes
pub fn verify(k: PublicKey, h: Hash, msg: Bytes, sig: Bytes) -> Bool
pub fn verify_pss(k: PublicKey, h: Hash, msg: Bytes, sig: Bytes) -> Bool
pub fn verify_raw_ecdsa(k: PublicKey, h: Hash, msg: Bytes, sig: Bytes) -> Bool
pub fn sign(r: Rand, k: PrivateKey, h: Hash, msg: Bytes) -> Bytes ! KeyErr uses rand
pub fn sign_pss(r: Rand, k: PrivateKey, h: Hash, msg: Bytes) -> Bytes ! KeyErr uses rand
pub fn sign_raw_ecdsa(r: Rand, k: PrivateKey, h: Hash, msg: Bytes) -> Bytes ! KeyErr uses rand
pub fn ecdsa_sign_digest(r: Rand, k: PrivateKey, digest: Bytes) -> Bytes ! KeyErr uses rand  // Go's SignASN1 over a caller's digest
pub fn ecdsa_verify_digest(k: PublicKey, digest: Bytes, sig: Bytes) -> Bool                   // Go's VerifyASN1
pub struct Signer {}                                     // Go's crypto.Signer (task #1733): a key in a KMS or HSM
pub fn signer(public_key: PublicKey, sign: fn(Rand, Hash?, Bytes, Bool) -> Bytes ! Str uses rand) -> Signer
pub fn signer_of(k: PrivateKey) -> Signer                // k signs the digest it is given
pub fn (s: Signer) public_key() -> PublicKey
pub fn (s: Signer) sign(r: Rand[rand], h: Hash?, data: Bytes, pss: Bool) -> Bytes ! Str uses rand  // the digest under h (Ed25519: h None, the data), DER for ECDSA
pub fn sign_pss_digest(r: Rand, k: PrivateKey, h: Hash, digest: Bytes, salt_len: Int = -1) -> Bytes ! KeyErr uses rand  // Go's SignPSS
pub fn verify_pss_digest(k: PublicKey, h: Hash, digest: Bytes, sig: Bytes, salt_len: Int = 0) -> Bool                  // Go's VerifyPSS
pub fn sign_pkcs1v15_digest(k: PrivateKey, h: Hash?, digest: Bytes) -> Bytes ! KeyErr   // Go's SignPKCS1v15; None: unpadded
pub fn verify_pkcs1v15_digest(k: PublicKey, h: Hash?, digest: Bytes, sig: Bytes) -> Bool // Go's VerifyPKCS1v15
pub fn encrypt_oaep(r: Rand, k: PublicKey, h: Hash, msg: Bytes, label: Bytes = b"", mgf_hash: Hash? = None) -> Bytes ! KeyErr uses rand
pub fn decrypt_oaep(k: PrivateKey, h: Hash, ciphertext: Bytes, label: Bytes = b"", mgf_hash: Hash? = None) -> Bytes ! KeyErr
pub fn encrypt_pkcs1v15(r: Rand, k: PublicKey, msg: Bytes) -> Bytes ! KeyErr uses rand   // legacy
pub fn decrypt_pkcs1v15(k: PrivateKey, ciphertext: Bytes) -> Bytes ! KeyErr              // legacy
pub fn generate_key(r: Rand, alg: KeyAlg, bits: Int = 2048) -> PrivateKey ! KeyErr uses rand
```

- PEM is Go's `encoding/pem`: `pem_decode` is `pem.Decode` repeated on
  the rest (text outside blocks and malformed blocks skipped; header text
  and the type are Str, U+FFFD for bytes that are not UTF-8), and
  `pem_encode` is `pem.EncodeToMemory` (64 column lines; `Proc-Type`
  first, then the other headers sorted), `KeyErr` for a header key with
  a colon.
- `parse_public_key` reads a PKIX SubjectPublicKeyInfo (Go's
  `ParsePKIXPublicKey`) or a PKCS #1 RSAPublicKey; `parse_private_key`
  reads PKCS #8, PKCS #1, and SEC 1 EC keys (Go's `ParsePKCS8PrivateKey`,
  `ParsePKCS1PrivateKey`, `ParseECPrivateKey`, tried in that order as
  `tls.X509KeyPair` does). Errors carry Go's x509 texts (`x509: unsupported
  elliptic curve`, ...); DER that does not parse at all is `x509:
  malformed public key` or `x509: malformed private key` on every backend
  (Go's encoding/asn1 texts name its internal structures). DSA and other
  algorithms are `x509: unknown public key algorithm`.
- `verify` hashes `msg` with `h` and checks RSA PKCS #1 v1.5 or ECDSA
  ASN.1 DER (Go's `VerifyPKCS1v15`, `VerifyASN1`); `verify_raw_ecdsa`
  takes the fixed size r || s form of JWS (RFC 7518 3.4). Ed25519 signs
  the message itself and ignores `h`. A key and hash that do not fit, a
  wrong length, or a malformed signature is `false`, never a fault.
  `verify_pss` accepts any salt length (Go's `PSSSaltLengthAuto`);
  `sign_pss` uses a salt as long as the hash (RFC 7518 PS256, TLS 1.3).
  `sign_pss_digest` and `verify_pss_digest` take a caller's digest and
  Go's `PSSOptions.SaltLength`: -1 is the hash's length (Go's
  `PSSSaltLengthEqualsHash`), 0 is the longest that fits when signing
  and any length when verifying (Go's `PSSSaltLengthAuto`), and a
  positive length is that length; below -1 is Go's "invalid PSS salt
  length". `sign_pkcs1v15_digest` and `verify_pkcs1v15_digest` take a
  caller's digest of `h`, or with `None` sign the bytes as given with no
  DigestInfo (Go's `crypto.Hash(0)`, TLS 1.0's MD5 and SHA-1 pair).
- RSA encryption (decision 0618) is Go's `crypto/rsa`. `encrypt_oaep` and
  `decrypt_oaep` (RSA-OAEP, RFC 8017 7.1; `h` is the label hash and MGF1's
  hash unless `mgf_hash` names another (Go's `OAEPOptions.MGFHash`); the seed is `h.size()` bytes from `r`) are the recommended
  scheme. `encrypt_pkcs1v15` and `decrypt_pkcs1v15` (RFC 8017 7.2) are
  legacy, for interoperating with existing systems only (Go documents them
  as "dangerous and should not be used"): an attacker who can learn whether
  a ciphertext decrypted can decrypt others (Bleichenbacher); the padding
  is nonzero bytes from `r`. Decryption checks the padding in constant
  time and every failure (a ciphertext longer than the key or not below
  the modulus, a bad padding, a wrong label) is the one `KeyErr`
  `crypto/rsa: decryption error`. Encrypting more than the key's size
  minus `2 * h.size() + 2` bytes (OAEP) or minus 11 (PKCS #1 v1.5) is
  `crypto/rsa: message too long for RSA key size`; a key that is not RSA is
  `KeyErr`; the key's size and public values are checked as for signing.
  On the Go backend the ciphertext comes from Go's `crypto/rsa`, which
  since Go 1.26 draws its own randomness (`r` gives up the same number of
  bytes).
- Constant time on the CPU (decision 0619): on arm64 CPUs with FEAT_DIT
  (every Apple CPU; Linux reports it in AT_HWCAP), the RSA private key
  operation and decryption's padding checks, X25519, the NIST curves' key
  generation, ECDH and ECDSA signing, Ed25519's key and signing, and
  ML-KEM's encapsulation and decapsulation run with Arm's DIT bit set, as
  Go 1.24's crypto does, so their timing does not follow the data in any
  build (native or LLVM, any optimization level). x86-64 has no user mode
  equivalent (Intel's DOITM is set by the kernel; AMD has none), nor do
  arm64 CPUs without FEAT_DIT, Windows on arm64 (whose user mode can read
  no feature register and has no PF_ constant for DIT, as in Go), and
  wasm: there the constant time property
  rests on the code alone (no branch, select or index on a secret).
- `with_data_independent_timing(f)` (decision 0656, Go's
  subtle.WithDataIndependentTiming) gives a program's own constant time
  code the same: f runs with DIT set and DIT is then as it was (sections
  nest), where the CPU has it, and with no mode change elsewhere. DIT is the
  OS thread's and a task switch does not carry it, so f must not park or
  yield: the checker refuses (XO0704) an f that performs an effect other
  than `rand`, or whose literal body has a `scope` block, a `select`,
  `.await`, `Chan.send` or `recv`, `Mutex.with` or `with_read`, or a
  `Scope.spawn`; XO_LOCKCHECK=1 stops a program that parks with DIT held.
- RSA keys verify and sign from 1024 bits (Go 1.24's minimum: `crypto/rsa:
  512-bit keys are insecure (see ...)`), and a key's public values are
  checked as Go checks them (`crypto/rsa: public exponent is even`, ...);
  a private key is checked when parsed (`crypto/rsa: p * q != n`, its CRT
  values computed when absent); keys of more than two primes are
  `crypto/rsa: multi-prime keys are not supported`. A message hash too
  long for the key is `crypto/rsa: message too long for RSA key size`;
  `sign_pss` with another kind of key is `KeyErr`. `generate_key(r, Rsa,
  bits)` is Go's `rsa.GenerateKey` (FIPS 186-5 A.1.1: two random primes of
  half the size, e = 65537, d = e^-1 mod lcm(p - 1, q - 1), the key checked
  as a parsed key is): `bits` from 1024 (`crypto/rsa: 512-bit keys are
  insecure (see ...)` below, Go 1.26's floor) to 8192 (`crypto/rsa: 8193-bit
  keys are too large`, the largest key std signs with); `bits` is ignored
  for other algorithms. The prime candidates are `r`'s bytes (Go's
  `randomPrime`: the top two bits and the low bit set), so the same `r`
  gives the same key on every backend; the Miller-Rabin bases come from the
  system's random bytes, as Go's.
- `jwk_public_key` reads RFC 7517 JSON (members matched exactly,
  unpadded base64url values; `use`, `kid`, `alg`, and private members
  ignored): `jwk: malformed JSON`, `jwk: unsupported key type "oct"`,
  `jwk: unsupported curve "P-192"`, `jwk: missing member "n"`, `jwk:
  member "n" is not unpadded base64url`, `jwk: coordinates of the wrong
  size for P-256`, `jwk: point not on the curve`, `jwk: invalid RSA
  key`.
- **Nonces.** ECDSA signing takes its nonce from an HMAC_DRBG seeded with
  the private key, bytes from `r`, and the message hash (Go 1.24's hedged
  construction): a `Rand` that repeats or returns zeros degrades to
  deterministic signing (as RFC 6979), so it cannot leak the key, and a
  test's seeded `Rand` gives reproducible signatures natively. On the Go
  backend ECDSA nonces and PSS salts come from Go's own generator (Go
  1.26 ignores a custom reader, and with `cryptocustomrand=1` it reads
  one extra byte at random), so those signatures verify but differ run
  to run; the bytes the native signer takes are drawn from `r` and
  dropped, so `r`'s later values match. Keys from `generate_key` (RSA included), RSA
  PKCS #1 v1.5, and Ed25519 signatures are the same bytes on every
  backend for the same `r`.
- **Timing.** Every operation on a private key or a nonce (scalar
  multiplication, the nonce inversion, RSA's CRT exponentiation) runs in
  time independent of the secret; bench/ct checks it with a Welch t-test
  (on demand and nightly).

Storing API tokens: tokens from `token` have 256 bits of entropy, so a
plain `sha256` digest is enough (no salt or stretching needed) and can be
looked up by value; compare the digest found with `equal`:

```
fn issue(db: sql.Db, r: Rand, user: Int) -> Str ! sql.SqlErr uses (rand, net.dial) {
  let t = crypto.token(r)
  db.exec("INSERT INTO tokens (user_id, digest) VALUES ($1, $2)",
    [sql.int(user), sql.str(crypto.sha256(t.bytes()).to_hex())])?
  t
}
```

Passwords chosen by people have little entropy: store
`hash_password_argon2id(os.rand, pw)` and check with `verify_password`.

ECDH key agreement (Go's `crypto/ecdh`, decision 0599):

```xo
enum EcdhCurve { X25519, P256, P384, P521 }
struct EcdhPrivateKey {}   // Debug `<ecdhprivatekey>`
struct EcdhPublicKey {}    // ==, Debug `<ecdhpublickey>`
fn ecdh_generate_key(r: Rand, c: EcdhCurve) -> EcdhPrivateKey   // performs what r performs
fn ecdh_private_key(c: EcdhCurve, key: Bytes) -> EcdhPrivateKey ! KeyErr
fn ecdh_public_key(c: EcdhCurve, key: Bytes) -> EcdhPublicKey ! KeyErr
fn (k: EcdhPrivateKey) curve() -> EcdhCurve
fn (k: EcdhPrivateKey) bytes() -> Bytes
fn (k: EcdhPrivateKey) public_key() -> EcdhPublicKey
fn (k: EcdhPrivateKey) ecdh(peer: EcdhPublicKey) -> Bytes ! KeyErr
fn (k: EcdhPublicKey) curve() -> EcdhCurve
fn (k: EcdhPublicKey) bytes() -> Bytes
```

Encodings and errors are Go's: X25519 keys and secrets are 32 bytes; a
NIST private key is its scalar (big endian, the order's length, in
[1, n)), a public key the uncompressed point, a secret the x coordinate.
A wrong X25519 length is `crypto/ecdh: invalid private key size` or
`crypto/ecdh: invalid public key`; a NIST scalar out of range or of the
wrong length `crypto/ecdh: invalid private key`; the identity or a
compressed point `crypto/ecdh: invalid public key`, other bad points
nistec's texts (`invalid P256 point encoding`, `invalid P256 element
encoding` as Go's assembly field on arm64 and amd64 says it, `invalid
P384Element encoding`, `P521 point not on curve`); keys of two curves
`crypto/ecdh: private key and public key curves do not match`; an X25519
secret of zero `crypto/ecdh: bad X25519 remote ECDH input: low order
point`. `ecdh_generate_key` reads `r` as `generate_key` does (X25519 32
bytes; a NIST scalar by Go's rejection sampling), so a seeded `r` gives
the same key on every backend. Checked against Go's `crypto/ecdh`
(testdata/corpus/ecdh) and RFC 7748 (golden crypto_ecdh).

ML-KEM key encapsulation (Go's `crypto/mlkem`, FIPS 203, decision 0604):

```xo
enum MlkemParams { Mlkem768, Mlkem1024 }
struct MlkemDecapsulationKey {}   // Debug `<mlkemdecapsulationkey>`
struct MlkemEncapsulationKey {}   // ==
const MLKEM_SHARED_KEY_SIZE: Int = 32
const MLKEM_SEED_SIZE: Int = 64
fn (p: MlkemParams) encapsulation_key_size() -> Int   // 1184, 1568
fn (p: MlkemParams) ciphertext_size() -> Int          // 1088, 1568
fn mlkem_generate_key(r: Rand, p: MlkemParams) -> MlkemDecapsulationKey uses rand
fn mlkem_decapsulation_key(p: MlkemParams, seed: Bytes) -> MlkemDecapsulationKey ! KeyErr
fn mlkem_encapsulation_key(p: MlkemParams, key: Bytes) -> MlkemEncapsulationKey ! KeyErr
fn (k: MlkemDecapsulationKey) params() -> MlkemParams
fn (k: MlkemDecapsulationKey) bytes() -> Bytes          // the 64 byte seed d || z
fn (k: MlkemDecapsulationKey) encapsulation_key() -> MlkemEncapsulationKey
fn (k: MlkemDecapsulationKey) decapsulate(ciphertext: Bytes) -> Bytes ! KeyErr
fn (k: MlkemEncapsulationKey) params() -> MlkemParams
fn (k: MlkemEncapsulationKey) bytes() -> Bytes
fn (k: MlkemEncapsulationKey) encapsulate(r: Rand) -> (Bytes, Bytes)  // (shared key, ciphertext)
```

A decapsulation key is its seed (Go's `NewDecapsulationKey768` form; the
expanded NIST form is not read). Errors are Go's: `mlkem: invalid seed
length`, `mlkem: invalid encapsulation key length`, `mlkem: invalid
polynomial encoding` (a coefficient of the key not below q), `mlkem:
invalid ciphertext length`. A ciphertext of the right length always
decapsulates: one not made for the key gives a pseudorandom shared key
(FIPS 203's implicit rejection). Key generation reads the 64 byte seed
from `r` and encapsulation its 32 byte message, so a seeded `r` gives the
same keys and ciphertexts on every backend (Go's `mlkemtest.Encapsulate768`
with that message). Checked against Go's `crypto/mlkem`
(testdata/corpus/mlkem).
The AES block and the CBC and CTR modes (Go's `crypto/aes` and
`crypto/cipher`, decision 0605), for formats that predate AEADs (PBES2
encrypted keys, CMS, SSH's AES-CTR); they are not authenticated, so new
designs use an `Aead`:

```xo
struct AesBlock {}   // Debug `<aesblock>`
fn aes_block(key: Bytes) -> AesBlock ! KeyErr                      // 16, 24 or 32 bytes
fn (b: AesBlock) encrypt_block(src: Bytes) -> Bytes                // one 16 byte block
fn (b: AesBlock) decrypt_block(src: Bytes) -> Bytes
fn cbc_encrypt(b: AesBlock, iv: Bytes, plaintext: Bytes) -> Bytes  // whole blocks, no padding
fn cbc_decrypt(b: AesBlock, iv: Bytes, ciphertext: Bytes) -> Bytes
struct Ctr {}        // Debug `<ctr>`; a copy continues on its own
fn ctr(b: AesBlock, iv: Bytes) -> Ctr
fn (var c: Ctr) xor(data: Bytes) -> Bytes                          // XORKeyStream
fn (b: AesBlock) block_size() -> Int                               // 16
interface Block {                                                  // Go's cipher.Block: AesBlock or a caller's type
  fn block_size(self) -> Int
  fn encrypt_block(self, src: Bytes) -> Bytes
  fn decrypt_block(self, src: Bytes) -> Bytes
}
interface KeyStream { fn xor(var self, data: Bytes) -> Bytes }     // Go's cipher.Stream: Ctr, BlockCtr
struct CbcMode {}    // Debug `<cbcmode>`; Go's BlockMode, a value as Ctr
fn cbc_encrypter(b: Block, iv: Bytes) -> CbcMode
fn cbc_decrypter(b: Block, iv: Bytes) -> CbcMode
fn (m: CbcMode) block_size() -> Int
fn (var m: CbcMode) crypt_blocks(src: Bytes) -> Bytes              // CryptBlocks, chained across calls
struct BlockCtr {}   // Debug `<blockctr>`; Go's NewCTR over any Block
fn block_ctr(b: Block, iv: Bytes) -> BlockCtr
fn (var c: BlockCtr) xor(data: Bytes) -> Bytes
```

`cbc_encrypter`, `cbc_decrypter` and `block_ctr` run CBC and CTR over
any `Block`, a caller's cipher of any block size included (Go's generic
modes; the Go backend runs them over the Block's methods). The IV is
`block_size()` bytes, CTR's counter is the IV as a big endian number of
that many bytes, wrapping, and a Block method that gives other than one
block faults. `cbc_encrypt`, `cbc_decrypt` and `ctr` stay AES's fast
paths. Go's StreamReader and StreamWriter have no counterpart: Xo has no
io.Reader, and `xor` over each piece read or written does their work.

A key of another size is KeyErr `crypto/aes: invalid key size N`. Where
Go panics, Xo faults with Go's text: a block that is not 16 bytes
(`crypto/aes: input not full block`), CBC input that is not whole blocks
(`crypto/cipher: input not full blocks`), an IV that is not 16 bytes
(`cipher.NewCBCEncrypter: IV length must equal block size`, and
`cipher.NewCBCDecrypter: ...`, `cipher.NewCTR: ...`). CTR's counter is
the IV as a 128 bit big endian number and wraps at 2^128, as Go's. CBC
padding (PKCS#7) is the caller's, as in Go. Checked against Go
(testdata/corpus/aesmodes and ciphermodes).

---

## 12. std/go

Removed in 0.56 with `use go` (decision 0746 stage 4, task #838). It
held the values that crossed the Go interop boundary (`go.Error`,
`go.Any`, `go.Out`, `go.Recv`); `use std/go` is now an unknown module.
The section number stays so later sections keep theirs.

---

## 13. std/time

Status: **Accepted** (decision 0094, 2026-10-09; drafted by the spec
audit, `bench/results/spec-audit-2026-10-09.md`). Implemented on the Go
backend (2026-10-09): `std/time.xo`, `std/rt/timezone.go`,
`timecivil.go`, `timefmt.go`; the compile time layout check is
compiler/check's (`internal/check/timelayout.go` until decision 0215). The native backends build all of it
(2026-10-09: `std/native/time.xo` over `std/llrt/xo_time.c`, the same
zone data per use, output identical to the Go backend's; decision 0094
"Native implementation"; decision 0089 makes native a preview at 1.0;
since 2026-10-13 the zone rules, TZif parsing, the POSIX TZ footer,
and the lookup, are Xo in `std/native/llrt/tz.xo`, decision 0193 step
5, and xo_time.c keeps the zone data and the table of loaded zones).
Points
the API text below leaves open are settled in 13.5. Instants,
durations, Unix seconds and milliseconds, and RFC 3339 in UTC stay in
the prelude (2.6).

Principles:

- `Time` stays an instant with no zone. A zone is a separate value, and a
  civil (wall clock) reading is a separate type, so code never compares a
  zoned and an unzoned value by accident.
- Zone data comes with the program, embedded per use, so loading a zone
  by name is pure, needs no capability, and gives the same answer on every
  OS and in tests. `utc()` and `fixed` need no data; a zone name that is a
  constant embeds only that zone (about 1 to 3 KB); a name known only at
  run time embeds the whole IANA database (about 400 KB compressed) and
  `xo build` prints a note naming the call that caused it.
  `--tzdata=system` reads the host's database instead (smaller binaries,
  host dependent answers). Only the machine's own zone needs authority:
  `local` takes `Env` (`TZ`, then the system setting), so a function that
  depends on where it runs says so.
- Layouts are written with named, lowercase fields, not Go's reference
  date, not C's `%` codes, and not the letter patterns of Java, C#, and
  Swift, where `MM` (month) and `mm` (minute) differ only in case:
  `"{year}-{month}-{day} {hour}:{minute}:{second}"`. Common formats are
  constants.
- Parsing returns a `Result` whose error names the position and the field
  expected, like `json.DecodeErr`.
- Daylight saving gaps and overlaps are explicit: converting a civil time
  that does not exist or exists twice is an error unless the caller picks
  a rule.

### 13.1 Zones

```
struct Zone {}                                   // handle; Eq, Display (its name)
enum ZoneErr { Unknown(name: Str), NoLocal(msg: Str) }
fn (e: ZoneErr) display() -> Str                 // unknown time zone "Mars/Olympus"

pub fn utc() -> Zone
pub fn zone(name: Str) -> Zone ! ZoneErr         // IANA name: "Europe/Berlin"; pure (embedded data)
pub fn fixed(name: Str, offset: Duration) -> Zone   // "UTC+2" style; faults past 24h
pub fn local(env: Env) -> Zone ! ZoneErr uses env   // TZ, then the system zone

fn (z: Zone) name() -> Str
fn (z: Zone) offset_at(t: Time) -> Duration      // offset from UTC at that instant
fn (z: Zone) abbreviation_at(t: Time) -> Str     // "CET", "CEST"
```

In tests `os.env` is a fake, so `local(os.env)` is `utc()` unless the
test sets `TZ`.

### 13.2 Civil time

```
struct Date { year: Int, month: Int, day: Int } derive Ord, Json   // JSON: "2024-02-29" (decodes the old object too, until 0.next+1)
struct ClockTime { hour: Int, minute: Int, second: Int, nanos: Int } derive Ord, Json
struct Civil { date: Date, time: ClockTime, offset: Duration, zone: Str } derive Json
enum Weekday { Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, Sunday } derive Display, Ord, Json
enum Ambiguity { Earlier, Later, Reject }
enum CivilErr { Invalid(msg: Str), Skipped(at: Str), Repeated(at: Str) }
fn (e: CivilErr) display() -> Str                // invalid civil time: month 13 out of range 1 to 12

pub fn civil(t: Time, z: Zone) -> Civil
pub fn instant(date: Date, time: ClockTime, z: Zone, ambiguity: Ambiguity = Ambiguity.Reject) -> Time ! CivilErr
pub fn date(year: Int, month: Int, day: Int) -> Date ! CivilErr
fn (d: Date) weekday() -> Weekday
fn (d: Date) add_days(n: Int) -> Date
fn (d: Date) add_months(n: Int) -> Date          // clamps the day: Jan 31 + 1 month is Feb 28 or 29
fn (d: Date) days_until(o: Date) -> Int
fn (d: Date) display() -> Str                    // "2026-10-09"
fn (c: Civil) unix() -> Int                      // decision 0614: seconds since 1970 of the instant, any year
fn (c: Civil) to_time() -> Time?                 // None outside Time's 1677 to 2262
fn (c: Civil) format(layout: Str) -> Str         // format's text for any year; faults on a bad layout
```

A `Date`, `ClockTime` or `Civil` may hold any fields (a struct literal,
or a JSON body through `derive Json`): the methods normalize them (month
13 is January of the next year, hour 25 the next day's 01), with two
exceptions: `Date.display` prints the fields as given (`2026-13-40`),
and `add_months` normalizes the month and clamps the day to the new
month (day 40 of January plus one month is February 28 or 29). `weekday`,
`display`, `to_time` and `format` never fault on a field's size;
`add_days`, `add_months`, `days_until` and `unix` fault only when their
answer does not fit `Int` (a year past `Int`'s range, more days or
seconds than `Int` holds). A server that decodes a `Date` from a peer
and does arithmetic on it checks its range first, as with any `Int`.

`instant` with `Reject` returns `Skipped` for a time inside a spring
forward gap and `Repeated` for one inside a fall back overlap; `Earlier`
and `Later` pick the first or second instant (for a gap, the instant the
offset after or before the change gives, so `Earlier` is never after
`Later`). Arithmetic on `Time` stays exact
(`t + 24h` is always 24 hours); calendar arithmetic is on `Date`.

### 13.3 Formatting and parsing

```
const RFC3339: Str = "{year}-{month}-{day}T{hour}:{minute}:{second}{frac}{offset}"
const RFC1123: Str = "{weekday:short}, {day} {month:short} {year} {hour}:{minute}:{second} {zone}"   // HTTP dates
const DATE: Str = "{year}-{month}-{day}"
const TIME: Str = "{hour}:{minute}:{second}"
const RFC1123Z: Str = "{weekday:short}, {day} {month:short} {year} {hour}:{minute}:{second} {offset:compact}"   // Go's RFC1123Z
const DATE_TIME: Str = "{year}-{month}-{day} {hour}:{minute}:{second}"   // Go's DateTime

struct ParseErr { input: Str, layout: Str, at: Int, msg: Str }
fn (e: ParseErr) display() -> Str                // at byte 5 of "2026-1x-09": expected 2 digit month
struct LayoutErr { layout: Str, msg: Str }
fn (e: LayoutErr) display() -> Str               // bad layout "{yr}": unknown field {yr}

pub fn format(t: Time, z: Zone, layout: Str) -> Str             // faults on a bad layout (constant layouts are checked at compile time)
pub fn parse(s: Str, layout: Str, z: Zone) -> Time ! ParseErr   // z applies when the text has no offset
pub fn parse_civil(s: Str, layout: Str, z: Zone) -> Civil ! ParseErr   // decision 0614: as parse, for any year the layout reads
pub fn check_layout(layout: Str) -> () ! LayoutErr
// Hot code uses a `const Layout`: format with a string layout parses it on every call (5.4x Go's wall,
// 4.7x for parse); the same layout as a const runs at 2.03x and 1.90x (bench/results/std-twin-rows2-2026-11-03.md)
struct Layout                                              // a layout parsed once (decision 0332)
pub fn layout(text: Str) -> Layout                         // faults on a bad layout; `const ISO: Layout = layout("{year}-{month}-{day}")` parses it on first use
fn (l: Layout) format(t: Time, z: Zone) -> Str             // as format(t, z, text), without the layout walk
fn (l: Layout) parse(s: Str, z: Zone) -> Time ! ParseErr   // as parse(s, text, z)
fn (l: Layout) parse_civil(s: Str, z: Zone) -> Civil ! ParseErr   // as parse_civil(s, text, z)
fn (l: Layout) format_civil(c: Civil) -> Str               // as c.format(text)
// consts RFC3339_LAYOUT, RFC1123_LAYOUT, RFC1123Z_LAYOUT, DATE_LAYOUT, TIME_LAYOUT, DATE_TIME_LAYOUT are the named layouts as Layouts
```

Fields, one spelling each: `{year}`; `{month}` 01 to 12, `{month:1}`
without padding, `{month:short}` `Jan`, `{month:name}` `January`; `{day}`
01 to 31, `{day:1}`; `{weekday:short}` `Mon`, `{weekday:name}` `Monday`;
`{hour}` 00 to 23, `{hour12}` 01 to 12 with `{ampm}` AM or PM; `{minute}`;
`{second}`; `{frac}` a fraction with as many digits as needed (none when
zero), `{frac:3}` exactly three (1 to 9), both with their leading `.`
(write `{second}{frac:3}`); `{offset}` `Z` or `+02:00`,
`{offset:compact}` `+0200`; `{zone}` the zone abbreviation. A literal
brace is written `{lbrace}` or `{rbrace}`. A layout that is a constant is
checked at compile time: an unknown field is an error with a did you mean
fix. Letter patterns and `%` codes from other languages (`{yyyy}`,
`{MM}`, `%Y`) are the habit error `XO0177` with a machine fix to the named
form (decision 0087).
Names are English only; locales are out of scope. Parsing accepts exactly
the layout (no guessing between formats); a two digit year is not offered.
A parsed instant is refused (`ParseErr`) only when its whole seconds are
outside -9223372035 to 9223372035 inclusive: both endpoints parse, as Go's
`time.Parse` reads them, and one second past either is an error. Formatting
is not range limited.

### 13.4 Decided points

- Zone data is embedded per use (above), with `--tzdata=system` as the
  opt in alternative.
- `format` with a bad layout built at run time faults, like a bad index;
  `check_layout` returns a `Result` for code that builds layouts from
  input.
- Native backends carry the same embedded data in C; the Go backend uses
  Go's `time` package with the per use data. Implementation order: Go
  backend, checker rules, native runtime, cross backend diff tests.
- WebAssembly (`xo build --backend=wasm`, 2026-10-17) embeds the same per
  use data in the module's data segment, only when the program looks a
  zone up (a program without zones, and the playground's compiler, carry
  none); each lookup parses the zone again (no zone table shared between
  threads yet), with the same zone identity for the same name. A wasm
  build that does not choose zone data (compiler/wasm's own runs, the
  playground) refuses a program that looks zones up rather than report
  every zone unknown.

### 13.5 Implementation notes (2026-10-09)

Settled while implementing; examples are in the goldens
`internal/gen/testdata/golden/time_*` and
`internal/check/testdata/golden/time_layout`.

- **Zone data.** The zone data is the IANA time zone database that ships
  with std (`std/tzdata/zoneinfo.zip`, its IANA version in
  `std/tzdata/VERSION`), on every backend; no Go toolchain is needed.
  `XO_ZONEINFO` names another file, and `--tzdata=system` reads the
  operating system's database at run time instead.
  `time.zone("UTC")` needs no data. A constant name is a string literal,
  a `const`, or a `+` of them; a constant name the database does not have
  gets a build note and returns `ZoneErr.Unknown` at run time. `time.zone`
  used as a function value counts as a name known only at run time.
  Names are case sensitive. Measured on darwin/arm64 (2026-10-09): a
  program using only `utc()` is 7,968,146 bytes, one constant zone
  (Europe/Berlin) 7,968,994 (+848), a run time name 8,382,498 (+414 KB,
  the database), the same with `--tzdata=system` 7,969,666.
- **`local(env)`.** `TZ` from the `Env` (a leading `:` is dropped; empty
  or `UTC` is `utc()`); a name that is not embedded is looked up in the
  host database, since `local` is host dependent by nature. Without
  `TZ`, a fake `Env` gives `utc()` and the real one the system zone,
  named by the `/etc/localtime` link when there is one (`Local`
  otherwise).
- **Civil time.** `Civil.zone` is the zone's name (`Europe/Berlin`), not
  the abbreviation (`abbreviation_at` gives that). `date` accepts years 1
  to 9999; `Time` covers about 1678 to 2262, and `instant` outside it is
  `CivilErr.Invalid`. A `Civil` is the wide type (decision 0614): it
  holds any year, so formats that carry years outside `Time`'s (Go's zero
  Time `0001-01-01T00:00:00Z`, `9999-12-31T23:59:59Z`) are read with
  `parse_civil`, written with `Civil.format`, and compared or sorted by
  `(unix(), time.nanos)`; `to_time` is the `Time` when it fits. A `Civil`
  from `parse_civil` has the text's offset (or `z`'s at that instant) and
  `z`'s name, empty when the text's offset is not `z`'s; `Civil.format`
  writes `{zone}` as `UTC` at offset zero, else as the compact offset
  (`+0200`), as Go formats an unnamed zone. derive Json writes a
  `Civil` as its derived object (`{date, time, offset, zone}`); a field
  that travels as RFC 3339 text (BigQuery TIMESTAMP, Go's `time.Time`)
  is a newtype with `derive Json(via: Str, ...)` over `parse_civil`
  (owner, 2026-11-11):

  ```
  type Stamp struct(time.Civil) derive Json(via: Str, to: stamp_text, from: parse_stamp)
  fn stamp_text(s: Stamp) -> Str { s.0.format(time.RFC3339) }
  fn parse_stamp(s: Str) -> Stamp ! time.ParseErr { Ok(Stamp(time.parse_civil(s, time.RFC3339, time.utc())?)) }
  ```

  Date methods on a `Date` built with a struct
  literal and out of range fields normalize it (month 13 is January of the
  next year). For a gap, `Earlier` is the earlier instant and `Later` the later one
  (Temporal's `earlier` and `later`): 02:30 on 2026-03-08 in New York is
  01:30 EST with `Earlier` (the clock moved back by the gap) and 03:30 EDT
  with `Later`.
  Error display text, one sentence each, no trailing period:
  `ZoneErr.Unknown` is `unknown time zone "Mars/Olympus"`, `NoLocal` is
  `cannot determine the local time zone: <msg>`; `CivilErr.Invalid` is
  `invalid civil time: <msg>` (`month 13 out of range 1 to 12`),
  `Skipped` is `2026-03-08T02:30:00 America/New_York does not exist
  (skipped by a daylight saving change)`, `Repeated` is
  `2026-11-01T01:30:00 America/New_York happens twice (repeated by a
  daylight saving change)`; `ParseErr` is `at byte 5 of "2026-1x-09":
  expected 2 digit month` and `LayoutErr` is `bad layout "{yaer}":
  unknown field {yaer}`. The payload fields stay readable for code that
  matches on the error.
- **Layouts.** `{frac}` and `{frac:N}` include the leading `.` (so
  `{frac}` prints nothing for a whole second). `{offset}` prints `Z` for
  a zero offset, `{offset:compact}` prints `+0000`. `{hour12}` needs
  `{ampm}` in the same layout (a layout error otherwise). `{weekday}`
  alone is not a field. `LayoutErr` displays as
  `bad layout "{yaer}": unknown field {yaer}`. A constant layout error is
  `XO0420` (did you mean fix for a misspelled field); a layout written
  with Java, C#, or Swift letters (`{yyyy}`, `yyyy-MM-dd`), strftime
  codes (`%Y-%m-%d`), or Go's reference date (`2006-01-02`) is `XO0177`
  with a fix to the named fields when every piece has one (`%y`, a two
  digit year, has none).
- **Parsing.** Numeric fields have exactly their width (`{day:1}` and
  `{month:1}` take one or two digits). Fields missing from the layout
  default to 1970-01-01 and 00:00:00. A parsed weekday is read but not
  checked against the date (Go's time.Parse ignores it). Without `{offset}`, `{zone}` picks the instant whose abbreviation
  in `z` matches (`UTC` and `GMT` also mean +00:00), and a civil time in a
  gap or overlap with neither is a `ParseErr` (no silent choice).
- **HTTP dates.** `RFC1123` formatted in `utc()` ends in `UTC`, while
  HTTP requires `GMT`: write the zone literally,
  `"{weekday:short}, {day} {month:short} {year} {hour}:{minute}:{second} GMT"`
  with `utc()`. Parsing with `RFC1123` accepts `GMT`.

---

### 13.6 Rounding, weekday numbers, Ticker (decision 0414)

```
fn (w: Weekday) number() -> Int                    // ISO 8601: Monday 1 to Sunday 7
fn weekday_from(n: Int) -> Weekday?                // None outside 1 to 7
fn truncate(t: Time, d: Duration) -> Time          // Go's Time.Truncate
fn round(t: Time, d: Duration) -> Time             // Go's Time.Round, halves up
struct Ticker { clock: Clock[clock], period: Duration, next_ns: Atomic[Int] }
fn ticker(clock: Clock[clock], period: Duration) -> Ticker uses clock
fn (t: Ticker) wait() -> Time uses clock
fn (t: Ticker) reset(period: Duration) -> Ticker uses clock
struct Virtual { ns: Atomic[Int] }                 // a Clock[()] (decision 0652)
fn virtual(start: Time) -> Virtual                 // its time starts at start
fn (c: Virtual) now() -> Time
fn (c: Virtual) sleep(d: Duration)                 // moves the time d forward, returns at once
fn (c: Virtual) sleep_or_cancel(d: Duration) -> () ! ClockErr   // as sleep; never canceled
fn (c: Virtual) since(t: Time) -> Duration
fn (c: Virtual) advance(d: Duration)               // as sleep (nothing for d <= 0)
```

`Virtual`'s time moves only by `sleep` and `advance`, so a simulation or
a sans-I/O state machine runs its timers without waiting; its methods
perform nothing, so code given one stays pure. Copies share the time.

- `truncate` and `round` count multiples of `d` from the zero time
  (January 1 of year 1, UTC), as Go does, so for a `d` that divides a
  day the result is the start of the UTC minute, hour, or day; a `d` of
  0 or less returns `t`. They are functions of std/time, not methods of
  the prelude's `Time`.
- A ticker needs no task: `wait` sleeps until the next tick and returns
  its scheduled time. Ticks are at the ticker's start plus multiples of
  its period. A caller that falls behind gets the pending tick at once
  and the ticks after it that it missed are dropped, the phase kept (Go's
  channel of one). Each tick goes to one waiter: two tasks waiting on one
  ticker (or on copies of it, which share the schedule) get different
  ticks. `reset` returns a ticker whose first tick is one new period from
  now. A period of 0 or less faults (`time: non-positive interval for
  ticker`, Go's panic text). Under a `FakeClock` the ticks are virtual.

## 14. std/cli

Status: implemented on every backend (decision 0160, 2026-10-11): the Go
backend in `std/rt/cli.go`, the native backends in `std/native/cli.xo`,
with the same help text, usage errors, and faults (the golden programs
`internal/llvm/testdata/golden/cli_*` compare them).

Command line parsing for tools. A command is a value built by functions
(no struct tags, no reflection, no builder state to get out of order);
`parse` reads the arguments into a `Parsed` with typed accessors.

### 14.1 Declaring a command

```
struct Command {}      // handles
struct Flag {}
struct Arg {}

pub fn command(name: Str, help: Str, flags: List[Flag] = [], args: List[Arg] = [],
               commands: List[Command] = [], version: Str = "",
               single_dash_long: Bool = false, stop_at_positional: Bool = false) -> Command

pub fn bool_flag(name: Str, help: Str, short: Str = "", env: Str = "", default: Bool = false) -> Flag
pub fn str_flag(name: Str, help: Str, short: Str = "", default: Str = "", env: Str = "",
                required: Bool = false, value: Str = "str") -> Flag
pub fn int_flag(name: Str, help: Str, short: Str = "", default: Int = 0, env: Str = "",
                required: Bool = false) -> Flag
pub fn duration_flag(name: Str, help: Str, short: Str = "", default: Duration = 0s, env: Str = "",
                     required: Bool = false) -> Flag
pub fn float_flag(name: Str, help: Str, short: Str = "", default: Float = 0.0, env: Str = "",
                  required: Bool = false) -> Flag   // Float.parse syntax: 1.5, 2e-3, inf, NaN
pub fn choice_flag(name: Str, help: Str, choices: List[Str], short: Str = "", default: Str = "",
                   env: Str = "", required: Bool = false) -> Flag
pub fn strs_flag(name: Str, help: Str, short: Str = "", env: Str = "", value: Str = "str") -> Flag

pub fn arg(name: Str, help: Str, optional: Bool = false) -> Arg
pub fn rest(name: Str, help: Str, min: Int = 0) -> Arg
```

```
fn app() -> cli.Command {
  cli.command("tool", "Manages widgets.",
    flags: [
      cli.bool_flag("verbose", "print more", short: "v"),
      cli.str_flag("config", "the configuration file", default: "tool.toml", env: "TOOL_CONFIG", value: "path"),
    ],
    commands: [
      cli.command("add", "Adds widgets.",
        flags: [cli.int_flag("count", "how many", short: "n", default: 1)],
        args: [cli.arg("name", "the widget name")]),
      cli.command("remove", "Removes widgets.", args: [cli.rest("names", "widget names", min: 1)]),
    ],
    version: "1.4.0")
}
```

- `name` of the root command is the program's name in help and usage
  text; a subcommand's `name` is the word that selects it. A command has
  positional arguments or subcommands, not both.
- Command names are letters, digits, `.`, `_`, and `-` (not first);
  flag names are lowercase letters, digits, and `-` (not first);
  `short` is one ASCII letter or digit. `--help` and `-h` are reserved,
  and `--version` when the root command has a `version`. Flag names are
  unique along each path of commands (a subcommand may not repeat a flag
  of a command above it; sibling subcommands may share names).
- Positional arguments: required ones first, then optional ones, then at
  most one `rest`, last.
- A `bool_flag` is true when given (`--name`, `-s`) and takes `=false`
  or `=0` to turn it off; when it is not given (nor its `env` variable)
  `Parsed.bool` is its `default`, and the help shows `[default: true]`
  for a flag that defaults to true (2026-11-07, for Go flags such as
  goversioninfo's `-64` whose default depends on the host).
- `env` names a variable read when the flag is not on the command line
  (an empty value counts as unset; a `strs_flag` variable is split on
  `,`). Variables are read through the `Env` given to `parse`, so an
  attenuated `Env` (`only`, 3.5) hides unlisted ones.
- A mistake in the declaration (a bad or duplicate name, a short name
  used twice, a choice default not among the choices, an argument out of
  order, arguments and subcommands on one command) is a fault at the
  `parse` or `help` call: it is a bug in the program, not in its input.

### 14.2 Parsing

```
pub fn parse(cmd: Command, args: List[Str], env: Env) -> Parsed ! CliErr uses env
pub fn parse_or_exit(cmd: Command, env: Env, stdio: Stdio, proc: Proc) -> Parsed
    uses (env, stdio, proc)
pub fn help(cmd: Command, path: Str = "") -> Str     // path: "remote add"; faults if unknown
pub fn completion(cmd: Command, shell: Str) -> Str ! CliErr   // 14.5

open enum CliErr {
  Help(text: Str)               // -h or --help: the selected command's help
  Version(text: Str)            // --version: "name version"
  Usage(msg: Str, usage: Str)   // a mistake in the arguments
}
fn (e: CliErr) display() -> Str  // the text of Help and Version, the msg of Usage
fn (e: CliErr) exit_code() -> Int // 0 for Help and Version, 2 for Usage
```

`args` are the arguments without the program's name (`Env.args`).
`parse_or_exit(cmd, env, stdio, proc)` parses `env.args()`; on `Help` or
`Version` it prints the text to standard output and exits with status 0,
on `Usage` it prints `error: <msg>`, an empty line, and `usage` to
standard error and exits with status 2 (the convention of Unix tools
for a usage error):

```
fn main(os: Os) ! {
  let p = cli.parse_or_exit(app(), os.env, os.stdio, os.proc)
  match p.command() {
    "add" => add(p.arg("name"), p.int("count"), p.bool("verbose"))?
    "remove" => remove(p.rest("names"))?
    _ => {}
  }
}
```

Rules, in order:

- `--name value`, `--name=value`, `-n value`, `-nvalue`, `-n=value`. A
  bool flag takes no separate value: `--verbose`, `-v`, or
  `--verbose=true|false|1|0` (only those four; Go's flag also takes `t`,
  `T`, `TRUE`, `F` and the like). An int flag's value is `Int.parse`:
  decimal with an optional sign (`-5`, `+5`), no `0x`, `0o`, `0b` or `_`
  (Go's flag takes `0x23` and `0o7`). Short bool flags combine (`-vq`); a short
  flag that takes a value ends the cluster (`-vn5`). A value may start
  with `-` (`--name -x`).
- A long flag name is lowercase letters, digits and `-`, not first
  (`dry-run`, `v2`); a short name is one letter or digit, either case; a
  command name is letters, digits, `.`, `_` and `-`, not first. Any other
  name faults when the command is parsed (owner, ask #672: Go's flag
  allows any name). The bool, int and name rules are kept by design
  (ADR 0160). Given twice, the last value wins, except for a
  `strs_flag`, which collects every value in order.
- `--` ends the flags: every later argument is positional. `-` alone is
  positional.
- `single_dash_long: true` (decision 0547; for ports of Go tools, whose
  users write `-icon=x.ico -64`) also reads `-name`, `-name=value` and
  `-name value` as the `--` forms when `name` is a declared long flag of
  the path (or `help`, or `version` when the root has one); otherwise the
  argument is a short cluster as above, and a word of more than one
  letter that is neither is `unknown flag -name` (with a did you mean of
  `-` form). It applies to the command that sets it and every
  subcommand under it. Under it, a long flag whose name also reads as a
  cluster of the path's short flags (`--output` beside `-o` taking a
  value, `--vq` beside bool `-v` and `-q`) is a declaration fault, except
  a one letter long flag whose short is that letter. Flags still come
  before or after positional arguments (Go's flag package stops at the
  first one; see `stop_at_positional`). Help text keeps the `--` forms.
- `stop_at_positional: true` (decision 0556; Go's flag package): the
  first positional argument (a lone `-` included) ends the flags, so it
  and every later argument are positional as written, `-64` included. A
  `--` before it ends the flags and is dropped; one after it is an
  argument. It applies to the command that sets it and every subcommand
  under it (a subcommand's name is not a positional), and `--help` says
  so under the usage line. Independent of `single_dash_long`.
- Flags may come before or after positional arguments. A subcommand is
  selected by the first positional argument of a command with
  subcommands; after it, the flags of every command on the path are
  accepted, those of the subcommand only after its name.
- `-h` or `--help` anywhere before `--` returns `Help` with the help of
  the command selected so far; `--version` (when the root has a version)
  returns `Version`.
- After the arguments: a command with subcommands and none selected is
  `missing command (one of a, b)`; then each flag of the path, in
  declaration order (root first), not given takes its variable, and a
  `required` one still missing is `missing required flag --name`; then
  positional arguments are assigned in order (`missing argument <name>`,
  also for a `rest` with fewer than `min`; `unexpected argument "x"` for
  one too many).
- Usage messages: `unknown flag --nmae (did you mean --name?)`,
  `unknown flag -x`, `unknown command "ad" (did you mean add?)`, `flag
  --count needs a value`, `invalid value "two" for --count: expected an
  integer` (`true or false`, `a duration such as 30s or 1m30s`, `one of
  text, json`), with ` (from $VAR)` before the colon for a value read
  from a variable. A suggestion is the closest name within two edits
  (fewer than the length of the word), the first declared on a tie.
- `usage` is `Usage: <path> [flags] <args>` (`<command>` for a command
  with subcommands), an empty line, and `Run '<path> --help' for more
  information.`

### 14.3 Reading the result

```
struct Parsed {}
fn (p: Parsed) command() -> Str          // the subcommand path, "" for the root ("remote add")
fn (p: Parsed) bool(name: Str) -> Bool
fn (p: Parsed) str(name: Str) -> Str     // also choice flags; the value, else the default
fn (p: Parsed) str_opt(name: Str) -> Str?
fn (p: Parsed) int(name: Str) -> Int     // also int_opt
fn (p: Parsed) duration(name: Str) -> Duration   // also duration_opt
fn (p: Parsed) float(name: Str) -> Float // also float_opt
fn (p: Parsed) strs(name: Str) -> List[Str]
fn (p: Parsed) is_set(name: Str) -> Bool // given on the command line or in its variable
fn (p: Parsed) arg(name: Str) -> Str     // a required positional argument
fn (p: Parsed) arg_opt(name: Str) -> Str?
fn (p: Parsed) rest(name: Str) -> List[Str]
```

- Flags are named without dashes. `_opt` accessors are `None` when the
  flag was not given (on the command line or in its variable); the plain
  ones return the default.
- A flag or argument of a command that was not selected reads as not
  given (its default, `None`, `[]`, `false`), so a program may read every
  flag up front; `arg` of one faults (it has no value to return).
- Reading a name that no command declares, or with the accessor of
  another type, is a fault naming the right accessor: `cli: --limit is
  declared by int_flag, so read it with int or int_opt`.

### 14.4 Help text

`help(cmd, path)` and `Help` give the same text: the command's help line
and an empty line (when it has one), the usage line, then sections
`Commands:`, `Arguments:`, `Flags:` (the command's flags, then `-h,
--help` and, when the root has a version, `--version`), and `Global
flags:` (the flags of the commands above), each row indented two spaces
and every description starting in one column, two spaces after the
widest left side. A flag's left side is `-n, --name <value>` (indented four
spaces, `--name <value>`, without a short name; no `<value>` for a bool flag), where value
is the `value` argument, `int`, `duration`, or the choices joined with
`|`. Its description is followed by `[default: x]` (when not empty or
zero), `[env: VAR]`, `[required]`, and `[repeatable]` as they apply.
No trailing newline.

```text
Manages widgets.

Usage: tool [flags] <command>

Commands:
  add                  Adds widgets.
  remove               Removes widgets.

Flags:
  -v, --verbose        print more
      --config <path>  the configuration file [default: tool.toml] [env: TOOL_CONFIG]
  -h, --help           show this help
      --version        show the version
```


### 14.5 Shell completions and versions

`completion(cmd, shell)` (decision 0165) returns a completion script for
`"bash"`, `"zsh"`, or `"fish"`, made from the declaration alone: the
program does not run while the user completes. Another shell is
`Usage("unknown shell \"x\" (one of bash, zsh, fish)", usage)`. A tool
offers it as a subcommand:

```
fn app() -> cli.Command {
  cli.command("tool", "Manages widgets.",
    commands: [
      cli.command("completion", "Prints a shell completion script.", args: [cli.arg("shell", "bash, zsh, or fish")]),
    ],
    version: VERSION)
}

fn main(os: Os) ! {
  let p = cli.parse_or_exit(app(), os.env, os.stdio, os.proc)
  if p.command() == "completion" {
    os.stdio.print(cli.completion(app(), p.arg("shell"))?)
  }
}
```

Users install it with `source <(tool completion bash)`, `tool completion
zsh > "${fpath[1]}/_tool"`, or `tool completion fish >
~/.config/fish/completions/tool.fish`. The scripts complete subcommand
names at each level, the flags accepted there (those of the commands
above included) with `-h`, `--help`, and `--version`, the values of
`choice_flag`s after their flag, and files after other flags that take a
value and where a command takes positional arguments (zsh and fish
describe each word with its help line). The text is fixed by the
implementation and the same on every backend; command names are letters,
digits, `.`, `_`, and `-`, so no quoting can break it.

A command's `version` usually comes from a constant stamped by the build:
`const VERSION: Str = "dev"` in the main module and `xo build --stamp
VERSION=1.4.0` (toolchain 10.1, decision 0165) make `tool --version` print
`tool 1.4.0`.
---

## 15. std/term

Status: implemented on every backend (decision 0162, 2026-10-11).

Colors for terminal output that follow the user's settings. Whether a
stream is a terminal, its width, and input without echo are `Stdio`
methods (3.6).

```
struct Painter { on: Bool, level: ColorLevel = ColorLevel.TrueColor }  // wraps text in ANSI styles when on

pub fn color_enabled(out: Stdio, env: Env) -> Bool uses (stdio, env)
pub fn painter(out: Stdio, env: Env) -> Painter uses (stdio, env)
fn (p: Painter) bold(s: Str) -> Str   // also dim, underline, red, green, yellow, blue, magenta, cyan, gray
pub fn strip(s: Str) -> Str           // s without ANSI escape sequences

enum Align { Left, Right, Center }
pub fn cells(s: Str, ambiguous_wide: Bool = false) -> Int
pub fn clip(s: Str, cols: Int, tail: Str = "…", ambiguous_wide: Bool = false) -> Str
pub fn pad(s: Str, cols: Int, align: Align = Align.Left, ambiguous_wide: Bool = false) -> Str
```

- `color_enabled`: `NO_COLOR` set and not empty is off (no-color.org);
  else `FORCE_COLOR` or `CLICOLOR_FORCE` set, not empty, and not `0` is
  on; else `TERM=dumb` is off; else on when standard output is a
  terminal. The variables are read through `env`, so an attenuated `Env`
  that does not list them reads as unset.
- A painter's methods return `s` unchanged when `on` is false or `s` is
  empty, else `ESC [ code m`, `s`, `ESC [ 0 m` with code 1 bold, 2 dim, 4
  underline, 31 red, 32 green, 33 yellow, 34 blue, 35 magenta, 36 cyan,
  90 gray. `Painter{on: false}` and `Painter{on: true}` are for tests.
- `strip` removes CSI sequences (`ESC [`, parameters, one final byte in
  `@` to `~`) and any other `ESC x` pair; text whose stripping would cut a
  UTF-8 sequence is returned unchanged.
- `cells`, `clip` and `pad` (2026-12-11, decision 0811 stage 2) measure
  text in terminal columns, as Go programs do with rivo/uniseg's
  StringWidth: the escapes `strip` removes count nothing, and each
  grapheme cluster counts `grapheme.cluster_width`'s 0, 1 or 2 (101).
  `ambiguous_wide` counts East Asian Ambiguous runes (Greek, Cyrillic,
  box drawing, `…`) as 2, as terminals in CJK locales show them. `clip`
  returns `s` when it fits, else cuts between clusters (never inside an
  accent, flag or emoji sequence), keeps every escape so a style still
  closes, ends with `tail`, and takes exactly `cols` columns: a wide
  cluster that would straddle the edge becomes a space. A tail wider than
  `cols` is left out; `cols` at or under 0 gives `""`. `pad` adds spaces
  to `cols` columns (Center puts the odd one on the right) and returns
  `s` when it is already as wide.

```
fn report(out: Stdio, env: Env, failed: Int) uses (stdio, env) {
  let p = term.painter(out, env)
  if failed > 0 {
    out.println(p.red("${failed} failed"))
  } else {
    out.println(p.green("ok"))
  }
}
```

### 15.1 The line editor

Status: implemented on every backend (decision 0684, 2026-11-16):
golang.org/x/term v0.48.0's Terminal, ported from terminal.go; the same
lines and the same bytes written as Go's on terminal_test.go's
keyPressTests, renderTests, TestCRLF, password and SetSize cases at
several read sizes and on 400 seeded random sessions
(`internal/stdtest/testdata/corpus/term`, `go run ./scripts/stdcorpus
term`).

```
struct Port[fx: Effects] {}       // a Terminal's input and output
pub fn func_port[fx: Effects](read: fn(Int) -> Bytes? ! Str uses fx, write: fn(Bytes) -> () ! Str uses fx) -> Port[fx]
pub fn stdio_port(io: Stdio) -> Port[stdio]
pub fn conn_port(c: Conn) -> Port[net.dial]

struct Terminal[fx: Effects] {}   // a handle: copies share it
struct Line { text: Str, pasted: Bool }
enum TermErr { Eof, Io(msg: Str) }
interface History { fn add(self, entry: Str); fn len(self) -> Int; fn at(self, i: Int) -> Str }
struct EscapeCodes { black, red, green, yellow, blue, magenta, cyan, white, reset: Bytes }
pub const KEY_UNKNOWN: Int = 55296

pub fn new_terminal[fx: Effects](port: Port[fx], prompt: Str) -> Terminal[fx]
fn (t: Terminal[fx]) read_line() -> Line ! TermErr uses fx
fn (t: Terminal[fx]) read_password(prompt: Str) -> Line ! TermErr uses fx
fn (t: Terminal[fx]) write(data: Bytes) -> () ! TermErr uses fx
fn (t: Terminal[fx]) set_prompt(prompt: Str)
fn (t: Terminal[fx]) set_size(width: Int, height: Int) -> () ! TermErr uses fx
fn (t: Terminal[fx]) set_bracketed_paste(on: Bool) -> () ! TermErr uses fx
fn (t: Terminal[fx]) set_history(h: History)
fn (t: Terminal[fx]) set_autocomplete(f: (fn(Str, Int, Int) -> (Str, Int)?)?)
fn (t: Terminal[fx]) escape() -> EscapeCodes
pub fn ring_history(cap: Int = 100) -> History
pub fn vt100() -> EscapeCodes
```

- A Port's `read(max)` returns at most `max` bytes, `None` at the end of
  input; `write` writes every byte. `stdio_port` reads standard input
  as typed only after `Stdio.raw_input(true)` (Go's MakeRaw).
- `read_line` writes the prompt when the cursor is at the start, echoes
  and edits as Go's Terminal: Left and Right (and Ctrl-B, Ctrl-F), Home
  and End (Ctrl-A, Ctrl-E), Alt-Left and Alt-Right by word, Backspace,
  Delete and Ctrl-D in a line, Ctrl-U (to the start), Ctrl-K (to the
  end), Ctrl-W (a word back), Ctrl-T (transpose), Ctrl-L (clear the
  screen), Up and Down (and Ctrl-P, Ctrl-N) through the history; typed
  keys stop at 4,096 code points (a paste does not), and a line wider
  than the terminal wraps.
  Enter (CR, LF, or CR LF in one read) ends the line. `Eof` at the end of
  input, on Ctrl-C, and on Ctrl-D with the line empty (Go's io.EOF; as
  in Go, Ctrl-C and Ctrl-D leave the input they arrived in to be read
  again by the next call).
- With bracketed paste on (`set_bracketed_paste(true)` sends
  `ESC [ ? 2004 h`), pasted text is taken as typed, control characters
  included, and `Line.pasted` is Go's ErrPasteIndicator: the whole line
  arrived inside one paste.
- `read_password` reads with the prompt given, no echo, no history and
  no autocomplete, then restores the prompt. `write` (safe from another
  task while a read waits) erases the prompt and line, writes `data` with
  each LF as CR LF, and writes them again. `set_size` repaints a line in
  progress when the width changes, as Go's SetSize; a width of 0 is 1.
- The autocomplete function gets the line, the cursor's byte offset and
  each key the editor does not handle itself (a code point, Tab
  included, or `KEY_UNKNOWN` for an unknown escape sequence); `Some((line,
  offset))` replaces the line. It and a History run with the terminal
  locked, so they must not call the Terminal (Go releases its lock for
  them).
- A Port write that fails returns `Io` and keeps the editor's state
  where Go's does.
- The editor reads keys with `decode_key` (15.2; task #2230) and keeps
  x/term's handling of the escape sequences it does not know: such a
  sequence ends at its first letter or `~` (`ESC O A` is an unknown key,
  then the text `A`).

### 15.2 Key events

Status: implemented on every backend (decision 0822 stage 1, task
#2230, 2026-12-14). The tables follow gdamore/tcell v2.13.10's input.go
and charmbracelet/x/input v0.3.7; their test vectors are ported.

```
pub struct Mods { pub shift: Bool, pub alt: Bool, pub ctrl: Bool }   // each false by default
pub enum MouseButton { None, Left, Middle, Right }
pub enum MouseAction { Press, Release, Drag, Move, WheelUp, WheelDown, WheelLeft, WheelRight }
pub struct MouseEvent { pub button: MouseButton, pub action: MouseAction, pub row: Int, pub col: Int, pub mods: Mods }
pub enum Key {
  Rune(r: Rune, mods: Mods), Enter(mods: Mods), Tab(mods: Mods), Backspace(mods: Mods), Escape,
  Up(mods: Mods), Down(mods: Mods), Left(mods: Mods), Right(mods: Mods),
  Home(mods: Mods), End(mods: Mods), PageUp(mods: Mods), PageDown(mods: Mods),
  Insert(mods: Mods), Delete(mods: Mods), F(n: Int, mods: Mods),
  Paste(text: Str), Mouse(m: MouseEvent), Focus(gained: Bool), Unknown(seq: Bytes)
}
pub fn decode_key(b: Bytes, at: Int) -> (Key, Int)?
struct KeyReader {}
pub fn key_reader(io: Stdio, esc_wait: Duration = Duration.from_millis(50)) -> KeyReader
fn (var r: KeyReader) next(clock: Clock) -> Key? ! IoErr uses (stdio, clock)
```

- `decode_key(b, at)` is the event at `b[at..]` and where the next one
  starts; `None` when nothing is there or only the start of one (a lone
  Esc, a CSI without its final byte, a rune cut short, a paste without
  its end). It is pure over `Bytes`, for any byte source.
- Text is `Rune`; the C0 controls are ctrl keys (Ctrl-A is
  `Rune('a', ctrl)`, NUL is Ctrl-Space, 28 to 31 are Ctrl-\ ] ^ _), CR is
  `Enter`, Tab `Tab`, 127 `Backspace` and 8 `Backspace` with ctrl. An Esc
  before a key adds Alt to it (`ESC a`, `ESC ESC [A`).
- CSI and SS3: the cursor keys, Home and End with xterm's modifier
  parameter (`ESC [1;5A` is ctrl-Up; shift 1, alt 2, ctrl 4 plus 1; the
  Meta bit is dropped), `ESC [Z` shift-Tab, `ESC [n~` for Home, Insert,
  Delete, End, PageUp, PageDown and F1 to F20 with a modifier, rxvt's
  `ESC [n^` (ctrl) and `ESC [n@` (ctrl shift), SS3 and `ESC [1;mP` to
  `S` for F1 to F4 (a bare `ESC [R` is a cursor report's shape:
  Unknown), xterm's modifyOtherKeys `ESC [27;m;code~`.
- `ESC [200~ ... ESC [201~` is one `Paste`; `ESC [I` and `ESC [O` are
  `Focus`; `ESC [< b;x;y M` (or `m`, a release) is `Mouse`, with `row`
  and `col` from 0. X10 mouse reports, kitty's `CSI ... u` forms (decision
  0822: later), private markers and a CSI over 64 bytes are `Unknown`, as
  is a byte that is not UTF-8. An Esc inside a CSI ends it (Unknown) and
  starts a new sequence (ECMA-48 5.3.1).
- `KeyReader.next` reads `io` (in raw mode) until a whole event is
  buffered. With the start of a sequence buffered it reads with a
  deadline `esc_wait` away (`Stdio.set_read_deadline`, cleared after);
  when it passes, or the input ends, the bytes decode as they stand: a
  lone Esc is `Escape`, `ESC [` alone is Alt-`[`. A paste waits for its
  end. `None` at the end of input with nothing buffered.


### 15.3 Screen control and color

Status: implemented on every backend (decision 0822 stage 2, task #2231,
2026-12-14). xterm's ctlseqs; the 256 color conversion is xterm's cube
and gray ramp as charmbracelet/x/ansi and termenv convert.

```
pub fn move_to(row: Int, col: Int) -> Bytes      // 1-based, CSI row;col H
pub fn move(rows: Int, cols: Int) -> Bytes       // CSI A/B/C/D; negative is up or left, 0 nothing
pub fn clear_screen() -> Bytes                   // CSI 2J then CSI H
pub fn clear_line() -> Bytes                     // CSI 2K
pub fn clear_to_end() -> Bytes                   // CSI 0J
pub fn alt_screen(on: Bool) -> Bytes             // CSI ?1049h / l
pub fn cursor_visible(on: Bool) -> Bytes         // CSI ?25h / l
pub fn scroll_region(top: Int, bottom: Int) -> Bytes   // CSI top;bottom r; 0, 0 is CSI r
pub enum Color { Default, Ansi(n: Int), Indexed(n: Int), Rgb(r: Int, g: Int, b: Int) }
pub struct Style { pub fg: Color, pub bg: Color, pub bold: Bool, pub dim: Bool, pub italic: Bool,
                   pub underline: Bool, pub reverse: Bool, pub strike: Bool }   // Default and false by default
pub enum ColorLevel { None, Basic, Indexed, TrueColor }
pub fn color_level(out: Stdio, env: Env) -> ColorLevel uses (stdio, env)
fn (s: Style) sgr(level: ColorLevel) -> Bytes
fn (p: Painter) fg(c: Color, s: Str) -> Str
fn (p: Painter) bg(c: Color, s: Str) -> Str
fn (p: Painter) style(st: Style, s: Str) -> Str
```

- `color_level`: None when NO_COLOR is set and not empty, TERM is dumb,
  or standard output is not a terminal; FORCE_COLOR or CLICOLOR_FORCE
  (set, not empty, not "0") color a non-terminal, and FORCE_COLOR=2 is at
  least Indexed, 3 TrueColor (chalk's levels). Otherwise COLORTERM
  truecolor or 24bit is TrueColor, a TERM ending in `-256color` Indexed,
  anything else Basic.
- `sgr` sets the style from a reset (`CSI 0;...m`): bold 1, dim 2,
  italic 3, underline 4, reverse 7, strike 9, then the colors. A color the
  level lacks is downgraded: Rgb to the nearest of the cube (16 to 231)
  or the gray ramp (232 to 255), Indexed or Rgb to the nearest of the 16
  (xterm's colors, squared distance); None drops the colors and keeps
  the attributes (no-color.org asks only for no color). Ansi 0 to 7 is
  30 to 37 (40 to 47 behind), 8 to 15 is 90 to 97 (100 to 107); values
  out of range are clamped.
- `painter` sets `level` from `color_level`; `fg`, `bg` and `style` wrap
  `s` in the style and a reset (`CSI 0m`), and return `s` unchanged when
  the painter is off or `s` is empty.


### 15.4 The cell buffer

Status: implemented on every backend (decision 0822 stage 2, owner pick
6b, task #2231, 2026-12-14): tcell's Screen in shape, as bytes for the
program to write.

```
pub struct Cell { pub text: Str = " ", pub style: Style = Style{} }
struct Screen {}
pub fn new_screen(rows: Int, cols: Int) -> Screen
fn (s: Screen) rows() -> Int
fn (s: Screen) cols() -> Int
fn (s: Screen) cell(row: Int, col: Int) -> Cell
fn (var s: Screen) put(row: Int, col: Int, text: Str, style: Style) -> Int
fn (var s: Screen) fill(top: Int, left: Int, bottom: Int, right: Int, text: Str, style: Style)
fn (var s: Screen) clear()
fn (var s: Screen) resize(rows: Int, cols: Int)
fn (var s: Screen) invalidate()
fn (var s: Screen) set_cursor(at: (Int, Int)?)
fn (var s: Screen) render(level: ColorLevel) -> Bytes
```

- Rows and columns count from 0. A cell holds one grapheme cluster
  (std/grapheme); a wide one (2 columns) also takes the next cell, which
  holds `""`. Writing over either half of a wide cluster blanks the
  other. `put` writes text cluster by cluster, drops controls and
  clusters of width 0, stops at the right edge (a wide cluster that does
  not fit is not drawn) and returns the columns taken.
- `render` returns what brings the terminal from the last render to the
  cells now, in one `Bytes` for one write: the cursor hidden while
  drawing; the whole screen (`CSI 0m`, `CSI 2J`, every cell) the first
  time and after `resize` or `invalidate`; otherwise only the changed
  cells, with a cursor move only where a run of them starts and an SGR
  (`Style.sgr(level)`) only where the style changes; then `CSI 0m`, and
  the cursor moved to `set_cursor`'s cell and shown, or left hidden with
  `None`.
- `resize` keeps the cells that fit (a wide cluster cut at the new edge
  becomes a space) and redraws in full; a size below 1 is 1. Call it on
  `Signal.WindowChange` with `Stdio.size`.

### 15.5 Mouse, focus and suspend

Status: implemented on every backend (decision 0822 stage 3, task
#2232, 2026-12-14).

```
enum MouseMode { Off, Clicks, Drag, Motion }
fn mouse(io: Stdio, mode: MouseMode, focus: Bool = false) -> Bool uses stdio
fn suspend(io: Stdio, proc: Proc) -> () ! ProcErr uses (stdio, proc)
```

- `mouse` is `Stdio.mouse_mode` with names: Clicks is mode 1000, Drag
  1002, Motion 1003, always in SGR's encoding; `decode_key` returns the
  reports as `Key.Mouse` and focus changes as `Key.Focus`. The runtime
  turns them off on every way out.
- `suspend` stops the program as Ctrl-Z would in cooked mode (raw input
  reads Ctrl-Z as the byte 26, so the program calls it): the terminal is
  restored (`Stdio.pause_modes(true)`), the process sends itself SIGSTOP,
  and when a shell's `fg` continues it the modes come back before it
  returns, so the program redraws next. Windows has no stop: the
  `ProcErr` is returned with the modes back.
- `Signal.TerminalStop` (SIGTSTP) and `Signal.Continue` (SIGCONT), for
  `Proc.notify`: a program subscribed to TerminalStop is not stopped by
  Ctrl-Z in cooked mode or `kill -TSTP`, and can call `suspend` itself;
  Continue arrives after any stop ends. Windows has neither.

---

### 15.6 std/term/vt (decisions 0827, 0828)

Status: implemented (decision 0827 accepted 2026-12-16; API task #2324,
port task #2323; amended by 0828, task #2333). A terminal emulator: a port
of `github.com/charmbracelet/x/vt` v0.1.0 (MIT; THIRD_PARTY_NOTICES),
matched byte for byte to that library's output on six recorded programs
(std/term/testdata/term_vt/), its differences from xterm included except
where decision 0828 says otherwise. The library's Go tests are ported to
std/term/vt_test.xo.

```
pub fn new(rows: Int, cols: Int) -> Emulator           // DEFAULT_SCROLLBACK lines of scrollback
fn (var e: Emulator) write(b: Bytes)                    // the program's output; sequences may split across calls
fn (var e: Emulator) replies() -> Bytes                 // replies and sent input since the last call; the caller drains it
fn (var e: Emulator) set_events(on: Bool)               // record events (default off); on keeps every one until events() drains
fn (var e: Emulator) events() -> List[Event]            // bell, title, alternate screen, modes, colors, in order
fn (var e: Emulator) resize(rows: Int, cols: Int)       // no reflow
fn (e: Emulator) rows() -> Int
fn (e: Emulator) cols() -> Int
fn (e: Emulator) text() -> Str                          // trailing spaces and empty lines dropped
fn (e: Emulator) render() -> Str                        // with SGR and OSC 8
fn (e: Emulator) cell(row: Int, col: Int) -> Cell?      // from 0
fn (e: Emulator) cursor() -> Cursor
fn (e: Emulator) alt_screen() -> Bool
fn (e: Emulator) title() -> Str
fn (var e: Emulator) set_scrollback(lines: Int)
fn (e: Emulator) scrollback_len() -> Int
fn (e: Emulator) scrollback_text(i: Int) -> Str         // i from 0, the oldest
fn (e: Emulator) scrollback_render(i: Int) -> Str
fn (e: Emulator) scrollback_cell(i: Int, col: Int) -> Cell?   // past a line's end: the blank width-1 cell
fn (e: Emulator) scrollback_texts(from: Int, to: Int) -> List[Str]   // [from, to), clamped
fn (var e: Emulator) clear_scrollback()
fn (var e: Emulator) send(k: term.Key)                  // encoded as the terminal's modes ask, into replies
fn (var e: Emulator) send_text(text: Str)
fn (var e: Emulator) set_default_colors(fg: term.Color, bg: term.Color, cursor: term.Color)
fn (var e: Emulator) set_palette(n: Int, c: term.Color)
fn (e: Emulator) draw(s: term.Screen, top: Int, left: Int) -> term.Screen
pub const DEFAULT_SCROLLBACK: Int = 10000

struct Cell { text: Str = " ", width: Int = 1, style: CellStyle, link: Link }
struct CellStyle { fg, bg, underline_color: term.Color, underline: Underline, bold, dim, italic,
                   blink, rapid_blink, reverse, conceal, strike: Bool }
fn (s: CellStyle) term_style() -> term.Style
enum Underline { None, Single, Double, Curly, Dotted, Dashed }
struct Link { url: Str, params: Str }
struct Cursor { row: Int, col: Int, hidden: Bool, shape: CursorShape, blink: Bool }
enum CursorShape { Block, Underline, Bar }
enum Event { Bell, Title(text: Str), IconName(text: Str), WorkingDirectory(url: Str), AltScreen(on: Bool),
             CursorVisible(on: Bool), CursorShape(shape: CursorShape, blink: Bool),
             ForegroundColor(c: term.Color?), BackgroundColor(c: term.Color?), CursorColor(c: term.Color?),
             Mode(n: Int, private: Bool, on: Bool) }
```

- Positions are (row, col) from 0, rows first as `term.new_screen`.
- A wide character's cell has width 2; the cell after it width 0 and
  empty text.
- `Emulator` is a value that one task owns.
- `events` returns what the program asked of the terminal in order: vt's
  callbacks as values. Recording is off by default: nothing is queued until
  `set_events(true)`, then every event is kept until `events()` drains it
  (decision 0828). A color event carries the new color (the default on a
  reset, OSC 110, 111, 112); a Mode event's private is a DEC (`?`) mode. A
  caller that turns events on drains them; the queue is not capped.
- `replies` returns what the terminal sent to the program: replies to
  queries and `send`/`send_text` input interleaved; the caller drains it
  (vt's blocking Read is the back pressure; the queue is not capped).
- `send` encodes a `term.Key` as the terminal's modes ask, into the
  `replies` queue: application cursor keys (?1), application keypad (?66),
  bracketed paste (?2004), focus events (?1004) and mouse tracking (?9,
  ?1000, ?1001, ?1002, ?1003) in X10 or SGR (?1006) encoding. It is
  `decode_key`'s inverse; a key the modes do not report sends nothing.
- `set_default_colors` sets the colors OSC 10, 11 and 12 queries answer
  and 110, 111 and 112 reset to. `set_palette` sets palette entry 0 to 255,
  which OSC 4 queries answer and sets; `CellStyle.term_style` is the closest
  `term.Style` for drawing on a `term.Screen`, which `draw` paints into.
- OSC and DCS strings decode UTF-8 as xterm does (decision 0828): a 0x9c
  byte that continues a UTF-8 sequence is text, not ST; a 0x9c outside a
  sequence still ends the string. vt v0.1.0 ends the string at the 0x9c.
- The port's two deliberate divergences from vt v0.1.0: that 0x9c rule,
  and OSC 4, which vt v0.1.0 does not handle (no reply, no palette
  change): the port answers an OSC 4 query as xterm does
  (`ESC ] 4 ; N ; rgb:RRRR/GGGG/BBBB`, ending in BEL as vt's own OSC 10,
  11 and 12 answers do) and an OSC 4 color sets the entry.
- SO and SI are ignored, as in vt v0.1.0 (it never registers the C0 codes).
  Where vt v0.1.0 panics on terminal input (after DECSTBM with a bottom past
  the screen and a resize; TBC or HTS at a cursor that DECRC or leaving
  the alternate screen put past the width after a resize), the port
  returns a screen and does not fault (decision 0828). An OSC command
  number or CSI parameter of more digits than an Int holds wraps, as vt's
  Go int does.
- Grapheme clusters and their widths are vt's: x/ansi splits clusters with
  uax29 (Unicode 17.0.0) and measures them with displaywidth, which the
  module ports privately (not `std/grapheme`'s uniseg, Unicode 15.0.0). A write
  flushes the pending grapheme cluster when the write ends, as vt's Write
  does. The oracle captures live below the test file
  (std/term/testdata/term_vt/) as `embed` requires, and compare cells'
  widths, links with their params, and the events as well as text, render,
  scrollback and replies.

## 16. std/csv

Status: implemented on every backend (decision 0164, 2026-10-11; Go
parity decision 0298, 2026-10-21): the Go backend runs Go's encoding/csv
(`std/rt/csv.go`), the native backends port it (`std/native/csv.xo`);
Go's records, errors, and positions, and Go's Writer's text, on Go's
reader_test.go and writer_test.go inputs, on the 2,661 texts and 400 row
sets of the module test the corpus replaced, and on seeded random ones
(`internal/stdtest/testdata/corpus/csv`, generated by `go run
./scripts/stdcorpus csv`).

```
struct CsvErr { start_line: Int, line: Int, column: Int, msg: Str }   // Go's ParseError

pub fn parse(text: Str, sep: Rune = ',', comment: Rune = '\0', fields: Int = -1,
             lazy_quotes: Bool = false, trim_leading_space: Bool = false) -> List[List[Str]] ! CsvErr
pub fn parse_maps(text: Str, sep: Rune = ',', comment: Rune = '\0', lazy_quotes: Bool = false,
                  trim_leading_space: Bool = false) -> List[Map[Str, Str]] ! CsvErr
pub fn parse_bytes(data: Bytes, sep: Rune = ',', comment: Rune = '\0', fields: Int = -1,
                   lazy_quotes: Bool = false, trim_leading_space: Bool = false) -> List[List[Bytes]] ! CsvErr
pub fn format(rows: List[List[Str]], sep: Rune = ',', crlf: Bool = false) -> Str
pub fn valid_sep(r: Rune) -> Bool           // a usable `sep`: Go's validDelim
struct Reader {}                            // records read from a File as they are asked for
pub fn reader(f: File, sep: Rune = ',', comment: Rune = '\0', fields: Int = -1,
              lazy_quotes: Bool = false, trim_leading_space: Bool = false) -> Reader
pub fn (var r: Reader) read() -> List[Str]? ! CsvErr uses fs.read   // None at the end of the file
pub fn (var r: Reader) read_bytes() -> List[Bytes]? ! CsvErr uses fs.read   // fields as the file's bytes
pub fn (r: Reader) field_pos(i: Int) -> (Int, Int)   // FieldPos: line, 1-based byte column
pub fn (r: Reader) input_offset() -> Int             // InputOffset: bytes of the file read
pub fn valid_comment(r: Rune) -> Bool       // a usable `comment`, `'\0'` (none) included
```

- `csv.reader(file)` is Go's csv.NewReader(file) and `read()` its Read:
  the file is read in 64 KiB chunks as records are asked for (so a file
  larger than memory can be walked), a quoted field may hold line breaks,
  and records, errors and their line and column are `parse`'s on the same
  text. A failure of the file is a CsvErr with `line` 0 and the file's
  error text as `msg`. The options are `parse`'s. `field_pos(i)` is
  FieldPos: where field `i` of the last record read starts (the opening
  quote of a quoted field, the first line of a field spanning lines); it
  faults on an `i` outside the record. `input_offset()` is InputOffset:
  the byte offset of the end of the last record read, counting skipped
  lines and `\r\n` as two bytes (2026-11-15).
- `parse_bytes(data)` and `Reader.read_bytes()` read as `parse` and
  `read` do, each field the bytes the input holds: a byte that is not
  UTF-8 is kept, as Go's csv.Reader keeps it, where the Str fields of
  `parse` and `read` have U+FFFD for it (decision 0259, which names a
  Bytes API as the way to exact bytes; task #1280, 2026-12-04). `read`
  and `read_bytes` calls may be mixed on one Reader.
- Go's csv.Reader: `sep` is Comma, `comment` Comment (`'\0'` for none:
  lines starting with it are skipped), `fields` FieldsPerRecord (-1 any
  number, the default here where Go's is 0; 0 the first record's; N
  exactly N), `lazy_quotes` LazyQuotes, `trim_leading_space`
  TrimLeadingSpace. RFC 4180 quoting; `\r\n` reads as `\n`; empty lines
  are skipped; a final `\r` ends the text as `\n` would.
- Errors are Go's ParseError: `msg` is `bare " in non-quoted-field`,
  `extraneous or missing " in quoted-field`, or `wrong number of
  fields`; line and column (1-based, bytes) are Go's; `display` is Go's
  Error() text: `parse error on line 1, column 5: ...`, `record on line
  2; parse error on line 3, column 1: ...`, `record on line 4: wrong
  number of fields`.
- `parse_maps` reads the first record as the header and makes a map per
  later record; every record must have the header's number of fields
  (FieldsPerRecord 0).
- `format` is Go's csv.Writer (`crlf`: UseCRLF): a field is quoted when it
  holds `sep`, a quote, `\r` or `\n`, starts with a space (Unicode), or
  is `\.`; quotes double. One difference: the only, empty field of a
  record is written `""` (Go writes an empty line, which reads back as no
  record), so `parse(format(rows))` gives `rows` back.
- `sep` and `comment` must be valid delimiters (not `"`, `\r`, `\n` or
  U+FFFD; not `\0` for `sep`; and not each other): a fault
  `csv: invalid field or comment delimiter` otherwise, where Go returns
  `errInvalidDelim` (decision 0298's note, 2026-10-23). `valid_sep` and
  `valid_comment` are Go's validDelim, `valid_comment` counting `'\0'`
  (Go's zero value, no comment) as valid, so a program whose separator or
  comment comes from data checks them, and a non-zero comment against the
  separator, before `parse` or `format` faults.

---

## 17. std/regexp

Status: implemented on every backend (decision 0172: Go's regexp/syntax
parser, compiler, and Pike VM ported to Xo, the same matches and errors;
merged in `std/regexp.xo`, decisions 0588 and 0597 part 2). `must` and
the case folding table are its native part (`std/native/regexp_native.xo`,
their Go backend twins in `std/rt/regexp.go`); since 2026-11-11 the Go
backend runs the Xo port too, not Go's `regexp` (decision 0164). Every Unicode class
Go's regexp knows (`\p{Greek}`, `\pN`, `\p{Lu}`, `\p{Assigned}`, the
category aliases such as `\p{Letter}`) is in native builds too, from
Go's tables (Unicode 15.0.0), looked up by name as Go 1.27 does: a
script with an underscore is found by any spelling (`\p{Old_Italic}`,
`\p{OldItalic}`, `\p{old italic}`), which Go 1.25 and 1.26 refused.

```
struct Regex {}                          // an immutable compiled value (not a handle, core 2.9)
struct RegexErr { pattern: Str, msg: Str }   // `invalid regexp "(a": missing closing ): ...`

pub fn compile(pattern: Str) -> Regex ! RegexErr
pub fn must(pattern: Str) -> Regex       // faults on a bad pattern
pub fn quote(text: Str) -> Str           // matches text literally
fn (r: Regex) pattern() -> Str
fn (r: Regex) is_match(s: Str) -> Bool
fn (r: Regex) find(s: Str) -> Str?
fn (r: Regex) find_index(s: Str) -> (Int, Int)?     // byte offsets
fn (r: Regex) find_all(s: Str) -> List[Str]
fn (r: Regex) captures(s: Str) -> List[Str?]?       // [whole match, group 1, ...]
fn (r: Regex) named(s: Str) -> Map[Str, Str]?       // (?P<name>...) groups that took part
fn (r: Regex) replace_all(s: Str, repl: Str) -> Str // $1, ${name}, $$ in repl
fn (r: Regex) replace_all_literal(s: Str, repl: Str) -> Str
fn (r: Regex) replace_all_with(s: Str, f: fn(Str) -> Str) -> Str   // Go's ReplaceAllStringFunc
fn (r: Regex) find_all_index(s: Str) -> List[(Int, Int)]           // Go's FindAllStringIndex
fn (r: Regex) captures_all(s: Str) -> List[List[Str?]]             // Go's FindAllStringSubmatch (None: a group that did not take part)
fn (r: Regex) captures_index(s: Str) -> List[(Int, Int)?]?         // Go's FindStringSubmatchIndex (None for its -1 pairs)
fn (r: Regex) captures_all_index(s: Str) -> List[List[(Int, Int)?]]   // Go's FindAllStringSubmatchIndex
fn (r: Regex) split(s: Str) -> List[Str]
```

The syntax and semantics are RE2's as Go implements them: leftmost
first matching, no backreferences or lookaround, and time linear in the
input, so a pattern or input from a user cannot make matching run away.
In `replace_all`, `$name` takes the longest name it can (`$1x` is group
`1x`); write `${1}x`. Raw strings keep backslashes: `r"\d+"`.

---

## 18. std/archive

Status: implemented on the Go backend (decision 0164, Go's
`compress/gzip`, `archive/tar`, `archive/zip`) and natively (decision
0172: those packages ported to Xo, the same bytes and errors, zip64
archives and PAX sparse tar files included since 2026-10-21).

```
enum EntryKind { File, Dir, Symlink, Hardlink }   // Go's tar.Typeflag for the kinds Xo holds
struct Entry {
  path: Str, data: Bytes, mode: Int, is_dir: Bool, modified: Time
  uid: Int = 0, gid: Int = 0, uname: Str = "", gname: Str = "", link: Str = ""
  kind: EntryKind = EntryKind.File, pax: Map[Str, Str] = {}
  comment: Str = "", extra: Bytes = b""
}
struct ArchiveErr { msg: Str }           // displays as `archive: msg`

pub fn file(path: Str, data: Bytes) -> Entry    // mode 0o644, modified at the Unix epoch
pub fn dir(path: Str) -> Entry                  // mode 0o755
pub fn gzip(data: Bytes) -> Bytes
pub fn gunzip(data: Bytes, max_size: Int = 1073741824) -> Bytes ! ArchiveErr   // more output is an error, found as it passes max_size
pub fn tar(entries: List[Entry]) -> Bytes ! ArchiveErr
pub fn untar(data: Bytes) -> List[Entry] ! ArchiveErr
enum ZipMethod { Deflate, Store }   // zip.Deflate, zip.Store (a directory is always stored)
pub fn zip(entries: List[Entry], comment: Str = "", method: ZipMethod = ZipMethod.Deflate, offset: Int = 0) -> Bytes ! ArchiveErr
pub fn unzip(data: Bytes, max_size: Int = 1073741824) -> List[Entry] ! ArchiveErr   // the files' declared sizes in all, checked first; a file stops past its own (Go's ErrFormat)
pub fn zip_reader(data: Bytes) -> ZipReader ! ArchiveErr   // decision 0479 step 3
fn (r: ZipReader) files() -> List[ZipFile]
fn (r: ZipReader) read(f: ZipFile) -> Bytes ! ArchiveErr
fn (r: ZipReader) comment() -> Str                  // Reader.Comment
pub fn tar_writer(f: File) -> TarWriter              // tar.Writer: add(e), create(path, size, mode, modified), write(data), flush(), close()
fn (var w: TarWriter) add_fs(src: Fs) -> () ! ArchiveErr uses fs   // Writer.AddFS
pub fn tar_reader(f: File) -> TarReader              // tar.Reader: next() -> TarFile?, read(max) -> Bytes?
struct TarFile { path: Str, size: Int, mode: Int, is_dir: Bool, modified: Time, uid: Int, gid: Int, uname: Str, gname: Str, link: Str, kind: EntryKind, pax: Map[Str, Str] }
fn (r: ZipReader) raw(f: ZipFile) -> Bytes ! ArchiveErr uses fs.read        // File.OpenRaw: the stored bytes
fn (r: ZipReader) data_offset(f: ZipFile) -> Int ! ArchiveErr uses fs.read  // File.DataOffset
pub fn zip_writer(f: File) -> ZipWriter
fn (var w: ZipWriter) add(e: Entry, method: ZipMethod = ZipMethod.Deflate) -> () ! ArchiveErr uses fs.write   // also create(path, mode, method), write(data), close()
fn (var w: ZipWriter) set_comment(comment: Str) -> () ! ArchiveErr   // Writer.SetComment
fn (var w: ZipWriter) set_offset(n: Int)            // Writer.SetOffset
fn (var w: ZipWriter) copy(r: ZipReader, f: ZipFile) -> () ! ArchiveErr uses fs    // Writer.Copy: no inflate and deflate
fn (var w: ZipWriter) add_raw(f: ZipFile, raw: Bytes) -> () ! ArchiveErr uses fs.write  // Writer.CreateRaw
fn (var w: ZipWriter) add_fs(src: Fs) -> () ! ArchiveErr uses fs   // Writer.AddFS
struct ZipFile { path: Str, size: Int, compressed: Int, mode: Int, is_dir: Bool, modified: Time, offset: Int, method: Int, flags: Int, crc: Int, comment: Str, extra: Bytes }
```

- A tar entry carries Go's tar.Header fields: `uid`, `gid`, `uname`,
  `gname`, `link` (a symlink's target or a hard link's path in the
  archive), `kind` and `pax` (the PAX extended header's records as text,
  keys to values, written sorted and forcing PAX). `untar` and
  `tar_reader` return symbolic and hard link entries (`kind` Symlink or
  Hardlink, `data` empty); device, FIFO and contiguous entries are still
  refused, a link's path obeys the same path rules as a file's, and
  following or creating a link is the caller's job. The writer picks
  USTAR, or PAX when a name, time, user name, link name, id, `pax` or
  `extra` needs it, writing Go's bytes and errors. `zip` writes an
  entry's `comment` in the central directory and its `extra` bytes before
  the extended timestamp; `unzip` and `ZipFile` read them back (a
  comment's bytes outside UTF-8 read as U+FFFD, as `ZipReader.comment`).
- `comment` and `set_comment` are the archive comment (more than 65535
  bytes is Go's `zip: Writer.Comment too long`); `offset` and
  `set_offset` say where the archive starts in its file, for an archive
  appended after other bytes (a self-extracting executable), as Go's
  Writer.SetOffset (a fault once the writer has written).
  `ZipMethod.Store` keeps an entry's bytes as they are. Every backend
  writes Go's zip.Writer bytes for these.
- `tar_writer` writes a tar archive to a File entry by entry, with the
  headers `tar` writes: `create(path, size)` gives the size first (tar
  needs it), `write` past it writes what fits and fails with Go's
  `archive/tar: write too long`, and a new entry or `flush` while the
  last one misses bytes fails with `archive/tar: missed writing N
  bytes`, as Go's tar.Writer.
- `tar_reader` reads a tar archive from a File entry by entry, holding a
  header and its buffered input rather than the archive: `next()` gives
  the next entry's header (skipping what is unread of the last one) and
  `read(max)` its data. It gives `untar`'s entries and errors (`untar:`
  read as `tar_reader:`): data that ends early is `tar_reader:
  unexpected EOF`. A GNU sparse file's data is read whole at `next`.
- `copy(r, f)` moves an entry between archives without inflating it
  again, keeping its header (name, times, extra fields, comment,
  attributes, flags) as Go's Writer.Copy does; `r.raw(f)` and
  `r.data_offset(f)` are its stored bytes and where they start.
  `add_raw(f, raw)` writes already compressed bytes under f's fields (Go's
  CreateRaw of a header with f's name, method, flags, CRC and sizes,
  creator 0x0314, version 20, f's mode, MS-DOS time, comment and extra
  field); nothing checks raw against them.
- `add_fs(src)` on a TarWriter or ZipWriter is Go's Writer.AddFS: every
  directory and file of `src.walk(".")` (parents first, siblings by
  name), each with its path from src's root, `src.mode` and its modified
  time; a file's data is read from `src.open` in pieces, so memory is a
  piece, not the file. Zip entries are deflated. A symbolic link is an
  error (`tar_writer: tar: cannot add non-regular file "PATH"`, `zip_writer:
  zip: ...` for zip): an Xo archive holds files and directories, where
  Go's tar AddFS writes the link. A time keeps its nanoseconds in tar (a
  PAX record), where Go's AddFS rounds to the second; whole-second times
  give Go's bytes.
- `zip_reader` reads a zip archive's central directory once and checks
  every entry as `unzip` does (paths, kinds, Go's errors), but inflates
  none: `r.files()` lists them (`size` is the inflated length) and
  `r.read(f)` inflates one and checks its CRC, so a program holding an
  archive of many large entries holds one inflated entry at a time, not
  all of them as `unzip` does. `zip_open(f, size)` does the same
  for a File (`Fs.stat` gives the size): the tail and the central
  directory are read, and an entry's bytes only when `read` asks (through
  `File.read_at`), so an archive larger than memory can be walked; the
  Go backend reads the File whole. `read` therefore `uses fs.read`. A
  streaming `EntryReader` is a later step of decision 0479.
- `zip_writer(f)` writes an archive to a File entry by entry
  (move only; the File stays the caller's, closed after `close`):
  `w.add(entry)` writes one whose data is in hand, `w.create(path, mode)`
  starts a streamed file entry that `w.write(data)` feeds (deflated as it
  comes, a data descriptor after it), and the next `add`, `create` or
  `close` ends it; `w.close()` writes the central directory. Memory is the
  directory records, not the data. Past 65,534 entries, or an entry, the
  directory or an offset at 4 GB, `zip` and `zip_writer` write zip64 as
  Go's writer does, byte for byte (decision 0499). (Decision 0479 sketched `create` returning an
  `EntryWriter`; a separate value cannot tell the writer how much it
  wrote, so the entry is the writer's current one.)

- In memory and pure: read the archive with `Fs.read`, write the
  entries with `Fs.write` (into a sub capability, so the archive's paths
  stay under it).
- `gzip` writes no name and no time in the header, so the output depends
  on the data only; `gunzip` reads concatenated members as one stream.
- Paths use `/`. Writing or reading an entry whose path is empty,
  holds a zero byte (a C API would truncate it), is
  absolute (`/x`, `C:/x`), or leaves the root (`../x`, `a/../../x`) is an
  error (zip slip); so is a tar or zip entry that is a link or a device.
  Directories are written with a trailing `/` and read without it. A PAX
  global header (`git archive` writes one holding the commit) describes
  the archive, not an entry, and `untar` skips it (2026-10-12) after the
  path rule checks its name (or its own `path` record), as Go's reader
  returns it under that name. Reading follows Go's archive/tar and
  archive/zip errors exactly; internal/stdtest/archivefuzz_test.go checks
  hostile archives against them on every backend.
- `untar` returns a GNU sparse file (PAX 0.0, 0.1 and 1.0 maps) whole,
  its holes as zeros, where Go's reader is lazy; so the holes of all of
  an archive's sparse files add at most 1 GiB (std/compress's `max_size`
  default), past which `untar` fails with `archive/tar: sparse files
  expand past 1 GiB` (2026-11-13). An old GNU sparse header (type `S`)
  is refused as neither a file nor a directory, after its map is read
  to Go's 1 MiB limit.
- `tar` writes PAX headers with the entries' modes (`0o7777`) and times;
  `zip` deflates files and stores their modes and times (with Unix
  extended timestamps, so times before 1980 survive).

---

## 19. std/toml

Status: implemented on every backend (decision 0164): a TOML 1.1 parser
in `std/rt/toml.go` and the same parser in `std/native/toml.xo`, with
the same JSON text and errors (golden `toml_basic`).

```
use std/json

struct TomlErr { line: Int, msg: Str }   // displays as `toml: line 3: expected a value after =`
                                         // (line 0, an encode error: `toml: msg`)
open enum DecodeErr { Syntax(err: TomlErr), Value(err: json.DecodeErr),   // displays as the inner error
                      Strict(errs: List[StrictErr]) }   // `strict mode: fields in the document are missing in the target struct`
struct StrictErr { line: Int, column: Int, key: List[Str], msg: Str, context: Str }
                                         // displays as `toml: line 3: unknown field server.port`

pub fn decode[T: Json](text: Str, strict: Bool = false) -> T ! DecodeErr
pub fn to_json(text: Str) -> Str ! TomlErr
pub fn encode[T: Json](v: T) -> Str ! TomlErr
struct EncodeOptions {                   // go-toml's Encoder setters
  tables_inline: Bool = false            // SetTablesInline: `a = {x = 1}` on its key's line
  arrays_multiline: Bool = false         // SetArraysMultiline: an element a line
  indent_tables: Bool = false            // SetIndentTables: one indent a level of nesting
  indent: Str = "  "                     // SetIndentSymbol
}
pub fn encode_with[T: Json](v: T, opts: EncodeOptions) -> Str ! TomlErr
```

`encode_with` lays a document out as pelletier/go-toml/v2's Encoder
with the same settings (`encode` is its defaults). With `tables_inline`
every table and array of tables is an inline value in field order. With
`arrays_multiline` a non-empty array writes `[`, an element a line one
`indent` deeper than its key (nested arrays deeper again), and `]` at
the key's depth, with no trailing comma; inside an inline table too. With
`indent_tables` a table's keys and its sub-tables' headers are indented
one `indent` per level of nesting (the root's keys and top-level
headers are not); without it a multiline array starts from column zero.

```
struct Server { host: Str, port: Int = 8080, timeout: Duration = 30s } derive Json
struct Config { name: Str, servers: List[Server] } derive Json

fn load(fs: Fs) -> Config ! Error uses fs.read {
  toml.decode[Config](fs.read_text("app.toml")?)?
}
```

- A TOML document maps onto JSON: a table is an object (keys in
  document order), an array an array, a string a string, an integer
  (decimal, `0x`, `0o`, `0b`, underscores between digits) a JSON
  integer, a float a JSON number (its text without `+` and underscores),
  a boolean a boolean, and a date or time its RFC 3339 text (a space
  between date and time and lower case `t` and `z` become `T` and `Z`;
  a field out of RFC 3339's range is an error, as Go's `time.Parse`
  checks it: a month 1 to 12, a day of that month (February 29 only in a
  leap year), hour 0 to 23, minute and second 0 to 59, an offset's hour
  0 to 23 and minute 0 to 59).
  `decode[T]` then follows the `derive Json` rules of section 5: missing
  keys take field defaults, unknown keys are ignored, `Duration` fields
  take `"1m30s"` text, an offset date-time decodes into `Time`, and a
  local date or time into `Str`.
- `strict: true` (go-toml's `Decoder.DisallowUnknownFields`) makes a
  key or table T has no field for an error: `DecodeErr.Strict` lists a
  `StrictErr` for each, in document order. A key and value (an inline
  table too) is `"unknown field"` with its whole dotted key; a `[table]`
  or `[[array of tables]]` header T has no field for is `"missing table"`
  and the keys under it are not listed (headers under it are). `key` is
  the full key from the root (`[server]` then `a.b = 1` is `["server",
  "a", "b"]`); `line` and `column` (bytes, from 1) are where the key
  starts; `context` is go-toml's `DecodeError.String()`: up to three
  lines either side, the key underlined with `~` and the message
  (go-toml's `StrictMissingError.String()` joins them with `"\n---\n"`).
  A key is known when T reads it: the decoded value's `json.to_value`
  has it, or replacing its value with a string changes what T decodes,
  so a map takes every key and a field `omitempty` leaves out is known.
- `inf` and `nan` are errors (JSON has no form for them).
- All of TOML 1.1 is read (as go-toml v2.4.3 reads it, the reference;
  TOML 1.0 until 2026-11-19): comments, bare, quoted, and dotted keys,
  basic and literal strings and their multi-line forms (a line ending
  backslash trims the whitespace after it), `[table]` and `[[array of
  tables]]` headers, inline tables and arrays over several lines with
  comments and a trailing comma, the `\e` and `\xHH` escapes, and times
  without seconds (`07:32` is `07:32:00`). Bare keys stay ASCII, as in
  go-toml. Defining a key or a table twice, adding
  to an inline table, and mixing a table with an array of tables are
  errors with their line. Conformance: toml-test v1.5.0's TOML 1.1.0
  documents (internal/stdtest/testdata/toml-test, frozen in
  internal/stdtest/testdata/corpus/tomltest) and an invariant property
  test run on every backend (std/toml_test.xo).
- `to_json` gives the JSON text, for code that wants to read a document
  without a struct (`json.decode[Map[Str, ...]]`) or print it.
- `encode(v)` writes a document in the layout of
  pelletier/go-toml/v2's `Marshal` (std survey gap 16; golden
  `toml_encode`, whose `gotoml.go.txt` gives the same text through
  go-toml): in each table its plain keys first, then its tables
  (`[a.b]`, an empty line before a header that does not follow a
  header) and arrays of tables (`[[a]]`, a list of records that is not
  empty), in field order; other lists and records inside lists inline
  (`[1, 2]`, `{k = 'v'}`); a key bare when it is letters, digits, `_` and
  `-`, else quoted; a string a literal string (`'...'`) unless it holds
  `'` or a control character, then a basic string with `\b \t \n \f \r
  \" \\` and `\u00XX`; a float in decimal, never an exponent, with `.0`
  when it has no fraction. v is read through `json.to_value`, so a None
  field is left out, a `Time` or `Duration` is its JSON string (Go writes
  a `time.Time` as a bare date-time), a `Float` without a fraction is an
  integer, and a map's keys come in its JSON order (sorted, as Go);
  `decode` reads each back. A root that is not a record or a map, and a
  None inside a list (Go writes a nil pointer's zero value), are
  `TomlErr` with line 0: `toml: cannot encode an Int as a document
  root`, `toml: cannot encode a None in an array`.


---

## 20. std/url

Status: implemented on every backend (decision 0279, 2026-10-20): Go's
net/url (url.go of go1.26) ported to Xo in `std/url.xo` (merged,
decisions 0588 and 0597 part 2; every backend runs it), with `escape`'s
fast path in `std/native/url_native.xo` and Go's PathEscape and
QueryEscape on the Go backend (`std/rt/url.go`); Go's escape, query, and
Values tables in `url_test.xo`; golden `url_basic` on arm64, LLVM, Go,
and wasm. Pure: no capability.

```
struct EscapeErr { msg: Str }        // displays as Go's text: `invalid URL escape "%zz"`

pub fn query_escape(s: Str) -> Str   // space as +, as url.QueryEscape
pub fn query_unescape(s: Str) -> Str ! EscapeErr
pub fn path_escape(s: Str) -> Str    // one path segment: space as %20, / escaped
pub fn path_unescape(s: Str) -> Str ! EscapeErr

struct Values {}    // a value (not a handle): keys in first appearance order, each with its values in order
pub fn values() -> Values
pub fn parse_query(s: Str) -> Values ! EscapeErr   // a=1&b=2&a=3
fn (v: Values) get(key: Str) -> Str?                // the first value
fn (v: Values) all(key: Str) -> List[Str]           // every value, [] when missing
fn (v: Values) has(key: Str) -> Bool
fn (v: Values) keys() -> List[Str]
fn (v: Values) encode() -> Str                      // sorted by key, as Values.Encode
fn ([var] v: Values) add(key: Str, value: Str)
fn ([var] v: Values) set(key: Str, value: Str)      // replaces every value of key
fn ([var] v: Values) remove(key: Str)
```

- `query_escape` keeps letters, digits, `-`, `.`, `_`, and `~`, writes
  a space as `+`, and every other byte as `%XX` (upper case hex);
  `path_escape` also keeps `$ & + : = @` and writes a space as `%20`.
- `query_unescape` decodes `+` as a space and `%XX`; `path_unescape`
  leaves `+` alone. A `%` not followed by two hex digits is
  `EscapeErr`, its text naming the escape (`invalid URL escape "%4"`).
  A decoded byte sequence that is not UTF-8 keeps each invalid byte as
  its `%XX` escape (section 0's rule for URL parts), where Go returns
  the raw bytes.
- `parse_query` splits on `&`, then the first `=`; an empty pair is
  skipped and a pair without `=` has the value `""`. A `;` in a pair
  (`invalid semicolon separator in query`), a bad escape, or more than
  10000 parameters (`number of URL query parameters exceeded limit`) is
  `EscapeErr`. Go keeps the pairs parsed around an error; Xo returns
  the error alone.
- `encode` writes the keys sorted (byte order), each value as
  `key=value` with `query_escape`, joined by `&`; `parse_query` of it
  gives the same keys and values (in sorted key order).

```
var body = url.values()
body.add("grant_type", "authorization_code")
body.add("code", code)
c.send(http.new_request("POST", token_url,
  headers: {"Content-Type": "application/x-www-form-urlencoded"}, body: body.encode().bytes()))?
```

### 20.1 The URL type

Status: implemented on every backend (decision 0642, 2026-11-14): Go's
url.URL, Parse, ParseRequestURI, String, Redacted, ResolveReference,
Query, RequestURI, Hostname, Port and JoinPath (url.go and
encoding_table.go of go1.26) in `std/url.xo`; 529 cases from Go's
url_test.go tables, generated with Go's answers by
`scripts/genurltest`, in `url_test.xo`. http keeps its own lighter
`http.Url` (section 18); this is the full type, and `http.Url.to_url()`
converts one to it (2026-11-15; an escaped slash in the path is lost,
since `http.Url` keeps the decoded path only).

```
struct UrlErr { op: Str, url: Str, msg: Str }   // displays as Go's *url.Error: parse "URL": reason
struct Userinfo { username: Str, password: Str? = None }
fn (u: Userinfo) display() -> Str               // user or user:password, escaped

struct Url {
  scheme: Str = "", opaque: Str = "", user: Userinfo? = None,
  host: Str = "",                 // host or host:port, IPv6 in brackets
  path: Str = "", raw_path: Str = "",            // decoded; raw_path its text when that differs
  omit_host: Bool = false, force_query: Bool = false,
  raw_query: Str = "",            // without the ?
  fragment: Str = "", raw_fragment: Str = "",
}
pub fn parse(raw: Str) -> Url ! UrlErr                 // absolute or relative, #fragment
pub fn parse_request_uri(raw: Str) -> Url ! UrlErr     // a request target: no fragment
pub fn join_path(base: Str, elems: List[Str]) -> Str ! UrlErr
fn (u: Url) display() -> Str                    // URL.String
fn (u: Url) redacted() -> Str                   // a set password as xxxxx
fn (u: Url) is_abs() -> Bool
fn (u: Url) escaped_path() -> Str
fn (u: Url) escaped_fragment() -> Str
fn (u: Url) parse_ref(r: Str) -> Url ! UrlErr   // URL.Parse: r resolved against u
fn (u: Url) resolve_reference(r: Url) -> Url    // RFC 3986 5.2
fn (u: Url) query() -> Values                   // raw_query decoded, bad pairs left out
fn (u: Url) request_uri() -> Str
fn (u: Url) hostname() -> Str
fn (u: Url) port() -> Str
fn (u: Url) join_path(elems: List[Str]) -> Url
```

- Results and error texts are Go's, with urlstrictcolons at Go 1.26's
  default: an `http` or `https` host has at most one colon outside
  brackets (`invalid port ":1:2" after host`); other schemes split
  at the last colon.
- Decoded parts (path, fragment, user, password, host, query keys and
  values) follow section 0's rule: a byte sequence that is not UTF-8
  keeps each invalid byte as its `%XX` escape. For the path and the
  fragment, `raw_path` and `raw_fragment` then hold the escaped text
  Go's EscapedPath and EscapedFragment give (the text as written when it
  is a valid encoding, else Go's escape of the bytes), so `display`
  writes what Go writes. The host and the userinfo have no raw field:
  `display` escapes their `%` again (`%25FF` where Go writes `%FF`).
- `query` drops a pair that does not decode and returns no error, as
  URL.Query drops ParseQuery's; `parse_query` gives the error.
- `join_path` returns a path that does not decode as `UrlErr` with an
  empty `op` (Go returns that error bare); the method keeps the path as
  it was.

```
let base = url.parse("https://api.example.com/v1/items/")?
let next = base.parse_ref("../users?page=2")?   // https://api.example.com/v1/users?page=2
os.stdio.println(next.hostname() + " " + (next.query().get("page") ?? ""))
```

---

## 21. std/base64 and std/base32

Status: implemented on every backend (decision 0279, 2026-10-20): Go's
encoding/base64 and encoding/base32 on the Go backend, ported natively
(`std/native/base64.xo`, `base32.xo`; 3440 cases generated from Go in
their `_test.xo` files); golden `base64_basic`. Pure.

```
// std/base64
enum Base64 { Std, Url, RawStd, RawUrl }       // RFC 4648 sections 4 and 5; Raw: no padding
struct DecodeErr { at: Int }                   // displays as `illegal base64 data at input byte 4`
pub fn encode(data: Bytes, enc: Base64 = Std) -> Str
pub fn decode(s: Str, enc: Base64 = Std) -> Bytes ! DecodeErr
struct Encoding                                // a custom alphabet (Go's NewEncoding, WithPadding, Strict)
pub fn custom(alphabet: Str, padding: Str = "=") -> Encoding
pub fn of(enc: Base64) -> Encoding             // StdEncoding and the others as an Encoding
pub fn (e: Encoding) strict() -> Encoding      // Strict: the unused tail bits must be zero
pub fn (e: Encoding) encode(data: Bytes) -> Str
pub fn (e: Encoding) decode(s: Str) -> Bytes ! DecodeErr

// std/base32
enum Base32 { Std, Hex, RawStd, RawHex }       // RFC 4648 sections 6 and 7
struct DecodeErr { at: Int }                   // displays as `illegal base32 data at input byte 4`
pub fn encode(data: Bytes, enc: Base32 = Std) -> Str
pub fn decode(s: Str, enc: Base32 = Std) -> Bytes ! DecodeErr
struct Encoding                                // a custom alphabet (Go's NewEncoding, WithPadding)
pub fn custom(alphabet: Str, padding: Str = "=") -> Encoding
pub fn (e: Encoding) encode(data: Bytes) -> Str
pub fn (e: Encoding) decode(s: Str) -> Bytes ! DecodeErr
```

- `base32.custom` takes 32 distinct bytes, none `\r`, `\n` or the padding,
  and a padding of one byte or "" for none; anything else is a fault, as
  Go's NewEncoding and WithPadding panic (2026-11-15). Its encode and
  decode follow the same rules as the enum's (z-base-32, `@` padding).
  `base64.custom` is the same over 64 bytes (2026-11-15), and
  `base64.of(enc).strict()` or `custom(...).strict()` decodes as Go's
  Strict: a last quantum whose unused low bits are not zero is
  DecodeErr at Go's offset.

- Decoding follows Go's rules and error offsets (CorruptInputError):
  base64 skips `\r` and `\n` anywhere; base32 removes them first and
  counts the offset in what remains. A symbol outside the alphabet,
  padding in a Raw encoding, missing or misplaced padding in a padded
  one, and data after the padding are errors; the unused low bits of
  the last symbol need not be zero (Go's default; `strict()` for Go's
  `Strict`). Go
  returns the bytes decoded before an error; Xo returns the error.
- `Bytes.to_base64` and `Bytes.from_base64` (2.2) are `Std`. JWTs and
  cursors use `RawUrl`; TOTP secrets use base32 `RawStd` (remove spaces
  and upper case them first).

---

## 22. std/binary

Status: implemented on every backend (decision 0279, 2026-10-20): Go's
encoding/binary on the Go backend, ported natively
(`std/native/binary.xo`); golden `binary_basic`. Pure.

```
pub fn u16_be(n: Int) -> Bytes                 // the low 16 bits, 2 bytes; also u32_be (4), u64_be (8), and _le
pub fn get_u16_be(b: Bytes, at: Int) -> Int    // also get_u32_be, get_u64_be, and _le
pub fn get_i16_be(b: Bytes, at: Int) -> Int    // sign extended; also get_i32_be, get_i16_le, get_i32_le
pub fn uvarint(n: Int) -> Bytes                // n as an unsigned 64 bit word (binary.AppendUvarint)
pub fn varint(n: Int) -> Bytes                 // zig-zag (binary.AppendVarint)
pub fn get_uvarint(b: Bytes, at: Int) -> (Int, Int)?   // value and length; None when cut short or past 64 bits
pub fn get_varint(b: Bytes, at: Int) -> (Int, Int)?

pub fn f32_be(x: Float32) -> Bytes             // binary32 bits, 4 bytes; also f32_le, and f64_be, f64_le (8 bytes)
pub fn get_f32_be(b: Bytes, at: Int) -> Float32 // also get_f32_le, get_f64_be, get_f64_le (-> Float)
pub fn bool_byte(x: Bool) -> Bytes             // 1 or 0 (Go's Write of a bool)
pub fn get_bool(b: Bytes, at: Int) -> Bool     // 0 is false, any other byte true

pub enum BinaryErr { Eof, UnexpectedEof }      // display: `EOF`, `unexpected EOF`
pub fn ints_be(xs: List[Int], size: Int) -> Bytes   // size 2, 4 or 8 byte words; also ints_le
pub fn get_uints_be(b: Bytes, at: Int, n: Int, size: Int) -> List[Int] ! BinaryErr  // also get_uints_le, get_ints_be, get_ints_le (sign extended)
pub fn f64s_be(xs: List[Float]) -> Bytes       // also f64s_le
pub fn get_f64s_be(b: Bytes, at: Int, n: Int) -> List[Float] ! BinaryErr  // also get_f64s_le
pub fn bools(xs: List[Bool]) -> Bytes
pub fn get_bools(b: Bytes, at: Int, n: Int) -> List[Bool] ! BinaryErr
```

- An Int is a 64 bit word here: a write keeps its low bits, and
  `get_u64_*` of a value past 2^63 - 1 is negative (as the Int word
  methods, decision 0260).
- A `get_` whose bytes run past the end faults with `binary: N bytes
  at A out of range for Bytes of length L`; `get_uvarint` and
  `get_varint` return None instead, as Go's `n <= 0` (also for a
  negative `at`).
- Build messages with a `BytesBuilder`: `bb.write(binary.u32_be(len))`.
- The list reads are Go's `binary.Read` into a slice (task #1766): `Eof`
  when no byte is left at `at`, `UnexpectedEof` when some but too few
  are; a size other than 2, 4 or 8, or a negative `at` or `n`, faults.
- Not ported, by design (task #1766, lead 2026-12-08): Go's
  `binary.Read`, `Write` and `Size` of structs and arrays through
  reflection (a struct is written field by field with these functions; a
  `derive Binary` is a parked proposal, #1770), complex numbers (Xo has
  no complex type), and Go's size cache and allocation counts.
## 23. std/mime

Status: implemented on every backend (decision 0282, 2026-10-20): Go's
mime (mediatype.go, type.go of go1.26.12) and net/http's sniff.go, on the
Go backend through Go's mime (the sniffing copied into std/rt) and
ported natively (`std/native/mime.xo`; Go's results on 1,300 generated
cases in `mime_test.xo`); golden `mime_basic`. Pure.

```
struct MediaType { kind: Str, params: Map[Str, Str] }   // kind and parameter names in lower case
struct MimeErr { msg: Str }                              // Go's texts: `mime: invalid media parameter`

pub fn parse_media_type(v: Str) -> MediaType ! MimeErr
pub fn format_media_type(kind: Str, params: Map[Str, Str]) -> Str
pub fn type_by_extension(ext: Str) -> Str?               // ".png" -> "image/png"
pub fn extensions_by_type(kind: Str) -> List[Str] ! MimeErr
pub fn detect_content_type(data: Bytes) -> Str

pub enum WordEncoding { B, Q }
pub fn encode_word(s: Str, charset: Str = "utf-8", encoding: WordEncoding = WordEncoding.Q) -> Str
pub fn decode_word(word: Str) -> Str ! MimeErr
pub fn decode_header(header: Str) -> Str ! MimeErr
pub fn decode_word_with[fx: Effects](word: Str, reader: fn(Str, Bytes) -> Str ! MimeErr uses fx) -> Str ! MimeErr uses fx
pub fn decode_header_with[fx: Effects](header: Str, reader: fn(Str, Bytes) -> Str ! MimeErr uses fx) -> Str ! MimeErr uses fx
pub fn qp_encode(data: Bytes, binary: Bool = false) -> Bytes   // Go's quotedprintable.Writer, then Close
pub fn qp_decode(data: Bytes) -> Bytes ! MimeErr              // Go's quotedprintable.Reader, read to the end
```

- `qp_encode` and `qp_decode` are Go's mime/quotedprintable (RFC 2045
  6.7) over the whole of data. Encoding writes lines of at most 76 bytes
  with soft line breaks (`=` CRLF), `=XX` for `=` and bytes outside `!`
  to `~` but space and tab, a line break as CRLF, and a space or tab at
  a line's end as `=20` or `=09`; with `binary` (Go's `Writer.Binary`)
  CR and LF are encoded as other bytes. Decoding takes `=XX` in either
  case, `=` with CRLF or LF (spaces and tabs before it) as a soft break,
  drops a line's trailing spaces, tabs and CR, keeps a `=` not followed
  by two hex digits unless the line ends there, accepts a soft break at
  the end and bytes from 128 up, and fails with Go's texts
  (`quotedprintable: invalid unescaped byte 0x00 in body`, `... invalid
  hex byte 0x0d`, `... invalid bytes after =: "\r"`, `unexpected EOF`),
  and `bufio: buffer full` for a line of 4096 bytes or more before its
  LF, as Go's Reader does (its bufio buffer); a line's bad byte before
  that limit is the error first.

- `encode_word`, `decode_word` and `decode_header` are Go's RFC 2047
  `WordEncoder.Encode`, `WordDecoder.Decode` and `DecodeHeader` with no
  `CharsetReader`: s unchanged when it is printable ASCII and tabs, else
  `=?charset?q?...?=` words of at most 75 bytes split between runes
  (UTF-8 only; another charset is one word and only labels the bytes).
  Decoding reads UTF-8, ISO-8859-1 and US-ASCII in any case (bytes that
  are not UTF-8, and US-ASCII bytes above 127, become U+FFFD), with Go's
  errors (`mime: invalid RFC 2047 encoded-word`, `illegal base64 data at
  input byte N`, `mime: invalid hex byte 0x..`, `mime: unhandled charset
  "x"`). `decode_header` drops white space between two encoded words and
  keeps a word that does not decode as written; adjacent UTF-8 words'
  bytes join before they become text, as Go's buffer does, so a sequence
  split across two words decodes. `decode_word_with` and
  `decode_header_with` are the same with Go's `CharsetReader`: a word in
  another charset goes to `reader` with the charset in lower case and
  the word's bytes, and its text or error is the result (std/charset's
  converters fit it).

- `parse_media_type` is `mime.ParseMediaType`: the type before any `;`
  (lower cased, `type/subtype` or a single token, else `mime: no media
  type`, `mime: expected slash after first token`, ...), then `name=value`
  parameters (a token or a quoted string; a trailing `;` is allowed),
  with RFC 2231 continuations (`title*0=`, `title*1=`) and charsets
  (`filename*=utf-8''na%C3%AFve.txt`; utf-8 and us-ascii, others
  dropped). A malformed parameter is `mime: invalid media parameter`, a
  name given twice with different values `mime: duplicate parameter
  name`. Go also returns the media type with the first error; Xo returns
  the error alone. A value that decodes to bytes that are not UTF-8 is
  dropped (an RFC 2231 continued value whole: its sections' bytes join
  first, as Go's). Go 1.26.12 keeps these rules (`mime.ParseMediaType` is
  unchanged) and moves the strict parameter parser mime/multipart and
  net/http use to `internal/mediatype`; std/mime.xo has that parser
  (`parse_media_type_prefix`, `next_media_param`, `parse_params` and
  `decode_ext_value`, internal to std) for spec 26's Content-Disposition
  and std/http's Content-Type.
- `format_media_type` is `mime.FormatMediaType`: lower cased type and
  names, parameters sorted by name, a value written as a token, quoted
  (`\"` and `\\` escaped), or RFC 2231 encoded when it holds a control or
  non ASCII byte; `""` when the type or a name is not a token.
- `type_by_extension` and `extensions_by_type` use Go's builtin table
  only (64 extensions), the same on every OS: no `/etc/mime.types`, which
  would be a file read outside the capabilities. A lookup tries the
  extension as given, then lower cased.
- `detect_content_type` is net/http's `DetectContentType` (the WHATWG
  MIME Sniffing algorithm over the first 512 bytes):
  `text/html; charset=utf-8`, `image/png`, `application/pdf`,
  `text/plain; charset=utf-8`, ..., else `application/octet-stream`.

---

## 24. std/uuid

Status: implemented on every backend (decision 0282, 2026-10-20),
following github.com/google/uuid v1.6.0 (outside Go's std; RFC 9562);
google/uuid's Parse results on its test inputs in
`std/native/uuid_test.xo`; golden `uuid_basic`. A `derive Json` struct
stores a UUID as its text, `u.display()`, and reads it back with
`uuid.parse`.

Since 0.34.0 a `Uuid` is two Ints, its 128 bits (decision 0387; it was
its canonical text through 0.33.0, where `u.0`, the pattern
`uuid.Uuid(p)` and `uuid.Uuid(s)` were deprecated as `XO0912`): those
uses are type errors now, and `u.display()`, `"${u}"`, `uuid.parse` and
`u.bytes()` are the ways in and out.

```
struct Uuid { ... } derive Ord, Json      // 16 bytes as two Ints; its text, lower case 8-4-4-4-12: `u.display()`;
                                          // JSON: that text as a string; decoding takes what `parse` takes
struct UuidErr { msg: Str }               // google/uuid's texts: `invalid UUID length: 35`

pub fn v4(r: Rand) -> Uuid uses rand
pub fn v7(r: Rand, c: Clock) -> Uuid uses (rand, clock)
pub fn parse(s: Str) -> Uuid ! UuidErr
pub fn from_bytes(b: Bytes) -> Uuid ! UuidErr
pub fn nil() -> Uuid
pub fn max() -> Uuid                       // ffffffff-...-ffffffffffff
pub const NAMESPACE_DNS, NAMESPACE_URL, NAMESPACE_OID, NAMESPACE_X500: Uuid
pub fn v3(space: Uuid, name: Bytes) -> Uuid   // NewMD5
pub fn v5(space: Uuid, name: Bytes) -> Uuid   // NewSHA1
pub fn hash(h: crypto.Hash, space: Uuid, data: Bytes, version: Int) -> Uuid   // NewHash
pub fn v1(r: Rand, c: Clock) -> Uuid uses (rand, clock)
pub fn v6(r: Rand, c: Clock) -> Uuid uses (rand, clock)
enum Variant { Invalid, Rfc4122, Reserved, Microsoft, Future }   // display(): google/uuid's names
fn (u: Uuid) variant() -> Variant
fn (u: Uuid) urn() -> Str                  // urn:uuid:...
fn (u: Uuid) time() -> Int                 // 100 ns intervals since 1582-10-15 (UUID.Time)
fn (u: Uuid) unix_time() -> (Int, Int)     // seconds and nanoseconds (Time.UnixTime)
fn (u: Uuid) clock_sequence() -> Int
fn (u: Uuid) node_id() -> Bytes
fn (u: Uuid) version() -> Int
fn (u: Uuid) bytes() -> Bytes
fn (u: Uuid) display() -> Str
fn (u: Uuid) debug() -> Str            // Uuid("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
```

- A `Uuid` is its 16 bytes as two Ints (fields not visible outside
  std): equality and hashing compare the two words, and `a < b`
  (sorting, `min`, `max`; `derive Ord`) orders two UUIDs as their bytes,
  which is the order of their texts. `display()` makes the text on each
  call, as google/uuid's String does. It
  reads and writes as a Postgres `uuid` column through
  `sql.str(u.display())` and `uuid.parse(row.str(...)?)`.
- `v4` is 122 random bits from `r` with the version 4 and variant bits
  set; `v7` is the Unix time in milliseconds from `c` (48 bits), then
  random bits, so keys made later sort later to the millisecond (no
  counter within a millisecond: google/uuid keeps one in a package
  variable, which std does not have). Tests are reproducible: `os.rand`
  is seeded and `os.clock` virtual.
- `parse` takes `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`, `urn:uuid:` and
  that (prefix in any case), the 36 characters wrapped in two others (as
  google/uuid, `{...}`, without checking the braces), or 32 hex digits;
  hex digits in either case; `display()` of the result is the canonical
  lower case text.
- `v3` and `v5` are the name based UUIDs: MD5 or SHA-1 of the
  namespace's bytes then the name, cut to 16 bytes with the version and
  variant bits set (`hash` with any `crypto.Hash` and version, as
  google/uuid's NewHash); the four namespaces are RFC 9562's.
- `v1` and `v6` hold the time from `c` in 100 ns intervals since
  1582-10-15 (v1 low bits first, v6 high bits first so it sorts by time),
  then a clock sequence and a node. Both are random for each UUID, the
  node with its multicast bit set (RFC 9562 6.10): there is no package
  state to keep a sequence or a hardware address in, so google/uuid's
  ClockSequence, SetClockSequence, NodeID, SetNodeID and NodeInterface
  have no counterpart.
- `time`, `unix_time`, `clock_sequence`, `node_id` and `variant` read a
  UUID's fields as google/uuid does, whatever its version (`time` uses
  version 7's milliseconds, and version 1's layout for the rest except
  version 6, whose first 8 bytes google/uuid v1.6.0 returns as they are).

---

## 25. std/mail

Status: implemented on every backend (decision 0282, 2026-10-20; messages
decision 0290): Go's net/mail addresses (message.go of go1.26) with mime's RFC 2047 encoded
words, through net/mail on the Go backend and ported natively
(`std/native/mail.xo`; Go's results on about 1,200 generated cases in
`mail_test.xo`); golden `mail_basic`. Pure.

```
struct Address { name: Str, address: Str }   // the display name decoded; local@domain
struct MailErr { msg: Str }                   // Go's texts: `mail: no address`, `mail: missing @ in addr-spec`
struct Message { headers: List[(Str, Str)], body: Bytes }   // decision 0290

pub fn parse_address(s: Str) -> Address ! MailErr
pub fn parse_address_list(s: Str) -> List[Address] ! MailErr
fn (a: Address) display() -> Str             // `"Ann Lee" <ann@example.com>`
pub fn read_message(msg: Bytes) -> Message ! MailErr
fn (m: Message) header(name: Str) -> Str?    // the first value, any case
pub fn parse_date(s: Str) -> Time ! MailErr
pub fn parse_date_civil(s: Str) -> time.Civil ! MailErr   // decision 0614: any year
pub fn compose(from: Address, to: List[Address], subject: Str, text: Str,
               html: Str? = None, date: Time, id: Str) -> Bytes
```

- RFC 5322 as Go reads it: `name <local@domain>`, `local@domain
  (comment)` (the comment is the name), quoted names and local parts,
  domain literals holding an IP address (`a@[127.0.0.1]`), and groups
  (`team: a@x, b@y;`, flattened by `parse_address_list`; one address
  only for `parse_address`). Encoded words in names decode for utf-8,
  iso-8859-1, and us-ascii; another charset is `charset not supported:
  "koi8-r"`.
- `display` is Go's `Address.String`: the local part quoted when it is
  not a dot-atom, the name quoted when it is printable ASCII, else
  RFC 2047 encoded (B encoding when it holds a special character, else
  Q), in words of at most 75 bytes.
- `read_message` is Go's ReadMessage (message.go readHeader over
  textproto's continued lines): the fields in order, each name in
  canonical form when it is a valid token (`x-lower` is `X-Lower`, `Bad
  Key` stays), continuation lines unfolded with one space, values without
  leading spaces, and the body after the first blank line; a message that
  ends before a blank line keeps the fields read. Errors are Go's:
  `malformed initial line: ...`, `malformed header line: ...`, `EOF`.
- `parse_date` is Go's ParseDate: RFC 5322 dates with or without a
  weekday and seconds, one or two digit days, two digit years (69 to 99
  are 19xx), runs of spaces, a numeric zone, a zone name, or `UT`, and
  trailing comments. A zone name keeps the wall clock as UTC's (Go's
  `time.ParseInLocation` in UTC; `time.Parse` would take the local zone's
  offset for its own names, which depends on the machine). A date outside
  the years 1678 to 2262 is `mail: date out of range` (a `Time` is
  nanoseconds since 1970); `parse_date_civil` reads the same dates for
  any year into a `time.Civil` (decision 0614): the wall clock with the
  text's offset (zero for a zone name or `UT`), zone `UTC` at offset
  zero, else empty.
- `compose` writes `From`, `To`, `Subject` (encoded with mime's
  QEncoding when it is not ASCII), `Date` (RFC 1123 with a numeric zone,
  in UTC), `Message-ID: <id>`, `MIME-Version: 1.0`, and a text/plain body,
  or multipart/alternative with the HTML part (boundary `xo` and 28 hex
  digits of the SHA-256 of `id`), each body in quoted-printable (Go's
  Writer: lines of at most 76 bytes, CRLF); the bytes are those of Go's
  writers given the same boundary. Send them with `smtp.send` (29).
- Tests: `mail_test.xo` (Go's ReadMessage and ParseDate results on Go's
  test inputs and 3,000 random dates), golden `mail_messages` on every
  backend.

---

## 26. std/multipart

Status: implemented on every backend (decision 0282, 2026-10-20): Go's
mime/multipart, with net/textproto's header reader and
mime/quotedprintable's decoder, ported to Xo in `std/multipart.xo` (Go's
results on 1,400 generated bodies in `multipart_test.xo`), which every
backend runs (on the Go backend generated into std/rt, decision 0597);
golden `multipart_basic`. A streamed body is read with `Reader`
(2026-11-10, decision 0597). Pure except `random_boundary`.

```
struct Part { name: Str, filename: Str?, headers: Map[Str, Str], data: Bytes }
struct Form { values: url.Values, files: Map[Str, List[Part]] }
struct MultipartErr { msg: Str }

pub fn parse(body: Bytes, boundary: Str) -> List[Part] ! MultipartErr
pub fn parse_form(body: Bytes, boundary: Str, max_parts: Int = 1000) -> Form ! MultipartErr
pub fn write(parts: List[Part], boundary: Str) -> Bytes
pub fn form_data_content_type(boundary: Str) -> Str
pub fn random_boundary(r: Rand) -> Str uses rand

struct PartHead { name: Str, filename: Str?, headers: Map[Str, Str] }
pub fn (h: PartHead) header_values(name: Str) -> List[Str]
struct Reader[fx: Effects]
pub fn reader[fx: Effects](src: fn() -> Bytes? ! Str uses fx, boundary: Str) -> Reader[fx]
pub fn (var r: Reader[fx]) next_part() -> PartHead? ! MultipartErr uses fx
pub fn (var r: Reader[fx]) read(max: Int = 32768) -> Bytes? ! MultipartErr uses fx

struct Writer
pub fn writer(boundary: Str) -> Writer ! MultipartErr
pub fn (w: Writer) boundary() -> Str
pub fn (var w: Writer) create_part(headers: Map[Str, List[Str]]) -> Bytes
pub fn (var w: Writer) create_form_field(name: Str) -> Bytes
pub fn (var w: Writer) create_form_file(name: Str, filename: Str) -> Bytes
pub fn (var w: Writer) write_field(name: Str, value: Str) -> Bytes
pub fn (w: Writer) close() -> Bytes
pub fn file_content_disposition(fieldname: Str, filename: Str) -> Str
```

- `parse` is `Reader.NextPart` with each part read whole: the preamble
  and epilogue skipped, `\r\n` or bare `\n` lines, a part whose
  `Content-Transfer-Encoding` is `quoted-printable` decoded (and that
  header removed), Go's errors as text (`multipart: NextPart: EOF` for a
  body that ends without its closing boundary, `unexpected EOF` for a
  part cut short, `malformed MIME header line: ...`). A part's `name` is
  Content-Disposition `form-data`'s `name` and `filename` the last
  element of its `filename` (Go's `FileName`; `/` separated on every
  OS), read as Go 1.26.12's mime/multipart does through its
  `internal/mediatype`: parameters are not RFC 2231 joined (`filename*0=`,
  `filename*1=` are ignored), `name*=` is ignored (name takes a plain
  parameter only), `filename*=` with a US-ASCII or UTF-8 charset overrides
  a plain `filename` (another charset leaves it), and a repeated `name`
  or `filename` with a different value or any malformed parameter leaves
  both empty; a name or file name more than 64 bytes shorter than its
  header value is copied so it does not pin the whole header. `headers`
  holds the first value of each header, keys canonical.
- `parse_form` is `Reader.ReadForm` with the 32 MB of http's
  `ParseMultipartForm`: parts without a name are skipped, parts without a
  file name become `values` (in order of appearance), the others `files`;
  more than `max_parts` parts, or Go's memory and header limits, give
  `multipart: message too large`. Files stay in memory (Go writes those
  over the limit to disk). On the Go backend the header limits are per
  part (Go's NextPart), not per form.
- Text from the body (values, header values, names) is valid UTF-8,
  U+FFFD for each invalid byte (decision 0259); `data` is the bytes.
- `write` is `Writer` with `SetBoundary(boundary)`: parts in order, each
  part's headers sorted, a `Content-Disposition` made from `name` and
  `filename` (Go's `CreateFormField` and `CreateFormFile`, with
  `Content-Type: application/octet-stream` for a file) when the part has
  none. The boundary is used as given.
- `reader` is Go's `NewReader` over a body read as it arrives: each call
  of `src` gives the body's next bytes, None at its end, or its read
  error's text. `next_part` is `NextPart`: the next part's head (`name`
  and `filename` as in `parse`, `headers` the first value of each
  header, `header_values` all of one header's), None after the last
  part; the open part's unread data is read and dropped first. `read`
  is `Part.Read`: at most `max` bytes of the open part's data (decoded
  when quoted-printable), None at its end; `max` below 1 is a fault.
  Errors are `parse`'s and the source's text, and stick. The reader
  keeps one part's head and Go's 4096 byte line buffer, not the body;
  `http.BodyReader.multipart` is this reader over a request body.
- `Writer` is Go's `Writer` for a body written as it is sent (a
  multipart/mixed response, a large upload): each call gives the bytes
  Go's Writer writes at that point, and a part's data goes after the
  bytes of the call that opened it. `writer` is `NewWriter` with
  `SetBoundary` (1 to 70 of RFC 2046's characters, a space not last;
  `mime: invalid boundary length` or `mime: invalid boundary
  character`); `create_part` writes the boundary line and the headers,
  keys sorted, one line a value; `create_form_field`, `create_form_file`
  (`file_content_disposition` and `application/octet-stream`),
  `write_field` and `close` are Go's. The content type is the caller's
  (`form_data_content_type`, or `multipart/mixed; boundary=` and
  `boundary()`). `write` is this Writer over whole parts.
## 27. std/tls

A TLS client on a connection the program dialed (decision 0281): the
STARTTLS shape of Postgres's SSLRequest, SMTP, and Redis, where the
client speaks plaintext first and then upgrades the same socket.

```
enum Verify { Full, ChainOnly, None }
struct Roots {}                                    // handle: trusted certificates
struct TlsErr { msg: Str }
fn roots(pem: Bytes) -> Roots ! TlsErr
fn roots_of(certs: List[x509.Certificate]) -> Roots ! TlsErr
struct TlsCert {}                                  // handle: a certificate chain with its private key
fn cert(cert_pem: Bytes, key_pem: Bytes) -> TlsCert ! TlsErr
enum ClientAuth { None, Request, RequireAny, VerifyIfGiven, RequireAndVerify }
struct TlsConn {}                                  // handle
fn client(c: Conn, host: Str, roots: Roots? = None, verify: Verify = Verify.Full, alpn: List[Str] = [], cert: TlsCert? = None, verify_conn: (fn(List[x509.Certificate]) -> () ! Str)? = None) -> TlsConn ! NetErr uses net.dial
fn pin_sha1(pin: Str) -> (fn(List[x509.Certificate]) -> () ! Str) ! Str
fn pin_sha256(pin: Str) -> (fn(List[x509.Certificate]) -> () ! Str) ! Str
fn (t: TlsConn) read(max: Int) -> Bytes? ! NetErr  uses net.dial
fn (t: TlsConn) write(data: Bytes) -> () ! NetErr  uses net.dial
fn (t: TlsConn) close()
fn (t: TlsConn) set_deadline(clock: Clock, at: Time?) uses clock         // decision 0430: Go's tls.Conn SetDeadline
fn (t: TlsConn) set_read_deadline(clock: Clock, at: Time?) uses clock
fn (t: TlsConn) set_write_deadline(clock: Clock, at: Time?) uses clock
fn (t: TlsConn) alpn() -> Str                      // the protocol the server chose, "" for none
fn (t: TlsConn) version() -> Str                   // "TLS 1.2" or "TLS 1.3"
fn (t: TlsConn) peer_certificates() -> List[x509.Certificate]

// decision 0644 (B1: T2, T11, T1)
struct ConnState {                                 // Go's ConnectionState
  version: Int, handshake_complete: Bool, did_resume: Bool, cipher_suite: Int, curve_id: Int
  negotiated_protocol: Str, negotiated_protocol_is_mutual: Bool = true, server_name: Str
  peer_certificates: List[x509.Certificate], verified_chains: List[List[x509.Certificate]]
  signed_certificate_timestamps: List[Bytes] = [], ocsp_response: Bytes = b"", tls_unique: Bytes = b"", ech_accepted: Bool = false
  hello_retry_request: Bool = false               // Go 1.24's HelloRetryRequest: sent (server) or received (client)
}
fn (t: TlsConn) state() -> ConnState
fn cipher_suite_name(id: Int) -> Str               // Go's CipherSuiteName
fn version_name(version: Int) -> Str               // Go's VersionName
fn curve_name(id: Int) -> Str                      // Go's CurveID.String
fn dial(net: Net, addr: Str, server_name: Str = "", roots: Roots? = None, verify: Verify = Verify.Full, alpn: List[Str] = [], cert: TlsCert? = None, verify_conn: (fn(List[x509.Certificate]) -> () ! Str)? = None, timeout: Duration? = None) -> TlsConn ! NetErr uses net.dial
fn load_cert(fs: Fs, cert_file: Str, key_file: Str) -> TlsCert ! TlsErr uses fs.read   // Go's LoadX509KeyPair
fn (t: TlsConn) net_conn() -> Conn
fn (t: TlsConn) verify_hostname(host: Str) -> () ! TlsErr
fn (t: TlsConn) local_addr() -> Str
fn (t: TlsConn) remote_addr() -> Str
fn (t: TlsConn) close_write() -> () ! NetErr uses net.dial

struct ServerConfig {
  certificates: List[TlsCert]
  next_protos: List[Str] = []
  client_auth: ClientAuth = ClientAuth.None
  client_cas: Roots? = None
}
struct TlsServerConn {}                            // handle
fn server(c: ServerConn, config: ServerConfig) -> TlsServerConn   // Go's Server
fn (t: TlsServerConn) handshake() -> () ! NetErr uses net.listen
fn (t: TlsServerConn) read(max: Int) -> Bytes? ! NetErr uses net.listen
fn (t: TlsServerConn) write(data: Bytes) -> () ! NetErr uses net.listen
fn (t: TlsServerConn) close()
fn (t: TlsServerConn) close_write() -> () ! NetErr uses net.listen
fn (t: TlsServerConn) set_deadline(clock: Clock, at: Time?) uses clock   // and set_read_deadline, set_write_deadline
fn (t: TlsServerConn) state() -> ConnState
fn (t: TlsServerConn) local_addr() -> Str
fn (t: TlsServerConn) remote_addr() -> Str
fn (t: TlsServerConn) net_conn() -> ServerConn
struct TlsListener {}                              // handle
fn listen(net: Net, addr: Str, config: ServerConfig) -> TlsListener ! NetErr uses net.listen   // Go's Listen
fn new_listener(l: Listener, config: ServerConfig) -> TlsListener                             // Go's NewListener
fn (l: TlsListener) accept() -> TlsServerConn ! NetErr uses net.listen
fn (l: TlsListener) addr() -> Str
fn (l: TlsListener) close()

// decision 0644 B2: T7, T9, T6, T5
const VERSION_TLS10, VERSION_TLS11, VERSION_TLS12, VERSION_TLS13: Int
const TLS_AES_128_GCM_SHA256, ..., TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256: Int   // Go's 13 suite IDs
const CURVE_P256, CURVE_P384, CURVE_P521, X25519, X25519_MLKEM768, SECP256R1_MLKEM768, SECP384R1_MLKEM1024: Int
struct CipherSuite { id: Int, name: Str, supported_versions: List[Int], insecure: Bool }
fn cipher_suites() -> List[CipherSuite]            // Go's CipherSuites
fn insecure_cipher_suites() -> List[CipherSuite]   // Go's InsecureCipherSuites: none in Xo
// client and dial gain: min_version: Int = 0, max_version: Int = 0, cipher_suites: List[Int] = [], curve_preferences: List[Int] = []
// ServerConfig gains the same four fields
fn (t: TlsConn) export_keying_material(label: Str, context: Bytes?, length: Int) -> Bytes ! TlsErr
fn (t: TlsServerConn) export_keying_material(label: Str, context: Bytes?, length: Int) -> Bytes ! TlsErr
struct ClientConfig {
  server_name: Str = "", roots: Roots? = None, verify: Verify = Verify.Full, next_protos: List[Str] = []
  certificates: List[TlsCert] = []
  verify_peer_certificate: (fn(List[Bytes], List[List[x509.Certificate]]) -> () ! Str uses sync)? = None
  verify_connection: (fn(ConnState) -> () ! Str uses sync)? = None
  get_client_certificate: (fn(CertificateRequestInfo) -> TlsCert? ! Str uses sync)? = None
  min_version: Int = 0, max_version: Int = 0, cipher_suites: List[Int] = [], curve_preferences: List[Int] = []
}
struct CertificateRequestInfo { acceptable_cas: List[Bytes], signature_schemes: List[Int], version: Int }
fn (i: CertificateRequestInfo) supports_certificate(cert: TlsCert) -> () ! TlsErr
fn client_config(c: Conn, config: ClientConfig) -> TlsConn ! NetErr uses net.dial
fn dial_config(net: Net, addr: Str, config: ClientConfig, timeout: Duration? = None) -> TlsConn ! NetErr uses net.dial
// Go's tls.Dialer (decision 0644 B5): dial_config with a stored config and timeout
struct Dialer { config: ClientConfig, timeout: Duration? = None }
fn (d: Dialer) dial(net: Net, addr: Str) -> TlsConn ! NetErr uses net.dial
// ServerConfig gains: verify_peer_certificate, verify_connection (as ClientConfig's),
//   get_certificate: (fn(ClientHelloInfo) -> TlsCert? ! Str uses sync)? = None
//   get_config_for_client: (fn(ClientHelloInfo) -> ServerConfig? ! Str uses sync)? = None
struct ClientHelloInfo {
  cipher_suites: List[Int], server_name: Str, supported_curves: List[Int], supported_points: List[Int]
  signature_schemes: List[Int], supported_protos: List[Str], supported_versions: List[Int], extensions: List[Int]
  hello_retry_request: Bool = false               // Go 1.24's: this hello answered a HelloRetryRequest (get_certificate after a retry)
  local_addr: Str, remote_addr: Str
}
fn (i: ClientHelloInfo) supports_certificate(cert: TlsCert) -> () ! TlsErr

// decision 0644 B3: T8, T12, T4, T3, T10
// ClientConfig and ServerConfig gain: key_log: (fn(Str) -> () ! Str uses sync)? = None
// ServerConfig gains: session_tickets_disabled: Bool = false, session_ticket_keys: List[TicketKey] = []
struct TicketKey {}
fn ticket_key(key: Bytes) -> TicketKey ! TlsErr                  // 32 bytes (Go's SetSessionTicketKeys)
// ClientConfig gains: session_cache: SessionCache? = None, session_tickets_disabled: Bool = false
struct SessionCache {}
fn lru_session_cache(capacity: Int) -> SessionCache              // Go's NewLRUClientSessionCache
struct TlsErr { msg: Str, kind: TlsErrKind = TlsErrKind.Other }
enum TlsErrKind {
  Other
  RecordHeader(header: Bytes)                                                   // Go's RecordHeaderError
  CertificateVerification(certs: List[x509.Certificate], cause: x509.CertErr)   // Go's CertificateVerificationError
  EchRejection(retry_config_list: Bytes)                                        // Go's ECHRejectionError
  Alert(code: Int)                                                              // Go's AlertError (QUIC)
}
fn client_conn(c: Conn, config: ClientConfig) -> TlsConn         // Go's tls.Client: no handshake yet
fn (t: TlsConn) handshake() -> () ! NetErr uses net.dial
fn (t: TlsConn) err() -> TlsErr?
fn (t: TlsServerConn) err() -> TlsErr?
fn (c: TlsCert) with_ocsp_staple(staple: Bytes) -> TlsCert
fn (c: TlsCert) with_signed_certificate_timestamps(scts: List[Bytes]) -> TlsCert
fn (c: TlsCert) leaf() -> x509.Certificate?      // Go's Certificate.Leaf (X509KeyPair fills it since Go 1.23)
fn (c: TlsCert) chain() -> List[x509.Certificate]  // the chain parsed, leaf first
// ClientConfig gains: encrypted_client_hello_config_list: Bytes? = None,
//   encrypted_client_hello_rejection_verify: (fn(ConnState) -> () ! Str)? = None
// ServerConfig gains: encrypted_client_hello_keys: List[EchKey] = [],
//   get_encrypted_client_hello_keys: (fn(ClientHelloInfo) -> List[EchKey] ! Str)? = None
struct EchKey { config: Bytes, private_key: Bytes, send_as_retry: Bool = false }   // Go's EncryptedClientHelloKey
```

```
fn pg_tls(os: Os, addr: Str, host: Str) -> tls.TlsConn ! Error uses net.dial {
  let c = os.net.dial(addr)?
  c.write(ssl_request())?
  if c.read(1)? != Some(b"S") {
    return Err(NetErr.Io("server refused TLS"))
  }
  tls.client(c, host)?
}
```

- `client` runs a TLS 1.2 or 1.3 client handshake (Go's default cipher
  suites and curves) on `c` and returns the encrypted connection. `c`
  belongs to the TlsConn from then on: a `read` or `write` on `c`, or a
  second `client`, fails with `Io("use of a connection upgraded to
  TLS")`; `close` sends close_notify and closes `c`; a `read` or `write`
  after `close` is `Io("use of closed network connection")`. `host` is
  the server name sent by SNI (not for an IP address) and the name
  verified.
- `verify`: `Full` checks the chain against the roots and the host name
  (an IP address against the certificate's IP addresses), as the http
  client does (4.6); `ChainOnly` checks the chain but not the name
  (libpq's `sslmode=verify-ca`); `None` checks nothing and only encrypts
  (`sslmode=require`): it accepts any certificate, so it does not stop an
  active attacker, and `xo vet` reports each use (`XO0902`).
- `roots`: `None` is the system's roots, as the http client's (macOS's
  trust settings; Linux's CA bundle and directories, `SSL_CERT_FILE` and
  `SSL_CERT_DIR`); `tls.roots(pem)` trusts exactly the certificates of
  `pem`, with http's `with_roots` parser and its error
  (`TlsErr("tls: no certificates found in PEM input")`);
  `tls.roots_of(certs)` trusts exactly `certs`, parsed with std/x509
  (41), `TlsErr("tls: no certificates")` when it is empty.
- `peer_certificates()` is the server's certificate chain as it sent it,
  leaf first, parsed (Go's `ConnectionState().PeerCertificates`); empty
  without TLS (FakeNet).
- Errors are `NetErr`s with Go's texts: a certificate that does not
  verify is `Io("tls: failed to verify certificate: x509: ...")`; a
  server that does not speak TLS is `Io("tls: first record does not look
  like a TLS handshake")`. The handshake must finish within 10 seconds,
  else `Timeout`; it and every read and write are cancellation points
  (`Canceled`, core 7.2).
- `alpn` lists the protocols offered (none by default); `alpn()` is the
  one the server chose.
- `cert(cert_pem, key_pem)` is http's `tls_cert` (4.6) with std/tls's
  error; `http.TlsCert` is this type (decision 0433). `client`'s `cert`
  is presented when the server asks for a certificate (mutual TLS);
  `ClientAuth` is the server's side, for `http.Server.with_client_auth`
  (4.6), in Go's order and meaning.

- Deadlines (decision 0430) are the connection's, as in Go's tls.Conn,
  with std 3.2's rules. A read that times out mid-record keeps what
  arrived, so the connection reads on after a new deadline. A deadline
  set on the Conn before `client` also limits the handshake (Go's
  Handshake), within its own 10 seconds. A write that fails (a timeout
  included, or a deadline already passed) may have sent part of a
  record, so every later write fails the same way, as Go's tls.Conn
  ("the TLS state is corrupt").
- Tests: on FakeNet `client` does no TLS: the TlsConn reads and writes the
  connection's plain bytes, `alpn()` is "" and `version()` is "TLS
  1.3", so a driver's tests can run an in-process fake server. Real TLS
  is covered by golden `tls_client` (every backend) and Docker
  differential tests against Go.
- Effects: `client` is `net.dial`, since only a dialed connection is
  upgraded, and so are a TlsConn's `read` and `write`, as a dialed
  `Conn`'s (decision 0280).
- Backends: native (std/native/llrt/tlsio.xo, the http client's TLS, on
  the connection's descriptor) and Go (crypto/tls; `ChainOnly` as
  InsecureSkipVerify with a check of the chain alone). Wasm has no Net.
- `state()` (decision 0644 T2) is Go's ConnectionState: `version`,
  `cipher_suite` and `curve_id` are Go's numbers, named by
  `version_name`, `cipher_suite_name` and `curve_name` in Go's texts
  ("TLS 1.3", "TLS_AES_128_GCM_SHA256", "X25519MLKEM768"; an unknown
  suite as Go's `0x%04X` form). `verified_chains` are the chains verification
  built, empty when nothing was verified. The fields after it are filled
  by later pieces of 0644 and are empty until then.
- `dial` (T11) is Go's `Dial` and `DialWithDialer`: it dials `addr` and
  runs `client` on it; `server_name` defaults to `addr`'s host; `timeout`
  bounds the dial and the handshake together (`Timeout`, "i/o timeout").
  `load_cert` reads two PEM files (Go's `LoadX509KeyPair` and its texts,
  e.g. switched inputs). `verify_hostname` checks the server's leaf
  against `host` (Go's `Conn.VerifyHostname`; "tls: handshake did not
  verify certificate chain" when nothing was verified). `net_conn` is
  the underlying connection (Go's `NetConn`). `close_write` sends
  close_notify and shuts the connection's sending half (Go's
  `Conn.CloseWrite`); a later `write` is `Io("tls: protocol is
  shutdown")`.
- The server side (T1) is Go's `Server`, `Listen` and `NewListener`.
  `server(c, config)` takes over an accepted connection as `client` does
  a dialed one; the handshake runs on the first `read`, `write` or
  `handshake` (Go's lazy handshake, so one slow client does not hold up
  `accept`), bounded by the connection's deadlines and a cancellation
  point. `ServerConfig` holds Go's Config fields for a server:
  `certificates` (Go's getCertificate: the first the client supports is
  served, by its server name, signature schemes, curves and suites as
  `ClientHelloInfo.supports_certificate` checks, else the first; none is `Io("tls: no
  certificates configured")` at the handshake, and `listen` refuses it
  with Go's "tls: neither Certificates, GetCertificate, nor
  GetConfigForClient set in Config"), `next_protos` (ALPN, the server's
  order, none by default), `client_auth` and `client_cas` (the roots a
  client certificate verifies against). `state()` before the handshake
  has `handshake_complete` false and the rest empty; after it,
  `peer_certificates` are the client's. `close_write` before the
  handshake is `Io("tls: CloseWrite called before handshake complete")`.
  `TlsListener.accept` returns the connection before its handshake. On
  FakeNet `server` does no TLS, as `client`. Golden `tls_server` runs a
  listener with ALPN and client auth against `dial`, a handshake past its
  deadline and the errors, on every backend. Backends: native
  (std/native/llrt/tlssrv.xo, std/http's server code, linked only when a
  program reaches `server`) and Go (crypto/tls).
- Versions, suites and curves (T7) are Go's MinVersion, MaxVersion,
  CipherSuites and CurvePreferences, on `client`, `dial` and
  `ServerConfig`: 0 for a version is TLS 1.2 and 1.3 (a minimum below
  1.2 is 1.2, as Xo has no TLS 1.0 or 1.1); `cipher_suites` limits the
  TLS 1.2 suites (TLS 1.3's are always Go's three) and `curve_preferences`
  the key exchanges, each picked in Go's order whatever the list's (Go
  ignores the order since 1.24); an unknown ID is dropped. No common
  version is "tls: no supported versions satisfy MinVersion and
  MaxVersion" on the client and Go's alert text on the other end.
  `cipher_suites()` lists Go's 13 secure suites; `insecure_cipher_suites()`
  is empty, since Xo implements none of Go's insecure ones.
- `export_keying_material` (T9) is Go's ExportKeyingMaterial (RFC 5705;
  TLS 1.3's exporter, RFC 8446 7.5): `None` is Go's nil context, which
  TLS 1.2 tells apart from an empty one, and Go's errors are kept (a
  reserved label or a context of 64 KiB or more under TLS 1.2, TLS 1.2
  without Extended Master Secret, before the handshake). `ConnState`'s
  `tls_unique` is TLS 1.2's first Finished (RFC 5929; empty for TLS 1.3
  and for a resumption without Extended Master Secret). Both ends and
  Go's crypto/tls agree byte for byte (golden `tls_ekm`, and a native
  end against a Go end in each direction).
- `ClientConfig` (T6) is Go's Config for a client: `client_config` and
  `dial_config` take one where `client` and `dial` take named arguments
  (they stay, for the simple case). `verify_peer_certificate` gets the
  server's DER chain and the chains that verified it (none with
  `Verify.None`; `ChainOnly`'s with no name checked), after the normal
  verification; `verify_connection` then gets the `ConnState` so far
  (`handshake_complete` false). An Err fails the handshake with its text
  (an empty one with `tls: verify_peer_certificate failed` or `tls:
  verify_connection failed`) and sends bad_certificate. With
  `Verify.None` either one pins the connection. `certificates` are the
  client's: the first a CertificateRequest supports (its CAs and
  schemes) is sent, else none; `get_client_certificate` replaces that
  choice, given the request (`version`, `acceptable_cas`,
  `signature_schemes`); None sends no certificate. A `client_config`
  with `Verify.Full` and no `server_name` fails with Go's "tls: either
  ServerName or InsecureSkipVerify must be specified in the tls.Config",
  and so does `client` with an empty `host`. `ServerConfig`'s
  `verify_peer_certificate` runs when `client_auth` asks for a
  certificate (also when none was sent) and its `verify_connection` on
  every handshake, resumptions included, at Go's points. Golden
  `tls_verify` runs each hook on TLS 1.3 and 1.2.
- `get_certificate` and `get_config_for_client` (T5) are Go's
  GetCertificate and GetConfigForClient, given a `ClientHelloInfo` (the
  ClientHello's suites, server name, curves, point formats, schemes,
  ALPN protocols, versions and extension types, with the connection's
  addresses). `get_certificate` is asked when `certificates` is empty or
  the client sent a name; None falls back to `certificates`.
  `get_config_for_client` replaces the whole configuration for the rest
  of the handshake (its own `get_config_for_client` is not called);
  None keeps it. An Err fails the handshake with its text and sends
  internal_error; no certificate at all is "tls: no certificates
  configured" with unrecognized_name. `listen` accepts a configuration
  with either hook and no certificates. `supports_certificate` is Go's
  SupportsCertificate under Go's default Config: a common version, the
  server name, a signature scheme for the key, and for TLS 1.2 an ECDHE
  curve, the certificate's curve and a suite for its key, each with Go's
  reason. Golden `tls_certsel`.
- `key_log` (T8) is Go's KeyLogWriter: it gets each secret as an NSS
  key log line, newline ended (TLS 1.3's CLIENT_HANDSHAKE_TRAFFIC_SECRET,
  SERVER_HANDSHAKE_TRAFFIC_SECRET, CLIENT_TRAFFIC_SECRET_0 and
  SERVER_TRAFFIC_SECRET_0; TLS 1.2's CLIENT_RANDOM; nothing for a
  resumed TLS 1.2 handshake), as soon as the secret exists; an Err fails
  the handshake (`tls: failed to write to key log: MSG` on a TLS 1.2
  client, as Go's). It exposes the session's keys: for debugging only.
  Golden `tls_keylog`.
- Session tickets and resumption (T4, T3): a server issues tickets unless
  `session_tickets_disabled`; under `session_ticket_keys` the first key
  encrypts and every key decrypts (rotation by order, Go's
  SetSessionTicketKeys); with none, a `TlsListener` makes its own keys,
  rotated daily and kept a week, shared by its connections, and a bare
  `server` issues no tickets. A ticket carries the client's
  certificates and verified chains; a server resumes it as Go's
  checkForResumption does: a `client_auth` that requires a certificate
  only a session with one, `NoClientCert` only one without, the leaf not
  expired, and under `VerifyIfGiven` or `RequireAndVerify` a chain still
  valid that ends in one of `client_cas`. A client resumes through `session_cache`
  (keyed by `server_name`, else the remote address) unless its
  `session_tickets_disabled`; a cached session is offered only when Go's
  client would (its version offered, the leaf not expired, the name and
  chain verified again unless `Verify.None`, TLS 1.3's lifetime and suite
  hash), and dropped when it can no longer be. `state().did_resume`
  tells; a resumed connection reports the session's certificates and
  chains, skips `verify_peer_certificate` and runs `verify_connection`.
  Golden `tls_resume`.
- Typed errors (T12): a failure is still the `NetErr.Io` with Go's text;
  `err()` on either connection type gives the connection's first
  failure as a `TlsErr` whose `kind` is Go's error type: `RecordHeader`
  (a peer that does not speak TLS, an oversized record, a record of
  another version; the five header bytes) or `CertificateVerification`
  (the peer's certificates as sent and the x509 error, with its decision
  0643 kind). A Timeout is not a failure (the connection stays usable).
  `client`, `dial` and their config forms handshake at once and return
  no connection when it fails; `client_conn` is Go's tls.Client: the
  handshake runs at `handshake()` or the first read or write, and its
  Err repeats on every call. `close_write` before it is Go's "tls:
  CloseWrite called before handshake complete". Golden `tls_errors`.
- OCSP stapling and SCTs (T10): a client always asks for both;
  `with_ocsp_staple` and `with_signed_certificate_timestamps` give a
  server certificate what Go's OCSPStaple and SignedCertificateTimestamps
  give, sent when asked (TLS 1.3: the leaf's Certificate entry; TLS 1.2:
  CertificateStatus and the ServerHello). The client's `ConnState` has
  them as `ocsp_response` and `signed_certificate_timestamps` (again on
  a resumed connection); neither is checked, as Go's. Golden `tls_ocsp`.
- Encrypted Client Hello (T13, RFC 9849, as Go 1.26's crypto/tls): a
  client with `encrypted_client_hello_config_list` (an ECHConfigList,
  from the server's DNS HTTPS record) uses the first config whose KEM
  (DHKEM P-256, P-384, P-521, X25519; HPKE through std/hpke's
  algorithms) and suite it supports, sends the real hello encrypted in
  an outer hello named for the config's public name, and offers TLS 1.3
  alone; a malformed list is Go's "tls: malformed ECHConfigList", a
  max_version below TLS 1.3 Go's "tls: no supported versions satisfy
  MinVersion and MaxVersion", and a min_version below it Go's
  "MinVersion must be >= VersionTLS13 if EncryptedClientHelloConfigList
  is populated". A server accepts it with a key of
  `encrypted_client_hello_keys` (or `get_encrypted_client_hello_keys`'s)
  and answers with the inner hello's name; `state().ech_accepted` tells,
  on both sides. A server that rejects it (no key opens it, or no ECH)
  completes the outer handshake; the client checks the certificate
  against the public name (or runs `encrypted_client_hello_rejection_verify`),
  sends ech_required, and fails with `TlsErrKind.EchRejection` and the
  configs of the server's `send_as_retry` keys (empty when none: the
  server's signal that it has no ECH), text "tls: server rejected ECH".
  Not supported, as Go's client: an ML-KEM KEM (Go's crypto/hpke offers
  it; std/hpke does not yet). Golden `tls_ech`.
- QUIC (T14): `quic_client(ClientConfig)` and `quic_server(ServerConfig)`
  give a `QuicConn`, Go's QUICConn: the TLS 1.3 handshake of RFC 9001
  for a QUIC transport, which carries the handshake bytes in CRYPTO
  frames and protects packets with the secrets; no records, no
  ChangeCipherSpec, no session id. `start` begins it (a `min_version`
  below TLS 1.3 is refused, as is a second call); `next_event` gives
  Go's `QuicEvent`s in Go's order (`QuicEventKind`, `QuicEncryptionLevel`
  Initial, Early, Handshake, Application): consecutive bytes at one level
  are one WriteData, the Application read secret follows HandshakeDone,
  and after a failure one ErrorEvent (the events not yet taken dropped)
  then NoEvent. `handle_data(level, data)` takes the peer's bytes in any
  split (data at another level than the read level is an error that
  leaves the handshake as it was; a message over 65536 bytes, a
  KeyUpdate or a post-handshake CertificateRequest fail it).
  `set_transport_parameters` before `start` or on
  TransportParametersRequired (either side; a client without them asks
  before its hello). QUIC requires ALPN when `next_protos` is set (the
  server's no_application_protocol, the client's "tls: server did not
  select an ALPN protocol"). A server's tickets go only through
  `send_session_ticket` after HandshakeDone, once; `early_data: true`
  allows 0-RTT, and a client resuming such a ticket with the same suite
  and ALPN protocol gets the Early write secret (the server the read
  secret) or RejectedEarlyData. `close` gives the handshake's error, or
  `local error: tls: close notify` for one in progress. ResumeSession and
  StoreSession (Go's EnableSessionEvents) are not given. Golden
  `tls_quic` (Go's quic_test.go cases).

---

## 28. std/netip

Status: implemented on every backend (decision 0287, 2026-10-20): Go's
net/netip, ported (`std/netip.xo`, merged, decision 0597; Go's results on 3,323
address and prefix cases in `netip_test.xo`, and 4,700 AddrPort, Prefix,
Next, Prev, WithZone and Overlaps cases since 2026-11-11) and through net/netip on
the Go backend. Pure but for `lookup` (decision 0406: host's addresses
through `Net.lookup_host`, section 3.2).

```
struct Addr { bits: Int, hi: Int, lo: Int, zone: Str } derive Ord   // 32, 128, or 0; the 16 bytes as two words (top bit flipped, as Uuid); an IPv6 zone
struct Prefix { addr: Addr, len: Int }
struct AddrPort { addr: Addr, port: Int } derive Ord   // Go's AddrPort: the address, then the port
struct ParseErr { what: Str, input: Str, msg: Str, at: Bytes }   // Go's ParseError parts; display(): ParseAddr("1.2.3"): IPv4 address too short

pub fn parse_addr(s: Str) -> Addr ! ParseErr
pub fn parse_prefix(s: Str) -> Prefix ! ParseErr
pub fn addr_from_bytes(b: Bytes) -> Addr?      // 4 or 16 bytes
pub fn lookup(n: Net, host: Str) -> List[Addr] ! NetErr uses net.dial   // decision 0406
fn (a: Addr) is_4() -> Bool                   // also is_6, is_4in6, is_loopback, is_private,
                                              // is_unspecified, is_link_local_unicast, is_multicast,
                                              // is_global_unicast, is_interface_local_multicast,
                                              // is_link_local_multicast
fn (a: Addr) unmap() -> Addr
fn (a: Addr) bytes() -> Bytes                 // 4 or 16 bytes (AsSlice)
fn (a: Addr) display() -> Str                 // 1.2.3.4, 2001:db8::1, ::ffff:1.2.3.4, fe80::1%eth0
fn (p: Prefix) contains(a: Addr) -> Bool
fn (p: Prefix) masked() -> Prefix
fn (p: Prefix) display() -> Str
pub fn parse_addr_port(s: Str) -> AddrPort ! ParseErr   // 1.2.3.4:80, [2001:db8::1]:443 (Go's ParseAddrPort)
pub fn split_host_port(hostport: Str) -> (Str, Str) ! ParseErr  // Go's net.SplitHostPort: a name or IP literal, any %zone kept
pub fn join_host_port(host: Str, port: Str) -> Str   // Go's net.JoinHostPort: [host]:port when host has a colon
pub fn addr_port(addr: Addr, port: Int) -> AddrPort      // AddrPortFrom (port as uint16)
fn (p: AddrPort) display() -> Str             // 1.2.3.4:80, [fe80::1%eth0]:22
fn (a: Addr) prefix(bits: Int) -> Prefix ! ParseErr     // Addr.Prefix: masked, zone dropped
fn (a: Addr) next() -> Addr?                  // also prev(); None past the family's range
fn (a: Addr) with_zone(zone: Str) -> Addr     // IPv6 only, as Go
pub fn prefix_from(addr: Addr, bits: Int) -> Prefix?    // PrefixFrom: not masked; None out of range
fn (p: Prefix) bits() -> Int                  // -1 when invalid; also is_valid(), is_single_ip(), overlaps(o)
fn (a: Addr) bit_len() -> Int                 // BitLen: 32, 128, or 0 for the zero Addr
fn (a: Addr) as4() -> Bytes?                  // As4: None where Go panics (zero Addr, IPv6)
fn (a: Addr) as16() -> Bytes                  // As16: 16 bytes, zone dropped
fn (a: Addr) text() -> Str                    // MarshalText: display, "" for the zero Addr; also AddrPort, Prefix
fn (a: Addr) binary() -> Bytes                // MarshalBinary: 0, 4, or 16 + zone bytes; also AddrPort, Prefix
pub fn addr_from_text(s: Str) -> Addr ! ParseErr          // UnmarshalText: "" is the zero Addr
pub fn addr_from_binary(b: Bytes) -> Addr ! ParseErr      // UnmarshalBinary; also addr_port_from_*, prefix_from_*
pub struct HardwareAddr { pub bytes: Bytes } derive Ord   // Go's net.HardwareAddr
pub fn parse_mac(s: Str) -> HardwareAddr ! ParseErr       // Go's net.ParseMAC: 6, 8 or 20 bytes
fn (a: HardwareAddr) display() -> Str         // 00:00:5e:00:53:01 (Go's HardwareAddr.String)
```

- Parsing is Go's ParseAddr and ParsePrefix, errors included: IPv4
  without leading zeros, IPv6 with `::`, an embedded IPv4, and zones (not
  in a prefix). An IPv4 address is kept as `::ffff:a.b.c.d` in the words
  `hi` and `lo`, with `bits` 32; `==` and the order are Go's (`Compare`:
  the bit length, the bytes, then the zone).
- Migration (decision 0485, Breaking): `Addr` has two words instead of the
  field `ip: Bytes`, so an address is three words and a zone with no
  allocation. A program that read `a.ip` reads `a.bytes()` (4 bytes for
  IPv4, 16 for IPv6, Go's `AsSlice`; `ip` was always 16) and builds an
  address from bytes with `netip.addr_from_bytes(b)`.
- Encodings (task #1740) are Go's: `text` and `*_from_text` are
  MarshalText and UnmarshalText (the empty text is the zero value),
  `binary` and `*_from_binary` are MarshalBinary and UnmarshalBinary
  (an AddrPort adds its port as 2 little-endian bytes; a Prefix adds its
  length as a byte, 255 for an invalid one, and drops the zone; a
  Prefix decoded with a length past its family's is invalid, `len` -1,
  not an error). A wrong length is `ParseErr` "unexpected slice size".
  Go's AppendText and AppendBinary are not ported: write `text()` or
  `binary()` to a builder.
- `parse_mac` takes Go's forms: pairs separated by ':' or '-', groups
  of four separated by '.', or pairs with no separator (go1.26), for an EUI-48, EUI-64 or 20 byte InfiniBand
  address; anything else is `ParseErr` "address S: invalid MAC address".
  `display` is lower case pairs with ':' ("" for no bytes).
- A typical use, the client address behind trusted proxies:
  `trusted.any(fn(p) { p.contains(peer) })`.

## 29. std/smtp

Status: implemented (decision 0290, 2026-10-20) on every backend: Go's
net/smtp SendMail as one call, on the program's own connection (so
FakeNet's raw connections serve its tests, decision 0292); build the
message with std/mail's `compose` (25).

```
struct SmtpErr { code: Int, msg: Str }                  // the server's reply, or code 0; displays `CODE MSG`, or MSG for code 0 (decision 0358)
enum Auth { None, Plain(user: Str, password: Secret[Str]), CramMd5(user: Str, secret: Secret[Str]) }
enum Security { StartTls, Tls, None } derive Display

fn send(net: Net, addr: Str, from: Str, to: List[Str], msg: Bytes,
        auth: Auth = Auth.None, security: Security = Security.StartTls,
        roots: Bytes = b"", hello: Str = "localhost") -> () ! SmtpErr uses net.dial

fn check(net: Net, addr: Str,
         auth: Auth = Auth.None, security: Security = Security.StartTls,
         roots: Bytes = b"", hello: Str = "localhost") -> () ! SmtpErr uses net.dial
```

- The steps are SendMail's: the greeting, EHLO (HELO when refused),
  STARTTLS, AUTH, `MAIL FROM:<from>` (with ` BODY=8BITMIME` and
  ` SMTPUTF8` when offered), `RCPT TO:<to>` for each, DATA with the
  message dot stuffed and in CRLF lines, QUIT. A reply with another code
  than expected is `SmtpErr{code, msg}` with the server's text (a
  multi-line reply's lines joined by `\n`).
- `Security.StartTls` (the default) requires the server's STARTTLS
  (`smtp: server doesn't support STARTTLS` otherwise) and verifies the
  host name through std/tls (against `roots`, a PEM bundle, when given);
  `Tls` is TLS from the first byte (port 465); `None` is plain text and
  is refused unless the host is `localhost` or a loopback address
  (owner, decision 0290).
- Go's checks and texts: a CR or LF in `from`, an address, or `hello` is
  `smtp: A line must not contain CR or LF`; PLAIN over plain text to a
  host that is not loopback is `unencrypted connection`; AUTH to a server
  that does not offer it is `smtp: server doesn't support AUTH`.
- `check` runs the same checks without sending a message: the greeting,
  EHLO (HELO when refused), STARTTLS, AUTH when auth is not None, and
  QUIT; its arguments and errors are `send`'s, and no MAIL, RCPT or DATA
  is sent.
- Tests: golden test_smtp (a fake server on FakeNet, every backend),
  with CRAM-MD5 checked against net/smtp's auth_test vector.
## 30. std/template

Status: implemented on every backend (decision 0299, 2026-10-21): Go's
text/template, run by the Go backend itself (`std/rt/template.go`) and
ported natively (`std/native/template.xo`: lexer, parser, executor, the
built in functions, and fmt's printing); Go's output and error texts on
205 templates (`template_test.xo`) and golden `template_basic`.

```
struct TemplateErr { msg: Str }                          // Go's texts; displays the message (decision 0358)
type TemplateFn = fn(List[json.Value]) -> json.Value ! Str      // a template function (FuncMap, decision 0408)
struct Template { name: Str, sources: List[(Str, Str)], left: Str = "{{", right: Str = "}}", missing_key_error: Bool = false, funcs: Map[Str, TemplateFn] = {}, parsed: Parsed }

pub fn parse(name: Str, src: Str, left: Str = "{{", right: Str = "}}", funcs: Map[Str, TemplateFn] = {}) -> Template ! TemplateErr
pub fn parse_html(name: Str, src: Str, left: Str = "{{", right: Str = "}}", funcs: Map[Str, TemplateFn] = {}) -> Template ! TemplateErr   // html/template: contextual autoescaping (decision 0408)
fn (t: Template) add(name: Str, src: Str) -> Template ! TemplateErr
fn (t: Template) missing_key(error: Bool) -> Template
fn (t: Template) render(data: json.Value) -> Str ! TemplateErr
fn (t: Template) render_named(name: Str, data: json.Value) -> Str ! TemplateErr

pub fn html(s: Str) -> json.Value      // trusted content (decision 0408): json.Value.Trusted("html", s); Go's template.HTML
pub fn css(s: Str) -> json.Value       // CSS
pub fn js(s: Str) -> json.Value        // JS
pub fn jsstr(s: Str) -> json.Value     // JSStr
pub fn url(s: Str) -> json.Value       // URL
pub fn attr(s: Str) -> json.Value      // HTMLAttr
pub fn srcset(s: Str) -> json.Value    // Srcset
```

- `Template.parsed` is an opaque `Parsed` (std internal state, decision 0319): `parse` and `add` fill it with the parsed trees, which only the native implementation reads, so a render does not parse the sources again. A program does not build or read it; the Go backend leaves it empty.

- The data is a `json.Value` (5.1; `json.to_value(x)` for a type that
  derives Json). The template sees it as Go sees `encoding/json` data:
  numbers are int64 (an Int) or float64, objects `map[string]interface
  {}` (`.name` is a field, `index` an element; `range` and printing in
  sorted key order), arrays `[]interface {}`, null a nil.
- Everything of text/template: text and actions, `{{- ` and ` -}}` trim
  markers, comments, variables (`$x := `, `$x = `), pipelines, `if`,
  `else if`, `range` (lists, objects, integers, `break`, `continue`,
  `else`), `with`, `define`, `template`, `block`, constants (booleans,
  strings, numbers including hex, runes, and complex), and the built in
  functions `and`, `or`, `not`, `len`, `index`, `slice`, `eq`, `ne`, `lt`,
  `le`, `gt`, `ge`, `print`, `println`, `printf` (fmt's verbs and flags),
  `html`, `js`, `urlquery`, and `call` (no function values in JSON data,
  so `call` always fails). A missing field prints `<no value>`;
  `missing_key(true)` makes it an error.
- Custom functions (Go's FuncMap, decision 0408) are `parse`'s `funcs`:
  a name the templates call as they call a built in one (`{{upper .s}}`,
  `{{.s | upper}}`); the set's `add`ed templates see them too. A function
  gets its arguments as json.Values (the data's values, a constant as its
  value, a missing field as Null) and returns the value the template
  prints or passes on; an Err is Go's `error calling NAME: text`. A name
  neither built in nor in `funcs` is the parse error `function "x" not
  defined`. Functions are pure (`TemplateFn` has no effects).
- The html mode (`parse_html`, decision 0408) is Go's html/template:
  the same language, with every action's output escaped for the context
  it lands in (HTML text, RCDATA, an attribute name or value, a URL and
  its query, JavaScript code, strings, template literals and regexps,
  CSS and its strings and `url()`; comments are dropped), Go's context
  machine ported (context.go, transition.go, the escapers of html.go,
  attr.go, url.go, js.go, css.go, and the walk over the parsed trees of
  escape.go, all in `std/native/template.xo`);
  the Go backend runs html/template. The escaping errors are render's,
  as Go's are Execute's: a template ending inside a tag or script
  (`html/template:t: ends in a non-text context: {stateJS ...}`),
  branches ending in different contexts (`html/template:t:1:5: {{if}}
  branches end in different contexts: ...`), an action in an ambiguous
  part of a URL, a predefined escaper (`html`, `urlquery`) in a pipeline
  (`predefined escaper "html" disallowed in template`), an unfinished
  JS escape or regexp charset, a `/` that could start a division or a
  regexp. Go's TestEscape (the cases over Go's data as JSON, generated
  by a Go program), TestErrors and TestEscapeSet, and the escapers' own tests, are in
  `template_test.xo`.
- Trusted content (decision 0408): `template.html(s)` and the six other
  constructors make a `json.Value.Trusted` the html mode passes through
  unescaped in its own context (an `html` value in HTML text, a `url` in
  an attribute's URL, a `js` in a script) and escapes as text in any
  other (an `html` value in an attribute is its text with the tags
  stripped, as Go does); a template parsed with `parse` prints its
  string. Decoded JSON never makes one: `{"$html": "<script>"}` is an
  object and renders escaped.
- Errors are Go's: parse errors `template: t:1: function "nope" not
  defined`, execution errors `template: t:1:7: executing "t" at
  <.name.x>: can't evaluate field x in type interface {}`.
- `render` parses the set again each time (a parsed set is not a value
  yet); parse once with `parse` to check a template early.

## 31. std/embed

Files embedded at build time (decision 0304; core 3.1): a constant
`const SITE: embed.Dir = embed("static")` holds every file the path or
glob names, keyed by its slash path relative to the directory of the
declaring file (`static/index.html`), as Go's embed.FS. The checker fills
the Dir in; a program does not build one. Its methods read the data in
the binary and need no capability:

```
struct Dir { files: Map[Str, Bytes] }
fn (d: Dir) read(path: Str) -> Bytes?
fn (d: Dir) read_text(path: Str) -> Str?     // None also when not valid UTF-8
fn (d: Dir) contains(path: Str) -> Bool
fn (d: Dir) paths() -> List[Str]             // sorted
fn (d: Dir) sub(dir: Str) -> Dir             // the files under dir, keyed relative to it
fn (d: Dir) len() -> Int
fn (d: Dir) fs() -> Fs                       // a read-only Fs over the files
```

A single file embeds as a `Str` or `Bytes` constant instead (core 3.1).

`d.fs()` serves code written against `Fs` (a static file handler, a
template loader; decision 0307 makes it an `Fs` on the native backends).
Paths are relative to the Dir's keys; `/`, `.`, and a leading `./` name
the root, and a path that climbs above it is `NotFound`. Directories are
the ones the files' paths imply. `read`, `read_text` (`Io` when not valid
UTF-8), `stat` (size, `modified` the Unix epoch), `exists`, `read_dir`,
`walk`, `glob` (as `Fs.glob`), `mode` (0o444, directories 0o555),
`read_link` (always `None`), `sub`, `cwd_path` (`/` and the sub
directory), `read_only` and `write_only` (which denies reads) work as on
the real Fs; `write`, `create_temp`, `rename`, `remove`, `remove_all`,
`create_dir_all`, `set_modified`, `append`, `copy`, `set_mode`,
`symlink`, `lock`, `try_lock`, and `open` (no stream over embedded bytes
yet: read the whole file) are `FsErr.Denied`. Nothing needs a capability
beyond the `uses fs.read` that calling an `Fs` method states.

## 32. std/compress

Status: implemented on every backend (decision 0305, 2026-10-21), over
whole buffers and streaming; `http.gzip_responses` of 0305 follows. Go's compress/gzip, compress/flate,
and compress/zlib: the Go backend calls them, and the native backends
port them (std/native/llrt/flate.xo, which std/archive uses too). Every
level writes the bytes Go's writers write, and the decoders give Go's
output or Go's error. Pure.

```
enum Level { NoCompression, BestSpeed, Default, BestCompression, HuffmanOnly, Of(n: Int) }
struct CompressErr { msg: Str }   // Go's texts; displays as msg

pub fn gzip(data: Bytes, level: Level = Level.Default) -> Bytes
pub fn gunzip(data: Bytes, max_size: Int = 1073741824) -> Bytes ! CompressErr
struct GzipHeader { name: Str = "", comment: Str = "", extra: Bytes = b"", mtime: Int = 0, os: Int = 255 }  // gzip.Header
pub fn gzip_with(data: Bytes, header: GzipHeader, level: Level = Level.Default) -> Bytes ! CompressErr
pub fn gzip_header(data: Bytes) -> GzipHeader ! CompressErr      // the first member's header
pub fn deflate(data: Bytes, level: Level = Level.Default, dict: Bytes = b"") -> Bytes       // raw RFC 1951
pub fn inflate(data: Bytes, max_size: Int = 1073741824, dict: Bytes = b"") -> Bytes ! CompressErr
pub fn zlib(data: Bytes, level: Level = Level.Default, dict: Bytes = b"") -> Bytes          // RFC 1950
pub fn unzlib(data: Bytes, max_size: Int = 1073741824, dict: Bytes = b"") -> Bytes ! CompressErr
enum LzwOrder { LSB, MSB }  // compress/lzw bit order
fn lzw_encode(data: Bytes, order: LzwOrder, lit_width: Int) -> Bytes ! CompressErr  // Go's compress/lzw writer over a whole buffer
fn lzw_decode(data: Bytes, order: LzwOrder, lit_width: Int, max_size: Int = 1073741824) -> Bytes ! CompressErr  // Go's compress/lzw reader

enum Format { Gzip, Deflate, Zlib }
struct Compressor {}                     // move only (core 5.3)
pub fn compressor(format: Format, level: Level = Level.Default, dict: Bytes = b"") -> Compressor
fn (var c: Compressor) write(data: Bytes) -> Bytes   // the output ready so far (may be empty)
fn (var c: Compressor) flush() -> Bytes              // everything so far: Go's Flush, a sync block
fn (var c: Compressor) finish() -> Bytes             // the rest and the trailer; moves c
struct Decompressor {}                   // move only
pub fn decompressor(format: Format, max_size: Int = 1073741824, dict: Bytes = b"") -> Decompressor
fn (var d: Decompressor) write(data: Bytes) -> Bytes ! CompressErr
fn (var d: Decompressor) finish() -> Bytes ! CompressErr      // the rest; moves d
```

- Streaming is push style: bytes in and bytes out, with no I/O of its own,
  so it fits a `Stream`, an `http.BodyWriter`, or a file read in pieces.
- **Compressor.** The concatenation of a Compressor's outputs is the bytes
  Go's Writer writes for the same Write, Flush and Close calls. `flush`
  and `finish` return everything up to that point on every backend.
  Between them, how much a `write` returns may differ by backend: Go's
  bit writer buffers up to 240 bytes.
- **Decompressor.** The concatenation of a Decompressor's outputs is what
  `gunzip`, `inflate`, or `unzlib` gives for the whole input.
  - How much a `write` returns may differ by backend. Natively it is
    everything decoded from the input so far (a block in progress goes on
    from its last whole symbol at the next `write`, so feeding one long
    block in small writes costs linear time); input after the stream's
    end is not read. On the Go backend it is
    what Go's reader returns, which can hold a member's last block until
    the next member or the end.
  - `finish` returns the rest, or `unexpected EOF` if the stream did not
    end.
  - More than `max_size` bytes in all is an error at once.
  - An error is kept: every later `write` and `finish` returns the first
    error without decoding, as Go's readers do.
  - One `write` returns everything its input completes, so its output is
    bounded by `max_size`, not by the size of the write (DEFLATE gives up
    to about 1032 bytes a byte). A caller that must bound each step feeds
    small writes, as std/http's client does (4 KiB at a time); a write
    bounded by a caller's buffer, as Go's `Read`, is planned for 0.52.

- `Level.Of(n)` is Go's level n, -2 (HuffmanOnly) to 9 (BestCompression);
  outside that range it is a fault (`compress: invalid compression level
  12: want value in range [-2, 9]`). `Default` is 6.
- `gzip` writes no name and no time, so the output depends only on the
  data and the level. `gzip_with` writes a header's fields as Go's
  gzip.Writer does with its Header set (name and comment Latin-1, every
  rune 1 to 255, else `gzip.Write: non-Latin-1 header string`; an extra
  of more than 65535 bytes is `gzip.Write: Extra data is too large`;
  mtime in Unix seconds, 0 for none). `gzip_header` reads the first
  member's header as gzip.NewReader does, without its body.
- `dict` is a preset dictionary (Go's flate.NewWriterDict and
  NewReaderDict, zlib.NewWriterLevelDict and NewReaderDict): the data
  may refer back into its last 32 KB, and the reader must be given the
  same one. Levels 2 to 9 use it; store, BestSpeed and HuffmanOnly
  ignore it, as Go's writers do. zlib's header names it (FDICT and its
  Adler-32); `unzlib` with another dictionary is `zlib: invalid
  dictionary` (Go's ErrDictionary), and a dictionary is ignored when
  the header names none. An empty `dict` is none, so zlib's header
  never names the empty dictionary (Go's does for a non-nil empty
  one). Gzip has no dictionary: a non-empty `dict` with `Format.Gzip`
  is a fault. `gunzip` reads every concatenated member, as Go's
  multistream reader does.
- The decoders stop at `max_size` (default 1 GiB) with
  `gzip: output exceeds max_size (N bytes)` (`flate:`, `zlib:`). Go has
  no limit; this is Go's reader through `io.LimitReader(r, max_size + 1)`,
  so an error found within the first max_size + 1 bytes of output (a bad
  checksum, a truncated stream) is reported in its place. Pass an
  explicit limit for untrusted input: a few KB of gzip can expand to
  gigabytes.
- Errors are Go's: `gzip: invalid header`, `gzip: invalid checksum`,
  `flate: corrupt input before offset N`, `zlib: invalid header`,
  `zlib: invalid checksum`, `zlib: invalid dictionary` (a preset
  dictionary other than the empty one), `unexpected EOF`, and `EOF` for
  an empty gzip input.
- Tests: internal/stdtest/testdata/corpus/compress (`go run
  ./scripts/stdcorpus compress`): 720 writes over every level and format
  against Go's bytes, 160 Compressors with Go's chunked writes and
  flushes, and 431 Go-written, corrupted, bounded, and bomb streams
  against Go's results, whole and fed to a Decompressor in pieces.

## 33. std/big

Status: implemented on every backend (decision 0311, 2026-10-21).
Natively, multiplication is Karatsuba and division recursive
(Burnikel-Ziegler) from 40 words, as Go's thresholds, and parsing a
power-of-two base is linear. Go's math/big Int as
an immutable value: the Go backend calls math/big, and the native
backends port its nat arithmetic (std/native/big.xo). Every operation
gives Go's result. Variable time: not for secrets. Pure, but for
`random_below` and `random_prime`, which read the `Rand` (std.md 3.4): the
Go backend runs Go's crypto/rand loops over its bytes, so a seeded `Rand`
gives the same number on every backend.

```
struct BigInt { key: List[Int] } derive Eq, Ord, Hash, Json(via: json.Number, to: int_marshal, from: int_unmarshal)   // build with the functions, not a literal; JSON as Go's bare number
struct BigErr { msg: Str }
pub fn from_int(n: Int) -> BigInt
pub fn parse(s: Str, base: Int = 10) -> BigInt ! BigErr    // Go's SetString; base 0 reads prefixes and _
pub fn int_marshal(x: BigInt) -> json.Number          // MarshalJSON: base 10 digits
pub fn int_unmarshal(n: json.Number) -> BigInt ! BigErr   // UnmarshalJSON: `math/big: cannot unmarshal "1.5" into a *big.Int`
pub fn from_bytes(b: Bytes) -> BigInt                      // unsigned big-endian
pub fn random_below(r: Rand, max: BigInt) -> BigInt uses rand          // Go's crypto/rand.Int; faults unless max > 0
pub fn jacobi(x: BigInt, y: BigInt) -> Int                 // Go's Jacobi: y odd, else a fault
pub fn random_prime(r: Rand, bits: Int) -> BigInt ! BigErr uses rand  // Go's crypto/rand.Prime; Err below 2 bits
fn (x: BigInt) add(y: BigInt) -> BigInt        // also sub, mul
fn (x: BigInt) quo(y: BigInt) -> BigInt        // also rem, div, mod
fn (x: BigInt) quo_rem(y: BigInt) -> (BigInt, BigInt)   // (quo, rem); div_mod gives (div, mod)
fn (x: BigInt) exp(y: BigInt, m: BigInt? = None) -> BigInt
fn (x: BigInt) gcd(y: BigInt) -> BigInt
fn (x: BigInt) mod_inverse(m: BigInt) -> BigInt?
fn (x: BigInt) sqrt() -> BigInt                // also neg, abs, not
fn (x: BigInt) sign() -> Int                   // -1, 0 or 1
fn (x: BigInt) cmp(y: BigInt) -> Int           // -1, 0 or 1 as x <, ==, > y; also cmp_abs
fn (x: BigInt) lsh(n: Int) -> BigInt           // also rsh
fn (x: BigInt) and(y: BigInt) -> BigInt        // also or, xor, and_not
fn (x: BigInt) bit(i: Int) -> Int              // 0 or 1
fn (x: BigInt) bit_len() -> Int                // also trailing_zeros
fn (x: BigInt) probably_prime(n: Int) -> Bool
fn (x: BigInt) text(base: Int = 10) -> Str
fn (x: BigInt) bytes() -> Bytes                // |x| big-endian
fn (x: BigInt) fill_bytes(len: Int) -> Bytes
fn (x: BigInt) to_int() -> Int?
fn (x: BigInt) to_float() -> Float
fn (x: BigInt) to_big_float(prec: Int = 0) -> BigFloat   // SetInt: 0 is max(bit length, 64)

// BigFloat (decision 0602): Go's big.Float as an immutable value
enum RoundingMode { ToNearestEven, ToNearestAway, ToZero, AwayFromZero, ToNegativeInf, ToPositiveInf }
enum Accuracy { Below, Exact, Above }
struct BigFloat { prec: Int, mode: RoundingMode, acc: Accuracy, form: Int, neg: Bool, mant: BigInt, exp: Int } derive Eq, Hash, Json(via: Str, to: float_marshal, from: float_unmarshal)
pub fn from_float(x: Float, prec: Int = 0) -> BigFloat     // NewFloat (53 bits), SetFloat64; NaN faults
pub fn float_from_int(n: Int, prec: Int = 0) -> BigFloat   // SetInt64 (64 bits)
pub fn inf(neg: Bool) -> BigFloat
pub fn parse_float(s: Str, base: Int = 0, prec: Int = 0, mode: RoundingMode = RoundingMode.ToNearestEven) -> BigFloat ! BigErr
pub fn float_marshal(x: BigFloat) -> Str                // MarshalText: text('g', -1), the JSON string
pub fn float_unmarshal(s: Str) -> BigFloat ! BigErr     // UnmarshalText: parse_float at 64 bits, Go's error text
fn (x: BigFloat) add(y: BigFloat, prec: Int = 0) -> BigFloat   // also sub, mul, quo
fn (x: BigFloat) sqrt(prec: Int = 0) -> BigFloat               // also neg, abs
fn (x: BigFloat) cmp(y: BigFloat) -> Int
fn (x: BigFloat) with_prec(prec: Int) -> BigFloat             // SetPrec; also with_mode
fn (x: BigFloat) mul_pow2(e: Int) -> BigFloat                 // SetMantExp(x, e)
fn (x: BigFloat) mant_exp() -> (BigFloat, Int)
fn (x: BigFloat) prec() -> Int        // also min_prec, mode, acc, sign, signbit, is_inf, is_int
fn (x: BigFloat) to_int() -> (Int, Accuracy)           // Int64
fn (x: BigFloat) to_float() -> (Float, Accuracy)       // Float64
fn (x: BigFloat) to_big() -> (BigInt?, Accuracy)       // Int; None for an infinity
fn (x: BigFloat) text(format: Int, prec: Int) -> Str   // Text: 'e' 'E' 'f' 'g' 'G' 'b' 'p' 'x'
fn (x: BigFloat) to_rat() -> (BigRat?, Accuracy)       // Rat; None for an infinity

// BigRat (decision 0608): Go's big.Rat as an immutable value, in lowest terms
struct BigRat { a: BigInt, b: BigInt } derive Eq, Hash, Json(via: Str, to: rat_marshal, from: parse_rat)
pub fn rat(a: BigInt, b: BigInt) -> BigRat           // SetFrac; b == 0 faults
pub fn rat_from_int(n: Int) -> BigRat                // SetInt64; BigInt.to_rat() is SetInt
pub fn rat_from_float(x: Float) -> BigRat?           // SetFloat64, exact; None for NaN and infinities
pub fn parse_rat(s: Str) -> BigRat ! BigErr          // SetString; UnmarshalText's error text
pub fn rat_marshal(x: BigRat) -> Str                 // MarshalText: rat_text, the JSON string
fn (x: BigRat) add(y: BigRat) -> BigRat              // also sub, mul, quo (y == 0 faults)
fn (x: BigRat) inv() -> BigRat                       // 0 faults; also neg, abs
fn (x: BigRat) num() -> BigInt                       // also denom (> 0), sign, cmp, is_int
fn (x: BigRat) to_float() -> (Float, Bool)           // Float64 and exact
fn (x: BigRat) float_prec() -> (Int, Bool)           // FloatPrec
fn (x: BigRat) text() -> Str                         // String "a/b"; rat_text is RatString
fn (x: BigRat) float_text(prec: Int) -> Str          // FloatString
fn (x: BigRat) to_big_float(prec: Int = 0, mode: RoundingMode = RoundingMode.ToNearestEven) -> BigFloat   // SetRat
```

- **The type is `BigInt`.** `Int` is predeclared (core 1.4), so Go's
  `big.Int` is `big.BigInt` here.
- **Order.** `<`, `==`, sorting, and Map keys use the derived Eq, Ord,
  and Hash. These are the numbers' order and equality, because `key`
  encodes the sign and limbs in order: zero is [0]; a number of n limbs
  is n (-n when negative), then its limbs from the most significant, each
  xor 2^63 (xor 2^63 - 1 when negative).
- **Division.** `quo` and `rem` truncate (Go's Quo and Rem). `div` and
  `mod` are Euclidean (Go's Div and Mod). A zero divisor is a fault, as
  is a zero modulus in `mod_inverse`.
- **Bitwise operations** act on two's complement, as Go's do. `rsh`
  rounds toward negative infinity.
- **`exp`** follows Go's Exp, including the sign rule for a negative base.
  With m, a negative exponent uses the inverse, and a missing inverse is
  a fault where Go returns nil.
- **`probably_prime`** runs Go's checks, Miller-Rabin with base 2, and
  the extra strong Lucas test (Baillie-PSW). Go's n extra rounds use
  pseudorandom bases; natively they use the first primes. No input is
  known where the two answers differ.
- **Json.** BigInt does not derive Json, which would write its key. Use
  `text` and `parse`.
- **BigFloat** (decision 0602) is Go's big.Float: a precision in bits
  (0 to 2^32 - 1), a rounding mode, the accuracy of the operation that
  made it, and a value that is zero, finite or infinite with a sign
  (-0 and -Inf exist, NaN does not). A finite value is `mant` (odd)
  times 2^(exp - mant.bit_len()), so `exp` is Go's exponent. An
  operation's result has precision `prec` when given, else Go's
  `new(Float)` default (max of the operands' for add, sub, mul and quo;
  the operand's for sqrt), and the receiver's rounding mode. The
  operations Go panics on with ErrNaN (Inf - Inf, 0 * Inf, 0/0, Inf/Inf,
  the root of a negative number, a NaN Float) fault with its text.
  Rounding, Sqrt's Newton iteration, parsing's powers of five and the
  shortest decimal text are Go's, so every result, accuracy and text is
  Go's; `display` is Go's String(), `text('g', 10)`. `Format` is `text`.
- **BigRat** (decision 0608) is Go's big.Rat: `a/b` kept in lowest terms
  with `b > 0` (1 for an integer), so `==` and Hash are numeric. Go's
  panics (a zero denominator, `quo` by zero, `inv` of zero) fault with
  `division by zero`. `parse_rat` reads what SetString reads (`a/b`, the
  denominator's lone `0` prefix octal, or a number with a base prefix,
  fraction and `e` or `p` exponent, limited as Go limits it) and fails
  with UnmarshalText's text. `float_text` rounds the last digit half away
  from zero; `display` is `text`. There is no Ord: compare with `cmp`.
- **Tests.**
  - Golden `big_basic` on every backend.
  - A Go-generated corpus of 2,600 operations on operands up to 1,500
    bits, plus Go's SetString on valid and invalid texts
    (internal/stdtest/testdata/corpus/big, scripts/stdcorpus big).
  - Go-generated corpora for BigFloat (scripts/stdcorpus bigfloat) and
    BigRat (scripts/stdcorpus bigrat: 5,200 rows of arithmetic, Float64,
    FloatPrec, the texts, SetFrac, SetFloat64, SetString, SetRat and
    Float.Rat).

## 34. std/xml

Status: implemented on every backend (decision 0314, 2026-10-21): stage
1, tokens and a tree, and stage 2, `derive Xml` (decision 0315, below). Go's encoding/xml: the Go backend calls it, and the
native backends port its Decoder and Encoder (std/native/xml.xo). The
tokens, trees, encodings, and errors are Go's. Pure.

```
struct Name { space: Str, local: Str } derive Eq, Ord, Hash
struct Attr { name: Name, value: Str }
enum Token { Start(name, attrs), End(name), Text(s), Comment(s), ProcInst(target, inst), Directive(s) }
struct XmlErr { line: Int, msg: Str }   // line > 0: displays as Go's "XML syntax error on line N: MSG"
pub fn tokens(text: Str, strict: Bool = true, default_space: Str = "") -> List[Token] ! XmlErr
pub fn raw_tokens(text: Str) -> List[Token] ! XmlErr
struct Reader {}                                              // tokens one at a time (decision 0463)
pub fn reader(text: Str, strict: Bool = true, default_space: Str = "") -> Reader
pub fn raw_reader(text: Str) -> Reader
fn (var r: Reader) next() -> Token? ! XmlErr                  // None at the end of the input
struct Stream[fx: Effects] {}                                 // Go's NewDecoder over an io.Reader
pub fn stream[fx: Effects](src: fn() -> Bytes? ! Str uses fx, strict: Bool = true, default_space: Str = "") -> Stream[fx]
pub fn raw_stream[fx: Effects](src: fn() -> Bytes? ! Str uses fx) -> Stream[fx]
fn (var s: Stream[fx]) next() -> Token? ! XmlErr uses fx      // calls src as it needs bytes
struct Writer {}                                              // Go's Encoder, tokens one at a time
pub fn writer(indent: Str = "") -> Writer                     // Indent("", indent)
fn (var w: Writer) token(t: Token) -> () ! XmlErr             // EncodeToken
fn (var w: Writer) element(e: Element) -> () ! XmlErr         // e's tokens, as encode writes them
fn (var w: Writer) take() -> Str                              // the text since the last take (Flush)
fn (var w: Writer) close() -> () ! XmlErr                     // Close
struct Element { name: Name, attrs: List[Attr], children: List[Node] }
enum Node { Elem(e), Text(s), Comment(s), ProcInst(target, inst), Directive(s), Raw(s) }   // Raw: written as is by encode (derive Xml's text)
pub fn parse(text: Str, strict: Bool = true, default_space: Str = "") -> Element ! XmlErr
fn (e: Element) attr(local) -> Str?;  child(local) -> Element?;  children_named(local);  text() -> Str
fn (e: Element) encode(indent: Str = "") -> Str ! XmlErr
pub fn escape(s: Str) -> Str
pub fn escape_to(var out: StrBuilder, s: Str)
pub fn encode_value[T: Xml](v: T, indent: Str = "") -> Str ! XmlErr   // Go's Marshal, MarshalIndent
pub fn decode[T: Xml](text: Str) -> T ! XmlErr                         // Go's Unmarshal; "exceeded max depth" for an element 10000 deep
```

- `default_space` is Go's Decoder.DefaultSpace: the namespace URL of an
  unprefixed element name when no default `xmlns` is in scope (prefixed
  names, attributes, and a subtree with `xmlns="..."` keep their own);
  raw_tokens and raw_reader do not translate names and take no default.

- `tokens` is Go's Decoder.Token until EOF:
  - names are resolved against `xmlns` and `xmlns:p` (`space` holds the
    URL), and start and end tags are matched;
  - entities and CDATA are decoded, and `\r\n` becomes `\n`.
- `raw_tokens` is RawToken: prefixes as written, nothing matched.
- `reader` and `raw_reader` give the same tokens one `next()` at a time
  (Go's Decoder.Token and RawToken loop) without building the list, so a
  program that counts or filters tokens holds the input and one token. At
  the end `next` returns None; after an error every later call returns the
  same error. The input stays a `Str` (the reader holds it).
- `stream` and `raw_stream` read a document that is not in memory (Go's
  NewDecoder over an io.Reader): `src` gives the next bytes on each call
  (any cut, also inside a name or a UTF-8 sequence), None at the end, or
  a read error's text. The tokens are `reader`'s on the whole document.
  A source error ends the stream as Go's reader error does: the tokens the
  bytes before it complete come first, then `next` returns it (line 0)
  every later call. The stream holds the unread bytes and the token being
  read; a token cut by the end of the bytes so far is read again once more
  came (at least twice as many, so a long text is read again a logarithmic
  number of times).
- `strict: false` is Go's `Strict = false` with `HTMLAutoClose` and
  `HTMLEntity`: unquoted attribute values, `&nbsp;`, `<br>` without an
  end tag.
- `parse` builds the root element from the tokens. Outside it only
  whitespace, comments, processing instructions, and directives may
  appear. Its own errors have line 0: `xml: no root element`,
  `xml: more than one root element`, and `xml: text outside the root
  element`.
- `encode` writes the tree's tokens with Go's Encoder (EncodeToken,
  Indent("", indent)), so a namespace is written as Go writes it: an
  `xmlns` on each element of that space, and generated prefixes for
  attributes. Go's EncodeToken errors (a comment holding `-->`, an `xml`
  processing instruction after the start) are errors.
- `escape` is Go's EscapeText; `escape_to` appends the same text to a
  builder.
- `writer` is Go's Encoder for a document written a token at a time
  (std audit 2026-11-11 gap 18): `token` is EncodeToken with its checks
  and texts (an end tag must match the open start tag: `xml: end tag </b>
  does not match start tag <a>`, `xml: end tag </b> without start tag`,
  and the namespace form), `element` writes a tree's tokens inside what
  is open, `take` returns what was written since the last take (Go's
  Flush; a `<?xml ...?>` is accepted only when nothing is waiting, as
  Go's Buffered check), and `close` is Close (`unclosed tag <a>`; every
  token after it is `use of closed Encoder`). Tests: a Go-generated
  corpus of 400 step lists (WRITES in the xml corpus) on go, arm64 and
  LLVM.
- No DTD processing and no external entities, as in Go.
- `derive Xml` (decision 0315, core 2.9) is Go's Marshal and Unmarshal for
  a struct:
  - `encode_value` writes the root element named for the struct, the
    attributes, then the fields in order (character data where its field
    is, `a>b>c` parents shared with the previous field, omitempty, `-`
    skipped), with Go's text for numbers (`strconv` shortest `g`),
    booleans, and EscapeText for text; `indent` is MarshalIndent's.
  - `decode` reads attributes first, then the elements in document
    order, as Unmarshal does: a repeated element overwrites a scalar,
    adds to a List, and merges into a struct or Option struct; text of
    numbers and booleans is trimmed and parsed with `strconv`'s errors
    (`strconv.ParseInt` and `strconv.ParseFloat`: `parsing "x": invalid
    syntax`, or `value out of range` for an integer or a float that
    overflows); unknown elements
    and attributes are ignored; text before the root element is skipped,
    as Unmarshal reads to the first start element; a text with no
    element is `EOF`.
  - Not as Go: the document is read whole before fields are set, so a
    syntax error anywhere wins over a value error before it, and text
    after the root element is a syntax error where Go stops reading;
    `innerxml`, `comment`, `any`, namespaces in tags, and XMLName are not
    supported yet.
  - The generated code calls std/xmlcodec (`Writer`, which writes an
    encoded struct's text with no element tree, `events`, `int_of`,
    `float_of`, `bool_of`, `float_text`, `parse_root`, `depth_check`), written once in std/native/xmlcodec.xo and compiled by every backend
    (decision 0312). Programs do not call it.
  - Tests: a Go-generated corpus of 1,500 documents decoded into a
    struct and re-encoded (compact and indented) in the xml corpus, on
    go, arm64, and LLVM; errorcheck `derive_xml`.
  - Tests: a Go-generated corpus of the helpers themselves (1,600
    documents and piece lists, 51 texts, 22 floats) against
    `encoding/xml` and `strconv` on the same input
    (internal/stdtest/testdata/corpus/xmlcodec, scripts/stdcorpus
    xmlcodec).
- Tests:
  - Golden `xml_basic` on every backend.
  - A Go-generated corpus of 2,000 documents (namespaces, entities,
    CDATA, comments, processing instructions, bad names, cuts), with
    tokens in all three modes, parse, and encode, plus EscapeText
    (internal/stdtest/testdata/corpus/xml, scripts/stdcorpus xml).

<!-- BEGIN prelude index: generated from std/prelude.xo by `go run ./scripts/stdsync`; do not edit -->

## Appendix A. Prelude index

Every function and method of std/prelude.xo, by type, as declared there
(the sections above explain them); interface methods take `self`. A
`static` receiver is a function on the type (`Int.parse(s)`); one with an
UPPER_SNAKE name and no parameters is a constant, read without a call
(`Time.UNIX_EPOCH`).
754 declarations.

### Range

```
fn (r: Range[Int]) to_list() -> List[Int]
```

### Display

```
fn display(self) -> Str
```

### Error

```
fn display(self) -> Str
```

### Debug

```
fn debug(self) -> Str
```

### Ordering

```
fn (o: Ordering) reverse() -> Ordering
fn (o: Ordering) then(next: Ordering) -> Ordering
```

### CallSite

```
fn (static: CallSite) caller() -> CallSite
```

### Int

```
fn (static: Int) parse(s: Str) -> Int?
fn (static: Int) parse_base(s: Str, base: Int) -> Int?
fn (n: Int) to_str_base(base: Int) -> Str
fn (n: Int) to_str_width(width: Int, base: Int = 10, zero: Bool = false, plus: Bool = false) -> Str
fn (n: Int) abs() -> Int
fn (n: Int) pow(e: Int) -> Int
fn (n: Int) wrapping_add(m: Int) -> Int
fn (n: Int) wrapping_sub(m: Int) -> Int
fn (n: Int) wrapping_mul(m: Int) -> Int
fn (n: Int) wrapping_shl(k: Int) -> Int
fn (n: Int) shr_logical(k: Int) -> Int
fn (n: Int) rotate_right(k: Int) -> Int
fn (n: Int) rotate_right32(k: Int) -> Int
fn (n: Int) swap_bytes() -> Int
fn (n: Int) reverse_bits() -> Int
fn (n: Int) div_wide_unsigned(lo: Int, y: Int) -> (Int, Int)
fn (n: Int) mul_hi_unsigned(m: Int) -> Int
fn (n: Int) lt_unsigned(m: Int) -> Bool
fn (n: Int) le_unsigned(m: Int) -> Bool
fn (n: Int) leading_zeros() -> Int
fn (n: Int) bit_len() -> Int
fn (n: Int) add_carry(m: Int, carry: Int) -> (Int, Int)
fn (n: Int) sub_borrow(m: Int, borrow: Int) -> (Int, Int)
fn (n: Int) trailing_zeros() -> Int
fn (n: Int) ones_count() -> Int
fn (n: Int) saturating_add(m: Int) -> Int
fn (n: Int) saturating_sub(m: Int) -> Int
fn (n: Int) saturating_mul(m: Int) -> Int
fn (n: Int) checked_add(m: Int) -> Int?
fn (n: Int) checked_sub(m: Int) -> Int?
fn (n: Int) checked_mul(m: Int) -> Int?
fn (n: Int) checked_div(m: Int) -> Int?
```

### Bool

```
fn (static: Bool) parse(s: Str) -> Bool?
```

### Float

```
fn (static: Float) parse(s: Str) -> Float?
fn (f: Float) floor() -> Float
fn (f: Float) to_fixed(prec: Int, width: Int = 0, zero: Bool = false, plus: Bool = false) -> Str
fn (f: Float) to_exp(prec: Int, width: Int = 0, zero: Bool = false, plus: Bool = false) -> Str
fn (f: Float) to_general(prec: Int, width: Int = 0, zero: Bool = false, plus: Bool = false) -> Str
fn (f: Float) ceil() -> Float
fn (f: Float) round() -> Float
fn (f: Float) trunc() -> Float
fn (f: Float) abs() -> Float
fn (f: Float) sqrt() -> Float
fn (f: Float) is_nan() -> Bool
fn (f: Float) pow(y: Float) -> Float
fn (f: Float) exp() -> Float
fn (f: Float) exp2() -> Float
fn (f: Float) expm1() -> Float
fn (f: Float) log() -> Float
fn (f: Float) log2() -> Float
fn (f: Float) log10() -> Float
fn (f: Float) log1p() -> Float
fn (f: Float) sin() -> Float
fn (f: Float) cos() -> Float
fn (f: Float) tan() -> Float
fn (f: Float) asin() -> Float
fn (f: Float) acos() -> Float
fn (f: Float) atan() -> Float
fn (f: Float) sinh() -> Float
fn (f: Float) cosh() -> Float
fn (f: Float) tanh() -> Float
fn (f: Float) cbrt() -> Float
fn (f: Float) atan2(x: Float) -> Float
fn (f: Float) hypot(y: Float) -> Float
fn (f: Float) fma(y: Float, z: Float) -> Float
fn (f: Float) mod(y: Float) -> Float
fn (f: Float) is_inf() -> Bool
fn (f: Float) copysign(sign: Float) -> Float
fn (f: Float) frexp() -> (Float, Int)
fn (f: Float) ldexp(exp: Int) -> Float
fn (f: Float) signbit() -> Bool
fn (f: Float) modf() -> (Float, Float)
fn (f: Float) round_to_even() -> Float
fn (f: Float) next_after(y: Float) -> Float
fn (f: Float) remainder(y: Float) -> Float
fn (f: Float) acosh() -> Float
fn (f: Float) asinh() -> Float
fn (f: Float) atanh() -> Float
fn (f: Float) erf() -> Float
fn (f: Float) erfc() -> Float
fn (f: Float) erfinv() -> Float
fn (f: Float) erfcinv() -> Float
fn (f: Float) gamma() -> Float
fn (f: Float) lgamma() -> (Float, Int)
fn (f: Float) to_bits() -> Int
fn (static: Float) from_bits(b: Int) -> Float
```

### Int8

```
fn (static: Int8) try(x: Int) -> Int8?
fn (static: Int8) wrapping_from(x: Int) -> Int8
```

### Int16

```
fn (static: Int16) try(x: Int) -> Int16?
fn (static: Int16) wrapping_from(x: Int) -> Int16
```

### Int32

```
fn (static: Int32) try(x: Int) -> Int32?
fn (static: Int32) wrapping_from(x: Int) -> Int32
```

### Int64

```
fn (static: Int64) try(x: Int) -> Int64?
```

### UInt8

```
fn (static: UInt8) try(x: Int) -> UInt8?
fn (static: UInt8) wrapping_from(x: Int) -> UInt8
```

### UInt16

```
fn (static: UInt16) try(x: Int) -> UInt16?
fn (static: UInt16) wrapping_from(x: Int) -> UInt16
```

### UInt32

```
fn (static: UInt32) try(x: Int) -> UInt32?
fn (static: UInt32) wrapping_from(x: Int) -> UInt32
```

### UInt64

```
fn (static: UInt64) try(x: Int) -> UInt64?
fn (static: UInt64) wrapping_from(x: Int) -> UInt64
fn (static: UInt64) from_bits(b: Int) -> UInt64
fn (u: UInt64) to_bits() -> Int
fn (u: UInt64) to_str_width(width: Int, base: Int = 10, zero: Bool = false, plus: Bool = false) -> Str
```

### Float32

```
fn (f: Float32) to_bits() -> UInt32
fn (static: Float32) from_bits(b: UInt32) -> Float32
```

### Float16

```
fn (h: Float16) to_bits() -> UInt16
fn (static: Float16) from_bits(b: UInt16) -> Float16
```

### BFloat16

```
fn (h: BFloat16) to_bits() -> UInt16
fn (static: BFloat16) from_bits(b: UInt16) -> BFloat16
```

### Rune

```
fn (static: Rune) try(x: Int) -> Rune?
fn (r: Rune) is_digit() -> Bool
fn (r: Rune) is_letter() -> Bool
fn (r: Rune) is_space() -> Bool
fn (r: Rune) is_upper() -> Bool
fn (r: Rune) is_lower() -> Bool
fn (r: Rune) is_title() -> Bool
fn (r: Rune) is_punct() -> Bool
fn (r: Rune) is_control() -> Bool
fn (r: Rune) is_graphic() -> Bool
fn (r: Rune) is_mark() -> Bool
fn (r: Rune) is_symbol() -> Bool
fn (r: Rune) is_number() -> Bool
fn (r: Rune) to_lower() -> Rune
fn (r: Rune) to_upper() -> Rune
fn (r: Rune) simple_fold() -> Rune
fn (r: Rune) to_title() -> Rune
fn (r: Rune) utf8_len() -> Int
fn (r: Rune) is_print() -> Bool
fn (r: Rune) quote() -> Str
```

### Str

```
fn (s: Str) len() -> Int
fn (s: Str) rune_count() -> Int
fn (s: Str) is_empty() -> Bool
fn (s: Str) contains(sub: Str) -> Bool
fn (s: Str) starts_with(p: Str) -> Bool
fn (s: Str) ends_with(p: Str) -> Bool
fn (s: Str) equal_fold(other: Str) -> Bool
fn (s: Str) find(sub: Str) -> Int?
fn (s: Str) rfind(sub: Str) -> Int?
fn (s: Str) count(sub: Str) -> Int
fn (s: Str) find_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx
fn (s: Str) rfind_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx
fn (s: Str) contains_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (s: Str) find_any(chars: Str) -> Int?
fn (s: Str) rfind_any(chars: Str) -> Int?
fn (s: Str) contains_any(chars: Str) -> Bool
fn (s: Str) contains_rune(r: Rune) -> Bool
fn (s: Str) split_n(sep: Str, n: Int) -> List[Str]
fn (s: Str) split_after(sep: Str) -> List[Str]
fn (s: Str) split_after_n(sep: Str, n: Int) -> List[Str]
fn (s: Str) cut(sep: Str) -> (Str, Str)?
fn (s: Str) cut_prefix(prefix: Str) -> Str?
fn (s: Str) cut_suffix(suffix: Str) -> Str?
fn (s: Str) split(sep: Str) -> List[Str]
fn (s: Str) fields() -> List[Str]
fn (s: Str) split_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> List[Str] ! E uses fx
fn (s: Str) lines() -> List[Str]
fn (s: Str) trim() -> Str
fn (s: Str) trim_start() -> Str
fn (s: Str) trim_end() -> Str
fn (s: Str) trim_prefix(p: Str) -> Str
fn (s: Str) trim_suffix(p: Str) -> Str
fn (s: Str) trim_chars(chars: Str) -> Str
fn (s: Str) trim_start_chars(chars: Str) -> Str
fn (s: Str) trim_end_chars(chars: Str) -> Str
fn (s: Str) trim_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Str ! E uses fx
fn (s: Str) trim_start_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Str ! E uses fx
fn (s: Str) trim_end_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Str ! E uses fx
fn (s: Str) to_lower() -> Str
fn (s: Str) to_upper() -> Str
fn (s: Str) to_title() -> Str
fn (s: Str) map_runes[E, fx: Effects](f: fn(Rune) -> Rune? ! E uses fx) -> Str ! E uses fx
fn (s: Str) expand[E, fx: Effects](f: fn(Str) -> Str ! E uses fx) -> Str ! E uses fx
fn (s: Str) replace(old: Str, new: Str) -> Str
fn (s: Str) replace_n(old: Str, new: Str, n: Int) -> Str
fn (s: Str) repeat(n: Int) -> Str
fn (s: Str) pad_left(width: Int, fill: Str = " ") -> Str
fn (s: Str) pad_right(width: Int, fill: Str = " ") -> Str
fn (s: Str) center(width: Int, fill: Str = " ") -> Str
fn (s: Str) clone() -> Str
fn (s: Str) runes() -> List[Rune]
fn (s: Str) bytes() -> Bytes
fn (s: Str) quote() -> Str
fn (s: Str) unquote() -> Str?
```

### Bytes

```
fn (b: Bytes) len() -> Int
fn (b: Bytes) is_empty() -> Bool
fn (b: Bytes) to_str() -> Str?
fn (b: Bytes) to_str_lossy() -> Str
fn (b: Bytes) to_valid_utf8(replacement: Str) -> Str
fn (b: Bytes) to_hex() -> Str
fn (b: Bytes) hex_dump() -> Str
fn (b: Bytes) clone() -> Bytes
fn (b: Bytes) into_builder() -> BytesBuilder
fn (var b: Bytes) put_le(at: Int, v: Int, n: Int)
fn (var b: Bytes) put_be(at: Int, v: Int, n: Int)
fn (var b: Bytes) put(at: Int, data: Bytes)
fn (b: Bytes) to_base64() -> Str
fn (static: Bytes) from_hex(s: Str) -> Bytes?
fn (static: Bytes) from_base64(s: Str) -> Bytes?
fn (b: Bytes) rune_count() -> Int
fn (b: Bytes) decode_rune(i: Int) -> (Rune, Int)
fn (b: Bytes) quote() -> Str
fn (b: Bytes) find(sub: Bytes) -> Int?
fn (b: Bytes) rfind(sub: Bytes) -> Int?
fn (b: Bytes) contains(sub: Bytes) -> Bool
fn (b: Bytes) starts_with(p: Bytes) -> Bool
fn (b: Bytes) ends_with(p: Bytes) -> Bool
fn (b: Bytes) count(sub: Bytes) -> Int
fn (b: Bytes) find_any(chars: Str) -> Int?
fn (b: Bytes) rfind_any(chars: Str) -> Int?
fn (b: Bytes) contains_any(chars: Str) -> Bool
fn (b: Bytes) contains_rune(r: Rune) -> Bool
fn (b: Bytes) find_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx
fn (b: Bytes) rfind_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Int? ! E uses fx
fn (b: Bytes) contains_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (b: Bytes) split(sep: Bytes) -> List[Bytes]
fn (b: Bytes) split_n(sep: Bytes, n: Int) -> List[Bytes]
fn (b: Bytes) split_after(sep: Bytes) -> List[Bytes]
fn (b: Bytes) split_after_n(sep: Bytes, n: Int) -> List[Bytes]
fn (b: Bytes) cut(sep: Bytes) -> (Bytes, Bytes)?
fn (b: Bytes) cut_prefix(prefix: Bytes) -> Bytes?
fn (b: Bytes) cut_suffix(suffix: Bytes) -> Bytes?
fn (b: Bytes) fields() -> List[Bytes]
fn (b: Bytes) split_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> List[Bytes] ! E uses fx
fn (b: Bytes) trim() -> Bytes
fn (b: Bytes) trim_prefix(p: Bytes) -> Bytes
fn (b: Bytes) trim_suffix(p: Bytes) -> Bytes
fn (b: Bytes) trim_start_chars(chars: Str) -> Bytes
fn (b: Bytes) trim_end_chars(chars: Str) -> Bytes
fn (b: Bytes) trim_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bytes ! E uses fx
fn (b: Bytes) trim_start_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bytes ! E uses fx
fn (b: Bytes) trim_end_where[E, fx: Effects](f: fn(Rune) -> Bool ! E uses fx) -> Bytes ! E uses fx
fn (b: Bytes) replace(old: Bytes, new: Bytes) -> Bytes
fn (b: Bytes) replace_n(old: Bytes, new: Bytes, n: Int) -> Bytes
fn (b: Bytes) to_lower() -> Bytes
fn (b: Bytes) to_upper() -> Bytes
fn (b: Bytes) to_title() -> Bytes
fn (b: Bytes) runes() -> List[Rune]
fn (b: Bytes) lines() -> List[Bytes]
fn (static: Bytes) join(parts: List[Bytes], sep: Bytes) -> Bytes
fn (b: Bytes) map_runes[E, fx: Effects](f: fn(Rune) -> Rune? ! E uses fx) -> Bytes ! E uses fx
fn (b: Bytes) equal_fold(other: Bytes) -> Bool
fn (b: Bytes) repeat(n: Int) -> Bytes
fn (b: Bytes) indexed() -> List[(Int, UInt8)]
fn (static: Bytes) zeroed(n: Int) -> Bytes
fn (static: Bytes) from_list(l: List[UInt8]) -> Bytes
fn (b: Bytes) view[T: Packed]() -> View[T]
```

### List

```
fn (static: List[T]) with_capacity(n: Int) -> List[T]
fn (xs: List[T]) len() -> Int
fn (xs: List[T]) is_empty() -> Bool
fn (xs: List[T]) get(i: Int) -> T?
fn (xs: List[T]) first() -> T?
fn (xs: List[T]) last() -> T?
fn (xs: List[T]) contains(x: T) -> Bool
fn (xs: List[T]) index_of(x: T) -> Int?
fn (xs: List[T]) indexed() -> List[(Int, T)]
fn (xs: List[T]) map[U, E, fx: Effects](f: fn(T) -> U ! E uses fx) -> List[U] ! E uses fx
fn (xs: List[T]) filter[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> List[T] ! E uses fx
fn (xs: List[T]) filter_map[U, E, fx: Effects](f: fn(T) -> U? ! E uses fx) -> List[U] ! E uses fx
fn (xs: List[T]) fold[A, E, fx: Effects](init: A, f: fn(A, T) -> A ! E uses fx) -> A ! E uses fx
fn (xs: List[T]) find[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> T? ! E uses fx
fn (xs: List[T]) any[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (xs: List[T]) all[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (xs: List[T]) sort() -> List[T]
fn (xs: List[T]) sort_by[K: Ord, E, fx: Effects](key: fn(T) -> K ! E uses fx) -> List[T] ! E uses fx
fn (var xs: List[T]) sort_in_place()
fn (var xs: List[T]) sort_in_place_by[K: Ord, E, fx: Effects](key: fn(T) -> K ! E uses fx) -> () ! E uses fx
fn (xs: List[T]) sort_with[E, fx: Effects](cmp: fn(T, T) -> Ordering ! E uses fx) -> List[T] ! E uses fx
fn (var xs: List[T]) sort_in_place_with[E, fx: Effects](cmp: fn(T, T) -> Ordering ! E uses fx) -> () ! E uses fx
fn (xs: List[T]) sort_by_desc[K: Ord, E, fx: Effects](key: fn(T) -> K ! E uses fx) -> List[T] ! E uses fx
fn (var xs: List[T]) sort_in_place_by_desc[K: Ord, E, fx: Effects](key: fn(T) -> K ! E uses fx) -> () ! E uses fx
fn (xs: List[T]) group_by[K: Hash, E, fx: Effects](key: fn(T) -> K ! E uses fx) -> List[(K, List[T])] ! E uses fx
fn (xs: List[T]) clone() -> List[T]
fn (static: List[T]) concat(lists: List[List[T]]) -> List[T]
fn (static: List[T]) filled(n: Int, x: T) -> List[T]
fn (xs: List[T]) binary_search(x: T) -> (Int, Bool)
fn (xs: List[T]) max() -> T?
fn (xs: List[T]) min() -> T?
fn (xs: List[T]) is_sorted() -> Bool
fn (xs: List[T]) is_sorted_by[E, fx: Effects](cmp: fn(T, T) -> Ordering ! E uses fx) -> Bool ! E uses fx
fn (xs: List[T]) max_by[E, fx: Effects](cmp: fn(T, T) -> Ordering ! E uses fx) -> T? ! E uses fx
fn (xs: List[T]) min_by[E, fx: Effects](cmp: fn(T, T) -> Ordering ! E uses fx) -> T? ! E uses fx
fn (xs: List[T]) binary_search_by[E, fx: Effects](cmp: fn(T) -> Ordering ! E uses fx) -> (Int, Bool) ! E uses fx
fn (xs: List[T]) position[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> Int? ! E uses fx
fn (xs: List[T]) chunks(n: Int) -> List[List[T]]
fn (xs: List[T]) dedup() -> List[T]
fn (xs: List[T]) dedup_by[E, fx: Effects](eq: fn(T, T) -> Bool ! E uses fx) -> List[T] ! E uses fx
fn (xs: List[T]) repeat(n: Int) -> List[T]
fn (xs: List[T]) splice(i: Int, j: Int, ys: List[T]) -> List[T]
fn (xs: List[T]) equal_by[U, E, fx: Effects](ys: List[U], eq: fn(T, U) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (xs: List[T]) compare_by[U, E, fx: Effects](ys: List[U], cmp: fn(T, U) -> Ordering ! E uses fx) -> Ordering ! E uses fx
fn (xs: List[T]) reverse() -> List[T]
fn (xs: List[T]) to_set() -> Set[T]
fn (xs: List[Str]) join(sep: Str) -> Str
fn (var xs: List[T]) push(x: T)
fn (var xs: List[T]) pop() -> T?
fn (var xs: List[T]) truncate(n: Int)
fn (var xs: List[T]) clear()
fn (var xs: List[T]) insert(i: Int, x: T)
fn (var xs: List[T]) remove_at(i: Int) -> T
fn (var xs: List[T]) set(i: Int, x: T)
fn (var xs: List[T]) heap_push(x: T)
fn (var xs: List[T]) heap_pop() -> T?
fn (var xs: List[T]) heap_remove(i: Int) -> T
fn (var xs: List[T]) heap_fix(i: Int)
fn (var xs: List[T]) heapify()
```

### Map

```
fn (m: Map[K, V]) len() -> Int
fn (m: Map[K, V]) is_empty() -> Bool
fn (m: Map[K, V]) get(k: K) -> V?
fn (m: Map[K, V]) get_or_fault(k: K, reason: Str) -> V
fn (m: Map[K, V]) equal_by[V2, E, fx: Effects](other: Map[K, V2], eq: fn(V, V2) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (m: Map[K, V]) contains(k: K) -> Bool
fn (m: Map[K, V]) keys() -> List[K]
fn (m: Map[K, V]) values() -> List[V]
fn (m: Map[K, V]) entries() -> List[(K, V)]
fn (m: Map[K, V]) filter[E, fx: Effects](f: fn(K, V) -> Bool ! E uses fx) -> Map[K, V] ! E uses fx
fn (m: Map[K, V]) map[U, E, fx: Effects](f: fn(K, V) -> U ! E uses fx) -> Map[K, U] ! E uses fx
fn (m: Map[K, V]) any[E, fx: Effects](f: fn(K, V) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (m: Map[K, V]) all[E, fx: Effects](f: fn(K, V) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (var m: Map[K, V]) put(k: K, v: V)
fn (var m: Map[K, V]) extend(other: Map[K, V])
fn (m: Map[K, V]) clone() -> Map[K, V]
fn (var m: Map[K, V]) remove(k: K) -> V?
fn (var m: Map[K, V]) update[R, E, fx: Effects](k: K, init: V, f: fn(var V) -> R ! E uses fx) -> R ! E uses fx
```

### Set

```
fn (s: Set[T]) len() -> Int
fn (s: Set[T]) is_empty() -> Bool
fn (s: Set[T]) contains(x: T) -> Bool
fn (s: Set[T]) union(o: Set[T]) -> Set[T]
fn (s: Set[T]) intersect(o: Set[T]) -> Set[T]
fn (s: Set[T]) difference(o: Set[T]) -> Set[T]
fn (s: Set[T]) is_subset(o: Set[T]) -> Bool
fn (s: Set[T]) intersects(o: Set[T]) -> Bool
fn (s: Set[T]) to_list() -> List[T]
fn (s: Set[T]) any[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (s: Set[T]) all[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> Bool ! E uses fx
fn (s: Set[T]) filter[E, fx: Effects](f: fn(T) -> Bool ! E uses fx) -> Set[T] ! E uses fx
fn (s: Set[T]) map[U, E, fx: Effects](f: fn(T) -> U ! E uses fx) -> Set[U] ! E uses fx
fn (var s: Set[T]) add(x: T)
fn (var s: Set[T]) remove(x: T) -> Bool
```

### Option

```
fn (o: Option[T]) is_some() -> Bool
fn (o: Option[T]) is_none() -> Bool
fn (o: Option[T]) or_err[E](e: E) -> Result[T, E]
fn (o: Option[T]) map[U, fx: Effects](f: fn(T) -> U uses fx) -> U? uses fx
fn (o: Option[T]) and_then[U, fx: Effects](f: fn(T) -> U? uses fx) -> U? uses fx
fn (o: Option[T]) or_fault(msg: Str) -> T
```

### Result

```
fn (r: Result[T, E]) is_ok() -> Bool
fn (r: Result[T, E]) is_err() -> Bool
fn (r: Result[T, E]) map[U, fx: Effects](f: fn(T) -> U uses fx) -> Result[U, E] uses fx
fn (r: Result[T, E]) map_err[F, fx: Effects](f: fn(E) -> F uses fx) -> Result[T, F] uses fx
fn (r: Result[T, E]) ok() -> T?
fn (r: Result[T, E]) err() -> E?
fn (r: Result[T, E]) or_fault(msg: Str) -> T
fn (r: Result[T, E]) ignore_err(reason: Str) -> T?
```

### Duration

```
fn (static: Duration) from_secs(s: Float) -> Duration
fn (static: Duration) from_secs_int(s: Int) -> Duration
fn (static: Duration) from_millis(ms: Int) -> Duration
fn (static: Duration) from_nanos(ns: Int) -> Duration
fn (static: Duration) parse(s: Str) -> Duration ! DurationErr
fn (d: Duration) seconds() -> Float
fn (d: Duration) millis() -> Int
fn (d: Duration) micros() -> Int
fn (d: Duration) minutes() -> Float
fn (d: Duration) hours() -> Float
fn (d: Duration) nanos() -> Int
fn (d: Duration) scale(f: Float) -> Duration
fn (d: Duration) ceil_seconds() -> Int
fn (d: Duration) abs() -> Duration
fn (d: Duration) round(m: Duration) -> Duration
fn (d: Duration) truncate(m: Duration) -> Duration
```

### DurationErr

```
fn (e: DurationErr) display() -> Str
```

### Time

```
fn (static: Time) UNIX_EPOCH() -> Time
fn (static: Time) from_unix(secs: Int) -> Time
fn (static: Time) from_unix_millis(ms: Int) -> Time
fn (static: Time) from_unix_micros(us: Int) -> Time
fn (static: Time) from_unix_nanos(ns: Int) -> Time
fn (static: Time) parse_rfc3339(s: Str) -> Time?
fn (static: Time) rfc3339_offset(s: Str) -> Duration?
fn (t: Time) unix() -> Int
fn (t: Time) unix_millis() -> Int
fn (t: Time) unix_micros() -> Int
fn (t: Time) unix_nanos() -> Int
fn (t: Time) nanosecond() -> Int
fn (t: Time) format_rfc3339() -> Str
```

### Chan

```
fn (static: Chan[T]) new(cap: Int = 0) -> Chan[T]
fn (c: Chan[T]) send(x: T)
fn (c: Chan[T]) recv() -> T?
fn (c: Chan[T]) try_send(x: T) -> Bool
fn (c: Chan[T]) try_recv() -> T?
fn (c: Chan[T]) close()
fn (c: Chan[T]) len() -> Int
```

### Mutex

```
fn (static: Mutex[T]) new(v: T) -> Mutex[T]
fn (m: Mutex[T]) with[R, E, fx: Effects](f: fn(var T) -> R ! E uses fx) -> R ! E uses fx
fn (m: Mutex[T]) with_read[R, E, fx: Effects](f: fn(T) -> R ! E uses fx) -> R ! E uses fx
fn (m: Mutex[T]) try_with[R, fx: Effects](f: fn(var T) -> R uses fx) -> R? uses fx
fn (m: Mutex[T]) reset(v: T)
```

### Atomic

```
fn (static: Atomic[T]) new(v: T) -> Atomic[T]
fn (a: Atomic[T]) get() -> T
fn (a: Atomic[T]) set(v: T)
fn (a: Atomic[Int]) add(n: Int) -> Int
fn (a: Atomic[Int]) max(n: Int) -> Int
fn (a: Atomic[Int]) and(mask: Int) -> Int
fn (a: Atomic[Int]) or(mask: Int) -> Int
fn (a: Atomic[T]) swap(v: T) -> T
fn (a: Atomic[T]) compare_and_swap(old: T, new: T) -> Bool
```

### Scope

```
fn (s: Scope) spawn[T, E, fx: Effects](f: fn() -> T ! E uses fx) -> Task[T, E] uses fx
fn (s: Scope) spawn_background[T, E, fx: Effects](f: fn() -> T ! E uses fx) -> Task[T, E] uses fx
fn (s: Scope) spawn_pinned[T, E, fx: Effects](f: fn() -> T ! E uses fx) -> Task[T, E] uses fx
fn (s: Scope) cancel()
fn (s: Scope) group() -> task.Group
```

### Task

```
fn (t: Task[T, E]) await() -> T ! E
```

### Buf

```
fn (static: Buf[T]) new() -> Buf[T]
fn (static: Buf[T]) with_capacity(n: Int) -> Buf[T]
fn (var b: Buf[T]) push(x: T)
fn (b: Buf[T]) len() -> Int
fn (b: Buf[T]) freeze() -> List[T]
```

### StrBuilder

```
fn (static: StrBuilder) new() -> StrBuilder
fn (var b: StrBuilder) write(s: Str)
fn (b: StrBuilder) len() -> Int
fn (b: StrBuilder) freeze() -> Str
```

### BytesBuilder

```
fn (static: BytesBuilder) new() -> BytesBuilder
fn (static: BytesBuilder) with_capacity(n: Int) -> BytesBuilder
fn (var b: BytesBuilder) write(data: Bytes)
fn (var b: BytesBuilder) write_byte(x: UInt8)
fn (var b: BytesBuilder) write_str(s: Str)
fn (var b: BytesBuilder) write_rune(r: Rune)
fn (var b: BytesBuilder) put_le(at: Int, v: Int, n: Int)
fn (var b: BytesBuilder) put_be(at: Int, v: Int, n: Int)
fn (var b: BytesBuilder) put(at: Int, data: Bytes)
fn (var b: BytesBuilder) write_le(v: Int, n: Int)
fn (var b: BytesBuilder) write_be(v: Int, n: Int)
fn (var b: BytesBuilder) write_list(l: List[UInt8], from: Int, to: Int)
fn (b: BytesBuilder) len() -> Int
fn (b: BytesBuilder) at(i: Int) -> UInt8
fn (b: BytesBuilder) get_le(at: Int, n: Int) -> Int
fn (b: BytesBuilder) get_be(at: Int, n: Int) -> Int
fn (b: BytesBuilder) freeze() -> Bytes
```

### Replacer

```
fn (static: Replacer) new(pairs: List[(Str, Str)]) -> Replacer
fn (r: Replacer) replace(s: Str) -> Str
```

### ByteBuffer

```
fn (static: ByteBuffer) new() -> ByteBuffer
fn (static: ByteBuffer) with_capacity(n: Int) -> ByteBuffer
fn (var b: ByteBuffer) write(data: Bytes)
fn (b: ByteBuffer) len() -> Int
fn (b: ByteBuffer) peek(n: Int) -> Bytes
fn (var b: ByteBuffer) next(n: Int) -> Bytes
fn (var b: ByteBuffer) read_until(delim: UInt8) -> Bytes?
fn (var b: ByteBuffer) discard(n: Int)
fn (b: ByteBuffer) find(sub: Bytes) -> Int?
```

### Secret

```
fn (static: Secret[T]) new(v: T) -> Secret[T]
fn (s: Secret[T]) reveal() -> T
```

### ExitCode

```
fn (static: ExitCode) OK() -> ExitCode
```

### FsErr

```
fn (e: FsErr) display() -> Str
```

### Fs

```
fn sub(self, dir: Str) -> Fs
fn cwd(self) -> Fs
fn cwd_path(self) -> Str ! FsErr
fn read_only(self) -> Fs
fn write_only(self) -> Fs
fn case_sensitive(self) -> Bool
fn stat(self, path: Str) -> FileInfo? ! FsErr uses fs.read
fn exists(self, path: Str) -> Bool ! FsErr uses fs.read
fn disk_usage(self, path: Str) -> DiskUsage ! FsErr uses fs.read
fn read(self, path: Str) -> Bytes ! FsErr uses fs.read
fn read_text(self, path: Str) -> Str ! FsErr uses fs.read
fn read_dir(self, dir: Str) -> List[FileInfo] ! FsErr uses fs.read
fn walk(self, dir: Str) -> List[FileInfo] ! FsErr uses fs.read
fn write(self, path: Str, data: Bytes) -> () ! FsErr uses fs.write
fn create_temp(self, dir: Str, prefix: Str) -> Str ! FsErr uses fs.write
fn rename(self, from: Str, to: Str) -> () ! FsErr uses fs.write
fn remove(self, path: Str) -> () ! FsErr uses fs.write
fn remove_all(self, path: Str) -> () ! FsErr uses fs.write
fn create_dir_all(self, dir: Str) -> () ! FsErr uses fs.write
fn set_modified(self, path: Str, t: Time) -> () ! FsErr uses fs.write
fn open(self, path: Str) -> File ! FsErr uses fs.read
fn create(self, path: Str) -> File ! FsErr uses fs.write
fn open_append(self, path: Str) -> File ! FsErr uses fs.write
fn open_rw(self, path: Str) -> File ! FsErr uses fs.write
fn create_new(self, path: Str) -> File ! FsErr uses fs.write
fn append(self, path: Str, data: Bytes) -> () ! FsErr uses fs.write
fn copy(self, from: Str, to: Str) -> () ! FsErr uses fs
fn mode(self, path: Str) -> Int ! FsErr uses fs.read
fn set_mode(self, path: Str, mode: Int) -> () ! FsErr uses fs.write
fn symlink(self, target: Str, link: Str) -> () ! FsErr uses fs.write
fn read_link(self, path: Str) -> Str? ! FsErr uses fs.read
fn glob(self, pattern: Str) -> List[Str] ! FsErr uses fs.read
fn lock(self, path: Str) -> FileLock ! FsErr uses fs.write
fn try_lock(self, path: Str) -> FileLock? ! FsErr uses fs.write
```

### DirEntry

```
fn (e: DirEntry) info(fs: Fs) -> FileInfo ! FsErr uses fs.read
```

### Reads

```
fn (r: Reads) done() -> Bool
fn (r: Reads) join() -> () ! FsErr
```

### Writes

```
fn (w: Writes) done() -> Bool
fn (w: Writes) join() -> () ! FsErr
```

### View

```
fn (v: View[T]) len() -> Int
fn (v: View[T]) at(i: Int) -> T
fn (v: View[T]) get(i: Int) -> T?
fn (v: View[T]) slice(lo: Int, hi: Int) -> View[T]
fn (v: View[T]) to_list() -> List[T]
fn (v: View[T]) as_bytes() -> Bytes
fn (v: View[Float32]) dot(w: View[Float32]) -> Float
fn (v: View[T]) into_buf() -> NumBuf[T]
```

### NumBuf

```
fn (static: NumBuf[T]) zeroed(n: Int) -> NumBuf[T]
fn (b: NumBuf[T]) len() -> Int
fn (b: NumBuf[T]) at(i: Int) -> T
fn (var b: NumBuf[T]) set(i: Int, x: T)
fn (b: NumBuf[T]) freeze() -> View[T]
fn (b: NumBuf[UInt8]) into_mut_bytes() -> MutBytes
fn (var b: NumBuf[Float32]) axpy(a: Float32, x: View[Float32])
fn (b: NumBuf[Float32]) dot(w: View[Float32]) -> Float
```

### MutBytes

```
fn (b: MutBytes) len() -> Int
fn (b: MutBytes) slice(at: Int, n: Int) -> MutBytes
fn (b: MutBytes) load_acquire_u8(at: Int) -> Int
fn (b: MutBytes) load_acquire_u16(at: Int) -> Int
fn (b: MutBytes) load_acquire_u32(at: Int) -> Int
fn (b: MutBytes) load_acquire_u64(at: Int) -> UInt64
fn (b: MutBytes) load_relaxed_u8(at: Int) -> Int
fn (b: MutBytes) load_relaxed_u16(at: Int) -> Int
fn (b: MutBytes) load_relaxed_u32(at: Int) -> Int
fn (b: MutBytes) load_relaxed_u64(at: Int) -> UInt64
fn (b: MutBytes) store_release_u8(at: Int, v: Int)
fn (b: MutBytes) store_release_u16(at: Int, v: Int)
fn (b: MutBytes) store_release_u32(at: Int, v: Int)
fn (b: MutBytes) store_release_u64(at: Int, v: UInt64)
fn (b: MutBytes) store_relaxed_u8(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_u16(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_u32(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_u64(at: Int, v: UInt64)
fn (b: MutBytes) cas_u32(at: Int, old: Int, new: Int) -> Int
fn (b: MutBytes) cas_u64(at: Int, old: UInt64, new: UInt64) -> UInt64
fn (b: MutBytes) fetch_add_u32(at: Int, n: Int) -> Int
fn (b: MutBytes) fetch_add_u64(at: Int, n: UInt64) -> UInt64
fn (b: MutBytes) swap_u32(at: Int, v: Int) -> Int
fn (b: MutBytes) swap_u64(at: Int, v: UInt64) -> UInt64
fn (b: MutBytes) load_relaxed_i16(at: Int) -> Int
fn (b: MutBytes) load_relaxed_i32(at: Int) -> Int
fn (b: MutBytes) load_relaxed_f32(at: Int) -> Float32
fn (b: MutBytes) load_relaxed_f64(at: Int) -> Float
fn (b: MutBytes) store_relaxed_i16(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_i32(at: Int, v: Int)
fn (b: MutBytes) store_relaxed_f32(at: Int, v: Float32)
fn (b: MutBytes) store_relaxed_f64(at: Int, v: Float)
fn (static: MutBytes) fence()
fn (b: MutBytes) copy_from_mut(src: MutBytes) -> Int
fn (b: MutBytes) copy_from(src: Bytes) -> Int
fn (b: MutBytes) fill(v: Int)
fn (static: MutBytes) alloc(n: Int) -> MutBytes
fn (b: MutBytes) to_bytes() -> Bytes
fn (b: MutBytes) is_zero() -> Bool
fn (b: MutBytes) with_bytes[T, E, fx: Effects](f: fn(Bytes) -> T ! E uses fx) -> T ! E uses fx
fn (b: MutBytes) with_view[T: Packed, R, E, fx: Effects](offset_bytes: Int, count: Int, f: fn(View[T]) -> R ! E uses fx) -> R ! E uses fx
```

### File

```
fn (f: File) read(max: Int) -> Bytes? ! FsErr uses fs.read
fn (f: File) read_at(offset: Int, max: Int) -> Bytes? ! FsErr uses fs.read
fn (f: File) read_line() -> Str? ! FsErr uses fs.read
fn (f: File) write(data: Bytes) -> () ! FsErr uses fs.write
fn (f: File) write_at(offset: Int, data: Bytes) -> () ! FsErr uses fs.write
fn (f: File) seek(offset: Int, whence: Whence = Whence.Start) -> Int ! FsErr uses fs.read
fn (f: File) truncate(size: Int) -> () ! FsErr uses fs.write
fn (f: File) stat() -> FileInfo ! FsErr uses fs.read
fn (f: File) sync() -> () ! FsErr uses fs.write
fn (f: File) close() -> () ! FsErr
fn (f: File) copy_to(dst: Stream) -> Int ! CopyErr[FsErr, NetErr] uses (fs.read, net)
fn (f: File) copy_from(src: Stream) -> Int ! CopyErr[NetErr, FsErr] uses (fs.write, net)
```

### FileLock

```
fn (l: FileLock) unlock()
```

### NetErr

```
fn (e: NetErr) display() -> Str
fn (e: NetErr) is_not_found() -> Bool
```

### Listener

```
fn (l: Listener) addr() -> Str
fn (l: Listener) accept() -> ServerConn ! NetErr uses net.listen
fn (l: Listener) close()
```

### Conn

```
fn (c: Conn) read(max: Int) -> Bytes? ! NetErr uses net.dial
fn (c: Conn) write(data: Bytes) -> () ! NetErr uses net.dial
fn (c: Conn) close()
fn (c: Conn) set_deadline(clock: Clock, t: Time?) uses clock
fn (c: Conn) set_read_deadline(clock: Clock, t: Time?) uses clock
fn (c: Conn) set_write_deadline(clock: Clock, t: Time?) uses clock
fn (c: Conn) local_addr() -> Str
fn (c: Conn) remote_addr() -> Str
fn (c: Conn) close_write() -> () ! NetErr uses net.dial
fn (c: Conn) set_linger(d: Duration?) -> () ! NetErr uses net.dial
```

### ServerConn

```
fn (c: ServerConn) read(max: Int) -> Bytes? ! NetErr uses net.listen
fn (c: ServerConn) write(data: Bytes) -> () ! NetErr uses net.listen
fn (c: ServerConn) close()
fn (c: ServerConn) set_deadline(clock: Clock, t: Time?) uses clock
fn (c: ServerConn) set_read_deadline(clock: Clock, t: Time?) uses clock
fn (c: ServerConn) set_write_deadline(clock: Clock, t: Time?) uses clock
fn (c: ServerConn) local_addr() -> Str
fn (c: ServerConn) remote_addr() -> Str
fn (c: ServerConn) close_write() -> () ! NetErr uses net.listen
fn (c: ServerConn) set_linger(d: Duration?) -> () ! NetErr uses net.listen
```

### Stream

```
fn read(self, max: Int) -> Bytes? ! NetErr uses net
fn write(self, data: Bytes) -> () ! NetErr uses net
fn close(self)
```

### NetConn

```
fn read(self, max: Int) -> Bytes? ! NetErr uses net
fn write(self, data: Bytes) -> () ! NetErr uses net
fn close(self)
fn set_deadline(self, clock: Clock, t: Time?) uses clock
fn set_read_deadline(self, clock: Clock, t: Time?) uses clock
fn set_write_deadline(self, clock: Clock, t: Time?) uses clock
```

### Net

```
fn listen(self, addr: Str) -> Listener ! NetErr uses net.listen
fn dial(self, addr: Str) -> Conn ! NetErr uses net.dial
fn dial_timeout(self, addr: Str, d: Duration) -> Conn ! NetErr uses net.dial
fn lookup_host(self, host: Str) -> List[Str] ! NetErr uses net.dial
fn interfaces(self) -> List[NetInterface] ! NetErr uses net.listen
fn only(self, hosts: List[Str]) -> Net
fn dial_opts(self, addr: Str, opts: DialOpts = DialOpts{}) -> Conn ! NetErr uses net.dial
fn listen_opts(self, addr: Str, opts: ListenOpts = ListenOpts{}) -> Listener ! NetErr uses net.listen
```

### Clock

```
fn now(self) -> Time uses fx
fn sleep(self, d: Duration) uses fx
fn sleep_or_cancel(self, d: Duration) -> () ! ClockErr uses fx
fn since(self, t: Time) -> Duration uses fx
```

### Rand

```
fn int(self, lo: Int, hi: Int) -> Int uses fx
fn float(self) -> Float uses fx
fn bool(self) -> Bool uses fx
fn bytes(self, n: Int) -> Bytes uses fx
fn shuffle[T](self, xs: List[T]) -> List[T] uses fx
```

### ClockErr

```
fn (e: ClockErr) display() -> Str
```

### EnvErr

```
fn (e: EnvErr) display() -> Str
```

### Env

```
fn get(self, name: Str) -> Str? uses env
fn vars(self) -> Map[Str, Str] uses env
fn args(self) -> List[Str] uses env
fn program(self) -> Str uses env
fn home(self) -> Str ! EnvErr uses env
fn only(self, names: List[Str]) -> Env
fn config_dir(self) -> Str ! EnvErr uses env
fn cache_dir(self) -> Str ! EnvErr uses env
fn hostname(self) -> Str uses env
fn local_app_data(self) -> Str ! EnvErr uses env
```

### IoErr

```
fn (e: IoErr) display() -> Str
```

### Stdio

```
fn print(self, text: Str) uses stdio
fn println(self, text: Str) uses stdio
fn eprint(self, text: Str) uses stdio
fn eprintln(self, text: Str) uses stdio
fn write(self, data: Bytes) -> () ! IoErr uses stdio
fn read_line(self) -> Str? ! IoErr uses stdio
fn read_all(self) -> Str ! IoErr uses stdio
fn lines(self) -> List[Str] ! IoErr uses stdio
fn stdin_is_tty(self) -> Bool uses stdio
fn stdout_is_tty(self) -> Bool uses stdio
fn stderr_is_tty(self) -> Bool uses stdio
fn width(self) -> Int? uses stdio
fn read_secret(self, prompt: Str) -> Str? ! IoErr uses stdio
fn raw_input(self, on: Bool) -> Bool uses stdio
fn read_bytes(self, max: Int) -> Bytes? ! IoErr uses stdio
fn read_all_bytes(self) -> Bytes ! IoErr uses stdio
fn size(self) -> TermSize? uses stdio
fn set_read_deadline(self, clock: Clock, t: Time?) uses (stdio, clock)
fn screen_mode(self, alt: Bool, cursor: Bool) -> Bool uses stdio
fn mouse_mode(self, mode: Int, focus: Bool) -> Bool uses stdio
fn pause_modes(self, paused: Bool) -> Bool uses stdio
```

### KeyErr

```
fn (e: KeyErr) display() -> Str
```

### Keyring

```
fn user_persistent(self) -> Int ! KeyErr uses secrets.read
fn add(self, ring: Int, kind: Str, desc: Str, payload: Bytes) -> Int ! KeyErr uses secrets.write
fn search(self, ring: Int, kind: Str, desc: Str) -> Int ! KeyErr uses secrets.read
fn read(self, id: Int) -> Bytes ! KeyErr uses secrets.read
fn unlink(self, id: Int, ring: Int) -> () ! KeyErr uses secrets.write
```

### KeychainErr

```
fn (e: KeychainErr) display() -> Str
```

### Keychain

```
fn get_generic(self, service: Str, account: Str) -> Bytes? ! KeychainErr uses secrets.read
fn set_generic(self, service: Str, account: Str, data: Bytes) -> () ! KeychainErr uses secrets.write
fn delete_generic(self, service: Str, account: Str) -> () ! KeychainErr uses secrets.write
```

### DpapiErr

```
fn (e: DpapiErr) display() -> Str
```

### CErr

```
fn (e: CErr) display() -> Str
```

### Handle

```
fn (static: Handle) from_raw(raw: Int) -> Handle
fn (static: Handle) invalid() -> Handle
fn (h: Handle) is_invalid() -> Bool
```

### Dpapi

```
fn protect(self, data: Bytes, entropy: Bytes = b"") -> Bytes ! DpapiErr uses secrets.write
fn unprotect(self, blob: Bytes, entropy: Bytes = b"") -> Bytes ! DpapiErr uses secrets.read
```

### Secrets

```
fn keyring(self) -> Keyring?
fn keychain(self) -> Keychain?
fn dpapi(self) -> Dpapi?
fn only(self, stores: List[Str]) -> Secrets
```

### ProcErr

```
fn (e: ProcErr) display() -> Str
```

### Proc

```
fn exit(self, code: Int) -> Never uses proc
fn set_grace(self, d: Duration) uses proc
fn pid(self) -> Int uses proc
fn ppid(self) -> Int uses proc
fn usage(self) -> ProcUsage uses proc
fn children_usage(self) -> ProcUsage uses proc
fn run(self, cmd: Str, args: List[Str]) -> ProcOutput ! ProcErr uses proc
fn only(self, cmds: List[Str]) -> Proc
fn cmd(self, name: Str, args: List[Str] = []) -> Cmd
fn pipeline(self, cmds: List[Cmd]) -> ProcOutput ! ProcErr uses proc
fn kill(self, pid: Int, signal: Str = "TERM") -> () ! ProcErr uses proc
fn notify(self, signals: List[Signal]) -> Chan[Signal] uses proc
fn stop_notify(self, c: Chan[Signal]) uses proc
fn ignore(self, signals: List[Signal]) uses proc
fn ignored(self, s: Signal) -> Bool uses proc
fn reset(self, signals: List[Signal]) uses proc
fn request_stop(self) uses proc
fn detach(self) -> () ! ProcErr uses proc
```

### Signal

```
fn (s: Signal) display() -> Str
```

### Cmd

```
fn (c: Cmd) dir(path: Str) -> Cmd
fn (c: Cmd) env(e: Env) -> Cmd uses env
fn (c: Cmd) set_env(name: Str, value: Str) -> Cmd
fn (c: Cmd) stdin(data: Bytes) -> Cmd
fn (c: Cmd) stdin_null() -> Cmd
fn (c: Cmd) stdin_file(path: Str) -> Cmd
fn (c: Cmd) stdout_file(path: Str, append: Bool) -> Cmd
fn (c: Cmd) stderr_file(path: Str, append: Bool) -> Cmd
fn (c: Cmd) wait_delay(d: Duration) -> Cmd
fn (c: Cmd) kill_on_parent_exit() -> Cmd
fn (c: Cmd) inherit() -> Cmd
fn (c: Cmd) merge_stderr() -> Cmd
fn (c: Cmd) new_group() -> Cmd
fn (c: Cmd) output() -> ProcOutput ! ProcErr uses proc
fn (c: Cmd) run() -> Int ! ProcErr uses proc
fn (c: Cmd) spawn() -> Child ! ProcErr uses proc
```

### Child

```
fn (c: Child) pid() -> Int
fn (c: Child) write(data: Bytes) -> () ! ProcErr uses proc
fn (c: Child) close_stdin()
fn (c: Child) read(max: Int) -> Bytes? ! ProcErr uses proc
fn (c: Child) read_err(max: Int) -> Bytes? ! ProcErr uses proc
fn (c: Child) read_line() -> Str? ! ProcErr uses proc
fn (c: Child) set_read_deadline(clock: Clock, t: Time?) uses clock
fn (c: Child) wait() -> Int ! ProcErr uses proc
fn (c: Child) try_wait() -> Int? ! ProcErr uses proc
fn (c: Child) wait_usage() -> (Int, ProcUsage) ! ProcErr uses proc
fn (c: Child) kill()
fn (c: Child) kill_group(signal: Str = "TERM") -> () ! ProcErr uses proc
```

### Functions

```
fn fault(msg: Str) -> Never
fn dbg[T](x: T) -> T
fn create_dir_all_mode(fs: Fs, dir: Str, mode: Int) -> () ! FsErr uses fs
fn walk_dir[fx: Effects](fs: Fs, dir: Str, visit: fn(FileInfo) -> WalkStep uses fx) -> List[FileInfo] ! FsErr uses (fs.read, fx)
fn read_dir_entries(fs: Fs, dir: Str) -> List[DirEntry] ! FsErr uses fs.read
fn walk_entries(fs: Fs, dir: Str) -> List[DirEntry] ! FsErr uses fs.read
fn walk_dir_entries[fx: Effects](fs: Fs, dir: Str, visit: fn(DirEntry) -> WalkStep uses fx) -> List[DirEntry] ! FsErr uses (fs.read, fx)
fn read_text_or(fs: Fs, path: Str, default: Str) -> Str ! FsErr uses fs.read
fn read_or(fs: Fs, path: Str, default: Bytes) -> Bytes ! FsErr uses fs.read
fn read_mapped(fs: Fs, path: Str) -> Bytes ! FsErr uses fs.read
fn read_mapped_at(fs: Fs, path: Str, offset: Int, n: Int) -> Bytes ! FsErr uses fs.read
fn open_direct(fs: Fs, path: Str) -> File ! FsErr uses fs.read
fn read_ranges(reqs: List[ReadReq]) -> () ! FsErr uses fs.read
fn start_ranges(reqs: List[ReadReq]) -> Reads uses fs.read
fn write_ranges(reqs: List[WriteReq]) -> () ! FsErr uses fs.write
fn start_write_ranges(reqs: List[WriteReq]) -> Writes uses fs.write
fn clone_file(fs: Fs, src: Str, dst: Str) -> () ! FsErr uses fs.write
fn f32_bytes(xs: List[Float32]) -> Bytes
fn f32_list(b: Bytes) -> List[Float32]
fn i32_bytes(xs: List[Int32]) -> Bytes
fn i32_list(b: Bytes) -> List[Int32]
fn size_of[T: Packed]() -> Int
fn view_of[T: Packed](xs: List[T]) -> View[T]
fn packed_bytes[T: Packed](xs: List[T]) -> Bytes
fn maps_files(fs: Fs) -> Bool
fn create_temp_dir(fs: Fs, dir: Str, prefix: Str) -> Str ! FsErr uses fs
fn expand_env(env: Env, s: Str) -> Str uses env
fn temp_dir(env: Env) -> Str uses env
fn hard_link(fs: Fs, target: Str, link: Str) -> () ! FsErr uses fs.write
fn same_file(fs: Fs, a: Str, b: Str) -> Bool ! FsErr uses fs.read
fn look_path(env: Env, fs: Fs, name: Str) -> Str ! ProcErr uses (env, fs.read)
fn write_atomic(fs: Fs, path: Str, data: Bytes) -> () ! FsErr uses fs
fn copy_stream(dst: Stream, src: Stream) -> Int ! CopyErr[NetErr, NetErr] uses net
```

<!-- END prelude index -->

## 35. std/websocket

WebSockets (RFC 6455, decision 0313) with gorilla/websocket's behavior
(v1.5), both sides, on every backend.

```
struct Message { kind: Kind, data: Bytes }   // a text message's data is valid UTF-8
enum Kind { Text, Binary }
enum WsErr {
  Closed(code: Int, reason: Str)    // the peer's close frame (1005: it had no code), answered
  Protocol(msg: Str)                // a frame broke the protocol: close 1002 sent (1007 for text not UTF-8); or `close sent`
  TooBig(limit: Int)                // a message over max_message: close 1009 sent
  Net(err: NetErr)
  Handshake(status: Int, msg: Str)  // the server refused the upgrade (status 0: no answer, or not a ws:// URL)
}
fn (e: WsErr) display() -> Str      // gorilla's texts: `websocket: close 1001 (going away): bye`
struct WsConn {}
fn (c: WsConn) read() -> Message ! WsErr       // a whole message; pings answered (or on_ping), pongs to on_pong
fn (c: WsConn) write(m: Message) -> () ! WsErr // one frame (compressed: frames of up to 4096 bytes)
fn (c: WsConn) write_text(s: Str) -> () ! WsErr
fn (c: WsConn) ping(data: Bytes = b"") -> () ! WsErr
fn (c: WsConn) close(code: Int = 1000, reason: Str = "") -> () ! WsErr   // the close frame, then the connection
fn (c: WsConn) subprotocol() -> Str
fn (c: WsConn) set_deadline(clock: Clock, t: Time?) uses clock         // decision 0430: gorilla's SetReadDeadline and SetWriteDeadline
fn (c: WsConn) set_read_deadline(clock: Clock, t: Time?) uses clock
fn (c: WsConn) set_write_deadline(clock: Clock, t: Time?) uses clock
fn (c: WsConn) on_ping[fx: Effects](f: fn(Bytes) -> () uses fx) uses fx   // gorilla's SetPingHandler: replaces the automatic pong
fn (c: WsConn) on_pong[fx: Effects](f: fn(Bytes) -> () uses fx) uses fx   // gorilla's SetPongHandler
fn (c: WsConn) pong(data: Bytes = b"") -> () ! WsErr
fn (c: WsConn) on_close[fx: Effects](f: fn(Int, Str) -> () uses fx) uses fx   // gorilla's SetCloseHandler: replaces the automatic close reply
fn (c: WsConn) local_addr() -> Str               // gorilla's LocalAddr, "host:port"
fn (c: WsConn) remote_addr() -> Str              // gorilla's RemoteAddr
fn (c: WsConn) writer(kind: Kind) -> MsgWriter   // gorilla's NextWriter: frames of up to 4096 bytes
fn (c: WsConn) write_prepared(p: Prepared) -> () ! WsErr   // gorilla's WritePreparedMessage
fn (c: WsConn) set_write_compression(on: Bool)  // gorilla's EnableWriteCompression: on by default once agreed
fn (c: WsConn) set_compression_level(level: compress.Level)   // gorilla's SetCompressionLevel: BestSpeed by default
fn (w: MsgWriter) write(data: Bytes) -> () ! WsErr
fn (w: MsgWriter) close() -> () ! WsErr          // the final frame; later writes are Protocol("write closed")
pub fn prepare(m: Message) -> Prepared           // gorilla's NewPreparedMessage: written as write writes it
pub fn join(c: WsConn, term: Str = "") -> Joined  // gorilla's JoinMessages: c's messages as one stream, each followed by term
fn (j: Joined) read(max: Int = 32768) -> Bytes ! WsErr   // the next 1 to max bytes; an empty message with an empty term gives nothing; a close is read()'s error
pub fn is_upgrade(req: http.Request) -> Bool     // gorilla's IsWebSocketUpgrade
pub fn upgrade[fx: Effects](req: http.Request, f: fn(WsConn) -> () uses fx, protocols: List[Str] = [], origins: List[Str] = [], max_message: Int = 1048576, compress: Bool = false) -> http.Response uses fx
pub fn dial(net: Net, url: Str, headers: Map[Str, Str] = {}, protocols: List[Str] = [], max_message: Int = 1048576, roots: Bytes = b"", compress: Bool = false, proxy: http.Url? = None) -> WsConn ! WsErr uses net.dial
```

- `proxy` (gorilla's `Dialer.Proxy`, task #2352) dials through an `http://`
  proxy's CONNECT tunnel (`Proxy-Authorization: Basic` when the URL sets a
  password) or a `socks5://` proxy (RFC 1928 and 1929); another scheme is
  `Net` with `proxy: unknown scheme: S`, a refused CONNECT `Net` with the
  proxy's reason phrase, as gorilla v1.5.3.

- `upgrade` is called in a handler and its response returned. It checks
  the request as gorilla's Upgrader: `Connection: upgrade` and `Upgrade:
  websocket` tokens (else 400), GET (405), `Sec-WebSocket-Version: 13`
  (400), the `Origin` (403), and a key of 16 bytes in base64 (400); a
  refusal is the status text with `Sec-Websocket-Version: 13`. The
  `Origin` passes when absent, when its host and port are the request's
  Host as sent (`req.host()`, ASCII case folded, gorilla's
  `equalASCIIFold(u.Host, r.Host)`: a page on another port of the same
  host is refused), or when `origins` lists its host (with or without the
  port) or `"*"`. The
  subprotocol is the first of `protocols` that the client offers.
- An accepted upgrade is a 101 response that hands the connection over
  (std.md 4.3): the server writes gorilla's 101 (with
  `Sec-WebSocket-Accept` and the subprotocol), runs `f` with the
  connection, and closes it when `f` returns. HTTP/1.1 only. Until `f`
  returns the connection is a request in flight: a stop waits for it
  (std 4.4, decision 0429) and does not close it as idle, so `f` watches
  `task.stopping()` and closes with 1001 (going away). A handler that
  waits in `read()` does that from a background task; its read then ends
  when the peer answers the close:

  ```
  websocket.upgrade(req, fn(c) {
    scope s {
      s.spawn_background(fn() {
        let _ = task.stopping().recv()
        c.close(code: 1001, reason: "server stopping").ignore_err("stopping")
      })
      while true {
        match c.read() {
          Ok(m) => handle(m)
          Err(_) => break
        }
      }
    }
  })
  ```
  `Router.call` returns the 101 without running `f`.
- Frames as gorilla reads them: a client's frames must be masked and a
  server's not; reserved bits, unknown opcodes, a control frame over 125
  bytes or fragmented, and continuations out of order are `Protocol` with
  gorilla's texts joined (`RSV1 set, bad MASK`) after a close 1002; a
  close frame's code must be valid and its reason UTF-8. A text message
  that is not UTF-8 is close 1007 (gorilla does not check). A read error
  sticks. The end of the stream is `Closed(1006, "unexpected EOF")`.
- A write is one final frame (masked with a fresh key from a client)
  under a lock, so one task may read while another writes; writes after
  this side's close fail with `Protocol("close sent")`. `close` sends the
  close frame unless one was sent (also when answering the peer's), then
  closes the connection; the peer's answering close is not awaited.
- `dial` takes `ws://host[:port]/path?query` or `wss://` (TLS through
  std/tls's client, no ALPN, the host name verified against `roots`, a
  PEM bundle, when given, else the system's; a TLS or roots failure is
  `Net`), sends gorilla's handshake with a random key,
  the protocols, and `headers`, and fails with `Handshake(status,
  "websocket: bad handshake")` unless the answer is a 101 with the
  upgrade tokens and the right `Sec-WebSocket-Accept`.
- permessage-deflate (RFC 7692) as gorilla's `EnableCompression`, the
  only mode gorilla has: no context takeover either way, so each message
  is deflated alone. `upgrade(..., compress: true)` answers any
  `permessage-deflate` offer with `server_no_context_takeover;
  client_no_context_takeover`; `dial(..., compress: true)` offers the
  same; a `permessage-deflate` answer without `server_no_context_takeover`
  is `Handshake(101, "websocket: invalid compression negotiation")`, and
  one without `client_no_context_takeover` is taken, since this side
  never keeps context (RFC 7692 7.1.1.1; gorilla's Dialer refuses it,
  which fails the Autobahn client cases 12 and 13.1). Once
  agreed, this side's data messages (`write`, `write_text`, a writer's,
  a prepared one) are deflated and sent with RSV1 on the first frame
  until `set_write_compression(false)`; a writer keeps its message whole
  and deflates it at `close`. A compressed message read is inflated
  whole: `max_message` caps the inflated size (gorilla's read limit
  counts wire bytes), over it is close 1009 and `TooBig`, a bad stream
  close 1007, and a text message's UTF-8 is checked after inflating.
  RSV1 without the agreement stays `Protocol("RSV1 set")`.
- Deadlines (decision 0430) are gorilla's. A read or write past its
  deadline fails with `Net(Timeout)`, and so does one whose deadline has
  already passed, at once. The error sticks for that direction: after a
  timeout a frame may be read or sent in part, so later reads (or
  writes) fail the same way, as gorilla's. `None` clears a deadline. A
  client's deadlines are its connection's (`Conn` or `TlsConn`); a
  server's apply from the next wait of the handed over connection, so
  one set while a read or write is waiting does not move that wait (Go
  moves it).
- `on_ping` and `on_pong` run `f` with each ping's or pong's data inside
  `read`, which holds its lock: `f` must not call `read`. `on_ping`
  replaces the automatic pong (send one with `pong`). A later call
  replaces `f`. Both are dropped when a read fails for good or the
  connection closes, so a hook that captures its `WsConn` does not keep
  it alive. A keepalive moves the read deadline in `on_pong` while
  another task pings:

  ```xo
  c.set_read_deadline(clock, Some(clock.now() + 60s))
  c.on_pong(fn(_data) { c.set_read_deadline(clock, Some(clock.now() + 60s)) })
  scope s {
    s.spawn_background(fn() {
      while c.ping() is Ok(_) {
        clock.sleep(30s)
      }
    })
    while let Ok(m) = c.read() {
      // handle m
    }
  }
  ```
- `writer` writes one message in pieces, as gorilla's NextWriter: the
  data is held until 4096 bytes are there and a later write or `close`
  sends them as a frame (continuations after the first), and `close`
  sends the rest as the final frame. A text writer's data is not checked
  as UTF-8, as gorilla's. Other writes do not wait for an open writer.
  `on_close`'s function runs with the peer's close code and reason in
  place of the automatic reply; `read` still returns `Closed`.
- Not provided: permessage-deflate (so `Prepared` holds write's frames),
  reading a message in pieces (gorilla's NextReader and JoinMessages),
  ping timers (use `ping` and a clock, as above), WebSockets over HTTP/2.


## 36. std/debug

Live inspection of a running server (decision 0325). Nothing is mounted
by default: a program mounts the router under a prefix of its own and
gives it an `auth` function.

```xo
fn router(clock: Clock, auth: fn(http.Request) -> Bool) -> http.Router uses clock
fn heap_start(rate: Int = 0) -> Bool
fn mem_budget(bytes: Int)
fn mem_label(text: Str)
fn mem_mapped() -> Int
fn mem_peak() -> Int
fn mem_total() -> Int
fn mem_trim()
```

- `GET /profile?seconds=N&hz=H`: a CPU profile of the next N seconds
  (default 30, 1 to 300) at H samples per CPU second (default 100, 1 to
  1000). The native backends answer decision 0240's container
  (`Content-Type: application/x-xo-profile`; `xo prof FILE` converts a
  saved answer to pprof files and a text summary, and `xo prof URL`
  fetches and converts it); the Go backend answers
  runtime/pprof's profile (`X-Profile-Format: pprof`) and ignores `hz`.
  One profile runs at a time: a request during one is 409. 501 where
  profiles cannot be taken (windows, wasm, a native build without
  `--profile-support`).
- `GET /heap`: the sampled heap profile in the same container; 409 until
  the sampler runs on the native backends (`XO_PROF=heap` at start, or
  `heap_start(rate)`; rate 0 is 512 KiB, Go's MemProfileRate; once
  started it runs for the life of the process). The Go backend samples
  always (`heap_start` returns false).
- `GET /sched`: the scheduler's counters as `name value` lines (native:
  the `XO_RTSTATS` counts, zero until they are on; `?on=1` turns them on;
  and `heap_live`, the heap blocks allocated and not yet freed, when the
  heap counts from the start: `XO_LEAKCHECK`, `XO_HEAPSTATS` or
  `XO_RTSTATS` set, decision 0520. Go: goroutines, gomaxprocs, threads, heap_inuse_bytes, gc_count).
- A request for which `auth` answers false gets 403; the unmounted
  router costs nothing.
- A live profile running when the program exits is dropped, with no file
  (the `XO_PROF` file profile is separate: it still writes at exit).
- `XO_PROF_HEAP_AT=TEXT` (native backends, with `XO_PROF=heap`): the
  first `mem_label` call whose text ends with TEXT writes the heap
  samples in use at that moment to `XO_PROF_HEAP_OUT`
  (`xo-heap-at.xoraw` by default, `%p` the pid; never overwritten),
  which `xo prof` converts like any heap profile (decision 0352).
- The memory budget (decision 0349, native backends): `mem_budget(bytes)`
  stops the program with status 70 when the bytes its heap has mapped
  from the system pass `bytes` (0: none), writing `fatal error: memory
  budget exceeded: N MB mapped, more than XO_MAX_MEM (M MB)` and
  `  while: LABEL`, the last `mem_label(text)` (at most 255 bytes).
  `XO_MAX_MEM` (bytes, or with K, M, G; `off`) sets the budget at start.
  `mem_mapped()` is the count the budget compares (chunks and records as
  mapped, large blocks as handed out, not the room a growing block
  reserves), `mem_peak()` its high-water mark, `mem_total()` the
  machine's physical memory (macOS, Linux and Windows; 0 on WASI and the Go backend). xo, when
  XO_MAX_MEM is not set, sets three quarters of physical memory, at least
  16 GiB (decision 0349's default; none where physical memory is not
  read). The Go backend ignores the
  budget and its label, and both counts are 0 there.
- `mem_trim()` (decisions 0448 and 0505, native backends): gives the
  system the pages of the free heap blocks of 16 KiB and over of every
  worker thread (each thread's free lists and spare magazines; a task's
  frees land on whichever thread ran it) and of the central lists'
  magazines, each once until the block is
  used and freed again, and on every target unmaps the cached large
  blocks of 1 MiB and over; for a program that knows its live memory just
  fell, as xo does after its phases that free the most. The calling thread
  trims its own blocks, wakes the idle workers to trim theirs, and waits up
  to about 20 ms for them; a worker busy in a task trims at its next
  switch, which may come after `mem_trim` returns. The pages come back on
  the next use (a page fault each), and the next such large block maps
  anew. Nothing on the Go backend, whose runtime's scavenger does this
  itself. Without a call, a program with worker threads gives back the
  same blocks once they stay free long enough (decision 0533, Linux and
  darwin): about every 30 s an idle worker marks the free blocks of 16
  KiB and over it finds, and a block still free and marked at the next
  pass, 30 to 60 s unused, goes back; so a server's memory falls after a
  burst ends, and blocks a busy program reuses keep their pages.

## 37. std/metrics

Counters, gauges and histograms with label values, and their Prometheus
text exposition (format 0.0.4), with no dependency (decision 0325). A
registry is a value that `main` makes and passes on; there is no
program wide default.

```xo
fn registry() -> Registry
fn latency_buckets() -> List[Float]      // 0.005 to 10 seconds
fn (r: Registry) counter(name: Str, help: Str, labels: List[Str] = []) -> Counter
fn (r: Registry) gauge(name: Str, help: Str, labels: List[Str] = []) -> Gauge
fn (r: Registry) histogram(name: Str, help: Str, labels: List[Str] = [], buckets: List[Float] = latency_buckets(), native: NativeOpts? = None) -> Histogram
struct NativeOpts { bucket_factor: Float = 1.1, zero_threshold: Float = DEF_NATIVE_HISTOGRAM_ZERO_THRESHOLD, max_bucket_number: Int = 0, min_reset_duration: Duration = 0s, max_zero_threshold: Float = 0.0, max_exemplars: Int = 10, exemplar_ttl: Duration = 5m }
fn (c: Counter) inc(values: List[Str] = [])
fn (c: Counter) add(n: Float, values: List[Str] = [])
fn (g: Gauge) set(v: Float, values: List[Str] = [])
fn (g: Gauge) add(v: Float, values: List[Str] = [])
fn (h: Histogram) observe(v: Float, values: List[Str] = [])
fn (r: Registry) summary(name: Str, help: Str, labels: List[Str] = [], objectives: List[(Float, Float)] = [], max_age: Duration = 10m, age_buckets: Int = 5) -> Summary
fn (s: Summary) observe(v: Float, values: List[Str] = [])
fn (r: Registry) gauge_func(name: Str, help: Str, f: fn() -> Float uses sync)
fn (r: Registry) counter_func(name: Str, help: Str, f: fn() -> Float uses sync)
fn (r: Registry) collector(name: Str, help: Str, kind: Kind, labels: List[Str], f: fn() -> List[Sample] uses sync)
struct Sample { values: List[Str], value: Float }
enum Kind { Counter, Gauge }
fn (c: Counter) remove(values: List[Str]) -> Bool   // also Gauge, Histogram, Summary
fn (c: Counter) reset()                             // also Gauge, Histogram, Summary
fn (c: Counter) child(values: List[Str] = []) -> CounterChild      // also Gauge, Histogram, Summary
fn (c: CounterChild) inc()
fn (c: CounterChild) add(n: Float)
fn (g: GaugeChild) set(v: Float)
fn (g: GaugeChild) add(v: Float)
fn (h: HistogramChild) observe(v: Float)                           // also SummaryChild
fn (r: Registry) text(now: Time? = None) -> Str
fn (r: Registry) handler(open_metrics: Bool = false, created_samples: Bool = false, max_requests_in_flight: Int = 0, process_start_time: Time? = None) -> fn(http.Request) -> http.Response uses sync
fn (r: Registry) handler_at(clock: Clock, open_metrics: Bool = false, created_samples: Bool = false, max_requests_in_flight: Int = 0, process_start_time: Time? = None) -> fn(http.Request) -> http.Response uses (clock, sync)
fn (r: Registry) middleware(clock: Clock, label: fn(http.Request) -> Str) -> fn(http.Request, http.Next) -> http.Response uses (clock, sync)
```

- A name is a Prometheus name (letters, digits, `_` and `:`, not
  starting with a digit); a label name has no `:` and is not `le` or
  `__`-prefixed. A bad name, a second instrument of the same name, a
  value list of the wrong length, a counter decreasing, or buckets that
  do not increase is a fault: programmer errors found at start.
- A series is the label values of one call (one per label name, in
  order). Calls are safe from any task: a series is found under a read
  lock and updated with atomics; the write lock is taken only to make a
  series the first time.
- A child (decision 0501, client_golang's WithLabelValues) is a held
  series: `child(values)` finds or makes it (a wrong count is the same fault
  as `inc`), and `inc`, `add`, `set` and `observe` on it take no label list,
  key, lock or lookup. It shares the series' cells, is safe from any task,
  and past the series limit counts into a series nothing exposes (the drop
  is counted). `remove` and `reset` detach a series: a child made before
  keeps counting into the detached series, so take a new child after a
  remove.
- An instrument holds at most 10,000 series: later new ones are dropped
  and counted in `xo_metrics_dropped_total`, which `text()` always ends
  with.
- `reg.middleware(clock, label)` is a middleware for `router.wrap` that
  counts requests in `http_requests_total{method,route,status}`, times
  them in `http_request_seconds{route}` and tracks `http_in_flight`;
  `label` maps a request to the (bounded) route label.
- `text()` writes `# HELP` and `# TYPE` per instrument in the order they
  were made (an instrument with no series writes nothing, as
  client_golang's Gather: a labelled one with no child yet or none left, a
  collector that gives no samples; one without labels has its series from
  the start and writes its zero values), its series sorted by label values, a histogram as
  cumulative `_bucket{le="..."}` (then `le="+Inf"`), `_sum` and `_count`,
  integral values without a fraction, and label values escaped (`\\`,
  `\"`, `\n`). `handler()` answers it as
  `text/plain; version=0.0.4; charset=utf-8`.
- Summaries (decision 0411, Prometheus client_golang's Summary): each
  objective `(quantile, error)` is a `name{...,quantile="Q"}` series,
  computed by CKMS targeted quantiles (beorn7/perks' stream, ported: below
  500 observations the exact sorted value), then `_sum` and `_count`. The
  quantiles cover the last `max_age`, kept in `age_buckets` streams that
  every observation enters; the oldest is reset when its time runs out.
  The time is a scrape's, not the observation's, so `observe` stays pure:
  `text(now)` and `handler_at(clock)` age the buckets, while `text()`
  and `handler()` never do (a summary scraped without a time keeps every
  observation). A summary with no objectives is `_sum` and `_count` only,
  as Go's default.
- Native histograms (client_golang's NativeHistogram* options):
  `histogram(..., native: Some(NativeOpts{...}))` also keeps sparse
  exponential buckets, at the largest schema (-4 to 8) whose factor
  2^(2^-schema) is at most `bucket_factor` (over 1), with a zero bucket of
  `zero_threshold` (`NATIVE_HISTOGRAM_ZERO_THRESHOLD_ZERO` or 0.0 for an
  exact one); with `buckets: []` it has no classic buckets. Past
  `max_bucket_number` (over 0) buckets a series resets when
  `min_reset_duration` has passed since its last reset, else widens its
  zero bucket up to `max_zero_threshold`, else halves its resolution. It
  keeps up to `max_exemplars` (0 none) exemplars of
  `observe_with_exemplar`, spread over the values, one older than
  `exemplar_ttl` replaced first. The native buckets and exemplars show in
  the protobuf exposition only; text and OpenMetrics show the classic
  buckets. The time a reset waits on is the scrapes' (as summaries' ages):
  a registry never scraped with a time never resets by time, and a reset
  Go's timer would make happens at the first scrape after it is due.
  Faults: a bucket_factor of 1 or less, a negative max_bucket_number or
  max_exemplars.
- Handler options (promhttp's HandlerOpts): `created_samples` writes
  OpenMetrics `NAME_created` lines for collector samples with `created`
  (`open_metrics(now, created_samples)` too); `max_requests_in_flight`
  over 0 answers a scrape past that many at once `503` with `Limit of
  concurrent requests reached (N), try again later.`;
  `process_start_time` sets the `Process-Start-Time-Unix` header (Unix
  seconds).
- `gauge_func`, `counter_func` and `collector` read their values when
  `text` runs (Go's GaugeFunc, CounterFunc and Collector): a collector's
  `f` returns one Sample per series (values one per label), sorted by
  label values in the output. `remove(values)` deletes a series and says
  whether there was one (DeleteLabelValues); `reset()` deletes every
  series.
- `curry_with(labels: Map[Str, Str]) -> T ! MetricsErr` on Counter,
  Gauge, Histogram and Summary (Go's CurryWith) fixes some label values:
  the returned instrument shares the series and its methods take the other
  labels' values, in order. A label curried already or unknown is an error
  (Go's texts); `must_curry_with` faults instead.
  `delete_partial_match(labels) -> Int` removes every series holding all
  the pairs (DeletePartialMatch); a label curried on the instrument it is
  called on never matches.
- `linear_buckets(start, width, count)`, `exponential_buckets(start,
  factor, count)` and `exponential_buckets_range(min, max, count)` give
  histogram bounds (Go's LinearBuckets, ExponentialBuckets and
  ExponentialBucketsRange), faulting on Go's panics.
- `constraints: Map[Str, fn(Str) -> Str]` on `counter`, `gauge`,
  `histogram` and `summary` (Go's ConstrainedLabels) normalizes a label's
  values: every call's value for that label, curried or not, goes through
  the function before the series is found, so the exposition shows the
  constrained values. A constraint for a label the instrument does not
  have is a fault.
- `untyped_func(name, help, f)` and a collector of `Kind.Untyped` expose
  series of no type (`# TYPE name untyped`, Go's UntypedFunc); OTLP
  exports them as gauges.
- `wrap(prefix: Str = "", labels: Map[Str, Str] = {}) -> Registry` (Go's
  WrapRegistererWith and WrapRegistererWithPrefix) is the registry with
  the prefix put before every instrument name made through it and the
  constant labels on every series: the labels come first in each line,
  sorted by name, and are OTLP attributes. It shares the instruments.
  Wrapping again appends the prefix and adds the labels; a label wrapped
  twice, or an instrument label of the same name, is a fault.
- A collector of `Kind.Histogram` or `Kind.Summary` (Go's NewConstHistogram
  and NewConstSummary) reads `Sample{values, count, sum, buckets}` (upper
  bound and cumulative count; `+Inf` is `count`) or `Sample{values, count,
  sum, quantiles}`. A sample's `timestamp: Time?` is written after each
  of its values in milliseconds (NewMetricWithTimestamp) and is OTLP's
  point time; `created: Time?` (the *WithCreatedTimestamp constructors) is
  OTLP's start time for a counter, histogram or summary, ignored on a
  gauge or untyped sample, and not in the 0.0.4 text.
- `metrics.gather(registries: List[Registry], now: Time? = None) -> (Str,
  MultiError)` (Go's Gatherers) is one exposition of several registries:
  families of one name merge, sorted by name, their series sorted by
  label values as Go's Gather sorts them; a family with another help or
  type, or a series with the label pairs of one gathered already, is left
  out and reported in the MultiError (Go's texts), and the rest is still
  returned. `MultiError{errors}` has `append` and `display` (Go's
  `N error(s) occurred:` text). Dropped series counts are summed.
- `handler(offer: List[Compression] = [Gzip, Identity])` and
  `handler_at(clock, offer)` negotiate the body's encoding from
  Accept-Encoding (promhttp's Compression): gzip when accepted and
  offered (`Content-Encoding: gzip`), identity otherwise.
- `middleware(clock, label, sizes: Bool = false)`: with `sizes`, also
  `http_request_size_bytes{route}` (Go's approximate request size) and
  `http_response_size_bytes{route}` in `size_buckets()` (100 B to 100 MB
  by tens). `client_send(clock)` returns a send function for an
  `http.Client` that counts `http_client_requests_total{method,code}`
  (`code` is `error` for a failed send), times
  `http_client_request_seconds{method}` and tracks
  `http_client_in_flight` (promhttp's InstrumentRoundTripper*).
  `instrument_round_tripper_trace(it, clock)` (promhttp's
  InstrumentRoundTripperTrace, decision 0677) returns a send whose
  request traces its exchange (`Request.with_trace`): each field of the
  `InstrumentTrace` it (got_conn, put_idle_conn, got_first_response_byte,
  got_100_continue, dns_start, dns_done, connect_start, connect_done,
  tls_handshake_start, tls_handshake_done, wrote_headers, wrote_request,
  wait_100_continue; each `(fn(Float) uses sync)?`, None unobserved)
  gets the seconds from the send's start to its event, when send
  returns.
- `runtime(r, heap_counts: false)` (decision 0638 step 3) registers the
  runtime's metrics, each read at scrape time through
  `debug.runtime_stat`: the gauges `xo_heap_mapped_bytes`,
  `xo_heap_peak_bytes`, `xo_memory_total_bytes`, `xo_tasks_live`,
  `xo_threads_workers`, `xo_heap_chunks`, `xo_heap_cache_bytes`,
  `xo_fds_open` and `xo_timers_pending`; the counters
  `xo_sched_spawns_total`, `xo_sched_steals_total`,
  `xo_sched_wakes_total`, `xo_sched_parks_total`, `xo_lock_slow_total`,
  `xo_net_reads_total`, `xo_net_writes_total`, `xo_net_again_total`,
  `xo_poll_returns_total`, `xo_poll_events_total` and
  `xo_poll_wakes_total`, with a sample only while `XO_RTSTATS` is on;
  and with `heap_counts` (which turns the heap's counting on) or while
  the heap counts anyway `xo_heap_allocs_total`, `xo_heap_frees_total`
  and, when it counted from the start, `xo_heap_live_objects`. A value
  the target or the settings do not keep has no sample (never a 0).
- `runtime_collector()` registers `xo_heap_bytes` and
  `xo_heap_peak_bytes` (debug.mem_mapped, mem_peak; Go's NewGoCollector
  for Xo's runtime); `build_info(path, version, checksum)` registers
  `xo_build_info{checksum,path,version} 1` (NewBuildInfoCollector, with
  the module passed by main). `process_collector(clock, namespace)`
  registers `process_cpu_seconds_total`,
  `process_max_resident_memory_bytes` and `process_start_time_seconds`
  (NewProcessCollector) with the values its `update(proc)` last read: a
  scrape time reader may use only `sync`.
- `open_metrics(now: Time? = None) -> Str` is the OpenMetrics 1.0 text
  (expfmt's MetricFamilyToOpenMetrics): a counter `x_total` is family `x`
  of type counter (one without the suffix is `unknown`), untyped is
  `unknown`, floats carry `.0`, timestamps are seconds, and it ends
  `# EOF`. `handler(offer, open_metrics: true)` answers it to a request
  whose Accept names `application/openmetrics-text` (promhttp's
  EnableOpenMetrics).
- Exemplars (client_golang's Exemplar): `exemplar(labels, at) ->
  Exemplar ! MetricsErr` checks the label names and the
  `EXEMPLAR_MAX_RUNES` (128) limit; `Counter.add_with_exemplar(n, ex,
  values)` and `Histogram.observe_with_exemplar(v, ex, values)` keep the
  newest exemplar of the series (of the bucket v falls in), faulting on
  an exemplar `exemplar` refuses; `Sample.exemplars` give a collector's;
  `middleware(..., exemplar_of: Some(f))` labels each request's count and
  latency (WithExemplarFromContext). Only `open_metrics` and `protobuf`
  show them.
- `pid_collector(namespace = "") -> PidCollector` exports another
  process's `process_cpu_seconds_total`, resident and virtual memory and
  start time, read from /proc by `update(fs, pid) -> () ! MetricsErr`
  (Linux only; elsewhere the error "process metrics of another process
  are supported only on Linux", as client_golang's procfs).
  `pid_from_file(fs, path) -> Int ! MetricsErr` reads a pid file
  (NewPidFileFn).
- `protobuf(now: Time? = None) -> Bytes` is the delimited protobuf
  exposition (client_model's MetricFamily, each message after its varint
  length; `PROTOBUF_TYPE`), which the handlers answer when the request's
  first Accept entry asks for it. It carries exemplars, created times and
  native histograms: `native_histogram(count, sum, positive, negative,
  zero_count, schema, zero_threshold = DEF_NATIVE_HISTOGRAM_ZERO_THRESHOLD)
  -> NativeHistogram ! MetricsErr` (Go's NewConstNativeHistogram: schema
  -4 to 8, the bucket counts adding up to count;
  `NATIVE_HISTOGRAM_ZERO_THRESHOLD_ZERO` is a threshold of 0) on a
  histogram collector's `Sample.native`. Repeated numbers are packed (Go
  writes proto2's unpacked form; readers take both).

## 38. std/trace

Request ids and a bounded ring of spans (decision 0325), with no
exporter: a program's handler reads the ring.

```xo
struct Span { id: Str, name: Str, start_ms: Int, micros: Int, status: Int } derive Json
fn ring(cap: Int = 1000) -> Ring
fn (r: Ring) middleware(rand: Rand, clock: Clock) -> fn(http.Request, http.Next) -> http.Response uses (rand, clock, sync)
fn id(req: http.Request) -> Str
fn (r: Ring) record(id: Str, name: Str, start: Time, d: Duration)
fn (r: Ring) spans(min: Duration, n: Int) -> List[Span]
fn (r: Ring) handler(auth: fn(http.Request) -> Bool) -> fn(http.Request) -> http.Response uses sync
```

- The middleware takes the id from the `X-Request-Id` header when it is 1
  to 64 printable characters without spaces, else makes a random 64 bit
  one (16 hex digits); the request carries it (`id(req)`), the response
  gets the `X-Request-Id` header, and a `request` span (the request's id,
  start in Unix milliseconds, duration in microseconds, response status)
  is recorded.
- `record` adds a span of the program's own (status 0): time the work
  with the clock and record it with the request's id.
- The ring keeps the last `cap` spans; `spans(min, n)` returns the spans
  of at least `min` newest first, at most `n` (all when n <= 0).
  `handler(auth)` answers them as JSON (`?slow=MILLIS&n=N`, defaults 0 and
  100); 403 when `auth` answers false.
- OpenTelemetry spans (decision 0580): `Span` has defaulted fields after
  `status`, each `omitempty` in its JSON so an old span reads and writes as
  before (a strict `json.decode` wants every key; `json.decode_go` takes the
  missing ones as zero):

```xo
enum SpanKind { Unspecified, Internal, Server, Client, Producer, Consumer }   // OTLP's numbers
enum StatusCode { Unset, Ok, Error }
enum AttrValue { Str(v: Str), Int(v: Int), Float(v: Float), Bool(v: Bool) }
struct Attr { key: Str, value: AttrValue }
struct Event { name: Str, time_ns: Int, attributes: List[Attr] = [] }
// Span after status: trace_id, span_id, parent_id: Str = "" (hex; "root" = no parent), kind: SpanKind? = None,
// attributes: List[Attr], events: List[Event], status_code: StatusCode? = None, status_message: Str,
// start_ns, end_ns: Int = 0 (Unix nanoseconds), scope, scope_version, schema_url: Str
struct Recorder { ring: Ring, clock: Clock, rand: Rand }
fn recorder(ring: Ring, clock: Clock, rand: Rand) -> Recorder
fn (r: Recorder) start(name: Str, parent: (Str, Str)? = None, kind: SpanKind = SpanKind.Internal, attributes: List[Attr] = [],
    scope: Str = "", scope_version: Str = "", schema_url: Str = "") -> Active uses (clock, rand)
fn (a: Active) ids() -> (Str, Str)                        // (trace id, span id) as hex
fn (a: Active) set_attributes(attrs: List[Attr])          // the last value per key wins
fn (a: Active) add_event(name: Str, attributes: List[Attr] = []) uses clock
fn (a: Active) set_status(code: StatusCode, message: Str = "")   // the message is kept for Error only
fn (a: Active) end() uses clock                           // records into the Ring once
struct TraceParent { version: Int, trace_id: Str, span_id: Str, flags: Int, trace_state: Str = "" }
fn parse_traceparent(traceparent: Str, tracestate: Str = "") -> TraceParent?   // Go's TraceContext.Extract rules; None when it rejects the header
fn format_traceparent(trace_id: Str, span_id: Str, flags: Int) -> Str?         // Go's TraceContext.Inject form; None for an invalid id
fn parse_tracestate(ts: Str) -> Str?                                           // Go's ParseTraceState: its members as it writes them, None where it errors
```

  A started span has a random 16 byte trace id (or its parent's) and an 8 byte
  span id, never all zero; its `id` is the trace id.

  The W3C trace context (decision 0539, task #1474) is read and written as
  OpenTelemetry Go v1.47.0's `propagation.TraceContext` does: lowercase hex
  only, version 0 exactly 55 characters with no extra fields and no
  reserved flag bits (a later version may carry extra fields), and both ids
  non-zero; a tracestate that fails its own rules leaves `trace_state` ""
  without invalidating the parent. `flags` keeps the sampled (1) and random
  (2) bits. `Ring.middleware` does not read or write the headers yet.

## 39. std/html

Status: implemented on every backend (decision 0408, 2026-10-29): Go's
html package ported in `std/html.xo` (merged, decision 0588; the entity
table in `std/htmlent.xo`, generated from Go's entity.go), with
`escape_string`'s word at a time fast path in `std/native/html_native.xo`
and Go's html.EscapeString on the Go backend (`std/rt/html.go`, decision
0597 part 2); Go's results on its escape_test.go cases (`html_test.xo`).
Pure.

```
pub fn escape_string(s: Str) -> Str      // html.EscapeString: < > & ' " as &lt; &gt; &amp; &#39; &#34;
pub fn unescape_string(s: Str) -> Str    // html.UnescapeString: named (legacy names without ; too), decimal and hex references
```

- `unescape_string(escape_string(s)) == s` always; the converse does
  not hold (`&amp` unescapes, nothing escapes to it).
- Numeric references in 0x80 to 0x9F become what browsers substitute
  (`&#x87;` is U+2021); 0, surrogates and code points past U+10FFFF
  become U+FFFD; `&#` and `&#x` with no digits stay as they are.
  As in Go's unescapeEntity, a numeric reference that ends within three
  bytes of its `&` matched nothing (`&#9` before another byte stays as
  it is), except that `&#x;` and `&#X;` are U+FFFD (a hexadecimal
  reference of no digits closed by `;`); the digits accumulate as Go's
  rune (int32) does, so any number of digits is read without a fault and
  a value past 2^31 is the code point it wraps to (a negative one
  U+FFFD).
- html/template's contextual autoescaping is std/template's html mode
  (section 30, decision 0408), which uses this module for attribute
  values.

## 40. std/tabwriter

Go's text/tabwriter (decision 0410): elastic tabstops. Text is split into
cells at tabs, and the columns of a block of consecutive lines are
padded to the width of their widest cell. Pure: bytes in, bytes out.

```xo
const FILTER_HTML: Int = 1
const STRIP_ESCAPE: Int = 2
const ALIGN_RIGHT: Int = 4
const DISCARD_EMPTY_COLUMNS: Int = 8
const TAB_INDENT: Int = 16
const DEBUG: Int = 32
const ESCAPE: Int = 255
fn writer(min_width: Int, tab_width: Int, padding: Int, pad_char: Int = 32, flags: Int = 0) -> TabWriter
fn (var w: TabWriter) write(data: Bytes)
fn (var w: TabWriter) flush() -> Bytes
```

- `writer` is Go's `NewWriter(output, minwidth, tabwidth, padding,
  padchar, flags)` without the output (`flush` returns it): `min_width`
  is the minimal cell width including padding, `tab_width` the width of
  a tab, `padding` what is added to the text's width, `pad_char` the byte
  padded with (9 pads with tabs, which are then never right aligned),
  `flags` the flags added together. A negative number is a fault.
- A cell ends at `\t` or `\v`; a line at `\n` or `\f`. The text of the last
  cell of a line is not part of a column (Go's rule); a `\f` or a line of
  one cell ends the block, so a table is a run of lines with tabs.
- Widths count runes, not bytes; with `FILTER_HTML` an HTML tag counts
  as zero width and an entity as one rune; text between two `ESCAPE`
  bytes passes through as one piece (without them with `STRIP_ESCAPE`).
- `TabWriter` is move only. `write` takes bytes in any pieces; `flush`
  returns the formatted text since the last flush and starts again.
  Output of lines that Go would write as they complete is held until
  `flush`.

## 41. std/x509

X.509 certificates (RFC 5280), Go's crypto/x509: parsing, and verifying
chains as std/tls does for every server. Pure: `verify` takes its roots
and its time; only `system_roots` reads the platform.

```xo
struct Name {
  country: List[Str], organization: List[Str], organizational_unit: List[Str],
  locality: List[Str], province: List[Str], street_address: List[Str],
  postal_code: List[Str], serial_number: Str, common_name: Str,
  raw: Bytes                                // the Name's DER
  extra_names: List[(Str, Str)] = []       // Go's ExtraNames: (OID, value) RDNs written after the fields, overriding a field's OID
}
fn (n: Name) display() -> Str               // Go's Name.String(): "CN=a.example,O=A,C=US"
fn (n: Name) attributes() -> List[(Str, Str)]  // every (OID, value), in order
type Rdn = List[(Str, Str)]          // Go's pkix.RelativeDistinguishedNameSET
type RdnSequence = List[Rdn]         // Go's pkix.RDNSequence
fn rdn_sequence_display(seq: RdnSequence) -> Str  // Go's RDNSequence.String
struct Extension { oid: Str, critical: Bool, value: Bytes }
enum KeyUsage { DigitalSignature, ContentCommitment, KeyEncipherment, DataEncipherment,
  KeyAgreement, CertSign, CrlSign, EncipherOnly, DecipherOnly }
enum ExtKeyUsage { Any, ServerAuth, ClientAuth, CodeSigning, EmailProtection,
  TimeStamping, OcspSigning, Other(oid: Str) }
struct Certificate {
  raw: Bytes, version: Int, serial: Bytes, signature_algorithm: Str,
  issuer: Name, subject: Name, not_before: Time, not_after: Time,
  public_key: crypto.PublicKey?, dns_names: List[Str], ip_addresses: List[netip.Addr],
  email_addresses: List[Str], uris: List[Str], is_ca: Bool, max_path_len: Int?,
  key_usage: List[KeyUsage], ext_key_usage: List[ExtKeyUsage],
  subject_key_id: Bytes, authority_key_id: Bytes, extensions: List[Extension],
  raw_tbs_certificate: Bytes = b"", raw_subject_public_key_info: Bytes = b"",
  signature: Bytes = b"", public_key_algorithm: Str = "0", basic_constraints_valid: Bool = false,
  ocsp_servers: List[Str] = [], issuing_certificate_urls: List[Str] = [],
  crl_distribution_points: List[Str] = [], permitted_dns_domains_critical: Bool = false,
  permitted_dns_domains: List[Str] = [], excluded_dns_domains: List[Str] = [],
  permitted_ip_ranges: List[netip.Prefix] = [], excluded_ip_ranges: List[netip.Prefix] = [],
  permitted_email_addresses: List[Str] = [], excluded_email_addresses: List[Str] = [],
  permitted_uri_domains: List[Str] = [], excluded_uri_domains: List[Str] = [],
  policies: List[Str] = [], policy_mappings: List[PolicyMapping] = [],
  inhibit_any_policy: Int? = None, inhibit_policy_mapping: Int? = None,
  require_explicit_policy: Int? = None, unhandled_critical_extensions: List[Str] = []
}
struct PolicyMapping { issuer_domain_policy: Str, subject_domain_policy: Str }
struct Oid { der: Bytes = b"" }
fn parse_oid(s: Str) -> Oid ! CertErr
fn oid_from_ints(arcs: List[UInt64]) -> Oid ! CertErr
fn oid_from_asn1_oid(arcs: List[Int]) -> Oid ! CertErr
fn oid_from_binary(der: Bytes) -> Oid ! CertErr
fn (o: Oid) display() -> Str
fn (o: Oid) equal_asn1_oid(arcs: List[Int]) -> Bool
fn (o: Oid) to_asn1_oid() -> List[Int]?
struct CertErr { msg: Str, kind: CertErrKind = CertErrKind.Other }
enum CertErrKind {
  Other, CertificateInvalid(reason: InvalidReason, detail: Str), Hostname(host: Str),
  UnknownAuthority, InsecureAlgorithm(algorithm: Str), ConstraintViolation,
  UnhandledCriticalExtension
}
enum InvalidReason {
  NotAuthorizedToSign, Expired, CaNotAuthorizedForThisName, TooManyIntermediates,
  IncompatibleUsage, NameMismatch, NameConstraintsWithoutSans, UnconstrainedName,
  TooManyConstraints, CaNotAuthorizedForExtKeyUsage, NoValidChains
}
fn (e: CertErr) display() -> Str
fn parse(der: Bytes) -> Certificate ! CertErr
fn parse_certificates(der: Bytes) -> List[Certificate] ! CertErr   // Go's ParseCertificates: concatenated DERs
fn parse_pem(pem: Bytes) -> List[Certificate] ! CertErr
struct Pkcs12 { key: crypto.PrivateKey, certificate: Certificate, ca: List[Certificate] }
fn parse_pkcs12(data: Bytes, password: Str) -> Pkcs12 ! CertErr
fn pkcs12_to_pem(data: Bytes, password: Str) -> List[crypto.PemBlock] ! CertErr   // pkcs12.ToPEM
fn parse_pkcs1_private_key(der: Bytes) -> crypto.PrivateKey ! CertErr   // Go's ParsePKCS1PrivateKey
fn parse_ec_private_key(der: Bytes) -> crypto.PrivateKey ! CertErr      // Go's ParseECPrivateKey
fn parse_pkcs8_private_key(der: Bytes) -> crypto.PrivateKey ! CertErr   // Go's ParsePKCS8PrivateKey
fn parse_pkcs1_public_key(der: Bytes) -> crypto.PublicKey ! CertErr     // Go's ParsePKCS1PublicKey
fn parse_pkix_public_key(der: Bytes) -> crypto.PublicKey ! CertErr      // Go's ParsePKIXPublicKey
fn marshal_pkcs1_private_key(k: crypto.PrivateKey) -> Bytes ! CertErr   // Go's MarshalPKCS1PrivateKey (Err for non-RSA)
fn marshal_ec_private_key(k: crypto.PrivateKey) -> Bytes ! CertErr      // Go's MarshalECPrivateKey (Err for non-ECDSA)
fn marshal_pkcs1_public_key(k: crypto.PublicKey) -> Bytes ! CertErr     // Go's MarshalPKCS1PublicKey (Err for non-RSA)
struct CertPool {}                                        // handle (decision 0626)
fn cert_pool(certs: List[Certificate]) -> CertPool ! CertErr
fn (var p: CertPool) add(c: Certificate) -> () ! CertErr
fn (var p: CertPool) add_cert_with_constraint(c: Certificate,
  constraint: fn(List[Certificate]) -> () ! CertErr) -> () ! CertErr   // Go's AddCertWithConstraint
fn (var p: CertPool) append_certs_from_pem(pem: Bytes) -> Bool         // Go's AppendCertsFromPEM
fn (p: CertPool) equal(other: CertPool) -> Bool                         // Go's Equal
fn (p: CertPool) certificates() -> List[Certificate]
fn (p: CertPool) len() -> Int
struct VerifyOptions {
  roots: List[Certificate] = [], root_pool: CertPool? = None,
  intermediates: List[Certificate] = [], intermediate_pool: CertPool? = None,
  dns_name: Str = "", at: Time, key_usages: List[ExtKeyUsage] = [],  // [] is [ServerAuth]
  certificate_policies: List[Oid] = []   // Go's CertificatePolicies; [] is any
}
fn (c: Certificate) verify(opts: VerifyOptions) -> List[List[Certificate]] ! CertErr
fn (c: Certificate) verify_hostname(host: Str) -> () ! CertErr
fn (c: Certificate) check_signature_from(parent: Certificate) -> () ! CertErr
fn system_roots(fs: Fs) -> List[Certificate] ! CertErr uses fs
fn (c: Certificate) pem() -> Bytes

struct Template {
  serial: Bytes = b"", subject: Name, not_before: Time, not_after: Time,
  dns_names: List[Str] = [], ip_addresses: List[netip.Addr] = [],
  email_addresses: List[Str] = [], uris: List[Str] = [],
  is_ca: Bool = false, max_path_len: Int? = None, basic_constraints_valid: Bool = false,
  key_usage: List[KeyUsage] = [], ext_key_usage: List[ExtKeyUsage] = [],
  subject_key_id: Bytes = b"",
  ocsp_servers: List[Str] = [], issuing_certificate_urls: List[Str] = [],
  crl_distribution_points: List[Str] = [],
  permitted_dns_domains_critical: Bool = false,
  permitted_dns_domains: List[Str] = [], excluded_dns_domains: List[Str] = [],
  permitted_ip_ranges: List[netip.Prefix] = [], excluded_ip_ranges: List[netip.Prefix] = [],
  permitted_email_addresses: List[Str] = [], excluded_email_addresses: List[Str] = [],
  permitted_uri_domains: List[Str] = [], excluded_uri_domains: List[Str] = [],
  policies: List[Str] = [], signature_algorithm: Str = "",
  extra_extensions: List[Extension] = []
}
fn create_certificate(r: Rand, t: Template, public_key: crypto.PublicKey,
  parent: Certificate?, key: crypto.PrivateKey) -> Certificate ! CertErr uses rand
fn create_certificate_with(r: Rand[rand], t: Template, public_key: crypto.PublicKey,
  parent: Certificate?, signer: crypto.Signer) -> Certificate ! CertErr uses rand  // Go's CreateCertificate with any crypto.Signer
fn self_signed(r: Rand, hosts: List[Str], now: Time, days: Int = 30) -> (Bytes, Bytes) ! CertErr uses rand

struct CertificateRequest {
  raw: Bytes, version: Int, signature_algorithm: Str, subject: Name,
  public_key: crypto.PublicKey?, dns_names: List[Str], ip_addresses: List[netip.Addr],
  email_addresses: List[Str], uris: List[Str], extensions: List[Extension],
  attributes: List[CsrAttribute] = []   // PKCS #10 attributes (Go's Attributes and challengePassword)
  raw_tbs_certificate_request: Bytes = b"", raw_subject_public_key_info: Bytes = b"", signature: Bytes = b""
}
struct CsrAttribute { oid: Str, values: List[Bytes] }   // each value's DER
struct RequestTemplate {
  subject: Name, dns_names: List[Str] = [], ip_addresses: List[netip.Addr] = [],
  email_addresses: List[Str] = [], uris: List[Str] = [], extra_extensions: List[Extension] = [],
  signature_algorithm: Str = ""   // Go's name, as Template's; empty: the key's default
}
fn create_request(r: Rand, t: RequestTemplate, key: crypto.PrivateKey) -> CertificateRequest ! CertErr uses rand
fn parse_request(der: Bytes) -> CertificateRequest ! CertErr
fn (q: CertificateRequest) check_signature() -> () ! CertErr
fn (q: CertificateRequest) pem() -> Bytes

struct RevokedCertificate { serial: Bytes, revoked_at: Time, reason: Int, extensions: List[Extension] }
struct RevocationList {
  raw: Bytes, signature_algorithm: Str, issuer: Name, number: Bytes,
  this_update: Time, next_update: Time?, revoked: List[RevokedCertificate],
  authority_key_id: Bytes, extensions: List[Extension],
  raw_tbs_revocation_list: Bytes = b"", signature: Bytes = b""
}
fn parse_revocation_list(der: Bytes) -> RevocationList ! CertErr
fn (l: RevocationList) check_signature_from(issuer: Certificate) -> () ! CertErr
struct RevocationListTemplate {
  number: Bytes, this_update: Time, next_update: Time,
  revoked: List[RevokedCertificate] = [], extra_extensions: List[Extension] = [],
  signature_algorithm: Str = ""
}
fn create_revocation_list(r: Rand, t: RevocationListTemplate, issuer: Certificate,
  key: crypto.PrivateKey) -> RevocationList ! CertErr uses rand
```
`parse_pkcs12` reads a PKCS #12 file (RFC 7292, a `.pfx` or `.p12`) as golang.org/x/crypto/pkcs12 does: a v3 file with a
SHA-1 MAC, `pbeWithSHAAnd3-KeyTripleDES-CBC` and `pbeWithSHAAnd40BitRC2-CBC` encryption (the only algorithms Go reads; a
PBES2 or AES file is `pkcs12: algorithm 1.2.840.113549.1.5.13 is not supported`), DER encoded. The password is the text
the file was made with (`""` also opens a file made with no password, as Go does); a wrong one is `pkcs12: decryption
password incorrect`. Deviations from Go's `Decode`, which accepts exactly one certificate and one key: any number of
certificates and bags are read, `ca` holds those other than the leaf, the leaf is the certificate whose `localKeyID`
names the key (else the first), and an unencrypted key bag is read too (on the native backends only). The corpus
(`internal/stdtest/testdata/corpus/pkcs12`) holds Go's three test files and two made with OpenSSL, each with the right
and a wrong password, truncated and bit-flipped; Go's results are the expected values.

`pkcs12_to_pem` is Go's `ToPEM`: every safe bag in file order as a PEM block, a certificate bag a `CERTIFICATE` block
of its DER, a PKCS #8 shrouded key bag a `PRIVATE KEY` block whose bytes are PKCS #1 (RSA) or SEC 1 (ECDSA), not PKCS
#8. The headers are the bag's `friendlyName`, `localKeyId` (lowercase hex) and `Microsoft CSP Name` attributes in the
file's order (a repeated one keeps its first place and the last value); others are dropped. Any number of bags of each
kind is read, none need be present, and another bag type (an unencrypted key bag too), an Ed25519 key, or an attribute
whose value does not read is an Err with Go's text (`don't know how to convert a safe bag of type OID`, `found unknown
private key type in PKCS#8 wrapping`, `pkcs12: odd-length BMP string`).

```
// a development certificate for a local HTTPS server
let (cert, key) = x509.self_signed(os.rand, ["localhost", "127.0.0.1"], os.clock.now())?
let srv = http.server(listener, routes).with_tls([http.tls_cert(cert, key)?])
```

```
fn check(os: Os, pem: Bytes, roots: Bytes) -> () ! Error uses clock {
  let chain = x509.parse_pem(pem)?
  let leaf = chain[0]
  os.stdio.println("${leaf.subject.display()} until ${leaf.not_after}")
  let _chains = leaf.verify(x509.VerifyOptions{roots: x509.parse_pem(roots)?,
    intermediates: chain[1..chain.len()], dns_name: "api.example.com", at: os.clock.now()})?
}
```

- A `CertPool` (Go's CertPool, decision 0626) holds certificates parsed
  once: `verify` parses `intermediates` on every call, and of `roots`
  only those whose `subject.raw` is the issuer of the leaf or of an
  intermediate (Go's lazyCert: parents are found by raw subject, and a
  root ends a chain), so a root that is no candidate is not parsed; a
  pool's certificates are never parsed again. `verify` trusts `roots` and `root_pool`'s together, and may
  pass through `intermediates` and `intermediate_pool`'s; neither roots
  nor a pool trusts nothing (`x509: certificate signed by unknown
  authority`). `cert_pool` and `add` keep one certificate per DER, in
  the order added, and fail on a DER that does not parse (a Certificate
  built by hand). A pool is a value: a copy does not see the other's
  later adds.
- `parse` is Go's ParseCertificate, with its checks and its error texts
  (`CertErr("x509: malformed certificate")`, ...). `parse_pem` parses
  each CERTIFICATE block of a PEM text in order (other blocks are
  skipped) and fails at the first that does not parse.
- Fields are Go's: `serial` is the serial number's magnitude, big endian;
  `signature_algorithm` is Go's `SignatureAlgorithm.String()`
  (`"SHA256-RSA"`, `"ECDSA-SHA256"`, `"SHA256-RSAPSS"`, `"Ed25519"`, `"0"`
  for one Go does not know); `public_key` is None for a key std/crypto
  has none for (DSA, X25519, an unknown algorithm); `uris` are each URI
  name's text as written (Go keeps a parsed url.URL, whose String()
  re-escapes: `a{b` prints as `a%7Bb`); `max_path_len` is None
  without a path length constraint; `key_usage` and `ext_key_usage` list
  what the extensions allow, extended usages in the extension's order;
  `extensions` is every extension in order, the value the DER inside its
  OCTET STRING. A time outside what a `Time` holds (1677 to 2262) is
  clamped to its nearest end. A Name's lists hold every value of their attribute,
  `common_name` and `serial_number` the last; `attributes()` is every
  attribute, the ones without a field included.
- `verify` is Go's Certificate.Verify with the given roots: every chain
  from `c` through `intermediates` to one of `roots` whose certificates
  are valid at `at`, allow one of `key_usages` (`Any` accepts any) and
  meet the name constraints and policies (empty `key_usages` is
  `[ServerAuth]`, as Go's nil), leaf first; with `dns_name`
  the leaf must be valid for it (`verify_hostname`). The error is Go's
  text (`"x509: certificate signed by unknown authority"`, `"x509:
  certificate has expired or is not yet valid: current time ... is
  after ..."`, ...). `check_signature_from` is Go's CheckSignatureFrom.
- `CertErr.kind` is Go's error type (decision 0643), for what Go's
  callers do with errors.As: `CertificateInvalid` (Go's
  CertificateInvalidError: its Reason and Detail, such as Expired with
  "current time ... is after ..."), `Hostname` (HostnameError: the host
  asked for, an IP without its brackets), `UnknownAuthority`,
  `InsecureAlgorithm` (Go's name of the algorithm),
  `ConstraintViolation`, `UnhandledCriticalExtension`; `Other`, the
  default, for an error Go returns untyped. `msg` is Go's text either way.
  `verify`, `verify_hostname` and both `check_signature_from` set it.
- `Oid` is Go's x509.OID: an object identifier whose arcs may be any
  size, held as its DER contents (`der`, Go's MarshalBinary); `==` is
  Go's Equal and the empty Oid is Go's zero `OID{}`. `parse_oid` is
  ParseOID (and UnmarshalText), `oid_from_ints` OIDFromInts (with Go's
  UInt64 wrap of 40 times the first arc plus the second: `[2, 2^64 - 1]`
  is 1.39), `oid_from_asn1_oid` OIDFromASN1OID, `oid_from_binary`
  UnmarshalBinary; each refuses with Go's text, "invalid oid" or "x509:
  OID components must be non-negative". `display` is String (and
  MarshalText), `equal_asn1_oid` EqualASN1OID, and `to_asn1_oid` Go's
  toASN1OID: the arcs when each value fits 31 bits. An Oid built from
  other contents displays as "" and equals no arcs. The OID fields of
  `Certificate`, `Extension` and `ExtKeyUsage.Other` stay dotted Str.
- `create_certificate` is Go's CreateCertificate: the TBS certificate
  of `t` for `public_key`, issued by `parent` (self-signed when None)
  and signed with `key`, in Go's encoding, so an Ed25519 or RSA
  certificate signed with PKCS #1 v1.5 is byte for byte Go's. The
  signature algorithm is `t.signature_algorithm` by Go's name (as
  `create_revocation_list` reads it: Go's error for one that is not the
  key's), else Go's default for the key (SHA256-RSA; ECDSA-SHA256,
  -SHA384, -SHA512 by curve; Ed25519; a P-224 key is `CertErr("x509:
  unknown elliptic curve")`). Its extensions, in Go's order
  (buildCertExtensions): key usage (critical), extended key usage, basic
  constraints (critical; made when `is_ca`, `max_path_len` or
  `basic_constraints_valid` is set), subject key id (on a CA, the first 20
  bytes of the SHA-256 of the key when `subject_key_id` is empty),
  authority key id (the parent's subject key id), authority information
  access (`ocsp_servers`, then `issuing_certificate_urls`), the SAN
  (critical when the subject is empty), certificate policies (`policies`,
  dotted OIDs whose arcs may be any size, as Go's OID; a bad one is
  `CertErr("invalid policy object identifier")`), name constraints (made
  when a permitted or excluded list is set; critical when
  `permitted_dns_domains_critical`; each subtree DNS, IP range as the
  masked address and mask, e-mail, then URI, IA5 checked as the SAN), CRL
  distribution points (each a full name URI); then `extra_extensions`,
  one of which replaces a made one with its OID. An empty `serial` is 20 random bytes with the top bit clear. A
  subject with `raw` set is used as it is (a parsed certificate's).
  Errors are Go's texts: a non-ASCII DNS name, e-mail or URI, a
  `max_path_len` on a non-CA, a key that is not the parent's.
- `self_signed` is for development and tests only: a fresh ECDSA P-256
  key and a self-signed certificate for `hosts` (IP addresses go to
  `ip_addresses`, the rest to `dns_names`), organization "Xo
  Development", digital signature and server authentication, valid from
  `now` for `days`; it returns the certificate's PEM and the key's PKCS
  #8 PEM. `pem()` is a certificate's (or request's) PEM block.
- `create_request` and `parse_request` are Go's CreateCertificateRequest
  and ParseCertificateRequest (PKCS #10): the names go into a requested
  SAN extension; `check_signature` checks the request's own signature.
  A request whose DER does not parse is `CertErr("x509: malformed
  certificate request")` where Go reports encoding/asn1's text.
- `parse_revocation_list` is Go's ParseRevocationList (RFC 5280 5):
  each revoked serial with its time, reason code and extensions, the CRL
  number and the authority key id; `check_signature_from(issuer)` is Go's
  RevocationList.CheckSignatureFrom. OCSP is not in std (Go keeps it in
  x/crypto).
- `create_revocation_list` is Go's CreateRevocationList: a v2 CRL whose
  issuer is the issuer's subject (its raw DER when it has one) and whose
  extensions are the authority key identifier (the issuer's subject key
  id), the CRL number, then `extra_extensions`; each entry's
  `extensions` go first and a nonzero `reason` adds the reasonCode
  extension. `signature_algorithm` names the algorithm as
  `Certificate.signature_algorithm` does (`""`: the key's default, as
  `create_certificate`). Errors are Go's texts, in Go's order. Unlike
  Go's template, `next_update` is always written: Go omits a zero
  NextUpdate, a time Xo's `Time` cannot hold.
- `system_roots(fs)` is the roots std/tls verifies servers against when
  given none (27): Linux's CA bundle and directories (`SSL_CERT_FILE`,
  `SSL_CERT_DIR`), Windows's ROOT store, and on macOS the system's anchor
  certificates (SecTrustCopyAnchorCertificates) with the user and admin
  trust settings applied as Go 1.16's loadSystemRoots: a certificate
  whose settings deny it for SSL is left out, one they trust as a root
  (TrustRoot or TrustAsRoot) is added, user settings override admin
  ones, and a setting for another policy or limited to a host name does
  not count. TLS on macOS asks the Security framework, which applies the
  same settings. Certificates that do not parse are left out.
- Tests: the corpus `x509create` makes every template both in Xo and in
  Go (equal bytes for Ed25519 and RSA, equal fields for ECDSA), and
  parses Go's requests and CRLs and mutated copies against Go's fields
  and errors. The corpus `x509` (internal/stdtest) parses every certificate of
  Go's crypto/x509 and crypto/tls testdata, a fifth of the NIST PKITS
  certificates, verify_test.go's and mutated copies, comparing every
  field and error text with Go's, and runs verify_test.go's verifyTests
  against Go's chains and errors, on every backend.
- Backends: native (std/native/x509.xo over the TLS stack's parser and
  verifier, std/native/llrt/x509cert.xo and x509verify.xo) and Go
  (crypto/x509).

## 42. std/rate

A token bucket rate limiter, golang.org/x/time/rate's `Limiter`: `limit`
tokens a second fill a bucket of `burst` tokens, which starts full; an
event takes n tokens. The limiter holds the `Clock` it reads, given at
`new`, so a test's virtual clock (`os.clock` in a test) makes it
deterministic. A `Limiter` is a handle: copies share the bucket, and
tasks may use it at once.

```xo
const INF: Float                                     // allows every event
fn new(limit: Float, burst: Int, clock: Clock) -> Limiter
fn every(interval: Duration) -> Float                // one token per interval
fn (l: Limiter) limit() -> Float
fn (l: Limiter) burst() -> Int
fn (l: Limiter) tokens() -> Float uses clock
fn (l: Limiter) allow() -> Bool uses clock
fn (l: Limiter) allow_n(n: Int) -> Bool uses clock
fn (l: Limiter) reserve() -> Reservation uses clock
fn (l: Limiter) reserve_n(n: Int) -> Reservation uses clock
fn (l: Limiter) wait() -> () ! RateErr uses clock
fn (l: Limiter) wait_n(n: Int) -> () ! RateErr uses clock
fn (l: Limiter) set_limit(limit: Float) uses clock
fn (l: Limiter) set_burst(burst: Int) uses clock
fn (r: Reservation) ok() -> Bool
fn (r: Reservation) delay() -> Duration uses clock
fn (r: Reservation) cancel() uses clock
open enum RateErr { Exceeds(n: Int, burst: Int), Canceled }
fn sometimes(clock: Clock, first: Int = 0, every: Int = 0, interval: Duration = 0s) -> Sometimes
fn (s: Sometimes) do[fx: Effects](f: fn() uses fx) uses (clock, fx)
```

- `allow_n` takes n tokens when the bucket has them and answers whether
  it did; `reserve_n` always takes them (the bucket may go negative) and
  says when the event may act: `delay()` is 0 when now is fine. A
  reservation of more than the burst is not `ok` and its delay is the
  longest Duration. `cancel` gives back the tokens later reservations
  have not counted on (Go's CancelAt).
- `wait_n` sleeps on the limiter's clock until n events may happen; it
  fails with `Exceeds` when n is over the burst (the limit not `INF`)
  and with `Canceled` when the task is cancelled while it waits, the
  tokens going back. Display: `rate: Wait(n=4) exceeds limiter's burst
  3`, `rate: canceled`.
- `set_limit` and `set_burst` keep the tokens so far. A limit of 0
  allows the burst once and then nothing; `INF` allows everything,
  whatever the burst. `every(d)` is `INF` for d of 0 or less.
- Answers are x/time/rate's to the bit (a random differential on the
  virtual clock, 2026-11-04): tokens use Go's `Duration.Seconds`, and a
  wait of forever acts at Xo's last Time (Go's Time reaches further)
  while `delay()` counts down from it as Go's does; nothing overflows.
- Go's API without a Context: Go's `WaitN(ctx, n)` deadline check is the
  task's cancellation; `AllowN(t, n)` and the other `*At` forms are the
  clock's time (a test sets it).
- `sometimes(clock, first:, every:, interval:)` is x/time's `Sometimes`
  (2026-11-15): `do(f)` runs f on the first call, on each of the first
  `first` calls, on every `every`th call, and when `interval` has passed
  on the clock since f last ran; with no rule set it runs f once (Go's
  zero value). Copies share the count; one call runs f at a time.

## 43. std/backoff

Exponential backoff with jitter and a retry loop, cenkalti/backoff v4's
`ExponentialBackOff` and `Retry`. The Clock and Rand are given per call,
so a test's virtual clock and a seeded or scripted Rand make it
deterministic.

```xo
struct Backoff {
  initial: Duration = 500ms
  multiplier: Float = 1.5
  randomization: Float = 0.5     // d drawn from [d - r d, d + r d]
  max_interval: Duration = 60s
  max_elapsed: Duration = 15m    // 0s: no limit
  max_tries: Int = 0             // calls of op; 0: no limit
}
fn (b: Backoff) delay(attempt: Int, rand: Rand) -> Duration uses rand
fn retry[T, E, fx: Effects](b: Backoff, clock: Clock, rand: Rand, op: fn() -> T ! E uses fx, retryable: fn(E) -> Bool) -> T ! E uses (clock, rand, fx)
fn retry_notify[T, E, fx: Effects, rx: Effects, nx: Effects](b: Backoff, clock: Clock, rand: Rand, op: fn() -> T ! E uses fx, retryable: fn(E) -> Bool uses rx, notify: fn(E, Duration) -> () uses nx) -> T ! E uses (clock, rand, fx, rx, nx)
fn always[E]() -> fn(E) -> Bool
fn ticker(b: Backoff, clock: Clock, rand: Rand) -> Ticker uses clock   // NewTicker
fn (t: Ticker) next() -> Time? uses (clock, rand)   // the next tick, sleeping until due
fn (t: Ticker) stop()
```

- `ticker` is cenkalti's Ticker pulled instead of read from a channel
  (2026-11-15): the first `next` answers at once, each later one sleeps
  on the clock until the last tick plus the next delay (drawn when the
  last tick was given, as Go's run does), and answers None once
  `max_tries` ticks were given, once the time since the ticker started
  plus the next delay passes `max_elapsed`, or after `stop` (also for a
  `next` sleeping toward its tick). One task reads a ticker's ticks.

- `delay(k, rand)` is the delay before retry k (0 first): `initial`
  multiplied k times by `multiplier`, truncated to whole nanoseconds at
  each step and capped at `max_interval`, then randomized as Go's
  getRandomValueFromInterval with one `rand.float()`.
- `retry` calls op; on `Err(e)` it answers `Err(e)` when `retryable(e)`
  is false, when `max_tries` calls were made, or when sleeping the next
  delay would pass `max_elapsed` since the first call; otherwise it
  sleeps that delay on clock (a cancellation point) and calls op again.
  `retryable` is required: `backoff.always()` retries every error, the
  same as cenkalti's default (its Permanent errors are `retryable`
  answering false).
- `retry_notify` is `retry` with cenkalti's RetryNotify: before each
  sleep it calls `notify(e, d)` with the error and the delay, to log or
  count retries; an error it answers is not notified. `retryable` and
  `notify` may have effects of their own (a log, a metric): each
  callback has its own effect variable.

## 44. std/crc32

Status: implemented on every backend (2026-10-29): Go's hash/crc32, run
by the Go backend itself (`std/rt/crc32.go`) and ported natively
(`std/native/crc32.xo`: IEEE on std/native/llrt/flate.xo's slicing-by-8
with arm64's crc32x instruction, Castagnoli on slicing-by-8 in
software); Go's values on its crc32_test.go inputs (corpus `crc32`). Pure.

```xo
enum Poly { Ieee, Castagnoli }
pub fn checksum(data: Bytes, poly: Poly = Poly.Ieee) -> Int             // ChecksumIEEE, Checksum(data, MakeTable(Castagnoli))
pub fn update(crc: Int, data: Bytes, poly: Poly = Poly.Ieee) -> Int     // Update
const IEEE: Int = 0xedb88320; const CASTAGNOLI: Int = 0x82f63b78; const KOOPMAN: Int = 0xeb31d82e
struct Table { poly: Int, entries: List[Int] }                          // Table
pub fn table(poly: Int) -> Table                                        // MakeTable
pub fn checksum_table(data: Bytes, t: Table) -> Int                     // Checksum
pub fn update_table(crc: Int, data: Bytes, t: Table) -> Int             // Update
```

- A checksum is 0 to 2^32 - 1. `update(checksum(a), b) == checksum(a +
  b)` and `update(0, d) == checksum(d)`, so a stream is checked a piece
  at a time.
- IEEE is the polynomial of gzip, zip, PNG and Ethernet; Castagnoli
  (CRC-32C) that of iSCSI, SCTP, ext4, Btrfs and many storage formats.
  `table(KOOPMAN)` or any other reversed 32 bit polynomial gives Go's
  MakeTable (2026-11-15); IEEE and CASTAGNOLI tables take the fast paths.

## 45. std/fnv

Status: implemented on every backend (2026-10-29): Go's hash/fnv, run by
the Go backend itself (`std/rt/fnv.go`) and ported natively
(`std/native/fnv.xo`); Go's values on its fnv_test.go inputs (corpus
`fnv`). Pure.

```xo
pub fn sum32(data: Bytes) -> Int          // New32: FNV-1, 0 to 2^32 - 1
pub fn sum32a(data: Bytes) -> Int         // New32a: FNV-1a
pub fn sum64(data: Bytes) -> Int          // New64: the Int's bits are Go's uint64
pub fn sum64a(data: Bytes) -> Int         // New64a
pub fn sum128(data: Bytes) -> Bytes       // New128: 16 bytes, big endian
pub fn sum128a(data: Bytes) -> Bytes      // New128a
pub fn update32(sum: Int, data: Bytes) -> Int
pub fn update32a(sum: Int, data: Bytes) -> Int
pub fn update64(sum: Int, data: Bytes) -> Int
pub fn update64a(sum: Int, data: Bytes) -> Int
pub fn update128(sum: Bytes, data: Bytes) -> Bytes    // faults unless sum is 16 bytes
pub fn update128a(sum: Bytes, data: Bytes) -> Bytes
```

- `updateN(sumN(a), b) == sumN(a + b)`: hashing a piece at a time, as
  Go's Write on one hash.
- FNV is fast and not cryptographic: for hash tables, sharding and
  checksums of trusted data, not where an attacker chooses the input
  (use std/crypto's digest there).
## 46. std/dns

DNS record lookups (decision 0417), Go's `net.LookupMX`, `LookupTXT`,
`LookupSRV`, `LookupAddr`, `LookupCNAME` and `LookupNS`. Free functions over a Net, `uses
net.dial` as `Net.lookup_host`: an attenuated Net (`only`) refuses a
name it does not admit with `Denied` (for `lookup_srv` the name checked
is `name`, for `lookup_addr` the address).

```xo
struct Mx { host: Str, pref: Int }
struct Srv { target: Str, port: Int, priority: Int, weight: Int }
struct Resolver { server: Str = "" }   // "": the system's servers
fn lookup_mx(n: Net, name: Str) -> List[Mx] ! NetErr uses net.dial
fn lookup_txt(n: Net, name: Str) -> List[Str] ! NetErr uses net.dial
fn lookup_srv(n: Net, service: Str, proto: Str, name: Str) -> List[Srv] ! NetErr uses net.dial
fn lookup_addr(n: Net, ip: Str) -> List[Str] ! NetErr uses net.dial
fn lookup_cname(n: Net, host: Str) -> Str ! NetErr uses net.dial
fn lookup_ns(n: Net, name: Str) -> List[Str] ! NetErr uses net.dial
// and the same six as methods of Resolver, with
fn (r: Resolver) lookup_host(n: Net, host: Str) -> List[Str] ! NetErr uses net.dial
```

- The free functions are `Resolver{}`'s. A Resolver with `server`
  ("127.0.0.1:5353", a numeric host and a port) sends every query to that
  server only, as Go's `Resolver{PreferGo: true, Dial: ...}`; otherwise
  the servers, search list and options of /etc/resolv.conf apply, read on
  every lookup.
- Names come back rooted ("mx1.example.com."), with their case as the
  server sent it. `lookup_mx` orders by preference, equal preferences
  shuffled; `lookup_srv` asks for `_service._proto.name` (`name` alone
  when service and proto are both ""), orders by priority and shuffles
  each priority's records by weight (RFC 2782); `lookup_txt` joins each
  record's character strings; `lookup_addr` asks for the PTR records of
  the address's in-addr.arpa or ip6.arpa name, after /etc/hosts (its
  names lowercased and rooted). `lookup_cname` is Go's: /etc/hosts
  first, then the owner of the A (or AAAA) answer's first address record
  (the canonical name after any CNAME chain), else a CNAME query's
  target. Under SERVFAIL or REFUSED it keeps the server's reason
  ("server misbehaving") where Go's LookupCNAME answers "no such host"
  for every failure; a known difference (ask #702, owner 2026-12-04).
  `lookup_ns` gives the name servers, rooted.
  `Resolver.lookup_host` is Go's `Resolver.LookupHost` against that
  server: an IP literal comes back as itself, then /etc/hosts, then the A
  and AAAA records, sorted as `Net.lookup_host` sorts (RFC 6724).
- A record whose name is not a domain name (Go's isDomainName), or a TXT
  record that is not UTF-8, is left out: the call is `Ok` with the
  valid records when there is at least one, and `Err(Io)` ("DNS response
  contained records which contain invalid names") when every record was
  left out. Go returns the valid records together with that error.
- Errors are `Io` with Go's DNSError text: "lookup NAME on SERVER: no
  such host" (NXDOMAIN, or no record of the type), "... server
  misbehaving" (SERVFAIL, or no server answered), "lookup IP:
  unrecognized address" for an address that does not parse. A FakeNet
  (without `xo test --real`) has no DNS: every lookup is "no such host".
- The native backends use Xo's own DNS client (std/native/llrt/dns.xo,
  the one `lookup_host` uses on Linux) on Linux and macOS: UDP with TCP
  when an answer is truncated. macOS's scoped resolvers (a VPN's split
  DNS in `scutil --dns`) are not consulted, as Go's own resolver does not
  consult them. On Windows the same client asks the DNS servers of the
  network adapters that are up (GetAdaptersAddresses) and reads the system
  directory's drivers\etc\hosts, as Go's pure Go resolver does there,
  unlike Go's default on Windows (the system resolver): Windows' name
  resolution policies (NRPT, a VPN's split DNS), its DNS over HTTPS
  setting and its cache are not consulted (decision 0427).
  The Go backend uses Go's resolver on every OS.

## 47. std/deque

A double ended queue on a ring buffer, as a Go slice ring or
`container/list` used as a queue. A std module rather than the prelude:
prelude type names cannot be redeclared (core 1.4), so a program's own
`Deque` keeps compiling. Pure.

```xo
struct Deque[T] {}
pub fn new[T](cap: Int = 0) -> Deque[T]
fn (var d: Deque[T]) push_back(x: T)
fn (var d: Deque[T]) push_front(x: T)
fn (var d: Deque[T]) pop_front() -> T?          // None when empty
fn (var d: Deque[T]) pop_back() -> T?
fn (d: Deque[T]) front() -> T?
fn (d: Deque[T]) back() -> T?
fn (d: Deque[T]) get(i: Int) -> T?              // from the front; None out of range
fn (d: Deque[T]) len() -> Int
fn (d: Deque[T]) is_empty() -> Bool
fn (d: Deque[T]) to_list() -> List[T]           // front to back
```

- Both ends are O(1), amortized: a full ring doubles (at least 8
  slots), copying its elements once. A popped element is released at
  once.
- A `Deque` is a value, as `List`: a copy shares the ring until one of
  them is written, and that write copies the ring once (O(n)). Pass it
  by `var` or keep it in one place to avoid the copy.
- There is no `for x in d` (core 3.5 iterates the built in collections
  only): `for x in d.to_list()`.

## 48. std/png

Go's image/png over whole buffers: `decode`, `decode_config` and `encode`
(decision 0466). Images are std/image's `Image` (decision 0578 step 6,
since 0.58; std/png's own `Image` and `Model` are gone): `decode` returns
one of Go's seven PNG image types as its `image.Model`, with Go's `Pix`
layout, so the pixel bytes are what Go's decoder returns and what Go's
encoder takes. Pure; decode and encode go through std/compress.

```xo
struct Config { width: Int, height: Int, model: image.Model, palette: List[Int] = [] }  // palette: Paletted only, with tRNS alpha (Go's ColorModel)
enum Compression { Default, None, Speed, Best } derive Eq
open enum PngErr { Format(msg: Str), Unsupported(msg: Str), Truncated, Flate(msg: Str) }
fn (e: PngErr) display() -> Str
fn decode(data: Bytes, max_pixels: Int = 100000000) -> image.Image ! PngErr
fn decode_config(data: Bytes) -> Config ! PngErr
fn encode(img: image.Image, level: Compression = Compression.Default) -> Bytes ! PngErr
```

- `decode` returns the type Go's `png.Decode` does: gray is Gray (8 bit or
  less, scaled to 8) or Gray16; palette color types are Paletted (a palette
  grows to the largest index in the data, new entries opaque black); opaque
  truecolor is RGBA or RGBA64; truecolor or gray with alpha or a tRNS chunk
  is NRGBA or NRGBA64. Adam7 interlacing is read. Chunk order, lengths and
  CRC-32 checks are Go's, in Go's order.
- `PngErr` carries Go's errors: `Format` and `Unsupported` with the text after
  `png: invalid format: ` or `png: unsupported feature: ` (`display` gives the
  full text), `Truncated` for `unexpected EOF`, and `Flate` for the zlib
  reader's own errors. A header over `max_pixels` pixels is `Format("image too
  large")`, refused before anything is allocated (Go allocates from the
  header). Where a file has more than one fault in its pixel data stream the
  error that comes first can differ from Go's (Go inflates as it reads rows;
  Xo inflates a buffer and reads again for the rows before an error); the file
  is refused either way, and every error outside the stream is Go's exactly.
- `encode` writes Go's bytes at every level: the filter chosen per row by the
  sum of absolute differences (none for Paletted or `Compression.None`), 8 or
  16 bit truecolor or gray, 1, 2, 4 or 8 bit palettes with a tRNS chunk for
  palette alpha, truecolor with alpha only when a pixel is not opaque, IDAT
  chunks of 32,768 bytes, and the zlib stream at the same level
  (`Speed` is zlib 1, `Best` 9). A sub image is cropped first. CMYK and
  YCbCr are `Unsupported` (Go's encoder converts them; convert with
  `to_rgba` or `to_nrgba`). It faults when `pix` is not the size the
  model, width and height say.
- Not ported: the `image.Image` interface and other color models, `png`'s
  `EncoderBufferPool`, interlaced encode (Go has none).

## 49. std/jpeg

Go's image/jpeg decoder and encoder over whole buffers: `decode`,
`decode_config` (decision 0467) and `encode` (decision 0510). Baseline and progressive JPEG, every chroma subsampling
ratio Go supports, restart intervals, Adobe CMYK, YCCK and RGB, and Go
1.26's integer IDCT, so the decoded planes are the bytes Go's decoder
returns. Images are std/image's `Image` (decision 0578 step 6, since
0.58; std/jpeg's own `Image`, `Model`, `chroma_width`, `chroma_height` and
`to_rgba` are gone, std/image has `chroma_width`, `chroma_height` and
`to_rgba`). Pure.

```xo
struct Config { width: Int, height: Int, model: image.Model }
open enum JpegErr { Format(msg: Str), Unsupported(msg: Str), Truncated, Encode(msg: Str) }
fn (e: JpegErr) display() -> Str
fn decode(data: Bytes, max_pixels: Int = 100000000) -> image.Image ! JpegErr
fn decode_config(data: Bytes) -> Config ! JpegErr
fn encode(img: image.Image, quality: Int = 75) -> Bytes ! JpegErr
```

- `decode` returns the type Go's `jpeg.Decode` does: Gray for one component,
  YCbCr for three (with the chroma `subsample` ratio), CMYK for four
  components (Adobe transform 0 or 2, the YCCK case, converted as Go does),
  and RGBA for an RGB JPEG (an Adobe marker that says RGB, or components named
  R, G and B). Rows are tight (no stride padding): a plane has exactly
  `width * height` bytes (chroma planes `chroma_width() * chroma_height()`).
- `JpegErr` carries Go's errors: `Format` and `Unsupported` with the text after
  `invalid JPEG format: ` or `unsupported JPEG feature: ` (`display` gives the
  full text) and `Truncated` for `unexpected EOF`. A frame header asking for
  more than `max_pixels` pixels is `Format("image too large")`, refused before
  anything is allocated (Go allocates from the header).
- `encode` is Go's `jpeg.Encode` with `Options{Quality: quality}`, byte for
  byte: baseline JPEG with the standard Huffman tables, quality scaled
  quantization tables, Go's integer forward DCT, one component for Gray and
  4:2:0 for every other input (a YCbCr of any `subsample` is resampled as Go
  does; RGBA ignores alpha, as Go's `image.RGBA` fast path; CMYK goes through
  Go's generic path; another model is converted with `to_rgba` first, and a
  Gray, CMYK or RGBA sub image is cropped; a YCbCr sub image is a fault). `quality` is clamped to 1..100. A width or height of
  65,536 or more is `Encode("jpeg: image is too large to encode")`; an
  `Image` whose `pix` or planes do not match its size is a fault, as in
  `png.encode`. A zero size image gives what Go gives.
- Not ported: the `image.Image` interface, a streaming encoder, and the
  `Reader` interface (whole buffers only).

## 50. std/cbor

RFC 8949 CBOR over a `Value` tree (decision 0468): encode with the preferred
serialization, decode definite and indefinite lengths with limits, the
diagnostic notation of section 8, and the JSON bridge of section 6. Pure.

```xo
enum Value { Uint(n: UInt64), Nint(n: UInt64), ByteString(b: Bytes), TextString(s: Str),
             Array(items: List[Value]), Map(pairs: List[(Value, Value)]), Tag(num: UInt64, v: Value),
             Simple(n: Int), Bool(b: Bool), Null, Undefined, Float(f: Float) }
open enum CborErr { Truncated, Syntax(msg: Str), Invalid(msg: Str), Limit(msg: Str) }
fn (e: CborErr) display() -> Str
fn from_int(n: Int) -> Value
fn (v: Value) to_int() -> Int?
fn (v: Value) get(key: Str) -> Value?
fn encode(v: Value, deterministic: Bool = false) -> Bytes ! CborErr
enum KeyOrder { Unsorted, Bytewise, LengthFirst }   // SortMode; LengthFirst is RFC 7049's Canonical CBOR
fn encode_sorted(v: Value, order: KeyOrder) -> Bytes ! CborErr
enum BigConvert { Shortest, None, Reject }          // BigIntConvertMode
fn from_big(n: big.BigInt, convert: BigConvert = Shortest) -> Value ! CborErr   // major 0/1 when it fits, else tag 2/3
fn (v: Value) to_big() -> big.BigInt?               // an integer or bignum of any size
// DecodeOptions.reject_bignum refuses tags 2 and 3 (BignumTagForbidden)
enum TimeFormat { Unix, UnixMicro, UnixDynamic, Rfc3339, Rfc3339Nano }   // TimeMode
fn from_time_as(t: Time, format: TimeFormat, tag: Bool = false) -> Value   // tag: 0 on text, 1 on a number
enum TagRule { Ignored, Optional, Required }        // DecTagMode
fn (v: Value) to_time(rule: TagRule = Optional, bytes: Bool = false) -> Time ! CborErr
enum Indefinite { ByteString, TextString, Array, Map }
struct Encoder                                      // a stream writer (fxamacker's Encoder)
fn encoder(order: KeyOrder = Unsorted) -> Encoder
fn (var e: Encoder) encode(v: Value) -> () ! CborErr          // in an indefinite string: a chunk of its type, else Type
fn (var e: Encoder) start_indefinite(kind: Indefinite)
fn (var e: Encoder) end_indefinite() -> () ! CborErr          // the break; Invalid outside an indefinite item
fn (e: Encoder) bytes() -> Bytes
fn decode(data: Bytes, max_depth: Int = 128, reject_dup_keys: Bool = false) -> Value ! CborErr
fn decode_prefix(data: Bytes, max_depth: Int = 128, reject_dup_keys: Bool = false) -> (Value, Int) ! CborErr
fn well_formed(data: Bytes, max_depth: Int = 128) -> Bool
struct DecodeOptions { max_depth: Int = 128, reject_dup_keys: Bool = false, max_array_elements: Int = 0, max_map_pairs: Int = 0,
  reject_indefinite: Bool = false, reject_tags: Bool = false, reject_nan: Bool = false, reject_inf: Bool = false, rejected_simple: List[Int] = [] }
fn decode_with(data: Bytes, opts: DecodeOptions) -> Value ! CborErr                 // fxamacker's DecOptions
fn decode_prefix_with(data: Bytes, opts: DecodeOptions) -> (Value, Int) ! CborErr
fn (v: Value) diagnostic() -> Str
fn diagnose(data: Bytes) -> Str ! CborErr            // fxamacker's Diagnose: from the bytes, indefinite lengths keep `_` ([_ 1], (_ h'01'), ''_)
enum DiagBytes { Base16, Base32, Base32Hex, Base64 }   // h'..', b32'..', h32'..', b64'..' (base64url), unpadded
fn (v: Value) diagnostic_with(bytes: DiagBytes) -> Str
struct DiagOptions { byte_string_encoding: DiagBytes = Base16, byte_string_hex_whitespace: Bool = false,
  byte_string_text: Bool = false, byte_string_embedded_cbor: Bool = false,
  cbor_sequence: Bool = false, float_precision_indicator: Bool = false }   // fxamacker's DiagOptions
fn (v: Value) diagnostic_opts(options: DiagOptions) -> Str
fn diagnose_with(data: Bytes, options: DiagOptions) -> Str ! CborErr
struct Raw { bytes: Bytes }                         // RawMessage: a derive Cbor field kept as its encoding (preferred serialization); empty is null
fn (r: Raw) value() -> Value ! CborErr
fn (v: Value) to_json() -> json.Value ! CborErr
fn from_json(j: json.Value) -> Value
```

- The model holds the whole format: `Uint(n)` is n and `Nint(n)` is -1-n, each
  to 64 bits, so every integer CBOR can write is a value; a map keeps its pairs
  in order with any key; `Simple(n)` is a simple value other than false, true,
  null and undefined (0 to 19, 32 to 255).
- `encode` writes the preferred serialization: shortest integer heads, the
  shortest of half, single and double that holds a float (NaN as `f97e00`,
  infinities as half), definite lengths. With `deterministic` the pairs of
  every map are sorted bytewise by the encoding of the key (RFC 8949 4.2.1).
  `Simple(n)` outside 0 to 19 and 32 to 255 is `Invalid`.
- `decode` reads one item and refuses data after it (`Invalid`); `decode_prefix`
  returns the number of bytes used (a CBOR sequence, RFC 8742). Indefinite
  length strings, arrays and maps are read into definite values. `Truncated`
  is data that ends inside an item, a length past the data included (nothing is
  allocated from a length); `Syntax` is what is not well formed (additional
  information 28 to 30, a break outside an indefinite item, a wrong or
  indefinite chunk, a map with an odd count, a two byte simple value below 32);
  `Invalid` is text that is not UTF-8 (each chunk of an indefinite text string
  is checked) and, with `reject_dup_keys`, a repeated map key (keys compare by
  their deterministic encoding; a NaN key is never a repeat); `Limit` is nesting
  past `max_depth` (arrays, maps and chains of tags; one tag does not count).
- `well_formed` is RFC 8949 section 5.3.1: no UTF-8 or key checks.
- `diagnostic` is section 8 notation, with a bignum (tag 2 or 3 on a byte
  string) written as its number and floats as ES6 number text with a decimal
  point (`1.0`, `1.0e+300`, `NaN`, `Infinity`). `DiagOptions` (fxamacker's
  DiagOptions): `byte_string_text` writes a non-empty valid UTF-8 byte string
  as `'hello'` (quotes and backslashes escaped); `byte_string_embedded_cbor`
  writes a non-empty byte string that is a valid CBOR sequence as `<<1, 2>>`
  and otherwise writes its own encoding; `byte_string_hex_whitespace` writes
  base16 as `h'48 65'`; `byte_string_encoding` is the base encoding;
  `float_precision_indicator` adds `_1`, `_2` or `_3` to finite half, single
  and double floats (`diagnose_with` knows the width from the bytes;
  `diagnostic_opts` of a `Value` writes `_3`); `cbor_sequence` makes
  `diagnose_with` read every item of a CBOR sequence separated by `, `, and
  a trailing incomplete or invalid item is an error. Embedded CBOR is read
  with the same options.
- `to_json` follows section 6.2: byte strings as base64url without padding,
  tags dropped, `Undefined` as null, `Simple(n)` as the text `simple(n)`, map
  keys of text, integer, float, bool and null kinds as their text; NaN,
  infinity and other keys are `Invalid`. `from_json` follows 6.1.
- `derive Cbor` (decision 0527, core 2.9) gives a struct typed `marshal[T]`,
  `unmarshal[T]` and `unmarshal_prefix[T]`, matching fxamacker/cbor/v2's
  `Marshal` and `Unmarshal` (differential corpus `testdata/corpus/cbor`,
  2,000 typed cases):
  - Fields: Str, Int, Float, Bool, Bytes, Time, Duration, `cbor.Value`, an
    Option, a List, a `Map[Str, V]` of those, or a struct that derives Cbor.
    Key: the field's `cbor "key,options"` string, else its `as` string, else
    its name; options `omitempty`, `omitzero` (the same here), `keyasint`;
    `-` skips the field; `cbor ",toarray"` on a struct's first field writes the struct as an
    array in field order and reads an array of exactly that many items.
  - `derive Cbor(tag: N, tag_rule: optional | required | ignored)`
    (decision 0665, core 2.9) is fxamacker's TagSet for the type: the value
    is written as tag N wherever it appears (EncTagRequired), and decoded
    as DecTagOptional, DecTagRequired or DecTagIgnored, with WrongTagError's
    and `expect CBOR tag value` texts (golden cbor_derive_tag, its output
    fxamacker v2.9.0's under the same TagSet). One type has one tag; a
    `Value` takes `Value.Tag` as before.
  - `marshal` writes a map of the fields (keys sorted when `deterministic`),
    Float in the shortest form, Time as integer seconds or, with a fraction,
    a float (fxamacker's TimeUnixDynamic), Duration as integer nanoseconds,
    None as null. Its generated code writes the encoding directly, with no
    `Value` tree (decision 0559), through std/cbor's helpers for generated
    code: `put_head(out, major, n)`, `put_int`, `put_float`, `put_text`,
    `put_bytes` (each appends one item to a `BytesBuilder`), `put_value(out,
    v, deterministic)` (a `Value` field, as `encode` writes it) and
    `det_keys(keys)` (text keys in the deterministic order).
  - `unmarshal` matches a text key exactly, then ignoring case, and the first
    key to reach a field wins; a `keyasint` field also takes its number as
    text. Null leaves a field alone; tags are transparent after fxamacker's
    checks of tags 0 to 3 (the tag 2 and 3 big integers read into Int when
    they fit); an array of small integers reads as Bytes; an integer reads as
    a Float. The first type mismatch is kept (`CborErr.Type`), naming the
    struct field it came from (`cannot unmarshal KIND into Go struct field
    STRUCT.FIELD of type T`), and decoding goes on; `strict: true` also
    makes a key no field names an error. A repeated map key with
    `reject_dup_keys` is `Invalid` `found duplicate map key KEY at map
    element index INDEX` (Go's `%#v` key text and 0-based pair index, as
    `DupMapKeyError`).
- Not ported: streaming, the date and time tag helpers.

## 51. std/crc64

Status: implemented on every backend (2026-11-03): Go's hash/crc64, run
by the Go backend itself (`std/rt/crc64.go`) and ported natively
(`std/native/crc64.xo`: slicing-by-8 over Go's tables); Go's values on
its golden strings and on pseudo random buffers of 0 to 1,500,000 bytes
(corpus `crc64`). Pure.

```xo
enum Poly { Iso, Ecma, Nvme }  // Nvme: CRC-64/NVME, 0x9a6c9329ac4bc9b5 reversed (S3's default checksum); check value of "123456789" 0xae8b14860a799888
pub fn checksum(data: Bytes, poly: Poly = Poly.Iso) -> Int             // Checksum(data, MakeTable(poly))
pub fn update(crc: Int, data: Bytes, poly: Poly = Poly.Iso) -> Int     // Update
```

- A checksum is 64 bits: the Int's bits are Go's uint64, so one past 2^63
  is negative (as `fnv.sum64`). `update(checksum(a), b) == checksum(a +
  b)` and `update(0, d) == checksum(d)`.
- ISO is the polynomial of Redis and HDLC; ECMA that of xz.

## 52. std/adler32

Status: implemented on every backend (2026-11-03): Go's hash/adler32, run
by the Go backend itself (`std/rt/adler32.go`) and ported natively
(`std/native/adler32.xo`); Go's values on its golden strings and on
pseudo random buffers (corpus `adler32`). Pure.

```xo
pub fn checksum(data: Bytes) -> Int          // Checksum: 0 to 2^32 - 1, 1 for empty data
pub fn update(sum: Int, data: Bytes) -> Int  // Write on a digest at that state
```

- `update(checksum(a), b) == checksum(a + b)` and `update(1, d) ==
  checksum(d)`.
- Adler-32 is the checksum of zlib (RFC 1950). It is weak on short inputs:
  for detecting corruption, not for hashing.

## 55. std/bufio

Status: implemented on every backend (2026-11-03, decision 0471): `std/native/bufio.xo` on the native
backends and `std/rt/bufio.go` on the Go backend (one algorithm in both), checked against Go's
bufio.Reader (ReadBytes, Peek, Read) and io.ReadFull on 700 scripted data and chunking cases
(`internal/stdtest/testdata/corpus/bufio`, generated by `go run ./scripts/stdcorpus bufio`).

```xo
open enum BufErr { Net(err: NetErr), TooLong, UnexpectedEof, InvalidUnreadByte, InvalidUnreadRune, NegativeCount }   // the stream's text, `bufio: record too long`, `bufio: unexpected EOF`, then Go's ErrInvalidUnreadByte, ErrInvalidUnreadRune, ErrNegativeCount texts
fn reader(s: Stream, size: Int = 4096) -> Reader           // size at least 16; Reader is move only
fn (var r: Reader) read(max: Int) -> Bytes? ! NetErr uses net            // up to max bytes; None at the end
fn (var r: Reader) read_until(delim: UInt8, limit: Int = 1048576) -> Bytes? ! BufErr uses net
fn (var r: Reader) read_line(limit: Int = 1048576) -> Str? ! BufErr uses net
fn (var r: Reader) read_exact(n: Int) -> Bytes ! BufErr uses net
fn (var r: Reader) peek(n: Int) -> Bytes ! BufErr uses net
fn (r: Reader) buffered() -> Int
// task #1738 (2026-12-08): the rest of Go's Reader, and its Writer
fn (r: Reader) size() -> Int
fn (var r: Reader) read_byte() -> UInt8? ! NetErr uses net
fn (var r: Reader) unread_byte() -> () ! BufErr               // InvalidUnreadByte unless the last call read
fn (var r: Reader) read_rune() -> (Rune, Int)? ! NetErr uses net   // (U+FFFD, 1) for a bad byte
fn (var r: Reader) unread_rune() -> () ! BufErr               // InvalidUnreadRune unless the last call was read_rune
fn (var r: Reader) discard(n: Int) -> Int ! BufErr uses net   // fewer only at the end; NegativeCount below 0
fn (var r: Reader) write_to(dst: Stream) -> Int ! CopyErr[NetErr, NetErr] uses net
fn (var r: Reader) reset(s: Stream)
fn writer(s: Stream, size: Int = 4096) -> Writer             // size under 1 is 4096; Writer is move only
fn (var w: Writer) write(data: Bytes) -> () ! NetErr uses net
fn (var w: Writer) write_byte(c: UInt8) -> () ! NetErr uses net
fn (var w: Writer) write_rune(r: Rune) -> Int ! NetErr uses net
fn (var w: Writer) write_str(s: Str) -> () ! NetErr uses net
fn (var w: Writer) flush() -> () ! NetErr uses net
fn (var w: Writer) read_from(src: Stream) -> Int ! CopyErr[NetErr, NetErr] uses net   // not flushed at the end
fn (w: Writer) size() -> Int
fn (w: Writer) buffered() -> Int
fn (w: Writer) available() -> Int
fn (var w: Writer) reset(s: Stream)                           // drops the buffer and the error
// decision 762 (2026-12-07): Go's Scanner, over the same Reader
fn scanner(s: Stream) -> Scanner                    // Scanner is move only
fn (var s: Scanner) split(sp: Split)                // before the first scan
fn (var s: Scanner) max_token(n: Int)               // default 1 MiB (read_line's limit)
fn (var s: Scanner) scan() -> Bool ! BufErr uses net
fn (s: Scanner) bytes() -> Bytes
fn (s: Scanner) text() -> Str                       // lossy, as read_line
fn (s: Scanner) err() -> BufErr?
enum Split { Lines, Words, Runes, Bytes, Custom(f: SplitFn) }   // Go's four splitters and a SplitFunc
type SplitFn = fn(Bytes, Bool) -> (Int, Bytes?, SplitEnd)       // advance, token, end (no error)
enum SplitEnd { More, Final }                       // Final is Go's ErrFinalToken
```

- Any `Stream` (a Conn, a ServerConn, a TLS connection, a test's fake) is read; the Reader keeps the chunk
  it last read and a record that lies inside one chunk is a view of it, so a line costs no copy; a record
  that spans chunks is gathered once.
- `read_until` returns the bytes up to and including `delim` (Go's ReadBytes); at the end of the stream
  the bytes left, if any, are the last record, and None means none were left. When `limit` bytes arrive
  without `delim` it fails with `TooLong`: the chunks of the record already gathered are dropped and the
  current chunk stays buffered, so a caller closes the connection.
- `read_line` is `read_until('\n')` with the "\n" or "\r\n" cut, invalid UTF-8 as U+FFFD for each
  invalid byte; a last line without an ending is a line.
- `read_exact(n)` is io.ReadFull: `UnexpectedEof` when the stream ends first (what was read is lost); n 0
  is empty. `peek(n)` does not consume, and returns fewer than n only at the end of the stream.
- `read(0)`, `peek(0)` and `read_exact(0)` return empty without reading.
- `scanner` reads through a Reader: `scan` returns the next token (`false` at the end), and `split` is
  Go's ScanLines, ScanWords, ScanRunes or ScanBytes, or a `Custom` SplitFunc of
  `(data, at_eof) -> (advance, token, end)`: a `Final` token ends the scan (Go's ErrFinalToken, an empty
  last token included), and a SplitFunc has no error return (a stream's failures are the Reader's). A
  token that must buffer past `max_token` bytes, the delimiter included, fails with `TooLong` (Go's
  ErrTooLong past its buffer). A token longer than one chunk is gathered in the Scanner's buffer, up to
  `max_token`; an incomplete rune waits for the rest, as Go's ScanRunes, and one bad byte is one U+FFFD
  token. Checked against Go's ScanLines, ScanWords, ScanRunes, ScanBytes and commaSplit tests
  (`internal/stdtest/testdata/corpus/bufioscan`, generated by `go run ./scripts/bufioscantests`).
- `unread_byte` steps back over the last byte of a read (read, read_byte, read_rune, read_until,
  read_line, read_exact); peek, discard, write_to and the unreads are not reads, as in Go. `unread_rune`
  steps back only right after `read_rune`. `discard` returns the bytes skipped, fewer at the end of the
  stream (Go's io.EOF is that short count).
- A `Writer` gathers writes in its buffer and writes it to the stream when it fills or on `flush`; a write
  at least as large as the buffer, with nothing buffered, goes straight to the stream. A failed stream
  write is kept: every later write and flush returns it and the bytes stay buffered, until `reset`. Call
  `flush` before closing the stream.
- Not in std/bufio, with reasons (task #1738): Go's ReadWriter (hold a Reader and a Writer over the same
  Stream); ReadSlice and ErrBufferFull (read_until gathers across chunks); a read that returns bytes and
  an error together or a write that takes part of its bytes (a Stream's read is bytes or an error and its
  write is whole or an error), so Go's error-timing, ClearError, short-write and
  ReadFrom-error tests have no counterpart. Go's tests for the rest run in std/bufio_test.xo.

## 54. std/charset

Status: implemented on every backend (2026-11-03, decision 0470; Shift JIS, EUC-KR and GBK
2026-12-05, task #1457; GB18030 2026-12-05, task #1468): one source, `std/charset.xo`;
golang.org/x/text v0.42.0's UTF-16, Latin-1, Windows-1252, Shift JIS, EUC-KR, GBK and GB18030 and
Go's unicode/utf16, on hand picked and seeded
random inputs (`internal/stdtest/testdata/corpus/charset`, generated by `go run ./scripts/stdcorpus
charset` from scripts/stdcorpus/charsetoracle) and an x/text reference property. Pure.

```xo
enum Charset { Utf8, Utf16Le, Utf16Be, Utf16Bom, Latin1, Windows1252, Sjis, EucKr, Gbk, Gb18030 }   // derive Eq, Display
struct CharsetErr { offset: Int, msg: Str }       // displays `charset: MSG at byte OFFSET`
pub fn decode(data: Bytes, cs: Charset, lossy: Bool = false) -> Str ! CharsetErr
pub fn encode(text: Str, cs: Charset) -> Bytes ! CharsetErr
pub fn lookup(label: Str) -> Charset?
pub fn utf16_units(text: Str) -> List[Int]          // Go's utf16.Encode
pub fn from_utf16_units(units: List[Int]) -> Str    // Go's utf16.Decode
pub const REPLACEMENT_CHAR: Rune = '\u{FFFD}'        // unicode.ReplacementChar
pub fn utf16_is_surrogate(u: Int) -> Bool           // utf16.IsSurrogate (2026-11-15)
pub fn utf16_rune_len(cp: Int) -> Int               // utf16.RuneLen: 1, 2, or -1
pub fn utf16_encode_rune(cp: Int) -> (Int, Int)     // utf16.EncodeRune; (0xFFFD, 0xFFFD) without a pair
pub fn utf16_decode_rune(u1: Int, u2: Int) -> Rune  // utf16.DecodeRune; U+FFFD for a bad pair
pub fn utf16_append_rune(units: List[Int], cp: Int) -> List[Int]   // utf16.AppendRune
pub fn utf8_decode_last_rune(b: Bytes) -> (Rune, Int)   // utf8.DecodeLastRune: (U+FFFD, 1) invalid, (U+FFFD, 0) empty
pub fn utf8_decode_last_rune_str(s: Str) -> (Rune, Int) // utf8.DecodeLastRuneInString
pub fn utf8_full_rune(b: Bytes) -> Bool                 // utf8.FullRune: false only for a valid sequence cut short (or empty)
pub fn utf8_full_rune_str(s: Str) -> Bool               // utf8.FullRuneInString
pub fn utf8_rune_start(b: Int) -> Bool                  // utf8.RuneStart: not a continuation byte
```

- `Utf16Le` and `Utf16Be` read and write no byte order mark (a U+FEFF stays a character); `Utf16Bom`
  reads FF FE or FE FF and drops it, little endian when there is none, and writes FF FE and little
  endian: Excel's "Unicode Text". `Latin1` is ISO 8859-1; `Windows1252` the Encoding Standard's table,
  with the five unassigned bytes (0x81, 0x8D, 0x8F, 0x90, 0x9D) as U+0081, U+008D, U+008F, U+0090 and
  U+009D, in both directions (x/text decodes them to U+FFFD and refuses to encode them).
- `decode` fails with the byte offset of the first invalid input (`invalid UTF-8`, `odd number of
  UTF-16 bytes`, `unpaired UTF-16 surrogate`); `lossy: true` writes U+FFFD for it: one for each
  maximal subpart of an invalid UTF-8 sequence (the WHATWG Encoding Standard, as x/net/html/charset
  decodes it), one for each unpaired UTF-16 surrogate (Go's
  utf16.Decode; x/text gives one U+FFFD for a lone low surrogate and the surrogate after it) and one
  for an odd last byte. The single byte charsets accept every byte.
- `encode` fails with the byte offset in `text` of a character the charset cannot hold
  (`character U+20AC is not in latin1`).
- `Sjis` is Shift JIS (x/text's japanese.ShiftJIS, the WHATWG shift_jis: windows-31j and MS932,
  with the halfwidth katakana of 0xA1 to 0xDF and 0x5C and 0x7E as the standard's tables have them);
  `EucKr` is EUC-KR (x/text's korean.EUCKR, the WHATWG euc-kr: windows-949); `Gbk` is GBK (x/text's
  simplifiedchinese.GBK, the WHATWG gbk: GB2312 with its Windows extension, 0x80 as U+20AC);
  `Gb18030` is GB18030 (x/text's simplifiedchinese.GB18030, the WHATWG gb18030: GBK and the four
  byte planes above it, 207 pointer ranges and the linear planes, and U+20AC as A2E3). Their tables
  are probed from x/text's own encoders by scripts/charsettables (x/text, Copyright The Go Authors,
  BSD-3-Clause, THIRD_PARTY_NOTICES).
- A multibyte decode fails at the first byte where x/text's decoder would write U+FFFD;
  `lossy: true` writes it there instead. The invalid byte rules are x/text's (the WHATWG Encoding
  Standard): a pair in a lead's trail range that maps to nothing is one U+FFFD for both bytes; a lead
  followed by a byte that cannot be its trail leaves that byte to be read again, except that shift_jis
  takes any byte above 0x7F and euc-kr any above 0x7F (its ASCII bytes, in range or not, are read
  again), while gbk reads again any byte outside its trail ranges. A four byte Gb18030 sequence that
  is short or malformed fails at its lead byte, one byte read (x/text's rules). A `Sjis`, `EucKr`,
  `Gbk` or `Gb18030` encode of a character the codec cannot hold fails at its byte offset in `text`
  (`character U+AC02 is not in euc-kr`).
- `lookup` reads the Encoding Standard's labels, ASCII case and surrounding space ignored: "utf-8",
  "utf8"; "utf-16" (`Utf16Bom`), "utf-16le", "ucs-2", "unicode" (`Utf16Le`), "utf-16be";
  "windows-1252", "cp1252", "iso-8859-1", "latin1", "ascii" and the other labels browsers read as
  windows-1252 (all `Windows1252`, so a "latin1" label gets the printable characters of 0x80 to 0x9F, as
  in a browser; ask for `Latin1` by name for the strict ISO table); "shift_jis", "sjis", "ms932",
  "windows-31j", "x-sjis" and the other shift_jis labels (`Sjis`); "euc-kr", "korean",
  "windows-949", "ks_c_5601-1987" and the other euc-kr labels (`EucKr`); "gbk", "gb2312", "x-gbk",
  "chinese" and the other gbk labels (`Gbk`). None for any other label (so "gb18030" is None).

## 56. std/heap

Status: implemented on every backend (2026-11-03, decision 0472, Accepted by the owner 2026-11-03): Go's container/heap algorithm
(heap.go: Init, Push, Pop, Remove, Fix) in `std/native/heap.xo` and, for the Go backend, `std/rt/heap.go`, checked against
container/heap on random operation sequences, the whole heap array after every operation
(`internal/stdtest/testdata/corpus/heap`, generated by `go run ./scripts/stdcorpus heap`).

```xo
fn new[T](less: fn(T, T) -> Bool) -> Heap[T]                        // less(a, b): a comes out before b
fn tracked[T](less: fn(T, T) -> Bool, moved: fn(T, Int) uses sync) -> Heap[T]  // moved(x, i): x landed at position i
fn from_list[T](items: List[T], less: fn(T, T) -> Bool) -> Heap[T]   // heap.Init, O(n)
fn (var h: Heap[T]) push(x: T)           // O(log n)
fn (var h: Heap[T]) pop() -> T?          // the least; None when empty
fn (h: Heap[T]) peek() -> T?
fn (h: Heap[T]) get(i: Int) -> T?        // by heap position; None out of range
fn (var h: Heap[T]) remove(i: Int) -> T? // heap.Remove; None out of range
fn (var h: Heap[T]) fix(i: Int, x: T)    // replace the element at i, restore the order; a fault out of range
fn (h: Heap[T]) len() -> Int
fn (h: Heap[T]) is_empty() -> Bool
fn (h: Heap[T]) to_list() -> List[T]     // heap order, not sorted
```

- A heap is a value as `Deque` is: a copy shares its elements until one is written. It holds closures, so it is
  not `Eq`, `Hash` or `Json`. Equal elements come out in no particular order.
- `moved` is called for each element that lands at a position: a push (its position, then each sift step), the
  two elements of every swap, the element a `remove` or `pop` moves into the gap, and `fix`'s element. A caller
  keeps `Map[Key, Int]` of positions to `remove` a cancelled job or `fix` a rescheduled one.
- The fields `_items`, `_less` and `_moved` of the declaration exist so the Go backend copies a heap's list as
  Xo's value semantics require; use the methods.

## 57. std/otp

Status: implemented on every backend (2026-11-03, decision 0473, Accepted by the owner 2026-11-03): one pure source,
`std/native/otp.xo`, that the Go backend compiles (std/go_compiled.txt, decision 0312), checked against an
independent Go implementation on crypto/hmac and net/url, and the RFC 4226 appendix D and RFC 6238 appendix B
vectors (`internal/stdtest/testdata/corpus/otp`, generated by `go run ./scripts/stdcorpus otp`).

```xo
fn hotp(secret: Bytes, counter: Int, digits: Int = 6, algo: crypto.Hash = Sha1) -> Str                  // RFC 4226
fn totp(secret: Bytes, unix: Int, period: Int = 30, digits: Int = 6, algo: crypto.Hash = Sha1) -> Str  // RFC 6238
fn verify(secret: Bytes, code: Str, unix: Int, period: Int = 30, digits: Int = 6, algo: crypto.Hash = Sha1, skew: Int = 1) -> Int?
fn generate_secret(r: Rand, len: Int = 20) -> Bytes uses rand
fn uri(issuer: Str, account: Str, secret: Bytes, period: Int = 30, digits: Int = 6, algo: crypto.Hash = Sha1) -> Str
fn hotp_uri(issuer: Str, account: Str, secret: Bytes, digits: Int = 6, algo: crypto.Hash = Sha1) -> Str   // otpauth://hotp/, no counter (pquerna's hotp.Generate)
enum Encoder { Decimal, Steam }                   // pquerna/otp's Encoder: hotp, totp, verify take encoder: Encoder = Decimal
struct Key { uri: Str, kind: Str, issuer: Str, account: Str, secret: Str, period: Int, digits: Int, algo: crypto.Hash, encoder: Encoder }
fn parse_uri(s: Str) -> Key ! OtpErr                // NewKeyFromURL and Key's methods
fn (k: Key) secret_bytes() -> Bytes ! OtpErr        // the base32 secret as pquerna decodes it
fn (k: Key) image(width: Int, height: Int) -> image.Image ! OtpErr   // pquerna's Key.Image: the uri as a QR code (level M, boombuler/barcode), scaled, a Gray image
```

- `digits` is 6, 7 or 8 and `algo` Sha1, Sha256 or Sha512; anything else, a negative counter or unix time, or a
  period under 1 is a fault. The code is zero padded to `digits`.
- `verify` returns the time step (the hashed counter) whose code matches, among the step of `unix` and `skew` steps
  either side, or None (decision 0473, owner 2026-11-03). Every candidate is compared in constant time (no early
  exit); a code that is not `digits` ASCII digits is None, never a fault. It does not remember a used code: the
  caller stores the last step it accepted and rejects a step that is not later (RFC 6238 section 5.2).
- `uri` is `otpauth://totp/ISSUER:ACCOUNT?algorithm=SHA1&digits=6&issuer=ISSUER&period=30&secret=BASE32`: the label
  parts path escaped, the parameters sorted and query escaped (`url.Values.encode`), the secret unpadded base32,
  as pquerna/otp's Key.URL.

## 53. std/bcrypt

Status: implemented on every backend (2026-11-03): one source, `std/native/bcrypt.xo`, a port of
golang.org/x/crypto v0.58.0's bcrypt and blowfish packages that the Go backend compiles
(std/go_compiled.txt, decision 0312); Go's hashes, errors and texts, on hashes Go made (seeded
salts, costs 4 to 6) and on malformed ones (`internal/stdtest/testdata/corpus/bcrypt`, generated by
`go run ./scripts/stdcorpus bcrypt` from scripts/stdcorpus/bcryptoracle). Needs `rand`.

```xo
const MIN_COST: Int = 4        // Go's MinCost
const MAX_COST: Int = 31       // Go's MaxCost
const DEFAULT_COST: Int = 10   // Go's DefaultCost
open enum BcryptErr { Mismatch, HashTooShort, VersionTooNew(version: Int), InvalidPrefix(byte: Int),
                 InvalidCost(cost: Int), PasswordTooLong, Corrupt(msg: Str) }
pub fn hash(password: Bytes, rand: Rand, cost: Int = 10) -> Str ! BcryptErr uses rand  // GenerateFromPassword
pub fn compare(hashed: Str, password: Bytes) -> () ! BcryptErr                       // CompareHashAndPassword
pub fn cost(hashed: Str) -> Int ! BcryptErr                                          // Cost
```

- A hash is 60 characters: `$2a$`, the cost as two digits, `$`, a 22 character salt, a 31 character
  hash (bcrypt's own base 64 alphabet, no padding). `compare` also reads hashes of other systems in
  the `$2$` and `$2a$`/`$2b$`/`$2y$` forms Go reads (any minor letter; major version 3 and up is
  `VersionTooNew`).
- Only the first 72 bytes of a password count (bcrypt's key limit): `compare` ignores the rest, `hash`
  refuses a longer one with `PasswordTooLong`. A cost below MIN_COST is DEFAULT_COST (Go's rule),
  above MAX_COST `InvalidCost`. Each step of cost doubles the work: cost 10 is tens of milliseconds.
- `compare` takes the same time wherever the hashes differ. Its error texts are Go's
  (`crypto/bcrypt: hashedPassword is not the hash of the given password`, ...); `Corrupt` carries Go's
  strconv or base64 error text for a cost or salt that is not valid.
## 58. std/cron

Status: implemented on every backend (2026-11-03, decision 0474, Accepted by the owner 2026-11-03): `std/native/cron.xo` on
the native backends (a port of robfig/cron v3.0.1's parser.go and spec.go) and `std/rt/cron.go` on the Go backend
(robfig's code on Go's time), checked against robfig/cron itself on 400+ seeded specs, zones and start times
including daylight saving changes (`internal/stdtest/testdata/corpus/cron`, generated by `go run ./scripts/stdcorpus cron`
from scripts/stdcorpus/cronoracle).

```xo
struct CronErr { msg: Str }                  // displays robfig/cron's text, e.g. `expected exactly 5 fields, found 3: [* * *]`
fn parse(spec: Str, zone: time.Zone = time.utc()) -> Schedule ! CronErr
fn (s: Schedule) next(after: Time) -> Time?   // strictly after, whole seconds; None when none within 5 years
fn (s: Schedule) zone() -> time.Zone
const SECOND, SECOND_OPTIONAL, MINUTE, HOUR, DOM, MONTH, DOW, DOW_OPTIONAL, DESCRIPTOR: Int   // ParseOption bits
fn parser(options: Int) -> Parser            // NewParser; SECOND_OPTIONAL with DOW_OPTIONAL faults
fn (p: Parser) parse(spec: Str, zone: time.Zone = time.utc()) -> Schedule ! CronErr
```

- `parser(options)` is robfig's NewParser (2026-11-15): the fields named by the options, in the order second,
  minute, hour, day of month, month, day of week; a field left out takes robfig's default (0 for second, minute
  and hour, `*` else); SECOND_OPTIONAL or DOW_OPTIONAL lets that field be omitted; descriptors only with
  DESCRIPTOR (else `parser does not accept descriptors: @daily`). robfig's WithSeconds is
  `cron.parser(cron.SECOND | cron.MINUTE | cron.HOUR | cron.DOM | cron.MONTH | cron.DOW | cron.DESCRIPTOR)`.
  `next` honors the seconds field as robfig's Next does. Checked against robfig on six option sets.

- The spec is robfig's ParseStandard: five fields (minute 0-59, hour 0-23, day of month 1-31, month 1-12 or
  jan-dec, day of week 0-6 or sun-sat), each a comma list of `*`, `?`, a number or name, `a-b`, `a-b/n`, `*/n`,
  `a/n`; or `@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight`, `@hourly`, `@every DURATION`
  (at least a second, rounded down to whole seconds); led by `TZ=Name ` or `CRON_TZ=Name ` for the schedule's zone (an empty name is UTC, as Go's time.LoadLocation)
  (else `zone`, UTC by default; there is no "local" zone). Both day of month and day of week restricted: either
  matches; either starred: both must.
- `next` is robfig's SpecSchedule.Next loop for loop, so a time in a daylight saving gap or overlap, and midnight
  that does not exist (Sao Paulo), behave as in robfig, on Go's reading of such a civil time (the offset Go's
  `time.Date` meets first).
- The error text of an `@every` duration is Xo's `Duration.parse` text, not Go's `time.ParseDuration`.
- Go backend: a `TZ=` name needs the zone data in the program: name the zone with a constant
  `time.zone("Europe/Berlin")` somewhere, or build with `--tzdata=system` (the native backends embed the database
  because std/cron looks zones up by name).

## 59. std/cookiejar

Status: implemented on every backend (2026-11-03, decision 0475, Accepted by the owner 2026-11-03): `std/native/cookiejar.xo` on the native backends and, through `std/go_compiled.txt`, the Go backend; a port of go1.26.1's net/http/cookiejar (jar.go) with the clock a parameter, checked against the real package on 100 seeded sequences of SetCookies and Cookies (`internal/stdtest/testdata/corpus/cookiejar`, generated by `go run ./scripts/stdcorpus cookiejar`).

```xo
struct Jar {}                                  // a handle: copies share the cookies; tasks may use it at once
fn new() -> Jar
fn new_with(psl: Bool = true) -> Jar           // the public suffix list consulted (decision 0617 B)
fn (j: Jar) set_cookies(url: http.Url, cookies: List[http.Cookie], now: Time)
fn (j: Jar) cookies(url: http.Url, now: Time) -> List[http.Cookie]    // name, value, quoted only
fn (j: Jar) clear()
```

A `Jar` is an `http.CookieStore` (section 4.5): `client.with_jar(jar, os.clock)` keeps a Client's cookies in it.

- Cookies are kept per registrable domain key (the last two labels of the host; an IP address is its own key), by domain, path and name. `set_cookies` takes the Domain and Path attributes as RFC 6265 section 5.3 and Go: a Domain that is not the host or a parent of it is ignored, an IP host takes a Domain only if equal to it (then host only), a Max-Age below 0 or an Expires not after `now` deletes the cookie, Max-Age wins over Expires, a Path that does not start with `/` is the default path of the URL.
- `cookies` sends a cookie whose domain matches (a host cookie only its host), whose path matches (RFC 6265 section 5.1.4) and, if it is Secure, over https, or to `localhost` and loopback addresses over http (as Go 1.26 does). Cookies past their expiry are dropped. They come in Go's order: the greater path first (compared as strings), then the earlier created.
- A scheme other than http and https stores and sends nothing. A host that is not ASCII is keyed by its punycode as written (Go's cookiejar toASCII, no IDNA mapping): `www.bücher.test` and `www.xn--bcher-kva.test` share cookies; a Domain attribute that is not ASCII is refused, as Go's is. `new()` consults no public suffix list (Go's default): a cookie for `com` or `co.uk` is accepted. `new_with(psl: Bool = true)` consults std/publicsuffix (section 83; Go's `Options.PublicSuffixList` set to x/net's `publicsuffix.List`, decision 0617 B): a Domain attribute that is a public suffix is refused, or makes a host cookie when it is the host itself, and cookies are kept per registrable domain; checked against Go with x/net's list on 80 seeded scripts (`STEPS_PSL`, replayed by scripts/stdcorpus/psloracle). A jar shared by a client that visits many sites should be `new_with()`. `http.Url` holds the port apart; an IPv6 host keeps its brackets unless the Url has a port, as Go's `net/url` and `canonicalHost` do. The jar is not saved to a file; `Client.with_jar` (section 4.5) wires it into a client.

## 60. std/norm

Status: implemented on every backend (2026-11-03, decision 0476, std/norm accepted by the owner 2026-11-03; std/idna waits): `std/native/norm.xo` on the native backends and, through `std/go_compiled.txt`, the Go backend. The tables (Unicode 15.0.0, the version of golang.org/x/text v0.43.0's unicode/norm that go1.26 builds) are generated into the native source by `scripts/gennorm`; the corpus (`internal/stdtest/testdata/corpus/norm`, `go run ./scripts/stdcorpus norm`) holds x/text's result for every rune a form changes and for 700 seeded strings of decomposable runes, combining marks, Hangul and ASCII.

```xo
enum Form { Nfc, Nfd, Nfkc, Nfkd }
enum SpanEnd { EndOfSpan, ShortSrc }           // why span stopped
struct Properties {}                           // one rune's properties (Go's norm.Properties)
fn unicode_version() -> Str                    // "15.0.0"
fn normalize(s: Str, f: Form) -> Str
fn is_normalized(s: Str, f: Form) -> Bool
fn (f: Form) quick_span(b: Bytes) -> Int
fn (f: Form) quick_span_string(s: Str) -> Int
fn (f: Form) span(b: Bytes, at_eof: Bool) -> (Int, SpanEnd?)
fn (f: Form) span_string(s: Str, at_eof: Bool) -> (Int, SpanEnd?)
fn (f: Form) first_boundary(b: Bytes) -> Int
fn (f: Form) first_boundary_in_string(s: Str) -> Int
fn (f: Form) next_boundary(b: Bytes, at_eof: Bool) -> Int
fn (f: Form) next_boundary_in_string(s: Str, at_eof: Bool) -> Int
fn (f: Form) last_boundary(b: Bytes) -> Int
fn (f: Form) properties(b: Bytes) -> Properties
fn (f: Form) properties_string(s: Str) -> Properties
fn (p: Properties) size() -> Int
fn (p: Properties) ccc() -> Int
fn (p: Properties) lead_ccc() -> Int
fn (p: Properties) trail_ccc() -> Int
fn (p: Properties) decomposition() -> Bytes
fn (p: Properties) boundary_before() -> Bool
fn (p: Properties) boundary_after() -> Bool
```

- `normalize` decomposes every rune (canonically, or by compatibility for Nfkc and Nfkd; Hangul syllables by arithmetic), puts each run of combining marks in canonical order (stable by combining class) and, for Nfc and Nfkc, composes (the primary composites, none of the full composition exclusions; a mark blocked by one of an equal or higher class stays separate), as UAX #15. Pure ASCII is returned as it is.
- `is_normalized(s, f)` is `normalize(s, f) == s` (x/text's quick check avoids building the result; here it does not yet).
- `quick_span` returns the length of the longest prefix already in the form, and `span` returns that length and why it stopped: `None` at the end, `EndOfSpan` when the following bytes are not normalized (Go's `transform.ErrEndOfSpan`), or `ShortSrc` when more input could change the prefix (Go's `ErrShortSrc`). `first_boundary`, `next_boundary` and `last_boundary` return normalization boundary offsets (Go's `Form.FirstBoundary`, `NextBoundary`, `LastBoundary`; invalid bytes and truncated sequences behave as in x/text); the Bytes forms take `Bytes` and the `_string` forms take `Str`.
- `properties` and `properties_string` return the `Properties` of the first rune (`Form.Properties`, `Form.PropertiesString`; an empty or truncated input gives the invalid properties). `size`, `ccc`, `lead_ccc` and `trail_ccc` are Go's `Size`, `CCC`, `LeadCCC` and `TrailCCC`; `decomposition` is Go's `Decomposition` (canonical for Nfc and Nfd, compatibility for Nfkc and Nfkd, empty for Hangul); `boundary_before` and `boundary_after` are Go's methods of those names. The properties are a generated table of 14,654 (NFC data) and 18,276 (NFKC data) non-inert runes.
- The tables are about 330 KB of read only byte records (decompositions as runs, combining classes, composition pairs, stream-safe counts, property records and small block indexes); the 2026-11-03 size comparison (61 KB of tables, 66 KB added to a program, 34 percent less than x/text/unicode/norm, bench/results/std-idna-size-2026-11-03.md) predates the property tables (task #2359); a program that does not import the module pays nothing. Not included: `Form.Append`, the streaming `Reader` and `Writer`, `Iter`, and IDNA (decision 0476, waits for the owner).


## 61. std/idna

Status: implemented on every backend (2026-11-03, decision 0476, std/idna accepted by the owner 2026-11-03): `std/native/idna.xo` on the native backends and, through `std/go_compiled.txt`, the Go backend. A port of golang.org/x/net v0.60.0's idna (idna.go, punycode.go) and of the Bidi rule of golang.org/x/text's secure/bidirule; the tables (Unicode 15.0.0, the same version as std/norm) are generated by `go run ./scripts/genidna NETDIR TEXTVERSION std/native/idna.xo` from x/net's own trie, one range per run of runes with equal category, joining type, attributes, Bidi class and mapping. The corpus (`internal/stdtest/testdata/corpus/idna`, `go run ./scripts/stdcorpus idna`) holds x/net's answer, with the error's status code, for about 1,000 names (hand picked, seeded random mixes of scripts, joiners, hyphens, dots and punycode labels, and x/net's punycode test vectors) on each of the four profiles, ToASCII and ToUnicode.

```xo
struct IdnaErr { code: Str, msg: Str }            // code: P1, V2, V3, C, B, A3, A4, ...
enum Profile { Lookup, Registration, Display, Punycode }
fn unicode_version() -> Str                       // "15.0.0"
fn to_ascii(domain: Str, p: Profile = Profile.Lookup) -> Str ! IdnaErr
fn to_unicode(domain: Str, p: Profile = Profile.Lookup) -> Str ! IdnaErr
```

- `Lookup` is `idna.Lookup` (UTS 46 mapping, STD3 rules, hyphen, joiner and Bidi checks, non transitional), `Display` is `idna.Display`, `Registration` is `idna.Registration` (no mapping, DNS length limits) and `Punycode` is `idna.Punycode` (labels only, what x/net's `idna.ToASCII` and `ToUnicode` use). The profile options (`Transitional`, `RemoveLeadingDots`, `BidiRule`, ...) are not exposed; the four profiles are x/net's own.
- `to_ascii` maps the name (`Bücher.DE` to `bucher.de`, `ß` stays), validates each label and turns each label that is not ASCII into `xn--` and its punycode; `to_unicode` decodes each `xn--` label and validates it. Both fail with the first status x/net reports (`msg` is its text, `code` the UTS 46 code); x/net also returns the partly converted name with the error, which is not kept here.
- A name x/net rejects is rejected for the same reason on the same input: the corpus compares the code, not only the failure.
- The tables are 52 KB of ranges (7,380, 7 bytes each, binary searched), 6.5 KB of mappings and 0.5 KB of infos; importing the module adds 167 KB to a program, 28 percent less than x/net/idna does to a Go program (bench/results/std-idna-size-2026-11-03.md). No domain name is looked up or resolved; `std/url` and `http` are unchanged: call `idna.to_ascii` on a host before building a `Url`.

## 62. std/jwt

Status: implemented on every backend (2026-11-03, decision 0486, Accepted by the owner 2026-11-03): one pure source,
`std/native/jwt.xo`, that the Go backend compiles (std/go_compiled.txt, decision 0312), on std/crypto and std/json.
JSON Web Signature compact tokens (RFC 7515, RFC 7519) with HS256/384/512, RS*, PS*, ES256/384/512 and EdDSA; no JWE
for now. Checked against github.com/golang-jwt/jwt/v5 v5.3.1 (`internal/stdtest/testdata/corpus/jwt`, generated by
`go run ./scripts/stdcorpus jwt` from scripts/stdcorpus/jwtoracle): the same tokens byte for byte for the algorithms
with deterministic signatures (except that a claim text holding `<`, `>` or `&` is written as it is, where Go's
encoding/json writes `\u003c`, `\u003e` and `\u0026`: both are valid JSON and verify alike), and the same error category for about 400 tokens and option sets.

```xo
enum Alg { HS256, HS384, HS512, RS256, RS384, RS512, PS256, PS384, PS512, ES256, ES384, ES512, EdDSA }
enum Key { Hmac(secret: Secret[Bytes]), Public(key: crypto.PublicKey), Private(key: crypto.PrivateKey) }
struct Header { alg: Alg, kid: Str?, typ: Str?, extra: Map[Str, Str] = {}, x5c: List[Str] = [] }
struct Options { algs: List[Alg], now: Time, leeway: Duration = 0s, issuer: Str? = None, audience: Str? = None,
                 all_audiences: List[Str] = [], subject: Str? = None, require_exp: Bool = true,
                 require_nbf: Bool = false, check_iat: Bool = false, max_age: Duration? = None, max_size: Int = 16384 }
open enum JwtErr { Malformed(msg: Str), Alg(msg: Str), Signature, Expired(at: Time), NotYetValid(at: Time), Issuer,
              Audience, Subject, Claim(msg: Str), Key(msg: Str),
              Decrypt }  // Decrypt (0.55, JWE): a token that does not decrypt, whichever check failed
fn (e: JwtErr) display() -> Str
fn sign[T: Json](r: Rand, alg: Alg, key: Key, claims: T, kid: Str? = None, header: Map[Str, Str] = {}, x5c: List[Str] = []) -> Str ! JwtErr uses rand
fn verify_with[T: Json](token: Str, key: Key, opts: Options) -> T ! JwtErr
fn verify[T: Json](token: Str, keys: fn(Header) -> Key ! JwtErr, opts: Options) -> T ! JwtErr
fn peek_header(token: Str) -> Header ! JwtErr
fn jwks(set: Str) -> Map[Str, Key] ! JwtErr
```
`sign`'s `header` adds string fields to the protected header (`x5t#S256`, `jku`) and `x5c` the certificate chain
(standard base64 DER, leaf first); they are written after `alg`, `kid` and `typ`, ordered by name (`x5c` among them),
and a `header` name of `alg`, `kid`, `typ` or `crit` is `Malformed`. `Header.extra` and `Header.x5c` give the string
fields and the chain of a parsed token (`peek_header`, the `verify` key function); an `x5c` that is not a list of strings
is `Malformed`. A call without them writes the header it always did.

- There is no `none` algorithm and no default for `Options.algs`: a token whose `alg` is not in the list is
  `Alg`, and a key that does not fit the algorithm (an HMAC secret for RS256, an RSA key for HS256, a P-384
  key for ES256) is `Alg` too, so an RSA public key cannot be used as an HMAC secret.
- The order is: size (`max_size`), three segments, header (base64url without padding or line breaks, a JSON
  object, `crit` refused), `alg` allowed, key, signature, then the claims. No claim is looked at before the
  signature holds.
- Claims follow golang-jwt v5: `exp` is valid while `now < exp + leeway`, `nbf` while `now >= nbf - leeway`,
  `iat` only with `check_iat`; a missing `exp` is `Claim` unless `require_exp` is false, a missing `nbf` is
  `Claim` with `require_nbf` (WithNotBeforeRequired), both reported after the dated checks and an expected
  `iss`, `aud` or `sub`, as golang-jwt's category names expired and not yet valid first (task #1402); `aud` is
  a string or a list; `audience` must be one of its values and each of `all_audiences` must be
  (WithAllAudiences, 2026-11-15), else `Audience`; `exp`, `nbf` and `iat` are numbers truncated to whole
  seconds. A claim of the wrong type is `Claim`, except a `null` `exp`, `nbf`, `iat`, `iss` or `sub`, which is
  absent (tasks #1373 and #1391): the reference reads the token into golang-jwt's `RegisteredClaims`, where a
  `null` decodes into the struct's zero value, so the null rule is Go's struct reading, not `MapClaims`' (task
  #1402).
- `sign` writes the header `{"alg":...,"kid":...,"typ":"JWT"}` (keys in that order, as golang-jwt) and the
  claims with `json.encode`; ECDSA signatures are the fixed-width `r || s` of RFC 7518 and RSA-PSS uses a salt
  as long as the hash.
- `jwks` reads an RFC 7517 key set (RSA, EC and OKP public keys) into keys by `kid`, skipping `use: enc`.

### 62.1 JWE compact tokens (decision 0660)

```xo
enum KeyAlg { Dir, A128KW, A192KW, A256KW, A128GCMKW, A192GCMKW, A256GCMKW, RsaOaep, RsaOaep256,
  Pbes2Hs256A128KW, Pbes2Hs384A192KW, Pbes2Hs512A256KW, EcdhEs, EcdhEsA128KW, EcdhEsA192KW, EcdhEsA256KW }
enum Enc { A128CbcHs256, A192CbcHs384, A256CbcHs512, A128Gcm, A192Gcm, A256Gcm }
enum JweKey { Symmetric(key: Secret[Bytes]), Password(password: Secret[Str]), Public(key: crypto.PublicKey), Private(key: crypto.PrivateKey) }
struct JweOptions { kid: Str? = None, typ: Str? = None, cty: Str? = None, deflate: Bool = false, p2c: Int = 600000 }
struct JweHeader { alg: KeyAlg, enc: Enc, kid: Str?, typ: Str?, cty: Str?, zip: Bool }
fn encrypt(r: Rand, alg: KeyAlg, enc: Enc, key: JweKey, payload: Bytes, opts: JweOptions = JweOptions{}) -> Str ! JwtErr uses rand
fn decrypt(token: Str, key: JweKey, algs: List[KeyAlg], encs: List[Enc], max_size: Int = 262144) -> Bytes ! JwtErr
fn peek_jwe_header(token: Str) -> JweHeader ! JwtErr
```

- RFC 7516's compact form with RFC 7518's algorithms, after go-jose v4.1.9: the key algorithms (`RSA-OAEP`,
  `RSA-OAEP-256`, AES and AES-GCM key wrap, PBES2, ECDH-ES on P-256, P-384 and P-521, alone or with key wrap,
  `dir`) and content encryptions it has, without RSA1_5 (RFC 8725 3.2) and without the JSON serialization.
- `encrypt` makes a content key from r (none for `dir` and `ECDH-ES`) and an IV, writes the protected header's
  fields in order of name (go-jose's), and with `deflate` compresses the payload first (`zip: DEF`). A key that
  does not fit the algorithm (its kind, or a size other than 16, 24 or 32 bytes for a key wrap and the content
  key's for `dir`) is `Alg`; PBES2 uses a 16 byte salt and `p2c` iterations.
- `decrypt` checks the size, five parts, the header (a JSON object, no `crit`, a `zip` of `DEF` only), then
  `alg` against `algs` and `enc` against `encs` (`Alg` otherwise; there are no defaults). Any failure after
  that, whatever it was (a wrong key, a changed part, a bad tag or padding, a PBES2 count above 1,000,000), is
  `JwtErr.Decrypt`, `jwt: error in cryptographic primitive`, go-jose's ErrCryptoFailure. A `zip` payload is
  inflated to at most max(250000, 10 times its size) bytes.
- An encrypted JWT is `encrypt` of `json.encode(claims)` with `typ: "JWT"`; a nested one encrypts a signed
  token with `cty: "JWT"`, and the reader checks it with `verify` after `decrypt`.
- Checked in both directions against go-jose v4.1.9: its tokens decrypt or fail as its Decrypt does (corpus jwe,
  615 cases), and the tokens `encrypt` writes under each of the 96 combinations decrypt with go-jose to the payload
  and kid (internal/stdtest TestJweGoJoseDecrypts, arm64, llvm and the Go backend; decision 0660's condition).

## 63. std/yaml

Status: implemented on every backend (2026-11-05, decision 0512, Accepted by the owner 2026-11-05): one pure source,
`std/native/yaml.xo` (about 5,000 lines), that the Go backend compiles (std/go_compiled.txt, decision 0312), a port of
gopkg.in/yaml.v3 v3.0.1 (reader, scanner, parser, composer, resolver, decoder, emitter, encoder), deviations included.
Checked against yaml.v3 (`internal/stdtest/testdata/corpus/yaml` and `yamlfuzz`, generated by `go run ./scripts/stdcorpus yaml`
and `yamlfuzz` from scripts/stdcorpus/yamloracle): the same values, the same error texts and the same Marshal bytes on 466
documents and 8,000 fuzz documents.

```xo
struct YamlErr { line: Int, msg: Str }
fn (e: YamlErr) display() -> Str
fn decode[T: Yaml](text: Str, strict: Bool = false) -> T ! YamlErr
fn decode_all[T: Yaml](text: Str, strict: Bool = false) -> List[T] ! YamlErr
fn encode_value[T: Yaml](v: T, indent: Int = 4) -> Str ! YamlErr
fn encode_all[T: Yaml](docs: List[T], indent: Int = 4) -> Str ! YamlErr
enum NodeKind { Document, Sequence, Mapping, Scalar, Alias }
struct Node { kind: NodeKind, style: Int, tag: Str, value: Str, anchor: Str,
              head_comment: Str, line_comment: Str, foot_comment: Str, alias: Node?,
              content: List[Node], line: Int, column: Int }
fn parse(text: Str) -> Node ! YamlErr
fn parse_all(text: Str) -> List[Node] ! YamlErr
fn encode_node(n: Node, indent: Int = 4) -> Str ! YamlErr
fn to_json(text: Str) -> Str ! YamlErr
```

- `derive Yaml` (structs only, no type parameters) maps Str, Int, the sized integers (Int8 to UInt64, with yaml.v3's overflow errors), Float, Bool, Duration, Bytes, Time, `time.Civil`, `yaml.Node`, an Option, a List, a Map[Str, V] of those, or a
  struct that derives Yaml (`XO0425` for another type). A field's key is its `yaml "name,options"` string, else its `as` string
  (shared with Json), else its name. Options are `omitempty` (also in the shared `as "name,omitempty"`), `flow` (only in
  `yaml "name,flow"`) and `inline` (a field that is a struct deriving Yaml, read and written in the enclosing mapping); the name
  `-` leaves the field out.
- Decoding follows yaml.v3: errors are collected as `unmarshal errors:` lines in document order, a null item of a List is
  dropped and a null Map value stores the zero value, explicit tags (`!!str`) are checked, a duplicate key in a mapping is an
  error at the later line, merge keys (`<<`) put the own entries first and a merged entry never replaces one, aliases are
  limited by yaml.v3's expansion ratio, nesting by 10000 levels, and only the first document is read by `decode`.
  `strict` refuses a key no field takes (`line N: field K not found in type T`, yaml.v3's KnownFields).
- Encoding follows yaml.v3's Marshal: keys of a Map sorted as yaml.v3 sorts them, strings quoted where yaml.v3 quotes them
  (`"n"`, `"yes"`, `"1"`), indent 4 by default (decision 0512) and 2 to 9 with `indent`.
- A `yaml.Node` field holds the node of its key as it is (an alias stays an Alias node, as in yaml.v3, which stops at the Node type
  before its alias handling), comments included, and is written back through `encode_node`'s rules; a field the document lacks is a
  null scalar (yaml.v3's zero Node has kind 0 and is written as null).
- A `Time` field decodes a timestamp scalar (yaml.v3's layouts `2001-12-14`, `2001-12-14 21:59:43.10`, `2001-12-14t21:59:43.10-05:00`)
  to its instant, which equals yaml.v3's `t.UnixNano()`; any other scalar must be RFC 3339 (`Time.UnmarshalText`), else the
  error `parsing time "x" as "2006-01-02T15:04:05Z07:00": cannot parse` (the rest of Go's layout error text is not
  reproduced), and a mapping decodes into nothing, as for yaml.v3's struct. A `Time` is an instant with no zone (decision
  0094) and spans 1677-09-21 to 2262-04-11, so a timestamp outside that range is `cannot unmarshal !!timestamp ... into
  time.Time`, and a `Time` is written as RFC 3339 in UTC (`2001-12-15T02:59:43.1Z`), where yaml.v3 keeps the zone it read. A
  `time.Civil` field keeps the offset (`+05:30`) and writes it back as yaml.v3 does, for any year a timestamp names
  (`0001-01-01T00:00:00Z` to `9999-12-31T23:59:59.999999999Z`, plain, quoted or tagged; the year in four digits; decision
  0614). The zero of both is 1970-01-01T00:00:00Z
  (yaml.v3's is year 1), so a field the document lacks differs.
- A Duration is a string in `Duration.parse` syntax (`1h30m`), written as Go's Duration.String (`1h30m0s`); yaml.v3 refuses an
  int or a float there (`cannot unmarshal !!int `5` into time.Duration`), and so does Xo. Bytes is, as yaml.v3's `[]byte`, a
  sequence of ints 0 to 255 (a string or `!!binary` value is an error, `into []uint8`), written as such (`[]` when empty).
- `parse` and `parse_all` give yaml.v3's Node trees (a Document node holds the root, and an empty, whitespace-only or
  comment-only document is a Document with no content, as yaml.v3's zero Node, which `encode_node` writes as `null`; a scalar's `tag` is the resolved tag such
  as `!!int`; `style` has yaml.v3's bits `TAGGED`, `DOUBLE_QUOTED`, `SINGLE_QUOTED`, `LITERAL`, `FOLDED`, `FLOW`; `line` and
  `column` count from 1); the trees equal yaml.v3's on 466 documents. A Node carries its head, line and foot
  comments (`head_comment`, `line_comment`, `foot_comment`) as yaml.v3 associates them (the scanner's comment folding, the parser's
  stem and document comments, the composer's foot comment moves): the `#` stays in the text, the lines of one comment are joined
  by a line feed, an empty string is no comment. `alias` of an Alias node is the node it names.
  `parse_all` is all or nothing: on an error it returns the error, where yaml.v3's Decoder has returned the earlier documents.
- `encode_node` writes a Node as yaml.v3's Marshal of a `yaml.Node` does (a Document node as is, another node as a document
  of its own; a tag is left out when the text resolves to it, except `!!merge`; styles and anchors are kept); equal to yaml.v3 on
  all 466 documents, and a text with no document (empty, whitespace-only or comment-only, which yaml.v3 writes as null for a
  zero Node) is a Document with no content, written as `null` (a Document holding a Document is yaml.v3's
  emitter error, "but got document start"); comments
  included: the head, line and foot comments of a Node are written where yaml.v3 writes them.
- `to_json` is the first document as JSON text, as yaml.v3 decoded into an `any` and written by encoding/json: keys sorted, aliases
  and merge keys resolved, an empty document `null`, an error for NaN and the infinities. Deviations: `<`, `>` and `&` are
  written as they are (Go writes `\u003c`, `\u003e`, `\u0026`; both are valid JSON), a timestamp is its text,
  a non-string mapping key is its text (`a: {b: c, 1: d}` is `{"a":{"1":"d","b":"c"}}`; yaml.v3 into an
  `any` makes a map[interface{}]interface{}, which Go's encoding/json refuses, owner question #663), and
  compared documents leave out integers above the int64 range and invalid UTF-8.
- Not yet (later stages): Time and Node fields, inline Maps.

## 64. std/amqp

AMQP 1.0 (ISO/IEC 19464) on a port of github.com/Azure/go-amqp v1.7.0 (MIT; decision 0521). Stage 1: the type
system and its encoding. Connections, sessions, links and the CBS helper follow in stages 2 to 4. Pure: no
capability, one source for every backend (std/go_compiled.txt).

```
enum Value { Null, Bool(v), UByte(v), UShort(v), UInt(v), ULong(v), Byte(v), Short(v), Int(v), Long(v),
             Float(v: Float32), Double(v: Float), Decimal32(bits), Decimal64(bits), Decimal128(bits: Bytes),
             Char(v: Rune), Timestamp(ms: Int), Uuid(bytes: Bytes), Binary(v: Bytes), Str(v: Str),
             Symbol(v: Str), List(items), Map(pairs: List[(Value, Value)]), Array(items),
             Described(descriptor: Value, value: Value) }
open enum AmqpErr { Decode(msg: Str), Encode(msg: Str) }
pub fn encode(v: Value) -> Bytes ! AmqpErr
pub fn decode(b: Bytes) -> (Value, Int) ! AmqpErr   // the value at the start of b and the bytes it took
```

- `encode` writes go-amqp's constructors: `smalluint`/`uint0` and `smallulong`/`ulong0` for unsigned values below
  256, `smallint`/`smalllong` for signed values in -128 to 127, `str8`/`vbin8`/`sym8` up to 255 bytes and the
  32 bit forms above, `list0` for an empty list, always `list32` and `map32` otherwise (go-amqp never writes
  `list8` or `map8`). An array holds one element type and one constructor: the narrow form when every integer
  fits it (`arrayUint32` with all elements below 256 is `smalluint`), a variable width form by its longest
  element, an array of maps always with the `array32` header and `map32` bodies. An empty array, an array of
  mixed types, of nulls, of lists or of arrays, a uuid or decimal128 that is not 16 bytes, and invalid UTF-8
  are `Encode` errors.
- `decode` accepts every constructor of the specification (the narrow and wide forms, `list8`, `map8`, `array8`,
  zero width values, decimals, chars, described values), keeps a map's pairs in wire order and duplicate keys,
  and refuses with a `Decode` error, never a fault: an unknown constructor, a length past the data, a compound
  whose size or count disagrees with its elements, an odd map count, invalid UTF-8 in a string or symbol, a
  boolean other than 0 or 1, and nesting deeper than 64 levels. Deviations from go-amqp's `ReadAny`: it refuses
  decimals, chars and described values outside its typed composites, and decodes a symbol as a string; here they
  decode to their own `Value`s.
- The corpus (`internal/stdtest/testdata/corpus/amqp`) is go-amqp's encoder run on 148 values and its decoder's
  verdict on each, checked on every backend: Xo decodes each of go-amqp's encodings to the same value and
  encodes it back to the same bytes, and refuses the truncations go-amqp refuses.

### 64.1 Frames and performatives (stage 2a)

```
enum Role { Sender, Receiver }
enum SenderSettleMode { Unsettled, Settled, Mixed }
enum ReceiverSettleMode { First, Second }
struct WireError { condition: Str, description: Str = "", info: List[(Str, Value)] = [] }
enum DeliveryState { Received(section_number: UInt32, section_offset: UInt64), Accepted, Rejected(error: WireError?),
                     Released, Modified(delivery_failed: Bool, undeliverable_here: Bool, annotations: List[(Value, Value)]) }
struct Source { address, durable, expiry_policy, timeout, dynamic, dynamic_node_properties, distribution_mode,
                filter, default_outcome, outcomes, capabilities }                 // every field defaulted
struct Target { address, durable, expiry_policy, timeout, dynamic, dynamic_node_properties, capabilities }
struct Open, Begin, Attach, Flow, Transfer, Disposition, Detach, End, Close,
       SaslMechanisms, SaslInit, SaslChallenge, SaslResponse, SaslOutcome   // one field per performative field
enum FrameBody { Open(v), Begin(v), Attach(v), Flow(v), Transfer(v), Disposition(v), Detach(v), End(v), Close(v),
                 SaslMechanisms(v), SaslInit(v), SaslChallenge(v), SaslResponse(v), SaslOutcome(v), Empty }
struct Frame { channel: UInt16, body: FrameBody }
pub fn encode_frame(f: Frame) -> Bytes ! AmqpErr
pub fn decode_frame(b: Bytes, max_size: Int = 4294967295) -> (Frame, Int) ! AmqpErr
```

- A frame is the 8 byte header (size, data offset 2, type 0 for AMQP and 1 for SASL, channel) and a described
  list; a `Transfer`'s `payload` follows the list. `encode_frame` writes go-amqp's bytes: trailing null fields
  trimmed, an empty list as `list0`, defaults omitted (`max_frame_size` 2^32-1, `channel_max` 65535,
  `handle_max` 2^32-1, zero `idle_timeout_ms`), a receiver's `Attach` without `initial_delivery_count`, one
  symbol for a one element symbol list and an array otherwise.
- Fields that hold an unsigned wire value with a default (`durable`, `timeout`, `max_frame_size`, `channel_max`,
  `handle_max`, `initial_delivery_count`, `max_message_size`, `idle_timeout_ms`) are `Int` and must be in the
  wire type's range, or `encode_frame` returns an `Encode` error. (A `UInt32` field with a literal default would
  need an Int to UInt32 conversion in the default that the native backends lack, XO1201.)
- `decode_frame` refuses with a `Decode` error: a short header, a data offset below 2 or past the size, a size
  past the data or past `max_size`, an unknown frame type, a SASL frame with no body, a performative that does
  not belong to the frame type, an unknown performative or delivery state, and a field of the wrong type.
  Unknown extra fields past the performative's last are ignored.
- The corpus captures the frames go-amqp's client writes (SASL init, open, begin, attach as a sender and as a
  receiver, transfer, flow, disposition, detach, end, close) against a fake peer over `net.Pipe`; Xo decodes each
  and encodes it back to the same bytes.

### 64.2 The connection (stage 2b-i)

```
enum Sasl { None, Plain(user: Str, password: Str), Anonymous, External(response: Str), Xoauth2(user: Str, bearer: Str) }
// External sends response (the authorization identity, usually empty) as EXTERNAL's initial response;
// Xoauth2 sends "user=U\x01auth=Bearer B\x01\x01", answers a refusing server's challenge with an empty
// response, and gives go-amqp's error texts (an empty or unprintable bearer, a user holding \x01, a refused token)
struct ConnOptions { container_id: Str = "", hostname: Str = "", max_frame_size: Int = 65536, channel_max: Int = 65535,
                     idle_timeout_ms: Int = 0, properties: List[(Str, Value)] = [], sasl: Sasl = Sasl.None,
                     tls_roots: tls.Roots? = None, tls_verify: tls.Verify = tls.Verify.Full, write_timeout_ms: Int = 30000 }
struct Connection { st: Mutex[ConnState] }   // a handle (copies share the connection); peer_container_id(), peer_max_frame_size(), peer_channel_max(), peer_idle_timeout_ms(), peer_properties()
pub fn dial(net: Net, addr: Str, opts: ConnOptions = ConnOptions{}) -> Connection ! AmqpErr uses net.dial
fn (c: Connection) send(f: Frame) -> () ! AmqpErr uses net.dial
fn (c: Connection) recv() -> Frame ! AmqpErr uses net.dial
fn (c: Connection) begin(opts: SessionOptions = SessionOptions{}) -> Session ! AmqpErr uses net.dial
fn (c: Connection) end_session(s: Session, error: WireError? = None) -> () ! AmqpErr uses net.dial
fn (c: Connection) close(error: WireError? = None) -> () ! AmqpErr uses net.dial
fn (c: Connection) abort()
```

- `dial` takes `host:port`, `amqp://host[:port]` or `amqps://host[:port]` (ports 5672 and 5671; `[::1]:5671` for
  IPv6). `amqps` runs TLS first (`tls.client` with `tls_roots` and `tls_verify`). With a SASL layer it sends the
  `AMQP\x03\x01\x00\x00` header, reads the mechanisms, sends the init (`PLAIN` is `\0user\0password`, `ANONYMOUS`
  is empty) and needs an outcome with code 0 (`Auth(code, text)` otherwise; a mechanism the server does not offer
  is `Auth(-1, ...)`); then the `AMQP\x00\x01\x00\x00` header and the two Opens. The advertised idle timeout is
  half of `idle_timeout_ms`, as go-amqp does. `container_id` defaults to `xo-amqp`.
- The connection is a handle over a Mutex (the Go backend's go_compiled modules take no `var` receivers); every call holds the lock while it works, so concurrent tasks take turns. It is meant to be driven by one task: `recv` returns the next frame (queued ones first), `begin` and
  `end_session` read until their reply and queue frames for other channels. A peer Close or End with an error is
  `Peer(error)`; a frame past `max_frame_size` or out of turn is `Protocol`, a transport failure is `Net`.
  `close` sends Close and waits for the peer's Close (a peer error in it is `Peer`).
- Timeouts and heartbeats (stage 2b-ii; they need `ConnOptions.clock`, and every call then also `uses clock`): `timeout_ms` bounds the wait for the peer's next bytes inside one call (`Net("i/o timeout")`, the connection stays usable); the Open advertises `idle_timeout_ms / 2`, the connection fails with `Net("idle timeout: ...")` when the peer sends nothing for `idle_timeout_ms`, and a call that waits sends an empty frame at half the peer's idle timeout. `dial` also bounds the connect by `timeout_ms` (`Net("i/o timeout")`), and `receiver.receive(timeout_ms)` gives up after that many milliseconds in total without a delivery (`Net("i/o timeout")`; the link stays usable). `c.keepalive(g)` spawns a task in the task group `g` that does the same while no call is running (and reads and applies arriving frames); it ends when `g` is cancelled or the connection closes, and a failure it finds is returned by later calls. Without `keepalive` the calling task reads while it waits, holding the lock, so tasks take turns. With `keepalive` that task becomes the connection's reader (decision 0521, "Reader task"): it reads the transport without the lock, applies each frame under it, and wakes the calls waiting for a frame; each blocked call (`receive`, `send` waiting for credit, window or outcome, `new_sender`/`new_receiver`, link and session close, `begin`, `end_session`, `close`) waits on its own channel outside the lock with its own deadline (`receive(timeout_ms)`), so a receive that waits does not stop a send, a lock renewal or another receiver on the same connection. A send holds its session's send turn from its first frame to its last, so deliveries stay in order. `recv` (raw frames) is not available while the reader task runs. Calls stay cancellation points while they wait.

### 64.3 Messages (stage 2c)

```
struct Header { durable: Bool = false, priority: Int = 4, ttl_ms: Int = 0, first_acquirer: Bool = false, delivery_count: Int = 0 }
struct Properties { message_id: Value = Value.Null, user_id: Bytes = b"", to: Str? = None, subject: Str? = None, reply_to: Str? = None,
                    correlation_id: Value = Value.Null, content_type: Str? = None, content_encoding: Str? = None,
                    absolute_expiry_ms: Int? = None, creation_ms: Int? = None, group_id: Str? = None,
                    group_sequence: Int? = None, reply_to_group_id: Str? = None }
enum Body { Empty, Data(sections: List[Bytes]), Sequence(sections: List[List[Value]]), Value(v: Value) }
struct Message { header: Header? = None, delivery_annotations: List[(Value, Value)]? = None, annotations: List[(Value, Value)]? = None,
                 properties: Properties? = None, app_properties: List[(Str, Value)]? = None, body: Body = Body.Empty,
                 footer: List[(Value, Value)]? = None }
pub fn encode_message(m: Message) -> Bytes ! AmqpErr
pub fn decode_message(b: Bytes) -> Message ! AmqpErr
```

- `encode_message` writes go-amqp's `Message.MarshalBinary` bytes: the sections in the order header, delivery
  annotations, annotations, properties, application properties, body, footer; a `None` section is not written and
  a `Some` one is, even when empty; a header always has its durable field, and omits priority 4, zero ttl and
  delivery count and a false first-acquirer; a properties section omits absent fields and trailing nulls.
- `decode_message` accepts the sections in any order and refuses a repeated header, properties or body kind mix, a
  section that is not described, and an unknown section code.
- The corpus (`MESSAGES`) is go-amqp's encoder on 22 messages and its decoder's values; Xo decodes each to the same
  message and encodes it back to the same bytes.

### 64.4 Links (stage 3)

```
struct SenderOptions { name: Str = "", settle_mode: SenderSettleMode? = None, source: Str = "", max_message_size: Int = 0,
                       properties: List[(Str, Value)] = [], capabilities: List[Str] = [], target_capabilities: List[Str] = [],
                       desired_capabilities: List[Str] = [], durability: Int = 0, dynamic_address: Bool = false,
                       expiry_policy: Str = "", expiry_timeout: Int = 0, receiver_settle_mode: ReceiverSettleMode? = None,
                       target_durability: Int = 0, target_expiry_policy: Str = "", target_expiry_timeout: Int = 0,
                       on_link_state_properties: (fn(List[(Str, Value)]) uses sync)? = None }
struct ReceiverOptions { name: Str = "", credit: Int = 1, settle_mode: ReceiverSettleMode? = None, target: Str = "",
                         filters: List[(Str, Value)] = [], max_message_size: Int = 0, properties: List[(Str, Value)] = [],
                         capabilities: List[Str] = [], source_capabilities: List[Str] = [], desired_capabilities: List[Str] = [],
                         durability: Int = 0, dynamic_address: Bool = false, expiry_policy: Str = "", expiry_timeout: Int = 0,
                         source_durability: Int = 0, source_expiry_policy: Str = "", source_expiry_timeout: Int = 0,
                         source_distribution_mode: Str = "", on_link_state_properties: (fn(List[(Str, Value)]) uses sync)? = None,
                         on_delivery_state_changed: (fn(Delivery, DeliveryState?) uses sync)? = None }
struct Sender { conn: Connection, id: Int, name: Str, target: Str }       // handles over the connection
struct Receiver { conn: Connection, id: Int, name: Str, source: Str }
struct Delivery { message: Message, id: Int, tag: Bytes, settled: Bool, link: Int }
fn (c: Connection) new_sender(s: Session, target: Str, opts: SenderOptions = SenderOptions{}) -> Sender ! AmqpErr uses net.dial
fn (c: Connection) new_receiver(s: Session, source: Str, opts: ReceiverOptions = ReceiverOptions{}) -> Receiver ! AmqpErr uses net.dial
fn (x: Sender) send(m: Message, settled: Bool = false) -> DeliveryState? ! AmqpErr uses net.dial
fn (x: Sender) close(error: WireError? = None) -> () ! AmqpErr uses net.dial
fn (r: Receiver) receive() -> Delivery ! AmqpErr uses net.dial
fn (r: Receiver) accept(d: Delivery) / reject(d, error) / release(d) / modify(d, delivery_failed, undeliverable_here)
fn (r: Receiver) close(error: WireError? = None) -> () ! AmqpErr uses net.dial
```

- Links share the connection's single read loop: any call that waits (credit, window, an outcome, a delivery) reads frames
  and applies them to every session and link, so a sender and a receiver can be used from one task in turn. A background
  reader task is the optional keeper of 64.2.
- `send` waits for link credit (the peer's Flow: delivery-count + link-credit - ours) and the session's remote incoming
  window, splits the message into transfer frames no larger than the peer's `max_frame_size` (the delivery id and tag only
  on the first, `more` on all but the last), counts the window per frame, and returns the peer's terminal outcome
  (`Accepted`, `Rejected`, `Released`, `Modified`) once its Disposition settles the delivery; `settled: true` sends
  pre-settled and returns `None`. A message larger than the peer's `max_message_size` is an `Encode` error.
- `receive` tops the credit up to `ReceiverOptions.credit` (a Flow) when it falls to half, assembles multi-frame
  deliveries, and returns a `Delivery`; an aborted delivery is dropped; `accept`, `reject`, `release` and `modify` send a
  settling Disposition (nothing for a delivery the sender pre-settled). The session's incoming window is restored with a
  Flow when it falls below half.
- Capabilities: a sender's `capabilities` are its Source's and `target_capabilities` its Target's; a receiver's
  `capabilities` are its Target's and `source_capabilities` its Source's; `desired_capabilities` (either) is the Attach
  frame's desired-capabilities, the link's own (Event Hubs' `com.microsoft:georeplication`).
- Link options from go-amqp: a sender's `durability`, `expiry_policy` and `expiry_timeout` are its Source's `durable`,
  `expiry_policy` and `timeout`; `target_durability`, `target_expiry_policy` and `target_expiry_timeout` its Target's;
  `receiver_settle_mode` is the Attach's rcv-settle-mode. A receiver's `durability`, `expiry_policy` and
  `expiry_timeout` are its Target's; `source_durability`, `source_expiry_policy`, `source_expiry_timeout` and
  `source_distribution_mode` its Source's. `dynamic_address` clears the Target's (sender) or Source's (receiver)
  address and sets its `dynamic` flag; the link's `target`/`source` then reads the address the peer assigned in its
  Attach. Durability is 0 (none), 1 (configuration) or 2 (unsettled-state); expiry policy is `link-detach`,
  `session-end`, `connection-close` or `never`, and another value or durability is a Protocol error. `on_link_state_properties`
  is called with a received Flow frame's properties when it carries them; a receiver's `on_delivery_state_changed` is
  called with the Delivery and the state of a disposition the sender sends for an unsettled delivery it received.
  `write_timeout_ms` (go-amqp's `WriteTimeout`, 30000 by default, negative for none) bounds each frame write when
  `clock` is set.
- `send(m, settled, message_format)`: `message_format` is the Transfer's message-format (0 for an AMQP message; Azure
  Service Bus batches are one transfer of format 0x80013700, 2147563264, whose data sections are encoded messages).
- Manual credit: `ReceiverOptions.credit: 0` grants nothing and `receive` never tops up; `r.issue_credit(n)` raises the link
  credit by `n` (a Flow); `r.drain(timeout_ms)` sends a Flow with `drain` set, waits for the peer's answering Flow and returns
  every delivery that arrived before it, leaving the link with no credit (Go's ReceiveMessages: credit, collect, drain).
- Settle mode Second (`ReceiverOptions.settle_mode`): `accept`, `reject`, `release` and `modify` send the outcome unsettled
  and wait for the peer's settling Disposition; a Rejected state with an error is returned as `Peer(error)` (Service Bus's
  `com.microsoft:message-lock-lost`). `modify(d, delivery_failed, undeliverable_here, annotations)` carries message
  annotations (symbol keys), Go's properties to modify.
- `remote_attach()` on a `Sender` or `Receiver` is the peer's Attach for the link (None before it arrives): its source
  filters (Service Bus echoes `com.microsoft:session-filter` with the chosen session), target and properties
  (`com.microsoft:locked-until-utc`).
- A peer Detach (with an error: `Peer(error)`) or End makes later calls on the link fail; `close` sends Detach and waits
  for the peer's.

### 64.5 Claims based security (stage 4)

```
fn cbs_put_token(c: Connection, s: Session, audience: Str, token: Str, token_type: Str = "servicebus.windows.net:sastoken", expiry_ms: Int = 0) -> () ! AmqpErr uses net.dial
```

Azure's token authorization: a request message (`operation: put-token`, `type`, `name: audience`, optional
`expiration`, the token as the body, `to: $cbs`, `reply-to: cbs`) sent on a sender to `$cbs`, the answer read on a receiver
from `$cbs` with target `cbs`; a `status-code` outside 200 to 299 is `Peer` with the condition
`amqp:unauthorized-access`. The test is an in-process peer; the smoke test against a real namespace is run by the owner
only (decision 0521).

### 64.6 The test broker (std/amqptest)

```
use std/amqptest
fn amqptest.new(clock: Clock) -> Broker
fn (b: Broker) serve(g: task.Group, l: Listener) uses (net.listen, clock)
fn (b: Broker) queue(name: Str, opts: QueueOptions = QueueOptions{})      // QueueOptions{sessions, lock_ms, max_delivery_count}
fn (b: Broker) topic(name: Str)
fn (b: Broker) event_hub(name: Str, partitions: Int, consumer_groups: List[Str] = ["$Default"]) uses clock
fn (b: Broker) event_hub_geo_factor(hub: Str, factor: Int)
fn (b: Broker) events(hub: Str, partition: Int) -> List[amqp.Message]
fn (b: Broker) subscription(topic: Str, name: Str, opts: QueueOptions = QueueOptions{})
fn (b: Broker) add_rule(topic: Str, sub: Str, name: Str, filter: RuleFilter, action: Str = "") -> () ! Str uses clock
fn (b: Broker) remove_rule(topic: Str, sub: Str, name: Str) -> Bool
fn (b: Broker) rules(topic: Str, sub: Str) -> List[(Str, RuleFilter)]
enum RuleFilter { True, False, Sql(expr: Str), Correlation(c: CorrelationFilter) }
struct CorrelationFilter { correlation_id, message_id, to, reply_to, subject, session_id, reply_to_session_id, content_type: Str? = None, properties: List[(Str, amqp.Value)] = [] }
fn (b: Broker) put(queue: Str, m: amqp.Message) uses clock
fn (b: Broker) ready(queue: Str) -> List[amqp.Message] uses clock
fn (b: Broker) locked(queue: Str) -> Int uses clock
fn (b: Broker) dead_letters(queue: Str) -> List[amqp.Message]
fn (b: Broker) scheduled(queue: Str) -> List[amqp.Message] uses clock
fn (b: Broker) deferred(queue: Str) -> List[amqp.Message]
fn (b: Broker) tokens() -> List[(Str, Str)]
fn (b: Broker) attaches() -> List[(Str, Str, List[Str])]
fn (b: Broker) reject_token(token: Str)
fn (b: Broker) require_token(on: Bool)
fn (b: Broker) session_state(queue: Str, session: Str) -> Bytes
fn (b: Broker) fail_next(op: Str, status: Int, condition: Str, description: Str)
fn (b: Broker) fail(op: Str, status: Int, condition: Str, description: Str)
fn (b: Broker) clear_failures()
fn (b: Broker) slow_management(ms: Int)
fn (b: Broker) detach_links(queue: Str, error: amqp.WireError)
fn (b: Broker) disconnect_all(error: amqp.WireError? = None)
```

An in-process AMQP 1.0 broker that behaves like Azure Service Bus for what a client library uses, for tests
(decision 0521; Go's `net/http/httptest` is the model). `serve` accepts connections on any `Listener` (the test world's
in memory listeners, or a loopback one) and serves each in a task of `g`; clients dial it with `amqp.dial`. It speaks
SASL (any mechanism is accepted) or none.

- Entities are queues, topics and subscriptions (`topic/Subscriptions/name`); a link to an undeclared entity is refused with
  `amqp:not-found`, a send to a topic is copied to every subscription its rules let in, and `put` creates a queue it does
  not know.
- Rules (Service Bus's subscription rules): a subscription starts with the rule `$Default` (TrueFilter) and takes a message
  once when any rule without an action matches it, plus one copy per matching rule with an action, that copy changed by
  the action and given the property `RuleName`. A `Sql` filter is Service Bus's SQL subset: `AND`, `OR`, `NOT` with
  three valued logic (a missing user property is unknown), `= <> != < > <= >=`, `+ - * / %`, `IS [NOT] NULL`,
  `[NOT] IN (...)`, `[NOT] LIKE pattern [ESCAPE c]`, `EXISTS(p)`, `property(name)` and `p(name)`, string, integer, decimal
  and `TRUE`/`FALSE` constants, properties as `name`, `user.name`, `[delimited]` or `"quoted"` (any case), and
  `sys.MessageId`, `CorrelationId`, `To`, `ReplyTo`, `Label` (or `Subject`), `SessionId`, `ReplyToSessionId`,
  `ContentType` and `DeliveryCount`; numbers compare by value, strings and booleans by `=` and `<>`, and any other mix is
  unknown. `1=1` and `1=0` are stored as TrueFilter and FalseFilter. `newid()` and a `sys.` name not in the list are
  errors. A `Correlation` filter matches when every field it sets is equal (case sensitive) and every property it lists
  is present with an equal value. An action is `SET p = expression` and `REMOVE p` statements (each ending in an
  optional `;`); a `sys.` property is set to the value's text. `add_rule` fails on a filter or action that does not
  parse and on a name the subscription has (any case). On `<topic>/Subscriptions/<sub>/$management`, `add-rule` (body
  `rule-name` and `rule-description` holding `sql-filter` or `correlation-filter`, and `sql-rule-action`, as maps) answers
  200, 409 `com.microsoft:entity-already-exists` or 400 `com.microsoft:argument-error`; `remove-rule` 200 or 404
  `amqp:not-found`; `enumerate-rules` (`top`, `skip`) 200 with `rules`, a list of maps whose `rule-description` is the
  described list 0x0000013700000004 (filter, action, name, created time; filters 0x...06 SQL, 0x...07 true, 0x...08 false,
  0x...09 correlation, actions 0x...05 empty and 0x...06 SQL), or 204 past the last rule.
- `$cbs`: a `put-token` request is answered with `status-code` 202 (401 and `amqp:unauthorized-access` for a token given to
  `reject_token`); a later put-token for the same audience replaces the earlier one (the client's refresh). `tokens()` lists
  the accepted `(audience, token)` pairs. With `require_token(true)` a link to an entity is refused with
  `amqp:unauthorized-access` unless an accepted, unexpired token's audience ends with the entity's name.
- Sending: a transfer is stored (sequence number and enqueue time are added as `x-opt-sequence-number` and
  `x-opt-enqueued-time`) and answered `Accepted` unless settled by the sender; a session enabled queue refuses a message
  without a session id (`properties.group_id`).
- Receiving is peek lock: a delivery is locked for `lock_ms`, its delivery tag is the 16 byte lock token (also
  `x-opt-lock-token`, with `x-opt-locked-until`), and the header's delivery count is the number of earlier deliveries.
  `Accepted` completes; `Released` and `Modified` give the message back (`Modified` with `undeliverable-here` defers it);
  `Rejected` dead letters it; past `max_delivery_count` a message is dead lettered with `MaxDeliveryCountExceeded`. A
  disposition for a lock that ran out or is not the connection's is answered `Rejected` with
  `com.microsoft:message-lock-lost`. A receiver that asks for settled transfers (`ReceiverOptions.sender_settle_mode`)
  deletes on receive. Both receiver settle modes are answered. `<queue>/$DeadLetterQueue` delivers the dead letters
  (removing them as it sends).
- `<entity>/$management` answers (reply `statusCode`, `statusDescription`, `errorCondition`, correlation id = the request's
  message id) `renew-lock`, `peek-message`, `schedule-message` (the message carries `x-opt-scheduled-enqueue-time`),
  `cancel-scheduled-message`, `receive-by-sequence-number` (deferred messages), `update-disposition`
  (`completed`, `abandoned`, `suspended`, `defered`), `renew-session-lock`, `get-session-state`, `set-session-state` and `get-message-sessions`; any
  other operation is 501.
- Sessions: a receiver on a session enabled queue gives the `com.microsoft:session-filter` (a session id, or null for the
  next available one); the broker locks that session (or the first with a deliverable message) to the connection, echoes
  the chosen id in the attach reply's filter and adds `com.microsoft:locked-until-utc` to the reply's properties; a session
  locked by another connection, or none available, is refused with `com.microsoft:timeout`.
- Batches and drain: a transfer with message format 0x80013700 is a batch, each data section of its body one encoded message,
  and all are stored under one `Accepted`. A flow with credit makes the broker send up to the credit; a flow with `drain` set
  gets what is deliverable, then a flow from the link with `drain` and `link-credit` 0 whose delivery count has advanced by
  the credit left.
- Event Hubs: `event_hub(name, partitions, groups)` declares a hub whose partitions are "0", "1", .... A send to `hub` picks a
  partition by `x-opt-partition-key` (a fixed hash), else round robin; a send to `hub/Partitions/id` goes to that one. Each
  stored event gets the annotations `x-opt-sequence-number` (Long, from 0 per partition), `x-opt-offset` (Str, increasing) and
  `x-opt-enqueued-time` (Timestamp); the partition key stays. A receiver at `hub/ConsumerGroups/cg/Partitions/id` has its own
  position and gets pre-settled deliveries (reading removes nothing), starting where its `apache.org:selector-filter:string`
  says (`amqp.annotation.x-opt-offset > '-1'` or `'@latest'` or `'N'`, `>=`, `x-opt-sequence-number`, `x-opt-enqueued-time`);
  events sent later keep flowing. The attach property `com.microsoft:epoch` makes a receiver the owner: a higher epoch
  detaches the holders with a lower one with `amqp:link:stolen`, and a lower epoch (or none) against a higher holder is refused
  with `amqp:link:stolen`. An unknown partition is `com.microsoft:argument-out-of-range`, an unknown hub or group
  `amqp:not-found`. The namespace `$management` link answers operation READ with `type` `com.microsoft:eventhub`
  (name, created_at, partition_count, partition_ids, georeplication_factor: a Long, 1 unless `event_hub_geo_factor` set
  it; above 1 means geo-replication, as Event Hubs v2 reads it) and `com.microsoft:partition` (name, partition, begin_sequence_number,
  last_enqueued_sequence_number, last_enqueued_offset, last_enqueued_time_utc, is_partition_empty), reply keys `status-code`
  and `status-description`. `events` lists a partition's events; `detach_links` takes a hub name or a receiver path.
- `attaches` lists every link a client attached, in order: its address (a sender's target, a receiver's source), the
  client's role (`"sender"` or `"receiver"`) and the Attach's desired capabilities (`com.microsoft:georeplication`).
- Faults: `fail_next`/`fail` make the operation `attach`, `transfer`, `disposition`, `put-token` or a management operation
  (its name without `com.microsoft:`) fail with `condition`, `status` and `description` (an attach, transfer or
  disposition is refused or rejected with the condition; a management reply carries `status` and the condition);
  `slow_management(ms)` delays management replies; `detach_links` detaches every link to an entity with an error;
  `disconnect_all` closes every connection, with the error in a Close frame when given. Both take effect before any frame a
  client sends after the call returns is handled.
- Time: locks, scheduled messages, session locks and token expiry use the clock given to `new`; an expired lock is noticed
  when the next operation looks at the message, not by a timer.

The client side of a refused attach: `new_sender` and `new_receiver` return the link's `Peer` error when the answering
Attach has no target (sender) or no source (receiver) and a Detach with an error follows (decision 0521).

## 65. std/protobuf

The Protocol Buffers wire format and the runtime of `derive Proto` (decision 0530; core 2.9), with Go's
`google.golang.org/protobuf` (protowire, proto) as the reference. Pure.

```xo
open enum ProtoErr { Truncated, Overflow, BadTag, BadWire(wire: Int), EndGroup, Recursion, BadLength, Utf8 }
fn marshal[T: Proto](v: T) -> Bytes                     // rewritten to the generated proto_marshal__T
fn unmarshal[T: Proto](data: Bytes) -> T ! ProtoErr     // as proto.Unmarshal: scalars last wins, messages merge; Recursion past 10000 nested messages
struct UnmarshalOptions { discard_unknown: Bool = false, recursion_limit: Int = 10000, allow_partial: Bool = false }
enum FieldKind { Bool, Enum, Int32, Sint32, Uint32, Int64, Sint64, Uint64, Sfixed32, Fixed32, Float, Sfixed64, Fixed64, Double, String, Bytes, Message }  // derive Eq, Display
enum Cardinality { Optional, Repeated, Map }  // derive Eq, Display
struct FieldDesc { name: Str, json_name: Str, number: Int, kind: FieldKind, cardinality: Cardinality, oneof: Str?, message: (fn() -> MessageDesc)? }
struct MessageDesc { full_name: Str, fields: List[FieldDesc] }
fn descriptor[T: Proto]() -> MessageDesc  // derive Proto's descriptor (decision 0683): fields in declaration order, a oneof's members (snake case variant names) at the oneof; a map field's kind is its value's
fn message_name[T: Proto]() -> Str        // proto.MessageName: `derive Proto(name: "pkg.Msg")`, else the module path and type name
fn unmarshal_with[T: Proto](data: Bytes, opts: UnmarshalOptions) -> T ! ProtoErr  // proto.UnmarshalOptions.Unmarshal: Recursion past opts.recursion_limit; discard_unknown leaves the `proto "unknown"` field empty; allow_partial has no effect (decision 0683)
fn size[T: Proto](v: T) -> Int                          // proto.Size: marshal(v).len() without writing (proto_size__T)
fn merge_from[T: Proto](dst: T, src: T) -> T            // proto.Merge: src's populated fields merged into dst (proto_merge_from__T)
fn append_varint(b: Bytes, v: UInt64) -> Bytes          // the wire functions of protowire, by the same names
fn append_tag(b: Bytes, num: Int, wire: Int) -> Bytes
fn append_fixed32(b: Bytes, v: UInt32) -> Bytes
fn append_fixed64(b: Bytes, v: UInt64) -> Bytes
fn append_bytes(b: Bytes, data: Bytes) -> Bytes
fn size_varint(v: UInt64) -> Int
const MIN_VALID_NUMBER: Int = 1; const MAX_VALID_NUMBER: Int = 536870911   // 2^29 - 1
const FIRST_RESERVED_NUMBER: Int = 19000; const LAST_RESERVED_NUMBER: Int = 19999
fn valid_number(num: Int) -> Bool                      // Number.IsValid: in range, not reserved
fn encode_zigzag(v: Int) -> UInt64
fn decode_zigzag(v: UInt64) -> Int
fn read_varint(b: Bytes, at: Int) -> (UInt64, Int) ! ProtoErr
fn read_tag(b: Bytes, at: Int) -> (Int, Int, Int) ! ProtoErr
fn read_fixed32(b: Bytes, at: Int) -> (UInt32, Int) ! ProtoErr
fn read_fixed64(b: Bytes, at: Int) -> (UInt64, Int) ! ProtoErr
fn read_bytes(b: Bytes, at: Int) -> (Bytes, Int) ! ProtoErr
fn skip_field(b: Bytes, at: Int, num: Int, wire: Int) -> Int ! ProtoErr   // groups to MAX_GROUP_DEPTH
fn read_group(b: Bytes, at: Int, num: Int) -> (Bytes, Int) ! ProtoErr   // the body and the offset after END_GROUP
```

- Reads return the value and the offset after it. A field number above 536870911 is `BadTag` in the generated
  reader; `read_tag` itself accepts what protowire accepts.
- A struct with `derive Proto` writes its fields in field number order, then oneofs, then unknown fields. A plain
  nested struct is always written (use an Option for presence); a scalar equal to its zero value is omitted.
- The well known types are std/protowkt (73), the JSON mapping std/protojson (74), `.proto` parsing std/protoparse.
  `merge_from` merges as parsing `marshal(src)` onto `dst` does: a populated scalar replaces (a proto3 zero is not
  populated), a nested message merges, a list appends, a map entry replaces, unknown fields append.
  Not yet: proto2 extensions. The text format is std/prototext (section 74.1).

## 66. std/sqlite

A SQLite driver for std/sql's `open_driver` (decision 0534) over the SQLite library (3.54.1, public domain),
compiled from the amalgamation vendored in std/native/sqlite and linked through `use c`: native backends only
(`XO1201` on the Go backend; wasm has no C). Stage 1: the driver on a checkout's C compiler; the release's
prebuilt object per target follows.

```
struct SqliteDriver {}
struct Config { path: Str, uri: Bool, keys: List[Str], busy_ms: Int, pragmas: List[Str] }
fn driver(fs: Fs) -> sql.Driver[fs]                     // performs fs (decision 0534)
fn config(dsn: Str) -> Config ! sql.SqlErr               // the DSN's parts, as connect reads them
fn version() -> Str uses net.dial                       // "3.54.1"
struct Backup {}                                         // decision 0804
fn backup(fs: Fs, dest_dsn: Str, src_dsn: Str, name: Str = "main") -> Backup ! sql.SqlErr uses fs
fn (b: Backup) step(pages: Int) -> Bool ! sql.SqlErr uses fs   // true when done; -1 copies the rest
fn (b: Backup) remaining() -> Int uses fs
fn (b: Backup) page_count() -> Int uses fs
fn (b: Backup) finish() -> () ! sql.SqlErr uses fs       // closes its two connections
fn serialize(fs: Fs, dsn: Str, name: Str = "main") -> Bytes ! sql.SqlErr uses fs
fn from_image(fs: Fs, image: Bytes) -> sql.Driver[fs] ! sql.SqlErr uses fs
```

```
let db = sql.open_driver(os.net, sqlite.driver(os.fs), "file:app.db?_busy_timeout=5000&_journal_mode=wal")?
```

- DSN as mattn/go-sqlite3 reads it: `:memory:`, a path, or `file:PATH?k=v&...`. SQLite's own URI keys
  (`mode=ro|rw|rwc|memory`, `cache=shared|private`) pass to SQLite; the driver's keys are `_busy_timeout`
  (`_timeout`, milliseconds, default 5000), `_journal_mode` (`_journal`: DELETE, TRUNCATE, PERSIST, MEMORY,
  WAL, OFF), `_foreign_keys` (`_fk`) and `_synchronous` (`_sync`), run as PRAGMAs after the open. An unknown
  `_` key or a bad value is `Param` (mattn ignores an unknown key).
- The file is opened through the driver's Fs: a sub Fs (`Fs.sub`) roots the path, and a path that is absolute
  or holds `..` is `Conn`; a read only Fs opens it read only; a write only Fs is `Conn`. SQLite keeps its
  journal and WAL files beside the database.
- Placeholders bind by position: `$1` and `?1` name argument 1, a bare `?` is its position among the
  placeholders; a named one (`:a`, `@a`) is `Param`, as is a count that does not match the arguments.
- Values: an INTEGER column's value is `Integer`, REAL `Real`, TEXT `Text` (invalid UTF-8 replaced by U+FFFD),
  BLOB `Blob`, NULL `Null`. `Flag` binds as 0 or 1, `At` as RFC 3339 text, `JsonText` as text; `Array` is
  `Param`.
- Errors: a UNIQUE or PRIMARY KEY violation is `Constraint(code: "23505")`, FOREIGN KEY "23503", NOT NULL
  "23502", CHECK "23514" (the memory driver's and Postgres's codes, with SQLite's message); a missing table is
  `NoTable`, a parse error `Syntax`, anything else `Server(err: PgError{code: the extended result code's name, such as
  "SQLITE_BUSY", msg: ...})`. After an I/O error or a corrupt file the connection is dropped by the pool.
- A text of several statements runs them in order; arguments bind to the last, whose rows and changes are
  the result. `exec`'s `last_insert_id` is `sqlite3_last_insert_rowid`.
- Transactions are SQLite's (BEGIN, COMMIT, ROLLBACK; serializable); a read only transaction runs with
  `PRAGMA query_only` until it ends. `copy_from` runs one prepared INSERT per row.
- Effects: each call is a database call, `uses net.dial` as std/sql's Db names every driver's work; the files
  are reached through the Fs given to `driver` (decision 0534 records this for the owner).
- Cancellation: a statement of a canceled task stops with `Canceled`, both while it waits out the busy timeout
  and while it runs (a progress handler asks the task every 1000 virtual machine steps; mattn's
  `sqlite3_interrupt` on a done context).
- Backup and images (decision 0804, mattn's `SQLiteBackup`, `Serialize` and `Deserialize`): `backup` opens
  its own two connections through the Fs and copies database `name` of the source into the destination with
  SQLite's online backup; `step` with a busy or locked source copies nothing and is no error. `serialize`
  gives a database's file image (empty for a database with no pages). `from_image` gives a driver whose
  connections all share one in-memory database loaded from an image (SQLite's memdb VFS); the DSN it is
  opened with gives driver keys only, and the database lives as long as the driver.

## 67. std/timego

Go's time layouts (`2006-01-02T15:04:05Z07:00`) for code ported from Go (decision 0537); the core time API keeps
its named fields (decision 0087). Go's own layout scanner (`nextStdChunk`), formatter and parser run over core time's
civil functions, with Go's rules. Pure. Reference: Go's `time.Format` and `time.Parse`.

```xo
struct Layout { text: Str, ... }                          // a Go layout scanned once; use it in hot code
fn layout(go_layout: Str) -> Layout                       // every string is a layout: text that is no element is literal
fn (l: Layout) format(t: Time, z: time.Zone) -> Str
fn (l: Layout) parse(s: Str, z: time.Zone) -> Time ! time.ParseErr
fn format(t: Time, z: time.Zone, go_layout: Str) -> Str
fn parse(s: Str, go_layout: Str, z: time.Zone) -> Time ! time.ParseErr
fn go_text(e: time.ParseErr) -> Str                  // Go's error text of a failed parse
const ANSIC, UNIX_DATE, RUBY_DATE, RFC822, RFC822Z, RFC850, RFC1123, RFC1123Z, RFC3339, RFC3339_NANO, KITCHEN,
      STAMP, STAMP_MILLI, STAMP_MICRO, STAMP_NANO, DATE_TIME, DATE_ONLY, TIME_ONLY: Str
```

- Every element of Go's layout language: `2006 06 01 1 Jan January 02 2 _2 002 __2 Mon Monday 15 03 3 04 4 05 5 PM pm
  MST Z07:00 Z0700 Z07 Z070000 Z07:00:00 -07:00 -0700 -07 -070000 -07:00:00`, and `.000`, `,000`, `.999` runs (a fraction
  is an element only when no digit follows it, as in Go).
- Format is Go's: `Z` for a zero offset in the `Z...` elements (`-07:00` prints `+00:00`), a zone without an abbreviation
  prints `-hhmm` for `MST`, `.999` drops trailing zeros and the separator when the fraction is zero.
- Parse is Go's `time.ParseInLocation` with `z` as the zone of a text without an offset: `15` and the other numeric
  fields accept one digit where Go does, the weekday text is not checked against the date, a fraction after the seconds is
  accepted when the layout has no fractional element, offsets accept hour 24 and minute and second 60 as Go does, a zone
  name is the zone's own offset when `z` had that abbreviation at that instant and otherwise a fixed offset (`GMT+3` reads
  its hour, any other unknown name is zero), `Z` is accepted for the `Z...` elements, the day of year and the month and
  day must agree. The result is an instant: the zone name or offset of the text is not kept.
- Differences from Go: a `Time` spans 1677 to 2262, so a text outside it, and a text without a year (Go reads year 0),
  is a `ParseErr`; a civil time in a daylight saving gap or overlap is the earlier one (Go leaves it unspecified); a
  zone name `z` does not know is never looked up among all of `z`'s zones, only at that instant; `ParseErr` text is
  core's, not Go's `parsing time ...` wording.
- `go_text(e)` is the text Go's `time.Parse` gives for the same failure: `parsing time "X" as "LAYOUT": cannot parse "REST" as
  "ELEM"` (REST is the text from the element's start, ELEM the layout element or literal), `parsing time "X": extra text: "REST"`,
  `parsing time "X": month out of range` (and day, hour, minute, second, day-of-year), quoted as Go's `time.quote` does. A
  `ParseErr` that did not come from a Go layout parse (a time outside what a Time holds, core time's parser) gives its display
  text. The corpus compares it with Go's for every failing case.
- `layout` plus `RFC3339` and `RFC3339_NANO` texts take Go's fast path in `parse`.

## 68. std/grpc

gRPC over std/http's HTTP/2 (decision 0535): the wire protocol of grpc-go, interoperable with it in both directions
(TestGrpcInterop). Messages are `Bytes`; a message type that derives `Proto` (std/protobuf) is marshalled by the caller,
or by the stubs `xo proto gen` writes. A server runs on `http.server` with HTTP/2 (`http.Protocol.UnencryptedHttp2`, or
TLS and ALPN `h2`); a client is an `http.Client`. Reference: grpc-go's wire behavior (PROTOCOL-HTTP2.md).

```xo
enum Code { Ok, Canceled, Unknown, InvalidArgument, DeadlineExceeded, NotFound, AlreadyExists, PermissionDenied,
            ResourceExhausted, FailedPrecondition, Aborted, OutOfRange, Unimplemented, Internal, Unavailable, DataLoss,
            Unauthenticated }
fn (c: Code) number() -> Int
fn code_from(n: Int) -> Code?
struct Status { code: Code, message: Str, details: Bytes }      // the error of every call; displays as grpc-go's text
// the wire pieces
fn frame(payload: Bytes, compressed: Bool = false) -> Bytes
fn unframe(data: Bytes, at: Int, max_len: Int = 4194304) -> (Bool, Bytes, Int) ! FrameErr
fn encode_timeout(ns: Int) -> Str
fn decode_timeout(s: Str) -> Int?
fn encode_message(s: Str) -> Str
fn decode_message(s: Str) -> Str
fn encode_message_bytes(b: Bytes) -> Str
fn decode_message_bytes(s: Str) -> Bytes
fn (c: Client) with_gzip() -> Client          // sends gzip compressed messages (`grpc-encoding: gzip`); compressed messages from the peer are always read; a server answers compressed when the request was
fn bin_encode(data: Bytes) -> Str            // a `-bin` metadata value: unpadded standard base64
fn bin_decode(value: Str) -> Bytes?          // padded or not; None when it is not base64
// the server
struct Call { method: Str, metadata: Map[Str, Str], timeout: Duration?, client_stream: Bool, server_stream: Bool, peer: Str, auth_info: AuthInfo, authority: Str }   // peer: the client's IP; authority: the request's :authority
fn (c: Call) done() -> Chan[()]   // closed when the call's client is gone: stream reset, connection ended, call finished (decision 0718)
fn server(clock: Clock) -> Server
fn (var s: Server) unary(method: Str, f: fn(Call, Bytes) -> Bytes ! Status)
fn (var s: Server) stream(method: Str, f: fn(Call, Recv, Send) -> () ! Status, client_stream: Bool = true, server_stream: Bool = true)
fn (var s: Server) unknown(f: fn(Call, Recv, Send) -> () ! Status)   // grpc-go's UnknownServiceHandler
fn (s: Server) services() -> List[ServiceInfo]   // grpc-go's GetServiceInfo, by service name
struct ServiceInfo { name: Str, methods: List[MethodInfo] }
struct MethodInfo { name: Str, client_stream: Bool, server_stream: Bool }
fn (s: Server) router() -> http.Router
// interceptors (decision 0703): effects counted where they are registered, none in the Next and Invoker types
type StreamNext = fn(Call, Recv, Send) -> () ! Status
type UnaryNext = fn(Call, Bytes) -> Bytes ! Status
fn (var s: Server) intercept(f: fn(Call, Recv, Send, StreamNext) -> () ! Status)    // grpc-go's StreamInterceptor, around every method
fn (var s: Server) intercept_unary(f: fn(Call, Bytes, UnaryNext) -> Bytes ! Status) // UnaryInterceptor, unary methods, inside the stream ones
struct CallOpts { metadata: Map[Str, Str], timeout: Duration? }
type Invoker = fn(Str, Bytes, CallOpts) -> Bytes ! Status
fn (c: Client) with_unary_interceptor(f: fn(Str, Bytes, CallOpts, Invoker) -> Bytes ! Status) -> Client
fn (c: Client) with_stream_interceptor(f: fn(Str, CallOpts) -> CallOpts ! Status) -> Client   // before a call opens
fn (c: Client) with_message_interceptor(on_send: fn(Str, Bytes) -> Bytes ! Status, on_recv: fn(Str, Bytes) -> Bytes ! Status) -> Client   // on each message of a streaming call (decision 0709); an error ends the send or the call
fn (c: Client) with_stats_handler(f: fn(Stats) -> (), clock: Clock) -> Client   // StatsHandler: each call's events (decision 0710)
fn (s: Server) with_stats_handler(f: fn(Stats) -> ()) -> Server   // StatsHandler server option, every method's calls
enum Stats { Begin, OutHeader, InHeader, OutPayload, InPayload, OutTrailer, InTrailer, End }   // grpc-go's stats events; each carries call (a per-client or per-server number) and client
fn (c: Client) with_default_metadata(md: Map[Str, Str]) -> Client   // grpc-go's WithDefaultCallOptions: a call's own metadata adds to it and wins
fn (c: Client) with_default_timeout(d: Duration) -> Client          // for a call without a timeout of its own
fn (c: Client) with_on_finish(f: fn(Str, Status?) -> ()) -> Client   // grpc-go's OnFinish: the method and the status (None for OK) when each call ends
// keepalive (grpc-go's keepalive package) over std/http's HTTP/2 PING settings, which these replace
struct ClientKeepalive { time: Duration = 0s, timeout: Duration = 20s }   // time 0: no pings; below 10 s: 10 s
fn (c: Client) with_keepalive(p: ClientKeepalive) -> Client
fn (c: Client) with_idle_keepalive(tasks: task.Group, clock: Clock) -> Client uses clock  // PermitWithoutStream true
struct ServerKeepalive { max_connection_idle: Duration = 0s, time: Duration = 7200s, timeout: Duration = 20s, min_time: Duration = 300s, permit_without_stream: Bool = false, max_connection_age: Duration = 0s, max_connection_age_grace: Duration = 0s }   // min_time, permit_without_stream: grpc-go's EnforcementPolicy (http.H2Config min_ping_interval); max_connection_age and its grace: MaxConnectionAge, MaxConnectionAgeGrace
fn keepalive_server(h: http.Server, p: ServerKeepalive) -> http.Server
fn max_header_list_server(h: http.Server, n: Int) -> http.Server   // grpc-go's MaxHeaderListSize: std/http's server header limit
fn (c: Client) with_max_header_list_size(n: Int) -> Client          // grpc-go's WithMaxHeaderListSize (Client.max_header_list)

// status conversion and details (decision 0802 items 1 and 2)
fn status(code: Code, message: Str) -> Status                       // status.New
fn status_err(code: Code, message: Str) -> () ! Status              // status.Error: Ok(()) for Code.Ok
interface GrpcStatus { fn display(self) -> Str; fn grpc_status(self) -> Status? }   // Status implements it
fn from_error[E: GrpcStatus](e: E?) -> (Status, Bool)               // None: OK, true; no status: Unknown with the text, false
fn code_of[E: GrpcStatus](e: E?) -> Code                            // status.Code
fn convert[E: GrpcStatus](e: E?) -> Status                          // status.Convert
fn from_deadline() -> Status                                        // FromContextError: DeadlineExceeded "context deadline exceeded"
fn from_canceled() -> Status                                        // FromContextError: Canceled "context canceled"
fn (s: Status) with_details(ds: List[protowkt.Any]) -> Status ! Str // an OK status refuses
fn (s: Status) detail_list() -> List[protowkt.Any] ! Str            // the google.rpc.Status in details, its Anys

// metadata with several values a key (decision 0802 item 3; grpc-go's metadata.MD)
struct Md { m: Map[Str, List[Str]] }                                // keys lower case; a value: set and append return the new Md
fn md_pairs(kv: List[Str]) -> Md ! Str                              // Pairs; an odd count is an error
fn md_join(mds: List[Md]) -> Md                                     // Join
fn (md: Md) get(k: Str) -> List[Str]                                // also set, append, delete, len, copy, to_map (values joined with ",")
fn (c: Client) with_outgoing_md(md: Md) -> Client                   // NewOutgoingContext; a call's own metadata wins
fn (c: Client) append_outgoing_md(kv: List[Str]) -> Client ! Str    // AppendToOutgoingContext
fn (c: Client) outgoing_md() -> Md                                  // FromOutgoingContext
fn (c: ClientCall) auth_info() -> AuthInfo ! Status                // the client's AuthInfo ("tls" with the server's TLS state, or insecure), after the head; decision 0802 item 7
fn (r: Recv) next() -> Bytes? ! Status
fn (s: Send) send(msg: Bytes) -> () ! Status
fn (s: Send) set_trailer(name: Str, value: Str)
fn (s: Send) set_compressor(name: Str) -> () ! Status   // grpc-go's SetSendCompressor: "gzip" or "identity", from Call.accept_encodings, before the head
fn (s: Send) set_header(name: Str, value: Str) -> () ! Status   // grpc-go SetHeader (decision 0699): Internal "transport: SendHeader called multiple times" once the head went out
fn (s: Send) send_header(md: Map[Str, Str] = {}) -> () ! Status   // grpc-go SendHeader: md added, the head sent now
// the client
fn client(c: http.Client, base: Str) -> Client      // base: http(s)://host:port, or a target name: dns:///host:port, passthrough:///host:port, unix:///path or unix:path, host:port
fn (c: Client) target() -> Str                      // grpc-go's ClientConn.Target: as given
fn (c: Client) canonical_target() -> Str            // CanonicalTarget: dns:/// added to a name without a scheme
// service config and retries (decision 0705)
struct ServiceConfig { methods: List[MethodConfig], retry_throttling: RetryThrottling?, balancer: Balancer?, health_service: Str? }   // health_service: healthCheckConfig.serviceName
struct MethodConfig { names: List[MethodName], timeout: Duration?, retry: RetryPolicy?, max_request_bytes: Int?, max_response_bytes: Int? }
struct MethodName { service: Str, method: Str }   // both empty: every method; method empty: the service's
struct RetryPolicy { max_attempts: Int, initial_backoff: Duration, max_backoff: Duration, backoff_multiplier: Float, retryable_codes: List[Code] }
struct RetryThrottling { max_tokens: Float, token_ratio: Float }
fn service_config_json(text: Str) -> ServiceConfig ! Str          // grpc-go's JSON and its validation
fn (c: Client) with_service_config(cfg: ServiceConfig, clock: Clock, rand: Rand) -> Client   // WithDefaultServiceConfig
fn (c: Client) with_disable_retry() -> Client
// connecting before the first call (decision 0802 item 4)
struct Backoff { base_delay: Duration = 1s, multiplier: Float = 1.6, jitter: Float = 0.2, max_delay: Duration = 120s }   // backoff.DefaultConfig
struct ConnectParams { backoff: Backoff = Backoff{}, min_connect_timeout: Duration = 20s }
fn (c: Client) with_connect_params(p: ConnectParams) -> Client   // WithConnectParams
fn (c: Client) connect(clock: Clock, timeout: Duration) -> () ! Status uses (net.dial, clock)   // Dial with WithBlock: the connection ready once the server's SETTINGS came; each attempt gets max(min_connect_timeout, its backoff), a failed one waits out the backoff; DeadlineExceeded when timeout passes
fn (c: Client) reset_connect_backoff()                         // ResetConnectBackoff: the next attempt starts at once
enum Balancer { PickFirst, RoundRobin }                         // grpc-go's pick_first and round_robin (decision 0707)
fn (c: Client) with_balancer(b: Balancer) -> Client            // PickFirst by default; a service config's balancer wins
fn (c: Client) with_addrs(addrs: List[Str]) -> Client          // manual resolver: "host:port" or "unix:PATH" each
fn (c: Client) with_dns(n: Net, clock: Clock) -> Client        // the target's host by n.lookup_host (port 443 by default)
fn (c: Client) with_resolver(f: fn() -> List[Str] ! Status, clock: Clock) -> Client   // WithResolvers
fn (c: Client) with_health_watch(tasks: task.Group, clock: Clock) -> Client   // client health checking (decision 0711): RoundRobin with health_service, a Health/Watch per address in tasks; calls skip addresses not SERVING
fn (c: Client) with_max_call_attempts(n: Int) -> Client           // the cap on max_attempts, 5 by default
fn (c: Client) with_max_retry_buffer(n: Int) -> Client            // MaxRetryRPCBufferSize, 256 KiB
fn (c: Client) method_config(method: Str) -> MethodConfig?       // GetMethodConfig
fn (c: Client) unary(method: Str, req: Bytes, metadata = {}, timeout: Duration? = None) -> Bytes ! Status
fn (c: Client) call[R](method: Str, metadata: Map[Str, Str], timeout: Duration?, f: fn(ClientCall) -> R ! Status) -> R ! Status
fn (c: ClientCall) send(msg: Bytes) -> () ! Status
fn (c: ClientCall) close_send()
fn (c: ClientCall) recv() -> Bytes? ! Status
fn (c: ClientCall) header() -> Map[Str, Str] ! Status   // the response's header metadata (waits for the head)
fn (c: ClientCall) trailer() -> Map[Str, Str]           // the trailer metadata, complete once recv ended
fn (c: ClientCall) peer() -> Str ! Status                // the server address the call went to: the balanced one, else the base's host:port or "unix:PATH" (grpc-go's grpc.Peer)
// limits (grpc-go's defaults: receive 4 MiB, send math.MaxInt32)
fn (s: Server) with_max_recv(n: Int) -> Server
fn (s: Server) with_max_send(n: Int) -> Server
fn (c: Client) with_max_recv(n: Int) -> Client
fn (c: Client) with_max_send(n: Int) -> Client
// credentials (grpc-go's credentials package)
enum SecurityLevel { InvalidSecurityLevel, NoSecurity, IntegrityOnly, PrivacyAndIntegrity }
fn (l: SecurityLevel) number() -> Int
fn (l: SecurityLevel) display() -> Str          // grpc-go's String
struct AuthInfo { auth_type: Str, level: SecurityLevel, tls: http.TlsState? }   // "tls" (PrivacyAndIntegrity) or "insecure" (NoSecurity)
fn insecure_info() -> AuthInfo
fn tls_info(state: http.TlsState?) -> AuthInfo
fn check_security_level(ai: AuthInfo?, level: SecurityLevel) -> () ! Str   // grpc-go's CheckSecurityLevel and its texts
struct RequestInfo { method: Str, audience: Str, auth_info: AuthInfo }      // audience: https://host/package.Service, :443 left out
struct PerRpcCreds { metadata: fn(RequestInfo) -> Map[Str, Str] ! Status uses sync, require_tls: Bool = true }
fn (c: Client) with_per_rpc_creds(cr: PerRpcCreds) -> Client   // WithPerRPCCredentials: every call
fn (c: Client) with_call_creds(cr: PerRpcCreds) -> Client      // the PerRPCCredentials call option: after the client's
fn (c: Client) with_authority(a: Str) -> Client           // WithAuthority: every call's :authority, over https the server name too
fn (c: Client) with_call_authority(a: Str) -> Client      // CallAuthority: the calls' :authority, checked against the server's certificate
fn (a: AuthInfo) validate_authority(authority: Str) -> () ! Str   // AuthorityValidator (TLSInfo's and insecure's ValidateAuthority)
fn (a: AuthInfo) spiffe_id() -> url.Url?     // TLSInfo.SPIFFEID: the peer leaf's one spiffe:// URI SAN, else None
fn spiffe_id_from_uris(uris: List[url.Url]) -> url.Url?   // grpc-go's SPIFFEIDFromCert rules (2048 bytes, host 1..255, a path, the only URI SAN)
```

Balancing (decision 0707): a client given addresses (with_addrs, with_dns,
with_resolver) gives each its own http.Client (`with_dial_addr`), shared by
copies of the client; the target stays the `:authority` and TLS name.
PickFirst sends every call to the first address that connects; RoundRobin
turns per call over the addresses whose last connect did not fail (all of
them when every one did). A call whose connect fails, before any of it went
out, moves on to the next address; when every address failed the resolver
runs again if it last ran 30 s ago or more, else the call fails Unavailable.
A resolver runs on the first call; its error, or no address, fails the call.
A service config's `loadBalancingConfig` picks its first policy std/grpc
knows (none known is an error, as grpc-go) and `loadBalancingPolicy` is read
without it.

- Per-RPC credentials run before each call, the client's first and then the call's; their names are made lower case and
  the call's own metadata wins on a shared name. As grpc-go: credentials with `require_tls` over `http://` fail the call
  Unauthenticated "transport: cannot send secure credentials on an insecure connection"; a status the function returns
  ends the call, a code the control plane may not send (InvalidArgument, NotFound, AlreadyExists, FailedPrecondition,
  Aborted, OutOfRange, DataLoss; gRFC A54) becoming Internal "transport: received per-RPC creds error with illegal
  status: ...". A handler's `Call.auth_info` is the connection's: "tls" with the TLS state (client certificates and
  verified chains under `http.Server.with_client_auth`), or "insecure". TLS itself is std/http's (`with_roots`,
  `with_cert`, `with_tls`, `with_client_auth`), so grpc-go's TransportCredentials constructors have no counterpart.
  A call's `:authority` is the call authority, else the client's (`with_authority`), else the base URL's host; per-RPC
  credentials see it in their audience. Over https a call authority must be covered by one of the server's
  certificates (x509's VerifyHostname on its host): the connection checks it before any request byte is sent, and a
  call it does not cover fails Unavailable "failed to validate authority \"A\" : credentials: invalid authority
  \"A\": " and the x509 errors, the server never seeing it. Each call authority has its own connections. Over
  `http://` any authority goes.

- One call is one HTTP/2 stream: `application/grpc`, `te: trailers`, 5 byte frames, the status in the `grpc-status` and
  `grpc-message` trailers (percent encoded as grpc-go does, any byte), `grpc-timeout` as grpc-go encodes it (at most 8
  digits, the unit that keeps them). A method nobody registered, and a path no service has, answer `Unimplemented` in
  the trailers of a 200 response with grpc-go's texts; a request without `application/grpc` is 415. With `unknown`,
  such a call (an unknown service or an unknown method of a known one) runs its handler as a stream method instead,
  `Call.method` the path asked for; a request that is not a gRPC POST still gets the router's 404.
- `services` lists each service with a registered method, sorted by name, its methods in registration order with
  their kind: `unary` is neither stream, `stream` is both unless `client_stream` or `server_stream` says otherwise
  (grpc-go takes them from the generated StreamDesc).
- Interceptors (decision 0703) run in the order registered, the first outermost, around every method registered
  before or after them and `unknown`'s handler; each calls its `next` (or `Invoker`) to go on, with the call, messages
  and options as they came or changed, or returns without it. Unary interceptors run inside the stream ones, so a
  stream interceptor sees unary calls too (grpc-go runs one kind per method). Their effects are counted where they
  are registered, as `http.Router.wrap`'s. A client stream interceptor sees and changes the method's options before
  the call opens, or ends it with a status; it does not wrap the call's send and recv (grpc-go's does).
- A handler that ends before it sends a message or a header gets a trailers-only response, the status in the
  head as grpc-go's server sends it (a client reads it as not committed, so it may retry).
- A service config (decision 0705) gives a method (its own entry, else its service's, else the default) a timeout,
  used when shorter than the call's own, message limits, used when smaller than the client's, and a retry policy. A
  unary call is retried as grpc-go retries: on a listed code, before a response head came (a trailers-only error
  is not committed), while the attempts are below max_attempts and the client's cap, the request fits the retry
  buffer, and throttling (when configured) has more than half its tokens; it waits a uniform random time below
  initial_backoff x multiplier^n, capped at max_backoff, or the server's grpc-retry-pushback-ms (a negative or
  malformed one ends the retries). A streaming call gets the timeout and limits but is not retried.
- A stop waits for the running handlers (grpc-go's WaitForHandlers(true)): the calls are `http.Server` requests, which
  `serve` waits for when its scope ends (std 4.4); grpc-go's default Stop does not wait.
- `unary` is `stream` with one message each way. A handler reads `Recv.next` until None (the client finished sending)
  and writes with `Send.send`; returning Ok ends the call with OK, an error with its status. Server streaming,
  client streaming and bidirectional calls differ only in how the handler and the `ClientCall` use them.
- A deadline: the client sends its `timeout` as `grpc-timeout` and stops waiting at it (`DeadlineExceeded`); the
  server cancels a handler still running at the deadline the client sent (the task unwinds at its next blocking
  call; `defer` blocks still run) and ends the call with `DeadlineExceeded`.
- A message above `max_recv` (4 MiB, `with_max_recv`) is `ResourceExhausted`; a bad frame, a stream cut inside a
  message, or a missing status is `Internal`; a connection that cannot be made is `Unavailable`; a non gRPC response
  maps its HTTP status to a code as grpc-go does; a connection lost under a call (a keepalive ping not acked, the
  server gone) is `Unavailable`.
- Response metadata, as grpc-go's client gives it: lower case names without the reserved ones (`grpc-status`,
  `grpc-message`, `grpc-encoding`, `grpc-timeout`, `te`; `content-type` kept), `-bin` values left in base64
  (`bin_decode`). A trailers only response has an empty header; its metadata is the trailer's. A server sends
  `content-type` in the head, and `grpc-encoding` only when it compresses (grpc-go's head); std/http also adds a
  `Date`, which grpc-go's server does not.
- A message above a send limit is `ResourceExhausted` and is not sent: "trying to send message larger than max (N
  vs. M)", with grpc-go's "grpc: " prefix for a unary method's response. A response above the client's receive
  limit is `ResourceExhausted` "grpc: received message larger than max (N vs. M)".
- Not yet: a keepalive enforcement policy, MaxConnectionAge, a TLS example. Typed stubs come from `xo proto gen`
  (section 70's gen_set, decision 0706).

## 69. std/otlp

OTLP export of std/trace spans, std/metrics registries and std/log records (decision 0539): the opentelemetry-proto 1.x messages
`ExportTraceServiceRequest`, `ExportMetricsServiceRequest` and `ExportLogsServiceRequest` written straight onto std/protobuf's builder (no message
tree), the body of OTLP/HTTP's `POST /v1/traces` and `/v1/metrics` with `Content-Type: application/x-protobuf`. The bytes
are checked against protobuf-go marshaling the same messages (testdata/corpus/otlp).

```xo
struct Resource { service: Str, attributes: List[(Str, Str)] = [], scope: Str = "std/trace", version: Str = "" }
fn encode_traces(res: Resource, spans: List[trace.Span]) -> Bytes
fn encode_traces_json(res: Resource, spans: List[trace.Span]) -> Bytes
fn encode_metrics(res: Resource, reg: metrics.Registry, start_ms: Int, now_ms: Int) -> Bytes
fn encode_logs(res: Resource, records: List[log.Record]) -> Bytes
open enum ExportErr { Transport(msg: Str), Rejected(status: Int, body: Str), GaveUp(status: Int, tries: Int), RequestTooLarge(limit: Int), ResponseTooLarge(limit: Int), Partial(rejected: Int, msg: Str, kind: Str), Grpc(status: grpc.Status, tries: Int) }
enum Protocol { Http, Grpc }
enum Encoding { Protobuf, Json }
enum Compression { Off, Gzip }
fn (e: ExportErr) display() -> Str
struct Exporter { client: http.Client, endpoint: Str, resource: Resource, headers: Map[Str, Str] = {}, backoff: backoff.Backoff = backoff.Backoff{max_tries: 5}, clock: Clock, rand: Rand, encoding: Encoding = Encoding.Protobuf, compression: Compression = Compression.Off, max_request: Int = 67108864, max_response: Int = 4194304, protocol: Protocol = Protocol.Http }
fn exporter(client: http.Client, endpoint: Str, res: Resource, clock: Clock, rand: Rand) -> Exporter
fn grpc_exporter(client: http.Client, endpoint: Str, res: Resource, clock: Clock, rand: Rand) -> Exporter
fn (e: Exporter) with_headers(h: Map[Str, Str]) -> Exporter
fn (e: Exporter) with_backoff(b: backoff.Backoff) -> Exporter
fn (e: Exporter) with_encoding(enc: Encoding) -> Exporter
fn (e: Exporter) with_compression(c: Compression) -> Exporter
fn (e: Exporter) with_max_request_size(n: Int) -> Exporter      // 0 or less: no limit
fn (e: Exporter) with_max_response_size(n: Int) -> Exporter     // 0 or less: keeps the limit, as Go
fn (e: Exporter) send_traces(spans: List[trace.Span]) -> () ! ExportErr uses net.dial, clock, rand
fn (e: Exporter) send_metrics(reg: metrics.Registry, start_ms: Int) -> () ! ExportErr uses net.dial, clock, rand
fn (e: Exporter) send_logs(records: List[log.Record]) -> () ! ExportErr uses net.dial, clock, rand
```

`Exporter` posts `{endpoint}/v1/traces`, `/v1/metrics` and `/v1/logs` as `application/x-protobuf` over OTLP/HTTP. 429, 502, 503 and 504 (and a
transport failure) are retried on the schedule of `backoff`, waiting at least the `Retry-After` the collector asks for (seconds or an HTTP date);
any other non 2xx status is `Rejected` and not retried, as the OTLP specification says; retries that run out are `GaveUp`.
`send_traces` of an empty list sends nothing. Traces go as protobuf or, with `Encoding.Json`, as OTLP's JSON mapping
(`application/json`, `encode_traces_json`, byte for byte as OpenTelemetry Go's otlptracehttp writes it); metrics are always
protobuf. `Compression.Gzip` gzips the body (`Content-Encoding: gzip`). A body over `max_request` bytes before compression is
`RequestTooLarge` and is not sent; a response over `max_response` is `ResponseTooLarge`. A 2xx answer whose Content-Type is
protobuf or JSON is read as the collector's response: a partial success (rejected items or a message) is `Partial`, never
retried, displayed as Go writes it (`OTLP partial success: MSG (N spans rejected)`).

`grpc_exporter` sends the same protobuf requests over OTLP/gRPC (std/grpc, h2c or TLS by the endpoint's scheme): unary calls to
`/opentelemetry.proto.collector.trace.v1.TraceService/Export`, `.../metrics.v1.MetricsService/Export` and `.../logs.v1.LogsService/Export`, the headers as lower case
metadata, `Compression.Gzip` as grpc's gzip. As otlptracegrpc, Canceled, DeadlineExceeded, Aborted, OutOfRange, Unavailable and
DataLoss are retried on `backoff`, ResourceExhausted only when the status carries a `google.rpc.RetryInfo` (waiting at least its delay);
any other status, or the last retried one, is `Grpc(status, tries)`, displayed as grpc-go's `rpc error: code = C desc = M` (after
`export gave up after N tries: ` when it was retried). The encoding is always protobuf.

`encode_traces`: one ResourceSpans and one ScopeSpans. A span's trace id is its request id when that is 32 hex digits,
else the first 16 bytes of the SHA-256 of the id; the `request` span of an id is a server span (the id's root), its other
spans are internal spans whose parent is that root; span ids are the first 8 bytes of a SHA-256 of the span's request id,
name and start, so a retried export names the same spans. A `request` span's status becomes the attribute
`http.response.status_code` and the span status (500 and above is an error).

`encode_metrics`: a counter is a monotonic cumulative Sum, a gauge a Gauge, a histogram a cumulative Histogram (bucket
counts per bucket, with the explicit bounds), a summary a Summary with its count and sum; labels are string attributes.

`encode_logs`: one ResourceLogs, a ScopeLogs per module in order of first appearance (the main module's records, `module`
empty, under the Resource's scope and version; another module's under its path and the version after `@`), each record as
OpenTelemetry Go's otelslog bridge and otlploghttp write a log/slog record (checked byte for byte against them): the time
as both time and observed time, severity number DEBUG 5, INFO 9, WARN 13, ERROR 17 with the level's name as text, the
message as a string body, and `values` as attributes in order (strings, Ints, Floats and Bools as themselves, a UInt past
Int's range as a double, a Duration as its nanoseconds, a Time as its Unix nanoseconds, `Any` as its text, a Group as a
key-value list, a Group with an empty key inlined). A record with no `values` has its `fields` as string attributes.
`send_logs` of an empty list sends nothing; a partial success reads `(N logs rejected)`.

## 70. std/protoparse

A parser for `.proto` files and a generator of `derive Proto` structs, for `xo proto gen` (decision 0530). Pure.

```xo
struct ParseErr { line: Int, col: Int, msg: Str }              // 1 based; displays as `line:col: msg`
fn tokens(src: Str) -> List[Token] ! ParseErr
fn lex(src: Str) -> Lexed ! ParseErr                           // tokens, comments, and the end's position
fn parse(src: Str) -> File ! ParseErr
fn parse_report(src: Str) -> ParseReport ! ParseErr             // every check's error, by protocompile stage; a syntax error still Err
fn gen(f: File) -> Str ! ParseErr
fn gen_set(files: List[(Str, File)]) -> List[Str] ! ParseErr   // (import path, File) each; one source per file
fn aggregate_pairs(v: Bytes) -> List[(Str, Bytes)]             // an aggregate option value's (key, value) pairs
fn aggregate_items(v: Bytes) -> List[(Str, Bytes)]             // the pairs and a (`KEY{`, b"") where each message starts
// File { syntax, package, imports, messages: List[Message], enums: List[Enum], services: List[Service], options,
//        public_imports: List[Str], weak_imports: List[Str], extends: List[Extend], edition }
// Message { name, fields: List[Field], oneofs: List[Str], nested: List[Message], enums: List[Enum], options,
//           reserved: List[(Int, Int)], reserved_names, extensions: List[(Int, Int)], extension_options, map_at, extends }
// Field { name, num, typ, key, repeated, optional, required, oneof, group, default_value, json_name, options }
// Enum { name, values: List[EnumValue], options, reserved, reserved_names }   EnumValue { name, num, options }
// Service { name, rpcs, options }   Rpc { name, req, resp, client_stream, server_stream, options, body }
// Extend { extendee, fields: List[Field] }   options: List[(Str, Bytes)], (name, value as written)
// option_kinds: List[LitKind] beside each options list (and extension_option_kinds, oneof_option_kinds on
// Message): how each value was written, enum LitKind { Ident, Str, Number, Aggregate } (task #1544)
// Field.default_value: Bytes (a string literal's bytes)
// Token { kind, text, raw: Bytes, line, col, pcol, pend }   Lexed { tokens, comments: List[Comment], eof_line, eof_col }
// Comment { text, line, col, end_line, end_col, nl, tok, trailing }
```

`lex` keeps what source info needs: each token's protoc columns (`pcol` and `pend`, 0 based, the byte after the
token for `pend`; a tab moves to the next multiple of 8, any other byte one column), and each comment (its text as
written, a line comment without its newline and `nl` when one ended it) with the token it belongs to, `tok` (the
token count for the end of the file): protocompile's lexer gives the first comment after a token to that token as
its trailing comment when it starts on that token's line, the next token (the end of the file counts as on the next
line) is on a later line, and it is a line comment, one of several, or a block comment ending before the next
token's line; the rest lead the next token. A oneof's options are kept in `Message.oneof_options`.

The lexer reads protoc's string escapes (`\n \t \r \a \b \f \v \\ \' \" \?`, 1 to 3 octal digits, `\x` and 1 or 2 hex
digits, `\u` and 4 or `\U` and 8 hex digits as UTF-8). Option values and a field's `default_value` are `Bytes`, a string
literal's bytes as its escapes give them (`"\377"` is the byte 0xFF, as protoc keeps it; adjacent literals are joined
before anything reads them as text); a string token's `text` holds them as UTF-8 with U+FFFD for each byte that is not,
and its `raw` the bytes and a number starting with a dot (`.5`). A type name's parts may be apart (`foo . Bar`, `.google.` and
a comment or a line before `protobuf`), as protoc reads them; so may a package's. An aggregate option value keeps a
bracketed key (an extension, `[pkg.ext]`, or an Any's type URL) whole, a list's elements (`n: [1, 2]`,
`r: [{ ... }, { ... }]`) each under the key, and a `< ... >` message as a `{ ... }` one. A group in an `extend` block
has its message among the messages of the scope the block is in (the file's or the message's), where the block is.

- The lexer reads identifiers (dots inside), integers (a `0x` prefix is lexed), floats, string literals (escapes decoded)
  and single symbol characters; `//` and `/* */` comments are dropped.
- `parse` reads proto3 and proto2: `package`, `import`, messages with fields, `repeated`, `optional`, `map<K, V>`,
  `oneof`, nested messages and enums, top level enums, `service` with `rpc` and `stream`, and `extend` blocks.
  Options are kept as (name, value) pairs on the file, messages, fields, enums, values, services and rpcs (a name's
  tokens joined, `(my.ext).x`; a string value unquoted; an aggregate `{ key: value ... }` as pairs `aggregate_pairs`
  reads, a nested message's keys joined with a dot (`limits.min`)), with a field's `default` and
  `json_name` in their own fields; `reserved` ranges and names and `extensions` ranges with their options are kept
  (end included, `max` the largest number), and where each map field sits among the nested messages (`map_at`).
  In a proto2 file every field outside a oneof needs a label (`required`, `optional` or `repeated`, else an error),
  except a `map`, and `required` and `group` are accepted: a group is a nested message plus a field of that type
  named in lower case (`group`). A proto3 file rejects `required` and `group`. An editions file (`edition = "2023"` or
  `"2024"`; `syntax` is then `editions` and `edition` the year) rejects `optional`, `required`, `group` and string
  reserved names (its reserved names are identifiers); its `features.NAME` options are kept as options. As
  protoc (protocompile's validate.go texts), `parse` rejects an enum whose values share a number without
  `option allow_alias = true` and one with it whose values do not, overlapping `reserved` ranges in a message or
  enum, overlapping `extensions` ranges or one overlapping a `reserved` range (the error at the later range in
  start order), and an option name followed by another name (`[import json_name = "x"]`: `compact option must
  have a value`). A file with no `syntax` statement is proto2, as protoc reads it, and a syntax other than
  proto2 or proto3 is an error. Option names and values follow protoc's grammar (an identifier or a
  parenthesized full name, joined by `.`; a value is a constant or an aggregate), a map key is an integer,
  bool or string type, a field number has no sign, a group's name starts with a capital letter, and digits
  run into letters (`31reserved`) are no number; syntax errors read as protocompile's (`syntax error:
  unexpected '='`, `unexpected identifier, expecting '='`). `gen` maps
  `required` to a plain field and proto2 `optional` to an Option, a proto3 singular message field to an Option
  (it has presence: unset is `None` and is not written, where a plain struct field wrote an empty message; task
  #869), a map to a `Map` whose tag keeps the encodings (`map<sint64, fixed32>` is
  `proto "N,fixed,keyzigzag": Map[Int, UInt32]`: `zigzag` and `fixed` are the value's, `keyzigzag` and
  `keyfixed` the key's), a field or oneof named with an Xo keyword to that
  name and an underscore with the .proto name kept in the tag (`string type = 1` is
  `type_ proto "1,name=type": Str`; more underscores while another field has the name; task #883), and in an editions file a singular field to an
  Option unless its `features.field_presence` (the field's, else the file's; EXPLICIT by default) is IMPLICIT or
  LEGACY_REQUIRED; a repeated number, Bool or enum is written `proto "N,unpacked"` in a proto2 file unless
  `[packed = true]`, in proto3 with `[packed = false]`, and in an editions file when its repeated_field_encoding is
  EXPANDED, so the field's bytes are protoc's. A group, and an editions field with `features.message_encoding =
  DELIMITED`, is an error in `gen`: derive Proto writes a message length prefixed, not with group tags.
- `gen` writes Xo source: a nested type `Inner` of `Outer` is `OuterInner`, a message or enum whose name
  starts with a lowercase letter takes its parts in UpperCamel (`lower_case` is `LowerCase`, `type` is `Type`;
  task #883), a oneof is an enum held in an optional
  field marked `proto "oneof"`, an enum is an open `Int` enum with a catch-all variant. Types and fields are `pub`,
  and the output has no `use` line (`derive Proto` needs none) unless the file has a service.
- `gen_set` writes a service `S` of package `p` as typed gRPC stubs over std/grpc (decision 0706; protoc-gen-go-grpc's
  output), and the file then starts `use std/grpc` and `use std/protobuf`: a constant `S_M` (snake case, upper) with
  each rpc's full method name `/p.S/M`; `SClient` (`new_s_client(c: grpc.Client)`) with a method per rpc, snake case:
  unary `m(req, metadata = {}, timeout = None) -> Resp ! grpc.Status`, server streaming `m(req, f: fn(Resp) -> Bool)`
  (f returns false to stop), client streaming `m(reqs: List[Req]) -> Resp`, bidirectional `m(f: fn(SMStream) -> R !
  grpc.Status) -> R` with `send`, `close_send` and `recv` on the typed stream; and `handle_s_m(var srv: grpc.Server,
  f)` per rpc, f typed as `fn(grpc.Call, Req) -> Resp`, `fn(grpc.Call, Req, SMSend)`, `fn(grpc.Call, SMRecv) -> Resp`
  or `fn(grpc.Call, SMRecv, SMSend)`. A message that does not decode is `Internal` with grpc-go's texts ("grpc:
  failed to unmarshal the received message: ..." on the client, "grpc: error unmarshalling request: ..." on the
  server). The stubs call only `Client.unary` and `call` and `Server.unary` and `stream`, so a client's interceptors,
  credentials and retries apply to them.
- `gen_set` generates files that import one another (`xo proto gen` passes every file it is given): a type resolves
  in the file's own package scopes, then in the files it imports (matched by path, or a path ending in `/` and the
  import) and their `import public` files. A field typed by an enum of another file of the set is taken as
  `derive Proto` takes it (decision 0683 item 4); a well-known type of google/protobuf is std/protowkt's
  (`google.protobuf.Timestamp` is `protowkt.Timestamp`, and the source starts `use std/protowkt`, the one use line
  gen writes); any other type outside the set is an error.

## 71. std/htmltok

The HTML5 tokenizer of golang.org/x/net/html (decision 0548; token.go and the unescape of escape.go, BSD license): a text
in memory becomes a stream of tokens with Go's rules for raw text elements, comments, doctypes, attributes, entities
and the buffer limit. The tree builder is std/htmlparse (section 88). The token streams are checked against x/net v0.62.0's Tokenizer
(testdata/corpus/htmltok: curated and seeded random inputs in plain, AllowCDATA and fragment modes, and with buffer
limits). The entity tables are shared with std/html through `std/htmlent` (`entity_of(name)` and `entity2_of(name)`, "" for none;
internal, use std/html for escaping).

```xo
enum TokenType { Error, Text, StartTag, EndTag, SelfClosingTag, Comment, Doctype }
struct Attribute { key: Str, val: Str }
struct Token { typ: TokenType, data: Str, attrs: List[Attribute] }
struct Tokenizer {}
fn tokenizer(text: Str) -> Tokenizer
fn tokenizer_fragment(text: Str, context_tag: Str) -> Tokenizer
fn (var z: Tokenizer) next() -> TokenType
fn (var z: Tokenizer) token() -> Token
fn (z: Tokenizer) raw() -> Str
fn (z: Tokenizer) err() -> Str?
fn (var z: Tokenizer) allow_cdata(allow: Bool)
fn (var z: Tokenizer) next_is_not_raw_text()
fn (var z: Tokenizer) set_max_buf(n: Int)
fn (z: Tokenizer) buffered() -> Str
fn (var z: Tokenizer) text() -> Str?                    // Text: a text, comment or doctype's, taken
fn (var z: Tokenizer) tag_name() -> (Str, Bool)         // TagName: the name, taken; whether attributes follow
fn (var z: Tokenizer) tag_attr() -> (Str, Str, Bool)    // TagAttr: the next attribute; whether more follow
fn (t: TokenType) display() -> Str                      // TokenType.String
fn (t: Token) display() -> Str                          // Token.String: the token as escaped HTML
fn escape_string(s: Str) -> Str                         // EscapeString: & ' < > " and CR
fn unescape_string(s: Str) -> Str                       // UnescapeString
```

`text`, `tag_name` and `tag_attr` are Go's fast accessors (decision 0548, 2026-11-16): each takes what it returns, so
a second `text` or `tag_name` gives "" (and `token` after them, or a second `token`, gives a token without its data),
as Go's do. Checked against x/net v0.62.0 on 596 token streams (corpus table API).

`next` is Go's Next: the type of the next token, `Error` at the end (`err` is `EOF`) or past the limit set by
`set_max_buf` (`max buffer exceeded`). `token` is Go's Token and consumes the token's data, so call it once per `next`:
a tag's `data` is its lower cased name (NUL as U+FFFD), a text, comment or doctype's is unescaped with newlines
converted; `attrs` keep the order, lower case the keys, unescape the values (a legacy reference without its semicolon
stays literal in a value when an `=` or a letter follows, as the HTML5 attribute rule says) and drop empty and duplicate
keys. `raw` is the unmodified text of the current token: the raw texts partition the input up to the Error token.
`script`, `style`, `textarea`, `title`, `iframe`, `noembed`, `noframes`, `noscript`, `plaintext` and `xmp` make the next
token raw text (RCDATA for `textarea` and `title`: entities are still read); `next_is_not_raw_text` and
`allow_cdata` are the caller's tools for foreign content, as in Go. Differences from Go: the input is a `Str` (valid
UTF-8, held in memory) rather than an `io.Reader`, so there is no read error, and `tag_name`, `tag_attr` and `text`
(the allocation free accessors) are not offered: `token` is the one accessor.

## 72. std/protodesc

The descriptors of protobuf's `google/protobuf/descriptor.proto` as Xo values (decision 0546 item 1): `FileDesc` with
`MessageDesc`, `FieldDesc`, `EnumDesc`, `EnumValueDesc`, `ServiceDesc`, `MethodDesc`, `OneofDesc` and the range types, the
`LABEL_*` and `TYPE_*` constants, and a hand written wire codec over std/protobuf (derive Proto does not expand in std,
decision 0549, which converts this module to generated code). Options messages are kept as their wire bytes and unknown
fields of a `FieldDesc` as theirs, so a descriptor made by protoc or protobuf-go decodes and encodes back to the same
bytes (checked on descriptor.proto, the well known types and grpc-go's health, reflection and test files: testdata/corpus/
protodesc, byte for byte against protobuf-go).

std/protodesc.xo, std/protowkt.xo and std/protojson.xo are merged modules (decision 0588, every backend runs their Xo);
their wire reader and writers are the internal module `std/protowire` (not for programs: use std/protobuf).

```xo
fn encode(f: FileDesc) -> Bytes
fn decode(data: Bytes) -> FileDesc ! protobuf.ProtoErr
fn build(f: protoparse.File, name: Str, deps: List[FileDesc] = []) -> FileDesc ! protoparse.ParseErr
fn build_report(src: Str, name: Str, deps: List[FileDesc] = []) -> Report    // Report{desc: FileDesc?, errors, warnings}
fn build_with_source_info(src: Str, name: Str, deps: List[FileDesc] = [], extra_comments: Bool = false, extra_option_locations: Bool = false) -> FileDesc ! protoparse.ParseErr
```

`build_report` is protocompile's Compiler with a Reporter that keeps going (decision #933): it reports every error
of the first stage that has any (the parser's checks; then linking: imports, names, types; then option
interpretation; then the linker's last checks: packed, JSON name conflicts, an open enum's first value, an
extension's number), and with no error before the last stage, its warnings: an unused import, a deprecated custom feature or feature value (`feature_support`), and the JSON name
conflicts proto2 allows (default names, and an enum value's camel-case name with the enum's prefix removed). A
syntax error is the only error. `desc` is the descriptor when there is no error. `parse` and `build` stay strict
and as protodesc.NewFile: a proto3 default JSON name conflict is `build_report`'s error only.

`encode` writes fields in field number order, the order protobuf-go's Deterministic marshaling uses; a proto2 file has an
empty `syntax`. Unknown fields other than a `FieldDesc`'s are dropped.

`build` is protoc's descriptor of a file std/protoparse parsed (`--descriptor_set_out`, no source info), `name` its
path as imported and `deps` the descriptors of the files it imports and theirs: type names resolved by protobuf's
scoping (`.a.B` absolute, else the innermost scope outward), a map field's `NameEntry` message (key 1, value 2,
`map_entry`) among the nested messages where the field is, a proto3 `optional` field's synthetic oneof `_name` after
the declared ones, `json_name` (protoc's lowerCamelCase unless given), groups, defaults, `extend` blocks,
reserved and extension ranges, and the options descriptor.proto defines (file, message, field, enum, value, service
and method; `edition_defaults` and `feature_support` aggregates). A custom option, `(ext)` or `(ext).a.b` naming an
extension of the options message in the file or an import, is written as protoc writes it: after the known options in
extension number order, a message extension set by an aggregate or several options as one message with its fields in
number order, a repeated one in written order. An option no extension resolves and source retention options are left
out, and an rpc with a `{ }` body gets an empty options message, as protoc's. An
unknown type is an error at line 0. An editions file's descriptor has syntax `editions`, its edition's number
(EDITION_2023 is 1000) and each `features.NAME` option in a FeatureSet at its options' features field.
Custom options on oneofs and extension ranges are written too, each option of a repeated message extension as one
element (and each `{ ... }` of a repeated message field in a value), a bracketed key as the extension it names, and a
map field's entry with its key and value also when not set. A number default is written as protoc writes it: an
integer in decimal (`0x10` is `16`), a double with 15 significant digits (17 when 15 do not give it back) and a float
with 6 (9), `inf` and `nan` as such; a bytes default C escaped (`\n \r \t \" \' \\`, other bytes outside printable
ASCII as 3 octal digits). A field's `json_name` is always written, also when empty (`json_name_set`, kept by `decode`). A `proto3_optional`
that `decode` read as false is written back (`proto3_optional_set`), as protobuf-go does.
Checked byte for byte against protoc 36.2 on 51 files: the protoparse corpus files protoc compiles, descriptor.proto
and the well known types they import, and proto2, proto3 and edition 2023 feature files
(scripts/protocdesc writes those cases into std/protodesc_test.xo; it needs protoc, so it runs by hand).

`build_with_source_info` parses `src` and builds it as `build`, with `source_code_info` set as protoc writes it with
`--include_source_info` (protocompile's SourceInfoStandard): a location for the file and for each declaration and
its parts in source order (a field's label, type or type name, name, number and options; a message's, enum's,
oneof's, service's and method's name; values, ranges, reserved names, imports, the package and each option, a
field's `default` as its value and `json_name` as the option then its value), each with the path of descriptor
fields and indexes that reaches it and its span (0 based line and columns, 3 numbers on one line, else 4), and the
declarations' leading, trailing and leading detached comments (a block's trailing comment is the one after its `{`;
a comment group goes to one location only). Checked byte for byte against protoc 36.2 on the 47 files of those
cases outside google/protobuf, two of them written for comment placement, groups, extend blocks, oneof options,
ranges and streams. `extra_comments` is protocompile's SourceInfoExtraComments: every location but the file, an
option statement and a group's field, label and name takes the comments around it (a comment on the line of a closing
`}`, `]`, `)`, `,` or `;` goes to the token before it). `extra_option_locations` is SourceInfoExtraOptionLocations: a
location for each field an option's message literal sets (its path the option's, then the field's number and, when
repeated, its index among the element's options), each element of a list instead of the list's field, and so on into
nested literals; descriptor.proto's own option messages (features, feature_support, edition_defaults, declaration)
resolve without importing it. Both checked byte for byte against protocompile v0.14.1 (its internal/testdata files
and the protoc cases agree apart from where protocompile departs from protoc in the standard mode).

## 73. std/protowkt

The well known types of `google/protobuf/*.proto` as Xo values (decision 0546 item 2):
`Timestamp`, `Duration`, `Empty`, `FieldMask`, `Any`, the wrappers `DoubleValue`, `FloatValue`, `Int64Value`,
`UInt64Value`, `Int32Value`, `UInt32Value`, `BoolValue`, `StringValue`, `BytesValue`, and `Struct`, `Value`, `ListValue`
(`Value` is an enum: `Unset`, `Null`, `Number`, `Text`, `Flag`, `Object`, `Array`). Each type has
`encode_NAME(m) -> Bytes` and `decode_NAME(b) -> NAME ! protobuf.ProtoErr` (`encode_timestamp`, `decode_field_mask`,
`encode_value`, ...). Encoding is proto3: a zero scalar is not written, a `Value`'s member is, and a `Struct`'s entries
are written in key order (protobuf-go's Deterministic marshaling); decoding keeps the last value of a field and skips
unknown ones, except `Empty`, whose `unknown` field keeps them and writes them back as protobuf-go does. Field types
are protobuf-go's: `Timestamp.nanos`, `Duration.nanos` and `Int32Value.value` are `Int32`, `UInt32Value.value` is
`UInt32`, so a wider varint keeps its low 32 bits. Every type but `Struct`, `Value` and `ListValue` derives `Proto`
(decision 0549: `derive` expands in std modules too), so `protobuf.marshal` and `protobuf.unmarshal` read and write them
as `encode_NAME` and `decode_NAME` do; `Value` is a oneof enum holding `Struct` and `ListValue`, and those three keep
codecs written by hand, with the functions `derive Proto` generates for a message written by hand too (task #869), so a
`derive Proto` struct holds them as fields (alone, in an Option or a List, as a map's value, in a oneof), which is what
`xo proto gen` writes for `google.protobuf.Struct`, `Value` and `ListValue`; `protobuf.marshal` itself does not take the
three (they do not implement `Proto`: use `encode_NAME`). Their readers stop at the recursion limit (`ProtoErr.Recursion`
past 10000 messages, or `UnmarshalOptions.recursion_limit` under a struct) and merge as protobuf-go does. Checked against protobuf-go's types marshaled for fixed and seeded random values and against
wire it never writes (wide 32 bit varints, `Empty` with unknown fields) (testdata/corpus/protowkt, byte for byte, and
the decoded values).

The helpers of protobuf-go's `types/known` packages (task #102):

```xo
struct WktErr { msg: Str }                   // displays as "proto: " + msg, protobuf-go's error text
fn timestamp_of(t: Time) -> Timestamp        // timestamppb.New (Now: timestamp_of(clock.now()))
fn (ts: Timestamp) as_time() -> Time?        // AsTime; None outside Time's range (1677 to 2262)
fn (ts: Timestamp) is_valid() -> Bool
fn (ts: Timestamp) check_valid() -> () ! WktErr     // seconds in 0001-01-01..9999-12-31, nanos in 0..1e9
fn duration_from_nanos(ns: Int) -> Duration  // durationpb.New of d.nanos() (this Duration hides the prelude's)
fn (dp: Duration) as_nanos() -> Int          // AsDuration, saturating at Int.min or Int.max
fn (dp: Duration) is_valid() -> Bool
fn (dp: Duration) check_valid() -> () ! WktErr      // at most 10000 years, nanos within a second and with the seconds' sign
fn pack_any(full_name: Str, value: Bytes) -> Any    // anypb.New of protobuf.marshal(m): "type.googleapis.com/" + full_name
fn (a: Any) unpack(full_name: Str) -> Bytes ! WktErr  // UnmarshalTo's type check; then protobuf.unmarshal[T]
fn (a: Any) message_is(full_name: Str) -> Bool
fn (a: Any) message_name() -> Str            // "" when the URL's last segment is not a full name
fn (fm: FieldMask) normalize() -> FieldMask
fn union_masks(masks: List[FieldMask]) -> FieldMask
fn intersect_masks(masks: List[FieldMask]) -> FieldMask
fn new_mask(files: List[protodesc.FileDesc], name: Str, paths: List[Str]) -> FieldMask ! WktErr  // fieldmaskpb.New
fn (var fm: FieldMask) append(files: List[protodesc.FileDesc], name: Str, paths: List[Str]) -> () ! WktErr  // the paths before the first invalid one
fn (fm: FieldMask) is_valid(files: List[protodesc.FileDesc], name: Str) -> Bool
fn new_field_mask(md: protobuf.MessageDesc, paths: List[Str]) -> FieldMask ! WktErr  // New, by protobuf.descriptor[T]()
fn (var fm: FieldMask) append_paths(md: protobuf.MessageDesc, paths: List[Str]) -> () ! WktErr
fn (fm: FieldMask) is_valid_for(md: protobuf.MessageDesc) -> Bool
fn value_from_json(v: json.Value) -> Value ! WktErr   // structpb.NewValue; an Int becomes its Float
fn struct_from_json(v: json.Value) -> Struct ! WktErr // NewStruct, of an object
fn list_from_json(items: List[json.Value]) -> ListValue ! WktErr
fn (v: Value) to_json() -> json.Value        // AsInterface; also Struct.to_json (AsMap, keys sorted), ListValue.to_json (AsSlice)
```

A derive Proto type has no descriptor, so `pack_any`, `unpack` and `message_is` take the message's full name
(`pkg.Msg`). A field mask's paths are checked against a message of std/protodesc files instead (fieldmaskpb's `New`,
`IsValid` and `Append`, by the message's full name): each segment a field of the message before it, a repeated or map
field only last, a group named by its message's name; `new_mask` returns the error alone, where Go's New also returns
the paths before the invalid one. `new_field_mask`, `append_paths` and `is_valid_for` check the same rules against a
derive Proto type's descriptor (`protowkt.new_field_mask(protobuf.descriptor[Outer](), ["inner.a"])`, decision 0683;
a field by its .proto name, a oneof by its members' names).
Error texts are protobuf-go's, with a message written as `field:value` pairs one space apart (prototext puts one or two
at random). The wrappers' constructors are struct literals (`DoubleValue{value: v}`). Checked with protobuf-go's own
tests for these helpers (std/protowkt_test.xo).

## 74. std/protojson

Protocol Buffers' canonical JSON mapping (decision 0546 item 2) as protobuf-go's `encoding/protojson`, driven by descriptors
(std/protodesc) instead of generated code: a message is converted between its wire bytes and compact JSON text.

```xo
struct JsonErr { text: Str }
struct Opts { proto_names: Bool = false, emit_defaults: Bool = false, enum_numbers: Bool = false, discard_unknown: Bool = false,
              multiline: Bool = false, indent: Str = "" }
fn registry(files: List[protodesc.FileDesc]) -> Registry
fn registry_from_set(set: Bytes) -> Registry ! protobuf.ProtoErr
fn marshal(r: Registry, name: Str, wire: Bytes, o: Opts = Opts{}) -> Str ! JsonErr
fn unmarshal(r: Registry, name: Str, json: Str, o: Opts = Opts{}) -> Bytes ! JsonErr
```

`multiline` (or a non-empty `indent`, two spaces by default; spaces and tabs only) lays the output out as Go's Multiline
and Indent do, without the random second space Go adds after a name. `marshal` writes fields in descriptor order with lowerCamelCase `json_name`s (`proto_names` writes the proto names), 64 bit
integers as strings, bytes as standard base64, enums by name (`enum_numbers` writes numbers), `NaN` and `Infinity` as
strings, maps with sorted keys, only the set member of a oneof, and nothing for an unset or default field unless
`emit_defaults` (implicit presence scalars, `[]` and `{}`). `Timestamp` and `Duration` are strings, `FieldMask` one
comma separated string, `Struct`, `Value` and `ListValue` plain JSON, the wrappers their value, `Any` its message with a
leading `@type` (the type must be in the registry). `unmarshal` accepts both names, numbers or strings for integers (integer
valued forms such as `1e2` and `1.0`), base64 with or without padding in the standard or URL alphabet, enum names or
numbers, rejects unknown fields (skipped with `discard_unknown`), duplicate fields and a second member of a oneof, treats
`null` as unset (except for `Value` and `NullValue`), and writes the wire fields in protobuf-go's order (fields by number,
then oneofs), maps in key order. A proto2 `required` field that is missing (or `null`) is an error in both directions, at any depth, as
protobuf-go's protojson reports it (a message of an `Any` too). Checked against protobuf-go's `protojson` (testdata/corpus/protojson).

Proto2 extensions (protobuf-go's extension types in its resolver): the registry holds every extension its files declare
(at file scope or inside a message; `Registry.exts` by full name). `marshal` writes the extensions set on the wire after
the fields as `"[full.name]"`, sorted by full name; `unmarshal` reads such a key as that extension, an error when the
message cannot be extended by it ("message M cannot be extended by X") and an unknown field when no file declares it,
and writes extensions before the fields, by number, as protobuf-go does. std/prototext does the same with `[full.name]`
names (spaces and comments allowed inside the brackets).

### 74.1 std/prototext

Protocol Buffers' text format as protobuf-go's `encoding/prototext` (decision 0683 item 2), driven by the same
descriptors as std/protojson: a message is its wire bytes and its full name in a `protojson.Registry`; a derive Proto
value goes in as `protobuf.marshal(v)`.

```xo
struct TextErr { text: Str }
struct Opts { multiline: Bool = false, indent: Str = "", emit_ascii: Bool = false, allow_partial: Bool = false,
              emit_unknown: Bool = false }
fn marshal(r: protojson.Registry, name: Str, wire: Bytes, o: Opts = Opts{}) -> Str ! TextErr
fn format(r: protojson.Registry, name: Str, wire: Bytes) -> Str
struct UnmarshalOpts { allow_partial: Bool = false, discard_unknown: Bool = false, recursion_limit: Int = 0 }
fn unmarshal(r: protojson.Registry, name: Str, text: Str, o: UnmarshalOpts = UnmarshalOpts{}) -> Bytes ! TextErr
fn unmarshal_bytes(r: protojson.Registry, name: Str, text: Bytes, o: UnmarshalOpts = UnmarshalOpts{}) -> Bytes ! TextErr
```

`marshal` writes the populated fields in declaration order as `name:value` (`name:{...}` for a message), one `name:`
per element of a repeated field, map entries as `name:{key:K value:V}` in key order, enums by name (a number it does
not name as the number), floats as Go's `%g` with `nan`, `inf` and `-inf`, strings and bytes quoted with Go's escapes
(`\xNN` for a byte of invalid UTF-8, `\uNNNN` for U+0080 to U+009F and with `emit_ascii` for every rune past ASCII),
a group by its message's name, and an `Any` whose type the registry has as `[type URL]:{...}`. A field on the wire
twice is read as Go's Unmarshal reads it (the last scalar, merged messages, appended lists), and a closed enum's
unnamed value stays the field's value, as protobuf-go's dynamicpb keeps it. `emit_unknown` writes the fields the
descriptor does not know by number (varints as numbers, fixed fields as `0x` hex, bytes quoted, groups in braces).
Compact output puts one space between fields; `multiline` (or a non-empty `indent`) one field a line, with `name: value`
and a final newline. Go puts one or two spaces at random (detrand) so nobody compares its output byte for byte; this
writes one. A missing proto2 `required` field is an error unless `allow_partial`; a proto3 or editions string that is
not UTF-8 is an error (`format` writes it). `format` is Go's Format: multiline, unknown fields, partial, and
`"<invalid>"` for wire bytes the registry's message cannot hold. Checked against protobuf-go's `prototext`
(testdata/corpus/prototext).

`unmarshal` is Go's `prototext.Unmarshal`: it reads the text of message `name` and returns the wire bytes Go's
deterministic `proto.Marshal` writes for the message Unmarshal fills (fields by number with oneof members after
the rest, repeated scalars packed where the field is, map entries in key order with key and value, a proto3 or
implicit zero scalar left out). It takes what Go's reader takes: `name: value` (the colon optional before a message),
`{...}` or `<...>`, lists `[a, b]` and repeated names, `,` or `;` between fields, `#` comments, decimal, `0x` hex and
`0` octal integers, floats with an `f` suffix and `inf`, `-inf`, `nan` (any case), `t`, `True`, `0` and `1` as bools,
enums by name or number, adjacent strings joined, C and Unicode escapes (surrogate pairs joined), a group by its
message's name, an `Any` as `type_url`/`value` or `[host/pkg.Msg] {...}`. Errors are Go's texts with the same line and
column (`proto: syntax error (line 1:9): ...`, `proto: (line 1:5): unknown field: x`, `proto: unexpected EOF`, `proto:
required field pkg.Msg.f not set` unless `allow_partial`). `discard_unknown` skips unknown fields' values;
`recursion_limit` (default 10,000) caps message nesting. Extension fields (`[pkg.ext]` outside an `Any`) are unknown
fields, as std/protojson has no extensions. `unmarshal_bytes` reads text that need not be UTF-8 (Go's `[]byte`).

## 75. std/image

Go's `image` and `image/color` conversions in one module (decision 0578 step 1): the image type std/png and std/jpeg decode to
and encode (step 6), `Rect`, `Color`, `Image`, and the integer color conversions Go computes, bit for bit.

```xo
struct Rect { x0: Int, y0: Int, x1: Int, y1: Int }
struct Color { r: Int, g: Int, b: Int, a: Int }       // 16 bit channels, alpha premultiplied (Go's RGBA())
enum Model { Gray, Gray16, Paletted, RGBA, NRGBA, RGBA64, NRGBA64, CMYK, YCbCr }
struct Image { width: Int, height: Int, model: Model, pix: Bytes, stride: Int = 0, palette: List[Int] = [], min_x: Int = 0, min_y: Int = 0,
               y: Bytes = b"", cb: Bytes = b"", cr: Bytes = b"", y_stride: Int = 0, c_stride: Int = 0, subsample: Subsample = S444 }
enum Subsample { S444, S440, S422, S420, S411, S410 } derive Eq, Display  // Go's YCbCrSubsampleRatio
fn blank(width: Int, height: Int, model: Model) -> Image   // zeroed tight pixels; size 0 is empty; faults for a negative or overflowing size or YCbCr
fn (m: Model) bytes_per_pixel() -> Int           // 1 Gray, Paletted; 2 Gray16; 4 RGBA, NRGBA, CMYK; 8 RGBA64, NRGBA64; 0 YCbCr
fn (im: Image) chroma_width() -> Int             // a YCbCr chroma plane's width (the width for other models)
fn (im: Image) chroma_height() -> Int
fn (c: Color) gray() -> Int                      // color.GrayModel: (19595 r + 38470 g + 7471 b + 1<<15) >> 24
fn (c: Color) gray16() -> Int                    // color.Gray16Model: the same sum >> 16
fn (c: Color) nrgba() -> Int                     // color.NRGBAModel as 0xRRGGBBAA
fn from_nrgba(v: Int) -> Color                   // color.NRGBA.RGBA()
fn (im: Image) at(x: Int, y: Int) -> Color  // Go's At(x, y).RGBA(); outside the image Go's zero values
fn (im: Image) nrgba_at(x: Int, y: Int) -> Int  // Go's NRGBAModel.Convert(At(x, y)) as 0xRRGGBBAA: NRGBA pixels and palette entries exactly
fn web_safe() -> List[Int]                        // palette.WebSafe as 0xRRGGBBAA
fn plan9() -> List[Int]                           // palette.Plan9 as 0xRRGGBBAA
fn (var im: Image) set(x: Int, y: Int, c: Color)  // Go's Set: the model's conversion of c; outside the image is ignored; linear in the image (Bytes is immutable): draw many pixels on a Canvas
fn (im: Image) canvas() -> Canvas              // task #1743: a copy of the pixels to draw on in place
fn ([var] cv: Canvas) set(x: Int, y: Int, c: Color)  // Image.set, in place: constant time
fn (cv: Canvas) at(x: Int, y: Int) -> Color    // Image.at of what is set so far
fn (cv: Canvas) freeze() -> Image              // moves cv; no copy
fn (im: Image) sub_image(r: Rect) -> Image  // Go's SubImage: clipped, shares the samples, keeps coordinates (min_x, min_y) and strides
fn (im: Image) crop(r: Rect) -> Image       // sub_image with the rows packed tightly (stride 0)
fn (im: Image) to_rgba() -> Image                // every pixel through color.RGBAModel: premultiplied 8 bit, tight rows
fn (im: Image) to_nrgba() -> Image               // color.NRGBAModel (an NRGBA sample or palette entry is kept as it is)
enum Op { Over, Src }                                    // draw.Op
fn (var dst: Image) draw(r: Rect, src: Image, sp_x: Int, sp_y: Int, op: Op)  // draw.Draw with a nil mask; Go's results per model pair; a YCbCr destination is left alone
fn (var dst: Image) draw_mask(r: Rect, src: Image, sp_x: Int, sp_y: Int, mask: Image, mp_x: Int, mp_y: Int, op: Op)  // draw.DrawMask; the mask's alpha scales the source
fn (var dst: Image) fill(r: Rect, c: Color, op: Op)  // draw.Draw from an image.Uniform
enum Kernel { NearestNeighbor, ApproxBiLinear, BiLinear, CatmullRom }  // golang.org/x/image/draw interpolators
fn (var dst: Image) scale(dr: Rect, src: Image, sr: Rect, op: Op, kernel: Kernel)  // x/image/draw Scale: src over sr onto dr
fn (var dst: Image) floyd_steinberg(r: Rect, src: Image, sp_x: Int, sp_y: Int)  // draw.FloydSteinberg onto a Paletted image; other models are left alone
fn rgb_to_ycbcr(r: Int, g: Int, b: Int) -> (Int, Int, Int)
fn ycbcr_to_rgb(y: Int, cb: Int, cr: Int) -> (Int, Int, Int)
fn rgb_to_cmyk(r: Int, g: Int, b: Int) -> (Int, Int, Int, Int)
fn cmyk_to_rgb(c: Int, m: Int, y: Int, k: Int) -> (Int, Int, Int)
```

image/color's types and models over the one `Color` (16 bit premultiplied, Go's `RGBA()`): a constructor per Go color type
(its `RGBA()`), a method per Go model (its `Convert`, as the type's fields), the named colors, palettes of `0xRRGGBBAA`
entries, and an image's own model:

```xo
fn from_gray(y: Int) -> Color                 // color.Gray; also from_gray16, from_alpha, from_alpha16
fn from_rgba(r: Int, g: Int, b: Int, a: Int) -> Color      // color.RGBA (8 bit); from_rgba64, from_nrgba64
fn from_cmyk(c: Int, m: Int, y: Int, k: Int) -> Color      // color.CMYK
fn from_ycbcr(y: Int, cb: Int, cr: Int) -> Color           // color.YCbCr; from_nycbcra(y, cb, cr, a)
fn (c: Color) alpha() -> Int                  // AlphaModel; alpha16(), gray(), gray16(), nrgba() (0xRRGGBBAA)
fn (c: Color) rgba() -> (Int, Int, Int, Int)  // RGBAModel; nrgba64(), cmyk() (c, m, y, k)
fn (c: Color) ycbcr() -> (Int, Int, Int)      // YCbCrModel; nycbcra() (y, cb, cr, a)
fn black() -> Color                           // color.Black; white(), transparent(), opaque()
fn palette_index(palette: List[Int], c: Color) -> Int      // Palette.Index
fn palette_convert(palette: List[Int], c: Color) -> Color? // Palette.Convert (None: Go's nil)
fn (im: Image) convert(c: Color) -> Color     // im.ColorModel().Convert(c)
```

A model method truncates as Go's `uint8` and `uint16` conversions do, so a `Color` that is not premultiplied (a channel
above `a`) converts to Go's bytes too. Checked against Go's `image/color` (testdata/corpus/image: every model of 511
colors, every type's `RGBA()`, palettes, an image of each model).

The conversions are Go's (`image/color`: RGBToYCbCr and YCbCrToRGB with their clamps, RGBToCMYK, CMYKToRGB); the 8 bit
functions take and return 0 to 255. Checked against Go's `image/color` (testdata/corpus/image). Later steps of 0578 add the
draw and scaling parts and make std/png and std/jpeg return an `image.Image`.

## 76. std/gif

Go's `image/gif` over whole buffers (decision 0578 step 5), with Go's error texts. Frames are std/image Paletted `Image`s
(palette entries 0xRRGGBBAA, not premultiplied; `min_x`/`min_y` are the frame offset on the screen). Pure.

```xo
struct GifErr { msg: Str }
struct Config { width: Int, height: Int, palette: List[Int], model: image.Model = image.Model.Paletted }  // model: Go's ColorModel, always the palette
struct Gif { frames: List[image.Image], delay: List[Int], disposal: List[Int], loop_count: Int,
             width: Int, height: Int, palette: List[Int], background_index: Int }
fn decode(data: Bytes, max_pixels: Int = 100000000) -> image.Image ! GifErr   // gif.Decode: the first frame
fn decode_all(data: Bytes, max_pixels: Int = 100000000) -> Gif ! GifErr       // gif.DecodeAll
fn decode_config(data: Bytes) -> Config ! GifErr                              // gif.DecodeConfig
fn encode(im: image.Image, num_colors: Int = 256) -> Bytes ! GifErr           // gif.Encode, Floyd-Steinberg onto Plan 9
fn encode_all(g: Gif) -> Bytes ! GifErr                                       // gif.EncodeAll
```

`loop_count` is -1 without a NETSCAPE loop extension, 0 for forever. An empty `disposal` is Go's nil. A frame past
`max_pixels` fails with `image too large`. Checked against Go's `image/gif` (testdata/corpus/gif: encoded animations,
truncations, byte changes, hand built streams for each error text, Encode over several models, EncodeAll over animations).

## 77. std/textproto

Go's `net/textproto` over bytes held in memory (decision 0598): canonical header keys, a header of every value in field
order, and a reader of lines, continued lines, MIME header blocks, numbered replies and dot-encoded blocks, with Go's
error texts. Pure.

```xo
enum TextErr { Protocol(msg: Str), Code(code: Int, msg: Str), Eof, UnexpectedEof }  // display: Go's texts, `NNN msg`
fn canonical_key(s: Str) -> Str                    // CanonicalMIMEHeaderKey
fn trim(s: Str) -> Str                             // TrimString
struct Header                                      // MIMEHeader; keys canonical, first seen order
fn header() -> Header
fn (h: Header) get(key: Str) -> Str?               // the first value
fn (h: Header) values(key: Str) -> List[Str]
fn (h: Header) keys() -> List[Str]
fn (h: Header) len() -> Int
fn (h: Header) add(key: Str, value: Str) -> Header
fn (h: Header) set(key: Str, value: Str) -> Header
fn (h: Header) del(key: Str) -> Header
fn (h: Header) to_map() -> Map[Str, Str]           // first values
struct Reader
fn reader(b: Bytes) -> Reader
fn (var r: Reader) read_line() -> Str ! TextErr                     // Eof at the end
fn (var r: Reader) read_continued_line() -> Str ! TextErr
fn (var r: Reader) read_header() -> Header ! TextErr                // ReadMIMEHeader
fn (r: Reader) header_truncated() -> Bool                           // it ended at the input's end
fn (var r: Reader) read_code_line(expect: Int) -> (Int, Str) ! TextErr
fn (var r: Reader) read_response(expect: Int) -> (Int, Str) ! TextErr
fn (var r: Reader) read_dot_bytes() -> Bytes ! TextErr              // UnexpectedEof before the `.` line
fn (var r: Reader) read_dot_lines() -> List[Str] ! TextErr
fn (r: Reader) rest() -> Bytes                                      // the bytes not read
fn dot_encode(b: Bytes) -> Bytes                                    // Writer.DotWriter, closed
```

Lines end at `\n` or `\r\n`. Text that is not UTF-8 becomes U+FFFD in a `Str` (`to_str_lossy`). `read_header` has no
size or count limit (Go's exported ReadMIMEHeader has none); a key with a space is kept as written, as Go keeps it. Where
Go returns a header with `io.EOF`, `read_header` returns it with `header_truncated()` true; on an error Xo returns no
partial header, lines or bytes. `expect` is Go's: 0 or less any code, 1 to 9 the first digit, 10 to 99 the first two,
100 to 999 the whole code. Not ported: Conn, Dial, Pipeline, Writer.PrintfLine (decision 0598). Checked against Go's
`net/textproto` (testdata/corpus/textproto) and its own tests (std/textproto_test.xo).

## 78. std/asn1

ASN.1 DER as a value tree with Go's `encoding/asn1` rules (decision 0601 stage 1): `parse` reads one DER value as
strictly as Go's Unmarshal and `der` writes Go's Marshal encoding. Pure.

```xo
enum Value {
  Bool(v: Bool), Int(v: big.BigInt), BitString(bytes: Bytes, bit_len: Int), OctetString(v: Bytes), Null, Oid(v: Oid),
  Enumerated(v: Int), Utf8(s: Str), Printable(s: Str), Ia5(s: Str), Numeric(s: Str), T61(s: Str), Bmp(s: Str),
  UtcTime(t: Time), GeneralizedTime(t: Time), WideTime(c: time.Civil, generalized: Bool), Sequence(items: List[Value]), Set(items: List[Value]),
  Tagged(class: Class, tag: Int, explicit: Bool, v: Value), Raw(class: Class, tag: Int, constructed: Bool, bytes: Bytes),
}
enum Class { Universal, Application, ContextSpecific, Private }
struct Oid { pub arcs: List[Int] } derive Eq, Ord, Hash  // display: dotted, as Go's ObjectIdentifier.String
open enum Asn1Err { Syntax(msg: Str), Structure(msg: Str), Invalid(msg: Str) }  // display: Go's texts
const TAG_BOOL: Int = 1                            // and TAG_INT ... TAG_BMP, the universal tag numbers
fn parse(der: Bytes) -> Value ! Asn1Err            // the whole input, one value; data after it: `trailing data`
fn parse_prefix(der: Bytes) -> (Value, Bytes) ! Asn1Err   // Unmarshal and its rest
fn (v: Value) der() -> Bytes ! Asn1Err             // Marshal's encoding (a Set's elements sorted, as DER)
fn oid(dotted: Str) -> Oid ! Asn1Err
fn (v: Value) bit_at(i: Int) -> Int                // BitString.At; 0 out of range or for another value
fn right_align(bytes: Bytes, bit_len: Int) -> Bytes   // BitString.RightAlign
fn (v: Value) tagged_as(explicit: Bool, tag: Int = -1, constructed: Bool = false) -> Value ! Asn1Err

// struct fields, as Go's Unmarshal and Marshal read and write a struct (decision 0661; what derive Asn1 calls)
struct BitString { pub bytes: Bytes, pub bit_len: Int } derive Eq   // fn at(i) -> Int, fn right_align() -> Bytes
const KIND_ANY: Int = 0                            // and KIND_BOOL 1, KIND_INT 2, KIND_BIT_STRING 3, KIND_BYTES 4,
                                                   // KIND_OID 6, KIND_ENUM 10, KIND_SEQUENCE 16, KIND_STR 19, KIND_TIME 23
struct Field { pub kind: Int = 0, pub optional: Bool = false, pub explicit: Bool = false, pub application: Bool = false,
  pub private: Bool = false, pub tag: Int = -1, pub default_value: Int? = None, pub string_type: Int = 0,
  pub time_type: Int = 0, pub set: Bool = false, pub omit_empty: Bool = false }
fn field(params: Str, kind: Int = 0) -> Field      // Go's struct tag options: "optional,explicit,tag:0", ...
fn field_reader(der: Bytes) -> FieldReader         // Unmarshal's input; its first value is the top level field
fn (var r: FieldReader) next(f: Field) -> Value? ! Asn1Err   // Go's parseField; None: an optional field is absent
fn (var r: FieldReader) need(f: Field) -> Value ! Asn1Err
fn (r: FieldReader) open(v: Value) -> FieldReader              // a struct field's contents, one level deeper
fn (r: FieldReader) open_list(v: Value, kind: Int) -> FieldReader ! Asn1Err   // Go's parseSequenceOf
fn (r: FieldReader) last() -> Bytes                // the encoding next last read (RawContent)
fn (r: FieldReader) rest() -> Bytes
fn (r: FieldReader) done() -> Bool
fn (v: Value) to_bool() -> Bool                    // and to_int() ! Asn1Err, to_big, to_bytes, to_oid,
                                                   // to_bit_string, to_str, to_time() ! Asn1Err
fn int_value(n: Int) -> Value                      // and bit_string_value(b), str_value(s, string_type = 0),
                                                   // time_value(t, time_type = 0), raw_struct(full)
fn (v: Value) with_field(f: Field) -> Value ! Asn1Err   // Go's makeField: `set`, then an explicit or implicit tag
fn (v: Value) to_civil() -> time.Civil             // a time of any year, its wall clock in UTC
fn civil_value(c: time.Civil, time_type: Int = 0) -> Value
type Enumerated struct(Int)                        // an ENUMERATED field; to_enumerated(), enum_value(e)
type RawContent struct(Bytes)                      // a first field: the struct's whole encoding

// derive Asn1 (spec/core.md 2.9): a call is compiled as a call of the function the derive generates for T
fn marshal[T: Asn1](v: T, params: Str = "") -> Bytes ! Asn1Err                     // Marshal, MarshalWithParams
fn unmarshal[T: Asn1](der: Bytes, params: Str = "") -> T ! Asn1Err                 // all of der: `trailing data`
fn unmarshal_prefix[T: Asn1](der: Bytes, params: Str = "") -> (T, Bytes) ! Asn1Err // Unmarshal and its rest
```

`parse` refuses what Go refuses, with Go's texts (`asn1: syntax error: ...` for a SyntaxError, `asn1: structure error:
...` for a StructuralError, and Go's own text, `asn1: invalid UTF-8 string` or `invalid BMPString`, as `Invalid`):
non-minimal lengths, tags and integers, indefinite lengths, bad BIT STRING padding, characters outside a string type's
set (parsing accepts `*` and `&` in a PrintableString, as Go does, and `der` refuses them, as Marshal does), OID arcs of
2^31 or more, and a UTCTime (`YYMMDDhhmm[ss]`, years before 50 are 20YY) or GeneralizedTime
(`YYYYMMDDhhmmss[.fff]`, the fraction without trailing zeros) that is not in the form Go formats back, with `Z` or a
`+hhmm`/`-hhmm` offset; such a time is `Invalid` with a text of Xo's (`asn1: invalid UTCTime "..."`; Go's
`parsing time` texts are not ported). A `Time` holds 1678 to 2261, so a time written in another year (0000 to 9999,
as Go reads) is `WideTime` (decision 0614): its wall clock and offset as written, `generalized` for a GeneralizedTime;
`der` writes it as the in range variants, in UTC. Times are instants: `der` writes them in UTC with `Z`, and a GeneralizedTime without its
fraction, as Marshal does. INTEGER is a `BigInt` of any size; ENUMERATED an `Int` (up to 64 bits). A context specific,
application or private tag, a constructed universal type other than SEQUENCE and SET, a NULL with contents and an
unknown universal tag are `Raw`; `tagged_as` reads a `Raw` as explicit (one value inside; `explicit tag has no child`
when it is not constructed) or implicit (the universal `tag` with its contents), giving `Tagged`, which `der` writes back
the same way.

Struct fields (decision 0661): a `FieldReader` reads a SEQUENCE's contents one field at a time with Go's parseField
rules, and `with_field` writes a field's value with Go's makeField rules, so a hand-written reader and writer of a
struct (and `derive Asn1`, which generates that code) gives Go's bytes and errors. `next` takes the field's kind
and options: an explicit tag's header is read before its tag is compared (an optional explicit field followed by an
empty last element is `explicit tag has no child`, as in Go); a zero length explicit tag is an error (Go's
`asn1.Flag` is not ported); a string field reads any string type (GeneralString as T61); a time field reads both
time types; an implicit tag sets the class and tag compared; a mismatch is None for an optional field and
`tags don't match` otherwise (Go's text continues with its parameters, which Xo's does not); a SEQUENCE or SET is
`Raw` with its contents for `open` or `open_list`, and KIND_ANY is the value as written (Go's RawValue). Trailing
elements of a SEQUENCE no field reads are not parsed, as in Go; a reader checks for trailing data after its struct's
fields, so a field's error comes first, as in Go. A time outside what a `Time` holds is an error for a `Time` field
(`to_time`, whose text names `time.Civil`), where Go reads it; a `time.Civil` field (`to_civil`, `civil_value`)
holds any year 0000 to 9999, such as RFC 5280's `99991231235959Z`. ENUMERATED fields are `Enumerated`, read in 32
bits as Go does (`integer too large`). `str_value` writes a PrintableString when every byte is printable (`*` and `&`
refused) and a UTF8String otherwise; a forced PrintableString allows `*`, as Go's makePrintableString. `time_value`
writes a UTCTime unless `generalized` or the year is outside 1950 to 2049. Optional fields: Go omits a zero value
(or the `default:N` integer) on Marshal; a writer does the same, and `Option` fields are the Xo form of "absent".

Checked against Go's Unmarshal and Marshal (testdata/corpus/asn1, 1305 cases; testdata/corpus/asn1fields, 1035
cases over five struct types using every tag option, ENUMERATED and times of any year, each with Go's Marshal of
what it decoded, read by hand-written code and by `derive Asn1`) and its own tests
(std/asn1_test.xo).

## 79. std/sse

Server-sent events (decision 0603 stage 1): the WHATWG `text/event-stream` format (HTML Living Standard 9.2.6,
"Event stream interpretation") in both directions, over any byte source. One pure source for every backend.

```xo
const MAX_LINE: Int = 1048576                       // the default line limit (Go's bufio.Scanner, as azcore and openai-go)
struct Event { pub event: Str = "message", pub data: Str = "", pub id: Str = "" }
open enum SseErr { TooLong(limit: Int) }                 // display: `sse: line longer than N bytes`
fn parser(max_line: Int = MAX_LINE) -> Parser       // a fault for max_line < 1
fn (var p: Parser) feed(chunk: Bytes) -> List[Event] ! SseErr   // the events the chunk completes; an error sticks
fn (p: Parser) last_event_id() -> Str               // the last event ID buffer
fn (p: Parser) retry() -> Int?                      // the latest valid `retry`, in milliseconds
fn (var p: Parser) set_last_event_id(id: Str)       // start from a saved cursor
enum ReadErr[E] { Format(e: SseErr), Source(e: E) }
fn reader[E, fx: Effects](src: fn(Int) -> Bytes? ! E uses fx, max_line: Int = MAX_LINE, read_size: Int = 32768,
  last_event_id: Str = "") -> Reader[E, fx]
fn (var r: Reader[E, fx]) next() -> Event? ! ReadErr[E] uses fx   // None at the end; None after an error
fn (r: Reader[E, fx]) last_event_id() -> Str
fn (r: Reader[E, fx]) retry() -> Int?
fn encode(data: Str, event: Str = "", id: Str? = None, retry: Int? = None) -> Str
fn comment(text: Str = "") -> Str                   // `: text` lines, a keep-alive
fn send(w: http.BodyWriter, text: Str) -> () ! IoErr   // write and flush
fn headers() -> Map[Str, Str]                       // Content-Type: text/event-stream, Cache-Control: no-cache
enum Attempt[E, fx: Effects] { Open(read: fn(Int) -> Bytes? ! E uses fx), Retry(e: E), Stop, Fail(e: E) }
enum SourceErr[E] { Format(e: SseErr), Failed(e: E), GaveUp(e: E) }
fn source[E, fx: Effects](clock: Clock, connect: fn(Str) -> Attempt[E, fx] uses fx, retry_ms: Int = 3000,
    max_retries: Int = -1, last_event_id: Str = "", max_line: Int = MAX_LINE) -> Source[E, fx]
fn (var s: Source[E, fx]) next() -> Event? ! SourceErr[E] uses (fx, clock)
fn (s: Source[E, fx]) last_event_id() -> Str
fn (s: Source[E, fx]) retry_ms() -> Int
fn subscribe(c: http.Client, clock: Clock, url: Str, headers: Map[Str, Str] = {}, retry_ms: Int = 3000,
    max_retries: Int = -1, last_event_id: Str = "") -> Source[http.ClientErr, net.dial]
```

Parsing follows the standard: lines end at CRLF, LF or a lone CR, also when a chunk splits a CRLF; a UTF-8 BOM at the
start is dropped (also split across chunks), a second one is not; a line starting with `:` is a comment; a field name
is the text before the first `:` and one space after it is dropped; `data` appends its value and a LF, `event` sets
the type, `id` sets the last event ID unless it holds NUL (an empty `id` clears it), and `retry` takes only ASCII
digits; other fields are ignored. An empty line dispatches when there was a data line (the type `message` when none
was given) and otherwise only clears the type. At the end of the source an unfinished event and an unterminated line
are dropped. Values are decoded as the Encoding Standard's UTF-8 decoder does: each maximal invalid subpart is one
U+FFFD (`Bytes.to_str_lossy`, as Go's `[]rune`, gives one per byte). `encode` writes `event:` unless it is empty or
`message`, `id:` and `retry:` when given, then a `data:` line for each line of data (CRLF and CR are line breaks), and
the empty line; an event name or id with a line break, an id with NUL or a negative retry is a fault. A Reader's source
is any read function, such as `http.BodyReader.read` or `http.ClientStream.read`. Checked against a reference written
from the standard, itself checked against the web-platform-tests eventsource format cases and against
github.com/tmaxmax/go-sse on seeded random streams (testdata/corpus/sse, each stream fed whole, a byte at a time and in
random chunks).

`Source` reconnects as the standard's EventSource: when a stream ends or breaks it sleeps the reconnection time
(`retry_ms`, then each `retry` field's) on the clock and connects again with the last event ID; an event cut off by
the break is dropped. `subscribe` connects with GET, `Accept: text/event-stream`, `Cache-Control: no-cache` and
`Last-Event-ID`; 204 stops the source, another status or content type fails it, a failed connection or a body cut
short is retried, up to `max_retries` failed attempts in a row (-1: no limit; a stream that ends without an event
counts as one).

## 80. std/jsonrpc

JSON-RPC 2.0 messages, framings and a connection (decision 0603 stage 1), transport-neutral: the messages and
framings are pure; `Conn` runs over any write and read functions the caller gives it.

```xo
const PARSE_ERROR: Int = -32700                     // and INVALID_REQUEST, METHOD_NOT_FOUND, INVALID_PARAMS, INTERNAL_ERROR
enum Id { Int(n: Int), Str(s: Str) }
struct RpcError { pub code: Int, pub message: Str, pub data: json.Value? = None }   // display: message
fn error_of(code: Int, data: json.Value? = None) -> RpcError   // the specification's text for the standard codes
struct Request { pub id: Id? = None, pub method: Str, pub params: json.Value? = None }   // no id: a notification
struct Response { pub id: Id?, pub result: json.Value = Null, pub error: RpcError? = None }
enum Message { Req(r: Request), Resp(r: Response) }
fn encode(m: Message) -> Str                        // members: jsonrpc, id, method, params, result, error
fn encode_batch(ms: List[Message]) -> Str
fn decode(text: Str) -> Message ! RpcError          // PARSE_ERROR or INVALID_REQUEST
fn decode_value(v: json.Value) -> Message ! RpcError
fn answer[fx: Effects](text: Str, handle: fn(Request) -> json.Value ! RpcError uses fx) -> Str? uses fx
enum FrameErr { TooLong(limit: Int), Header(msg: Str) }
fn line_reader(max: Int = 67108864) -> LineReader  // newline delimited (MCP stdio)
fn (var r: LineReader) feed(chunk: Bytes) -> List[Str] ! FrameErr
fn (r: LineReader) partial() -> Bool                // a message begun and not ended
fn line_frame(text: Str) -> Bytes
fn header_reader(max: Int = 67108864) -> HeaderReader   // Content-Length headers (LSP)
fn (var r: HeaderReader) feed(chunk: Bytes) -> List[Str] ! FrameErr
fn (r: HeaderReader) partial() -> Bool
fn header_frame(text: Str) -> Bytes
enum CallErr { Rpc(e: RpcError), Io(e: IoErr), Closed }
struct Cancel { pub method: Str, pub key: Str, pub reply: RpcError? = None }
fn mcp_cancel() -> Cancel                           // notifications/cancelled, requestId, no answer
fn lsp_cancel() -> Cancel                           // $/cancelRequest, id, answered -32800
fn conn[fx: Effects](write: fn(Str) -> () ! IoErr uses fx, cancel: Cancel? = None) -> Conn[fx]   // a handle
fn (c: Conn[fx]) serve(g: task.Group, read: fn() -> Str? ! IoErr uses fx, handle: fn(Request) -> json.Value ! RpcError uses fx) uses fx
fn (c: Conn[fx]) call(method: Str, params: json.Value? = None) -> json.Value ! CallErr uses fx
fn (c: Conn[fx]) notify(method: Str, params: json.Value? = None) -> () ! IoErr uses fx
fn (c: Conn[fx]) in_flight() -> Int
fn (c: Conn[fx]) close()
fn methods[fx: Effects]() -> Methods[fx]
fn (m: Methods[fx]) on(method: Str, f: fn(json.Value?) -> json.Value ! RpcError uses fx) -> Methods[fx]
fn (m: Methods[fx]) handler() -> fn(Request) -> json.Value ! RpcError uses fx
```

`decode` reads one message as the Go MCP SDK's `jsonrpc.DecodeMessage`: `jsonrpc` must be `"2.0"`; an id is a
number (a fraction truncated), a string or null (no id); a `method` member, even `""`, makes a Request, else it is a
Response, which needs an id; `"error": null` is no error. `encode` writes the members in the SDK's order; a Response
always has `result` (null when not set) or `error`, and a null id is written `"id": null` (the SDK leaves it out, an
empty method too). `answer` is a server's whole reply to one text, as the specification's section 6: each request goes
to `handle` in order; a call is answered with its id; a notification is not; a batch's answers are an array in the
requests' order; no answer at all is None (a notification, a batch of notifications); invalid JSON is one Parse error,
an empty array one Invalid Request, and each element that is not a request an Invalid Request with a null id. The
framings are push readers: the newline one splits at LF (a CR before it dropped, empty lines skipped); the
Content-Length one reads header lines up to an empty line (names without case, other headers ignored) and then that
many bytes. `Conn` is both sides at once: `call` writes a request with the next id (1, 2, ...) and waits for its
answer; `serve` starts the read loop in the group, in the background, which hands each answer to the call waiting
for its id, runs each incoming request in a task of its own and writes back a call's answer, answers a batch as
`answer` does and invalid text with its error; writes never interleave. While `serve` runs, every message is written
by a writer task of its own in the group, in order, so a message is written whole even when the task sending it is
cancelled (the sender stops waiting; the message goes out); before `serve`, the sender writes it. When `read` ends or fails, or `close` is
called, waiting and later calls return `Closed`. With a `Cancel`, a call whose task is cancelled while it waits is dropped and the
peer is sent the cancel notification naming its id, and the peer's cancel notification cancels the task handling the
call it names (answered with `Cancel.reply`, if any; it is not passed to the handler). `Methods` dispatches on the
method: a registered method's function gets the params; a call to another method is Method not found (its name as
data), a notification of one is ignored. Checked against the specification's examples and the Go SDK's DecodeMessage and EncodeMessage
(testdata/corpus/jsonrpc).
---

## 81. std/random

Random values of the normal, exponential and Zipf distributions and
random permutations over any `Rand` (decision 0606), Go's `math/rand/v2`
NormFloat64, ExpFloat64, Zipf and Perm. Pure (a merged module).

```xo
fn normal(r: Rand) -> Float uses rand        // mean 0, standard deviation 1
fn exp(r: Rand) -> Float uses rand           // rate 1
fn perm(r: Rand, n: Int) -> List[Int] uses rand   // a permutation of 0..n
struct Zipf { ... }                          // Go's Zipf
fn zipf(s: Float, v: Float, imax: Int) -> Zipf?   // NewZipf; None for s <= 1 or v < 1
fn (z: Zipf) draw(r: Rand) -> Int uses rand  // Uint64: k in 0..=imax
struct Seeded { ... }                        // a Rand[()] over Go's ChaCha8 (decision 0652)
fn seeded(seed: Bytes) -> Seeded             // NewChaCha8: 32 bytes, else a fault
fn (s: Seeded) word() -> Int                 // ChaCha8.Uint64, as an Int's bits
struct Fixed { ... }                         // a Rand[()] over given bytes, then a fault
fn fixed(data: Bytes) -> Fixed
fn (f: Fixed) word() -> Int                  // the next 8 bytes, little endian
```

`Seeded` and `Fixed` implement Rand with no effects (`Rand[()]`, decision
0652): code given one stays pure. `Seeded`'s words are Go's ChaCha8's for
the same seed (internal/chacha8rand: blocks of four, a reseed every
fourth); `int`, `float`, `bool`, `bytes` and `shuffle` map words as the
runtime's Rand does (std.md 3.4: `int` by rejection below the largest
multiple of the span, `float` 53 bits, `bytes` one word's low byte each).
`Fixed.bytes(n)` hands out its next n bytes; its other methods take one
8 byte word each.

`normal` and `exp` are Marsaglia and Tsang's ziggurat with Go's tables
and float32 comparisons; they draw only through `r.int` and `r.float`,
so they work on a test's seeded `Rand` and on a program's own. A try
draws one `r.int(Int.min, Int.max)` where Go draws its Uint64 and splits
it as Go does (the low 32 bits and the bits from 32; the top bit is not
read); the tails and wedges draw `r.float()` as Go's Float64. `perm` is Fisher-Yates from the
end with `r.int(0, i + 1)`, as Go's Shuffle; a negative `n` faults
(`invalid argument to Shuffle`). For another distribution: `mean + sd *
random.normal(r)`, `random.exp(r) / rate`. Checked against Go on its
recorded PCG streams replayed draw for draw, and by the moments of 10^6
draws (testdata/corpus/random).

`zipf(s, v, imax)` is Go's NewZipf (2026-11-15): P(k) proportional to
(v + k)^-s for k in 0..=imax, None where Go returns nil, a fault for a
negative `imax` (Go's is a uint64). `draw(r)` is Zipf.Uint64,
rejection-inversion drawing one `r.float()` a try; the Zipf holds no
Rand, so one distribution serves any. Checked against Go draw for draw
on twelve parameter sets.

## 82. std/httpproxy

Which proxy an HTTP client request goes through (decisions 0617 B and 0685), Go's
`http.ProxyFromEnvironment` and `golang.org/x/net/http/httpproxy`. Pure
but for `from_env` (a merged module).

```xo
struct Config { http_proxy: Str = "", https_proxy: Str = "", no_proxy: Str = "", cgi: Bool = false }
fn from_env(env: Env) -> Config uses env      // HTTP_PROXY, HTTPS_PROXY, NO_PROXY, else lower case; cgi: REQUEST_METHOD set
fn (c: Config) proxy_func() -> fn(http.Url) -> http.Url? ! Str   // None: connect directly; for Client.with_proxy_func
fn proxy_from_env(env: Env) -> (fn(http.Url) -> http.Url? ! Str) uses env
fn parse_proxy(s: Str) -> http.Url?           // `host:port` gets http://; None: unusable
```

An https request uses `https_proxy`, an http one `http_proxy`; other
schemes, and a request whose host `no_proxy` lists, connect directly.
`no_proxy` is comma separated: a name matches itself and its subdomains,
`.name` and `*.name` only subdomains, an IP address or a CIDR block the
addresses, each with an optional `:port` (the URL's, else its scheme's
default); `*` matches every host. `localhost` and loopback addresses
never use a proxy. Names compare in lower case and in their IDNA ASCII
form.

The chooser fails closed (decision 0685, amending 0617 B): a setting
that is set (not empty after trimming) but unusable (it does not parse
as an http or https URL, by itself or with `http://` before it, or has no
host) fails every request it would carry, unless `no_proxy` excludes the
request, with an error that names the setting and never echoes its value
(`HTTPS_PROXY is set but is not an http or https proxy URL`); a client
reports it as `Connect`, `proxyconnect: ...`. With `cgi` (the program
runs as CGI, where a request's `Proxy` header can arrive as HTTP_PROXY)
an http request with `http_proxy` set fails with Go's error, `refusing to
use HTTP_PROXY value in CGI environment; see golang.org/s/cgihttpproxy`.
Differences from Go: a proxy whose scheme is not http or https is
unusable (Go also returns socks5 and other schemes); and Go's x/net drops
the error of a value that fails both of its parses (`http://%zz`) and
connects directly, where std/httpproxy fails the request. The environment is read only when the program passes
its `Env`. Checked against net/http's ProxyFromEnvironment on 48 seeded
settings and 1,920 request URLs (testdata/corpus/httpproxy) and Go's
own tests (std/httpproxy_test.xo).

## 83. std/publicsuffix

The public suffix of a domain and its registrable domain (decision 0617
B), golang.org/x/net/publicsuffix: the Mozilla public suffix list at the
version x/net v0.60.0 ships (`VERSION`), its tables generated by
scripts/genpsl from x/net's. Pure (a merged module).

```xo
fn public_suffix(domain: Str) -> (Str, Bool)            // the suffix; ICANN (false: private or not listed)
fn effective_tld_plus_one(domain: Str) -> Str ! PslErr  // the suffix and one more label
struct PslErr { msg: Str }
const VERSION: Str
```

`domain` is lower case ASCII (IDNA's lookup form, `idna.to_ascii`). The
list's wildcards (`*.ck`) and exceptions (`!www.ck`) apply; a domain whose
last label the list lacks has that label as its suffix; an IP address is
its own suffix. `effective_tld_plus_one` fails, with Go's texts, on an
empty label (`publicsuffix: empty label in domain ".com"`) and on a
domain that is itself a suffix (`cannot derive eTLD+1`). Checked against
x/net on 3,058 domains (testdata/corpus/publicsuffix) and Go's own tests.


## 84. std/hpke

Hybrid Public Key Encryption (decision 0646): RFC 9180's base mode and
the post-quantum KEMs of draft-ietf-hpke-pq, a port of Go's crypto/hpke
(go1.26) on std/crypto's ECDH, ML-KEM, HKDF, SHAKE and AEADs. Pure but
for randomness, which comes from a `Rand` (a merged module; the Go
backend compiles the same source).

```xo
enum Kem { DhkemP256, DhkemP384, DhkemP521, DhkemX25519, Mlkem768, Mlkem1024, Mlkem768X25519, Mlkem768P256, Mlkem1024P384 }
enum Kdf { HkdfSha256, HkdfSha384, HkdfSha512, Shake128, Shake256 }
enum Aead { Aes128Gcm, Aes256Gcm, ChaCha20Poly1305, ExportOnly }
fn (k: Kem) id() -> Int                       // also Kdf.id, Aead.id: the RFC 9180 identifiers
fn new_kem(id: Int) -> Kem ! HpkeErr          // NewKEM; also new_kdf, new_aead
fn dhkem(c: crypto.EcdhCurve) -> Kem

fn (k: Kem) generate_key(r: Rand) -> PrivateKey uses rand
fn (k: Kem) public_key(data: Bytes) -> PublicKey ! HpkeErr     // NewPublicKey
fn (k: Kem) private_key(data: Bytes) -> PrivateKey ! HpkeErr   // NewPrivateKey
fn (k: Kem) derive_key_pair(ikm: Bytes) -> PrivateKey ! HpkeErr
fn dhkem_public_key(k: crypto.EcdhPublicKey) -> PublicKey      // and dhkem_private_key, mlkem_public_key,
fn hybrid_public_key(pq: crypto.MlkemEncapsulationKey, t: crypto.EcdhPublicKey) -> PublicKey ! HpkeErr  // mlkem_private_key, hybrid_private_key
fn (k: PublicKey) kem() -> Kem
fn (k: PublicKey) bytes() -> Bytes
fn (k: PrivateKey) bytes() -> Bytes ! HpkeErr
fn (k: PrivateKey) public_key() -> PublicKey

struct Sender {}                              // @move_only: a copy would reuse its nonces
struct Recipient {}                           // @move_only
fn new_sender(r: Rand, pk: PublicKey, kdf: Kdf, aead: Aead, info: Bytes = b"") -> Sender ! HpkeErr   // performs what r performs
fn new_recipient(enc: Bytes, k: PrivateKey, kdf: Kdf, aead: Aead, info: Bytes = b"") -> Recipient ! HpkeErr
fn (s: Sender) enc() -> Bytes                 // the encapsulated key for the recipient
fn (var s: Sender) seal(aad: Bytes, plaintext: Bytes) -> Bytes ! HpkeErr
fn (var r: Recipient) open(aad: Bytes, ciphertext: Bytes) -> Bytes ! HpkeErr
fn (s: Sender) export(context: Bytes, n: Int) -> Bytes ! HpkeErr   // also Recipient.export
fn seal(r: Rand, pk: PublicKey, kdf: Kdf, aead: Aead, info: Bytes, plaintext: Bytes) -> Bytes ! HpkeErr
fn open(k: PrivateKey, kdf: Kdf, aead: Aead, info: Bytes, ciphertext: Bytes) -> Bytes ! HpkeErr
struct HpkeErr { msg: Str }
```

- Go's `NewSender` returns the encapsulated key beside the Sender; here
  it is `s.enc()`. Export takes the exporter context as Bytes.
- Encapsulation reads r: DHKEM its ephemeral key (`ecdh_generate_key`),
  ML-KEM its 32 byte message, a hybrid its ML-KEM message and then its
  ephemeral curve key, so a Rand that answers fixed bytes reproduces
  RFC 9180's and draft-ietf-hpke-pq's vectors.
- Errors are Go's texts: `unsupported KEM`, `unsupported KDF 0012`,
  `invalid public key size`, `invalid encapsulated key size`, `ciphertext
  too short`, `export-only instantiation`, `invalid length`, `hkdf:
  requested key length too large`, `private key seed not available`,
  std/crypto's ECDH and ML-KEM texts as Go passes them on, and the
  AEAD's (`cipher: message authentication failed`, `chacha20poly1305:
  message authentication failed`). A failed open leaves the sequence
  where it was.
- Checked against Go (testdata/corpus/hpke): the base mode vectors of
  Go's testdata/rfc9180.json and hpke-pq.json (accumulated encryptions
  and exports included), DeriveKeyPair of seeded inputs, messages Go
  sealed opened as sealed, changed and cut, and Go's errors; plus
  TestRoundTrip on every KEM, KDF and AEAD.


## 85. std/migrate

Schema migrations (decision 0658 item 8; goose and golang-migrate's
role): numbered `.sql` files, usually embedded with std/embed, applied
forward in version order, each in its own transaction, recorded in a
version table, under a database lock. Pure (a merged module) over
std/sql.

```xo
struct Migration { version: Int, name: Str, up: List[Str], down: List[Str], tx: Bool = true }
enum Dialect { Postgres, Mysql, Sqlite, Memory, Tidb, Redshift, Dsql, Turso }  // Tidb locks as Mysql; Redshift, Dsql (Aurora DSQL) and Turso take no lock; Layout.Goose makes goose's table for each
enum Layout { Xo, Goose }   // the version table: Xo's (version, name, applied_at), or goose's goose_db_version (id, version_id, is_applied, tstamp) to continue a database goose migrated
struct Status { version: Int, name: Str, applied_at: Time? }
struct MigrationResult { version: Int, name: Str, duration: Duration, empty: Bool }  // displays as goose's log line
// The functions that run migrations log goose Provider's verbose records (WithVerbose
// with WithSlog) at Debug, each with "logger": "goose": "executing statement" (direction,
// source, statement, type, version) before each Up statement, "migration completed"
// (direction, duration_seconds, source, state "applied" or "empty", type "sql" or "go",
// version), then "successfully migrated database" or "no migrations to run"
// (current_version) when versioned. log.configure(out, level: log.Level.Debug) shows them,
// as goose.SetVerbose(true).
enum MigrateErr {
  Parse(name: Str, msg: Str)                       // not a goose migration (goose's texts)
  Duplicate(version: Int, first: Str, second: Str)
  Missing(versions: List[Int], newest: Int, to: Int) // pending below the newest applied
  NoNext                                           // up_by_one with nothing pending
  NoMigrations                                     // no migration given (an empty or nested embed)
  NotFound(version: Int)                           // apply_version: no migration has it
  AlreadyApplied(version: Int)                     // apply_version: it is applied
  BadVersion(version: Int)                         // a version or target below 1
  Failed(version: Int, name: Str, statement: Int, err: sql.SqlErr)
  Db(err: sql.SqlErr)
  Table(name: Str)                                 // the version table's name is not an identifier
  File(err: FsErr)                                 // create or fix could not read or write the directory, or create's file exists
}
fn up[fx: Effects](db: sql.Db[fx], files: embed.Dir, clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false, to: Int = Int.max) -> List[Int] ! MigrateErr uses (net.dial, fx, clock, log)
fn up_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false, to: Int = Int.max) -> List[Int] ! MigrateErr uses (net.dial, fx, clock, log)
fn up_results[fx: Effects](db: sql.Db[fx], files: embed.Dir, clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false, to: Int = Int.max) -> List[MigrationResult] ! MigrateErr uses (net.dial, fx, clock, log)
fn up_results_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false, to: Int = Int.max) -> List[MigrationResult] ! MigrateErr uses (net.dial, fx, clock, log)
pub const SQL_TEMPLATE: Str  // goose's new .sql file: an Up and a Down with a placeholder query
fn create(dir: Fs, name: Str, clock: Clock, sequential: Bool = false, template: Str = SQL_TEMPLATE) -> Str ! MigrateErr uses (fs, clock)  // goose create: writes VERSION_snake_name.sql, VERSION the UTC time (20060102150405) or with sequential the next 00001 style number; {{.Version}} and {{.CamelName}} filled
fn fix(dir: Fs) -> List[(Str, Str)] ! MigrateErr uses fs  // goose fix: renames each timestamped file, oldest first, to the next sequential version; the (old, new) names
fn up_by_one[fx: Effects](db: sql.Db[fx], files: embed.Dir, clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false) -> Int ! MigrateErr uses (net.dial, fx, clock, log)
fn up_by_one_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false) -> Int ! MigrateErr uses (net.dial, fx, clock, log)
fn apply_version[fx: Effects](db: sql.Db[fx], files: embed.Dir, version: Int, clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo) -> () ! MigrateErr uses (net.dial, fx, clock, log)
fn apply_version_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], version: Int, clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo) -> () ! MigrateErr uses (net.dial, fx, clock, log)
fn db_version[fx: Effects](db: sql.Db[fx], table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo) -> Int ! MigrateErr uses (net.dial, fx)
fn has_pending[fx: Effects](db: sql.Db[fx], files: embed.Dir, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false) -> Bool ! MigrateErr uses (net.dial, fx)
fn has_pending_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false) -> Bool ! MigrateErr uses (net.dial, fx)
fn up_versions(versions: List[Int], applied: List[Int], to: Int = Int.max, allow_missing: Bool = false) -> List[Int] ! MigrateErr
fn status[fx: Effects](db: sql.Db[fx], files: embed.Dir, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo) -> List[Status] ! MigrateErr uses (net.dial, fx)
fn status_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo) -> List[Status] ! MigrateErr uses (net.dial, fx)
fn collect(files: embed.Dir, exclude_names: List[Str] = [], exclude_versions: List[Int] = [], env: Map[Str, Str] = {}) -> List[Migration] ! MigrateErr  // goose WithExcludeNames, WithExcludeVersions; an excluded version below 1 is BadVersion; env as parse
fn isolate_ddl(migrations: List[Migration]) -> List[Migration]  // goose WithIsolateDDL: every migration runs outside a transaction
fn up_unversioned[fx: Effects](db: sql.Db[fx], files: embed.Dir, clock: Clock) -> List[MigrationResult] ! MigrateErr uses (net.dial, fx, clock, log)  // goose WithDisableVersioning: applies every migration each call, no version table, no lock
fn up_unversioned_list[fx: Effects](db: sql.Db[fx], migrations: List[Migration], clock: Clock) -> List[MigrationResult] ! MigrateErr uses (net.dial, fx, clock, log)
enum CodeStep[fx: Effects] { Tx(run: fn(sql.Tx[()]) -> () ! sql.SqlErr uses (net.dial, fx)), NoTx(run: fn(sql.Conn[()]) -> () ! sql.SqlErr uses (net.dial, fx)) }  // goose GoFunc: an Xo function as a migration step, in a transaction or on the connection
struct CodeMigration[fx: Effects] { version: Int, name: Str, up: CodeStep[fx] }  // goose NewGoMigration; .migration() is its statement-less Migration, for status_list
fn up_code[fx: Effects](db: sql.Db[fx], migrations: List[Migration], code: List[CodeMigration[fx]], clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false, to: Int = Int.max) -> List[MigrationResult] ! MigrateErr uses (net.dial, fx, clock, log)  // goose WithGoMigrations: SQL and code migrations in one version order; a version may not be both (Duplicate); a failed Tx step rolls back
fn up_code_by_one[fx: Effects](db: sql.Db[fx], migrations: List[Migration], code: List[CodeMigration[fx]], clock: Clock, table: Str = "xo_migrations", dialect: Dialect = Dialect.Postgres, layout: Layout = Layout.Xo, allow_missing: Bool = false) -> MigrationResult ! MigrateErr uses (net.dial, fx, clock, log)
fn parse(name: Str, text: Str, env: Map[Str, Str] = {}) -> Migration ! MigrateErr  // env: ENVSUB ON variables
fn version_of(name: Str) -> Int?
```

- Files use goose's format (pressly/goose v3.27.3): a file named
  `NNN_name.sql` (the version is the number before the first `_`, above
  0) holds `-- +goose Up`, optionally `-- +goose Down`, statements ending
  with `;` at the end of a line, `-- +goose StatementBegin` and
  `StatementEnd` around a statement that holds `;`, and `-- +goose NO
  TRANSACTION`. Lines between `-- +goose ENVSUB ON` and `OFF` (StatementEnd
  lines excepted) have `$VAR` and `${VAR}`, `${VAR:-x}`, `${VAR-x}`,
  `${VAR:off[:len]}` and `${VAR?msg}` substituted from `env`, as goose
  with mfridman/interpolate (`\$` and `$$` are `$`); pass `Env.vars()` for
  goose's process environment. A failed substitution is `Parse`
  ("variable substitution failed: ...").
  `collect` takes the top level `.sql` files with a version and skips the
  rest, as goose's collect does. `embed("migrations")` names its files
  `migrations/NNN_name.sql`, so pass `.sub("migrations")`: the embed
  itself has no top level file, and `up`, `status` and `has_pending`
  answer `NoMigrations`, as for an empty directory (goose's
  ErrNoMigrations; gotchas/migrate-embed-sub.md).
- `up` holds one connection for the whole run and takes the dialect's lock
  on it (`pg_advisory_lock` for Postgres, `GET_LOCK` for MySQL; none for
  SQLite and the in memory database), so a second process waits and then
  finds nothing pending. It creates `table` (`version BIGINT PRIMARY KEY,
  name TEXT, applied_at TIMESTAMPTZ`, DATETIME(6) on MySQL) when missing,
  then applies each pending migration: its Up statements and its row in
  one transaction, or one statement at a time for NO TRANSACTION. It
  answers the versions applied, `[]` when none was pending. With `to`
  (goose's UpTo; `Int.max`, goose's MaxVersion, by default) it applies
  only pending versions at or below `to` (`BadVersion` below 1). As goose's UpTo,
  `to` first asks `has_pending` over every version: nothing pending is `[]`
  whatever `to` is, and a missing version is its error, without the target.
- `up_by_one` applies the first pending migration and answers its
  version (`NoNext` when none is pending). `apply_version` applies one
  chosen version whatever else is pending (`NotFound`, `AlreadyApplied`,
  `BadVersion`). `db_version` answers the newest applied version (0 when
  none is), `has_pending` whether `up` would apply anything; neither
  takes the lock. `up_versions` is the pure rule they share (goose's
  UpVersions): the versions `up` would apply given the migrations' and
  the applied versions. Error texts are goose's.
- `up_results` is `up` answering a `MigrationResult` per migration
  applied (its duration by `clock`, `empty` for one with no statements);
  its display is goose's log line (`OK    up 00001_init.sql (1.2ms)`).
  Nothing logs by itself: the caller logs the results.
- A failure stops at that migration (`Failed`, with the statement's index
  from 0): the migrations before it stay applied, and a transactional one
  leaves nothing of itself (goose's partial error). A pending version
  below the newest applied one is `Missing` unless `allow_missing`
  (goose's out-of-order rule). Down sections are parsed, never run: there
  is no down.
- The table name is written unquoted, so it must be an identifier or
  `schema.identifier` (`Table` otherwise).
- Tested by std/migrate_test.xo: goose's sqlparser tests and testdata
  (statement splitting, the nine valid-up goldens, invalid files, NO
  TRANSACTION, annotations), its collect tests, and the up, partial error
  and out-of-order tests on `sql.memory`, goose's UpVersions cases
  (internal/gooseutil resolve_test.go), and its UpTo, UpByOne,
  ApplyVersion, GetDBVersion and HasPending provider tests.

## 86. std/ui

Status: Early (decision 0659, Accepted 2026-11-15; stages 1 to 3 on
main, the API may change until stage 4). Pure: no I/O. One pure update runs on every
client (predicted at once) and on the server (in arrival order, the
authority); clients replay the server's log and fold their pending Msgs
on top. `host` serves an App over HTTP with a browser runtime. Given the
App's client program built for wasm (decision 0659 stage 3) the browser
predicts: it runs `update` and `view` itself and shows each event at
once; without one it is a thin client (it queues and sends Msgs and
shows the server's rendered view).

```
pub struct App[M, E] { pub init: M, pub update: fn(M, E) -> M, pub view: fn(M) -> Html, pub url_view: (fn(M, url.Values) -> Html)?, pub confirm: fn(E) -> Bool }
pub fn app[M, E](init: M, update: fn(M, E) -> M, view: fn(M) -> Html) -> App[M, E]   // confirm says false
fn (a: App[M, E]) confirming(confirm: fn(E) -> Bool) -> App[M, E]
fn (a: App[M, E]) with_url_view(view: fn(M, url.Values) -> Html) -> App[M, E]   // tab state: the view reads the page's query
fn (a: App[M, E]) with_path_view(view: fn(M, Str, url.Values) -> Html) -> App[M, E]   // the view reads the path under the Host's prefix too (0787)
fn (a: App[M, E]) with_user_path_view[U: Json, UA: Json](init: U, update: fn(M, U, UA) -> (U, List[E]), view: fn(M, U, Str, url.Values) -> Html) -> App[M, E]   // user state and the path (#1508)
pub const PATH_KEY = "xo-path"   // the query key the path rides in; a view never sees it
fn (a: App[M, E]) with_user[U: Json, UA: Json](init: U, update: fn(M, U, UA) -> (U, List[E]), view: fn(M, U, url.Values) -> Html) -> App[M, E]   // user state (needs auth)
fn (a: App[M, E, ()]) with_server[sx: Effects](serve: fn(M, E) -> M uses sx) -> App[M, E, sx]   // server fields: runs on the server only

pub enum Html { Text(s: Str), El(tag: Str, attrs: List[Attr], kids: List[Html]) }
pub struct Attr { pub name: Str, pub value: Str, pub off: Bool = false }   // off: not rendered
pub fn text(s: Str) -> Html
pub fn el(tag: Str, attrs: List[Attr] = [], kids: List[Html] = []) -> Html
pub fn attr(name: Str, value: Str) -> Attr
pub fn not_found(page: Html) -> Html   // a path view's page for an unknown path: the Host answers 404 (#1507)
pub fn flag(name: Str, on: Bool) -> Attr   // a boolean attribute: name="" when on, left out when not (0787)
pub fn refusal(attrs: List[Attr] = []) -> Html   // <p data-xo-reason role="alert">: the runtime shows a refusal's reason here (0787)
pub fn on[E: Json](event: Str, msg: E) -> Attr       // data-xo-EVENT holding msg as JSON
pub fn on_user[UA: Json](event: Str, act: UA) -> Attr  // data-xo-uEVENT: an act on the principal's own state
pub fn render(h: Html) -> Str
pub fn page[M: Json, E](app: App[M, E], model: M, ver: Int, title: Str = "", runtime_src: Str = "/_xo/ui.js", sync_url: Str = "/_xo/sync", css: Str = "", live_url: Str = "", wasm_url: Str = "", build: Str = "", seen: Str = "", query: Str = "") -> Str
pub fn field(name: Str) -> Str                         // a form value placeholder for a Msg's Str field

pub struct Envelope[E] { pub seq: Int, pub msg: E }                        // derive Json
pub struct Entry[E] { pub ver: Int, pub client: Str, pub seq: Int, pub msg: E, pub refused: Bool = false, pub reason: Str = "" }
pub struct Refusal { pub seq: Int, pub reason: Str }   // derive Eq, Json
pub struct Up[E] { pub client: Str, pub ver: Int, pub msgs: List[Envelope[E]], pub seen: Str = "", pub query: Str = "" }
pub struct Snapshot[M] { pub ver: Int, pub model: M, pub applied: Int }
pub struct Down[M, E] { pub acked: Int, pub reset: Snapshot[M]?, pub entries: List[Entry[E]], pub refused: Int = 0, pub refusals: List[Refusal] = [], pub forgotten: Bool = false }
pub struct PageState[M] { pub ver: Int, pub model: M }

pub fn server[M, E](app: App[M, E], max_batch: Int = 256) -> Server[M, E]
fn (s: Server[M, E]) model() -> M
fn (s: Server[M, E]) version() -> Int
fn (s: Server[M, E]) applied(client: Str) -> Int
fn (var s: Server[M, E]) receive(up: Up[E]) -> Down[M, E]
fn (var s: Server[M, E]) apply(msg: E)
fn (var s: Server[M, E]) receive_as(up: Up[E], principal: Str, allow: fn(M, Str, E) -> Str?) -> Down[M, E]?   // None: another principal's client; allow's Some(reason) refuses (0787)
fn (s: Server[M, E]) reply(client: Str, ver: Int) -> Down[M, E]
fn (var s: Server[M, E]) compact(keep: Int)
fn (var s: Server[M, E]) forget(client: Str)   // drops the id's seq, principal and base seq; never SERVER_CLIENT (task #888)
fn (s: Server[M, E]) clients() -> Int          // the client ids the server keeps a seq for

pub fn replica[M, E](app: App[M, E], client: Str, model: M, ver: Int) -> Replica[M, E]
fn (var r: Replica[M, E]) send(msg: E)
fn (r: Replica[M, E]) model() -> M          // pending Msgs over the confirmed model, less confirmed ones
fn (r: Replica[M, E]) awaiting() -> List[E] // pending Msgs that wait for the server
fn (r: Replica[M, E]) confirmed() -> M
fn (r: Replica[M, E]) version() -> Int
fn (r: Replica[M, E]) pending() -> Int
fn (r: Replica[M, E]) outbox() -> Up[E]     // the Msgs the server has not acknowledged
fn (var r: Replica[M, E]) receive(d: Down[M, E])
fn (r: Replica[M, E]) forgotten() -> Bool    // the last reply had forgotten set: renew
fn (var r: Replica[M, E]) renew(client: Str) // a new id, pending Msgs numbered again from 1

pub struct Sync[M, E] { pub down: Down[M, E], pub ver: Int, pub html: Str, pub model: M? = None, pub same: Bool = false, pub build: Str = "", pub seen: Str = "" }   // derive Json
pub fn host[M: Json, E: Json, cx: Effects](app: App[M, E], title: Str = "", css: Str = "", max_batch: Int = 256, client: Bytes = b"",
    auth: (fn(http.Request) -> Str? uses sync)? = None, allow: (fn(M, Str, E) -> Str?)? = None, redact: (fn(M, Str) -> M)? = None, subset: (fn(M, url.Values) -> M)? = None, signin_url: Str = "", keep: Int = 10000,
    scope_of: (fn(Str, Str) -> Str?)? = None, max_scopes: Int = 1000, commands: Commands[M, E, cx]? = None) -> Host[M, E, sync, sync, sync, cx]
pub fn host_with[M: Json, E: Json, fx: Effects, bx: Effects, lx: Effects, cx: Effects](app: App[M, E], store: Store[fx], bus: Bus[bx], scope: Str = "",
    ...same options as host, lease: Lease[lx]? = None) -> Host[M, E, fx, bx, lx, cx] uses bx
pub struct Lease[fx: Effects] { pub me: Str, pub forward: fn(Str, http.Request) -> http.Response ! Str uses fx, pub now_ms: fn() -> Int uses fx, pub term_ms: Int = 10000 }
pub struct Commands[M, E, cx: Effects]
pub fn commands[M, E, C, cx: Effects](tasks: task.Group, of: fn(M, E) -> List[C], run: fn(C) -> E? uses cx) -> Commands[M, E, cx]
fn (h: Host[M, E]) apply(msg: E, scope: Str? = None) uses sync               // faults if the store fails
fn (h: Host[M, E, fx, bx, lx, cx]) try_apply(msg: E, scope: Str? = None) -> () ! Str uses (sync, fx, bx, lx, cx)
fn (h: Host[M, E]) commands_running() -> Int            // commands started and not yet finished
pub const SERVER_CLIENT = "~server"
fn (h: Host[M, E]) model(scope: Str? = None) -> M
fn (h: Host[M, E]) forget(client: Str)                 // Server.forget in each held scope and user state; the store keeps it with the scope's next append (task #919)
fn (h: Host[M, E]) mount(var r: http.Router, prefix: Str = "")
fn (h: Host[M, E]) live() -> Int                        // open live connections
fn (h: Host[M, E, fx, bx]) poll() -> Int uses (sync, fx)  // reads the store for each held scope, wakes those with news; answers how many
fn (h: Host[M, E, fx, bx]) poll_every(tasks: task.Group, clock: Clock, every: Duration = 1s) uses (sync, fx, clock)  // poll in a task until canceled: the polling bus (0686)

pub struct ClientIn[M, E] { pub model: M, pub pending: List[E], pub query: Str = "" }   // derive Json
pub struct ClientOut { pub html: Str, pub awaiting: Int }                   // derive Json
pub fn predict[M, E](app: App[M, E], input: ClientIn[M, E]) -> ClientOut
pub fn client_main[M: Json, E: Json](stdio: Stdio, app: App[M, E]) -> () ! Str uses stdio

pub struct Batch { pub after: Int, pub count: Int, pub data: Bytes }
pub struct Store[fx: Effects] { pub append: fn(Str, Batch) -> Bool ! Str uses fx, pub read: fn(Str, Int) -> List[Batch] ! Str uses fx,
    pub snapshot: fn(Str) -> Batch? ! Str uses fx, pub put_snapshot: fn(Str, Batch) -> () ! Str uses fx }
pub fn memory_store() -> Store[sync]
pub fn dir_store(f: Fs, dir: Str) -> Store[fs]      // a directory per scope, a file per batch; flock + rename
pub fn sql_store[fx: Effects](db: sql.Db[fx], table: Str = "xo_ui_log") -> Store[(net.dial, fx)] ! Str uses (net.dial, fx)
pub struct Objects[fx: Effects] { pub create: fn(Str, Bytes) -> Bool ! Str uses fx, pub put: fn(Str, Bytes) -> () ! Str uses fx,
    pub get: fn(Str) -> Bytes? ! Str uses fx, pub list: fn(Str, Str) -> List[Str] ! Str uses fx }
pub fn object_store[fx: Effects](o: Objects[fx], prefix: Str = "xo-ui/") -> Store[(sync, fx)]   // S3, R2, GCS, MinIO
pub struct Bus[fx: Effects] { pub publish: fn(Str, Int) uses fx, pub subscribe: fn(fn(Str, Int) uses sync) uses fx }
pub fn local_bus() -> Bus[sync]
pub fn pg_bus[fx: Effects](db: sql.Db[fx], tasks: task.Group, clock: Clock, channel: Str = "xo_ui") -> Bus[(sync, net.dial, fx, clock)]
pub fn scope[M: Json, E: Json, fx: Effects](app: App[M, E], store: Store[fx], key: Str = "", max_batch: Int = 256) -> Scope[M, E, fx]
// Scope methods below perform (sync, fx)
fn (var c: Scope[M, E]) catch_up() -> () ! Str uses sync
fn (var c: Scope[M, E]) receive(up: Up[E]) -> Down[M, E] ! Str uses sync
fn (var c: Scope[M, E]) receive_as(up: Up[E], principal: Str, allow: fn(M, Str, E) -> Str?) -> Down[M, E]? ! Str uses sync
fn (var c: Scope[M, E]) apply(msg: E) -> () ! Str uses sync
fn (var c: Scope[M, E]) reply(client: Str, ver: Int) -> Down[M, E] ! Str uses sync
fn (c: Scope[M, E]) model() -> M
fn (c: Scope[M, E]) version() -> Int
fn (var c: Scope[M, E]) compact(keep: Int) -> () ! Str uses sync
// Real-time rooms (decision 0695)
pub enum RoomEvent[I] { Join(player: Str), Leave(player: Str), Input(player: Str, input: I) }
pub struct Game[S, I] { pub init: fn(Str) -> S, pub step: fn(S, List[RoomEvent[I]]) -> S, pub view: fn(S, Str) -> Bytes }
pub fn game[S, I](init: fn(Str) -> S, step: fn(S, List[RoomEvent[I]]) -> S, view: fn(S, Str) -> Bytes) -> Game[S, I]
pub fn rooms[S: Json, I: Json, fx: Effects](g: Game[S, I], store: Store[fx], tasks: task.Group, clock: Clock, hz: Int = 20,
    snapshot_ms: Int = 5000, idle_ms: Int = 10000, auth: (fn(http.Request) -> Str? uses sync)? = None,
    room_of: (fn(Str, Str) -> Str?)? = None) -> Rooms[S, I, fx]
pub struct RoomStats { pub open: Int, pub ticks: Int, pub step_us: Int, pub late: Int, pub snapshots: Int }
fn (r: Rooms[S, I, fx]) mount(var router: http.Router, prefix: Str = "") uses (sync, fx, clock)
fn (r: Rooms[S, I, fx]) stats() -> RoomStats uses sync
fn (r: Rooms[S, I, fx]) tick_of(key: Str) -> Int? uses sync
pub fn room_frame(last: Bytes, tick: Int, ack: Int, view: Bytes) -> Bytes
pub fn room_view(last: Bytes, frame: Bytes) -> (Int, Int, Bytes)?
```

- A whole program (task #1498: section 86 had none, and no example used
  `commands`): the App in a module of its own, a server `main` that
  mounts the Host on a Router and serves it, and an optional wasm client
  `main` (below). A command performs what update cannot (here an HTTP
  fetch) and answers a server Msg:

  ```xo
  use std/http
  use std/ui
  use example.com/readlist/app   // App, Model, Msg; plan(m, msg) -> List[Fetch]

  fn main(os: Os) ! {
    let c = http.client(os.net, timeout: 10s)
    let fetch = fn(f: app.Fetch) -> app.Msg? {
      match c.get(f.link) {
        Ok(resp) => Some(app.Msg.Titled(id: f.id, title: app.page_title(resp.body.to_str_lossy())))
        Err(_) => None
      }
    }
    var r = http.router()
    ui.host(app.app(), title: "Reading list", css: app.CSS, commands: ui.commands(os.tasks, app.plan, fetch)).mount(r)
    http.server(os.net.listen(":8080")?, r).serve()?
  }
  ```

  `allow` answers None to apply a Msg and Some(reason) to refuse it
  (decision 0787; "" refuses without a reason). It works without `auth`
  (the principal is then ""): a Msg it refuses is logged as refused and
  counted in the reply, so it is also the place for server-side
  validation that should show (`data-xo-refused`). The reply's
  `refusals` name each refused seq and its reason, the log entry keeps
  it, and the runtime shows the latest reason in each `ui.refusal()`
  element of the page (and as `data-xo-refused-reason` on the root
  element) until a later Msg of the page is accepted.
- `update` and `view` are fn types without `uses`, so the checker
  refuses a clock, randomness or I/O in them; an invalid Msg should leave
  the model as it is, which is also the server's validation.
- Views: text and attribute values are always escaped (std/html); there
  is no raw HTML. A tag or attribute name is lower case letters, digits
  and `-` starting with a letter; `script`, `style`, `iframe`, `object`
  and `embed`, and attribute names starting with `on`, fault at render
  (events are `on`, which the client runtime reads). A URL attribute
  (`href`, `src`, `action`, `formaction`) whose scheme is not http,
  https, mailto or tel (or relative) renders as
  `about:invalid#xo-unsafe`. Void elements have no closing tag.
- `page` renders a whole document: the view in `<div id="xo-ui">`, so
  it reads before any script, and `PageState` as JSON (HTML escaped with
  `json.html_escape`, so a model's text cannot end the element) in
  `<script type="application/json" id="xo-state">`.
- `page` puts `css` in a `<style>` element in the head, with `<` written
  as the CSS escape `\3c ` so the text cannot end the element; the view
  root carries `data-xo-sync` with the sync URL.
- `host` keeps a Server behind a Mutex. `mount` adds `GET prefix/` (the
  page for the server's model), `GET prefix/_xo/ui.js` (the runtime) and
  `POST prefix/_xo/sync`: an `Up` as JSON, answered with a `Sync` (the
  reply, the server's version and the view rendered for its model). Sync
  takes only `Content-Type: application/json` (415 otherwise; a
  cross-site form cannot send it without CORS) and a body that decodes
  as an `Up` (400 otherwise); `?thin=1` leaves the log entries out,
  `?model=1` adds the server's model, and `?view=0` with `?model=1`
  leaves the rendered view out (`html` is ""): the browser runtime sends
  it once its wasm client has loaded and renders the model itself.
  `GET prefix/_xo/live` is a websocket (std/websocket's same-host Origin
  rule) that sends the server's version as text at once and after each
  sync that changed it; a connection has one pending notice at most, so a
  slow client is never queued behind. With `?push=1&q=QUERY` (decision
  0689) each later notice is instead the new view as JSON, `{"ver", "html",
  "seen", "build", "q"}`, the view rendered for the page's query QUERY:
  rendered and encoded once per version and view (query and, with redact,
  the principal's seen digest), the same text for every page showing it.
  The page's root carries `data-xo-live` with its path.
- The runtime sends the Msg of an `on` event for `click`, `submit` and
  `change` (a `field` placeholder filled from the form's field, or the
  element's own value; "" when absent; a checkbox's is "on" or ""; a
  `submit` resets the form once the server acknowledges its Msg and did
  not refuse it, so a refused submit keeps what was typed (decision
  0787; a form whose Msg waits offline keeps its input until the sync;
  an `on_user` submit resets at once), keeps its client id in
  sessionStorage and its next seq and unacknowledged Msgs in localStorage
  under that id (so they survive going offline and reloads; each tab is
  its own client, and a new tab adopts the queue of a tab that closed,
  or was not seen for 10 minutes), syncs after each event, when the live websocket announces
  a version past its own (a thin page asks for views with `push=1` and
  shows a newer pushed view at once instead, syncing only while Msgs wait,
  a sync is in flight or its query has changed), every 2 s while the page is visible and the
  websocket is down (every 30 s while it is up), when it becomes visible
  and when the browser comes back online; the websocket reconnects with
  backoff from 1 s to 30 s, and replaces the view when the server's changed (not while a
  non-empty input or textarea in it has focus). The html element carries
  `data-xo-pending` while Msgs wait and `data-xo-offline` after a failed
  sync, for the app's CSS. A view that arrives while the pointer is down
  waits until it is up (at most 1 s), and while a page script has set
  `data-xo-hold` on the html element (a drag that moves rows itself) it
  waits however long: the last one shows at the next pointerup or the
  next view after the attribute is gone.
- The predicting client (decision 0659 stage 3): an App's client program
  is a `main` that calls `client_main(os.stdio, app)`, built with
  `--targets=wasip1/wasm` and passed to `host(client: bytes)`: built with
  the server by `embed.build(package, "wasip1/wasm")` (decision 0663),
  or read from a file. `mount` then serves it at `GET prefix/_xo/app.wasm`
  and the page's root carries `data-xo-wasm`. The runtime compiles it
  once and, on each event and each sync reply, runs it with a `ClientIn`
  (the server's model from `?model=1` and the queued Msgs) and shows the
  `ClientOut`: `predict` folds the pending Msgs over the model, leaving
  out those `confirm` marks (as `Replica.model()`), and renders the view.
  The html element carries `data-xo-awaiting` with their count. If the
  module fails to load or run, the runtime stays a thin client.
- The module is served gzipped (compressed once when the host is made)
  to a request whose Accept-Encoding accepts gzip, with `Vary:
  Accept-Encoding`, `Cache-Control: no-cache` and an ETag (the quoted
  first 32 hex digits of its SHA-256); a matching `If-None-Match` gets a
  304. The page's head preloads it (`<link rel="preload" as="fetch"
  type="application/wasm" crossorigin="anonymous">`), and the runtime
  compiles it with `WebAssembly.compileStreaming` where the browser has it.
- A Msg for which `confirm` is true (a payment, a booking: the server's
  to decide) is sent like any other but never predicted: `model()` leaves
  it out and `awaiting()` lists it until the server's log has it, so a
  view shows it as waiting and never as done.
- The server applies a client's Msg only when its seq is the next one
  (a duplicate or one after a gap is skipped; the client sends it again)
  and appends it to the log at version `version() + 1`. A reply carries
  the client's last applied seq (`acked`), so `outbox` stops resending
  what the server has, and at most `max_batch` entries after the
  client's version. A client older than the kept log (after `compact`)
  or ahead of it gets a `Snapshot` with the last seq of its own the
  snapshot includes.
- A replica applies only the entry after its version, drops its own
  confirmed Msgs from pending, and shows pending Msgs folded over the
  confirmed model; a refused entry advances its version and drops the
  Msg from pending without applying it. Client ids are trusted in this step; per-Msg
  authorization is decision 0659 stage 4.
- A new view is patched into the page, not swapped in: a node that
  matches (same tag, and the same `data-key` or `id` when it has one) is
  kept and updated, so what the view does not describe survives: focus,
  the text of the input being typed in, scroll positions inside the
  view, an open `<details>`, a selection. Give list items a `data-key`
  so a reordered list keeps its nodes. A patch waits while a pointer is
  down (until the click has run, at most a second), so a press on a
  link or button is never lost.
- A same-origin link to another std/ui page is followed without a full
  load (decision 0668): the runtime fetches the page, pushes a history
  entry, patches the head and body in and starts the new page's own sync,
  socket and queue; back and forward do the same and restore the scroll
  position. A link with `data-xo-reload`, a `target`, `download` or a
  modifier key, and a reply that is not a std/ui page, load normally. A
  page left with Msgs not yet acknowledged keeps sending them to its own
  endpoint in the background until they drain.
- The page layer (decision 0670): a server page whose body carries
  `data-xo-page` and loads the runtime (`ui.plain(title, body, css:,
  prefix:)`, or by hand with `ui.serve_runtime(r, prefix:)` and
  `ui.runtime_url(prefix)`) is taken over like an App page. GET forms
  submit in place and push the URL; `data-xo-submit-on-input="MS"`
  submits after MS ms of no input, replacing the history entry. POST
  forms follow a 303 to the next page and show a 422 in place.
  `data-xo-frame` on an element with an id makes it a frame, and a link
  or form with `data-xo-frame="ID"` patches only that element.
  `data-xo-action="replace"` replaces the history entry. A page without
  the runtime, or with another build of it, is a full load.
  While a navigation or form waits, the root element carries
  `data-xo-busy` and `aria-busy`, a POST form's buttons are disabled, and
  after 150 ms a bar (`#xo-progress`, color `--xo-progress`) shows at the
  top.
- The runtime and the client are served at content stamped URLs
  (`?v=`), cached for good; the page's `data-xo-build` and each sync
  reply's `build` name them, and a page that sees another build sets
  `data-xo-stale` and reloads once nothing waits to be sent and no
  input is being typed in.
- A sync that sends no Msgs from a page already at the current version
  answers `same: true` with no HTML and no model, and the page keeps
  what it shows: an idle poll is about 100 bytes, not the whole view.
- Server Msgs: `Server.apply(msg)` and `Host.apply(msg)` apply a Msg of
  the server's own (data loaded from a database or queue, a timer) as the
  next seq of the client id `SERVER_CLIENT` ("~server"), logged like any
  other, so every replica applies it in order; `allow` is not asked, and
  `Host.apply` wakes the live pages. A sync naming `SERVER_CLIENT` is 400.
  A host keeps `keep` log entries (default 10000; 0 keeps all): once the
  log holds twice that many it compacts, and a page older than the log
  catches up through a snapshot. With `auth`, `signin_url` sends a page
  request without a principal to that URL (303) instead of 401; a sync
  still answers 401.
- Scopes in a Host (decision 0686 plan step 3). `scope_of(path,
  principal)` gives the scope a page belongs to (None: 404): a room
  from the path (`/room/5`), a scope per user from the principal. The
  query never chooses a scope (it is tab state, which the client may
  render itself). With scope_of the Host serves every path under its
  prefix, and a page names itself to its sync and live requests
  (`?page=`), which get the scope that page gives their principal, so a
  client reaches only scopes its own pages could. Each scope has its own
  log, versions and live connections; an instance holds at most
  `max_scopes` (the least recently used without a live page is dropped
  and read from the store again when next used). `apply`, `try_apply`
  and `model` take a scope (the Host's own by default). A Bus subscriber
  hears (scope, version) for every scope.
- Scoped logs in a store (decision 0686, Proposed; stage 1). A Host
  keeps its log in a `Store` under the key `scope` and hears other
  instances' appends on a `Bus`; by default a memory store and an
  in-process bus of its own, which is one instance as before. Hosts
  given one store and one bus act as one App behind a load balancer: any
  of them takes any sync, each Msg is logged once (a client's seq and
  principal are in its entries), live connections on every instance
  hear every change, and versions name one history. The store's one
  atomic operation is `append`, a conditional create (the batch is
  written only if the log ends at `after`); a Scope that loses the race
  reads the winner's batch and runs its Msgs again. A sync without Msgs
  answers from the instance's copy, which the bus keeps current, without
  the store; a new instance reads the store once on first use, from its
  snapshot when it has one. Compaction (`keep`) writes a snapshot, and
  the store may then drop the batches it covers. Store and Bus take an
  effect parameter: a Host or Scope performs what its store and bus
  perform, so a memory Host stays `sync` and a networked store's `net`
  reaches only the code that uses it. `host` is one instance in memory;
  `host_with(app, store, bus, scope:)` names the store and bus.
  `dir_store(fs, dir)` keeps each scope in a directory (a file per batch
  named by its `after`, `snapshot.json`): an append takes the scope's
  file lock, checks the log ends at `after` and renames the batch into
  place, so processes on one host share it. `sql_store(db, table)`
  keeps every scope in two tables (`table`, `table_snap`, created if
  missing; table is a-z, 0-9 and _): an append is an INSERT keyed by
  (scope, after) after a check that the log ends at `after`, so a race
  is a lost append; instances on any number of hosts share it. A change
  takes up to 100 lost races before it fails. `object_store(objects,
  prefix)` keeps scopes in a bucket through four calls a program writes
  over its SDK (`Objects`: `create` writes only a new key, S3's PUT with
  `If-None-Match: *`, false on 412 or 409; `put`; `get`, None when
  missing; `list`, the keys with a prefix after a start key, every page):
  an object per batch named by the scope in hex and its zero padded
  `after`, so a writer appending at the end of the log it read creates a
  free name exactly when the log still ends there, with no lock, and one
  snapshot object per scope. Batches stay after a snapshot (a deleted
  name could be taken again by a writer that had not seen it: a bucket
  lifecycle rule must not expire them); readers start at the snapshot's
  batch. `pg_bus(db, tasks,
  clock)` carries notices by Postgres NOTIFY on `channel` and one
  LISTEN connection per instance, started by the first subscribe;
  after each LISTEN (the first, and each reconnect a second apart) the
  subscribers hear -1: notices sent meanwhile are lost, so the Host
  reads the store before it trusts its copy, and its live pages are
  sent the version it then holds. A `Scope` is the store-backed
  Server, usable without a Host.
- Leases (decision 0686 item 6). With `lease:` an instance whose
  group-commit batch loses an append race takes a lease on that scope,
  kept in the store for `term_ms` and renewed while it serves; the other
  instances forward that scope's syncs to the holder (`forward` to its
  `me`) while the lease lasts, so one instance appends and batches.
  Appends stay conditional: an instance that has not seen the lease or
  cannot reach its holder still writes correctly. Off unless given.
- Commands (decision 0692, Proposed). `commands(tasks, of, run)` names
  the side effects a Msg asks for: `of(model, msg)` plans them from the
  model before the Msg (a pure function, like update), `run(c)` performs
  one in a task of `tasks` and may answer a Msg, which the Host applies
  as a server Msg (`SERVER_CLIENT`) so every replica sees it. The Host
  plans for each Msg it commits (refused Msgs plan none) and runs them
  after the append, on the instance that committed it: with several
  Hosts on one store each command runs once, also after a lost race
  (the winner's Msgs are not the loser's to run). At most once: a crash
  before a command finishes loses it. Clients and `predict` never plan
  or run commands. A Host's type carries the commands' effects (`cx`),
  so `try_apply` and the sync handler perform them.
- Tab state (decision 0672, Proposed; prototype). `with_url_view` gives
  the App a view that also reads the page's query: a filter, a sort, a
  selected row or a step lives in the URL, so reload, back and forward
  and a shared link show it, and the server renders it on a first load.
  A link or a GET form changes it: with the App's client loaded, the
  runtime renders the same page's new query itself (no fetch; the server
  would render the same from the same model) and changes the URL; a thin
  client fetches the new URL and morphs the page (0670), keeping its
  queue. The shared model is not touched and no other viewer hears of it. The page, each sync (`Up.query`,
  the page's `location.search` without the "?") and each prediction
  (`ClientIn.query`) render with that query; a query that does not parse
  reads as empty, and an App without `url_view` ignores it.
- Paths (decision 0787). `with_path_view` gives the App a view of the
  page's path under the Host's prefix ("/" at the prefix itself,
  "/item/1" at prefix/item/1) and its query. The Host then serves the
  page at every path under its prefix (routes registered before `mount`
  match first), and the page's root carries `data-xo-base` (the prefix).
  The path rides in the query as `PATH_KEY` (`xo-path=%2Fitem%2F1&...`):
  the runtime adds it to each sync, live socket and prediction, and the
  view, `subset` and a `with_user` view never see the key. A link to
  another path is fetched and morphed by the page layer (0670); a link to
  the same path with another query renders locally as with
  `with_url_view`. For a path it does not know, a view answers
  `not_found(page)` (it marks the root element `data-xo-status="404"`; a
  text page is wrapped in a div): the Host sends that page with status
  404 (task #1507), and the page layer loads a 404 link in full.
  `with_user_path_view` is `with_user` whose view also gets the path
  (task #1508): per-user state on an App with detail pages, every path
  served; a plain `with_user` view gets the query only.
  An App with detail pages and a draft per user (`with_user_path_view`,
  task #1508):

  ```
  fn page(m: Model, d: Draft, path: Str, q: url.Values) -> ui.Html {
    if path == "/" {
      return ui.el("main", [], [list(m), ui.el("p", [], [ui.text("draft: ${d.text}")])])
    }
    let id = Int.parse(path.trim_prefix("/item/")) ?? -1
    match m.items.find(fn(i) { i.id == id }) {
      Some(i) => ui.el("main", [], [ui.el("h1", [], [ui.text(i.title)]), ui.el("a", [ui.attr("href", "/")], [ui.text("Back")])])
      None => ui.not_found(ui.el("main", [], [ui.el("h1", [], [ui.text("Not found")])]))
    }
  }

  ui.app(initial(), update, view).with_user_path_view(Draft{text: ""}, draft_update, page)
  ```

  `/item/3` shows item 3 to every principal; each principal sees its own
  draft on `/`; `/item/99` is answered 404.
- `flag(name, on)` (decision 0787) is a boolean attribute (checked,
  disabled, selected, required, hidden, open): `name=""` when on, left out
  when not. The runtime's morph keeps a checkbox's, radio's and (outside
  a focused select) an option's live state in step with the attribute.
- Server fields (decision 0659 point 5, decision 0719; task #200). A
  model field marked `server` never reaches a client: pages, syncs,
  live pushes, replayed Msgs, event attributes and predict carry the
  public encoding (`json.encode(v, public: true)`, every server field
  left out at every depth; a client decodes it with the defaults), and
  the store keeps the full encoding. A `with_user` state goes out the same
  way (the page's state and each sync's), while the server's copy keeps
  its server fields across acts. What a client sends (a sync's Msgs, a
  user act, a room input) is read as a client's copy: a server field it
  names is left at its default, so only the server's own Msgs (`apply`)
  set one. update and view are pure, so they
  cannot read or write a server field; `with_server(serve)` runs
  `serve(model, msg)` after update for each Msg the server applies
  (receive, apply, compaction and replay alike), never in a client or
  predict, and it may read and write server fields. `App`, `Server`,
  `Scope` and `Host` carry serve's effects as their last effect
  argument (`sx`, `()` without with_server); spellings that leave every
  effect argument out still compile (core 6.2).
- User state (decision 0672, Proposed; prototype). `with_user(init,
  update, view)` gives each principal a `U` of its own (a draft, a cart,
  settings), the same on every device it signs in on and never shown to
  another principal. `on_user(event, act)` sends a `UA` to it: the
  runtime queues user acts apart from shared Msgs, with their own seqs,
  and sends them in the sync's `user` part (`UserUp{ver, msgs}`); the
  reply's `user` (`UserDown{ver, acked, state, forgotten}`) carries the state as
  JSON text. The server applies each act once, in seq order, with
  `update(shared model, state, act)`; an act that does not decode is
  acknowledged and changes nothing. The Msgs it returns are applied to
  the shared model as the principal's, each through `allow`, at most
  once (a failure of the shared apply after the user state was written
  drops them). Each principal's state is its own scope in the Host's
  store (`~user/` and the principal) with its own log and `keep`; a
  change wakes that principal's live pages only (a `u<ver>` message, or
  a pushed view with `uver`). The view renders the shared model
  (redacted), the state and the page's query. A Host given user state
  and no `auth` faults. The wasm client predicts shared Msgs only: a
  user act shows when its sync returns.
- Principals and authorization (decision 0664, stage 4a). With `auth`,
  every route asks it for the request's principal (an id string; roles
  live in the model) and answers 401 when it gives None. A client id
  belongs to the principal of its first sync (`receive_as`); a sync for
  it under another principal is 403. `allow(model, principal, msg)`, pure,
  runs before `update`: a refused Msg is acknowledged, logged as a
  refused entry (it takes a version and leaves the model as it was) and
  counted in the reply's `refused`. `redact(model, principal)`, pure,
  shapes every model and view a principal receives (the page, a sync's
  `model` and `html`); a host with `redact` sends no log entries.
  `subset(model, query)`, pure (decision 0694), runs after `redact` with
  the page's query: each page receives only the part of the model its
  query asks for (the page, a sync, a live push), no log entries are
  sent, the digest below is per principal and query, and the page's
  root carries `data-xo-subset` (its runtime syncs on a query change
  instead of rendering it locally). With
  `redact` each viewer's page and sync carry the digest of what that
  principal is shown (`data-xo-seen`, `Sync.seen`; a SHA-256 prefix of
  the redacted model's JSON), which the runtime sends back as `Up.seen`:
  a sync without Msgs whose digest still matches answers `same` with the
  new version, however far the version moved, and a live connection is
  told of a new version only when its principal's view changed. A change
  costs the request that made it one channel send per live connection;
  each connection's own task computes its principal's digest, outside
  every lock (versions that come while it is busy fold into one). Another user's change then costs a
  viewer nothing (decision 0672's baseline: 199 of 199 viewers woken and
  1.2 KB each at 200 users before, none after). The
  runtime marks the html element `data-xo-signed-out` on a 401 (the queue
  is kept), drops its queue and client id and reloads on a 403, and sets
  `data-xo-refused` to a reply's refused count.
- Tested by std/ui_test.xo: escaping, URL and page cases, prediction and
  confirmation, duplicates and gaps, an overturned prediction (four
  clients reserving three seats offline), a snapshot after compaction,
  and convergence of 4 to 5 replicas over a simulated network with loss,
  delay, reordering and offline stretches, with and without compaction,
  and as a property over any seed; the host's routes, prefixes, refused
  content types and bodies. examples/ui-todo is a shared todo list with
  three seats, checked in a browser on 2026-11-15: two clients, a form
  submit, a click, offline queueing and reconnect, a reload, no sideways
  scrolling at 390 px; with the live websocket another tab saw each add
  in 1 to 10 ms (about 1.7 s by polling) and a reconnect's queued work in
  102 ms (1,147 ms).

- Real-time rooms (decision 0695) are for games and other state that
  moves on a clock, apart from Hosts: a room's state lives in one task
  of the instance serving it, steps `hz` times a second through
  `step` with the tick's `RoomEvent`s (joins, leaves and inputs in
  arrival order), and goes to the store only as a snapshot every
  `snapshot_ms` and when the room closes, `idle_ms` after its last
  player leaves; a room opened again starts from its snapshot. A late
  tick is counted in `stats().late` and the next starts at once (no
  burst to catch up). Each player is sent `view(state, player)` as a
  binary frame (`room_frame`: a kind byte, the tick and the ack, the
  newest input seq of the connection the state includes, as uvarints,
  then the whole view or a delta from the bytes last sent, whichever is
  smaller); a connection's outbox holds one frame, so a slow connection
  skips to the newest. Inputs are JSON text messages `{"s": seq, "i":
  input}`. `mount` serves the websocket at `prefix/_xo/room?room=NAME`
  (`auth` names the player or answers 401, `room_of(name, player)` maps
  the name to a room key or answers 404) and `prefix/_xo/room.js`,
  whose `xoRoom(url, onframe)` reconnects, rebuilds each view and calls
  `onframe(view, tick, ack)`; its `send(input)` answers the seq. One
  instance serves a room: route a room's connections to one instance.
  Tested by std/ui_test.xo (a frame's delta reads back to its view; a
  room steps on its tick, sends each player its view and ack, and
  starts again from its snapshot); examples/ui-arena is a canvas game
  with a load client (decision 0695 has its measurements).

## 87. std/brotli

Brotli (RFC 7932, decision 0666), a port of github.com/andybalholm/brotli
v1.2.2 (MIT, itself a translation of Google's C reference): its static
dictionary and tables are generated by scripts/genbrotli from the Go
module's. Pure but for `responses` (a merged module), outside xo's own
build (it imports std/http; std/http does not import it). It has `decode`,
`encode`, the streaming `Compressor` and `Decompressor`, and the
`responses` middleware (decision 0674).

```xo
fn decode(data: Bytes, max_size: Int = 1073741824) -> Bytes ! BrotliErr  // io.ReadAll(brotli.NewReader(...))
struct BrotliErr { msg: Str }
fn encode(data: Bytes, quality: Int = 6, window: Int = 0) -> Bytes       // NewWriterOptions(w, {Quality, LGWin}), Write, Close
struct Compressor                                                         // Writer; @move_only
fn compressor(quality: Int = 6, window: Int = 0) -> Compressor            // NewWriterOptions (NewWriter, NewWriterLevel)
fn (var s: Compressor) write(data: Bytes) -> Bytes                        // Write: the output ready so far
fn (var s: Compressor) flush() -> Bytes                                   // Flush: all written so far, to a byte boundary
fn (var s: Compressor) finish() -> Bytes                                  // Close; @moves
struct Decompressor                                                       // Reader; @move_only
fn decompressor(max_size: Int = 1073741824) -> Decompressor               // NewReader, bounded
fn (var z: Decompressor) write(data: Bytes) -> Bytes ! BrotliErr          // the meta-blocks the input completes
fn (var z: Decompressor) finish() -> Bytes ! BrotliErr                    // the rest, or decode's error; @moves
fn responses(min_size: Int = 1024, quality: Int = 5) -> fn(http.Request, http.Next) -> http.Response  // HTTPCompressor: br by http.encoded_responses
```

A `Compressor` compresses a stream given in pieces, as andybalholm's Writer
does, with no I/O of its own: each call returns the compressed bytes it
made (`write` often none: input is compressed a block at a time).
`flush` compresses what was written and adds an empty meta-block to
reach a byte boundary, so a decoder can return everything so far.
`finish` ends the stream; the encoder is moved, and a call after it does
not compile. The concatenation of the outputs is byte for byte the
Writer's for the same Write, Flush and Close calls (the corpus replays
andybalholm's streams written with Flush at every quality), and one
`write` then `finish` is `encode`. Reset and the matchfinder encoders
(NewWriterV2) are not planned.

A `Decompressor` decodes a stream given in pieces, as andybalholm's
Reader does, with no I/O of its own. `write` returns the output of each
meta-block its input completes (a meta-block's output comes whole; its
input is held until then, in Go's 32 KiB pieces), and `finish` the rest.
The concatenation of the outputs is `decode`'s for the whole input, and
an error is `decode`'s, given by the first call that can know it (input
past the last meta-block at that write, `unexpected EOF` at `finish`);
after an error each call gives it again. It holds a meta-block's input,
the window and the meta-block's output, not the stream: the straight
line decoder runs from a checkpoint at each meta-block and goes back to
it when the input runs out, retrying once the input has doubled. Checked
against `decode` on every corpus stream and 900 damaged ones written in
pieces of 1 to 33,000 bytes, and on 16 MB of output in 64 KiB writes
under 4 MB of heap.

`encode` compresses `data` at `quality` 0 to 11 (6 is andybalholm's
DefaultCompression, 11 the smallest output) with a window of `window`
bits, 10 to 24, or 0 for Go's default (22). Its output is byte for byte
what andybalholm's Writer gives for one Write and Close with those
options, at every quality: the fast paths of 0 and 1, the hashers
of 2 to 9 with the static dictionary search, and the Zopfli search of
10 and 11 with their block splitting and context modeling. A quality
outside 0 to 11, or a window other than 0 and 10 to 24, is a fault.
Checked against andybalholm at every quality on its round trip inputs
and the corpus's streams written without a Flush (std's tests and
testdata/corpus/brotli).

`decode` reads one Brotli stream and returns its bytes, an error past
`max_size` bytes of output (`brotli: output exceeds max_size (N bytes)`).
The large window extension, which Go's NewReader does not enable, is
`brotli: WINDOW_BITS`. A malformed stream fails with Go's text,
`brotli: ` and the decoder's code (`PADDING_1`, `HUFFMAN_SPACE`,
`BLOCK_LENGTH_1`, `DISTANCE`, ...), at the same point Go finds it; one
that ends early with `unexpected EOF`; bytes after the last meta-block
with `brotli: excessive input`. The decoder keeps Go's ring buffer sizes
and the 32 KiB pieces its Reader reads, which decide between
`BLOCK_LENGTH_1` and `BLOCK_LENGTH_2` for a command that runs past its
meta-block. Checked against andybalholm on its streams at every quality
and window size, flushed part way, and on 2,500 damaged streams (std's
tests and testdata/corpus/brotli).

## 88. std/htmlparse

golang.org/x/net/html's tree builder (decision 0570), over std/htmltok: the HTML5 tree construction algorithm on a
text in memory, Go's Render, and Go's tree editing and walking on node indexes.

```
enum NodeType { Error, Text, Document, Element, Comment, Doctype, Raw }
struct Attr { namespace: Str, key: Str, val: Str }
struct Node { typ: NodeType, data: Str, namespace: Str, attrs: List[Attr], parent: Int, first_child: Int, last_child: Int, prev: Int, next: Int }
struct Tree { nodes: List[Node], root: Int }
struct ParseErr { msg: Str }
struct RenderErr { msg: Str }
fn parse(text: Str) -> Tree ! ParseErr                                     // Parse, scripting on
fn parse_with(text: Str, scripting: Bool) -> Tree ! ParseErr               // ParseWithOptions
fn parse_fragment(text: Str, context_namespace: Str, context_tag: Str) -> Tree ! ParseErr
fn parse_fragment_with(text: Str, context_namespace: Str, context_tag: Str, scripting: Bool) -> Tree ! ParseErr
fn (t: Tree) render() -> Str ! RenderErr                                   // Render of root's children
fn (t: Tree) render_node(n: Int) -> Str ! RenderErr                        // Render of one node
fn (t: Tree) dump() -> Str                                                 // html5lib's tree format
fn escape(s: Str) -> Str                                                   // EscapeString
fn (t: NodeType) display() -> Str                                          // NodeType.String: "ElementNode"
fn (var t: Tree) new_node(typ: NodeType, data: Str) -> Int                 // &Node{Type, Data}, unattached
fn (var t: Tree) insert_before(parent: Int, c: Int, old: Int)              // InsertBefore (old -1: last)
fn (var t: Tree) append_child(parent: Int, c: Int)                         // AppendChild
fn (var t: Tree) remove_child(parent: Int, c: Int)                         // RemoveChild
fn (t: Tree) ancestors(n: Int) -> List[Int]                                // Ancestors
fn (t: Tree) child_nodes(n: Int) -> List[Int]                              // ChildNodes
fn (t: Tree) descendants(n: Int) -> List[Int]                              // Descendants, pre-order
```

A Node's links are indexes into `Tree.nodes`, -1 for none (Go's nil). `data` is an element's tag name (lower cased,
svg's camel case adjustments), a text or comment's text, a doctype's name (its identifiers are the attributes `public`
and `system`); `namespace` is "" for html, `math` or `svg`. A fragment's nodes are the children of `root`. A parse
whose open elements nest deeper than 512 is a `ParseErr` with Go's text.

The edits are Go's node.go (2026-11-16): `insert_before` and `append_child` take a node attached to nothing and fault
with Go's panic text otherwise (`html: InsertBefore called for an attached child Node`); `remove_child` faults when
the node is not the parent's child and leaves it in `nodes`, detached, to be added again. The walks (iter.go) return
node indexes: `ancestors` from the parent up, `child_nodes` in order, `descendants` in document order without the
node itself. Tests: the html5lib tree-construction files and a differential against x/net v0.62.0
(internal/stdtest/testdata/corpus/htmlparse), Go's parse, render and iter tests (std/htmlparse_test.xo).

## 89. std/grpchealth

The gRPC health checking service, `grpc.health.v1.Health` (decision 0546 item 5): a port of grpc-go v1.79.2's
`health` package, served on a `grpc.Server` (section 68) and called with a `grpc.Client`. Statuses are per service
name; "" is the server as a whole, SERVING from the start. Interop with grpc-go's health server and client in every
pairing: TestGrpcHealthInterop (internal/stdtest/testdata/grpchealth).

```xo
enum ServingStatus { Unknown, Serving, NotServing, ServiceUnknown, Other(n: Int) }  // Other: a number the enum does not name
fn (s: ServingStatus) number() -> Int
fn (s: ServingStatus) name() -> Str          // SERVING, NOT_SERVING, ... as grpc-go prints them
fn status_of(n: Int) -> ServingStatus
const CHECK: Str                             // "/grpc.health.v1.Health/Check"; LIST and WATCH likewise
// the server
fn new() -> Health                           // grpc-go's health.NewServer
fn (h: Health) set_serving_status(service: Str, status: ServingStatus)
fn (h: Health) shutdown()                    // every service NOT_SERVING; later sets ignored until resume
fn (h: Health) resume()                      // every service SERVING; sets taken again
fn (h: Health) check(service: Str) -> ServingStatus ! grpc.Status
fn (h: Health) list() -> Map[Str, ServingStatus] ! grpc.Status
fn (h: Health) register(var s: grpc.Server)  // serves Check, List and Watch
// the client
fn check(c: grpc.Client, service: Str, timeout: Duration? = None) -> ServingStatus ! grpc.Status
fn list(c: grpc.Client, timeout: Duration? = None) -> Map[Str, ServingStatus] ! grpc.Status
fn watch(c: grpc.Client, service: Str, f: fn(ServingStatus) -> Bool) -> () ! grpc.Status
```

- Check of a service never set is `NotFound` "unknown service"; List of more than 100 services is
  `ResourceExhausted` (grpc-go's maxAllowedServices).
- Watch sends the service's status at once (SERVICE_UNKNOWN for one never set), then each change; a repeat of the
  last status sent is not sent again, and between two sends only the newest status is kept. The client's `watch`
  calls `f` with each status until `f` returns false (the call then ends OK) or the server ends the stream.
- A `Health` value shares its state between copies: register it on a server and keep it to set statuses.
- Not yet: the client side health checking of grpc-go's service config (`healthCheckConfig`), which needs
  service config and load balancing (std/grpc has neither).

## 90. std/grpcreflect

gRPC server reflection, `grpc.reflection.v1.ServerReflection` and its `v1alpha` twin (task #236): a port of grpc-go
v1.79.2's `reflection` package. A server lists its services and serves the FileDescriptorProtos of the files it was
given (std/protodesc), so grpcurl and grpc-go's reflection client can call it without the .proto files. Interop with
grpc-go's reflection server and client in every pairing: TestGrpcReflectInterop
(internal/stdtest/testdata/grpcreflect).

```xo
const METHOD: Str                            // "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo"; METHOD_ALPHA the v1alpha one
fn register(var s: grpc.Server, files: List[protodesc.FileDesc])   // v1 and v1alpha; lists the services registered before it and itself
fn new(files: List[protodesc.FileDesc], services: List[Str]) -> Reflection
fn (r: Reflection) serve(recv: grpc.Recv, send: grpc.Send) -> () ! grpc.Status   // one ServerReflectionInfo stream
fn (r: Reflection) answer(req: Request, sent: Set[Str]) -> (Answer, Set[Str])
enum Request { FileByFilename(name: Str), FileContainingSymbol(symbol: Str), FileContainingExtension(containing_type: Str, number: Int),
               AllExtensionNumbersOfType(type_name: Str), ListServices, Empty }
enum Answer { Files(files: List[Bytes]), ExtensionNumbers(base_type: Str, numbers: List[Int]), Services(names: List[Str]), Error(code: Int, message: Str) }
fn encode_request(host: Str, req: Request) -> Bytes
fn decode_request(b: Bytes) -> (Str, Request) ! grpc.Status
fn encode_response(host: Str, original: Bytes, a: Answer) -> Bytes
fn decode_answer(b: Bytes) -> Answer ! grpc.Status
// the client: one question on its own stream
fn ask(c: grpc.Client, req: Request, host: Str = "") -> Answer ! grpc.Status
fn list_services(c: grpc.Client) -> List[Str] ! grpc.Status
fn file_by_filename(c: grpc.Client, name: Str) -> List[protodesc.FileDesc] ! grpc.Status
fn file_containing_symbol(c: grpc.Client, symbol: Str) -> List[protodesc.FileDesc] ! grpc.Status
```

- A file answer is the file asked for and its imports breadth first, as grpc-go's FileDescWithDependencies: the
  first always, the others only when the stream has not had them. An import not among the files is left out.
- A symbol is any full name a file declares: message, nested message, enum, enum value (scoped beside its enum),
  field, oneof, extension, service or method. Unknown names, files and extensions answer error code 5 "proto: not
  found"; extension numbers are sorted. Services are listed sorted.
- A request with no question ends the stream `InvalidArgument` "invalid MessageRequest: <nil>". The host a request
  names comes back as the response's valid host, and the request itself as its original request.

## 91. std/pty

Pseudo-terminals (decision 0740, task #691): open a master and slave pair, start a child with the slave as its
controlling terminal, resize it, and switch its line discipline between raw and cooked. Xo's own API in the shape of
github.com/creack/pty v1.1.24 (Open, Start, StartWithSize, Getsize, Setsize, InheritSize) and golang.org/x/term
(MakeRaw, Restore); creack's tests are ported in std/pty_test.xo. `uses proc`, as spawning a child.

```xo
struct Pty {}                       // the master side; a handle, copies share it
struct Size { rows: Int, cols: Int, x_pixels: Int = 0, y_pixels: Int = 0 }
enum Attach { All, ControllingOnly }
struct RawState {}
fn open(p: Proc) -> (Pty, Str) ! ProcErr uses proc   // the master and the slave's path
fn spawn(p: Pty, cmd: Cmd, attach: Attach = Attach.All, size: Size? = None) -> Child ! ProcErr uses proc
fn start(proc: Proc, cmd: Cmd, attach: Attach = Attach.All, size: Size? = None) -> (Pty, Child) ! ProcErr uses proc
fn (p: Pty) read(max: Int) -> Bytes? ! ProcErr uses proc    // none at the end
fn (p: Pty) write(data: Bytes) -> () ! ProcErr uses proc
fn (p: Pty) set_read_deadline(clock: Clock, t: Time?) uses clock
fn (p: Pty) size() -> Size ! ProcErr uses proc
fn (p: Pty) set_size(s: Size) -> () ! ProcErr uses proc
fn (p: Pty) set_raw(on: Bool) -> () ! ProcErr uses proc
fn (p: Pty) close()
fn inherit_size(from: Stdio, to: Pty) -> () ! ProcErr uses (stdio, proc)
fn make_raw(io: Stdio) -> RawState ! ProcErr uses stdio
fn (s: RawState) restore() -> () ! ProcErr uses stdio
```

- `open` is posix_openpt(O_RDWR | O_NOCTTY), grantpt, unlockpt and ptsname; the master is close-on-exec. The slave
  stays open in the Pty until the first `spawn` takes it (on macOS the master's window size and termios calls fail
  with ENOTTY until the slave has been opened once).
- `spawn` gives the child a new session (so `Child.kill_group` reaches it) and the slave as its controlling terminal.
  `Attach.All` puts the slave on its standard input, output and error too; then `Cmd.stdin(data)` and `merge_stderr`
  are `ProcErr.Io` "a pty child's standard streams are the terminal". `Attach.ControllingOnly` leaves the standard
  streams as the Cmd sets them (pipes by default): a child reads a password from /dev/tty while its output is read
  with `Child.read`. With a size, the terminal gets it before the child starts.
- `read` returns at most `max` bytes (`max` at most 1 MiB) and none at the end, once every holder of the slave has
  closed it. The terminal discards output nobody read once the child is reaped, so read to the end before
  `Child.wait`. A deadline set with `set_read_deadline` makes a read past it a `Timeout` error; a canceled task's read
  is `Canceled`.
- `size` and `set_size` are TIOCGWINSZ and TIOCSWINSZ (the child gets SIGWINCH); `set_raw(true)` sets cfmakeraw's
  flags with tcsetattr and `set_raw(false)` restores the modes it found. `inherit_size` copies this program's
  terminal size from the first of standard input, output and error that is a terminal, an `Io` error when none is.
  `make_raw` puts this program's standard input in raw mode and `restore` puts it back.
  `make_raw` is an `Io` error when standard input is not a terminal; it works wherever `Stdio.raw_input` does,
  Windows consoles included.
- Linux, macOS, FreeBSD and Windows, on every backend. Windows uses a ConPTY (decision
  0740's second stage): the slave path is empty, `size` returns what was last set (80 by 24 at `open`), and
  `set_raw` succeeds and changes nothing. On wasm, and on Windows before 10 1809 (no ConPTY), `open` and `start`
  return `ProcErr.Io` "pseudo-terminals are not supported on this system".

## 92. std/region

A read-only range of a file of any size (decision 0754): a `Bytes` holds
under 4 GiB, a model file or one tensor of it may not. The file is
mapped in pieces of `CHUNK` bytes with `read_mapped_at`, so only the
pages a program touches are read; a `Region` is a window over the
pieces, a value, and slicing is O(1). `read_mapped`'s rule holds: the
file must not be truncated or changed in place while a `Region` (or a
`Bytes` or `View` taken from one) is alive. Where files cannot be mapped
(`maps_files` is false: Windows, wasm, the Go backend, a test's or a
wrapped `Fs`) a file up to `CHUNK` bytes is read whole and a larger one
is an error, never a silent copy of gigabytes.

```xo
const CHUNK: Int = 1073741824
struct Region {}
fn map(fs: Fs, path: Str) -> Region ! FsErr uses fs.read
fn (r: Region) len() -> Int
fn (r: Region) slice(offset: Int, n: Int) -> Region          // a fault outside r
fn (r: Region) bytes(offset: Int, n: Int) -> Bytes           // a view inside one piece, a copy across pieces; a fault for 4 GiB or more
fn (r: Region) view[T: Packed](offset: Int, count: Int) -> View[T]
fn (r: Region) u8(i: Int) -> UInt8                           // unaligned; a fault outside r
fn (r: Region) u16_le(i: Int) -> Int                         // and u32_le, u64_le, i32_le
fn (r: Region) f32_le(i: Int) -> Float32
fn (r: Region) f64_le(i: Int) -> Float
```

## 93. std/float16

The conversions of decision 0755 over `UInt16` bits, for code that holds
16 bit floats as integers (the `Float16` and `BFloat16` types of
spec/core.md 2.1 do the same as conversions). Narrowing rounds once to
nearest, ties to even; a magnitude past the largest finite value is an
infinity; widening is exact.

```xo
fn half_bits(x: Float) -> UInt16                 // IEEE 754 binary16
fn bf16_bits(x: Float) -> UInt16                 // bfloat16: the high 16 bits of a binary32
fn half_value(b: UInt16) -> Float32
fn bf16_value(b: UInt16) -> Float32
fn half_values(bs: List[UInt16]) -> List[Float32]
fn bf16_values(bs: List[UInt16]) -> List[Float32]
fn half_list(xs: List[Float32]) -> List[UInt16]
fn bf16_list(xs: List[Float32]) -> List[UInt16]
fn is_normal(b: UInt16) -> Bool                    // neither zero, infinity, subnormal nor NaN
fn is_quiet_nan(b: UInt16) -> Bool                 // a NaN with its quiet bit set
enum Float16Err { InvalidNaNValue }
fn from_nan32ps(nan: Float32) -> (UInt16, Float16Err?)   // keeps sign, quiet/signalling bit and payload
enum Precision { Exact, Unknown, Inexact, Underflow, Overflow }
fn precision_from_float32(f: Float32) -> Precision // how exactly f converts to binary16
```

## 94. std/safetensors

Reads safetensors files (an 8 byte little endian header length, a JSON
header, the tensors' bytes). `load` maps the file (std/region), parses
the header and checks it (every tensor's byte range inside the file and
equal to its shape times its element size); it reads no tensor, so a
model of any size opens at the cost of its header. Xo's own API.

```xo
const MAX_HEADER: Int = 100000000
open enum SafetensorsErr { Fs(e: FsErr), Format(msg: Str) }
struct Tensor { name: Str, dtype: Str, shape: List[Int], offset: Int, size: Int }
struct File { tensors: List[Tensor], metadata: Map[Str, Str] }
fn elem_size(dtype: Str) -> Int?                              // "F32" 4, "BF16" 2, "F8_E4M3" 1; None for F4 and F6
fn elem_bits(dtype: Str) -> Int?                              // "F4" 4, "F6_E2M3" 6, "C64" 64: the reference's dtypes
fn load(fs: Fs, path: Str) -> File ! SafetensorsErr uses fs.read
fn (t: Tensor) count() -> Int
fn (f: File) get(name: Str) -> Tensor?
fn (f: File) region(t: Tensor) -> region.Region               // the tensor's bytes, in place
fn (f: File) mapped(fs: Fs, t: Tensor) -> Bytes ! SafetensorsErr uses fs.read   // a mapping of its own; an error for 4 GiB or more
fn (f: File) floats(t: Tensor) -> List[Float32] ! SafetensorsErr                // from F32, F16 or BF16, one copy
fn align(fs: Fs, src: Str, dst: Str, to: Int) -> Int ! SafetensorsErr uses (fs.read, fs.write)
```

`align` writes src's tensors to dst with each one's bytes starting at a
file offset that is a multiple of `to`, for a loader that hands tensors
on in place; the file stays valid (the header is padded with spaces and
each gap is a `U8` tensor named `__pad_N`), and the result is the count
of those.

## 95. std/gguf

Reads GGUF files, versions 2 and 3 (llama.cpp's model format): the
header, the metadata and the tensor table, checked (every tensor's bytes
inside the file); no tensor is read at `load`. A tensor's `shape` is as
stored, which is ggml's order, the reverse of numpy's and safetensors'.
Xo's own API.

```xo
open enum GgufErr { Fs(e: FsErr), Format(msg: Str) }
enum Value { Int(n: Int), Num(x: Float), Bool(b: Bool), Str(s: Str), List(items: List[Value]) }
struct Tensor { name: Str, kind: Int, shape: List[Int], offset: Int, size: Int }
struct File { version: Int, alignment: Int, metadata: Map[Str, Value], tensors: List[Tensor] }
fn kind_info(kind: Int) -> (Str, Int, Int)?                   // a type number's name, values a block, bytes a block
fn load(fs: Fs, path: Str) -> File ! GgufErr uses fs.read
fn (t: Tensor) count() -> Int
fn (f: File) get(name: Str) -> Tensor?
fn (f: File) region(t: Tensor) -> region.Region
fn (f: File) str(key: Str) -> Str?
fn (f: File) int(key: Str) -> Int?
```

## 96. std/proctree

Process trees (decision 0784, task #740): start a command as the root of a tree and stop the tree whole, the child
and every process it started, and list the processes the system shows. Xo's own API in the shape of what Go programs
build from os/exec's SysProcAttr (Setpgid, Setsid) and golang.org/x/sys/windows job objects. `uses proc`, as spawning
a child.

```xo
struct Tree {}                      // a handle, copies share it
struct ProcInfo { pid: Int, ppid: Int, pgid: Int, name: Str }
fn spawn(cmd: Cmd, session: Bool = false) -> (Tree, Child) ! ProcErr uses proc
fn (t: Tree) kill() -> () ! ProcErr uses proc
fn (t: Tree) signal(signal: Str) -> () ! ProcErr uses proc
fn (t: Tree) pids() -> List[Int] ! ProcErr uses proc
fn (t: Tree) close()
fn list(p: Proc) -> List[ProcInfo] ! ProcErr uses proc
fn descendants(p: Proc, pid: Int) -> List[ProcInfo] ! ProcErr uses proc
struct ProcStats { pid: Int, started: Time?, user_cpu: Duration?, system_cpu: Duration?, resident: Int? }
fn stats(p: Proc, pid: Int) -> ProcStats ! ProcErr uses proc
fn list_stats(p: Proc) -> List[(ProcInfo, ProcStats)] ! ProcErr uses proc
struct JobInfo { in_job: Bool, kill_on_close: Bool, breakaway_ok: Bool, silent_breakaway_ok: Bool, limit_flags: Int }
fn job_info(p: Proc) -> JobInfo? ! ProcErr uses proc
```

- `spawn` starts the child in a new process group on Unix (as `Cmd.new_group`), or with `session` in a new session
  with no controlling terminal (setsid); on Windows in a new job object with kill-on-close: the child is created
  suspended, put in the job, then resumed, so none of its processes runs outside it. With `session: true` on Windows
  the child instead starts outside the parent's job (CREATE_BREAKAWAY_FROM_JOB, DETACHED_PROCESS,
  CREATE_NEW_PROCESS_GROUP), so the tree outlives the program as it does on Unix; when the parent's job does not allow
  breakaway (CreateProcessW refuses the flag with ERROR_ACCESS_DENIED, as a CI job object without
  JOB_OBJECT_LIMIT_BREAKAWAY_OK), the spawn retries without CREATE_BREAKAWAY_FROM_JOB, so the child starts detached
  in the parent's job (DETACHED_PROCESS, CREATE_NEW_PROCESS_GROUP). No job is created, and `Tree.kill`,
  `Tree.signal("KILL")` and `Tree.pids` act on the root and its descendants in the process listing (decision 0829).
  The Child works as any other, `Child.kill_group` included.
- `kill` on Unix stops the group (SIGSTOP), then in up to 10 rounds every process descended from a stopped one that
  left the group, so none forks or is handed to init meanwhile, then sends SIGKILL to the group and to each. On
  Windows the job ends with status 137, wherever its processes moved. It may follow the root's wait; a tree with no
  process left is no error.
- `signal` sends a signal named as in `Child.kill` to the group; on Windows only "KILL" (as `kill`), any other name
  an `Io` error. `pids` lists the tree's processes now, by pid. `close` on Windows closes the job, which kills what
  is left in it (the program's exit closes it too); on Unix it does nothing, and a tree outlives the program unless
  killed.
- `list` reads /proc on Linux, sysctl kern.proc on macOS and FreeBSD, and a Toolhelp32 snapshot on Windows, by pid;
  `pgid` is 0 on Windows, and `name` is cut to the system's length (15 bytes on Linux, 16 on macOS, 19 on FreeBSD).
  A Proc narrowed with `only` lists when it admits "ps", else `ProcErr.Denied("ps")`. `descendants` is the processes
  whose parent chain reaches pid in one listing.
- A test's FakeProc records the tree's kill and signals as `Child.kill_group` does ("KILL group") and lists nothing;
  a recording keeps the listing, the walk's result and the job's answers, and a replay signals nothing. On wasm every
  call returns `ProcErr.Io` "process trees are not supported on this system".
- `stats` (decision 0810) is one process's resource use now: its start (wall clock; with the pid it names the process
  across samples), cumulative user and system CPU time, and resident bytes (the working set on Windows). Linux reads
  /proc/PID/stat and status, macOS proc_pidinfo, FreeBSD sysctl kern.proc.pid, Windows OpenProcess with
  GetProcessTimes and K32GetProcessMemoryInfo. A measure the system does not give this program (another user's
  process on macOS, a protected process on Windows, a kernel thread's resident size) is None; a pid no process has is
  `ProcErr.NotFound("pid N")`. `list_stats` is every process with its stats, by pid: on Windows one
  NtQuerySystemInformation snapshot (no handle per process, so every measure is there), on FreeBSD the listing's
  sysctl, on Linux and macOS each process read during the walk (one that ends meanwhile is left out). Both need "ps"
  as `list` does; a FakeProc has none (`NotFound`, `[]`); a recording keeps their answers.
- `job_info` (decision 0841) reports whether the current process is assigned to a Windows job object and its
  `BasicLimitInformation.LimitFlags` (`kill_on_close` for `0x2000`, `breakaway_ok` for `0x0800`,
  `silent_breakaway_ok` for `0x1000`, and the raw `limit_flags`). Returns `Ok(None)` on non-Windows targets (Unix and
  wasm) and under a test's `FakeProc`; a recording keeps its answer.

## 97. std/ndarray

Shaped N-dimensional tensor views over `Packed` numeric buffers with value
semantics via copy-on-write (CoW), zero-copy views/transposes, static shape
contracts (decision 0794), GPU/storage buffer interop, and pure-Xo reference ops.

```xo
const DYN: Int = -1
struct NdArray[T: Packed] { ... }
struct QTensor { pub w: NdArray[UInt32], pub scales: NdArray[UInt16], pub biases: NdArray[UInt16], pub bits: Int, pub group_size: Int, pub logical_shape: List[Int] }

fn zeros[T: Packed](shape: List[Int]) -> NdArray[T]
fn full[T: Packed](shape: List[Int], val: T) -> NdArray[T]
fn from_list[T: Packed](xs: List[T], shape: List[Int]) -> NdArray[T] ! Str
fn from_view[T: Packed](v: View[T], shape: List[Int]) -> NdArray[T] ! Str
fn from_bytes[T: Packed](b: Bytes, shape: List[Int]) -> NdArray[T] ! Str
fn from_strided[T: Packed](v: View[T], off: Int, shape: List[Int], str: List[Int]) -> NdArray[T] ! Str
fn from_region[T: Packed](reg: region.Region, byte_off: Int, shape: List[Int]) -> NdArray[T] ! Str
fn ones_f32(shape: List[Int]) -> NdArray[Float32]
fn ones_f64(shape: List[Int]) -> NdArray[Float]
fn eye_f32(n: Int) -> NdArray[Float32]
fn eye_f64(n: Int) -> NdArray[Float]
fn randn_f32(shape: List[Int], seed: UInt64 = 1, std: Float = 1.0) -> NdArray[Float32]
fn new_qtensor(w: NdArray[UInt32], scales: NdArray[UInt16], biases: NdArray[UInt16], bits: Int, group_size: Int) -> QTensor ! Str

fn (a: NdArray[T]) ndim() -> Int
fn (a: NdArray[T]) shape() -> List[Int]
fn (a: NdArray[T]) dim(axis: Int) -> Int
fn (a: NdArray[T]) strides() -> List[Int]
fn (a: NdArray[T]) offset() -> Int
fn (a: NdArray[T]) numel() -> Int
fn (a: NdArray[T]) is_empty() -> Bool
fn (a: NdArray[T]) is_contiguous() -> Bool
fn (a: NdArray[T]) dyn() -> NdArray[T]
fn (a: NdArray[T]) at(idx: List[Int]) -> T
fn (a: NdArray[T]) at1(i: Int) -> T
fn (a: NdArray[T]) at2(r: Int, c: Int) -> T
fn (a: NdArray[T]) at3(b: Int, r: Int, c: Int) -> T
fn (a: NdArray[T]) flat_at(i: Int) -> T
fn (a: NdArray[T]) index_axis(axis: Int, idx: Int) -> NdArray[T]
fn (a: NdArray[T]) row(i: Int) -> NdArray[T]
fn (a: NdArray[T]) slice_axis(axis: Int, lo: Int, hi: Int) -> NdArray[T]
fn (a: NdArray[T]) slice(ranges: List[(Int, Int)]) -> NdArray[T]
fn (a: NdArray[T]) swap_axes(ax0: Int, ax1: Int) -> NdArray[T]
fn (a: NdArray[T]) transpose() -> NdArray[T]
fn (a: NdArray[T]) permute(axes: List[Int]) -> NdArray[T]
fn (a: NdArray[T]) squeeze(axis: Int) -> NdArray[T]
fn (a: NdArray[T]) unsqueeze(axis: Int) -> NdArray[T]
fn (a: NdArray[T]) broadcast_to(target: List[Int]) -> NdArray[T]
fn (a: NdArray[T]) reshape_view(new_shape: List[Int]) -> NdArray[T] ! Str
fn (a: NdArray[T]) reshape(new_shape: List[Int]) -> NdArray[T] ! Str
fn (a: NdArray[T]) contiguous() -> NdArray[T]
fn (a: NdArray[T]) as_view() -> View[T]
fn (a: NdArray[T]) as_bytes() -> Bytes
fn (a: NdArray[T]) to_list() -> List[T]

fn (var a: NdArray[T]) set(idx: List[Int], val: T)
fn (var a: NdArray[T]) set1(i: Int, val: T)
fn (var a: NdArray[T]) set2(r: Int, c: Int, val: T)
fn (var a: NdArray[T]) set3(b: Int, r: Int, c: Int, val: T)
fn (var a: NdArray[T]) fill(val: T)
fn (var a: NdArray[T]) copy_from(src: NdArray[T])

fn f16_to_f32(a: NdArray[Float16]) -> NdArray[Float32]
fn bf16_to_f32(a: NdArray[BFloat16]) -> NdArray[Float32]
fn (a: NdArray[Float32]) to_f16() -> NdArray[Float16]
fn (a: NdArray[Float32]) to_bf16() -> NdArray[BFloat16]
fn (a: NdArray[Float32]) to_f64() -> NdArray[Float]
fn (a: NdArray[Float]) to_f32() -> NdArray[Float32]

fn matmul(a: NdArray[Float32], b: NdArray[Float32]) -> NdArray[Float32]
fn matmul_f64(a: NdArray[Float], b: NdArray[Float]) -> NdArray[Float]
fn add(a: NdArray[Float32], b: NdArray[Float32]) -> NdArray[Float32]
fn sub(a: NdArray[Float32], b: NdArray[Float32]) -> NdArray[Float32]
fn mul(a: NdArray[Float32], b: NdArray[Float32]) -> NdArray[Float32]
fn (a: NdArray[Float32]) scale(s: Float32) -> NdArray[Float32]
fn (var a: NdArray[Float32]) add_ip(b: NdArray[Float32])
fn (var a: NdArray[Float32]) scale_ip(s: Float32)
fn (var a: NdArray[Float32]) axpy_ip(alpha: Float32, x: NdArray[Float32])
fn (a: NdArray[Float32]) sum() -> Float
fn (a: NdArray[Float32]) sum_axis(axis: Int, keep_dims: Bool = false) -> NdArray[Float32]
fn (a: NdArray[Float32]) mean_axis(axis: Int, keep_dims: Bool = false) -> NdArray[Float32]
fn (a: NdArray[Float32]) max_axis(axis: Int, keep_dims: Bool = false) -> NdArray[Float32]
fn (a: NdArray[Float32]) sum_last(keep_dims: Bool = false) -> NdArray[Float32]
fn silu(a: NdArray[Float32]) -> NdArray[Float32]
fn softmax(a: NdArray[Float32], axis: Int = -1) -> NdArray[Float32]
fn rmsnorm(x: NdArray[Float32], w: NdArray[Float32], eps: Float32, plus_one: Bool) -> NdArray[Float32]
```

## 98. std/simd

Explicit 128-bit SIMD vector value types (`Vec4[T]`, `Vec8[T]`, `Vec16[T]`,
`F32x4`, `I32x4`, `U16x8`, `F16x8`, `BF16x8`, `U8x16`) and hardware-accelerated
bulk slice kernels over `View[T]`, `NumBuf[T]`, and `Bytes` (NEON on arm64,
SSE on amd64, vector IR on LLVM, portable Xo on wasm and riscv64; decision 0795).
Pure.

```xo
struct Vec4[T: Packed] { x0: T, x1: T, x2: T, x3: T }
struct Vec8[T: Packed] { lo: Vec4[T], hi: Vec4[T] }
struct Vec16[T: Packed] { lo: Vec8[T], hi: Vec8[T] }
struct F32x4 { x0: Float32, x1: Float32, x2: Float32, x3: Float32 }
struct I32x4 { x0: Int32, x1: Int32, x2: Int32, x3: Int32 }
struct U16x8 { lo: UInt64, hi: UInt64 }
struct F16x8 { lo: UInt64, hi: UInt64 }
struct BF16x8 { lo: UInt64, hi: UInt64 }
struct U8x16 { lo: UInt64, hi: UInt64 }

// Vec4 / Vec8 / Vec16: splat, new/from_halves, load(src, offset), lane, with_lane, store(var dst, offset), to_list
// F32x4: splat, new, load, lane, with_lane, store, to_list, add, sub, mul, div, fma, neg, abs, min, max, clamp, sqrt, sum, dot, max_lane, min_lane
// I32x4: splat, new, load, lane, store, to_list, add, sub, mul, bit_and, bit_or, bit_xor, shl, shr, sum, to_f32x4
// U16x8 / F16x8 / BF16x8: splat, load, from_f32x4, lane, lo_f32, hi_f32, store, to_list
// U8x16: splat, load, load_bytes, lane, store, to_bytes, eq_mask, high_mask, any_eq, any_non_ascii

fn dot_f32(a: View[Float32], b: View[Float32]) -> Float
fn axpy_f32(var y: NumBuf[Float32], a: Float32, x: View[Float32])
fn blend_f32(w0: Float32, a: View[Float32], w1: Float32, b: View[Float32]) -> View[Float32]
fn scale_f32(w: Float32, a: View[Float32]) -> View[Float32]
fn add_f32(a: View[Float32], b: View[Float32]) -> View[Float32]
fn sub_f32(a: View[Float32], b: View[Float32]) -> View[Float32]
fn mul_f32(a: View[Float32], b: View[Float32]) -> View[Float32]
fn max_abs_f32(x: View[Float32]) -> Float32
fn quantize_q8_sym(x: View[Float32]) -> (View[Int8], Float32)
fn q4_dequant_row(packed_q4: Bytes, scale: Float32, bias: Float32, n_elems: Int) -> View[Float32]
fn q4_dequant_groups(packed_q4: View[UInt32], scales: View[BFloat16], biases: View[BFloat16], group_size: Int) -> View[Float32]
fn find_non_ascii(b: Bytes, start: Int = 0) -> Int
fn find_byte(b: Bytes, target: UInt8, start: Int = 0) -> Int
fn find_any_byte2(b: Bytes, a: UInt8, b2: UInt8, start: Int = 0) -> Int
fn count_byte(b: Bytes, target: UInt8) -> Int
fn bytes_eq_mask16(b: Bytes, offset: Int, target: UInt8) -> Int
```

## 99. std/mmap

Safe, effect-tracked (`uses fs.read`), zero-copy memory-mapped file views with
deterministic `close()` / `defer` release, bounds-checked slicing, typed
`view[T: Packed]()`, and `NdArray.from_mmap` interop. Pure Xo over the prelude's
`read_mapped_at` and `maps_files` with automatic buffered fallback on platforms
without OS file mapping.

```xo
const CHUNK: Int = 1073741824

struct Mmap
fn open(fs: Fs, path: Str) -> Mmap ! FsErr uses fs.read
fn open_range(fs: Fs, path: Str, offset: Int, len: Int) -> Mmap ! FsErr uses fs.read

fn (var m: Mmap) close()
fn (m: Mmap) is_closed() -> Bool
fn (m: Mmap) is_mapped() -> Bool
fn (m: Mmap) path() -> Str
fn (m: Mmap) offset() -> Int
fn (m: Mmap) len() -> Int
fn (m: Mmap) is_empty() -> Bool
fn (m: Mmap) slice(offset: Int, len: Int) -> Mmap ! Str
fn (m: Mmap) bytes(offset: Int, len: Int) -> Bytes ! Str
fn (m: Mmap) all_bytes() -> Bytes ! Str
fn (m: Mmap) view[T: Packed](offset: Int, count: Int) -> View[T] ! Str
fn (m: Mmap) u8(offset: Int) -> UInt8 ! Str
fn (m: Mmap) u32_le(offset: Int) -> UInt32 ! Str
fn (m: Mmap) u64_le(offset: Int) -> UInt64 ! Str
fn (m: Mmap) f32_le(offset: Int) -> Float32 ! Str
```

## 100. std/quant

First-class OCP/IEEE 8-bit floating-point value types (`Float8E4M3`,
`Float8E5M2`) and SIMD-accelerated packed sub-byte affine group quantization
(`Q4`, `Q5`, `Q8` with BF16 per-group scales and biases matching MLX,
Safetensors, and Qwen4 layouts). Pure.

```xo
struct Float8E4M3 { bits: UInt8 }
fn e4m3_bits(x: Float) -> UInt8
fn e4m3_value(b: UInt8) -> Float32
fn e4m3_to_f32(raw: Bytes) -> List[Float32]
fn f32_to_e4m3(xs: List[Float32]) -> Bytes

struct Float8E5M2 { bits: UInt8 }
fn e5m2_bits(x: Float) -> UInt8
fn e5m2_value(b: UInt8) -> Float32
fn e5m2_to_f32(raw: Bytes) -> List[Float32]
fn f32_to_e5m2(xs: List[Float32]) -> Bytes

struct AffineQuantized { weight: Bytes, scales: Bytes, biases: Bytes, d_out: Int, d_in: Int, bits: Int, group_size: Int }
fn packed_row_bytes(d_in: Int, bits: Int) -> Int ! Str
fn pack_q4(qs: List[Int]) -> Bytes ! Str
fn unpack_q4(raw: Bytes, count: Int) -> List[Int] ! Str
fn pack_q5(qs: List[Int]) -> Bytes ! Str
fn unpack_q5(raw: Bytes, count: Int) -> List[Int] ! Str
fn pack_q8(qs: List[Int]) -> Bytes
fn unpack_q8(raw: Bytes, count: Int) -> List[Int] ! Str
fn quantize_affine(w: List[Float32], d_out: Int, d_in: Int, bits: Int, group_size: Int = 64) -> AffineQuantized ! Str
fn dequantize_affine(w_raw: Bytes, s_raw: Bytes, b_raw: Bytes, d_out: Int, d_in: Int, bits: Int, group_size: Int = 64) -> List[Float32] ! Str
fn quantize_affine_f64(w: List[Float], d_out: Int, d_in: Int, bits: Int, group_size: Int = 64) -> AffineQuantized ! Str
fn dequantize_affine_f64(w_raw: Bytes, s_raw: Bytes, b_raw: Bytes, d_out: Int, d_in: Int, bits: Int, group_size: Int = 64) -> List[Float] ! Str
fn quantize_affine_ndarray(w: ndarray.NdArray[Float32], bits: Int, group_size: Int = 64) -> AffineQuantized ! Str
fn dequantize_affine_ndarray(q: AffineQuantized) -> ndarray.NdArray[Float32] ! Str
fn dot_affine(q: AffineQuantized, row: Int, x: List[Float32]) -> Float32 ! Str   // row `row` dequantized, dot x
fn matvec_affine(q: AffineQuantized, x: List[Float32]) -> List[Float32] ! Str     // dot_affine of every row
fn dot_affine_f64(q: AffineQuantized, row: Int, x: List[Float]) -> Float ! Str
```

`dot_affine` is MLX's CPU quantized matrix-vector product for one row: each term `x[k] * (scale * code + bias)` in Float32, added in order, so it equals the dot of `dequantize_affine`'s row with `x` bit for bit without building the row. `dot_affine_f64` dequantizes each code to Float32 as `dequantize_affine_f64` does and adds the products in Float. Each refuses a row outside `0..d_out`, an `x` whose length is not `d_in`, and short or misshapen buffers with an error.

## 101. std/grapheme

Status: implemented on every backend (2026-12-11, decision 0811 stage 1): `std/grapheme.xo`, merged (decision 0588). Extended grapheme clusters of UAX #29, Unicode 15.0.0 (the version of std/norm and std/uniclass), ported from github.com/rivo/uniseg v0.4.7, the segmentation Go terminal programs use (Go's standard library and x/text have none). Pure.

```xo
fn unicode_version() -> Str                    // "15.0.0"
fn clusters(s: Str) -> List[Str]               // uniseg's Graphemes: views into s, joined they are s
fn count(s: Str) -> Int                        // uniseg's GraphemeClusterCount
fn next_break(s: Str, at: Int) -> Int          // the end of the cluster starting at byte offset at
fn is_break(s: Str, at: Int) -> Bool           // whether byte offset at is a cluster boundary
fn cluster_width(c: Str, ambiguous_wide: Bool = false) -> Int  // terminal columns, uniseg's StringWidth
```

- A cluster is what a reader sees as one character: `e` and a combining accent, a flag (two regional indicators), an emoji with a skin tone or a ZWJ sequence (`👨‍👩‍👧` is one cluster of five runes), a Hangul syllable written as jamo, CR LF. Cutting a Str at a boundary never splits one.
- `next_break(s, at)` takes `at` as the start of a cluster (0 or an offset it returned before) and returns `s.len()` at or past the end. `is_break` walks from 0, so it is linear in `at`; it is false outside `0..=s.len()`.
- The tables are 1104 ranges of Grapheme_Cluster_Break and Extended_Pictographic in 7.7 KB of byte records, generated by scripts/gengrapheme from uniseg's; Hangul syllables (LV, LVT) are computed, not stored.
- `cluster_width` (2026-12-11, stage 2) is uniseg's StringWidth, cluster by cluster: a cluster is as wide as its first rune (0 for controls, marks and joiners; 2 for East Asian Wide and Fullwidth (std/width), a regional indicator, and an emoji with Emoji_Presentation; 2 for Ambiguous when `ambiguous_wide`, else 1; 1 otherwise); an emoji followed by VS15 is 1 and by VS16 is 2; the runes after the first add their widths except in an emoji, a flag or a cluster that starts with a Hangul leading jamo. U+2FFFE, U+2FFFF, U+3FFFE and U+3FFFF are 1, as in uniseg (x/text calls them Wide). std/term's `cells`, `clip` and `pad` (15) build on it.

## 102. std/width

Status: implemented on every backend (2026-12-11, decision 0811 stage 2): `std/width.xo`, merged (decision 0588). The East Asian Width property of UAX #11, as golang.org/x/text/width gives it (Unicode 15.0.0, the table of a go1.26 build). Pure.

```xo
enum Kind { Neutral, EastAsianAmbiguous, EastAsianWide, EastAsianNarrow, EastAsianFullwidth, EastAsianHalfwidth }
fn unicode_version() -> Str              // "15.0.0"
fn lookup(r: Rune) -> Kind               // Go's width.LookupRune(r).Kind()
fn kind_index(r: Int) -> Int             // the Kind's index in Go's order (0 to 5), 0 outside 0..=0x10FFFF
fn folded(r: Rune) -> Rune?              // Go's Properties.Folded (0 is None)
fn narrowed(r: Rune) -> Rune?            // Go's Properties.Narrow
fn widened(r: Rune) -> Rune?             // Go's Properties.Wide
fn fold(s: Str) -> Str                   // Go's width.Fold.String
fn narrow(s: Str) -> Str                 // Go's width.Narrow.String
fn widen(s: Str) -> Str                  // Go's width.Widen.String
```

- `Kind` displays as Go's `Kind.String` (`EastAsianWide`).
- The table is two stages, as x/text's trie: a byte index of 0x1100 blocks of 256 runes and 49 distinct blocks of 4-bit kinds (10.6 KB), generated by scripts/genwidth from x/text's LookupRune for every rune.
- `fold` maps fullwidth runes to their narrow forms and halfwidth ones to their wide forms (`ＡＢ` to `AB`, `ｱ` to `ア`); `narrow` maps wide, fullwidth and ambiguous runes that have a narrow form; `widen` maps narrow and halfwidth runes that have a wide form (ASCII to fullwidth, a space to U+3000). Each returns `s` itself when no rune changes (2026-12-11, stage 3). The variants are 226 runes in 65 runs per table, generated by scripts/genwidth and checked rune by rune against x/text's transforms.

## 103. std/maphash

Status: implemented on every backend (2026-12-17, task #2348, decision #945): `std/maphash.xo`, merged (decision 0588). A seeded 64 bit hash of byte sequences and comparable values, ported from Go 1.26.1's `hash/maphash` (the purego wyhash); not cryptographic.

```xo
struct Seed {}                                    // from make_seed(rand) or Hash.seed()
struct Hash {}                                    // zero is uninitialized: new(rand) or set_seed first
fn make_seed(r: Rand) -> Seed uses rand           // Go MakeSeed
fn new(r: Rand) -> Hash uses rand                 // Go new(Hash), with a seed from r
fn bytes(seed: Seed, b: Bytes) -> UInt64          // Go Bytes
fn string(seed: Seed, s: Str) -> UInt64           // Go String
fn comparable[T: Eq](seed: Seed, v: T) -> UInt64  // Go Comparable
fn (h: Hash) size() -> Int                        // 8
fn (h: Hash) block_size() -> Int                  // 128
fn (h: Hash) seed() -> Seed
fn (var h: Hash) set_seed(seed: Seed)             // faults on a zero Seed
fn (var h: Hash) reset()
fn (var h: Hash) write(b: Bytes) -> Int
fn (var h: Hash) write_string(s: Str) -> Int
fn (var h: Hash) write_byte(x: UInt8)
fn (h: Hash) sum64() -> UInt64
fn (h: Hash) sum(b: Bytes = b"") -> Bytes         // appends the 8 little endian bytes
fn (h: Hash) clone() -> Hash
fn (var h: Hash) write_comparable[T: Eq](v: T)
```

- The four wyhash keys are fixed constants, so a Seed hashes the same in every process and on every backend; `make_seed` asks the caller's Rand. A zero `Seed` (or zero `Hash`) faults as Go panics on an uninitialized seed.
- `write_comparable` and `comparable` hash `Eq` values structurally (`rt.value_hash`): equal values agree, field order and element indices matter, and `-0.0` equals `0.0`.
- Timing against Go's `hash/maphash`: `bench/perf/maphash`; the evidence is `std/evidence/maphash/perf.md`.
