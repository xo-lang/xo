# std/cbor changes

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
