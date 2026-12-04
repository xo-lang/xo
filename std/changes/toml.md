# std/toml changes

## 2026-12-04: test: Go-reference properties of to_json, encode and strict decode (task #1396)

- Kind: test
- Commit: this commit
- Found by: task #1396 (the std test gaps; goref-gaps.md rank 48, go-toml's DecodeError.Position)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 Unmarshal into an any and json.Marshal of it, Marshal of a value from JSON, and a Decoder with DisallowUnknownFields' StrictMissingError positions
- Test: std/toml_test.xo "std/toml decodes generated TOML as go-toml into an any", "std/toml encodes generated JSON as go-toml's Marshal" and "std/toml's strict decode reports go-toml's unknown field positions": internal/goref/toml answers for generated documents (each value kind, tables, nested tables, arrays of tables, dotted and quoted keys, inline tables, unknown keys, refused text); 5000 cases on each of seeds 1 to 4
- Shipped in: not yet released
- Timing: none

The decode property compares the line of an invalid document: TomlErr
carries the line only, so go-toml's column (DecodeError.Position) is not
observable there, and the reference answer's row is what xo must give. The
strict property compares go-toml's (row, column) pairs through StrictErr,
which carries both. The encode reference converts a JSON number that is an
integer to an int64, as xo's json.Value keeps it: Go's json.Unmarshal into
an any makes every number a float64, and toml.Marshal writes "1.0" for it.

## 2026-11-24: fix: a TOML error names go-toml's line (b83)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b83 (task #871)
- Go reference: go-toml v2.4.3 DecodeError.Position
- Test: std/toml module test "an error names go-toml's line: a key defined twice its key's, the end of the text its last line (b83)", failing before
- Shipped in: not yet released

A key defined twice is reported on the key's line, not the line where
its value ends (a multi-line array or string). An error at the end of a
text that ends with a line break (an array, an inline table or a
multi-line string not closed) names the last line, not the empty line
after it.

## 2026-11-24: perf: a strict decode is linear in the unknown keys (b82)

- Kind: perf
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b82 (task #871)
- Go reference: pelletier/go-toml v2.4.3 Decoder.DisallowUnknownFields (quadratic there too: 8,000 keys 4.5 s)
- Test: std/toml_test.xo "strict: a document of 8,000 unknown keys is decoded in linear time (b82)" (fails before on its 2 s budget); the toml, tomltest and tomlfuzz corpora on arm64 and LLVM
- Timing: the b82 repro, darwin/arm64 user CPU: 8,000 unknown keys 27 s before, 0.00 s after; 32,000 keys 0.02 s

`decode(strict: true)` decoded the whole document once per key its
struct lacks, and found each key's line and context by scanning and
splitting the document again, so 8,000 unknown keys (a 100 KB config)
took 27 s. A table's keys are now probed together in one decode (halved
only when the group changes the value), and the lines are split once.
The errors are unchanged.

## 2026-11-19: feature: TOML 1.1, as go-toml v2.4.3 reads it

- Kind: feature
- Commit: this push
- Found by: task #403's gotests (std/evidence/toml/gotests: go-toml's unmarshaler_test.go tables gave 14 mismatches)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 (unmarshaler_test.go, errors_test.go)
- Test: std/rt TestTomlToJSON and TestTomlErrors; toml module test "TOML 1.1"; the toml-test v1.5.0 TOML 1.1.0 corpus
- Timing: none
- Shipped in: not yet released

Times may leave out the seconds (`07:32` is `07:32:00`, in local times
and date-times too), basic strings take `\e` and `\xHH`, and an inline
table may span lines, hold comments, and end with a comma. These were
errors before (TOML 1.0). Bare keys stay ASCII, as in go-toml.

## 2026-11-19: fix: decode refuses nesting past 10,000 levels on the Go backend

- Kind: fix
- Commit: this push
- Found by: TestStdCorpora/go/tomlfuzz on main after task #352's hostile inputs (1ef3a2398)
- Go reference: encoding/json's scanner (maxNestingDepth 10000)
- Test: std/rt TestTomlDecodeDepth
- Timing: none
- Shipped in: not yet released

