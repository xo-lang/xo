# Xo language specification (core)

Status: draft 0.71 (0.70 tagged as toolchain v0.70.0)
Edition: preview (the only edition before 1.0)
Companion: `spec/std.md` (prelude methods and standard library surface)
Changes: `spec/changes.md` (what each draft changed)
Toolchain: `spec/toolchain.md` (sections 10 to 12: the xo command, diagnostics, debugging, targets)
Versions: Appendix B (the language changes of each draft)

Xo is a small, statically typed, garbage collected language for backends and
web services. It keeps what makes Go productive (few keywords, one obvious way,
fast builds, static binaries, a strong standard library, a compatibility
promise) and is designed so that an AI agent can write, check, build, and debug
programs for any OS with fast, structured, unambiguous feedback.

## 0. Design goals

1. **No guessing.** Every name resolves to exactly one definition, found by
   reading local code. No overloading, implicit conversions, inheritance,
   macros, `init()`, or hidden control flow.
2. **The compiler is an API.** All tool output is structured JSON with stable
   codes and machine-applicable fixes.
3. **Errors cannot be ignored, nil does not exist, matches are exhaustive.**
4. **Authority is explicit.** Side effects are declared in signatures and
   performed only through capability values passed down from `main`.
5. **Concurrency is structured.** No task outlives its scope. No shared
   mutable state without an explicit synchronized type.
6. **Every target is checked on every build.** No build tags.
7. **Every failure is reproducible.** Effects are recordable and replayable.
8. **Compatibility.** Code that builds under an edition keeps building under
   that edition forever, from the first frozen edition named at 1.0 (13).
   New editions ship with automatic rewriters.

### Status marks

**[later]** marks a feature this draft specifies but the toolchain does not
implement yet, in a section otherwise implemented.

### Experimental sections

None.

---

## 1. Lexical structure

### 1.1 Source files

```
File        = { UseDecl } { TopDecl } .
TopDecl     = { DocComment } [ "pub" ] ( FnDecl | StructDecl | EnumDecl | IfaceDecl
            | TypeDecl | ConstDecl ) | TestDecl .
```

- Encoding: UTF-8. Extension: `.xo`.
- A **module** is a directory. All `.xo` files in a directory belong to the
  same module and share one namespace. There is no module declaration in the
  file: the directory path is the module identity.
- `use` declarations are per file, as in Go.
- Files ending in `_test.xo` contain only tests and test helpers.

### 1.2 Comments

```
DocComment  = "///" { unicode_char } .   // to the end of the line
```

A doc comment is a comment on a line of its own that starts with exactly
three slashes (four or more make a plain line comment). It documents the declaration,
field or variant on the line below it; consecutive doc comment lines join.

```
// line comment
/// doc comment, attaches to the next declaration (Markdown)
```

There are no block comments. Fenced `xo` code blocks inside doc comments are
rendered by `xo doc`; compiling and running them as examples under `xo test`
is planned.

### 1.3 Statement termination

Newlines terminate statements, using Go's rule: a newline ends a statement if
the last token on the line is an identifier, literal, `)`, `]`, `}`, `?`, or one
of `return break continue`. Semicolons are not written by programmers and are
removed by `xo fmt`.

Exception: a line whose first token is `.` continues the previous line, so
method chains can be split:

```
http.json(429, {"error": "rate limited"})
  .with_header("Retry-After", "${secs}")
```

A line whose first token is a declaration clause (`uses`, `requires`,
`ensures`, `invariant`, `derive`), the `->` of a result type, `else` after a
`requires`, or the `{` that opens a function body, also continues the
declaration above it.

A line cannot start with a binary operator: after `a > 0` at the end of a
line, `|| b > 0` on the next would begin a new statement. End the first
line with the operator instead (`a > 0 ||`, then `b > 0`). A line
starting with `||`, `&&`, `??`, `|`, `^`, `+`, `/`, `%`, `<<`, `>>`, a
comparison, or a spaced `*` or `&` is error `XO0178`, whose fix moves the
operator up. `-`, `!`, `~`, and `..` start expressions,
so a line starting with them is a new statement.

Consequences: `} else {` and `} else if` must be on the same line as the
closing brace. A list that spans lines needs a trailing comma after the last
element. Trailing commas are allowed in every comma separated list.

### 1.4 Keywords (27)

```
as        break     const     continue  defer     else      ensures
enum      fn        for       if        in        interface invariant
let       match     pub       requires  return    select    struct
test      type      use       uses      var       while
```

Predeclared identifiers (cannot be redefined at top level):

- Values and functions: `true false self target fault dbg`
- Variants: `Ok Err` (of `Result`), `Some None` (of `Option`), usable without a
  type prefix everywhere.
- Types: those in section 2.1 and the prelude interfaces in `spec/std.md`.
- In test blocks only: `os`, `expect`, `testing`.

Contextual words (meaningful only in one position, usable as identifiers
elsewhere): `derive` (after a type body), `from` (in an enum variant),
`with` (postfix struct update), `after` (in a `select` arm), `seed` (after a
test name), `result` and `old` (inside `ensures`), `is` (binary operator
position), `bound` (after a loop header's expression, 3.5), `realtime` (in
a declaration's uses clause, 6.5), `scope` (the scope expression, written
`scope NAME {`, 7.1; anywhere else `scope` is a name).

To keep parsing unambiguous, an unparenthesized struct literal may not appear
in an `if`, `while`, `for`, `match`, `requires`, or `ensures` expression (the
same rule as Go). Write `if (p == Point{x: 0, y: 0}) { ... }`.

### 1.5 Identifiers and naming

- Identifiers: `[A-Za-z_][A-Za-z0-9_]*`.
- Naming is enforced by the compiler (error `XO0101`), not left to linters:
  - Types, enum variants, interfaces: `UpperCamel`.
  - Functions, methods, variables, fields, modules: `snake_case`.
  - Constants: `UPPER_SNAKE`.
  - Effect variables: `snake_case`.
- Exported names are marked with `pub`, not by capitalization.

### 1.6 Literals

```
Literal     = int | float | duration | string | rawstring | bytes | rune | "true" | "false" .
```

```
42  1_000_000  0xff  0b1010  0o755        // Int
3.14  1e-9                                // Float
true  false                               // Bool
'a'  '\n'  '\u{1F600}'                    // Rune
"hello ${name}, you have ${count + 1} items" // Str with interpolation
"GET /users/{id}"   "{\"a\": 1}"           // braces are literal
"price: \$5"                              // \$ is a literal $ before {
r"raw: no escapes, no interpolation \d+"
r#"raw, may contain "quotes": {"a": 1}"#
r"""
raw multi line: no escapes, no ${interpolation}, indentation removed
"""
"""
multi line string, common leading indentation is removed
"""
b"raw bytes\x00"                          // Bytes, escapes but no interpolation
5s  250ms  10us  2m  1h                   // Duration
[1, 2, 3]   []                            // List
{"a": 1, "b": 2}   {}                     // Map
#{1, 2, 3}   #{}                          // Set
```

- `${expr}` interpolates any expression whose type implements `Display`.
  `Secret[T]` values render as `<redacted>`. `$` not followed by `{` is literal.
- `${expr:?}` interpolates the Debug text of `expr` instead,
  the text `expr.debug()` returns: `"${xs:?}"` is `[1, 2]`, `"${r:?}"`
  is `Err(NotFound)`, `"${name:?}"` is `"ann"` with its quotes. Every type
  implements `Debug` (std.md 1), so any expression may be formatted this
  way; a type with no Debug text is `XO0404` ("`T` does not implement
  `Debug`, so `:?` cannot format it"). `:?` follows the whole expression,
  so `${a + b:?}` formats the sum.
- `${expr:SPEC}` formats `expr` with a format spec:
  `[[fill]align][+][0][width][.prec][type]`. `align` is `<` (left), `>`
  (right) or `^` (center), with an optional one rune `fill` before it
  (default a space); `+` shows a sign on a positive number; `0` pads a
  number with zeros after its sign to `width` (and takes no alignment);
  `width` is the least width in runes; `prec` is the digits after the
  point for `f` and `e`, and the significant digits for `g`; `type` is
  `d` (decimal, the default), `x`, `X`, `o` or `b` for integers, `f`, `e`
  or `g` for floats, and `s` for text. Numbers are right aligned by
  default, text left aligned. A spec lowers to the methods
  (`to_str_width`, `to_fixed`, `to_exp`, `to_general`, `pad_left`,
  `pad_right`, `center`) on every backend, with Go's `fmt` output for the
  same verbs: `"${n:>6}"` is `"    42"`, `"${n:06}"` `"000042"`,
  `"${n:x}"` `"2a"`, `"${f:.2f}"` `"3.14"`, `"${f:e}"` `"3.141590e+00"`,
  `"${s:*<5}"` `"hi***"`. Integer types other than `Int` are converted
  with `Int(x)` for a base, sign or zero padding, but `UInt64`, which
  may not fit an `Int`, formats its whole unsigned value with
  `UInt64.to_str_width` (`"${u:x}"` of the largest is
  `"ffffffffffffffff"`, `"${u:+}"` `"+18446744073709551615"`),
  `Float32` with `Float(x)`; any other
  `Display` value is padded as its text. The spec is the text after the
  first colon whose rest parses as a whole spec, so `${m[k]:>4}` and
  `${a ?? b:x}` work and `${s::>5}` pads with `:` as its fill
  (`":::hi"`). A spec the value's type does not take, and text
  after a colon that is not a spec (`${x:.}`), is `XO0180` with the
  forms in a note.
- Raw strings `r"..."` have no escapes and no interpolation. `r#"..."#` may
  also contain `"`, which makes JSON fixtures easy to write.
- A raw multi-line string `r"""..."""` has no escapes and
  no interpolation either, and spans lines: its common leading indentation
  is removed as for `"""` (a first line holding only the opening quotes
  and a last line holding only the closing ones are dropped), and CR LF
  reads as LF. `r#"""..."""#`, with any number of `#`, is closed only by
  `"""` and as many `#`, so it may contain `"""`.
- An integer literal takes the integer type expected in context (`Int32`,
  `UInt8`, ...), defaulting to `Int`. It never becomes a `Float`; write `2.0`.
  Its value must fit that type: error `XO0421` otherwise (`300` as an
  `Int8`, a negative literal as an unsigned type). A minus written on the
  literal makes a negative literal, so a type's minimum is `-128` or
  `-9223372036854775808`; a parenthesized literal, `-(128)`, must fit alone.
- A rune literal is a `Rune`, except where an integer type is expected (an
  annotation, a parameter, the other operand of an operator, a pattern on
  an integer, a `const` of an integer type): there it is that type's value
  of its code point, so byte level code reads `b[i] == '"'` and
  `match c { 'a'..='z' => ... }` on a `UInt8`. The code
  point must fit the type; `Int8` and `UInt8` take only ASCII (`'é'` is two
  bytes in UTF-8, so it is never one byte): error `XO0401` otherwise.
- Duration literals are an integer followed by `ns`, `us`, `ms`, `s`, `m`,
  or `h`. `1.5s` is not a literal; write `1500ms`.
- Escapes in `Str` and `Bytes`: `\n \t \r \0 \\ \" \' \$ \xHH \u{...}`.
  In `Str`, `\xHH` is at most `\x7f`.
- `{}` in expression position is always an empty `Map`. An empty block used as
  a value is written `()`.

---

## 2. Types

```
Type        = BaseType { "?" } .
BaseType    = QualName [ "[" TypeArg { "," TypeArg } "]" ]
            | "(" ")" | "(" Type ")" | "(" Type "," [ Type { "," Type } ] ")"
            | FnType .
TypeArg     = Type | EffectList .                     // effect sets for fx parameters
FnType      = "fn" "(" [ FnTParam { "," FnTParam } ] ")" [ "->" Type ] [ ErrSpec ]
              [ "uses" ( Effect | "(" EffectList ")" ) ] .
FnTParam    = [ "var" ] Type .
QualName    = [ ident "." ] TypeName .                // optional module prefix
TypeName    = ident .
```

A function type's `uses` names one effect, or several in parentheses
(section 15 says why).

### 2.1 Builtin types

| Type | Description |
|---|---|
| `Bool` | `true` or `false` |
| `Int` | 64 bit signed. Overflow faults. |
| `Int8 Int16 Int32 Int64` | Sized signed integers. Overflow faults. |
| `UInt8 UInt16 UInt32 UInt64` | Sized unsigned integers. Overflow faults. |
| `Float` | 64 bit IEEE 754. `Float32` also exists. Converting an integer to `Float` or `Float32` rounds once to the nearest value, ties to even, as Go does. |
| `Rune` | Unicode scalar value |
| `Str` | Immutable UTF-8 text |
| `Bytes` | Immutable byte sequence |
| `Duration`, `Time` | Monotonic duration and wall clock instant |
| `List[T]` | Immutable persistent vector |
| `Map[K, V]` | Immutable persistent hash map, insertion ordered |
| `Set[T]` | Immutable persistent hash set, insertion ordered |
| `Buf[T]` | Mutable, move only growable buffer (section 5.3) |
| `Chan[T]` | Channel handle (section 7) |
| `Mutex[T]`, `Atomic[T]` | Shared mutable state (section 5.4) |
| `Secret[T]` | Value that is redacted in every output path |
| `Option[T]`, written `T?` | Optional (section 2.5) |
| `Result[T, E]` | Success or failure value (section 2.6) |
| `(A, B)` | Tuple |
| `fn(A) -> B ! E uses fx` | Function type (section 6.2) |
| `()` | Unit |
| `Never` | The type with no values. Type of `return`, `break`, `continue`, `fault(...)`, `proc.exit(...)`, and infinite loops. Converts to every type. |

Representation note (not a language rule): with list packing
(on by default; `--pack-lists=off`
turns it off) a `List[T]` element on the native arm64 and amd64 backends
and on LLVM takes the width of `T` for `Int8`, `UInt8`, `Int16`, `UInt16`, `Int32`,
`UInt32`, `Rune` and `Float32` (1, 2 or 4 bytes), 8 bytes for `Int`,
`UInt64`, `Float` and `Duration`, and 8 bytes a word for a larger `T` (a
`Str` is 16); `List[Bool]` is 1 byte an element and `Bytes` is packed. A
`List[UInt8]` of a million elements is 1 MB, as a `Bytes` of them is. The
Go backend stores Go's own sized types.

A `Str` is always valid UTF-8: literals are, operations on `Str` keep it, and
std makes outside bytes valid where they become a `Str` (std.md 0),
so slicing faults only at an offset inside a sequence of valid text.

There are no implicit numeric conversions, except that an index or slice bound
of any integer type is widened to `Int` (3.6). Conversions are calls on the target
type: `Float(i)`, `Int(f)` (truncates toward zero, faults on NaN or out of
range), `Int32(x)` (faults out of range), `Int32.try(x) -> Int32?`. Parsing
text is `Int.parse(s) -> Int?`, `Float.parse(s) -> Float?`.

A shift on a sized integer type (`<<` and `>>`) takes a count under the
type's width and discards the bits shifted out, as Go does; the result has
the operand's type, its low bits kept (sign extended for a signed type). A
count of the width or more, or a negative count, faults.

A `Rune` is not a number, but converts both ways with an integer type:
`Int(r)` (and every sized integer type, faulting out of
range: `UInt8('é')` faults) is its code point; `Rune(n)` from any integer
type is the character with code point `n` and faults when `n` is not a
Unicode scalar value (negative, a surrogate `0xd800` to `0xdfff`, or above
`0x10ffff`); `Rune.try(n) -> Rune?` is `None` there instead. A `Rune`
does not convert to `Float` (`XO0409`, with a note pointing at `Int(r)`).

Float comparison (the same for `Float32`):

- `==` and `!=` are IEEE 754: NaN is not equal to anything, itself
  included, and `-0.0 == 0.0`. Structural `==` on structs, tuples, enums,
  options, lists, and recursive (boxed) values compares Float fields this
  way, so a value holding a NaN is not equal to itself (`x == x` is
  false).
- `<`, `<=`, `>`, `>=` use the total order of `Ord` (std.md 1): every
  NaN sorts after `+Inf` and equals every other NaN in the order, and
  `-0.0` and `0.0` are equal in the order. So `NaN < NaN` is false,
  `NaN <= NaN` is true, `NaN > x` is true for every non NaN `x`,
  `-0.0 < 0.0` is false, and `!(a < b)` is always `a >= b`. Because the
  two families differ, `a <= b && a >= b` does not imply `a == b` (both
  NaN).
- Unary `-` flips the sign of every Float, zero included: `-0.0` is
  negative zero.

A NaN's bits (`to_bits()`, std.md 1) are the CPU's, not a language promise:
an operation that makes a NaN from operands that are not
(`0.0 / 0.0`, `inf - inf`) gives the architecture's default NaN (positive
on arm64, negative on x86_64), and an operation on a NaN operand keeps that
operand's payload on arm64 and x86_64. With two NaN operands, which
payload comes back is the backend's choice: the llvm backend may give a
commutative operation (`+`, `*`) its operands either way round. RISC-V's F and D extensions never
propagate a payload: every NaN that arithmetic returns there
(linux/riscv64) is the canonical NaN, 0x7FC00000 as a `Float32` and
0x7FF8000000000000 as a `Float`. Conversions between `Float` and
`Float32`, and `Float32.from_bits` and `to_bits`, keep a payload on every
target. Packed `Float32` memory (a `List[Float32]`, a `View[Float32]`, a
`NumBuf`) is read and written with the CPU's convert between binary32 and
the widened value: a signaling NaN stored there comes back
quiet (its quiet bit set, the rest of its payload and its sign kept), and
every other value comes back with its exact bits. On wasm, which keeps a
`Float32` as binary32 with no convert, packed memory keeps a signaling
NaN's bits too. Code that must keep a signaling NaN's bits on every
target reads them as `UInt32` (a `View[UInt32]`, `region.f32_le`,
`to_bits` on a scalar).

`Duration` may be negative (`d.abs()` gives the magnitude).

Operators on `Duration` and `Time`:

| Expression | Type |
|---|---|
| `d1 + d2`, `d1 - d2` | `Duration` |
| `d * n`, `n * d`, `d / n` (n: `Int`) | `Duration` |
| `d1 / d2` | `Int` (truncated) |
| `t + d`, `t - d` | `Time` |
| `t1 - t2` | `Duration` |
| comparisons | `Bool` (both are `Ord`) |

Methods (`d.seconds() -> Float`, `d.scale(f: Float) -> Duration`, and more) are
listed in `spec/std.md`.

`Float16` and `BFloat16` are 16 bit float types:
IEEE 754 binary16, and the high 16 bits of a binary32. A value is held,
packed in 2 bytes in a `List` or a `View`, compared and ordered by its
widened value (the float rules above), converted, formatted and printed.
Typed float literals (`let h: Float16 = 1.5`) infer the target half type,
unary `-` flips the sign bit (`-Float16(0.0)` is negative zero), and
binary `+`, `-`, `*`, `/`, `%` (and compound assignments) widen both
operands to `Float`, compute in IEEE binary64, and round once to nearest,
ties to even (zero double rounding on `+`, `-`, `*`, `/`; mixed
half/float operands remain a compile error `XO0406`).
`Float32(h)` and `Float(h)` widen exactly. `Float16(x)` and `BFloat16(x)`
from a `Float32` or a `Float` round once to nearest, ties to even; a
magnitude past the largest finite value becomes an infinity (as
`Float32(x)` from a `Float` does), never a fault. `to_bits` and
`from_bits` use a `UInt16` and keep a NaN's payload. Every backend gives
the same bits.

`Packed` is the bound of the number types with a packed size: `Int`, the
sized integers, `Float`, `Float32`, `Float16` and `BFloat16`.
`View[T: Packed]` is a read-only window of numbers over bytes that are
not copied, and `NumBuf[T: Packed]` is its move only mutable form
(spec/std.md 2.2a). Elements are little endian at any
alignment; every target Xo builds is little endian.

### 2.2 Structs

```
StructDecl  = "struct" ident [ TypeParams ] "{" { Field } "}" [ Invariant ] [ Derive ] .
Field       = { DocComment } [ "pub" ] [ "server" ] ident [ "as" ( string | rawstring ) ]
              { FieldFormat } ":" Type [ "=" Expr ] .
FieldFormat = ( "json" | "xml" | "yaml" | "cbor" | "proto" | "sql" | "asn1" )
              ( string | rawstring ) .
Invariant   = "invariant" Expr .
```

`server` (section 6) and the format words are contextual: each is a
marker only where the production puts it, so a field may be named
`server` or `json`.

```
pub struct User {
  pub id: Int
  pub name: Str
  pub email: Str?
  created: Time
}
```

- Construction names every field: `User{id: 1, name: "a", email: None, created: now}`.
  Type arguments of a generic struct are inferred from the fields or the
  expected type: `Job{id: 1, input: "x"}` is a `Job[Str]`.
  Fields with a declared default may be omitted:
  `struct Config { port: Int = 8080 }`, so `Config{}` is valid.
- Update syntax creates a modified copy: `u with {name: "b"}`.
- Structs are values. Assignment copies (cheaply: fields are shared because all
  builtin collections are immutable).
- Fields may be separated by newlines or commas.
- A field may name its key on the wire between its name and its type:
  `kind as "type": Str`, `pub api_version as
  "apiVersion": Str`, `created as "Created": Int = 0`. In Xo code the
  field is still `kind`; the derives that map fields to outside names use
  the wire name: `Json` keys (and TOML keys, which std/toml decodes
  through JSON) and `SqlRow` columns (2.9). The name is a plain string
  literal, not empty (`XO0412`).
- The wire string may carry Go's tag options after a comma.
  The one option is `omitempty`: `email as "email,omitempty":
  Str?`, or `as ",omitempty"` to keep the field's default key (its name,
  or what `case:` makes of it). `derive Json`'s encoder leaves such a
  field out when its value is empty as Go defines it: `None`, `false`, a
  zero number, `""`, or an empty `List`, `Map`, `Set`, or `Bytes`. A
  struct or an enum value is never empty. Decoding is unchanged: a
  missing key takes the field's default. Another option, or a repeated
  one, is `XO0422`.
- As in Go, a wire string that is exactly `-` leaves the field out:
  `force_send_fields as "-": List[Str] = []`. Every
  derive that reads the string skips it: the encoder never writes it,
  the decoder never reads it (a `-` key in the input is unknown like any
  other), and a decoded value holds the field's default, else its type's
  zero (`None`, `false`, `0`, `""`, an empty `List`, `Map`, `Set` or
  `Bytes`). A skipped field of another type with no default is
  `XO0440`. A format's own string skips it for that format only (`json
  "-"`); `proto "-"` leaves it out of `derive Proto` (2.9). The key `-`
  is written `-,` (Go's spelling), `-,omitempty` with the option.
- The option `string`, `n as "n,omitempty,string": Int?`
  or `as ",string"`, makes `derive Json` write a scalar field as a JSON
  string holding the value's literal (`5` as `"5"`, `true` as `"true"`,
  a `Str` quoted twice as Go does) and read it back the same way: the
  JSON value must be a string or `null`, and its text exactly a JSON
  literal of the field's type (an unquoted number is an error, as in
  Go). `None` is `null`; `omitempty` is decided before quoting. It
  applies to `Bool`, the integers, `Float`, `Float32`, `Str` and an
  `Option` of one; on any other field type it is `XO0437` (Go ignores
  it there).
- A field may override the shared wire name for one format,
  after its name or its `as` string: `json "..."`, `sql "..."`,
  `xml "..."` (`json`, `sql`, and `xml` are contextual words, not
  keywords).
  - The override replaces the name and the options for that format only.
  - Each format's name is its own string, else the `as` string, else the
    field's name under its derive's `case:` rule.
  - Examples: `created_at as "createdAt" sql "created": Int?` has the JSON
    key `createdAt` and the column `created`; `note json "memo,omitempty"
    sql "note": Str?` names each format alone.
  - A `json` string takes `omitempty` and `string`. A `sql` string takes no options
    (`XO0422` for one). An `xml` string is Go's tag text, for `derive Xml`
    (below, 2.9).
  - A format given twice on a field is `XO0423`. A string for a format the
    struct does not derive is `XO0424`.
- `derive Json(case: camel)` (also `snake`, `pascal`, `kebab`, and the
  same argument on `derive SqlRow`) converts every field without its own
  wire name: `api_version` is `apiVersion` under camel, `ApiVersion`
  under pascal, `api-version` under kebab; a field's `as "key"` always
  wins. An unknown argument or case is `XO0413`; two fields with one key
  under a derive the struct has are `XO0411`; a wire name on a struct
  with neither derive is the warning `XO0414`.
- `derive Json(match: fold)` (`match: exact`, the default,
  may be written) decodes keys as Go's encoding/json does, on a struct or
  on an enum for its variants' fields: each member, in document order,
  selects the field whose key (its name, `as "key"` or `case:` spelling)
  equals it, else the first declared field whose key folds equal to it
  (Go's foldName: each rune through `unicode.ToLower` then
  `unicode.ToUpper`, so `"MAJOR"` and `"major"` select `Major`, the
  Kelvin sign selects `k`, and `ß` stays `ß`); the last member that
  selects a field wins. Its errors come in Go's order: every selected
  member decodes, and the error is the first in document order, a via
  type's (Go's UnmarshalJSON) before any type error, a missing field's
  after both. The option is per type: a field's own struct type folds
  only when it says so. Encoding is unchanged. An unknown `match:` value
  is `XO0413`.

  ```
  struct Version {
    major: Int = 0
    minor: Int = 0
  } derive Json(case: pascal, match: fold)
  // {"major": 1, "MINOR": 2} decodes to Version{major: 1, minor: 2}
  ```

### 2.3 Enums (sum types)

```
EnumDecl    = [ "open" ] "enum" ident [ TypeParams ] [ ":" ident ]   // ident: Int or Str
              "{" { Variant } "}" [ Derive ] .
Variant     = { DocComment } ident [ "as" ( string | rawstring ) ]
              [ "(" VField { "," VField } ")" ] [ "=" Expr ] .
