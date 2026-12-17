# std/cbor changes

## 2026-12-16: feature: DiagOptions, embedded CBOR, sequences, float width suffixes, duplicate map key and struct field error texts (task #2363, decision #931)

- Kind: feature (task #2363, decision #931)
- Commit: this commit
- Go reference: fxamacker/cbor v2.9.0 DiagOptions (diagnose_test.go TestDiagnoseByteString, TestDiagnoseTextString, TestDiagnoseFloatingPointNumber, TestDiagnoseCBORSequences), DupMapKeyError.Error (decode_test.go), UnmarshalTypeError.StructFieldName
- Change: `DiagOptions` with `diagnose_with` and `Value.diagnostic_opts`: `byte_string_text` writes valid UTF-8 byte strings as `'hello'` with quotes and backslashes escaped; `byte_string_hex_whitespace` separates hex pairs (`h'48 65'`); `byte_string_embedded_cbor` writes valid CBOR byte strings as `<<1, 2>>`; `cbor_sequence` reads a CBOR sequence as `1.5, "IETF", h'01...'`; `float_precision_indicator` adds `_1`, `_2` or `_3` to finite half, single and double floats. A repeated map key error names the key (Go's `%#v` text) and 0-based map element index; a `derive Cbor` field type error names the struct field (`cannot unmarshal KIND into Go struct field STRUCT.FIELD of type T`). `diagnose` and `diagnostic_with` are unchanged.
- Test: std/cbor_test.xo "diagnose_with: byte string options, embedded CBOR, sequences and float widths (fxamacker diagnose_test.go)", "a duplicate map key's error names the key and its map element index (DupMapKeyError)", "a struct field's type error names the struct field (UnmarshalTypeError.StructFieldName)"
- Shipped in: not yet released

## 2026-12-08: test: the 51 cite-only tests are named in the corpus header (task #1778)

- Kind: test
- Commit: this commit
- Why: gotestparity counts a test named anywhere in std's or the Go
  reference corpora's _test.xo files; the 51 reasons lived only in
  notes/ds-1/1679-missing-split.md, which it does not read.
- What: scripts/cborgotests now writes a "Cite only, with reasons"
  block into the generated header of
  internal/stdtest/testdata/corpus/cborgotests/cborgotests_test.xo,
  one line per test naming the Go API, mode or type std/cbor does not
  have. Regenerated with go run ./scripts/cborgotests -write.
- Result: gotestparity -module cbor reports 333 of 333 named, 0 missing
  (was 282 of 333). The corpus still passes (3201 cases).

## 2026-12-07: test: the parity corpus reads every test file's tables, fixtures and encode-side values (task #1679, batch 3)

- Kind: test
- Commit: this commit
- Found by: task #1679 (Go unit-test parity: after batch 2 gotestparity had 151 of 278 std/cbor tests unnamed, 664 cases)
- Go reference: fxamacker/cbor/v2 v2.9.0's diagnose_test.go, valid_test.go, decode_test.go, simplevalue_test.go, bytestring_test.go, tag_test.go, stream_test.go and encode_test.go, through internal/goref/cbor's ten kinds
- Test: internal/stdtest/testdata/corpus/cborgotests, regenerated: 3,131 cases and 271 Go test names cited, passing on arm64 and LLVM (and the Go backend through TestStdCorpora); gotestparity now reports 271 of 333 tests named (62 missing, 319 cases)
- Shipped in: not yet released
- Timing: none

The generator now reads every []byte field of the eight test files, including
module-level tables (unmarshalFloatTests and the other named var tables) and
hex-decoded locals the rows name indirectly, and credits an item to every Go
test that holds it. Six answer kinds join diag, wf, canon and prefix: time
(to_time of the test's tag 0/1 items), big (to_big of its bignum items),
depth (decode at max_depth 4, 10 and 32, TestDepthError), nobig
(decode_with reject_bignum, TestBignumTagMode), bigenc (from_big of the
decimal values in TestMarshalPosBigInt and TestMarshalNegBigInt) and timeenc
(from_time_as of the four times in TestEncodeTime and TestEncodeTimeWithTag).
The corpus also builds TestUnmarshalTagNum55799's self-described-tag items
and TestDiagnoseEmptyData's empty input, which no table holds. No std/cbor
behaviour changed. The tests left unnamed fall in families with no std/cbor
function: the Go tag registry, Go decoder modes, Go marshaler interfaces, io
interfaces, and the derive/struct and large-value encodes whose input is a
Go value (the split is in ~/xo-lead/notes/ds-1/1679-missing-split.md). A
Go interface decode cannot hold a tag, undefined, an indefinite length or a
repeated map key as std's Value does, so canon and prefix cases over those
items are left out and counted in the header; Go's TimeUnixMicro always
writes a 64-bit double where std's encode writes the shortest float, so
those rows are left out too.

## 2026-12-07: test: the corpus cites every Go test that shares an item, and simple values (task #1679, batch 2)

- Kind: test
- Commit: this commit
- Found by: task #1679 (Go unit-test parity: after batch 1 gotestparity had 180 of 265 std/cbor tests unnamed, 728 cases)
- Go reference: fxamacker/cbor/v2 v2.9.0's simplevalue_test.go (its 256 loop-built heads) and, through shared items, the tests of diagnose_test.go, valid_test.go and decode_test.go whose fixtures reuse an item, through internal/goref/cbor's diag, wf, canon and prefix kinds
- Test: internal/stdtest/testdata/corpus/cborgotests, regenerated: 1912 cases and 127 Go test names cited, passing on arm64, LLVM and the Go backend (TestStdCorpora); gotestparity now reports 127 of 278 tests named (151 missing, 664 cases)
- Shipped in: not yet released
- Timing: none

An item now carries every Go test that holds it, not just the first one
seen, and a row prints one // go: citation per test. This names 105 more
tests (34 of them only through a fixture an earlier test also holds) at no
extra cases. simplevalue_test.go's tests build their items in loops (0..23,
the reserved 24..31 and 32..255), so the generator adds those 256 heads
itself, cited to TestUnmarshalSimpleValue and TestMarshalSimpleValue; the
corpus checks their notation, well-formedness and canonical encoding.
CG_TABLE grows from 346 to 592 items.

## 2026-12-07: test: fxamacker's test tables as an exact-answer corpus (task #1679)

- Kind: test
- Commit: this commit
- Found by: task #1679 (Go unit-test parity: gotestparity had 236 of 256 std/cbor tests unnamed, 949 cases)
- Go reference: fxamacker/cbor/v2 v2.9.0's diagnose_test.go, valid_test.go and decode_test.go Test* functions, and decode_test.go's unmarshalTests and invalidCBORUnmarshalTests and encode_test.go's marshalTests, through internal/goref/cbor's diag, wf, canon and prefix kinds
- Test: internal/stdtest/testdata/corpus/cborgotests, generated by scripts/cborgotests: 940 cases and 85 Go test names cited, passing on arm64, LLVM and the Go backend (TestStdCorpora); gotestparity now reports 85 of 265 tests named (180 missing, 728 cases)
- Shipped in: not yet released
- Timing: none

scripts/cborgotests now also reads every []byte field of the Go tests'
tables (diagnose_test.go's cbor, valid_test.go's and decode_test.go's data)
and asks internal/goref/cbor for four exact answers per item: Diagnose's
notation, Wellformed's verdict, the RFC 8949 4.2.1 encoding of the
interface decode, and UnmarshalFirst's encoding with the bytes it took.
std/cbor must give each answer exactly on all three backends, which cites
68 Go test names (65 of them uncounted before; nine are internal-API tests
the tool only counts once cited, such as the repeated-key and map-key
ones). The CG_TABLE property's pool grows from 184 to 346 items from the
same tables.

Two comparisons are deliberately looser, with the reasons in the generated
header. A refusal is compared as an error, not by class: fxamacker's
SyntaxError, SemanticError and limits do not map one-to-one onto std's
syntax, invalid, limit and truncated (a tag 2 over a non-byte string is
Type in std, SemanticError in Go, and a claimed length past the data is
truncated in std, invalid or limit in Go). And canon and prefix are left
out for the 444 cases over an item the Go interface decode cannot hold as
the bytes are (a tag, undefined, an indefinite length, a repeated or
unhashable map key); diag and wf still read those, and the fuzz corpus
checks their decode and encode. No std answer changed: the corpus found no
mismatch after those two rules. A negative control (every answer with a
byte appended) fails it, and the fuzz property against goref passes on
seeds 1 to 4.

## 2026-12-06: test: fxamacker's own test tables in the Go-reference property (task #1621)

- Kind: test
- Commit: this commit
- Found by: task #1621 (Go unit-test parity, the gotestparity gap list)
- Go reference: fxamacker/cbor/v2 v2.9.0's decode_test.go unmarshalTests and invalidCBORUnmarshalTests, and encode_test.go marshalTests (their encoded data), through internal/goref/cbor
- Test: std/cbor_test.xo's "std/cbor reads, checks and re-encodes items as fxamacker/cbor", drawing from CG_TABLE (184 items): `xo test --std-module=std/cbor --fuzz --ref --cases=2000` seeds 1 to 4 and 6000 on seed 1 pass
- Shipped in: not yet released
- Timing: none

scripts/cborgotests reads the module's test tables and writes the
CG_TABLE block of std/cbor_test.xo (between generated markers), so the
property that checks std's well-formedness, decode, duplicate-key and
deterministic re-encoding claims against fxamacker now draws from
fxamacker's own data, including its invalid items. Each item carries the
Go test that holds it (13 tests cited). A negative control (the reference
answering a prefixed verdict) failed the property as it should.

## 2026-12-04: fix: decode errors carry fxamacker's texts

- Kind: fix
- Commit: this commit
- Found by: porting RFC 8949 Appendix A and fxamacker's Diagnose and Wellformed rows to the native tests (task #1320)
- Go reference: fxamacker/cbor v2.9.0 (Diagnose, Wellformed, Unmarshal)
- Test: std/native/cbor_test.xo "fxamacker's Diagnose and Wellformed on simple values, tags, indefinite lengths and floats", failing before; the std/cbor module tests pass
- Shipped in: not yet released

Four decode errors now read as fxamacker's: `invalid simple value N for
type primitives` (was `invalid simple value N`), `unexpected "break" code`
(was `unexpected break`, and `unexpected break in a map`), `wrong element
type KIND for indefinite-length KIND` and `indefinite-length KIND chunk is
not definite-length` (were `wrong chunk type M in an indefinite length
string of type N` and `indefinite length chunk in an indefinite length
string`), and `invalid UTF-8 string` (was `invalid UTF-8 in text string`).

## 2026-11-24: fix: decode_with, to_big and to_time give fxamacker's answers (b84)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b84 (task #871)
- Go reference: fxamacker/cbor v2.9.0 (DecOptions TagsForbidden and IndefLengthForbidden, Unmarshal into big.Int and time.Time)
- Test: std/cbor module test "fxamacker's answers on refused items, self-described tags and to_time's errors (b84)", failing before; the cbor corpora and the property test against fxamacker pass
- Shipped in: not yet released

`decode_with` refuses a tag or an indefinite length its options forbid
when the data is cut short after it, in data order, where it said
`unexpected EOF`. `to_big` and `to_time` skip self-described CBOR tags
(55799). `to_time` truncates a float's fraction to the nanosecond, as
Go's math.Modf conversion does, where it rounded; its errors carry Go's
texts: the time.Parse reason, `primitives` for a simple value or a bool,
`positive integer` or `negative integer`, and `(N overflows Go's int64)`
for an integer past int64.

## 2026-11-19: feature: diagnose, the notation of the bytes

- Kind: feature
- Commit: this push
- Found by: stdproven gotests (decision 0720, task #403): fxamacker's TestDiagnosticNotationExamples, TestDiagnoseByteString and TestDiagnoseTextString write indefinite lengths with their marks (`[_ 1]`, `(_ h'01', h'02')`, `''_`), which `Value.diagnostic` cannot (the Value holds the definite item), and TestDiagnoseTag refuses tags 2 and 3 over a non byte string
- Go reference: fxamacker/cbor v2.9.0 diagnose.go (Diagnose with the default DiagOptions)
- Test: std/cbor_test.xo "TestDiagnose: indefinite lengths keep their marks, bignum tags need bytes"; std/evidence/cbor/gotests (289 cases over 8 fxamacker tables, 0 mismatches)
- Timing: none (a walk of the bytes after decode)


## 2026-11-16: fix: a tagged NaN map key is not a duplicate

- Kind: fix
- Commit: this push
- Found by: stdproven fuzz cbor (TestCborFuzz seed 139, task #27): `decode(reject_dup_keys: true)` refused a map with two `22(NaN)` keys after 685,000 cases agreed with fxamacker
- Go reference: fxamacker/cbor v2.9.0 decode.go (DupMapKeyEnforcedAPF keys a Go map, where a key holding NaN never equals another)
- Test: std/native/cbor_test.xo "duplicate keys: a NaN key, bare or tagged, is never a duplicate" (failed before, passes after); fuzz seed 139 passes
- Timing: none (one match per key on the duplicate check)

A NaN key was exempt from the duplicate key check only bare; under tags (`22(NaN)`, `22(23(NaN))`) two of them were
refused. Now a key that is NaN through any tags is never a duplicate, as in fxamacker; other tagged keys still are.

## 2026-11-16: feature: derive Cbor(tag: N, tag_rule: R), fxamacker's TagSet for a derived type

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): stdaudit's 11 TagSet rows (TagSet, NewTagSet, TagOptions, the WithTags and WithSharedTags modes, WrongTagError) were gaps; decision 0665 (Accepted)
- Go reference: fxamacker/cbor v2.9.0 tag.go (TagSet.Add, TagOptions, WrongTagError) and decode.go parseToValue (self-described tags dropped, built in tags checked, then validRegisteredTagNums)
- Test: golden cbor_derive_tag (go, arm64, LLVM): its output is that of a Go program with fxamacker v2.9.0 and the same TagSet (a struct, an enum, the largest tag number, nested, untagged, wrong, doubled, self-described and tag-0 inputs, the three DecTag modes); test/errorcheck/cbor_tag (XO0422, XO0413)
- Timing: none (an untagged type's code is unchanged)

`derive Cbor(tag: 18)` writes the type as tag 18 around its value
wherever it appears and checks it on decode; `tag_rule: required` refuses
it untagged and `ignored` skips tags. Messages are fxamacker's, with the
Xo type name in place of Go's `main.T`.

## 2026-11-16: perf: typed decode reads untagged values in place

- Kind: perf
- Commit: this push
- Found by: task #87 (std/evidence/cbor/perf.md, udecode 1.171 of Go on host 1), XO_PROF=cpu on bench/perf/cbor udecode: dup and drop of cbor.Value 30%, untag 14%
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 decode.go (parseToValue reads a struct field straight from the wire)
- Test: std/cbor_test.xo (typed readers: untagged and self-described values alike, mismatches still reported); bench/perf/cbor on the Mac: udecode instructions 275M to 221M (0.80), decode and umarshal unchanged
- Shipped in: not yet released

The readers `unmarshal` uses for a field of a type that derives Cbor (Str, Int, Float, Bool, Bytes, a List, a Map) answer the variant they want before looking for tags; a value with no tag no longer takes a copy of itself per field. Results unchanged.

## 2026-11-15: feature: cbor.Raw (RawMessage); fix: the reserved additional information error names the type

- Kind: feature, fix
- Commit: this push
- Found by: the stdaudit gaps of fxamacker/cbor (decision 0655): RawMessage, MarshalCBOR, UnmarshalCBOR (0527 accepted `cbor.Raw`, not built until now); porting TestMarshalRawMessageContainingMalformedCBORData showed the decoder's `for major type 0`
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 stream.go (RawMessage), valid.go (the additional information error) (MIT)
- Test: internal/llvm/testdata/golden/cbor_raw (TestRawMessage, TestMarshalRawMessageValue, the malformed data errors; arm64, LLVM); std/cbor_test.xo: decode_test.go's reserved additional information cases (failed before)
- Shipped in: not yet released
- Timing: none

A `derive Cbor` field of type `cbor.Raw` keeps its item's bytes; `marshal`
writes them back as they are (empty as null), refusing bytes that are not
one well formed item with Go's `error calling MarshalCBOR for type
cbor.RawMessage: ...`. The bytes are the preferred serialization of the
item, where Go keeps the input's own. `decode` now says `invalid additional
information 31 for type positive integer`, as Go does, not `for major type 0`.

## 2026-11-15: fix: the typed decoder's error for a built in tag with the wrong content

- Kind: fix
- Commit: this push
- Found by: mapping fxamacker's InadmissibleTagContentTypeError in the stdaudit gaps (decision 0655)
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 common.go (validBuiltinTag) (MIT)
- Test: std/cbor_test.xo: tags 0, 1, 2 and 3 over the wrong content through the generated decoder's helper (failed before: `cbor: cbor: invalid content of tag 0`)
- Shipped in: not yet released
- Timing: none

`unmarshal` of a Time or Int field holding tag 0 over a number, tag 1
over text, or tag 2 or 3 over anything but a byte string now fails with
fxamacker's text (`cbor: tag number 0 must be followed by text string,
got positive integer`) instead of `cbor: cbor: invalid content of tag 0`.

## 2026-11-15: feature: time formats (from_time_as, Value.to_time)

- Kind: feature
- Commit: this push
- Found by: the stdaudit gaps of fxamacker/cbor (decision 0655): TimeRFC3339, TimeRFC3339Nano, TimeTagToAnyMode, ByteStringToTimeMode, DecTagMode, EncTagMode
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 encode.go (encodeTime), decode.go (parseToTime) (MIT)
- Test: std/cbor_test.xo: RFC 8949 Appendix A's tag 0 and tag 1 times, each TimeMode, each DecTagMode, byte strings allowed and refused, Go's error texts
- Shipped in: not yet released
- Timing: none

`from_time_as(t, format, tag)` writes a Time as epoch seconds (integer,
microsecond float or dynamic) or RFC 3339 text, optionally under tag 0 or
1. `Value.to_time(rule, bytes)` reads one back with fxamacker's tag rules
and, when asked, from a byte string of RFC 3339 text.

## 2026-11-15: feature: big integers (from_big, to_big, reject_bignum)

- Kind: feature
- Commit: this push
- Found by: the stdaudit gaps of fxamacker/cbor (decision 0655): BigIntConvertMode, BigIntDecMode, BignumTagMode, IntDecConvertSignedOrBigInt
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 encode.go (encodeBigInt), decode.go and valid.go (bignum tags) (MIT)
- Test: std/cbor_test.xo: 0, 1, -1 and the 64 bit edges both ways in each convert mode, Reject's error, reject_bignum's error and another tag passing
- Shipped in: not yet released
- Timing: none

`from_big(n)` writes a std/big integer as fxamacker writes a big.Int
(major type 0 or 1 when it fits, else tag 2 or 3; `BigConvert.None`
always tags). `to_big` reads any integer or bignum back.
`DecodeOptions.reject_bignum` refuses tags 2 and 3.

## 2026-11-15: feature: encode_sorted, the stream Encoder and diagnostic_with

- Kind: feature
- Commit: this push
- Found by: the stdaudit gaps of fxamacker/cbor (decision 0655): SortLengthFirst, SortCanonical, SortCTAP2, CanonicalEncOptions, CTAP2EncOptions, Encoder.StartIndefinite*, EndIndefinite, ByteStringEncoding
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 encode.go (SortMode), stream.go (Encoder), diagnose.go (ByteStringEncoding) (MIT)
- Test: std/cbor_test.xo: TestMapSort's mixed keys in both orders, the TestIndefinite* encodings and errors, diagnose_test.go's byte string encodings (ported, THIRD_PARTY_NOTICES 12)
- Shipped in: not yet released
- Timing: none

`encode_sorted(v, KeyOrder.LengthFirst)` writes RFC 7049's Canonical
CBOR map order (shorter encoded keys first). `encoder()` gives a stream
writer whose `start_indefinite` and `end_indefinite` write indefinite
length strings, arrays and maps, checking string chunks and breaks as Go
does. `diagnostic_with(DiagBytes.Base64)` and the others write byte
strings as RFC 8610's b32, h32 and b64 forms.

## 2026-11-15: feature: decode_with and DecodeOptions (fxamacker's DecOptions limits and refusals)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): MaxArrayElements, MaxMapPairs, IndefLengthForbidden, TagsForbidden, NaNDecodeForbidden, InfDecodeForbidden, SimpleValueRegistry and their errors
- Go reference: github.com/fxamacker/cbor/v2 v2.9.0 valid.go and decode.go (MIT)
- Test: internal/stdtest/testdata/corpus/cbor (scripts/stdcorpus cbor): 44 inputs under 8 option sets (each option alone and all together) against fxamacker's DecMode through internal/stdtest/cborref opts, the error texts compared (arm64, LLVM, Go)
- Timing: none

`cbor.decode_with(data, opts)` bounds array and map counts and refuses
indefinite lengths, tags, NaN, infinity or chosen simple values. The
defaults are `decode`'s. Where fxamacker's well formed pass finds a refused
item after an earlier UTF-8 or simple value error, std/cbor reports the
first in data order.

## 2026-11-15: feature: `CborErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`CborErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-07: perf: marshal of a derived type writes its encoding directly, without a Value tree

- Kind: perf
- Commit: this push
- Found by: the Xo-vs-Go survey (bench/results/xo-vs-go-survey-2026-11-07.md row 2, cbor/umarshal); decision 0559
- Go reference: github.com/fxamacker/cbor/v2's struct encoder (a field list per type, one buffer)
- Test: the cbor corpora on go, arm64 and llvm (both modes); the goldens cbor_case, cbor_enum and the new cbor_direct (keyasint, omitempty, toarray, Option, List, Map, nested, Time, Duration, enum fields; main's bytes before this change) on arm64, LLVM, Go and wasm
- Timing: bench/perf/cbor on linux/arm64 host 1, ab-host 064a0f08f against the prototype f875ed5fc (7 rounds): umarshal 0.46 (0.445 to 0.468, n=6; 6.107 to 2.809 ms, Go's survey row 4.3 ms), canon 0.982 (control, the tree encoder); __text of bench/perf/cbor 433,196 to 427,988 bytes (darwin/arm64)
- Shipped in: not yet released

`derive Cbor` generates `cbor_put__T`, which writes a struct's map (or toarray array) into the output with
its keys as constant bytes, both field orders computed at derive time, and omitted fields counted before the
head; `marshal` calls it instead of building and encoding a `cbor.Value` tree. Enum and `cbor.Value` fields
still go through the tree encoder (`put_value`). Output byte identical in both modes. One difference: the
tree encoder's depth limit no longer applies to marshal of a derived value (only a recursive type nests that
deep). New std/cbor helpers for the generated code: `put_head`, `put_int`, `put_float`, `put_text`,
`put_bytes`, `put_value`, `det_keys`.

## 2026-11-03: feature: std/cbor, RFC 8949 encode, decode, diagnostic notation and the JSON bridge

- Kind: feature
- Commit: this commit
- Found by: roadmap priority 1 (Xo Lead), decision 0468
- Go reference: none in Go's standard library; github.com/fxamacker/cbor/v2 (MIT) is the differential oracle
- Test: testdata/corpus/cbor (RFC 8949 Appendix A, malformed and edge inputs, changed copies, API tests), testdata/corpus/cborfuzz (1,500 seeded inputs from a byte level builder), `TestCborFuzz` (fresh seeds), bench/perf/cbor (twincheck)

New module. `cbor.decode`, `cbor.encode` (preferred and deterministic), `cbor.diagnostic`,
`cbor.to_json` and `cbor.from_json` over one `Value` tree. 12,000 fresh fuzz cases (four seeds)
agree with the oracle on arm64 and LLVM.

## 2026-11-05: feature: derive Cbor, cbor.marshal, cbor.unmarshal and cbor.unmarshal_prefix

- Kind: feature
- Commit: this commit
- Found by: roadmap (Xo Lead), decision 0527
- Go reference: github.com/fxamacker/cbor/v2 Marshal and Unmarshal (MIT), the differential oracle
- Test: testdata/corpus/cbor (2,000 typed cases against internal/stdtest/cborref `typed`, `typed2` and `typed3`)

Typed CBOR through a derive: `marshal[T]`, `unmarshal[T]`, `unmarshal_prefix[T]` for a struct that derives
Cbor. BREAKING: new `CborErr.Type(msg)` variant (an exhaustive `match` on `CborErr` needs the arm). New public
helpers used by the generated code: `Unm`, `unm_new`, `to_str` and the other `to_*` readers, `from_time`,
`from_duration`, `items`, `pairs`, `key_text`, `key_int`, `unknown_key`, `sorted_keys`.

## 2026-11-06: feature: derive Cbor(case:)

- Kind: feature
- Commit: this commit
- Found by: decision 0527 follow-up (Xo Lang 3)
- Go reference: none (fxamacker/cbor has no key case rule; Xo's own, as `derive Json(case:)`)
- Test: golden cbor_case (camel and kebab, a field's `as` wins, strict decode by the converted keys)

`derive Cbor(case: snake | camel | pascal | kebab)` converts every field without its own `cbor` or `as`
string, by the same rule as `derive Json` (decision 0277). An unknown case is `XO0413`.

## 2026-11-06: feature: derive Cbor on enums

- Kind: feature
- Commit: this commit
- Found by: decision 0527 follow-up (Xo Lang 3)
- Go reference: none (fxamacker/cbor has no sum types; Xo's own form, as `derive Json` writes an enum)
- Test: golden cbor_enum (round trips, a hand built map, an unknown variant, an enum in a struct and a List)

A plain enum without type parameters can `derive Cbor`: a unit variant is the text of its name, a variant with fields a one
entry map from its name to a map of its fields (a lone unnamed `from` field is the value itself). An unknown variant or a map
that is not one entry is `CborErr.Type`. New `cbor.bad_variant` helper for the generated code.

## 2026-11-06: feature: derive Cbor(case:) on enums

- Kind: feature
- Commit: this commit
- Found by: decision 0527 follow-up (Xo Lang 3)
- Go reference: none (Xo's own, as `derive Json(case:)` on an enum)
- Test: golden cbor_enum (`Mode` with `case: snake`)

On an enum, `derive Cbor(case: snake | camel | pascal | kebab)` converts the variant names on the wire (`FastPath` is
`fast_path` under snake); a variant's `as "name"` wins.

## 2026-11-06: perf: the diagnostic float digits are stripped by bytes

- Kind: perf
- Commit: this commit
- Found by: `xo vet --cost --cost-std` (XO0913, TestVetCostStd) after decision 0460
- Go reference: none
- Test: testdata/corpus/cbor, testdata/corpus/cborfuzz, cmd/xo TestVetCostStd

`diag_float` stripped the leading and trailing zeros of the digit text with a Str slice per step; it now walks the bytes and
slices once. No output change (cbor corpus 16 and cborfuzz 1,500 pass).

## 2026-11-07: perf: deterministic map order without encoding the keys

- Kind: perf
- Commit: this commit
- Found by: the Xo-vs-Go survey (bench/results/xo-vs-go-survey-2026-11-07.md row 2: cbor/umarshal 3.49x Go; the key sort and the per-key builders)
- Go reference: github.com/fxamacker/cbor/v2's deterministic (core) sort: it orders a struct's fields once by their encoded keys
- Test: testdata/corpus/cbor and cborfuzz on go, arm64 and llvm; TestCborFuzz (2,000 cases against the oracle, arm64 and llvm); the bench program's marshal and canon output, a 40-key mixed map and a Map field byte identical to main's
- Timing: bench/perf/cbor on linux/arm64 host 1, --ab against main (7 rounds, n=6): umarshal 0.442 (0.433 to 0.45; 14.12 to 6.24 ms; the survey's Go is 4.3 ms), canon 0.353 (0.346 to 0.36)

A deterministic map whose keys are all text strings or unsigned integers (every derived struct's) is ordered
by comparing the keys themselves: an integer before text, integers by value, text by length and then bytes,
which is the bytewise order of their encodings (RFC 8949 4.2.1). Keys already in order are written as they
come, and up to 16 keys are sorted by insertion. Other maps (byte string, negative, float or nested keys, or
more than 16 unsorted keys) keep the sort by encoded key. No package-level cache: the order is decided per
call, as fxamacker caches per type.

## 2026-12-08: test: the large-value encodes' heads (task #1679, batch 4)

- Kind: test
- Commit: this commit
- Found by: task #1679 (Go unit-test parity: after batch 3 gotestparity had 274 of 333 std/cbor tests named, 59 missing, 263 cases)
- Test: internal/stdtest/testdata/corpus/cborgotests, regenerated: 3,194 cases passing on arm64 and LLVM; gotestparity now reports 279 of 333 tests named (54 missing, 198 cases)

A `large` kind builds the value Go's large-value tests walk and answers the
first bytes of its encoding, its head only: the five tests exist to check the
head at every length boundary (0, 1, 2, 22, 23, 24, 254, 255, 256, 65534,
65535, 65536, 131072). The head's width follows the additional information
(1, 2, 3, 5 or 9 bytes), so a map's answer does not depend on Go's iteration
order. Go's 10,000,000 length is left out: the answer is the head, and a
ten-million item Value is not worth building to read nine bytes. Covered:
TestMarshalLargeByteString, TestMarshalLargeTextString, TestMarshalLargeArray,
TestMarshalLargeMap, TestMarshalLargeMapCanonical. No std/cbor change needed.

## 2026-12-08: test: the derived-struct marshal rows and a decode kind (task #1679, batch 5)

- Kind: test
- Commit: this commit
- Found by: task #1679 (Go unit-test parity: after batch 4 gotestparity had 279 of 333 std/cbor tests named, 54 missing, 198 cases)
- Test: internal/stdtest/testdata/corpus/cborgotests, regenerated: 3,201 cases passing on arm64 and LLVM; gotestparity now reports 282 of 333 tests named (51 missing, 189 cases)

Two kinds join the corpus. `derive` marshals hand-written Xo structs
mirroring fxamacker's TestMarshalStruct and TestMarshalStructVariableLength
(Go's field names in cbor strings, since Xo fields are snake_case) and
compares the bytes with Go's under the same RFC 8949 4.2.1 order; the
omitempty and 23-of-24 and 24-of-24 rows cover the map-length boundary.
`decode` answers whether std's decode accepts an item, for
TestUnmarshalIntoMapError's two maps with a value it must refuse.

The rest of the split's port list moved to cite-only after reading each
test: SortCanonical is RFC 7049 length-first order (std's marshal is
bytewise only), a bad keyasint tag is a compile-time derive error,
TestStructToArrayError asserts Go type names in its error texts, std has no
RawTag, and the last two rows are Go-only EncOptions modes and Go types
(chan, func, complex). The note with all 51 is
~/xo-lead/notes/ds-1/1679-missing-split.md.