decode follows json.decode's rules, so a document nested past 10,000
tables or arrays is a value error ("exceeded max depth"). The native
backends gave it; the Go backend decoded such a document with no limit.

## 2026-11-18: perf: decode skips the JSON text

- Kind: perf
- Commit: this push
- Found by: task #271 (std/evidence/toml/perf.md: decode 1.165 of go-toml's wall on linux/arm64 host 1, 2026-11-15)
- Go reference: github.com/pelletier/go-toml/v2's Unmarshal (decodes from its parse tree, no JSON step)
- Test: toml module test "decode gives what decoding its JSON text gives" (escapes, non-ASCII keys and strings, value errors, nesting past the JSON depth); the module tests
- Timing: Mac, bench/perf/toml decode 400,000 times: 1.06 s to 0.93 s user (3 runs each)
- Shipped in: not yet released

decode wrote the parsed document as JSON text, which the JSON codec then
scanned into its tape (17% of decode). It now writes the tape itself,
as json.from_value does, from the parsed tables, sized once; a document
nested past the codec's depth limit takes the text path, for the same
error.

## 2026-11-17: feature: strict decode (go-toml's DisallowUnknownFields)

- Kind: feature
- Commit: this push
- Found by: task #222 (std Proven; scripts/stdaudit/map.txt go-toml gap rows DisallowUnknownFields and StrictMissingError)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 strict.go, errors.go (StrictMissingError, buildHumanContext), unmarshaler_test.go (ExampleDecoder_DisallowUnknownFields, TestDecoderStrict, TestIssue866)
- Test: std/toml_test.xo "strict:" tests (go-toml's expected texts byte for byte), arm64 and llvm; the Go backend gives the same output (scratch program, both backends)
- Timing: none (`decode` without strict unchanged: spans are kept only when strict)

`toml.decode[T](text, strict: true)` fails with `DecodeErr.Strict(errs)`
when the document has a key or table T has no field for. Each `StrictErr`
holds the line, column, full key, "unknown field" or "missing table", and
go-toml's context text. derive Json names no keys, so a key the decoded
value lacks is probed: replaced by a string, the same decoded value means
T ignores it (a field omitempty leaves out is still known).

## 2026-11-16: feature: encode_with and EncodeOptions (go-toml's Encoder settings)

- Kind: feature
- Commit: this push
- Found by: task #89 (std Proven; scripts/stdaudit/map.txt go-toml gap rows)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 marshaler.go (SetTablesInline, SetArraysMultiline, SetIndentTables, SetIndentSymbol: entryIsTable, writeIndent, appendArray)
- Test: corpus internal/stdtest/testdata/corpus/toml (scripts/stdcorpus/tomloracle: one record under 14 settings, go-toml's text byte for byte, each read back), arm64, llvm and go
- Timing: none (encode's layout unchanged; tomltest 543 and tomlfuzz 2000 cases pass)
- Shipped in: not yet released

## 2026-11-15: feature: `DecodeErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`DecodeErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-02: fix: a date or time with a field out of range is an error

- Kind: fix
- Commit: this commit
- Found by: the toml-test conformance corpus (internal/stdtest/tomlfuzz_test.go, toml-test v1.5.0's TOML 1.0.0 documents): 29 of its invalid documents decoded
- Go reference: time.Parse's range checks (time/format.go: month, day of the month with leap years, hour, minute, second, zone offset)
- Test: internal/stdtest/testdata/corpus/tomltest (543 documents, 179 valid with values, 364 errors) and tomlfuzz (2,000 documents, invariants) on arm64, LLVM and the Go backend; std/rt TestTomlErrors (six new cases); TestTomlFuzz seeds 2 and 3

`2006-13-01`, `2006-01-32`, `1988-02-30`, `2100-02-29`, `24:00:00`,
`00:60:00`, `00:00:61` and an offset of `+25:00` or `+12:61` were taken
as dates and times; each is now `bad value`, as in a local date, a
local time, a local date-time and an offset date-time alike. Both
parsers (std/native/toml.xo and std/rt/toml.go) check the same ranges.

## 2026-10-29: perf: toml.encode writes into one builder

- Kind: perf
- Commit: this commit
- Found by: toml.encode's timing row (1.454x go-toml's Marshal wall)
- Go reference: go-toml v2 marshaler.go, which appends to one []byte
- Test: golden toml_encode (output unchanged, still go-toml's) on arm64, LLVM and the Go backend; bench/perf/toml twincheck
- Timing: bench/perf/toml encode, quiet --ab, 15 rounds, the parent's std as A: wall 0.839 (0.818 to 0.854), instructions 0.892; Xo / Go wall 1.236 (1.22 to 1.26, was 1.454), instructions 1.016

The encoder appended each key and value to a Str, and an escaped string
copied the document so far into a builder of its own; it now writes into
one BytesBuilder, an escaped string's unescaped runs whole.

## 2026-10-29: feature: toml.encode

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey (std-coverage.md gap 16: writing a configuration file)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 marshaler.go (Marshal: encodeTable, encodeArrayTable, writeTableHeader, appendValue, appendFloat, appendString)
- Test: internal/llvm/testdata/golden/toml_encode (a config, every string escape and literal string, quoted keys, None, empty and nested lists, inline tables, floats from 1e-7 to 1.5e300, nested tables and arrays of tables, the errors, a round trip through decode; its gotoml.go.txt is the same cases through go-toml, whose output equals the golden's) on the Go backend, arm64 and LLVM; bench/perf/toml encode twin
- Timing: bench/perf/toml encode (the decode workload's config written 20,000 times), quiet --ab, 15 rounds, Xo / Go (go-toml v2.4.3 Marshal) wall: 1.454 (1.438 to 1.502), instructions 1.147

`toml.encode(v)` writes v as a TOML document in go-toml v2's Marshal
layout, through `json.to_value(v)`; the Go backend (std/rt/toml.go)
writes the same text from the same JSON tree. Differences from Go, all
from going through JSON: a `Time` is a quoted RFC 3339 string, a Float
with no fraction is an integer, a map keeps its JSON key order, and a
None in a list is an error. A json.Value `Trusted` string (raw JSON a
derive passed through) is written as its string. A `TomlErr` with line 0
now displays as `toml: msg`.

## 2026-10-27: perf: the JSON text is sized once; whitespace and bare keys are scanned with a local index

- Kind: perf
- Commit: this commit
- Found by: bench/perf/toml decode at 1.226x Go (measured); its CPU profile (the JSON builder grown from empty, reserve_slow and resize 12%; ws() reading peek() twice and eof() per byte through the parser, 8%)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 unstable/parser.go (whitespace and bare keys scanned by index over the input)
- Test: internal/llvm/testdata/golden/toml_basic (and internal/arm64's); twincheck's checksums agree on none, decode; a 12-document to_json differential (tabs, trailing and whole-line comments, every escape, a control character, quoted and spaced-dot keys, non-ASCII text) equal on the Go backend (std/rt's own toml), arm64 and llvm

The JSON text's builder starts at the TOML text's length and a quarter,
where it grew from empty; ws() and a bare key part scan with a local
index and one byte read a step, stored back once; write_json_string's
check for bytes to escape reads the string's Bytes by index. Reading
every parser byte through Bytes instead of raw.str_byte measured worse
(instructions 1.016) and was left out. Output is unchanged. Quiet --ab,
15 rounds, the parent's std as A: decode wall 0.954 (0.936 to 0.965),
instructions 0.956; against Go (measured, the Go twin as A): 1.126
(1.112 to 1.161), from 1.226.

## 2026-10-27: perf: a key line of one bare key is read with no list of parts

- Kind: perf
- Commit: this commit
- Found by: bench/perf/toml decode at about 1.27x Go after the table change; key() builds a List[Str] for every key line, while most are one bare key
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 unstable/parser.go (a simple key parsed in place)
- Test: internal/llvm/testdata/golden/toml_basic (and internal/arm64's); twincheck's checksums agree on none, decode; an 18-document to_json differential (bare, dotted, spaced-dot, quoted and literal keys, keys that look like numbers and booleans, a key redefined as a table and a table as a key, missing keys and values, tables of 11 keys, inline tables, arrays of tables) equal on the Go backend (std/rt's own toml), arm64 and llvm

A document line whose key is one bare key, not followed by `.`, is read
as one Str and assigned with assign_one; any other key (dotted, quoted,
or a header's) goes through key() as before, as do the errors. Output is
unchanged. Quiet --ab, 15 rounds, the parent's std as A: decode wall
0.937 (0.927 to 0.957), instructions 0.940; Xo / Go about 1.19
(estimate: 1.454 x 0.873 x 0.937), from 1.27.

## 2026-10-27: perf: a small table keeps its values in a list; a value is told by its first byte

- Kind: perf
- Commit: this commit
- Found by: bench/perf/toml decode at 1.45x Go (re-measured on main d088ecee3); its CPU profile (a Map per table, put by the parser and read back key by key by the JSON writer, about 9%; value() probing for `"""`, `'''`, `true` and `false` before looking at the byte, scan.has_at 5.5%)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 unstable/parser.go (parseVal switches on the first byte)
- Test: internal/llvm/testdata/golden/toml_basic (and internal/arm64's); twincheck bench/perf/toml; a 16-document to_json differential (tables of 9 to 11 keys, a key redefined in small and large tables and inline tables, dotted keys through a large table, arrays of tables under one, true, false and words that start like them) equal on the Go backend (std/rt's own toml), arm64 and llvm, and to the parent's std

A table's values are a list beside its keys, searched by key while the
table has at most 8 keys, with a Map from key to position built past
that; the JSON writer walks the two lists in order, where it read each
key back from the Map. value() switches on the value's first byte and
looks for the three-quote forms, `true` and `false` only after the byte
that starts them. Output is unchanged. Quiet --ab, 15 rounds, the
parent's std as A: decode wall 0.873 (0.863 to 0.893), instructions
0.889; Xo / Go about 1.27 (estimate: 1.454 x 0.873), from 1.454. The way
to Go's time is decoding straight from the parsed tree, with no JSON
text between; derive Json reads only text, so that is a compiler change
(the audit's note).

## 2026-10-27: perf: toml's parser looks a key up once and keeps plain integers as written

- Kind: perf
- Commit: this commit
- Found by: bench/perf/toml decode CPU profile after the JSON writer change (the parser 48%)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 unstable/parser.go (a decimal integer token is checked in place)
- Test: internal/llvm/testdata/golden/toml_basic (and internal/arm64's); TestGenGoldensNative/formats_toml; twincheck bench/perf/toml; a 20-document to_json differential (integers in every base, -0, 18 and 19 digits, the least Int, leading zeros, booleans, dates, multi-line strings, nine errors) equal on go, arm64 and llvm

A new key is added with one map lookup (its callers have already found it
absent), a value's leading `"""`, `'''`, `true` or `false` is matched in
place instead of through a view of the rest of the document, a decimal
integer of up to 18 digits is its own JSON text, and decode hands the JSON
bytes to the decoder without making a Str of them. Quiet --ab, 15 rounds,
the parent's std as A: decode wall 0.942 (0.921 to 0.955), instructions
0.94.

## 2026-10-27: perf: toml writes its JSON in one buffer and copies plain strings whole

- Kind: perf
- Commit: this commit
- Found by: bench/perf/toml decode at 2.23x go-toml; its CPU profile (the JSON writer 28%, the parser 48%)
- Go reference: github.com/pelletier/go-toml/v2 v2.4.3 unstable/parser.go parseBasicString (a string with no escape is a slice of the input)
- Test: internal/llvm/testdata/golden/toml_basic (and internal/arm64's); TestGenGoldensNative/formats_toml; twincheck bench/perf/toml; a 14-document to_json differential (escapes, quoted keys, inline tables, arrays of tables, nine error messages) equal on go, arm64 and llvm

The JSON text decode builds is written into one BytesBuilder (it built a
list of parts per table and array and joined them); a string with nothing
to escape is written whole, a basic string with no escape or control byte
is a slice of the document, and the dotted key a duplicate-key error
names is joined only when there is an error. Quiet --ab, 15 rounds, the
parent's std as A: decode wall 0.709 (0.703 to 0.714), instructions 0.745.