VField      = ident ":" Type | "from" Type .
```

```
pub enum LoadErr {
  NotFound(id: Int)
  Db(msg: Str)
  Timeout
}
```

- Variants may carry named fields. Construction uses names:
  `LoadErr.NotFound(id: 42)`. A single field variant may also be constructed
  positionally: `LoadErr.NotFound(42)`.
- The enum prefix may be omitted when the expected type is known (in a
  `match` arm, an argument, a return, a typed binding, or nested inside one of
  those): `return Err(NotFound(id: 42))`.
- Enums from other modules are qualified with the module: `task.Timed.TimedOut`,
  `http.ClientErr.Canceled`. Type arguments of generic enums are inferred:
  `task.Timed.Failed(e)`.
- Enums are closed. `match` must be exhaustive (error `XO0301`). Variants with
  a field of type `Never` cannot be constructed and may be omitted from a
  `match`.
- Open enums. `pub open enum E { ... }` says that E's owner
  may add variants in later releases. `open` is a word only directly before
  `enum`, and only on a `pub` enum (or one of a std declaration file, whose
  names all export); elsewhere it is `XO0307`. Inside the declaring package
  (std as a whole, else the xo.mod root that holds the module) matches on E
  are checked as on any enum. Outside it, a `match` whose arms name every
  variant still needs an arm for the ones not yet written, a `_` or a
  binding, at E's position in the subject (`Some(_)` for an `E?`): error
  `XO0306` (a warning from 0.52 to 0.55, an error since 0.56). Adding a variant to an
  open enum is therefore not a breaking change (13). Most std error enums
  are open (std.md marks them).

Valued enums. An enum whose variants are all field-less may
declare a value type, `Int` or `Str`, after its name, and each variant may
give its value:

```
enum Weekday: Int { Mon = 1, Tue, Wed, Thu, Fri, Sat, Sun }
enum Level: Str { Debug = "debug", Info = "info", Warn = "warn" }
enum Color: Str { Red, Green, Blue }       // "Red", "Green", "Blue"
```

- A value is a constant expression of the value type (a literal, a `const`,
  arithmetic on them for `Int`). A variant without one is the previous
  variant's value plus one (the first is 0) for `Int`, and its own name for
  `Str`. Two variants with one value are `XO0428`. A value type other than
  `Int` or `Str`, a value on an enum that names no value type, a variant
  with fields, type parameters, or a value that is not a constant of the
  value type are `XO0429`.
- `e.value()` is the variant's value. `E.from(v)` is `E?`: the variant with
  that value, or `None`. `E.all()` is `List[E]`, the variants in declaration
  order (a list built per call in this implementation).
- Catch-all. The last variant may keep the values no
  other variant names, for a set a server owns and grows (AWS adds enum
  values after a client is built):

  ```
  enum StorageClass: Str {
    Standard = "STANDARD"
    Glacier = "GLACIER"
    Unknown(value: Str)
  } derive Json
  ```

  It has one field of the value type and no value; any other variant
  with fields in a valued enum is `XO0434`. `E.from(v)` is then `E`, not
  `E?`: the variant with that value, else `Unknown(v)`. `E.known(v)` is
  the strict lookup (`E?`, `None` for an unlisted value). `value()` of
  the catch-all is its field, `all()` leaves it out, and `derive Json`
  writes it as its value and reads a value no variant has as it, so
  decoding never fails on an unlisted value (a value of the wrong JSON
  type still does). A `match` needs an arm for it. Built from a constant
  that a named variant has (`StorageClass.Unknown("STANDARD")`) it is
  `XO0435`, since it would be a second spelling of that variant, unequal
  to it; built from a run time value it is the `xo vet` warning `XO0917`
  (use `E.from(v)`).
- The enum stays a closed sum type: `match` is exhaustive by variant, and
  equality, hashing, and `Ord` are by variant in declaration order, not by
  value. Display prints the variant name.
- `derive Json` writes and reads the value: `Weekday.Mon` is `1`,
  `Level.Warn` is `"warn"`. A value no variant has is a decode error that
  names the enum and the value, unless the enum has a catch-all (above). An enum without a value type keeps the
  encoding `"Variant"`.
- Variant names on the wire: `derive Json(case: snake)`
  on an enum (also `camel`, `pascal`, `kebab`) converts every variant's
  name, split into words at its capitals (`JoinRoom` is `join_room`,
  `HTTPError` `http_error`), and its fields' keys as 2.2's rule does for
  a struct. A variant may name its own, `Chat as "chat.message"(body:
  Str)`, which always wins. Decoding reads only the wire names. An
  unknown argument or case is `XO0413`, an empty name `XO0412`, two
  variants with one name `XO0411`, and a variant wire name on an enum
  without `derive Json` the warning `XO0414`.
- Tagged enums: `derive Json(tag: "type")` writes a
  variant as one object, its wire name under the tag and its fields
  beside it: `Say(room: "r", text: "hi")` is
  `{"type":"say","room":"r","text":"hi"}` (with `case: snake`), a unit
  variant `{"type":"ping"}`, and a variant holding one struct (`from
  Move`) has that struct's fields beside the tag. Adding `content:
  "data"` puts the payload under its own key instead, as the external
  form writes it: `{"type":"say","data":{"room":"r","text":"hi"}}`; a
  unit variant has no content key. Decoding finds the tag anywhere in the
  object and reads the fields with the struct rules (unknown keys
  ignored, `T?` and defaults may be missing); a missing tag, a tag that
  is not a string and an unknown name are `DecodeErr`s. A variant whose
  payload is not an object (`Count(from Int)`) without `content:` is
  `XO0431`; a field, or a wrapped struct's field, with the tag's key,
  and a content key equal to the tag, are `XO0411`; `content:` without
  `tag:`, a tag that is not a string, and `tag:` on a valued enum are
  `XO0413`.
- A type's own JSON form: a struct, enum or newtype
  without type parameters may travel as another Json type P, `derive
  Json(via: P, to: f, from: g)`, where `f` is `fn(T) -> P` and `g` is
  `fn(P) -> T ! E` (or `fn(P) -> T`), both non generic functions of T's
  module, and E implements Display. Encoding a T encodes `f(v)`; decoding
  decodes a P at the same path, then calls `g`, and an `Err(e)` is a
  `DecodeErr` at that path whose message is `e`'s Display text (`at
  $.legs[1].amount: invalid amount "12.3.4"`). The type then works
  wherever a Json type does (fields, `List`, `Map`, `T?`). Only P must
  implement Json: T's own fields are never encoded, so they need not
  (a `NullInt { raw: Raw, valid: Bool }` travels as `Int?`). A `to:` or
  `from:` naming no such function is `XO0432`, a mistyped one, or an E
  without Display, `XO0433`; `via:` without both functions, beside any
  other `derive Json` argument, or on a generic type is `XO0413`.

```
struct Money {
  minor: Int
} derive Json(via: Str, to: money_text, from: parse_money)

fn money_text(m: Money) -> Str { ... }             // "12.34"
fn parse_money(s: Str) -> Money ! MoneyErr { ... }  // MoneyErr: Display
```

### 2.4 Interfaces

```
IfaceDecl   = "interface" ident [ TypeParams ] "{" { FnSig } "}" .
FnSig       = "fn" ident [ TypeParams ] Params [ "->" Type ] [ ErrSpec ] { FnClause } .
```

A method signature has no body; its first parameter may be `self`
(3.2).

```
pub interface Store {
  fn get(self, id: Int) -> User ! LoadErr uses net
  fn put(self, u: User) -> () ! LoadErr uses net
}
```

- Satisfied structurally and implicitly, as in Go.
- Interfaces may be used as types (dynamic dispatch) or as generic constraints.
- `Never` satisfies every interface.
- A type satisfies an interface through its methods whether or not they are
  `pub`. Calling a non `pub` method by name from another module is still an
  error (XO0605), except a method that implements a method of a prelude
  interface with its signature (`display` of `Display` or `Error`, `debug`
  of `Debug`), which is callable by name wherever the type is;
  other interfaces' methods need `pub`.
- A `debug` or `display` method with another signature (parameters, an
  error, another result: a generated client's `debug(project, zone,
  ...)`) is an ordinary method and implements neither interface: `${x:?}`,
  `${x}`, a frame and a generic `T: Debug` call give the type's automatic
  or derived text, and the method is called by name as any other.
- A method whose parameter type leaves its effect arguments out (`next:
  Next`, an implicit effect variable, section 6.2) satisfies an interface
  method whose parameter type writes them (`next: Next[fx]`): the variable
  takes the interface's argument, as a call instantiates it from its
  argument, and the method's effects are checked against the interface's
  `uses` with it.
- Every derivable name (`Display`, `Ord`, `Json`, ...) is also an interface and
  may be used as a constraint: `fn reply[T: Json](v: T)`.
- An interface method may take `var self`: a call
  through the interface may update the receiver, so its receiver must be
  a `var` place (a `var` local or parameter, or a field path of one;
  `XO0501` otherwise), and the call writes the updated value back to it,
  as a direct `var` method call does (3.3).
  ```
  interface Loader {
    fn load(var self, n: Int)
  }
  fn fill[T: Loader](var t: T) { t.load(5) }
  ```
  Method sets follow Go's pointer receivers: a type's `var` method
  implements only a `var self` interface method, and a plain method
  implements either. A `var` method where the interface method takes a
  plain `self` is `XO0439`: a call through the interface would lose its
  update. Generic bounds support `var self` methods on every backend.
  Through an interface value the receiver must be a `var` place as
  well, the call writes the updated value back into the interface value,
  and copies of the interface value are unaffected, as for any value
  (5.1), also through a value converted from another interface.
- An interface method may declare type parameters of its own.
  Such an interface is a generic bound only, never a value, as a
  Rust trait with a generic method is not object safe: a call through a
  bound instantiates the type's method for each use, and a conversion to
  the interface (a call argument, a return, a `let`, a list element) or a
  call of a method through a value of it is `XO0442`. A type implements
  such a method with a method that declares the same type parameters.
  The prelude's `Rand` keeps its generic `shuffle` as a value.
  To pass implementations as values, put the type parameter on
  the interface (`interface Shuffler[T]`) and implement it with
  non-generic methods.
  ```
  interface Shuffler {
    fn shuffle[T](self, xs: List[T]) -> List[T]
  }
  fn run[S: Shuffler](s: S) -> Int { s.shuffle([1, 2]).len() }  // ok
  fn bad(s: Shuffler) -> Int { s.shuffle([1, 2]).len() }        // XO0442
  ```

### 2.5 Optionals

- `T?` is `Option[T]`: either `Some(v)` or `None`. There is no nil, null, or
  zero value pointer.
- A plain `T` is accepted where `T?` is expected and is wrapped in `Some`
  automatically (one of the three implicit conversions, section 2.10).
- Unwrapping:
  ```
  if let Some(e) = user.email { send(e) } else { log.warn("no email") }
  let e = user.email ?? "unknown@example.com"
  let e = user.email.or_err(LoadErr.NotFound(id: user.id))?
  let e = user.email ?? return None
  let n = fields.get(k) ?? continue
  ```
  - The right side of `??` may be `return v`, `break`, or `continue`:
    an expression of type `Never` that leaves when the
    left side is `None`, so `let x = opt ?? return r` is the four line
    `match opt { Some(v) => v  None => return r }`. A `return` is checked
    against the function's result as a statement `return` is, and
    `break` and `continue` against an enclosing loop (`XO0607`). It takes
    only an Option on the left (`XO0406`); the Result form is below
    (2.6). `xo vet` suggests it for the four line `match` (`XO0906`), on
    an Option and on a Result.
  `if let e = opt` (without `Some`) is also accepted as shorthand for
  `if let Some(e) = opt`.
- In a function that returns `U?`, `opt?` yields the value or returns `None`:
  ```
  fn retry_after(resp: http.Response) -> Duration? {
    let secs = Int.parse(resp.header("Retry-After")?.trim())?
    1s * secs
  }
  ```
  Using `?` on an `Option` in a function that returns a `Result` is error
  `XO0204`, with a fix that inserts `.or_err(...)`. A test body is the
  exception (9.2): there `opt?` fails the test.

### 2.6 Results, errors, and explicit failure

```
ErrSpec     = "!" [ Type ] .
```

- A function that can fail declares its error type after `!`:
  `fn load(id: Int) -> User ! LoadErr`. Such a function returns
  `Result[User, LoadErr]` to its caller.
- `!` with no type means `! Error`, the builtin open error interface.
  `fn main(os: Os) !` is `fn main(os: Os) -> () ! Error`.
  A program's `main` takes one `Os` (or nothing) and returns `()` or
  `ExitCode`, failing or not; any other signature is `XO0610`.
  The exit status is 0, the `ExitCode`'s value, or 1 when
  main fails. main returns in each case, so its deferred code and the
  runtime's end (the leak check, the atexit hooks) run first.
  `ExitCode(n)` is 0 to 255: a constant outside them is `XO0611`, a
  computed one faults where it is made. A wasip2 component exits ok for 0
  and err for any other status, and its build notes that when main
  returns `ExitCode`. `os.proc.exit(code)` ends the process at
  once (no deferred code runs).
- `T ! Never` is the same type as `T`: a function that cannot fail.
- **Returning.** In a function declared `-> T ! E`, a returned value (a tail
  expression or `return x`) may be:
  - a `T`, which means success, or
  - `Err(e)` with `e: E`, which means failure, or
  - any `Result[T, E]` value, returned as is.

  ```
  fn parse_port(s: Str) -> Int ! ConfigErr {
    let n = Int.parse(s).or_err(ConfigErr.NotANumber(s))?
    if n < 1 || n > 65535 {
      return Err(ConfigErr.OutOfRange(n))
    }
    n
  }
  ```
  If `T` is itself a `Result`, success must be written `Ok(x)` explicitly
  (error `XO0203` otherwise).
- `r ?? e => body` unwraps a Result and names its error:
  ```
  let v = fetch(id) ?? e => return Err(LoadErr.Fetch(e))
  let n = parse(s) ?? _ => continue
  let w = parse(s) ?? e => fallback(e)
  ```
  It is `match r { Ok(v) => v  Err(e) => body }`: the value is the
  success value, and `body` (an expression, a block, or `return`,
  `break`, `continue`) runs with `e` bound to the error and either gives
  a value of the success type or leaves. `_` discards the error; an
  unused `e` is `XO0110` as in any match arm. The left side must be a
  Result (`XO0406`), and `r ?? default` with no arm on a Result stays
  `XO0406`, so an error is never dropped silently. `xo vet` suggests it
  for `match r { Ok(v) => v  Err(e) => return w }` and the `break` and
  `continue` forms (`XO0906`).
- Each arm of a tail `if` or `match` is in return position, so arms may mix
  `T` values and `Err(e)`: `match x { 0 => 1  _ => Err("no") }`.
- **Propagating.** `expr?` on a `Result[T, E2]` yields the `T` or returns the
  error from the enclosing function. `E2` must convert to the enclosing error
  type `E`:
  - `E2` is `E`, or
  - `E` is `Error` and `E2` implements `Display`, or
  - `E` has a `from E2` variant.
- **from variants** wrap other error types:
  ```
  enum ApiErr {
    BadRequest(msg: Str)
    Load(from LoadErr)   // `?` on a `! LoadErr` call wraps into ApiErr.Load
  }
  ```
  A `from` variant has one positional field: construct with
  `ApiErr.Load(LoadErr.Timeout)`, match with `Load(inner)`.
- **Mapping.** `r.map_err(f)` converts the error inline:
  `json.decode[User](b).map_err(fn(e) { ApiErr.BadRequest(msg: "${e}") })?`.
- **Handling is mandatory.** A `Result` value that is never used (not
  propagated with `?`, matched, passed, or returned) is error `XO0201`. A
  `Result` bound to a name that is never used is also `XO0201`, whatever the
  name (including `_x`).
- **Discarding needs a reason.** `let _ = expr` on a `Result` is error
  `XO0206`. Write `expr.ignore_err("why this failure does not matter")`,
  which yields `T?` and records the reason, so every discarded error is
  searchable and reviewable:
  ```
  let _ = dst.remove(tmp).ignore_err("best effort temp file cleanup")
  let nick = nickname_field(fields).ignore_err("nickname is optional") ?? ""
  ```
  `r.ok()` remains for when failure simply means "no value".
- A closure whose tail is a `Result` is a failing closure; the `Result` is
  returned as is. A closure declared `-> T` with no `!` cannot fail.
- A non `Result` value may be discarded as an expression statement, except
  the value of a call that only computes it: one that performs no effect
  (section 6), mutates no `var` receiver or argument, and reaches no
  handle, interface, or function value through its receiver or arguments.
  `xs.reverse()` or `s.trim()` as a statement is error `XO0209` (values
  are not changed in place); its fix assigns the result back
  (`xs = xs.reverse()`). Write `let _ = f()` to discard such a result on
  purpose. The last expression of a block whose value is discarded (the
  body of an `if` or `else` used as a statement, of a loop, or a bare
  block) and a match arm's expression in a discarded `match` are
  expression statements too. A `defer` statement's call, and the last
  expression of a deferred block, are not reported (they run for what
  they do at exit, or to fault there).

### 2.7 Generics

```
TypeParams  = "[" TypeParam { "," TypeParam } "]" .
TypeParam   = ident [ ":" ( Type | "Effects" ) ] .
```

```
pub fn map[T, U](xs: List[T], f: fn(T) -> U) -> List[U] { ... }
pub fn largest[T: Ord](a: T, b: T) -> T { if a > b { a } else { b } }
```

- Square brackets, Go style. Constraints are interfaces. Effect variables are
  declared in the same list (section 6.2).
- Explicit type arguments at a call: `json.decode[User](body)`.
- Monomorphized at compile time. Type arguments are inferred at call sites when
  unambiguous; otherwise error `XO0402` lists the candidates.
- A constructor (a struct literal, an enum variant, a newtype) infers its
  type's arguments from its operands, the expected type and the later uses
  of the value. A parameter with a constraint that none of them determines
  is `XO0402` at the constructor; one without a constraint may stay
  undetermined (`let x = None`).
- No higher kinded types, no specialization, no variadic generics.

### 2.8 Type aliases and newtypes

```
TypeDecl    = "type" ident [ TypeParams ] ( "=" Type | "struct" "(" Type ")" [ Derive ] ) .
```

```
type UserId = Int                   // alias, interchangeable with Int
type Email struct(Str)              // newtype, distinct, construct with Email("x")
type Handler = fn(http.Request) -> http.Response ! Error uses net
```

A newtype has the equality, hashing, and JSON of its underlying value:
`Email("a@x.io")` encodes as `"a@x.io"`, and a newtype
field of a `derive Json` struct needs no derive of its own (a newtype
whose underlying type is Json is Json):

- `e.0` is the underlying value, typed with the newtype's type arguments
  (`Wrap[Int]`'s `.0` is `Int`); on a `var` it is assignable like a tuple
  field. Any other index is `XO0601`.
- The pattern `Email(p)` (`mod.Email(p)` for another module's newtype)
  matches when `p` matches `e.0`; it is irrefutable when `p` is, so
  `let Email(s) = e` destructures. `Email(..)` matches any value. Without
  parentheses, with other than one positional pattern, or against another
  type it is `XO0302`. When the value is an enum with a variant of the
  same name, the variant is meant.
- Construction and reading are open wherever the type is visible; a type
  that must guard its value is a struct with a non `pub` field.
- `derive Ord` after the declaration (`type Name struct(Str) derive Ord`)
  orders the newtype by its value: `<`, sorting, `min`, `max`, and
  `T: Ord` code see `Name("a") < Name("b")` as `"a" < "b"`. The value's
  type must be `Ord` (else `XO0404`). A newtype is not ordered without
  it, and `Ord` is the only derive it takes (`XO0404` for any other: its
  equality, hashing, and JSON are its value's already),
  apart from `derive Json(via: P, to: f, from: g)`, which gives it a JSON
  form of its own (2.3).

```
type Email struct(Str)

fn domain(e: Email) -> Str {
  let Email(s) = e
  s.split("@").last() ?? ""
}

fn is_blank(e: Email) -> Bool { e.0.trim() == "" }
```

### 2.9 Derived behavior

```
Derive      = "derive" DeriveItem { "," DeriveItem } .
DeriveItem  = QualName [ "(" DeriveArg { "," DeriveArg } ")" ] .
DeriveArg   = ( ident | "match" ) ":" ( ident | string | rawstring | int | Type ) .
```

A `derive` may start a line of its own after the type's body. A derive
argument's value is a type for `via:` only, and each derive names the
keys and values it takes.

Every type automatically implements:

- `Debug`: structural printing used by the debugger, error frames, and `dbg()`.
- `Eq` and `Hash` when all fields do.

A type is *comparable* when it implements `Eq`: every field, enum payload,
tuple element, and element or type argument is comparable. Function values
and handles are not: `Chan`, `Mutex`, `Atomic`, `Scope`,
`Task`, `Listener`, `Conn`, `ServerConn`, `File`, `FileLock`, `Child`, `task.Group`, `task.Semaphore`, `task.Once`,
`http.Router`, `http.Server`, `http.Client`, `http.BodyWriter`,
`http.TlsCert`, `sql.Db`, `sql.Tx`, and the std/testing fakes
(`FakeNet`, `FakeClock`, `MemFs`, `FakeEnv`, `FakeStdio`, `FakeProc`).
A value that holds one, directly or in a field, payload, tuple, or
collection, cannot be compared with `==` or `!=`, cannot be a `Map` key
or `Set` element, and its type cannot `derive Eq`, `Hash`, or `Ord`
(`XO0404`, with a note naming the field that holds the handle). Compare
an identifying field instead (`a.id == b.id`). Interface values compare
through their dynamic value and stay comparable; one whose dynamic value
holds a handle or a function is equal to nothing, itself included (`==`
is false, as for a function value), on every backend. Automatic `Debug` is
unaffected.

Opt in with `derive` on the declaration:

```
pub struct User { ... } derive Display, Ord, Json, OpenApi
```

- `List`, `Map` and `Set` implement `Display` when their element types do, with the same text as `Debug`: `"${[1, 2]}"` is `[1, 2]`, `"${m}"` is `{"a": 1}`, `"${s}"` is `#{"x"}`, in iteration order, strings quoted. `Option` and `Result` do not (unwrap with `??`).
- Derived `Display` prints the same text as `Debug`:
  `NotFound(id: 42)`, `User{id: 1, name: "a"}`. Implement `Display` by hand
  (`fn (e: ApiErr) display() -> Str`) for user facing text.
  Std's error enums implement `Display` by hand and print plain messages
  (`PATH: no such file or directory`, `connection refused`);
  their `Debug` keeps the variant form.
- `Json`, `OpenApi`, and `Proto` derives generate codecs and schemas from the
  same declaration so wire formats and docs cannot drift. JSON rules are in
  `spec/std.md`. **[after 1.0]** `OpenApi` is planned for after 1.0: the derive is reserved,
  accepted only when every field derives it too, and nothing is generated.
- `derive Proto` generates the Protocol
  Buffers wire codec, read through `protobuf.marshal` and `protobuf.unmarshal`.
  `derive Proto(name: "pkg.Msg")` gives the message's full name
  (`protobuf.message_name` and `descriptor`; without it the
  module path and the type name, where a module without an xo.mod takes its
  directory's name, the same from any working directory). Every field carries its number as a `proto` tag, `name proto "N": T`, with
  the options `zigzag` (sint32, sint64), `fixed` (fixed and sfixed types; on a
  Map field the two name the value's encoding, and `keyzigzag` and `keyfixed`
  the key's), `name=NAME` (the field's, or after `oneof` the
  oneof's, name in the message when the Xo field has another: the
  descriptor's name) and
  `unpacked` (a List of numbers, Bools or enums written one key per element,
  proto2's default `repeated` form) and `group` (a message field, alone, in
  an Option or in a List, written as a proto2 group or an editions
  `DELIMITED` message: a START_GROUP tag, the fields, an END_GROUP tag of the
  same number, no length; its descriptor kind stays `Message`) after a comma. A field of type Int, Int32, UInt32, UInt64, Float, Float32,
  Bool, Str, Bytes, an Int valued enum (an int32 enum: the reader keeps a
  varint's low 32 bits, as protobuf-go), or a struct that derives Proto (of
  any file of the package, or `m.T` of an imported module: its generated
  functions are m's, so a struct of another package is `pub`) maps to the
  scalar or message of that name; an Option is a
  field with explicit presence, a List is repeated (numbers and Bool packed
  unless `unpacked`; the reader accepts both forms), and a Map keyed by Int, Int32, UInt32, UInt64, Str or Bool is a
  map field. An enum with one payload field per variant (`Circle as "2"(r: Int)`)
  is a oneof, held in a field tagged `proto "oneof"` of type `Enum?`. One
  `Bytes` field tagged `proto "unknown"` keeps the fields the reader did not
  know. Output is wire identical to Go's `proto.Marshal` with deterministic
  map order; a wire type that does not match a field is read as unknown, as
  in Go. `XO0422` is a missing, repeated or reserved number or an unknown
  option, `XO0425` a field type the derive cannot map.
- `SqlRow` (structs only) generates a decoder from a std/sql row: each field
  is read from the column of the same name, or of its wire name or
  `case:` rule (2.2; `spec/std.md` 10.4).

- `Xml` (structs only, no type parameters) gives the struct Go's
  encoding/xml Marshal and Unmarshal through `xml.encode_value(v,
  indent)` and `xml.decode[T](text)` (`spec/std.md` 34).
  - A field's tag is its `xml` string, else its `as` string, else its
    name, in Go's tag text: `name`, `name,attr`, `,chardata`, `a>b>c`,
    `,omitempty`, and `-`. `innerxml` and `comment` are not yet
    supported (`XO0426`).
  - Field types are Str, Int, Float, Bool, a struct that derives Xml,
    each alone, as an Option, or in a List (`XO0425` for another type, a
    struct with type parameters, or a struct that does not derive Xml).
  - The expansion is ordinary Xo: the checker parses generated functions
    (`xml_write__T`, `xml_zero__T`, `xml_merge__T`, `xml_from_tree__T`,
    `xml_encode__T`, `xml_decode__T`) into the module as a file of its
    own, so every backend compiles the same code. A diagnostic in them is
    reported at the field. They are not declarations of the program:
    `xo symbols`, `def`, `refs`, `doc`, and the formatter leave them out.
  - A call of `xml.encode_value` or `xml.decode` is rewritten to the
    generated function of its type; a type parameter or a struct that
    does not derive Xml is `XO0427` or `XO0404`.

- `Yaml` (structs only, no type parameters) gives the struct gopkg.in/yaml.v3's
  decoding and encoding through `yaml.decode[T]`, `yaml.decode_all[T]`, `yaml.encode_value[T]` and `yaml.encode_all[T]`
  (spec/std.md 63). A field's key is its `yaml` string, else its `as` string, else its name; the options after a comma are
  `omitempty`, `flow` and `inline`, and the name `-` leaves the field out. Field types are Str, Int, Float, Bool, Duration, Bytes, a struct that
  derives Yaml, an Option, a List, or a Map[Str, V] of those (`XO0425` for another type). The expansion is ordinary Xo as for
  `Xml` (`yaml_zero__T`, `yaml_merge__T`, `yaml_set__T`, `yaml_known__T`, `yaml_from_node__T`, `yaml_decode__T`,
  `yaml_decode_all__T`, `yaml_write__T`, `yaml_fields__T`, `yaml_encode__T`, `yaml_encode_all__T` and one `yaml_dec__TYPE`
  and `yaml_enc__TYPE` a field type), and a call of one of the four functions is rewritten to the generated function.

- `Cbor` (structs, and plain enums without type parameters) gives the struct fxamacker/cbor/v2's typed encoding and decoding
  through `cbor.marshal[T]`, `cbor.unmarshal[T]` and `cbor.unmarshal_prefix[T]` (spec/std.md 50). A field's key is its
  `cbor` string, else its `as` string, else its name under `derive Cbor(case: snake | camel | pascal | kebab)` (as for `Json`, 2.2), else its name; the options after a comma are `omitempty`, `omitzero`,
  `keyasint` and `toarray` (on the first field: the struct is an array), and the name `-` leaves the field out (`XO0422` for another option). Field types are Str, Int, Float, Bool,
  Bytes, Time, Duration, a cbor.Value, a cbor.Raw (the item kept as its bytes), a struct that derives Cbor, an Option, a List, or a Map[Str, V] of those (`XO0425`
  for another type). The expansion is ordinary Xo as for `Yaml` (`cbor_zero__T`, `cbor_rd__T`, `cbor_wr__T`,
  `cbor_marshal__T`, `cbor_unmarshal__T`, `cbor_unmarshal_prefix__T` and one `cbor_rd__TYPE` and `cbor_wr__TYPE` a field
  type), and a call of one of the three functions is rewritten to the generated function.
  On an enum a unit variant is the text of its name (`as "x"` on the variant renames it, `derive Cbor(case:)` converts it as `derive Json` does), a variant with fields a one entry
  map from its name to a map of its fields keyed by field name (a lone unnamed `from` field is the value itself), and a
  struct field of an enum type uses the same form; an unknown variant is `CborErr.Type`.
  `derive Cbor(tag: N)` (N an unsigned integer literal, not 0 to 3 or 55799, `XO0422`) writes the
  struct's or enum's value as CBOR tag N around it wherever it appears (fxamacker's TagSet with EncTagRequired; the
  expansion's `cbor_rd0__T`, `cbor_wr0__T` and `cbor_put0__T` are the untagged forms). `tag_rule:` sets the decode
  as DecTagMode: `optional` (the default) takes the value tagged N or untagged, `required` refuses it untagged
  (`CborErr.Type`, `cannot unmarshal KIND into Go value of type T (expect CBOR tag value)`), `ignored` skips any tags.
  Under `optional` and `required` any other tags (self-described 55799 tags dropped first) are `CborErr.Type` with
  WrongTagError's text, `wrong tag number for T, got [M ...], expected [N]`. `tag_rule:` without `tag:`, or another
  rule, is `XO0413`.

- `Asn1` (structs without type parameters) gives the struct Go's encoding/asn1 DER encoding through
  `asn1.marshal[T]`, `asn1.unmarshal[T]` and `asn1.unmarshal_prefix[T]`, each with Go's MarshalWithParams /
  UnmarshalWithParams tag text as `params` (spec/std.md 78). A field's options are its `asn1` string, Go's struct tag
  text unchanged (`optional`, `explicit`, `application`, `private`, `tag:N`, `default:N`, `set`, `omitempty`, `utf8`,
  `ia5`, `printable`, `numeric`, `utc`, `generalized`); an unknown option, or one the field's type cannot take, is
  `XO0422` (Go ignores it). Field types are Bool, Int, big.BigInt, Str, Bytes, Time, time.Civil (any year),
  asn1.Oid, asn1.BitString, asn1.Enumerated, asn1.Value (any value, Go's RawValue), a struct that derives Asn1, a
  List of those (SEQUENCE OF, or SET OF with `set`), or an Option of one (`XO0425` for another type); a first field
  of type asn1.RawContent receives the struct's whole encoding and, when not empty, is what marshal writes. An Option
  is absent as None; a plain `optional` Bool, Int, Str, Bytes, List or Enumerated is absent as its zero (or the
  `default:N` value), which marshal leaves out, and `optional` on another type needs an Option. `unmarshal` refuses
  trailing data after the struct's fields are read. The expansion is ordinary Xo (`asn1_rd__T`, `asn1_wr__T`,
  `asn1_marshal__T`, `asn1_unmarshal__T`, `asn1_unmarshal_prefix__T` and one `asn1_rd__TYPE` and `asn1_wr__TYPE` a
  field type) over std/asn1's FieldReader and with_field, and a call of one of the three functions is rewritten to
  the generated function.

### 2.10 Implicit conversions

There are exactly three, and each applies only where the target type is
already known:

1. A `T` where a `T?` is expected becomes `Some(T)`.
2. A value where an interface type is expected (a parameter, a field, a
   collection element, a return) becomes that interface, if the type
   implements it. This includes passing a capability fake where the
   capability interface is expected.
3. An error at a `?` site converts to the enclosing error type (2.6).

An `if` or `match` whose type is already known (an annotated `let`, an
argument, a field, a return) passes that type to each arm, so each arm
converts on its own: `let s: Stream = if tls { tls_conn } else { conn }`
and `let x: Int? = if c { 1 } else { None }` check. Without a known
type, conversions are not applied when joining branches: the arms must
already agree (`let y = if c { 1 } else { None }` is `XO0401`, branches
have different types). Conversions are not applied to the `else` value
of `requires`. Comparing `opt == v`
wraps `v` in `Some`.

Everything else, including all numeric conversions, is explicit.

---

## 3. Declarations and statements

```
Stmt        = LetStmt | VarStmt | ConstDecl | DeferStmt | ForStmt | WhileStmt
            | SimpleStmt .
SimpleStmt  = "return" [ Expr ] | "break" [ ident ] | "continue" [ ident ]
            | Assignment | Expr .
DeferStmt   = "defer" ( SimpleStmt | Block ) .
Block       = "{" { Stmt } "}" .

Expr        = Binary .
Binary      = Operand { BinOp Operand } [ "??" ( Exit | ErrArm ) ] .
BinOp       = "??" | "||" | "&&" | "==" | "!=" | "<" | "<=" | ">" | ">=" | ".." | "..="
            | "+" | "-" | "|" | "^" | "*" | "/" | "%" | "<<" | ">>" | "&" .
Exit        = "return" [ Expr ] | "break" [ ident ] | "continue" [ ident ] .   // type Never
ErrArm      = ident "=>" SimpleStmt .                  // r ?? e => body (2.6)
Operand     = Unary [ "is" Pattern ] .
Unary       = { "-" | "!" | "~" } Postfix .
Postfix     = Primary { "." ident | "." int | TypeArgs | Call | Index | "?"
            | "with" FieldInits | FieldInits } .       // FieldInits: after a type name
TypeArgs    = "[" TypeArg { "," TypeArg } "]" .
Call        = "(" [ Arg { "," Arg } ] ")" .
Arg         = [ ident ":" ] Expr .
FieldInits  = "{" [ FieldInit { "," FieldInit } ] "}" .
FieldInit   = ident ":" Expr .
Primary     = ident | Literal | "???"
            | "(" ")" | "(" Expr ")" | "(" Expr "," [ Expr { "," Expr } ] ")"
            | "[" [ Expr { "," Expr } ] "]"            // List
            | "{" [ MapEntry { "," MapEntry } ] "}"     // Map
            | "#{" [ Expr { "," Expr } ] "}"           // Set
            | Block | IfExpr | MatchExpr | ScopeExpr | SelectExpr | FnLit
            | "while" Block .                         // infinite loop, type Never
MapEntry    = Expr ":" Expr .
```

Operator precedence, highest first: postfix (`. () [] ?`), unary
(`- ! ~`), `* / % << >> &`, `+ - | ^`, `.. ..=`, `== != < <= > >= is`,
`&&`, `||`, `??`. Each level is left associative except `??`, which
groups to the right. A `Postfix` is `TypeArgs` or an `Index` by the rule
of section 15, and `FieldInits` follows only a type name (a struct
literal, 2.2).

Inside a block, a declaration other than `const` is an error: a local
function is a closure bound with `let` (3.3).

### 3.1 Bindings

```
ConstDecl   = "const" ident [ ":" Type ] "=" Expr .
LetStmt     = "let" Pattern [ ":" Type ] "=" Expr .
VarStmt     = "var" ( ident | Pattern ) [ ":" Type ] "=" Expr .   // Pattern: tuple, list or struct
```

```
let x = 10            // immutable binding
var total = 0         // mutable binding
total += x
let (q, r) = (7 / 2, 7 % 2)   // a pattern binds each name
var (lo, hi) = (0, 10)        // every name mutable
const MAX_USERS = 1000
const DEFAULT = Config{port: 8080}
```

- `const` may appear at top level or in a block. A block constant's
  initializer must be a compile time value: literals, other constants,
  struct and enum construction, and collection literals of those
  (`XO0408`).
- A top-level constant's initializer may also call functions:
  `const RFC3339 = time.layout("...")`, `const CRC = make_table(0xedb88320)`.
  Such a constant is computed once per process, at its first read, and
  shared by every task: a reader that comes while another task computes
  it waits. The initializer must perform no effect (`XO0415`), and the
  value may hold no handle (`Mutex`, `Chan`, `Atomic`, `Task`, a file;
  `XO0416`), so a constant is an immutable value, never a global
  variable. A fault in the initializer is stored, and every read of the
  constant, the first and each later one, raises it again. A read of a
  constant during its own initialization (through a function it calls)
  faults with `XO-F009`.
- A top-level constant may embed files at build time:
  `const PAGE: Str = embed("static/index.html")` (the file's text, valid
  UTF-8), `const LOGO: Bytes = embed("logo.png")` (its bytes), or
  `const SITE: embed.Dir = embed("static")` (std/embed: every file a
  path or glob names, `*`, `?`, `[a-z]`, `**`; a directory brings its
  files except names starting with `.` or `_`, unless the pattern starts
  with `all:`). The path is one string literal, relative to the directory
  of the declaring file and inside the module (no absolute path, `..`, or
  symbolic link), and the constant declares its type. The constant is a
  literal of the files' contents from the check on, so every backend
  embeds the same bytes, and a change to an embedded file rebuilds what
  reads it. An embed may hold 64 MiB and a program's embeds 256 MiB. A
  module that declares its own `embed` uses it. Errors: `XO1506` (no file,
  too many, too large), `XO1507` (outside the module), `XO1508` (a `Str`
  that is not UTF-8), `XO1509` (any other use). An `embed.Dir`'s keys
  are those relative paths, so `embed("static")` holds
  `static/index.html`; `read`, `read_text`, or `contains` on such a
  constant (or a literal `.sub` of one) with a literal path it does not
  hold is the warning `XO1511`, with the key that ends with the path as a
  fix. A path computed at run time is not checked.
- A top-level `Bytes` constant may hold a package of the same module
  built for another target:
  `const CLIENT: Bytes = embed.build("example.com/app/client", "wasip1/wasm")`.
  The package is a `main` package named by its import path and the
  target a string literal; `wasip1/wasm` is the one target allowed. The
  driver builds it (a nested build with its own caches) and the
  constant is a literal of the output, which counts against the embed
  limits; the output's SHA-256 joins the declaring module's keys and the
  nested build's source files join the program's inputs, so an edit to
  the built package rebuilds the program. The built package may not
  itself use `embed.build` (one level). Errors: `XO1519` (another target,
  a package outside the module or the declaring one, a constant not
  typed `Bytes`, a nested `embed.build`); a failed nested build ends the
  command with its diagnostics. Editors check without building: the
  constant is empty there.
- Unused local bindings, local constants, and imports are errors (`XO0110`). Not covered:
  function and closure parameters, names starting with `_`, and `_` itself.
  `xo fix` renames an unused binding or local constant to `_name` (removing
  it could drop its value's effects) and removes an unused import. `xo check --wip` reports `XO0110` and
  `XO0209` (section 2.6) as warnings, for checking code still being written;
  a normal check and every build reject them.
- Shadowing in the same block is an error. Shadowing in a nested block is
  allowed.

### 3.2 Functions

```
FnDecl      = "fn" [ Receiver ] ident [ TypeParams ] Params [ "->" Type ] [ ErrSpec ]
              { FnClause } Block .
Params      = "(" [ Param { "," Param } ] ")" .
Param       = [ "var" ] ( ident ":" Type [ "=" Expr ] | "self" ) .   // self: interface methods only
FnClause    = EffectClause
            | "requires" [ "(" "debug" ")" ] Expr [ "else" Expr ]
            | "ensures" [ "(" "debug" ")" ] Expr
            | "as" "c" string .                      // a C export
```

The `->` and each clause may start a line of their own.

```
/// Returns the user with the given id.
pub fn fetch_user(db: Db, id: Int) -> User ! LoadErr
  uses net
  requires id > 0
{
  let row = db.query_one("select id, name, email from users where id = $1", id)?
  User{id: row.int("id")?, name: row.str("name")?, email: row.str_opt("email")?, created: row.time("created")?}
}
```

- The last expression of a block is its value. `return` exits early. An empty
  body `{}` has type `()`.
- A block whose last item is a statement (an assignment, `let`, `for`,
  `while cond`, `defer`) has type `()`.
- `while { ... }` with no `break` has type `Never`, so it may end a function
  body of any type (all exits are `return`).
- Parameters are immutable unless declared `var` (in out, see 3.3). Named
  arguments are allowed and recommended when a call has more than two
  parameters of the same type: `transfer(from: a, to: b, amt: 5)`. Positional
  arguments must come before named ones.
- Default parameter values are allowed: `fn listen(addr: Str, backlog: Int = 128)`.
  A call through an interface (an interface value or a constrained type
  parameter) that omits an argument uses the interface method's default.
- No variadic functions. Pass a `List` or `Map`.
- **C exports**: a top
  level `pub fn` of the root package with the clause `as c "name"` is the C
  function `name` of a library built with `xo build --lib=shared` (or
  `--lib=static`; the native backends and LLVM):
  `pub fn add(a: Int, b: Int) -> Int as c "geo_add" { a + b }`. Its
  parameters are `Int` (C `int64_t`), `Float` (`double`), `Bytes`
  (`XoBytes {const uint8_t *p; int64_t n}`) or `Str` (`XoStr
  {const char *p; int64_t n}`, n bytes of UTF-8, no NUL needed), borrowed
  for the call: Xo copies the bytes, and a `Str`'s invalid UTF-8 arrives
  as U+FFFD per byte of an invalid sequence), or a value of any other type but `Bool` and
  function types, which C holds as an `XoHandle` (a `uint64_t` the
  library's table keeps the value under until `xo_release(h)`; using a
  released handle, or one holding another type, faults; an `Option[T]`
  of such a T is 0 for `None`, else T's handle, while an Option of
  `Int`, `Float`, `Str` or `Bytes` is a handle of the Option), at most 8
  integer words (a `Bytes` takes 2); its result is `Int`, `Float`,
  `Bytes` or `Str` (C's `XoBytes` or `XoStr`: a copy in C's malloc with a
  NUL past its n bytes, which the caller frees with `xo_free(p)`), a
  value held by an `XoHandle`, or none, with or without an error type: a
  function that can fail (`-> T ! E`) takes a last C parameter
  `int32_t *err`, set to 0 on success and to 1 on failure (NULL: not
  set), returns 0 on failure (`{NULL, 0}` for `Bytes` or `Str`), and leaves the error's text (its `Display`)
  for `xo_last_error()`, the calling thread's last error (a NUL terminated
  string the thread's next error replaces). The name is a C identifier
  outside the `xo_` names. It is not a method, generic, or a function with
  `var` parameters (XO1518). The library starts the runtime
  when it is loaded (its constructor, `xo_init(argc, argv, envp)`, which
  a C caller may also call; a second call does nothing). `--lib` writes the
  header `NAME.h` beside the library, and a package with `fn main` is not
  a library. A fault in an export aborts the process. A program build
  ignores the clause. On windows/amd64 and windows/arm64 `--lib=shared`
  writes a DLL (Xo's PE linker; `-o NAME.dll`, header `NAME.h`, import
  library `NAME.lib` for MSVC's link and lld-link) that
  exports `xo_init`, `xo_last_error`, `xo_release`, `xo_free` and the
  `as c` functions by name; it runs nothing while it loads (DllMain runs
  under the loader lock), so the runtime starts on the first call of
  `xo_init` or of an export, and a thread's runtime state is released
  when the thread exits. The header's types are the C ABI's own: Win64
  passes and returns `XoBytes` and `XoStr` through pointers, which a C
  compiler does from the header. `--lib=static` is not yet available
  for windows.
  With `--targets=wasip1/wasm`, `--lib=shared` writes `NAME.wasm`, a WASI
  reactor (`--lib=static` is an error, and so is a package
  with no `as c` function): no `_start`; the host calls `_initialize` once,
  then any export, each `as c` function by its name. `Int` is i64, `Float`
  f64, a handle i64. A `Str` or `Bytes` parameter is two i32s, the address
  and length of bytes the host wrote into a block from
  `xo_alloc(len: i32) -> i32` (released when the export returns). A `Str`
  or `Bytes` result is allowed: the export returns its bytes' address
  (i32), `xo_result_len() -> i32` its length, valid until the next export
  that returns one. A function that can fail takes no `err` parameter:
  after each call `xo_failed() -> i32` is 1 when it failed (the value is
  then 0, or empty), and `xo_last_error() -> i32` and
  `xo_last_error_len() -> i32` the error's text (empty after a success),
  valid until the next call that can fail. A fault writes its report to
  stderr and traps; the instance is dead. No header is written.

### 3.3 Closures

```
FnLit       = "fn" "(" [ LParam { "," LParam } ] ")" [ "->" Type ] [ ErrSpec ]
              [ EffectClause ] Block .
LParam      = [ "var" ] ident [ ":" Type ] .
```

```
let double = fn(x: Int) -> Int { x * 2 }
xs.map(fn(x) { x * 2 })                         // types inferred from context
srv.handle("GET /hi", fn(req) { http.text(200, "hi") })
let load = fn(id: Int) -> User ! LoadErr uses net { store.get(id)? }
```

- Parameter and return types may be omitted when the expected function type
  is known.
- Closures capture by value. Mutating a captured `var` inside a closure is
  error `XO0502`. To share mutable state with a closure, capture a `Mutex` or
  `Atomic` handle.
- Creating a closure performs no effects; calling it does.
- `return` inside a closure returns from the closure.
- Effects of a closure are inferred from its body unless declared.
- A closure whose body never completes normally (it ends in `while { ... }`
  without `break`, `fault(...)`, or another `Never` expression) and whose
  result type nothing else determines has result type `Never`, so
  `s.spawn_background(fn() { while { ... } })` needs no type argument
  (`Task[Never, E]`).

### 3.4 Methods

```
Receiver    = "(" [ "var" ] ident ":" Type ")" .
```

```
fn (u: User) display_name() -> Str { u.name }

pub fn (var a: Account) deposit(amt: Money) requires amt > 0 {
  a.balance += amt
}
```

- A `var` receiver mutates the caller's binding in place (in out semantics). It
  can only be called on a `var` binding (error `XO0501`), a `var` parameter, or
  a field of one (`st.users.put(k, v)` where `st` is `var`).
- Methods may be declared only in the module that declares the type.

### 3.5 Control flow and patterns

```
ForStmt     = [ ident ":" ] "for" Pattern [ "?" ] "in" Expr [ "bound" Expr ] Block .
WhileStmt   = [ ident ":" ] "while" [ ( Expr | "let" Pattern "=" Expr ) [ "bound" Expr ] ]
              Block .
IfExpr      = "if" ( Expr | "let" Pattern "=" Expr ) Block [ "else" ( IfExpr | Block ) ] .
MatchExpr   = "match" Expr "{" { MatchArm } "}" .
MatchArm    = Pattern [ "if" Expr ] "=>" SimpleStmt .
Pattern     = PatAlt { "|" PatAlt } .
PatAlt      = "_" | ident | [ "-" ] Literal [ ( ".." | "..=" ) [ "-" ] Literal ]
            | "(" ")" | "(" Pattern ")" | "(" Pattern "," [ Pattern { "," Pattern } ] ")"
            | ident { "." ident } [ "(" PatFields ")" ]          // variant
            | ident { "." ident } "{" PatFields "}"              // struct
            | "[" [ PatElem { "," PatElem } ] "]" .               // ".." at most once
PatElem     = Pattern | ".." .
PatFields   = ".." | PatField { "," PatField } [ "," ".." ] .
PatField    = [ ident ":" ] Pattern .
```

Match arms are separated by newlines or commas. In `PatAlt`, a lone
lowercase name binds, and a name starting with an uppercase letter, or a
dotted path, is a variant; a struct pattern's last name starts with an
uppercase letter.

A struct literal in the condition or iterated value of `if`, `for`,
`while` or `match`, before the block, is parenthesized, as in
`if p == (P{x: 1}) { }` (`XO0163`).

```
if cond { ... } else if other { ... } else { ... }   // also an expression

for x in xs { ... }
for (i, x) in xs.indexed() { ... }
for (k, v) in m { ... }
for job in jobs_chan { ... }  // receives until the channel is closed and drained
for b in data { ... }         // each byte of a Bytes, as a UInt8
for i in 0..10 { ... }        // half open range, 0..=10 is inclusive
for _ in 0..3 { ... }
while cond { ... }
while let Some(job) = queue.pop() { ... }  // until the pattern fails
while { ... }                 // infinite loop
for x in xs bound 64 { ... }  // a loop bound: a contract (below, 6.5)
while cond bound 1000 { ... }

match code {
  200..=299 => "ok"
  429 | 503 => "retry later"
  _ => "error"
}
```

- `if` without `else` has type `()`.
- `for` iterates over a List, Buf, Set, Map (as `(k, v)` tuples), Chan, Range,
  Bytes, or a value whose type has a `next()` method (below). Over `Bytes` it yields each byte as a `UInt8`, in order;
  a byte compares with an ASCII rune literal
  (`b >= 'a'`) and converts with `Int(b)`. Index pairs come from
  `xs.indexed()` on a List; for Bytes, loop over `0..data.len()` and
  read `data[i]`. A `Str` is not iterable: choose `.runes()` or
  `.bytes()`.
- Iterating a user type. A value whose type has a method
  `next()` with no parameters returning `T?` may be iterated: `for x in v
  { body }` is `while let Some(x) = v.next() { body }`. v is read again
  for each call when it is a place (a name or a field path), so a
  `next(var self)` updates it and it holds the last state after the loop
  (it must then be a `var`); any other v is evaluated once. Patterns,
  `bound`, `break` and `continue` work as in any `for`. When `next()`
  returns `T? ! E`, the loop says where the error goes with `?` after its
  pattern: `for page? in pages { }` is `while let Some(page) =
  pages.next()? { }`, so an error from any step propagates as `?` does
  (2.6). A `?` that does not match `next()` (left out where it can fail,
  written where it cannot or on a builtin iteration), or a `next()` that
  does not return an Option, is `XO0436`. To handle the error inside the
  loop, write `loop { match v.next() { ... } }`.

  ```
  var pages = s3.ListObjectsV2Paginator.new(client, req)
  for page? in pages bound 10000 {
    for obj in page.contents { os.stdio.println(obj.key ?? "") }
  }
  ```
- `while let pattern = value { ... }` computes `value` before each
  iteration and runs the body while it matches the pattern, with the
  pattern's names bound in the body; the loop ends at the first value
  that does not match. Any refutable pattern works
  (`while let Tok.Num(n) = next()`), and `while let v = opt` is
  shorthand for `while let Some(v) = opt`, as with `if let` (2.5).
  `bound N` follows the value: `while let Some(x) = q.pop() bound 64`.
- `x is Pattern` is a `Bool` expression that tests a pattern without binding
  names: `expect(r is Err(Timeout))`, `if resp is Ok(_) && retries < 3`.
  `is` is a contextual word in operator position (precedence of `==`), so it
  combines with `&&` and `||` like a comparison.
- Compound assignment works for `+= -= *= /= %=` on `var` bindings and their
  fields. There are no bitwise compound assignments.
- A value counts as stored again (for XO0520) by any later `push`, `put`,
  `insert`, `set`, `add`, `update`, or `m[k] = v` of it, including later in
  the same loop.
- Tuple fields are `t.0`, `t.1`, ...
- `match` is an expression. Arms are separated by newlines. An arm body may be
  an expression, a block, or a single statement such as an assignment (type
  `()`): `Timeout => last = Some(AttemptErr.Timeout)`.
- Labeled loops: `outer: for ... { break outer }`.
- **Loop bounds**. `bound N` after the iterated value of a
  `for` or the condition of a `while` states that the loop runs at most N
  iterations; N is a constant Int expression (literals, `const` names,
  `+ - * / %`), not negative, else `XO1402`. A `for` over a range with
  constant ends that is longer than N is `XO1402`. Otherwise the bound is
  checked at run time on every backend: starting iteration N + 1 faults
  with `XO-F006` (`loop ran past its bound of N iterations`). Like a
  `requires` clause it is a contract (9.1): `xo test` fuzzes a function
  with a bounded loop. Real-time functions (6.5) need a bound on every
  loop whose count is not constant. `while { }` takes no bound; write
  `while true bound N { }`.
- `defer stmt` or `defer { ... }` runs when the enclosing **block** exits (not
  the function, unlike Go), in reverse order, including on errors, faults, and
  cancellation. Values are read when the deferred code runs.
- Deferred code is **shielded from outer cancellation**: cancellation from
  outside the `defer` does not reach it (including when it opens its own
  scope or timeout), so cleanup such as removing a temp file works after a
  timeout. Scopes and timeouts opened **inside** deferred code cancel
  normally, and nested `defer` blocks shield only against cancellation from
  outside themselves. A shielded `defer` that runs longer than 5 seconds
  of real time faults (`XO-F005`).
- The native backends (`--backend=llvm`, `--backend=arm64`) run deferred
  code on every way out alike, faults included.
- Deferred code that faults ends there; the deferred code registered
  before it and that of the blocks around it still runs, and the new
  fault replaces the one being unwound, if any (the last fault is
  reported). The task is no longer shielded afterwards. Every backend
  behaves this way.

**Patterns** are used in `match`, `let`, `var`, `if let`, `while let`, and `for`:

| Pattern | Matches |
|---|---|
| `_` | anything, binds nothing |
| `x` | anything, binds `x` |
| `42`, `"GET"`, `'a'`, `true` | equal literal |
| `1..=9`, `'a'..='z'` | value in inclusive range |
| `p1 \| p2` | either (both must bind the same names) |
| `(a, b)` | tuple |
| `Some(p)`, `None`, `Ok(p)`, `Err(p)` | prelude variants |
| `Timeout`, `http.ClientErr.Canceled` | unit variant, bare or qualified |
| `NotFound(p)` | variant fields positionally, in declared order |
| `NotFound(id: p)` | variant fields by name; `..` ignores the rest: `Db(msg: m, ..)` |
| `Variant(..)` | variant with any fields |
| `User{id: p, ..}` | struct fields by name |
| `[]`, `[first, ..]`, `[.., last]`, `[a, .., z]` | list shape (`..` at most once, anywhere) |
| `(p)`, `()` | grouping, unit |

Patterns nest: `Some(Ok(v))`, `Err(LoadErr.NotFound(id))`.

A name in a pattern that is a `const` of the current module, or `mod.NAME`
for a `pub const` of an imported module, matches by equality with the
constant's value instead of binding:
`match status { OK => "done", NOT_FOUND => "missing", _ => "other" }`. A
variant of the matched enum, or of the prelude, with that name wins over a
constant. A name spelled like a constant (upper case, digits and
underscores, two or more characters) that is neither a constant nor a
variant is `XO0430`, so a misspelled constant cannot bind a name that
matches everything. A match over a constant pattern still needs a `_` or
binding arm (`XO0301`).

An unguarded `_` (or catch all binding) arm that hides variants of an enum
declared in the same module is warning `XO0305`: list the variants, so that
adding one later is a compile error at every `match`. Enums from other modules
may use `_`, since their owners can add variants, and an open enum (2.3) of
another package needs one (`XO0306`). A `_` arm that hides at
least 8 variants and more than half of the enum is a default ("these few are
special, the rest are not", as on a token kind enum) and is not reported; the
warning names at most 8 hidden variants, then how many more.
An `UpperCamel` name in a pattern always refers to a variant; bindings are
`snake_case` (1.5), so the two never collide.
`let` requires an irrefutable pattern (`let (a, b) = pair`), and so does
`var` with a pattern (`var (a, b) = pair`, `var Point{x, y} = p`;
a list pattern other than `[..]` can fail, `[]` not
matching, so it is `XO0303` here): every name it binds is mutable,
as one `var` per name would be.

### 3.6 Indexing and slicing

```
Index       = "[" ( Expr | [ Expr ] ( ".." | "..=" ) [ Expr ] ) "]" .
```

- `xs[i]` on `List`, `Bytes`: faults when out of range. `xs.get(i)` returns `T?`.
- The index (in a read, an assignment, and `get`) and the bounds of a slice
  may be any integer type, `Int`, `Int8`..`Int64` or `UInt8`..`UInt64`:
  it is widened to `Int` and then bounds-checked. A
  `UInt64` above `Int`'s range wraps to a negative `Int` and so is out of
  range (the fault prints the wrapped value). Any other type, `Rune` and
  `Float` included, is `XO0401`; this is the only implicit numeric
  conversion (2.1 has none other).
- `Map` cannot be read by index: `m[k]` in an expression, or an in place change
  through it (`m[k].f = v`, `m[k] += 1`, `m[k].push(x)`), is error `XO0410`,
  because a missing key is the Map form of a nil dereference. Use `m.get(k)`
  (`V?`), `m.get_or_fault(k, "why the key must exist")`, or
  `m.update(k, init, fn(var v) { ... })`. On a `var` map, the whole value
  assignment `m[k] = v` is allowed and means `m.put(k, v)`.
- `Str` cannot be indexed by position (use `runes()` or slicing).
- Ranges slice: `xs[1..]`, `xs[..n]`, `xs[a..b]` on `List`, `Bytes`, and `Str`
  (byte offsets; slicing a `Str` inside a UTF-8 sequence faults). A range of a
  `Str` or `Bytes` that is not an ordered range of its length faults with
  `slice LO..HI out of range for Str of length N` (`Bytes` in place of `Str`),
  and a `Str` slice whose ends are not UTF-8 boundaries with `slice LO..HI of
  Str splits a UTF-8 sequence`; every backend prints the same text (the corpus
  of internal/stdtest/testdata/faults). Slices of
  immutable values are O(1) and share storage: on native targets the result
  of slicing a `Str` or `Bytes` is a view of the same buffer (no copy), so a
  small view keeps its whole buffer alive (as a Go substring does; there is
  no automatic compaction of a stored view; `s.clone()` makes an explicit
  copy when a piece must outlive a large source; std parsers copy the tokens they keep of a large input, and `xo vet --cost` notes a stored view of a parameter's text, XO0911). A view is never changed in place:
  appending to one, or building on one, copies. A `Str` or `Bytes` value
  holds at most 4294967295 bytes (4 GiB
  less one); an operation that would make a longer one (concatenation,
  appending to a builder) faults with "Str or Bytes longer than
  4 GiB", and `repeat` with "strings: Repeat output over 4 GiB". WebAssembly
  and the Go backend copy a slice (no views) but keep the same limit and
  results. A C ABI export of the native runtime (`xo_x_` names)
  may not return a `Str`, because the second word of a view carries
  its offset: the compiler refuses it ("a C ABI export with a `Str`
  result").

### 3.7 Holes

`???` is a typed hole, valid anywhere an expression is expected.

- `xo check` succeeds with warnings and reports, for each hole, the expected
  type, the effects in scope, and in scope values or functions that fit
  (diagnostic `XO0900`, see toolchain 10.6).
- `xo build` rejects programs with holes. `xo run --holes` and `xo test --holes`
  allow them and fault if a hole is evaluated (`evaluated a hole \`???\``),
  on every backend.

Holes let an agent write a type correct skeleton first and fill it in steps.

---

## 4. Modules and dependencies

### 4.1 Imports

```
UseDecl     = "use" ImportPath [ "as" ident ] | CUseDecl .   // CUseDecl: 4.5
ImportPath  = PathSeg { "/" PathSeg } .
PathSeg     = PathChar { PathChar } .
PathChar    = letter | digit | "_" | "-" | "." .
```

```
use std/http
use std/json as j
use github.com/acme/billing/invoice
```

- The last path segment is the local name unless `as` is given, with `-`
  replaced by `_` (`use acme/rate-limit` binds `rate_limit`). A `/vN` major
  version suffix of a module path is skipped (`use github.com/acme/tick/v2`
  binds `tick`). If the result is
  still not a valid identifier, or is a keyword, `as` is required (`XO0602`).
- A path is segments of ASCII letters, digits, `_`, `-`, and `.` separated
  by `/` (`PathSeg` above). Only the last segment becomes the local
  name, so dashes elsewhere need nothing (`use github.com/xo-lang/xo/lexer`
  binds `lexer`). A leading or trailing `/`, an empty segment, or a
  segment that is exactly `.` or `..` is `XO0158`: import paths are
  absolute, never relative (`use ./lib`), and name each package one way,
  so `deny` rules (4.2) see every import. A `.` inside a segment is fine
  (`example.com`, `.github`, `v1.2`).
- Imports are explicit. There is no dot import or glob import.
- Cyclic package imports are an error (`XO0604`): package a importing b
  and b importing a, whether the two are in one module or in two.
  Requirement cycles between modules are allowed (4.2).
- `std/internal` holds primitives for std's implementation and the Xo
  toolchain's own modules and is not part of std (std.md
  does not list it): only std modules and modules whose path is
  `github.com/xo-lang/xo` or below it may import it. For any other module
  `use std/internal` is `XO0601` (module not found), as the native
  backends' intrinsics (`native/...`) are.
- A program imports std's public modules only: `std/NAME` for
  std/NAME.xo (not the prelude or `std/internal`), and `std/DIR/NAME` for
  a module nested under its parent module std/DIR.xo (`std/term/vt` under
  `std/term`), never under `native`, `llrt` or `testdata`: the modules
  `xo doc std` lists. A `use` of any other file of std (an implementation
  file such as `std/native/http`, a runtime file under `std/native/llrt`,
  a nested file without its parent module) is `XO0612`, with a note naming
  the public module when there is one. Std's own modules are not bound by
  this rule.
- Std-internal names: a `pub` item of a native std
  implementation module (std/native/M.xo, imported as `native/M`) is
  visible to the other native std modules and to nothing else, since
  only std modules may import `native/...` and `use std/M` sees only
  std/M.xo's declarations. A std module calls another's internals this
  way (std/websocket's connection hand-off is
  `native/http`'s `handoff_response`) instead of a registry or a
  marker value; std.md lists none of these names.

### 4.2 xo.mod

```
module github.com/acme/api
edition preview

require github.com/acme/billing v1.4.0
```

`edition` names the module's edition (13); without the line a module is
on the current one. Before 1.0 that is `preview`, the only edition;
`edition 2026`, its old name, is an alias that builds and gets the fixable
note `XO1315`. Any other name stops the check.

Dependencies:

- `require <module path> <version>` requires another Xo module. The module
  path is its git location (`github.com/acme/billing` is fetched from
  https://github.com/acme/billing.git; the module is the repository root
  and its xo.mod declares the same path); the version is a tag `vX.Y.Z`
  (`-prerelease` allowed). A module is required once. (`require go
  <module> <version>`, which pinned a Go module for `use go`, went with
  it in 0.56, 4.4; builds skip a line left from an older release and
  `xo mod tidy` removes it with its `go` lines in xo.lock.)
- A module may live in a subdirectory of its repository, as in Go:
  `github.com/acme/tools/cli` is the directory `cli/` of the repository
  `github.com/acme/tools`, its versions are the tags `cli/vX.Y.Z`, and a
  version is that directory's tree at the tag. On github.com, gitlab.com,
  and bitbucket.org the repository is the first three path elements; on
  other hosts the longest prefix of the path that git answers for is the
  repository. A directory holding its own xo.mod is never part of the
  module around it (it is not fetched, hashed, or vendored with it), and
  the module around it imports its packages only by requiring it, as
  any other module (`XO1306` without the requirement). When a
  subdirectory module's tree has no file named `LICENSE` and the
  repository root has one at the tag, the root's `LICENSE` is part of the
  version's tree (its hash, zip and vendored copy), as Go's module zips.
- There is no `replace`, `exclude`, or `retract` (`XO1301`); local copies
  are reached only through a workspace (below).
- Minimal version selection: the build uses, for each module, the highest
  version that any reached xo.mod requires (the main module's, then those
  of every required version, transitively). No ranges, no solver; a
  version changes only when an xo.mod changes. Requirement cycles are
  allowed and resolved the same way, as in Go (a root module requiring a
  nested one that requires the root back: each module's highest
  required version is selected, the main module's own path aside).
- Imports resolve inside the main module, the embedded `std`, and the
  selected module versions (the longest module path that prefixes the
  import path). A module must require every module it imports from:
  importing a package of a module xo.mod does not require, even one in the
  build because another module requires it, is `XO1306`.
- Fetching runs git and extracts the tag's tree (`git archive`) into a read
  only module cache; no code from a module runs at fetch or build setup
  (no scripts, no hooks). A version that cannot be fetched is `XO1302`.
- Module proxies: `XO_PROXY` lists where versions come
  from, in order: proxy URLs (`http://`, `https://`), `direct` (git), and
  `off` (no fetching); the default is `https://proxy.xolang.org,direct`
  (or `direct` when `XO_GIT_BASE` or `XO_GIT_REWRITE` is set). After a comma the next
  source is tried only when a proxy answers 404 or 410, after a pipe on
  any error. `XO_NOPROXY=<patterns>` (comma separated globs over leading
  path elements, `github.com/acme/*`) always goes direct. The protocol is
  read only HTTP: `<path>/@v/list`, `<path>/@v/<version>.mod`, `.zip`
  (the tree, files under `<path>@<version>/`), and `.lock` (the xo.lock
  lines), the path and version escaped as in the module cache (`!` before
  a lower cased capital). A proxy is not trusted: its tree must declare
  the module path and match xo.lock as a git fetch must. `xo mod proxy
  serve [--addr=host:port] [--fetch] [<cache dir>]` serves a module cache
  this way (`--fetch` fills it from git). A malformed `XO_PROXY` is
  `XO1314`.
- Offline (`--offline` on any command, or `XO_OFFLINE=1`) nothing is
  fetched: every version must be in the module cache or vendored, else
  `XO1303`.
- `xo vendor` copies every selected version into `vendor/<module path>/`
  with `vendor/modules.txt`. When `vendor/modules.txt` exists, builds use
  only vendor/ (no cache, no network); a requirement it lacks is `XO1307`.
- Commands: `xo get <path>[@version|@latest|@none]` sets a requirement
  (latest tag by default) and rewrites xo.mod and xo.lock, and says
  which module version still requires a higher version when the build
  does not select the one set; `xo mod tidy`
  requires every imported module, removes requirements nothing imports
  (unless they raise a version the graph selects), and rewrites xo.lock;
  `xo mod graph` prints the requirement graph as Go's `go mod graph`
  does, one `<module>[@version] <module>@<version>` edge per line (the
  main module without a version), and with `--json` the version selected
  for each module.

Workspaces: an `xo.work` file at or above the main module makes
the modules it lists build from their directories:

```
xo preview
use ./api
use ./billing
```

- `xo <edition>` names an edition as xo.mod's `edition` line does:
  `preview`, or its old name `2026`, which builds and gets the fixable
  note `XO1315` (`xo fix` writes `xo preview`); any other name is
  `XO1301`.
- A listed module overrides every `require` of it; minimal version
  selection runs over the requirements of all listed modules.
- The workspace applies when it lists the main module; `--workspace=off`
  (or `XO_WORK=off`) ignores it, `XO_WORK=<file>` names another one.
- `xo test`, `query`, `edit`, and `mcp` take every listed module as one
  program (a rename reaches all of them, atomically). `xo check` does
  when it is given the workspace's own directory or a walk of it
  (`./...` there); a walk below it (`DIR/...`) checks the modules under
  DIR, and `xo check DIR` of a plain directory DIR's module, each with
  the workspace modules they import, transitively, so modules nothing
  imports cost nothing.
- xo.lock is never written with workspace overrides (`xo get`, `xo mod
  tidy`, and `xo vendor` ignore the workspace); builds record the local
  directories in build information only. A release build (`xo build
  --release`, 8) and `xo build --ci` fail while a workspace overrides a
  required module (`XO1308`).
- `xo.work` is gitignored by `xo init` in a single module repository
  (`xo init` writes .gitignore only in a git repository: a .git at or
  above the module directory); a monorepo may commit it.

Effect ceilings: a `uses` clause after
the version bounds the effects of a dependency.

```
module github.com/acme/api

require github.com/acme/billing v1.4.0 uses none
require github.com/acme/geo v2.1.0 uses net.dial, fs.read
```

- Every call from the requiring module into the dependency (any of its
  packages), and every use of one of its functions as a value, may
  perform only effects within the ceiling (`fs` admits `fs.read`; `uses
  none` admits nothing), else `XO1309` at the call site naming the
  dependency, the ceiling, and the effect. The effects counted are those
  the dependency's function declares; effect variables (6.2) carry the
  caller's own effects and do not count.
- An upgrade whose new version adds an effect to a function this module
  calls therefore fails at that call. A require without `uses` has no
  ceiling. Unknown labels are `XO1301`.
- In a workspace, `use ./billing uses none` in xo.work sets the ceiling
  of that module for calls from the other workspace modules; their
  xo.mod ceilings apply as well.
- `xo get` prints, for every requirement whose version changes, the
  exports added, removed, or changed and the effects added or removed,
  and the exports above the ceiling; `xo get -u` upgrades every
  requirement to its latest version.

Vouches: an escape hatch is code whose
authority the checker cannot see, a `use c` line (4.5). In a module the build gets as a
required version (the module cache or vendor/), each escape hatch needs a
`vouch` line in the xo.mod of a consuming module: the main module, or a
module of the active workspace.

```
vouch github.com/acme/zip v1.2.0 c "zlib.h" uses none
vouch github.com/acme/img v0.3.1 c "png.h"
vouch github.com/acme/pg v1.0.0 go "github.com/jackc/pgx/v5"
```

- `vouch <module path> <version> c "<header>" [uses <effects|none>]`,
  `vouch <module path> <version> go "<Go import path>"`. The header or
  package is the string of the dependency's `use` line; the version is
  the exact version the build selects (a vouch reviews one version's
  code, so an upgrade needs a new one). Malformed lines are `XO1301`.
- A dependency's own vouch lines are ignored: it cannot vouch for itself
  or for its dependencies. The main module's and the workspace modules'
  own `use c` lines need no vouch.
- A vouched `use c` binding performs the vouch's `uses` (the consumer's
  word, not the dependency's), or `ffi` without one. An unvouched escape
  hatch, or one vouched for another version, is error `XO1316` on the
  dependency's `use` line, naming the line to add; an unvouched `use c`
  binding performs `ffi` whatever its own `uses` says. There is no
  machine fix: a vouch is a human review. `xo get` and `xo mod
  accept-effects` refuse a selected version with an unvouched escape
  hatch (`XO1316`, in any of its source files, from syntax) before
  writing xo.mod or xo.lock, `--accept-effects` included: it accepts
  effects, not escape hatches. `xo mod tidy` does not refuse; the
  check then reports them.

Releases: a version is a `vX.Y.Z` tag of
the repository whose root holds the module, or a `<dir>/vX.Y.Z` tag for a
module in the directory `<dir>`. `xo publish [--check]
[--version vX.Y.Z]` compares the exports (the declarations `xo query api`
lists, in every package of the module) and their effects with the
previous tag:

- A removed export, a changed signature, or an effect added to a
  function needs a major version; in a minor or patch release each is
  `XO1310` (before v1.0.0, a minor release may break and a patch may
  not). Added exports need a minor version.
- Without `--version` the release is the next minor version (the next
  patch before v1.0.0), so a breaking change fails unless a major version
  is asked for. The JSON result lists every change, the breaking ones,
  the bump they need, and the smallest version they allow.
- `XO1311` when the release cannot be made: the module is not in a git
  repository, a module in a subdirectory has a path that does not end
  with that directory, the tag exists or is not above the last release, or
  the major version does not match the module path. Without `--check`,
  uncommitted changes are `XO1311` and the module must load and check
  without a workspace.
- Publishing is tagging: `xo publish` prints `git tag vX.Y.Z && git push
  origin vX.Y.Z` (`git tag cli/vX.Y.Z ...` in `cli/`) and runs neither.
- Major versions 2 and above live at a module path ending in `/vN`
  (`github.com/acme/billing/v2`), in the same repository: the xo.mod of
  those tags declares that path, and a require of a path without the
  suffix takes only v0 and v1 tags (`XO1301` otherwise).

Import direction rules: `deny` lines state which
packages of the module may not import which.

```
module example.com/notes

deny example.com/notes/domain -> example.com/notes/store, example.com/notes/api
deny example.com/notes/store -> example.com/notes/api/...
```

- `deny <pattern> -> <pattern>, ...`: a package matching the left pattern
  may not `use` a package matching any pattern on the right. A pattern is
  a package import path (of this module, a required module, or std), or
  such a path ending in `/...`, which matches the path and every package
  under it (`example.com/notes/...` is the whole module, so "`domain`
  imports only std" is `deny example.com/notes/domain ->
  example.com/notes/...`).
- Every direct `use` line is checked, whether the import is used or not:
  a forbidden one is error `XO1312` at the `use` line, naming the rule and
  its xo.mod line; it has no machine fix (removing an import is a design
  change). Transitive edges are not checked: a chain is caught at its
  first forbidden step.
- Rules apply to the packages of the module whose xo.mod holds them
  (the main module, and each workspace module checked as one);
  a dependency's rules are checked when it is built as a main module.
- A malformed `deny` line, or a pattern that names no package, is
  `XO1301` on its line. `xo mod tidy` and `xo get` keep `deny` lines.
- `xo test` checks first, so a broken rule fails the tests too.
  `xo query imports <package>` and `xo query deps <package>` list the
  `use` lines (toolchain 10.3).

`gc` lines tune the garbage collector of a program whose main
module this is; they are ignored in imported modules:

```
gc min_heap 64MiB      // floor of the heap goal
gc percent 200         // GOGC: goal growth over the live heap, or `off`
gc memory_limit 1GiB   // soft memory limit (GOMEMLIMIT)
```

Sizes take `B`, `KiB`, `MiB`, `GiB`, `TiB` (or `KB`, `MB`, `GB`, `TB`, powers
of 1000). Without `gc` lines a program's heap goal is the live heap plus 100
percent of it (as Go's GOGC=100), but never below a floor of 2 MiB per
processor (`GOMAXPROCS`), at least 16 MiB; there is no memory limit. The
environment always wins: `GOGC` set turns the floor off and sets the
percent, `GOMEMLIMIT` replaces `memory_limit`, `XO_GC_MIN_HEAP` replaces
`min_heap` (0 turns the floor off).

### 4.3 xo.lock

Written only by the toolchain. Maps every imported definition actually used to
its content hash.

- Hash is per module version (source tree hash), like Go's `go.sum`:
  `<path> <version> h1:<hash>` for the tree of every selected version and
  `<path> <version>/xo.mod h1:<hash>` for the xo.mod of every version
  version selection read. `xo get` and `xo mod tidy` write it; every
  command that loads the program recomputes the hashes from the module
  cache or vendor/ and compares them. A mismatch (a moved tag, an edited
  cache or vendor copy) is `XO1304` and nothing builds; a version with no
  entry is `XO1305` (run `xo mod tidy`). Malformed lines are `XO1301`.
- Effect lock: xo.lock also records, for each
  selected module (not workspace modules), the effects its exported API
  can reach: `<module path> effects <labels|none>`
  (`github.com/acme/billing effects net.dial,stdio`), the union of the
  effect labels in the `uses` clauses of its `pub` functions and methods
  (every package, test files left out). The line is keyed by module
  path, so it survives an upgrade. Every command that loads the program
  compares each module's effects with its line: an effect the line does
  not admit (`fs` admits `fs.read`) is `XO1317` on that line. `xo get`
  and `xo mod tidy` record a module without a line as it is, narrow a
  line whose module needs less, and fail with `XO1317` (writing nothing)
  when a module needs more. `xo mod accept-effects [<module path>...]`
  (all modules when none is named) and `xo get --accept-effects` record
  the wider effects; `xo check` and `xo build` never do. A module with
  no line (a lock written by an older xo) is not checked.
- Checksum log: with `XO_SUMDB=<name>+<key
  id>+<public key> [<URL>]` (default `off`), the first fetch of every
  module version, from git or a proxy, is checked before it enters the
  module cache: the log's record of the version (its two xo.lock lines)
  must equal the fetched tree's hashes, the record must be in the log's
  signed Merkle tree (inclusion proof), and that tree must extend every
  tree of the log this module cache saw before (consistency proof). A
  failure is `XO1313` and nothing is cached; a log that cannot be
  consulted, or malformed settings, is `XO1314`. `XO_NOSUMDB=<patterns>`
  (as `XO_NOPROXY`, 4.2) names private modules that are never looked up.
  `xo mod sumdb keygen <name> <key file>` makes a log's key (the
  verifier key, printed, is what `XO_SUMDB` names) and `xo mod sumdb
  serve --key=<key file> [--addr=127.0.0.1:7071] [--fetch] <data dir>`
  runs a log, its records kept in the data directory;
  `--copy-to=<bucket URL>` copies each new record to an S3-compatible
  bucket before adding it, `--fill-to=<bucket URL>` writes each version
  it adds to a proxy bucket as `xo mod proxy fill` does, `xo mod sumdb
  restore --from=<bucket URL>
  <data dir>` rebuilds the log from the copies, `--rate` limits the
  lookups that add a version per client and minute (default 60), and
  `GET /index?since=<RFC 3339 time>` lists records added since as JSON
  lines.
  `xo mod proxy fill --to=<bucket URL> <module path>[@version]...`
  writes versions, checked against the log, and their lists into an
  S3-compatible bucket that serves the proxy protocol as static files
  (4.2).
- Definition hashes:
  every top level definition (function, method, type, constant) has a
  content hash `d1:<base64 SHA-256>` over its syntax tree with
  positions, comments, and doc comments dropped, its own name left out
  (functions and constants; a type's name is part of it), local names
  erased (numbered by first binding: `let`, `var`, patterns, loops,
  closure parameters, type parameters, receivers, labels; the
  parameters of declared functions keep their names, which named
  arguments use), imports by path rather than by local name, and the
  definitions of the same module it references replaced by their hashes
  (mutually recursive ones hashed together). `hash` covers that closure,
  `own` the definition alone. `xo query hash <name>` prints them (toolchain 10.3);
  `xo publish` lists every definition, exported or not, whose hash
  differs from the previous release (`changed`, or `changed_via` when
  only a definition it uses changed), next to the API comparison. The
  hashes are syntactic (no types): a method called on a value and other
  modules' definitions are referenced by name. xo.lock does not record
  them.
- **[later]** Hash is per definition: the normalized AST with local names erased
  and referenced definitions replaced by their hashes. Consequences:
  - Two versions of a dependency coexist without conflict. Types from different
    versions are the same type if and only if their hashes are equal.
  - An upgrade that does not change a definition is a no-op for code using it.
  - A name that does not resolve to a hash fails at once with the nearest real
    names suggested (`XO0601`). APIs cannot be hallucinated silently.

### 4.4 Go packages (removed in 0.56)

`use go "path"` was removed in Xo 0.56: a `use go` line is `XO1108`, whose note says
what to do instead. Port the code to Xo (the prelude and std cover most of
Go's standard library), run the Go code as a separate program (the `proc`
capability's commands, std.md 3.8) or as a service called over the network
(std/http), or reach a C library with `use c` (4.5). The codes XO1101 to
XO1103, XO1106 and XO1107 belonged to `use go` and are no longer reported
(toolchain 10.6 keeps their rows).

### 4.5 C headers

```
CUseDecl    = "use" "c" string { "link" string } { CClause } [ "as" ident ]
              [ "uses" ( "none" | EffectList ) ] .
CClause     = "fails" string { string } "on" FailCond FailSource
            | ( "in" | "nullable" ) string { string } int { int } .
FailCond    = "zero" | "negative" | "nonzero" | "value" [ "-" ] int .
FailSource  = "errno" | "last_error" | "result" .
```

A `CClause` may start a line of its own after the `use c` line; the
clauses come in any order. Native builds (the default backend, toolchain 10.1) call
C through bindings generated from a header:

```
use c "tiny.h" link "tiny.c"
use c "zlib.h" link "z" uses none

fn main(os: Os) {
  os.stdio.println("${tiny.tiny_add(2, 40)} ${zlib.crc32(0, b"hello")}")
}
```

- `use c "<header>"` names a header relative to the module directory, or
  one on the C compiler's include path (`zlib.h`). `link "<x>"`, repeated
  as needed, names what to link: a C source, object, or archive relative
  to the module directory (`tiny.c`, `libtiny.a`), or a library name
  without `/` or extension (`z` links `-lz`). `as` sets the local name;
  the default is the header's base name in snake_case. A header with no
  declarations of its own (`windows.h`, or a local `w.h` that only
  includes `windows.h` and `tlhelp32.h`) binds what the headers it
  includes declare, less the C library's, and its own macros.
- The checker binds the header with clang's AST dump
  (`xo bind --c <header>` does it explicitly) into `.xo/cbind/` (or `$XO_CBIND_DIR`): an
  Xo declaration file and a C adapter that the native build compiles and
  links with the program. Function names become snake_case
  (`zlibVersion` is `zlib_version`); struct tags become UpperCamel types.
  A C `enum` the header defines is also bound as a valued enum
  `enum EnumcMode: Int { Up = 0, Down = 1 }` (UpperCamel tag; the prefix
  every enumerator shares, up to a `_`, is dropped and the rest is
  UpperCamel) with `value()`, `E.from(v)` and `E.all()` (2.3). An
  enumerator with a value an earlier one has is a `const` alias of that
  variant. A parameter or result of the enum type is still `Int32`.
- A parameter `const T *p` followed by an integer count, where T is a C
  number type whose size is the same on every target (`float`, `double`,
  the fixed width integers), binds as one `View[T]` parameter:
  the view's bytes are passed in place, not copied, and stay alive
  for the call. A `const unsigned char *` and a length stay `Bytes`.
- Types at the boundary, all copied, none pointing into Xo
  memory after the call returns: `int` is `Int32`, `unsigned` `UInt32`,
  `long` and `long long` `Int`, their unsigned forms `UInt64`, `short`,
  `char`, and their unsigned forms the sized integers, `float` `Float32`,
  `double` `Float`, `_Bool` `Bool`, an enum `Int32`; a `const char *`
  parameter is a `Str` (copied and NUL terminated) and a `const char *`
  result a `Str` (copied; NULL is ""); a const byte pointer followed by an
  integer length parameter is one `Str` (`const char *`) or `Bytes`
  parameter; a struct of exactly a const byte pointer then an integer
  (`struct buf { const void *p; int64_t n; }`) returned by value is a
  `Bytes` result (the n bytes at p copied, NUL bytes kept; a NULL p is
  empty), since a `const char *` result stops at its first NUL; the same
  struct with a non-const pointer (`struct win { void *p; int64_t n; }`)
  returned by value is a `MutBytes` result (spec/std.md 2.2a):
  a window over the C side's n bytes at p, not copied, alive for
  as long as the library keeps that memory (a NULL p or a negative n is
  an empty window); a struct
  of such scalars passed or returned by value is an Xo struct with the
  same fields, copied; a pointer to a struct the header
  declares but does not define is an opaque handle type (a result is
  `T?`, None for NULL). Handles are not comparable (2.9) and Xo never frees
  them: call the library's free function. A typedef chain ending in
  non-const `void *` whose name does not start with `P` or `LP` is a
  handle type too, named after the typedef (Win32's `HANDLE` is
  `Handle`, `HPCON` is `Hpcon`): a result is `H?`, a
  parameter takes `H?` (None passes NULL), and a pointer to one with no
  length after it (`PHANDLE`, `HPCON *`) is an out handle, an extra `H?`
  result. `PVOID` and `LPVOID` are not handles.
- Owned C blocks: a pointer
  to an undefined struct followed later by a pointer to a size
  (`InitializeProcThreadAttributeList`) is an allocator: the Xo function
  returns `T?`, a block of the size C asks for. A pointer parameter to a
  defined struct that is not flat (one with pointers or arrays) takes
  `S?` (None passes NULL), a block `TAG_new()` makes zeroed. Both types
  are counted handles: Xo frees the block at its last release, and a
  function returning such a pointer is skipped. A struct whose first
  member is such a struct (`STARTUPINFOEXW`) has its own `TAG_new()`
  and passes where C takes the inner pointer through the form
  `f_<outer>`. `TAG_FIELD(s)` and `TAG_set_FIELD(s, v)` read and set a
  number, Bool, char or wide char array (`Str`; a `WCHAR` or `wchar_t`
  array converted from and to UTF-8), array element (index arguments) or
  handle field (`H?`) in the block; setting a field that holds an owned
  handle keeps a reference to it until the field is set again or the
  block is freed, and such a field has no getter. An `in` position of C
  type `void *` also takes a handle of the binding, as the pointer
  itself, through the form `f_<handle>`.
- Pointer parameters C writes through: a
  non-const `T *p` to one number or `_Bool` (not followed by a length
  parameter, which makes it a buffer) is in-out: the Xo function takes
  the value C starts from and returns the value C left as an extra
  result, after the C result. A pointer to a flat struct the header
  defines is copied in field by field (`const struct s *`) and, when not
  const, copied back out as an extra result the same way.
  `int divmod(int a, int b, int *rem)` is `fn divmod(a: Int32, b: Int32,
  rem: Int32) -> (Int32, Int32)`; `void fill(INFO *i)` is
  `fn fill(i: Info) -> Info`. A function with such a parameter and a
  result other than a number, `Str`, `Bytes` or a struct is skipped.
- A non-const `T *buf` (`void`, `char` or a number) followed by a length
  parameter (named like `n`, `len`, `size`, `count`, `cap`, or Win32's
  `cch...`, `cb...`) is a buffer C fills: the Xo
  function takes the length, which is the capacity in elements of T (a
  negative one is 0), and returns the buffer as a `Bytes` result (a copy,
  in the C result's place among the extra results). A length passed by
  value returns the whole capacity, zeroed where C wrote nothing; a
  `T *len` C sets returns that many elements and its value as the next
  result, or no bytes when it is past the capacity (the size C needs).
  `long rd(void *buf, size_t cap)` is `fn rd(cap: UInt64) -> (Int,
  Bytes)`; `BOOL name(char *buf, DWORD *len)` is `fn name(len: UInt32)
  -> (Int32, Bytes, UInt32)`.
- Wide strings: a pointer to `wchar_t`, `char16_t` or
  `char32_t`, or to a typedef of one (Win32's `WCHAR`, `LPCWSTR`,
  `LPWSTR`), is text in UTF-16 (a 2 byte unit) or UTF-32 (4 bytes, as
  `wchar_t` is on macOS and Linux). A const one is a `Str` parameter,
  passed with a NUL after it (with a length parameter after it, the
  length is its count of units); a const one as the result is a `Str`
  read up to the NUL; a non-const one before a length is a buffer as
  above, returned as a `Str` up to its first NUL within the length.
  Malformed UTF-8 or UTF-16 becomes U+FFFD. `UINT GetSystemDirectoryW(
  LPWSTR lpBuffer, UINT uSize)` is `fn get_system_directory_w(u_size:
  UInt32) -> (UInt32, Str)`.
- A `#define` whose body is an integer constant expression (literals,
  other macros, enumerators, casts to integer types, `sizeof`) binds as
  `const NAME: Int` with the value clang computes,
  a body that calls a function-like macro included
  (`PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE`); a function-like macro itself, one whose name starts with `_`, and one that is
  not an integer constant (a string, a float, a pointer) are left out.
  Anything else (`char *` results, pointers to defined
  structs that are not flat, function pointers, arrays, variadic
  functions) is skipped and
  listed with the reason at the top of the binding; using a skipped name
  is `XO1105`. A header that cannot be bound is `XO1104`.
- Errors: a `fails` clause after the links, on
  the `use c` line or on lines of their own after it, makes the C
  functions it names fail:

  ```
  use c "proc.h" link "proc.c"
    fails "proc_open" "proc_kill" on negative errno
    fails "CreateJobObjectW" on zero last_error
    fails "proc_status" on nonzero result
    fails "proc_flags" on value 0xFFFFFFFF errno
  ```

  `fails "F"... on COND SOURCE`: COND tests the C result, `zero`,
  `negative`, `nonzero` or `value N` (an integer literal, `-` allowed,
  compared after a cast to the result's C type); SOURCE is where the
  code comes from: `errno`, `last_error` (GetLastError on Windows, errno
  elsewhere), or `result` (the C result itself). The adapter reads the
  code right after the call, before anything else can change it. Each
  named function returns `T ! CErr` where T is its results as above (a
  handle result is still `H?`), and the binding module declares
  `pub struct CErr { pub code: Int  pub message: Str }` with `display()`
  (so `?` carries it into `! Error`): message is the C function's name,
  `: `, and the system's text for the code (strerror, or FormatMessageW
  for `last_error` on Windows) or `result N` for `result`. A name must
  be a function the header declares, with an integer or pointer result,
  a signed integer for `on negative`; anything else is `XO1109` at the
  clause. `xo fmt` puts each clause on a line of its own.
- Input pointers: a non-const
  pointer is an output by default (as above), which is wrong for a C
  parameter that is only read but not declared const (sysctl's MIB and
  new value, Win32's `LPVOID` inputs). An `in` clause after the links,
  on the line or on lines of their own, names such parameters by their
  1-based positions, since system headers often leave parameters
  unnamed:

  ```
  use c "sys/sysctl.h"
    in "sysctl" 1 5
  ```

  `in "F"... N...`: each named function's parameters at those positions
  bind as if they were const: a number pointer before a count is a
  `View[T]`, a `void` or byte pointer before a length is `Bytes` (an
  empty one passes NULL), a lone `void` pointer is `Bytes` with no
  length (C finds the end itself, CreateProcessW's lpEnvironment; an
  empty one passes NULL), a lone number pointer is the number, copied in
  with no extra result, and a struct pointer is the struct, copied in
  only. `int sysctl(int *, u_int, void *, size_t *, void *, size_t)`
  with `in "sysctl" 1 5` is `fn sysctl(a1: View[Int32], oldlenp: UInt64,
  a4: Bytes) -> (Int32, Bytes, UInt64)`. A name the header does not
  declare, a position past the function's parameters, or one that is
  not a pointer is `XO1110` at the clause. The clauses are part of the
  binding, and `xo fmt` puts each on a line of its own.

  `nullable "F"... N...`, repeated like
  `in`: each named function's parameters at those positions, pointers to
  flat structs, take `S?`: `Some(s)` passes a pointer to a copy of s (a
  non-const pointer's struct is still copied back and returned), `None`
  passes NULL. `int np_sum(const struct np_pt *p, int d)` with
  `nullable "np_sum" 1` is `fn np_sum(p: NpPt?, d: Int32) -> Int32`;
  under `fails` too the result is `T ! CErr`. A lone number pointer
  (no length after it) that an `in` clause also names takes `N?` the same
  way: `Some(n)` passes a pointer to a copy of n,
  `None` passes NULL (UpdateProcThreadAttribute's lpReturnSize). A const
  wide string (`const wchar_t *`, LPCWSTR) takes `Str?`:
  `Some(s)` passes s as for a plain `Str`, `Some("")` an empty string,
  `None` NULL. A name the header does not declare, a position past the
  function's parameters, or a parameter that is none of a pointer to a
  flat struct the header defines, such a number pointer or a const wide
  string is `XO1112`
  at the clause (another pointer C only reads takes NULL through `in`,
  and a pointer to a struct that is not flat is a handle `H?` already).
  `xo fmt` writes `fails`, then `in`, then `nullable` clauses.
- Struct accessors: for each struct the header
  defines (not one only an included header defines), the binding
  declares `TAG_size() -> Int` (its C `sizeof`) and, for each field of a
  number type, `_Bool`, or a `char` or wide char array, reached through nested
  structs, named unions and fixed arrays, a getter `TAG_PATH(b: Bytes,
  i0: Int...) -> T` and, unless the field is const, a setter
  `TAG_set_PATH(b: Bytes, i0: Int..., v: T) -> Bytes` (TAG and PATH in
  snake_case, the path's fields joined by `_`, one index per array
  dimension; a `char` array is a `Str` up to its first NUL, and a
  `WCHAR` or `wchar_t` array one converted from UTF-16 or UTF-32, a
  setter cutting the value to leave a NUL). The adapter
  reads and writes the field in C, so offsets, padding and bit fields
  are the target's. A buffer shorter than the field reads it as zero
  (`""`), an index out of bounds reads zero and sets nothing, and a
  setter returns a new buffer at least the struct's size (an empty one
  starts from a zeroed struct), leaving `b` unchanged.
  `sysctl.kinfo_proc_kp_eproc_e_ppid(b)` reads the parent pid from the
  buffer sysctl filled. A struct defined inside another struct is a type
  of its own, as in C.
- Every call performs the effect `ffi` (6.1), which `pub` functions
  declare. A `use c` line may replace it with the effects a human vouches
  for, `uses none` or `uses fs.read, clock`, as an effect ceiling
  (4.2) does for a dependency. That claim counts only in the
  module's own code: in a required module the consuming module's `vouch`
  line decides the binding's effects (4.2).
- `use c` builds on every backend. The native
  default needs no flag (`--no-gc` is accepted and changes nothing
  there).
- A C crash is not recoverable: it ends the process (8).

#### Typed `extern` blocks

A module may declare typed, target-scoped foreign symbols without requiring
host SDK headers or build tags:

```xo
extern "windows" "kernel32.dll" {
  pub fn is_process_in_job(proc: Handle, job: Handle?) -> Bool ! CErr
    sym "IsProcessInJob" fails last_error out
}
```

- Every `extern` function must return `! CErr`, use safe boundary types
  (scalars, fixed-width integers, `Handle`/`Handle?`, `Str`, `Bytes`, flat
  structs of scalars/handles, and tuple returns for trailing out-parameters),
  and implicitly performs `ffi` (vouched in `xo.mod` as
  `vouch <module> <version> extern "<os>:<lib>" [uses <effects|none>]`).
- On a matching target OS (`target.os == extern.os`), calls resolve the
  symbol lazily from the named library and marshal arguments and results.
- On a non-matching target OS (including WebAssembly), the declarations
  type-check and compile cleanly; calling them at runtime returns
  `Err(CErr)` with `ENOSYS`.
- `xo bind --emit` generates deterministic `.xo` files with `extern` blocks
  from C headers via clang, and `xo bind --check` verifies them in CI.

---

### 4.6 Declaration files

A declaration file is an Xo source file whose functions may be declared
without a body: `fn crc32(crc: UInt32, data: Bytes) -> UInt32` with no
`{ ... }`. The body is supplied outside Xo: by the backend's runtime (std's
intrinsics), by a generated adapter (Go packages, 4.4; C headers, 4.5),
or by the std module's per-backend implementation file.

- **Which files.** Only these are declaration files: a std module's
  declaration file (`std/NAME.xo`, and `std/native/NAME.xo` for a module
  imported by that path, such as the native intrinsics `std/native/rt.xo`),
  and the binding files the toolchain generates into `.xo/cbind/` (4.5). The native implementation files that back a
  std module (`std/native/NAME.xo` for `std/NAME`, `std/native/llrt/`)
  are ordinary files: every function in them has a body.
  A program's or library's own files never are: a function without a
  body there is `XO0172` ("expected `{` to start the body"), and an
  interface method is the only bodyless function a user writes.
- **What else is the same.** A declaration file is otherwise ordinary
  Xo: its types, constants, and functions with bodies are checked as in
  any file, and a bodyless function's signature (parameters, result,
  errors, effects, clauses) is checked and is the contract callers see.
  Doc comments, `xo doc` and `xo def` treat the declaration as the
  definition.
- **Markers.** The checker reads two markers in a std declaration file's
  doc comments, and in no other file (in user code they are ordinary
  comment text):
  - `@move_only` on a struct: values of the type move as the builders do
    (5.3, `XO0510`).
  - `@internal` on a struct: its fields are not visible outside std
    (`XO0605`).
  - `@static T.name` on a constant: it is the type constant `T.name`
    (`Int.max`), not a name of its module.
- **Kernel markers**. Five markers are read in any
  module's doc comments. They tell the checker where a program makes
  and runs GPU kernels whose source it embeds, so each call is checked
  against the kernel's own parameter list:
  - `@kernel_source: A, B` on a struct: the `embed` constants (`Str`,
    a `.metal` file each) its kernels come from.
  - `@kernel_new` on a function: its last argument is a kernel's name.
    In a struct literal of a `@kernel_source` struct, a field set by
    such a call with a literal name holds that kernel, and a field set
    by a list literal of such calls holds each at its index. A name
    none of the struct's sources declares is `XO1522`; a name two of
    them declare with different buffers or parameter words is `XO1527`
    (the first file listed would be the one checked against).
  - `@kernel_call: K BUFS PS` on a function: the names of its
    parameters that are the kernel, the list of buffers and the list of
    parameter words (`PS` may be left out). At a call, when the kernel
    argument is a kernel field, a kernel list's element at a constant
    index, or an `if` between two of them, the buffer list is counted
    against the kernel's slots (`XO1523`: the buffers bind slots 0, 1,
    ... in order, so the count is the kernel's highest slot plus one)
    and the parameter list against the words the kernel reads
    (`XO1524`, for too few; words the kernel does not read say
    nothing). A list is counted when it is a list literal or a `+` of
    counted lists; a piece of unknown length makes the count a lower
    bound. A kernel whose source indexes its parameter buffer by a
    variable has no word count and is not checked on that point, unless
    the source declares it: a comment line `// xo:params N` among the
    comment lines directly above the kernel (above its `template` line)
    is its word count.
    The kernel argument may also be a local bound once by `let` to any
    of those forms or to a `@kernel_new` call with a literal name (the
    one kernel source of the module that declares the name); a `var` is
    not followed.
  - A function that passes its own parameter as the kernel of a
    `@kernel_call` call is a *wrapper*: each call of it that passes a
    known kernel is checked against the lists the wrapper's inner call
    passes (its own literals, or the wrapper's parameters it hands on,
    counted at the wrapper's call), with the same two codes at the
    wrapper's call.
  - `@kernel_unchecked` on a function: a call in it whose kernel the
    checker cannot follow is let through. Elsewhere such a call is
    `XO1525`, except when the kernel argument is a local or a parameter
    of the calling function, or a local list or a list indexed by one:
    those the checker does not follow are let through without a check.
    A call is judged once every checked body has been read, so it may
    stand above the struct literal that names its kernel; in a module
    whose bodies are checked as a build reaches them (a dependency, or a
    module the check cache skipped) a kernel no checked literal names is
    not reported, and that module's own check reports it.
  - `@kernel_buf: TYPE` on a struct field holding a buffer handle (or
    a list of them): the element type of its memory, in the kernel
    source's own names (`float`, `half`, `uint`, `ushort`, `uchar`,
    ...), or `any` for a buffer different kernels bind as different
    types. At a `@kernel_call` call, each element of the buffer list
    whose position is known (a list literal, or a `+` of lists up to
    the first piece of unknown length) and that is such a field, an
    element of such a list field, or a `let` local bound to one, is
    compared with the kernel slot's `device [const] T *`: a different
    scalar type is `XO1526`. A field with no tag, `any`, any other
    value, and a slot whose type is not a scalar the source writes out
    are not compared. The tags are followed one function deep: a
    function that puts its own parameters in the buffer list of a kernel
    call (or hands a list parameter on as that list) has the tagged
    arguments of each of its calls compared at those slots, whether the
    kernel is one it names or one it is passed. A kernel list's element at an index that is not a
    constant is checked too when the struct literal makes every element
    by name and all of them have one signature. `@kernel_buf: const TYPE` (or `const` alone, for
    `const any`) also says that no kernel writes the buffer: such an
    element at a slot the source declares without `const` (`device T
    *`) is `XO1528`.
  - `@kernel_word: float` or `@kernel_word: uint` on a function: the
    parameter word it returns is a float's bits, or an integer. At a
    `@kernel_call` call, each element of the parameter list whose
    position is known and that is a call of such a function is compared
    with how the kernel's source reads that word: `as_type<float>(p[i])`
    is a float's bits, any other read an integer. The other kind is
    `XO1529`. A word read both ways or not at all, an untagged
    expression, and a tagged call of the literal 0 are not compared.
  A kernel is read from Metal Shading Language source (`.metal`:
  `kernel void NAME(...)`, an explicit template instantiation with a
  `host_name`, and a function-like macro whose first parameter names the
  kernel it defines; a one parameter macro `POOL(0)` in a parameter list
  is expanded where used), from GLSL compute shader source (`.comp`,
  `.glsl`: `layout(set = ..., binding = N) [readonly|writeonly] buffer`,
  `layout(push_constant)` fields, `uintBitsToFloat`/`intBitsToFloat`, and
  `// xo:kernel NAME` defaulting to `"main"`), and from compiled SPIR-V
  binaries (`Bytes` constants embedding `.spv`: `OpEntryPoint GLCompute`,
  `Binding`/`NonWritable` decorations, storage buffer element types,
  push constant struct members, and float `OpBitcast` usage). Direct-embed
  `@kernel_new` calls passing an embedded `.comp`/`.glsl`/`.spv`
  constant also resolve each field directly without listing every shader
  in `@kernel_source:`.
- **Tensor shape markers**. Doc comments on functions,
  methods, and struct fields may declare static or symbolic tensor shape
  contracts checked across `std/ndarray` constructors, zero-copy views
  (`transpose`, `permute`, `swap_axes`, `reshape`, `slice_axis`,
  `squeeze`, `unsqueeze`, `broadcast_to`), assignments, struct literals,
  and function returns:
  - `@shape PARAM: [D0, D1, ...]` and `@shape return: [D0, ...]` on
    functions/methods (`@shape self: [...]` for a receiver).
  - `@shape: [D0, ...]` on struct fields, or trailing shape brackets on
    `@kernel_buf: [const] TYPE[D0, ...]`.
  - Each dimension is a non-negative integer (`4`), a symbolic name
    (`M`, `R`, `I`, `T`, `D`), or the dynamic escape hatch (`_`, `?`,
    `DYN`, matching any dimension at compile time; `.dyn()` erases static
    constraints on an expression). A leading `...` matches zero or more
    leading dimensions (`[..., D]`).
  - Mismatches report `XO1530` (shape/dimension mismatch), `XO1531`
    (rank mismatch), and `XO1532` (invalid static reshape, permute, or
    axis).
- Generated binding files are rewritten by `xo bind --c` and are never
  edited.

## 5. Values, mutation, and memory

### 5.1 Value semantics

All builtin types and user structs, enums, and tuples have value semantics.
There are no pointers and no reference types other than the explicit handle
types (`Chan`, `Mutex`, `Atomic`, capability values, `Buf` by move).

Because values never alias mutably, data races are impossible except through
`Mutex` and `Atomic`, which are synchronized.

**What a copy costs** (informative). The semantics above
never depend on it, but the time does:

- Copying a value (a `let` of another binding, an argument a function
  keeps, a field, list, or map store, a return, a closure's or a task's
  capture) copies its inline part and shares each of its heap fields
  (`Str`, `Bytes`, `List`, `Map`, `Set`, a box of a recursive type, a
  handle) by counting it up. The cost is the number of heap fields,
  counted through nested structs, never the size of their contents. A
  parameter that is only read is borrowed and costs nothing. So is a
  struct or tuple parameter of at least 8 heap fields of which a body
  keeps some but not all (a method returning one field of its receiver):
  the path that keeps a field counts up that field alone.
- An argument passed to a function value (a closure, a `fn` parameter, a
  named function used as a value) is borrowed too, unless its type is
  the function's result type or one of a tuple result's (an accumulator
  threaded through, `fold`'s `fn(A, T) -> A`, or a `fn(var T)` closure's
  value): that one is handed over, so the body can update it in place.
  The rule depends on the function type alone; a body
  that keeps a borrowed argument (returns, stores, or captures it)
  counts it up then. A move only value of a borrowed position stays the
  caller's for the call; its first write in the body copies it.
- Writing a collection or string that another value still shares copies
  it first, O(n), and the writer then holds its own: later writes to it
  are in place (a `push` amortized O(1)). One that nothing else holds is
  changed in place.
- So a task that captures a struct shares every heap field of it at the
  spawn and releases them when it ends, and the first change on either
  side to a collection in it, while both hold it, copies that collection.
  A struct of hundreds of heap fields (the compiler's `Checker`) costs
  hundreds of count updates per spawn: capture the fields the task uses
  (`let part = c.field` before the spawn). `xo vet` notes such captures
  (`XO0534`), and a large parameter that is only stored (`XO0531`).
- `var b = xs[i]`, a change to `b`, then `xs[i] = b` copies the element at
  the first change, because `xs` still holds it; in a loop that is a copy
  per pass. Change `xs[i]` in place instead (`xs[i].push(v)`).
  `xo vet` notes it for collection elements (`XO0536`); the Map
  form has `Map.update` (`XO0532`).
- A `Mutex.with` body with a `var` parameter gets the value moved out
  of the mutex and changes it in place: a fault poisons the mutex rather
  than restoring the value (5.4), so nothing keeps the
  value it was given. An `Err` still hands that value back, and so does a
  cancellation of a body that waits: in a body that can return `Err` or
  waits, a write followed by a point that can fail or wait (a `?`, an
  `Err` return, a call that can be canceled) copies the collection it
  writes, once per `with`.

### 5.2 Mutation

```
Assignment  = Target "=" Expr | Place AssignOp Expr .
AssignOp    = "+=" | "-=" | "*=" | "/=" | "%=" .
Target      = Place | "_"
            | "(" Target "," [ Target { "," Target } ] ")"
            | QualName "{" TargetField { "," TargetField } [ "," ".." ] "}"
            | "[" [ TargetElem { "," TargetElem } ] "]" .
TargetField = ident [ ":" Target ] .
TargetElem  = Target | ".." .
Place       = ident { "." ident | "." int | "[" Expr "]" } .
```

- Only `var` bindings, `var` parameters, and `var` receivers can be mutated.
- `xs.push(v)` on a `var xs: List[T]` rebinds `xs` to a new persistent list
  sharing structure with the old one. The same holds for every mutating
  collection method (`put`, `remove`, `update`, `pop`, `add`).
- Field assignment `u.name = "b"` on a `var u` rebinds `u` to a modified copy.
  Nested paths work: `st.users.put(k, v)`, `st.config.port = 9090`.
- An element of a `Bytes` cannot be assigned, even through a `var`
  binding: `Bytes` is immutable (3.6). `b[i] = x` is error `XO0502`, with
  a note naming `BytesBuilder` and `List[UInt8]`.
- An assignment evaluates the indexes of its target, then the value, then
  stores into the target: changes the value makes to the
  target's binding are kept, so `t.objs[o].kids = t.add_kids()` keeps the
  objects `add_kids` pushed onto `t.objs`. A compound assignment
  (`+=`, `-=`, ...) reads the target's old value after the value, so
  `t.n += t.bump()` keeps what `bump` changed in `t`, `n` included.
- **Destructuring assignment**: `(a, b) = v` stores the
  elements of the tuple `v` into the places `a` and `b`, which may be
  bindings, fields, list and map elements, nested tuples of places, or `_`
  (the element is dropped). `v` is evaluated first and in full, then each
  place's indexes are evaluated and its element stored, left to right
  (Python's order), so `(a, b) = (b, a)` swaps and
  `(xs[i], ys[i]) = bump(i)` with a `var i` changed by `bump` stores at
  the new `i`. Each place follows the rules of a single assignment
  (`XO0502` per place); the value is checked against the tuple of the
  places' types, so `(n, s) = (0, "")` with `n: Int32` types `0` as
  `Int32`. Naming the same place twice (`(a, a) = ...`, `(p.x, p.x)`,
  `(xs[i], xs[i])`) is `XO0539`. Compound assignment takes one target.
  A tuple `let` whose names are only stored, in order, into other places
  by the next statements (`let (q, r) = e` then `a = q` and `b = r`) is
  the `xo vet` note `XO0918`, whose fix writes `(a, b) = e`.
- **Struct targets**: `P{x, y} = p` stores the fields of
  the struct value `p` into places, by the rules of `let`'s struct
  pattern (3.5): each field is `name: place`, `name` alone (the binding
  `name`), `name: _`, or a nested tuple or struct target, every field is
  named unless the target ends in `..`, and `P` must be the value's type
  (`XO0302` for a type that is not a struct or a field not named,
  `XO0401` for a value of another type or a field whose type does not fit
  its place). The value is evaluated first, then each named field is
  stored left to right, as for a tuple: `P{x: y, y: x} = P{x: x, y: y}`
  swaps. The shorthand `name` and `..` belong to targets and patterns
  only: in a struct literal they are `XO0160`.
- **List targets**: a list shaped
  target follows the rule of `let`'s list patterns (3.5), which must
  match every value: a list's length is not known until it runs, so
  `[a, b] = xs`, `[a, ..] = xs` and `[] = xs` are `XO0303`, alone or
  nested in a tuple or struct target. `[..] = v` matches every list: it
  evaluates `v`, in order with the target's other places, and stores
  nothing. A list of a given length is matched with `if let [a, b] = xs`
  or `match`, or its elements assigned by index. A trailing `..` in a
  list literal is `XO0160`.
- A call evaluates the place of a `var` receiver or `var` argument, then
  every argument in order, then reads those places:
  `t.get(t.add(v))` on a `var t` sees the item `add` pushed, and
  `xs.push(f())` keeps what `f` pushed onto `xs`. A receiver that is not
  `var` and is a variable or a field path (`t`, `t.items`) is read after
  the arguments too: `t.size(t.add(v))` with a by value
  `size` sees the item `add` pushed. Any other receiver (a call, an
  index) is evaluated first, in source order.
- To change a value stored in a collection, use `update`, which reads, mutates,
  and writes back in one call:
  ```
  let allowed = m.update(key, new_bucket(limit, now), fn(var b) { b.take(now) })
  ```
- **Lost update check.** Error `XO0520` ("mutation of `b` is never written
  back") applies to a local `var` whose initializer copies an element out of a
  collection (`m.get(k)`, `m[k]`, `xs[i]`, `xs.get(i)`, `first`, `last`,
  `find`, optionally followed by `??`, `?`, or `.or_err(...)?`) when the
  binding is mutated and is not stored again after its last mutation. Storing
  means passing the whole value as a call argument (`m.put(k, b)`,
  `save(b)`) or assigning it as a whole (`m[k] = b`). Reading or returning it
  does not count, because the collection still holds the old value. A plain
  `b = value` replaces the copy rather than changing it, so it is not a
  mutation (`l = f.values[l].args[0]` walking a chain). This
  catches `var b = m.get(k) ?? new_bucket(); b.take(now)` without
  `m.put(k, b)`, and a PATCH handler that returns the edited copy but never
  stores it. For an intentional scratch copy, copy through a local first
  (`let base = m.get(k)?; var scratch = base`). Values derived with `with`
  are not tracked, since views such as redacted copies are common. It also applies to any local `var` that is mutated after
  being stored into a collection (`xs.push(v)`, `m.put(k, v)`) and then not
  stored again, since the stored copy does not see the change. Reads inside
  `defer` count. Parameters, including `var` closure parameters, are never
  checked.
- **No aliased `var` arguments**. One call may not pass
  the same variable, or two overlapping places, to two `var` parameters
  (a `var` receiver counts as one): `both(xs, xs)`, `one(p, p.x)`,
  `p.add(p.y)` with a `var` receiver, and `both(g[i], g[j])` are
  `XO0503`. Places overlap when they start at the same binding and one
  path of fields and indexes is a prefix of the other; two different
  field names, or two indexes that are different integer or string
  literals (`g[0]`, `g[1]`), keep them apart. Copy one into a temporary
  first. With aliasing ruled out, passing by reference (the Go backend)
  and copying in and out (the native backends) give one result.
- **A `var` argument has the parameter's type**. The callee
  may store any value of a `var` parameter's type, which is written back
  to the caller's place, so the implicit conversions of 2.10 (a value to
  an interface it implements, Some wrapping) do not apply to a `var`
  argument: `use_it(disk)` with `var disk = MemDisk{...}` and
  `fn use_it(var d: Backend)` is `XO0543`. Declare the place with the
  parameter's type (`var disk: Backend = ...`), take the parameter by
  value, or take it through a bound (`fn use_it[T: Backend](var d: T)`).

### 5.3 Move only buffers

`Buf[T]`, `StrBuilder`, and `BytesBuilder` are mutable in place and **move
only** (affine):

```
var b = Buf[Int].with_capacity(1024)
b.push(1)
let xs = b.freeze()      // moves b, returns an immutable List[Int] in O(1)
b.push(2)                // error XO0510: use of moved value `b`
```

- Assigning, passing, sending on a channel, or capturing in a spawned task moves
  the buffer. The compiler tracks moves only for these types and for the
  std handles whose declaration is documented `@move_only` (std/compress's
  Compressor and Decompressor). The marker is read only in
  std's declaration files: in user code it is an ordinary comment, so a
  user type cannot be made move only. There is no general borrow checker.
- A move on a path that ends (a `return`, a `break` or `continue`, the error
  side of `?`, a call of a function whose result is `Never`) does not reach the
  code after that point. A use is `XO0510` only when some path that can reach
  it moved the value and did not assign it again. A `break`
  carries its moves to the code after its loop and a `continue` to the loop's
  next iteration. A binding a pattern declares (a `let`, a `match` arm, an
  `if let`, a `for` or `while let` pattern) is a new value each time the
  pattern runs, so moving it in one iteration of a loop does not make its use
  in the next one `XO0510`:

```
fn decode(s: Bytes) -> Bytes? {
  var out = BytesBuilder.new()
  for c in s {
    if c == 61 {
      return Some(out.freeze())   // the path ends: no move reaches below
    }
    out.write_byte(c)
  }
  Some(out.freeze())
}
```

### 5.4 Shared mutable state

```
let cache = Mutex[Map[Str, User]].new({})
cache.with(fn(var m) { m.put(key, user) })
let n = cache.with(fn(m) { m.len() })               // read only access
let size = cache.with_read(fn(m) { m.len() })       // shared with other readers
let hits = Atomic[Int].new(0)
let now_hits = hits.add(1)                           // returns the new value
```

`Mutex[T].with` has the signature

```
fn (m: Mutex[T]) with[R, E, fx: Effects](f: fn(var T) -> R ! E uses fx) -> R ! E uses fx
```

- The closure's return value (or error) is the result of `with`.
- Mutations to the `var` parameter are written back when the closure returns
  successfully. If it returns an error, the protected value is left
  unchanged.
- If a fault unwinds out of the closure, the mutex is poisoned:
  the writes the closure made are not undone, and no later code sees
  them, since every later `with` and `with_read` on that mutex faults with
  `XO-F010` until `m.reset(v)` stores a new value and clears the poison. A
  cancellation of the task while the closure waits (on a lock, a channel, a
  task, I/O) leaves the value unchanged and does not poison.
  ```
  let r = task.isolate(fn() -> Int ! () { add(cache, entry) })  // add faults inside with
  if r.is_err() {
    cache.reset({})                                      // poisoned until here
  }
  ```
- A closure parameter declared without `var` gets a read only view.
- Warning `XO0540`: the closure writes its `var` value and a later path can
  return `Err` (`return Err(...)`, `?`, or a call that can fail as its
  result), so the write is undone. A sticky error is the common case:
  ```
  m.with(fn(var st) -> () ! E {
    st.err = Some(e)          // undone by the Err below
    Err(e)                    // XO0540
  })
  ```
- To keep changes and still report failure, return the outcome as the
  closure's success value and apply `?` outside:
  ```
  let outcome = q.state.with(fn(var st) -> Result[Job, QueueErr] {
    st.expire_leases(now)                  // kept
    if !st.token_valid(id, token) { return Err(QueueErr.StaleToken) }
    Ok(st.ack(id))
  })
  outcome?
  ```
- Warning `XO0804` (split critical section): a value read inside one
  `m.with(...)`, or derived from one, is used inside a later `m.with(...)` on
  the same mutex, or a branch on it decides whether the later `with` runs.
  Another task may have changed the state in between (check then act). Do the
  check and the action in one `with`. A value a writing `with` returns (a
  reservation it made and recorded under the lock) is not a stale read: a
  later `with` that only undoes it on failure does not warn. Where the gap is safe (the later
  `with` rechecks, or the value is only a hint), `// xo:allow XO0804
  <reason>` on the warned line or the line above it allows one; the
  reason is required.
- `with` cannot be called re entrantly on the same mutex within one task
  (fault `XO-F004` with both acquisition sites).
- `m.with_read(f)` (std.md 2.7) is shared read only access: `f` gets the
  value read only, readers run together, and `with` excludes them. Writers
  are preferred, so a reader must not wait for a reader that has not
  entered yet. A value read in `with_read` and used in a later `with` gets
  `XO0804` like one read in `with`.

### 5.5 Memory management

Native builds (the default, toolchain 10.1 Backends) reference count their memory:
a value is freed when its last reference goes, with no collector and
no pauses. Values cannot form cycles, since Xo has no mutable references; a
cycle can form only through a shared handle (a `Mutex`, an `Atomic`, or a
std handle such as a WebSocket connection) that stores a closure capturing
the handle itself, and such a cycle is never freed, so the owner drops what
it stored when nothing can call it again (conventions.md 6.1). Request
scoped arenas (on by default, off with `--no-arenas`) hold
an HTTP request's memory. An arena is memory owned by one HTTP request served by
`http.server` (std.md 4.4) and reused by a later request once the handler has
returned and the response is written. The compiler and the runtime place in it
only memory that provably cannot outlive the request: the request's header,
parameter, and query tables and its body when the handler uses the request
only through `json`, `param`, `param_int`, `query`, `header`, and its `Str`
fields (and not in a nested closure); the response built by `http.json` or
`http.text` that is directly the handler's result; and the `List` made by
`m.values()`, `m.keys()`, `m.entries()`, or `s.to_list()` when it is only
consumed in its own expression. Everything else, including every value a
program stores, sends, captures, returns, or hands to Go, is ordinary garbage
collected memory, so arenas are invisible: a program prints the same with and
without them. A user written `arena scope` block remains **[later]**.

**Memory checks**. `--check=free,guard,leak` (`all` for
the three) on `xo run`, `xo test` and `xo build` turns on the native
runtime's checks, for finding memory errors in a program, std, or the
compiler. Each is also a variable, which is the mechanism under the flag
and what a built binary run outside `xo` reads:

| check | variable | what it does | backends |
|---|---|---|---|
| `free` | `XO_FREE_CHECK=1` | a freed block is filled with a poison value and held back from reuse (65,536 per thread); a load through it faults, and one written after its free ends the program with status 70 when it leaves the ring or at the end, naming the block, the word written and its value; `XO_FREE_CHECK=stack` adds the stack of the block's free | arm64, amd64, llvm |
| `guard` | `XO_HEAP_GUARD=1` at build time | the runtime's records end against an inaccessible page, so an overrun faults at its first access | arm64, amd64, llvm |
| `leak` | `XO_LEAKCHECK=fail` (`=1` reports only) | when `main` returns, `xo leakcheck: N live of M allocations` on standard error; with `fail`, status 1 if N is not 0 | arm64, amd64, llvm, wasm |

`xo run` and `xo test` set the variables for the program (a test that
leaves blocks live or writes a freed one fails); `xo build` builds guard
in and makes free and leak the binary's defaults (arm64, amd64, llvm), which the variables
in its environment override (`0` turns a check off). The Go backend
refuses the flag (it has a garbage collector), as wasm refuses free
and guard and `--race` refuses free (a usage error, exit 2). A leak
report is skipped when the program ends through `os.proc.exit`. The
checks cost time and memory and are for testing, not for production:
measured on linux/arm64 (allocation workloads and a JSON parse),
free took 1.1 to 3 times the CPU and up to about 60 MB more memory
(its rings of freed blocks), leak 1.0 to 1.1 times the CPU, and guard was
within noise.

---

## 6. Effects and capabilities

### 6.1 Effect labels

```
EffectClause = "uses" ( EffectList | "(" EffectList ")" ) .
EffectList  = Effect { "," Effect } .
Effect      = ident [ "." ident ] .
```

The builtin effects are:

| Effect | Sub effects | Authority |
|---|---|---|
| `net` | `net.dial`, `net.listen` | Sockets, HTTP, DNS |
| `fs` | `fs.read`, `fs.write` | Files and directories |
| `clock` | | Wall clock, timers, sleep |
| `rand` | | Randomness (crypto and math) |
| `env` | | Environment variables, args |
| `proc` | | Spawn processes, signals, exit |
| `stdio` | | Standard input, output, error |
| `secrets` | `secrets.read`, `secrets.write` | The user's OS secret stores: Linux keyring, macOS Keychain, Windows DPAPI |
| `ffi` | | Calls into C through `use c` (4.5, native builds) |
| `log` | | Writing a `std/log` record (`debug`, `info`, `warn`, `error`) |
| `sync` | | A closure's use of captured shared state: a `Chan`, `Mutex` or `Atomic` |
| `server` | | A read or write of a `server` field: values only the server holds, never sent to a client |

A function with no `uses` clause is **pure**: it performs no capability
effects. It may still allocate, fault and be cancelled. A pure function
**value** is also deterministic: the same arguments give the same result.

- A closure that uses a captured value whose type holds a `Chan`, `Mutex`
  or `Atomic` (directly, in a field, an element or an enum payload)
  performs `sync`, so a pure function type refuses it (XO0701, with a
  note on the capture). A closure with a `uses` clause lists `sync`
  there (XO0701's fix adds it); a function type allows it with
  `uses sync` (`fn(Request) -> Response uses sync`), as a callback that
  is called from other tasks on purpose does.
- `sync` binds closures only. A declared function, a test, an
  initializer and an interface method use shared state without declaring
  `sync`: a declared function reaches shared state only through its
  parameters (Xo has no global variables), whose types already
  show it. A call of a closure that performs `sync` does not make the
  declared function that calls it perform `sync`.
- Passing shared state as an argument is allowed: `fn(Store) -> Int`
  shows it in its parameter type.
- std/native modules are exempt until a seed that knows `sync` is cut
  (the seed compiles them).

A struct field marked `server` (`[pub] server name: T = default`)
holds a value only the server has: a std/ui model's
token or key, which a client's copy of the struct holds as the default
in its place. `server` is contextual: it marks a field only before the
field's name, so a field may still be named `server`.

- A server field needs a default (XO0441).
- Code that names the field performs `server`: a read (`m.key`), an
  assignment (`m.key = k`), a struct literal or `with` that sets it
  (`Model{key: k, ..}`, `m with {key: k}`) and a pattern that binds it
  (`let Model{key, ..} = m`). A function that does so declares `uses
  server` when it is `pub` (XO0701, with a note naming `Type.field`);
  `server` needs no capability and is inferred for other functions.
- Pure: a literal that leaves the field to its default, a `with` that
  does not name it, `==` and hashing, and derived code (Debug, Eq, Hash,
  Json): the compiler's own code performs no effect.
- Derived Debug and `${x:?}` print `<server>` in place of the value, as
  `Secret[T]` prints `<redacted>`.
- A function type may say `uses server` (`fn(Model) -> Model uses
  server`), so a struct can carry a function that reads server fields.

Logging (`std/log`) performs the `log` effect: a `pub`
function that logs declares `uses log`, so a dependency's logging is
visible in its signatures, a ceiling can forbid it, the effect lock
catches an update that starts logging, and `xo audit` lists it. `log`
needs no capability (there is nothing to pass from `main`); it is
inferred for non `pub` functions like any effect, so `main` and helpers
are unchanged. `log.configure` performs `stdio`, not `log`. std's own
records (a handler fault, an `ignore_err`) stay attributed to std and do
not make std functions perform `log`. Log output goes to the sink
configured in `main` (standard error by default) and is recorded during
record and replay like any other output. Each record a required
module's code writes names it: a text record reads
`<time> <LEVEL> [<module>@<version>] <msg> k=v ...`, and a JSON record
carries the key `"module"` (which replaces a field of that name, so a
dependency cannot attribute its record to another module); `log.Record`
in tests has `module` (`""` for the main module). The main module's
records are unchanged. The call's source file decides, so a main module
closure run by a dependency stays the main module's.

Effect labels live in their own namespace: a parameter or module named `fs` or
`net` does not conflict with the effect `fs` or `net`.

### 6.2 The uses clause, effect variables, and subsumption

```
pub fn sync(src: Fs, out: Stdio) -> () ! SyncErr uses fs.read, stdio { ... }
```

- A function's effects are the union of the effects of everything it calls.
- `pub` functions and interface methods are not inferred: their `uses` clause
  is the declared set, and no clause means pure. Non pub functions and
  closures have their effects inferred.
- Performing an effect outside the declared set is error `XO0701`, which shows
  the call chain that performs it. On a declaration its note names the
  corrected clause (`uses (stdio, fx)`: the written effects, then the
  missing labels and effect parameters), and its fix writes it, with the
  same labels in each declared caller that would miss them next, so one
  `xo fix` checks clean. The effects are not inferred: the clause stays
  what the source says. Declaring more is allowed (for interface
  stability) and noted by `xo vet`.
- **Function types** carry effects. One effect: `fn(Int) -> Int uses clock`.
  Several effects are parenthesized: `fn(Int) -> Int uses (net, clock)`.
- In a declaration clause the parentheses are optional:
  `uses net, clock` and `uses (net, clock)` are the same.
- **Subsumption.** A function value is accepted where a function type is
  expected if its effects are a subset of the expected effects (`fs.read` is a
  subset of `fs`) and its error type converts to the expected one. A function
  that cannot fail is accepted where a failing one is expected. A pure function
  is accepted everywhere a function of the same shape is.
- **Effect variables** let a higher order function pass through its callback's
  effects. Declare them in the type parameter list with the `Effects` kind:
  ```
  pub fn run_pool[T, R, E, fx: Effects](
    jobs: List[T],
    workers: Int,
    f: fn(T) -> R ! E uses fx,
  ) -> Report[R, E] uses fx { ... }

  pub fn retry[T, E, fx: Effects](clock: Clock, f: fn() -> T ! E uses fx) -> T ! E
    uses (clock, fx) { ... }
  ```
  An effect variable is instantiated at each call from the argument's effects,
  and may be empty. When one effect variable is the effects of several
  function parameters, it is the union of the effects of those arguments.
  Elsewhere (an effect argument of a type, `Cache[K, V, fx]`)
  the variable is bound exactly, and a conflict is an error.
- **A type's effect arguments are exact**, with one exception:
  an interface's effect parameter that its methods name only in their
  `uses` clauses (never in a parameter, result or error type) is covariant,
  so a value of `Cred[fs.read]` may be used as a `Cred[(fs.read, proc)]`
  (assignment, argument, return, `push`): its methods perform at most what
  the wider type allows. It never narrows. The widening is at the converted
  value's own type only: `List[Cred[fs.read]]` is not a
  `List[Cred[(fs.read, proc)]]`. Every other effect argument must match
  exactly (XO0701).
- **Structs may take effect parameters** (`struct Cache[K, V, fx: Effects]`),
  and effect sets may be written as type arguments (`Cache[Int, Item, net.dial]`).
- **Effect arguments may be omitted.** Writing `Cache[Int, Item]` leaves the
  effect arguments to inference. Either all of a type's effect arguments are
  written or all are omitted.
  - In a local binding they are inferred from the value.
  - In parameter and receiver types they become implicit effect variables of
    the function. These count as declared: the function may perform them
    without naming them in `uses`. When a method is checked against an
    interface, they take the interface method's arguments (section 2.4).
    Such a variable is abstract, so a closure capturing the value cannot
    have a function type that fixes its effects (`fn(...) uses net.dial`):
    XO0701 then names the parameter, and `xo fix` writes the argument as
    no effects (`sql.Db[()]`, what a value performing none has), then on
    each caller passing the value along.
  - In result and error types they are inferred from the function body, so a
    constructor `fn new_cache(...) -> Cache[Int, Item]` returns the effects of
    the loader it was given.
  - In a struct field they become implicit effect parameters of the struct.
- A non pub function with a `uses` clause is checked against it. Test blocks
  may perform any effect on their `os`.

### 6.3 Capability values

Effects describe what a function may do. Capability values grant the authority
to do it. The only source of capabilities is `main`:

```
fn main(os: Os) ! {
  let srv = http.server(os.net.listen(":8080")?, router(os.net))
  srv.serve()?
}
```

`Os` has fields `net: Net`, `fs: Fs`, `clock: Clock[clock]`, `rand: Rand[rand]`, `env: Env`,
`proc: Proc`, `stdio: Stdio`, and `tasks: task.Group` (program lifetime task
group, core 7.1). Each capability type is a predeclared interface,
so test fakes and attenuated versions satisfy it. Their methods are in
`spec/std.md`.

`Rand` takes its effect as a parameter: `interface
Rand[fx: Effects]`, each method `uses fx`. The effect is the value's, not
the type's: `os.rand` is a `Rand[rand]`, and a value whose methods perform
nothing (a seeded or fixed source) is a `Rand[()]`, which performs nothing
where it is used, so code that takes its randomness as a value stays pure
when given a pure one. The parameter is covariant: a
`Rand[()]` is accepted where a `Rand[rand]` is. A `Rand` written without
the argument takes it from the value passed (6.2): a function `fn f(r:
Rand)` performs what its caller's value performs, `rand` for `os.rand`
and nothing for a `Rand[()]`, and a closure inside it may perform it
without naming it in its `uses`. A struct field or enum variant field of
type `Rand` written without the argument is a `Rand[rand]`, as `Os`'s own
field: it holds `os.rand` or any pure source; a
struct whose field should carry its value's effect names a parameter
(`struct C[fx: Effects] { r: Rand[fx] }`). `Clock` follows the same rules
(`interface Clock[fx: Effects]`): `os.clock` is a `Clock[clock]`, std's
`time.virtual` a `Clock[()]`, and a field written `Clock` is a
`Clock[clock]`. Env, Fs, Net, Stdio and Proc follow in later steps.

`os.fs` is rooted at the filesystem root and accepts absolute paths
(`/home/me/a`, `C:/data`). Relative paths given to `os.fs` resolve against the
working directory. Capabilities can be attenuated. An attenuated capability
has the same type; operations outside its authority fail with a `Denied`
error. Inside a sub capability, paths are relative to its root:

```
let uploads = os.fs.sub("/var/app/uploads").read_only()
let api = os.net.only(["api.example.com"])
let config = os.env.only(["APP_PORT", "APP_DB_URL"])
let tools = os.proc.only(["git"])
```

`Net.only`, `Env.only`, and `Proc.only` (std.md 3.2, 3.5, 3.7)
narrow the network to hosts, the environment to variables, and
processes to commands; a denied operation fails before any effect.
`xo audit` (toolchain 10.1) lists the attenuations whose arguments are constants
and whether each capability passed into a dependency is attenuated.

A program narrows what code may do by building an `Os` with a literal.
A field the literal leaves out is that capability's
no-access value: `fs` denies every read and write
(`read_only().write_only()`), `net`, `env` and `proc` admit nothing
(`only([])`), `secrets` holds no store (`Secrets.only([])`: every
store answers `None`), and `stdio` drops output and has no input and no terminal.
`clock`, `rand` and `tasks` have no no-access value and must be written
(`XO0403` otherwise). A written field is the value given, so leaving a
field out can only take authority away; adding a field to `Os` never
breaks a literal:

```
let plugin_os = Os{fs: os.fs.sub("plugins").read_only(), clock: os.clock, rand: os.rand, tasks: os.tasks}
// plugin_os.net, .env, .proc deny; plugin_os.stdio is silent
```

A library cannot open a file or a socket unless it is handed a capability. A
dependency's reach is visible in its signatures.

**Installed code: the installer pays**.
Some std calls install code that runs later, inside calls with another
effect: `log.configure_handler(h)` runs `h` inside every `uses log` call,
and `Client.with_jar(store, clock)` runs the store inside `send`. The
installing call performs the installed code's effects, through an
implicit effect variable (6.2): `configure_handler` with a handler that
writes a file performs `fs.write` (and `stdio`), and `main`, or whatever
function installs it, must declare them. The calls it later runs inside
keep their own effects (`uses log`, `uses net.dial`), so a library that
logs or sends is unchanged by what its program installs. The same rule
covers what std already did implicitly: under `net.dial` and
`net.listen`, TLS checks certificate expiry against the wall clock and
the HTTP server writes its `Date` header from it, without `uses clock`.
`xo audit` (toolchain 10.1) lists every install site with the effects it charges.

### 6.4 Tests and fakes

See section 9.2: every test block receives `os: TestOs` with fake capabilities.

### 6.5 Real-time functions [native enforcement]

```
const TAPS = 32

struct Filter { coeffs: List[Float], window: List[Float], pos: Int }

fn (var f: Filter) step(x: Float) -> Float uses realtime {
  f.window[f.pos] = x
  f.pos = (f.pos + 1) % TAPS
  var acc = 0.0
  for i in 0..TAPS {
    acc += f.coeffs[i] * f.window[(f.pos + i) % TAPS]
  }
  acc
}
```

`uses realtime` on a function or method declaration marks it
**real-time**. `realtime` is written in the uses clause but
is a discipline, not an effect: it is not part of the effect set and
plays no part in subsumption. A real-time function has a declared effect
set like any function with a uses clause; the only effect it may declare
is `ffi`. `realtime` in a closure, a function type, an interface method,
or a test is `XO0702`. In a real-time function, including its contract
clauses:

- **No allocation** (`XO1401`): no List, Map, or Set literal, string
  interpolation, `+` or `+=` on Str, List, or Bytes, slicing, closure,
  store into a Map, or prelude method outside the bounded set: scalar
  methods of Int, the sized integers, Float, Rune, Duration, and Time;
  `len`, `is_empty`, `get`, `first`, `last`, `contains`, `index_of`, and
  `set` (also `xs[i] = v`) on List; `len`, `is_empty`, `get`, `contains`,
  `get_or_fault` on Map and Set; `is_some`, `is_none`, `ok`, `err`,
  `or_fault` on Option and Result; the Atomic operations; `len` on Str,
  Bytes, Chan, Buf, and the builders; `contains`, `starts_with`,
  `ends_with`, `find` on Str. The arguments of `fault(...)` are exempt.
- **Bounded loops** (`XO1402`): every loop is a `for` over a range with
  constant ends or has `bound N` (3.5). `for (i, x) in xs.indexed()`
  does not build the pairs and is allowed with a bound.
- **Known callees** (`XO1403`): calls go only to real-time functions, the
  bounded prelude methods, and functions of a `use c` module, never to a
  function value or an interface method.
- **No recursion** (`XO1404`): the calls among real-time functions form
  no cycle, so the stack depth is bounded.
- **No blocking** (`XO1405`): no channel operation (or `for` over a
  channel), Mutex, `scope`, `select`, task, `dbg`, capability call, or
  declared effect other than `ffi`.

Faults stay allowed (they are bounded checks); a fault ends the section.

**Initialization** is all code that is not real-time: it allocates
freely and prepares what real-time code writes in place, typically
Lists of a fixed length written by index (`List.set` is in place on a
List nothing else references).

**Real-time sections** [native builds]. A call from code that is not
real-time to a real-time function is a real-time section. Inside it the
native runtime:

- defers frees: a reference count that reaches zero puts the value on a
  per-thread queue of 256 entries instead of freeing it (and what it
  holds); the queue is freed when the section ends. A full queue frees
  at once (counted in `XO_RTSTATS=1` output as `rt_overflow`).
- counts allocations; a section that allocated faults when it ends with
  `XO-F007` (``real-time function `f` allocated n times``), which catches
  what the rules cannot see: a shared List copied on write, the box of a
  recursive enum, a defaulted field with a non-empty collection (an
  empty `[]` allocates nothing until its first push on the native
  backends).

The Go backend checks the rules and the loop bounds; it has no sections.

### 6.6 Caller location

```
fn note(msg: Str) -> Str uses caller {
  let at = CallSite.caller()
  "${at.file}:${at.line} in ${at.function}: ${msg}"
}

fn load() -> Str {
  note("missing key")   // "main.xo:7 in load: missing key"
}
```

`uses caller` on a function or method declaration marks it as
**tracking its caller**. Like `realtime` it is written in
the uses clause but is not an effect: callers do not declare it.

- Every call of a marked function passes it the call site, fixed at
  compile time: the prelude struct `CallSite { function: Str, file: Str,
  line: Int }`. `function` is the declared function the call is written
  in (`load`, `Server.handle`; a call inside a closure names the function
  the closure is written in), `file` is the source file's path relative
  to its module's root (`/`-separated, so two machines build the same
  text; a std file is `std/NAME.xo`), and `line` is the line the call
  starts on.
- `CallSite.caller()` gives the call site of the marked function it is
  written in. It is `XO1406` anywhere else: in an unmarked function, at
  the top level, or in a closure (a closure has no call site of its
  own).
- A marked function that calls another marked function passes its own
  call site on, so a wrapper reports where it was called rather than the
  line inside it (Go's `runtime.Caller(skip)` with the wrapper's frames
  skipped; Rust's `#[track_caller]`). A wrapper that should report its own
  line is left unmarked.
- A marked function is only called directly: naming it as a value (a
  function value or a method value) is `XO1407`, and a marked method does
  not satisfy an interface's method (the type does not implement the
  interface).
- Nothing is walked at run time and no debug information is read: a call
  costs one constant argument, the same on every backend (arm64, amd64,
  LLVM and wasm), in stripped builds too, and inlining does not change
  the answer.

---

## 7. Concurrency

### 7.1 Scopes and tasks

```
ScopeExpr   = "scope" ident Block .
```

```
let page = scope s {
  let a = s.spawn(fn() { fetch_user(db, id) })
  let b = s.spawn(fn() { fetch_orders(db, id) })
  render(a.await?, b.await?)
}
```

- A scope is an expression; its value is the body's value.
- `s.spawn(f)` starts a **foreground** task and returns a `Task[T, E]` handle.
  The handle may be discarded.
- `s.spawn_background(f)` starts a **background** task (a daemon such as a
  cache evictor). Background tasks are cancelled automatically when the body
  finishes.
- `s.spawn_pinned(f)` starts a foreground task as `spawn` does (the same
  handle, rules and failure), on an OS thread of its own: all of `f`'s code
  runs on that thread, from its first line to its last, and the thread runs
  no other task's code (a wait of `f` parks the thread). For thread bound
  platform APIs (a hypervisor's vCPUs, GL contexts). On wasm it is `spawn`.
  `g.spawn_pinned(f)` on a `task.Group` (`s.group()`,
  `os.tasks`) is `g.spawn` pinned the same way: a foreground task of the
  group's creating scope, its thread ending when `f` does, its defers run
  on that thread; there is no background form.
- Main's code may resume on any thread after a wait. `task.pin_main()`,
  called in `main`, returns once main runs on the process's main thread,
  and from then main's code runs only there (AppKit and other main thread
  APIs); called in a task it faults on a native target.
  A wasm program has one thread, so there it returns at once, in main or
  in a task.
- `t.await` waits for a task and yields `T ! E`.
- **Exit rules.** When the body completes normally, the scope cancels its
  background tasks and waits for all tasks to finish. When the body exits
  early (`return`, `?`, `break`, error, or fault), the scope cancels all tasks
  and waits for them to unwind. No task ever outlives its scope.
- **Child failure.** If a task fails with an error that is not consumed by an
  `await`, or faults, the scope cancels everything else and the error
  propagates out of the scope as if by `?`: it must convert to the enclosing
  function's error type (error `XO0801` otherwise). A task that fails only
  because it was cancelled does not count as a failure. Likewise a body
  that faults only after the scope's cancellation reached it (a blocked
  operation returns cancelled and the body's `or_fault` raises) while a
  task's fault is recorded: the task's fault is the one that propagates.
  A body that faults before any task does keeps its own fault.
- `s.cancel()` cancels all tasks of the scope (not the body).
- **Task groups.** `s.group()` returns a `task.Group`, a handle that can be
  stored in a struct or passed to functions so code can start tasks later
  (`g.spawn(f)`, `g.spawn_background(f)`). Tasks in a group belong to the
  scope that created it and never outlive it. A value of a type that contains
  a `Group` cannot be returned from, or stored outside, the creating scope
  (error `XO0802`). `main` receives `os.tasks`, a group that lives for the
  whole program, for services such as caches that refresh in the background.
  Tasks started on a group must not fail with an error the creating scope
  cannot convert (`XO0801`); a failing group task fails that scope. When the
  group's origin is not visible (it came from a field or parameter), a task
  started on it must not fail unless its handle is bound and awaited.
- The escape rule applies to values derived from that scope's `s.group()`.
  `os.tasks` lives for the whole program and may be stored anywhere.
- A task's error is consumed only if its handle is bound with `let` and
  awaited.
- Handles from an enclosing scope may be awaited inside `task.with_timeout`.
- Closures passed to `spawn` capture by value. Move only values are moved.
- The scope tree is the context: deadlines, cancellation, request ids, and
  trace spans flow down implicitly. There is no `ctx` parameter.
- Deadlines are set with `task.with_timeout` (see `spec/std.md`), which runs a
  closure in a child scope and returns `T ! Timed[E]`.

### 7.2 Cancellation

- Cancellation is **sticky**: once a task is cancelled, every cancellation
  point it reaches reports cancellation.
- Blocking operations are cancellation points: effect calls, channel
  operations, `await`, `clock.sleep`, `Mutex.with` and `Mutex.with_read`
  while waiting.
- A blocking operation that already returns a `Result` reports cancellation
  as its `Canceled` error variant (`http.ClientErr.Canceled`,
  `FsErr.Canceled`, ...). Code may map it to its own error, for example
  `FetchErr.Cancelled`, but cannot continue doing blocking work.
- A blocking operation that cannot fail (`clock.sleep`, `ch.send`, `ch.recv`,
  `t.await` in a cancelled task) unwinds the task immediately, running
  `defer` blocks.
- `clock.sleep_or_cancel(d) -> () ! ClockErr` is the sleep that reports
  cancellation as a value: when the task is cancelled before or during the
  sleep it returns `Err(ClockErr.Canceled)` instead of unwinding, so code
  that must return its own error (a retry loop's `FetchErr.Cancelled`)
  can. Cancellation stays sticky: the task's next cancellation point
  reports it again. Inside deferred code it sleeps in full, like `sleep`.
- Reading standard input (`stdio.read_line`, `read_all`, `lines`) is a
  cancellation point also while it waits for input: a cancelled reader
  gets `Err(IoErr.Canceled)` at once, and no input is lost (a line that
  arrives later goes to the next read).
- `task.is_canceled() -> Bool` reports the current task's state without
  blocking.
- Under a resource budget (`task.with_budget`, std.md 7)
  every loop iteration and every call into user code is a cancellation
  point too: a passed ceiling cancels the budgeted scope, and its tasks
  unwind at their next one.
- `defer` blocks run shielded (3.5).

### 7.3 Channels

```
SelectExpr  = "select" "{" { SelectArm } "}" .
SelectArm   = ( [ ident "=" ] Expr | "after" Expr ) "=>" SimpleStmt .
```

```
let ch = Chan[Job].new(cap: 64)
ch.send(job)                // blocks when full
let j = ch.recv()           // Job? : None when closed and drained
ch.close()

select {
  j = jobs.recv() => handle(j)
  results.send(r) => count += 1
  after 5s => log.warn("idle")
}
```

- `ch.try_send(x) -> Bool` and `ch.try_recv() -> T?` never block.
- A `select` receive arm `v = ch.recv() => ...` binds `v` to what `recv`
  returns, a `T?`: a closed and drained channel's arm is ready at once
  and runs with `None` (so `j` in the example is a `Job?`; a loop over a
  `select` stops on `None` itself).
- `for x in ch { ... }` receives until `ch` is closed and drained; each receive
  is a cancellation point.
- `after` arms require the `clock` effect.
- Sending moves move only values.

### 7.4 Deterministic scheduling

Every `xo test` runs its tasks on a deterministic scheduler, seeded with
`--seed=N` (default 1): one task runs at a time, and at each scheduling point
the next task is chosen from the seed, so the same seed always produces the
same interleaving. Scheduling points are channel operations (including
`select`, `try_*`, and `close`), `await`, `Mutex.with`, `Mutex.with_read`,
`Semaphore.with`,
`Once.get`, `spawn`, `Atomic` operations, `sleep`, `task.is_canceled()`,
`task.stop_requested()`, and effect calls. Failing seeds are printed and can
be pinned with `test "x" seed 8812`.

`xo test --explore=N` reruns each concurrent test that passed under N further
seeds and reports the first failing seed. `xo run --seed=N` (or `XO_SEED=N` for
a native binary built with `--seed`) uses
the same scheduler with the real clock; interleavings
are then reproducible as long as timer and I/O timing does not decide them.

Native builds (`--backend=arm64`, `amd64` and `llvm`) run tasks on the real
scheduler, on a pool of threads, so a native program whose output depends on
how its tasks interleave may print differently from run to run. `xo run
--seed=N` and `xo build --seed=N` build the program for the deterministic
scheduler instead: one thread runs every task, and at each
scheduling point a generator seeded with N (`XO_SEED=N` when the built program
runs, default 1) picks the next ready task, so one seed gives one
interleaving. Its scheduling points are the runtime's: channel operations,
`select`, `Mutex.with` and `with_read`, `spawn`, `await`, `Atomic` operations
and `task.is_canceled()`, and every wait; effect calls are not yet. A program
built without `--seed` ignores `XO_SEED`. Native `xo test` uses the
deterministic scheduler when given `--seed=N` or `--explore=N`, or when a test
pins its seed (`test "x" seed N`): each test runs with its own seed, else
`--seed`'s, else 1, and `--explore=N` runs a test without its own seed under
seeds 1 to N until one fails, reporting how to reproduce and pin it. Other native tests run on the thread pool; `xo run --record` records
natively on linux and darwin (toolchain 11.3).
The rest of core 7 means the same on every backend.

The pool's size, as Go's GOMAXPROCS: a native program
runs tasks on one worker thread per CPU it may use, the CPUs of its
affinity mask on Linux (taskset, a cpuset), its active processors on
macOS and Windows. On Linux a cgroup CPU quota lowers it (cgroup v2
`cpu.max`, v1 `cpu.cfs_quota_us` and `cpu.cfs_period_us`, the lowest
limit from the process's cgroup up to its mount's root, as `docker
--cpus` or a Kubernetes CPU limit sets): the workers are max(2,
ceil(quota / period)) when that is fewer, as Go 1.25's. `XO_THREADS=N`
(1 to 256) sets the count and wins over both. The count is of threads
running tasks at once, as Go's Ps: the thread that runs
`main` helps run tasks while main waits, and it is one of the N, so the
pool starts N - 1 workers beside it; `XO_THREADS=1` keeps one worker
beside it (two threads), since no thread takes over the slot of one
blocked in the system. The count is read once,
when the first task is spawned; a limit changed later is not followed.
`XO_RTSTATS=1` prints it (`workers=N`) with the scheduler's counts at
exit.

### 7.5 Process signals and graceful shutdown

Shutdown has two phases, so programs can finish queued work without fighting
sticky cancellation:

1. **Stop requested.** The first SIGINT or SIGTERM cancels nothing. It sets
   the program's stop state: `task.stop_requested()` returns `true` and the
   channel `task.stopping()` is closed, so loops can `select` on it. Servers
   started with `serve` stop accepting new connections and finish in flight
   requests. Readers stop reading: a read of standard input that is
   blocked, or starts later, returns `Err(IoErr.Canceled)`.
   Workers drain what is queued.
2. **Cancel.** When `main`'s body has not returned after the grace period
   (default 30s, set with `os.proc.set_grace(d)`), or on a second signal,
   `main`'s root scope is cancelled as in 7.2: blocking calls unwind and
   `defer` blocks run. A third signal exits immediately with status 130.
   On the native targets, a program whose `main` is still running 1
   second after the cancel (code that never blocks, such as a CPU loop,
   does not see it) exits with status 130, its output flushed.

A program that ignores phase 1 behaves as before, only 30 seconds later
(31 seconds at most); a program that wants the old behavior calls
`os.proc.set_grace(0s)`.

```
fn reader(os: Os, queue: Chan[Str]) -> () ! IoErr {
  defer queue.close()              // workers drain the queue, then exit
  while {
    match os.stdio.read_line() {
      Ok(Some(line)) => queue.send(line)
      Ok(None) => return Ok(())      // end of input
      Err(Canceled) => return Ok(()) // stop requested (or cancelled)
      Err(e) => return Err(e)
    }
  }
  Ok(())
}
```

A program can take SIGINT and SIGTERM over with `os.proc.notify` (std.md
3.7): while it is subscribed, that signal goes to its
channel instead of starting phase 1, and `os.proc.request_stop()` starts
phase 1 when the program chooses.

In tests, `os.proc.signal_after(d)` delivers the first signal to a program run
by `testing.run_main`; `os.proc.signal_after(d)` called again delivers the
next one.

Under `testing.run_main`, a third signal makes `run_main` return 130 after
`main` has unwound (the test process itself does not exit), and requests
handled in memory by a fake network observe the stop state but are not
cancelled by it.

A blocking C call (`use c`, 4.5) is not a cancellation point: phase 2
cancels the scope, but the task unwinds only when the C function returns
to Xo, and a second SIGINT cannot interrupt it (the third still exits
with 130). A long loop over C calls therefore does its work in chunks
small enough to finish quickly and checks `task.stop_requested()` between
them; it stays true once set, so the same check also covers phase 2:

```
use c "codec.h" link "codec"
use std/task

fn encode_all(input: Bytes) -> Bytes {
  var out = BytesBuilder.new()
  var at = 0
  while at < input.len() {
    if task.stop_requested() {
      break                          // first signal: stop at a chunk boundary
    }
    let n = if input.len() - at < 4096 { input.len() - at } else { 4096 }
    out.write(codec.encode_chunk(input[at..at + n]))   // C, about 1 ms
    at += n
  }
  out.freeze()
}
```

The same holds for a read with no cancellation point of its own: a
child's output read with a deadline (`Child.set_read_deadline`, std.md
3.8) returns `Timeout` in time to look at `task.stop_requested()` or a
barge in, where a plain `read_line` would wait for the next line.


---

## 8. Faults

A **fault** is a bug, not an error: overflow, out of bounds, failed contract,
failed `Int32(x)` conversion, evaluated hole, explicit `fault("msg")`.
`fault` has type `Never`.

- A fault terminates the current task. Its scope treats it like a failed child
  and cancels siblings. A fault reaching `main` exits the process with status
  70 and writes a crash bundle (toolchain 11.2).
- `task.isolate(f) -> T ! Isolated[E]` runs `f` in a child scope and converts a
  fault into a value. `std/http` isolates every request and returns 500.
- Every fault message includes the evaluated values:
  `index 7 out of range for List of length 5 at users.xo:41:18`.
- A fault reaching `main` is reported on standard error as one line,
  `fault: MESSAGE at FILE:LINE:COL` (and a detail line for a failed
  contract). Native builds follow it with `traceback:` and a line per
  frame, innermost first, `  FUNCTION (FILE:LINE)` down to `main` (the
  line from the program's DWARF line tables; inlined calls
  show the caller's line), by default (a hardware
  fault's report has its frames too); `XO_TRACEBACK=0`
  leaves the frames out. A build with no function symbols left (`-s`, or a
  program stripped after the link) prints
  `traceback: (no function symbols: built with -s, or stripped)` instead
  of frames it cannot name. With `XO_TRACEBACK=locals` each frame is followed by its
  variables, `      NAME = VALUE` (from the program's
  DWARF, read at the fault; `<unavailable>` where the frame does not
  keep the value; numbers, `Bool`, `Str` text, a list's first elements
  (of any element type), structs' fields, an enum's variant with its
  fields, and `Os` by its type; a local declared at or after the frame's
  line with no value yet is left out).
- A std function that faults on a bad argument (`fnv.update128` with a
  sum that is not 16 bytes, `task.semaphore(0)`, a bad `time` layout)
  reports the position of the call into std, as `FILE:LINE` without the
  column: its implementation takes a trailing `at: rt.Loc` parameter that
  each call fills with its own position, which no program writes or sees
  (0597's amendment).
- The native backends unwind a fault the same way (deferred
  code, scopes, Mutexes, and references are released on the way); they
  print the fault without its frames, write no crash bundle, and
  `Fault.frames` of `task.isolate` is empty there.
- A hardware fault (an access violation, a bus error, an illegal
  instruction, a trap) is not a fault: it is a bug below the language or
  in C code behind `use c`, and nothing unwinds. A native program on
  Linux, macOS or windows/amd64 reports it on standard error:
  `fatal error: SIGNAL: TEXT (code N)`, with `at address A` for
  SIGSEGV and SIGBUS (Windows: `fatal error: EXCEPTION_NAME: TEXT (code
  0xNTSTATUS, read|write|execute) at address A` for an access
  violation), then the build information's line (`build: xo VERSION,
  BACKEND, TARGET, id ID, debug|release (SETTINGS)`), the
  pc and the image's load address, the registers,
  the frames' pcs (`frames:`) and the `traceback:` above; then the
  signal's default action ends the program, with the same exit status
  and core file as without the report (Windows: the same exit code, the
  NTSTATUS; an exception C code's own handler takes is not reported).
  `XO_CRASH_REPORT=0` turns it off; `XO_CRASH_TIMEOUT` (seconds, 5 by
  default) bounds the naming of the frames. `XO_CRASH_FILE=PATH` (Linux
  and macOS) appends both reports, this one and an uncaught
  fault's `fault:` line with its traceback, to the file PATH as well as
  standard error; the file is opened at start and stays open. Sanitizer builds report
  through their own runtimes; windows/arm64 does not report yet.

There is no undefined behavior. Debug and release builds have identical
semantics; release builds may only disable contract checks that are explicitly
marked `requires(debug)` or `ensures(debug)`.

- `xo build --release` is a release build: a
  preset of the settings below. Without it every setting starts at its
  debug value. Any setting can be given either way in any build (`xo
  build`, `xo run`, `xo test`), before or after `--release`; an explicit
  flag wins over the preset, and between two explicit flags the last
  wins. A bare `--NAME` means on; booleans accept `on|off` and
  `true|false`.

  | flag | values | debug | release |
  |---|---|---|---|
  | `--debug-contracts` | on, off | on | off |
  | `--dbg` | on, off | on | off (`dbg(x)` is `x`, toolchain 11.4) |
  | `--error-args` | on, off | on | on (toolchain 11.1) |
  | `--debug-info` | on, off, split | on | off |
  | `--profile-support` | on, off | on | off (XO_PROF) |
  | `--trace-support` | on, off | on | off (XO_TRACE) |
  | `--opt` | O0, O1, O2, O3 | the LLVM split's | O2 |

  `--debug-contracts=off` compiles the clauses marked `(debug)` out on
  every backend, `requires(debug) c else E` included (the function no
  longer returns that error); every other contract, every invariant,
  and every fault check stays. The other settings change what a build
  records or which diagnostic tools it carries, never what a program
  computes. `--opt` sets the LLVM backend's level; with arm64 or amd64
  only `--opt=O0` is taken: each named variable's last
  binding, its own or an inlined call's, is kept live to the function's
  returns (the register allocator reads it there; no instruction does),
  so a debugger shows it after its last use, and nothing else changes;
  O1 to O3 are a usage error there.
  `--debug-info=split` writes the debug information
  beside the program instead of in it: PROG.dSYM on darwin (matched by
  the Mach-O UUID), PROG.debug on linux (Xo's ELF linker: a GNU build id
  in both files and a `.gnu_debuglink` in the program); tracebacks,
  `xo dev symbolize`, debuggers and symbolizers find it there. It is an
  error on linux with a cc or clang link (`use c`, `--ld=cc`, the LLVM
  backend) and on wasip1. A release build fails while an xo.work workspace
  overrides a required module (`XO1308`, 4.2); no flag overrides that.
- Every other build is a debug build: `xo build` without `--release`,
  `xo run`, `xo test` (whose contract fuzzing checks the debug clauses
  too), and `xo replay`, which rebuilds with the settings recorded in
  the program's build information. Every binary records the effective
  value of each setting, native ones included (`xo version -m BINARY`
  prints them; a native crash report's `build:` line names them). `--ci` is a gate, not a mode: it does not
  imply `--release`; a pipeline that ships the binary passes both.

---

## 9. Contracts and tests

### 9.1 Contracts

```
fn transfer(var from: Account, var to: Account, amt: Money) -> () ! TxErr
  requires amt > 0
  requires from.balance >= amt else TxErr.Insufficient
  ensures from.balance + to.balance == old(from.balance + to.balance)
{ ... }

struct Account { id: Int, balance: Money } invariant balance >= 0
```

- `requires expr` faults on violation. `requires expr else E` returns `Err(E)`
  instead, which makes input validation declarative. A function may consist
  only of contracts and an empty body.
- `ensures` may reference `result` (the success value) and `old(expr)`.
- `invariant` is checked after construction (including from defaults) and
  after every `var` method.
- Contract failures print every sub expression's value:
  ```
  ensures failed: from.balance + to.balance == old(from.balance + to.balance)
    from.balance = 40   to.balance = 50   old(...) = 100
  ```
- `xo test` fuzzes every function with contracts using generated inputs that
  satisfy `requires`, and checks `ensures`. Capability parameters receive
  seeded fakes. Contract clauses must be pure.

### 9.2 Tests

```
TestDecl    = "test" string [ "for" Param { "," Param } ] [ "seed" int ]
              [ EffectClause ] Block .
```

```
test "fetch missing user" {
  let store = new_store()
  expect(store.get(7)) == Err(LoadErr.NotFound(id: 7))
}

test "reverse twice" for xs: List[Int] {
  expect(xs.reverse().reverse()) == xs
}

test "retries after 503" {
  let calls = Atomic[Int].new(0)
  os.net.handle("GET https://api.test/x", fn(_req) {
    if calls.add(1) < 3 { http.empty(503) } else { http.text(200, "ok") }
  })
  let body = get_with_retry(os.net, os.clock, os.rand, "https://api.test/x")?
  expect(body) == b"ok"
  expect(os.clock.sleeps()) == [100ms, 200ms]
}
```

- `test` blocks may live in any file. They are compiled only by `xo test`.
- `xo build` and `xo run` (with `--watch` too) do not read `_test.xo`
  files at all: their declarations, errors, and `use`
  lines do not exist for a build, so a helper declared only there is
  `XO0601` in production code and a test-only import is never fetched
  or bound. `xo test`, `xo check`, `xo vet`, `xo fix`, the language
  server, and the lookup tools read them.
- `xo build` and `xo run` skip inline `test` blocks the same way:
  a block is neither declared nor type-checked, so an
  error in it does not fail a build, a helper or closure declared in it
  does not exist for the build, and a build does not load `std/testing`
  for it. `xo test`, `xo check`, `xo vet`, `xo fix`, and the language
  server check every test block.
- Where tests live (a note, not a rule). Both places have the same access
  to the module's private names; they differ in what else sees the edit:
  - Inline `test` blocks keep a test next to the code it checks, so a
    reader sees it as an example and an edit to the code updates it in
    the same place; they suit small modules, examples, and one-file tools.
  - A `_test.xo` file keeps tests out of the files the program is built
    from. A tool that rebuilds or restarts on file changes (a file
    watcher, a cached build of the program keyed by its source files)
    then skips test-only edits by name, which it cannot do for an inline
    test. Large modules and long running servers usually keep
    their tests there. In the Xo repository, tests under `std/` and
    `compiler/` live only in `_test.xo` files, because
    the cached xo is keyed by those sources. `xo run --watch` needs no
    such exclusion by name: it compares the built program, so an edit
    that does not change the binary (a test, inline or not, a comment)
    never restarts it.
- A test body has type `() ! Error`, so `?` fails the test with the error.
- `opt?` on an Option directly in a test body (at any depth of blocks,
  `if`, `match`, and loops in it, property tests included) yields the
  value or fails the test as `opt.or_err("missing value: opt")?` would,
  `opt` being the source text of the operand:
  ```
  test "finds the user" {
    let u = store.find(7)?   // --- FAIL: ... then: error: missing value: store.find(7)
    expect(u.name) == "Ada"
  }
  ```
  An Option's `?` and a Result's `?` in the same test both fail it; their
  error types are not unified. A `?` inside a fn literal written in a
  test keeps that function's own rules (2.5), and a helper function in a
  `_test.xo` file is not a test body: `opt?` there is still `XO0204` or
  `XO0205`, with a note. A property test's missing value is a failed
  case, shrunk like any other.
- Inside a test block, and anywhere in a `_test.xo` file for `expect` and
  `testing`, three names are predeclared:
  - `os: TestOs` with fake capabilities (in memory filesystem, virtual clock,
    seeded rand, network that fails unless a handler is registered, captured
    stdio, fake env and proc). Fakes have extra control methods such as
    `os.clock.advance(d)` and `os.fs.fail_next(...)`; see `std/testing` in
    `spec/std.md`. Each fake satisfies the matching capability interface.
  - `expect(x)` followed by any comparison: `expect(a) == b`, `expect(n) <= 3`.
    `expect(cond)` alone asserts a `Bool`. A failed `expect` ends the test
    like a fault: the deferred code of the test and of the blocks and
    helpers it left runs before the test fails.
  - `testing`, the `std/testing` module.
- The virtual clock auto advances: when every task in the test is blocked,
  time jumps to the next timer, so sleeps and timeouts finish instantly.
- `for` on a test makes it a property test over generated values.
- Failures found by fuzzing or property tests are shrunk to a minimal input.
  A shrunk contract fuzz failure is written as a permanent test to
  `regressions_test.xo` in the module itself (so it can call private
  functions), named `regression: <function> (seed N)`, but only if the module
  still type checks with it; otherwise `xo test` says why and the seed
  reproduces the failure. Shrunk property test failures are reported with
  their seed and input.
- A property test's corpus: each file of
  `testdata/fuzz/NAME/` in its module (NAME the test's name with its
  capital letters lower case and every run of characters other than
  `[a-z0-9]` written `_`) is replayed as one case,
  in name order, before the generated cases, on every backend. A file is a
  first line `xo fuzz v1`, then the case's choices (decimal uint64s
  separated by commas, spaces or newlines); `want` lines are stored
  answers. Draws past the last choice are zero and each choice is taken
  modulo the draw's range, so a file still replays after the test changes.
  A failing file is shrunk like a generated case and named in the report
  (`property failed on testdata/fuzz/NAME/FILE`); a file that is not
  `xo fuzz v1` fails the test.
- Real capabilities require `test "name" uses net { ... }` and
  `xo test --real`; `os` then holds real capabilities for the listed effects.
  Without `--real` such a test is skipped, and the summary line names every
  skip's reason (`ok: 1 passed, 0 failed, 1 skipped (1 uses net: run with
  --real)`).
- `xo test --fuzz` fuzzes a property test whose declared effects are only
  `rand` and `clock` (`test "x" for v: T uses rand { ... }`) on the fakes,
  with or without `--real`; one declaring another effect is not fuzzed.
  In every property case `os.rand`'s methods draw from the
  case's generator, as choices like the inputs': they differ by case
  seed, replay from the case's seed or corpus file, and shrink. The clock
  is virtual, at the same start in each case. A failing case with typed
  inputs whose body drew from `os.rand` reports `(os.rand drew N
  choices)` after its inputs.
- The summary line counts the written tests (test blocks and property
  tests); the generated contract checks (`contract fuzz: MODULE.F`) are
  counted apart, in a note on the same line, with or without `-v`:
  `FAIL: 0 passed, 1 failed, 0 skipped (contract fuzz: 1 function ok)`,
  or `(contract fuzz: 3 functions: 2 ok, 1 failed)`. A failing contract
  check makes the run fail as a failing test does. A `--- FAIL` line
  names the seed (`(main.xo:3:1, seed 8812)`) for a property or contract
  test, whose inputs come from it, and for any test run with a seed other
  than the default 1 (pinned, `--seed`, `--explore`); a plain failing test
  run with the default seed has only its location.
- A test run sees only the fakes unless `--real` is given, so its result
  depends only on the test binary and the run's flags: a passed native
  run of a binary that links no C binding may be replayed
  from the cache with ` (cached)` on its summary line, and `--count=1`
  or XO_TEST_CACHE=off runs the tests.
- Each test, and each case and shrinking step of a property test, may use
  `xo test --timeout=D` of CPU time (default 60s; 0 for no limit), and
  may wait for 10 times D of real time (a test that waits without working:
  a deadlock, a read that never returns); where the harness cannot read
  the process's CPU time the limit is D of real time. One that does not
  finish fails with `the test did not finish within D of CPU time` (or
  of real time, naming the measure) and its log records, and the next
  test runs; on the
  native backends the harness kills the test's process. Each
  test process runs under a memory budget (extending
  0349's XO_MAX_MEM): `xo test --max-mem=SIZE` (bytes, or a number with
  `K`, `M`, `G`; `0` or `off` for none), else XO_MAX_MEM as set, else
  4G (4 GiB). A test whose process maps more fails with the budget's
  `fatal error: memory budget exceeded` line and status 70, and the next
  test runs. The
  virtual clock does not count: only real work (a loop that never yields,
  a real capability that never answers) reaches the limit.

---

## 13. Editions and compatibility

This section states what 0.x promises today and what 1.0 will promise.

- `xo.mod` declares an `edition`. The compiler supports every edition ever
  released. Modules on different editions link together.
- Before 1.0 the only edition is `preview`. It is not
  frozen: during the 0.x releases a minor release may change it, and `xo fix` carries the migration. `edition 2026`, its former
  name, is an alias of `preview` during the 0.x releases;
  `xo check` reports the fixable note `XO1315` on it and `xo fix`
  rewrites it.
- During 0.x every breaking change ships with an `xo fix` rewrite (or a
  diagnostic that names the replacement) and a CHANGELOG entry marked
  **Breaking**; a deprecated form is removed no sooner than one minor release
  after its deprecation is announced; a diagnostic code never changes meaning.
- At 1.0 the first frozen edition is named and `xo fix` rewrites
  `edition preview` to it mechanically. The compatibility promise below
  starts with that edition, not with `preview`.
- A new edition may change syntax and defaults, never the meaning of code in
  older editions.
- `xo fix --edition=<name>` migrates a module mechanically and must leave it
  compiling. An edition is not released until its rewriter is complete.
- The standard library follows the same rule: `std` APIs are never removed
  within an edition; deprecated APIs ship rewrites in `xo fix`.

---

## 14. Standard library

The prelude (methods on builtin types) and the standard library surface are
specified in `spec/std.md`. Modules:

| Module | Contents |
|---|---|
| `std/http` | Router, server, client, requests, responses, middleware, error to status mapping |
| `std/json` | Derive based encode and decode, `Patch[T]` for partial updates |
| `std/log` | Structured logging; performs the `log` effect (6.1) |
| `std/task` | `isolate`, `with_timeout`, `is_canceled`, `Semaphore` |
| `std/time` | Time zones, civil dates and times, layouts with named fields (arithmetic is in the prelude; std.md 13) |
| `std/testing` | Fake capability types, generators, captured logs |
| `std/sql` | Database handles over drivers, in memory driver (draft) |
| `std/crypto` | SHA-256, HMAC, constant time compare, random tokens, password hashing |
| `std/path` | Pure helpers for `/` separated paths |
| `std/cli` | Command line parsing: flags, arguments, subcommands, help, usage errors (std.md 14) |
| `std/term` | Terminal colors that follow NO_COLOR and FORCE_COLOR (std.md 15) |
| `std/csv` | CSV and TSV parsing and formatting (std.md 16) |
| `std/regexp` | RE2 regular expressions (std.md 17), on every backend (natively in Xo) |
| `std/archive` | gzip, tar, and zip in memory (std.md 18), on every backend (natively in Xo; zip64 archives are an error natively) |
| `std/toml` | TOML 1.1 documents decoded with the JSON rules (std.md 19) |
| `std/go` | `go.Error`, the error of a Go call (4.4) |
| `std/trace`, `std/config`, `std/text`, `std/sys/<os>` | Later drafts |

---

## 15. Notation and parsing rules

The syntax is given in Extended Backus-Naur Form in the section that
defines each construct, as Go's specification gives it: `=` defines a
production, `|` separates alternatives, `[ ]` is optional, `{ }` repeats
zero or more times, `( )` groups, a quoted string is a token, and a
lowercase name (`ident`, `int`, `float`, `duration`, `string`,
`rawstring`, `bytes`, `rune`, `letter`, `digit`, `unicode_char`) is a
token class of section 1. Every comma separated list allows a trailing comma and may span
lines. The parser of `xo` (`compiler/parser`) is the reference
implementation.

Where each production is: `File` and `TopDecl` (1.1); `DocComment` (1.2); `Literal` (1.6);
`Type`, `BaseType`, `TypeArg`, `FnType`, `FnTParam`, `QualName` and
`TypeName` (2); `StructDecl`, `Field`, `FieldFormat` and `Invariant`
(2.2); `EnumDecl`, `Variant` and `VField` (2.3); `IfaceDecl` and `FnSig`
(2.4); `ErrSpec` (2.6); `TypeParams` and `TypeParam` (2.7); `TypeDecl`
(2.8); `Derive`, `DeriveItem` and `DeriveArg` (2.9); `Stmt`,
`SimpleStmt`, `DeferStmt`, `Block`, `Expr`, `Binary`, `BinOp`, `Exit`,
`ErrArm`, `Operand`, `Unary`, `Postfix`, `TypeArgs`, `Call`, `Arg`,
`FieldInits`, `FieldInit`, `Primary`, `MapEntry` and the operator
precedence (3); `ConstDecl`, `LetStmt` and `VarStmt` (3.1); `FnDecl`,
`Params`, `Param` and `FnClause` (3.2); `FnLit` and `LParam` (3.3);
`Receiver` (3.4); `ForStmt`, `WhileStmt`, `IfExpr`, `MatchExpr`,
`MatchArm`, `Pattern`, `PatAlt`, `PatElem`, `PatFields` and `PatField`
(3.5); `Index` (3.6); `UseDecl`, `ImportPath`, `PathSeg` and `PathChar`
(4.1); `CUseDecl`, `CClause`, `FailCond` and `FailSource` (4.5);
`Assignment`, `AssignOp`, `Target`, `TargetField`, `TargetElem` and
`Place` (5.2); `EffectClause`, `EffectList` and `Effect` (6.1);
`ScopeExpr` (7.1); `SelectExpr` and `SelectArm` (7.3); `TestDecl` (9.2).

Parsing rules the grammar alone does not settle:

- **Type arguments vs. indexing.** `x[...]` holds type arguments when every
  element looks like a type (`UpperCamel`, `mod.UpperCamel`, `(`, or `fn`) and
  either `(` follows or `x` is an `UpperCamel` type name; otherwise it is an
  index. So `json.decode[User](b)` and `Mutex[Int].new(0)` take type
  arguments, while `xs[i]` and `m[Red]` index. An effect argument (a
  lowercase `name` or `name.sub`) also counts as a type element, except that
  a base spelled like a constant (`UPPER_SNAKE`) with only lowercase names
  in the brackets is an index: `NAMES[i]`.
- **`{` in expression position** is an empty map when it is `{}`, a map literal
  when a `:` appears at depth zero before the first newline, and a block
  otherwise. A match arm `=> {}` is therefore an empty map; write `()` for unit.
- **Function types in return position** take a trailing `uses` themselves:
  `-> fn(A) -> B uses clock {` gives the effect to the returned function. Write
  `-> (fn(A) -> B) uses clock {` to put it on the declaration.
- In a function type, a `uses` list with more than one effect must be
  parenthesized, because a following comma would otherwise be ambiguous.
- Only `while { }` (no condition) may appear in expression position.
- Triple quoted strings support escapes and interpolation; a blank first and
  last line are dropped; the common indentation is measured on the source.
- An interpolation is `"${" Expr [ ":?" | ":" Spec ] "}"` (1.6): `:?`
  asks for the Debug text, a Spec formats the value,
  `Spec = [[fill] ("<" | ">" | "^")] ["+"] ["0"]
  [digits] ["." digits] ["d" | "x" | "X" | "o" | "b" | "f" | "e" | "g" |
  "s"]`.

---

## Appendix A: complete example

```
// api/main.xo
use std/http
use std/log

pub struct User {
  pub id: Int
  pub name: Str
  pub email: Str?
} derive Json

pub enum ApiErr {
  BadRequest(msg: Str)
  NotFound(id: Int)
}

// http maps handler errors to responses through this interface.
fn (e: ApiErr) status() -> Int {
  match e {
    BadRequest(_) => 400
    NotFound(_) => 404
  }
}

fn (e: ApiErr) display() -> Str {
  match e {
    BadRequest(msg) => msg
    NotFound(id) => "user ${id} not found"
  }
}

struct Store {
  users: Mutex[Map[Int, User]]
}

fn (s: Store) get(id: Int) -> User ! ApiErr
  requires id > 0 else ApiErr.BadRequest(msg: "id must be positive")
{
  s.users.with(fn(m) { m.get(id) }).or_err(ApiErr.NotFound(id: id))?
}

fn routes(store: Store) -> http.Router {
  var r = http.router()
  r.handle("GET /users/{id:Int}", fn(req) -> http.Response ! ApiErr {
    let u = store.get(req.param_int("id"))?
    http.json(200, u)
  })
  r
}

fn main(os: Os) ! {
  let store = Store{users: Mutex.new({1: User{id: 1, name: "Ada", email: None}})}
  let srv = http.server(os.net.listen(":8080")?, routes(store))
  log.info("listening", {"addr": ":8080"})
  srv.serve()?
}

test "missing user is 404" {
  let store = Store{users: Mutex.new({})}
  let resp = routes(store).call(http.new_request("GET", "/users/9"))
  expect(resp.status) == 404
}
```

## Appendix B: Language versions

This appendix lists, for each draft of this specification, the changes to
the language itself: syntax, types, effects, modules, concurrency, faults,
contracts and editions. Changes to the toolchain, the standard library and
the runtime are in `spec/changes.md`. A draft not listed changed no
language rule. A language change updates the section it changes and adds
its line here.

**0.60**

- `Float16` and `BFloat16` have arithmetic (`+`, `-`, `*`, `/`, `%`,
  compound assignment, unary `-`), each rounded once, and typed float
  literals (2.1).
- `uses caller` marks a function that receives its call site, which
  `CallSite.caller()` reads; a marked wrapper passes the outer site on
  (6.6).
- `@shape` checks the static and symbolic shapes of `std/ndarray` values
  (4.6).
- GPU kernel signature checking covers GLSL (`.comp`) and SPIR-V (`.spv`)
  compute shaders as well as Metal (4.6).

**0.57**

- `use c` gives each struct a header defines `TAG_size()` and a getter and
  setter per number, Bool or char array field over a `Bytes` buffer (4.5).
- `use c` lines take `in "F"... N...` clauses, binding a pointer parameter
  C only reads as if it were const, and `nullable "F"... N...` clauses,
  making such pointers optional (4.5).

**0.56**

- `Float16` and `BFloat16`, 16 bit float storage types with explicit
  conversions to and from `Float32` and `Float` (2.1).
- `View[T]`, `NumBuf[T]` and the `Packed` bound (2.1); a `(const T *, n)`
  pair in `use c` binds as a `View[T]`, and a returned non-const byte
  pointer and length as `MutBytes` (4.5).
- Every target is little endian; packed `Float32` memory keeps every value
  exactly except a signaling NaN, which comes back quiet (2.1).
- Outside its package, a `match` on an open enum without a `_` or binding
  arm is an error (2.3).
- An interface with a generic method is a generic bound only (2.4).
- `derive Proto` takes `name=NAME` (2.9).
- `use go` is removed (4.4).
- GPU kernel calls are checked against the embedded kernel source through
  `@kernel_*` doc comment markers (4.6).
- Property tests replay their corpus in `testdata/fuzz/NAME/` (9.2).

**0.53**

- `derive Cbor(tag: N, tag_rule: ...)` writes a type as a CBOR tag; a
  derive argument may be an unsigned integer literal (2.9).

**0.52**

- `pub open enum` (2.3, 3.5, 15); a new variant of an open enum is not a
  breaking change (13).
- `derive Asn1` (2.9).

**0.46**

- An interface value's covariant effect argument widens: `Cred[fs.read]`
  is usable as `Cred[(fs.read, proc)]` (6.2).
- An `Os` literal may leave out `fs`, `net`, `env`, `proc` and `stdio`
  (6.3).

**0.44**

- `derive Json(match: fold)` matches keys as Go's encoding/json does
  (2.2).

**0.43**

- Destructuring assignment to existing places: tuples
  `(a, b) = (b, a)`, struct targets `P{x, y} = p` and list targets by the
  rules of `let` (5.2).

**0.10 to 0.39**

- Raw multi-line strings `r"""..."""` (1.6).
- Debug interpolation `${x:?}` and format specs such as `${x:>8.2f}`
  (1.6).
- Embedded files: `const X: Str = embed("path")`, also `Bytes` and
  `embed.Dir` (3.1).
- Dropping the value of a call that only computes it is an error (2.6).
- `for b in bytes` (3.5) and `while let` (3.5).
- Loop bounds: `for x in xs bound N` and `while cond bound N` (3.5).
- `uses realtime` functions (6.5).
- Logging is the effect `log` (6.1); capabilities narrow with `only`
  (6.3).
- A required module's `use c` lines count only when the consuming module
  vouches for that version (4.2); xo.lock records each dependency's
  effects and a widening fails until accepted (4.3).
- `edition preview` is the only edition before 1.0 (4.2, 13).
- An assignment computes its value before it reads the binding it stores
  into, and a by value receiver is read after the call's arguments (5.2).
- A move on a path that ends does not reach the code after it (5.3).
- A fault inside `Mutex.with` poisons the mutex (5.4).
- Builds neither declare nor check `test` blocks (9.2).

**0.9**

- One variable passed to two `var` parameters of a call is an error
  (5.2).
- A value holding a handle or a function value is not comparable (2.9).
- `use c` calls C (4.5).

**0.8**

- Modules: `require` with minimal version selection, xo.lock, workspaces,
  effect ceilings on requirements, `deny` import rules, `/vN` major
  versions and modules in subdirectories (4.1 to 4.3).
- Newtypes: `e.0` reads and assigns the underlying value, and `Email(p)`
  matches it (2.8).
- A closure whose body never completes has result type `Never` when
  nothing else determines it (3.3).
- `xo build --release` compiles out `requires(debug)` and
  `ensures(debug)` (8).

**0.7**

- `Mutex.with_read` (5.4); a closure parameter declared `var` where the
  expected type takes it by value is an error.
- `BytesBuilder` (5.3).
- A rune literal where an integer type is expected is its code point
  (1.6); `Int(r)`, `Rune(n)` and `Rune.try(n)` convert (2.1).
- `XO0305` is not reported for a `_` arm that hides at least 8 variants
  and more than half of the enum (3.5).
- `clock.sleep_or_cancel(d)` returns `ClockErr.Canceled`; reading
  standard input is a cancellation point (7.2, 7.5).

**0.6**

- Reading a `Map` by index is an error; `m[k] = v` stays (3.6).
- Warning on a `_` arm that hides variants of an enum of the same module
  (3.5), and on a value from one `Mutex.with` used in a later `with` on
  the same mutex (5.4).
- `for x in ch` over channels (3.5, 7.3).
- Two phase shutdown: a stop request, then cancellation after a grace
  period (7.5).

**0.5**

- `is` combines with `&&` and `||` (3.5, 15).
- Each arm of a tail `if` or `match` is in return position (2.6).
- A mutated copy of a collection element must be stored again; reading
  it afterwards does not count (5.2).

**0.4**

- Task groups can be stored in structs; `os.tasks` for program lifetime
  work (7.1).
- Discarding a `Result` with `let _ =` is an error (2.6).
- Effect arguments of generic types may be omitted (6.2).
- `x is Pattern` (3.5); all compound assignments, tuple fields `t.0`,
  local `const`, and doc comments on fields and variants.

**0.3**

- String interpolation is `${expr}`; raw strings `r#"..."#` may contain
  quotes (1.6).
- `defer` blocks are shielded from cancellation (3.5, 7.2).
- `?` works on `Option` in a function returning an optional (2.6).
- A line starting with `.` continues the previous line (1.3).
- There are three implicit conversions (2.10).

**0.2**

- `return Err(e)` and tail `Err(e)`; the `Never` type (2.1, 2.6).
- `Ok`, `Err`, `Some` and `None`; `result` and `old` are contextual in
  `ensures` only (1.4, 2.5, 2.6).
- Full pattern syntax (3.5).
- Effect variables and effect subsumption (6.2).
- Cancellation is a `Canceled` error from fallible blocking calls (7.2).
- Test blocks get an implicit `os: TestOs` (9.2).
