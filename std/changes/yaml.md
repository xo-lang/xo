# std/yaml changes

## 2026-12-08: test: the rest of yaml.v3's tests run or are cited (task #1752)

- Kind: test
- Commit: this push
- Found by: task #1752 (gotestparity: 9 of 39 named, 30 missing, 34 cases)
- Go reference: gopkg.in/yaml.v3 v3.0.1's node_test.go (nodeTests through Unmarshal into a Node and Encode with indent 2, the zero Node), decode_test.go (the syntax error texts, a full timestamp into a time.Civil field, an int into a Duration, KnownFields strict, .NaN into a Float, a null into Int fields) and encode_test.go (two documents behind ---), through internal/goref/yamlrest
- Test: internal/stdtest/testdata/corpus/yamlrestgotests, 62 cases passing on arm64 and LLVM; gotestparity now reports 39 of 39 tests named: 9 ported as running rows (62 cases), 21 cited with reasons. The cited tests need a custom Marshaler or Unmarshaler interface, Node.Encode/Decode of Go values, decode into any or into a preset value, a writer, or use Go's inline fields in the marshalTests table; the corpus header names each
- Timing: none
- Shipped in: not yet released

## 2026-12-05: fix: an empty document is a Document with no content, as yaml.v3's zero Node; encode_node writes it as null (task #1550)

- Kind: fix
- Commit: this push
- Found by: task #1549's rerun of every module's stdproven gotests: unmarshalTests[0] ("") gave a null scalar child under the Document, which yaml.v3's Unmarshal does not make (bug #1481's fix, aa57895fd1)
- Go reference: gopkg.in/yaml.v3 v3.0.1 Unmarshal("", &Node) (a zero Node, no content) and Marshal of it ("null\n")
- Test: std/yaml_test.xo "an empty or comment-only document is a null node that encodes as null" (content 0, encode "null\n") and "a Document node inside a Document ends the emitter with yaml.v3's error" ("but got document start"); `stdproven gotests -check yaml` has 1 mismatch at the base on each backend and 0 after (532 cases); the yaml Go-reference properties pass 2000 cases on seeds 1 to 4
- Shipped in: not yet released

parse of an empty, whitespace-only or comment-only text gives a Document
with no content, as yaml.v3's zero Node has none, and encode_node writes a
Document with no content as "null\n", as yaml.v3's Marshal of that node
does. A hand built empty Document is the same value, so it is null too,
where yaml.v3's Marshal of an explicit DocumentNode with no content is the
emitter's "document end" error: std/yaml has no zero node kind. The
gotests adapter's reenc now marshals the node Unmarshal left (it marshalled
a DocumentNode in its place), and the json adapter gives Go's own text for
a text ending inside a literal (it kept the text Xo gave before #1355).

## 2026-12-05: test: a typed decode property in std/testing_test.xo (task #1495)

- Kind: test
- Commit: this push
- Found by: task #1495 (decision 0764 stage F: the Go harnesses a property can cover)
- Go reference: gopkg.in/yaml.v3 v3.0.1 Unmarshal into a struct with one field of every kind (string, int, float, bool, slice, map, nested struct), strict and not; internal/goref/yaml's typed kind answers the fields or yaml.v3's error text
- Test: std/testing_test.xo "std/yaml's typed decode is yaml.v3's (task #1495)": 5000 cases on each of seeds 1 to 4 pass; `--std-module=testing --fuzz --ref --run="std/yaml's typed"`

A struct deriving Yaml cannot be declared in std/yaml_test.xo (XO0604),
and std/yaml's own test file imports std/testing for its two properties
(whose parse and to_json are not public), so compiler/xo/stdprops.xo
cannot map yaml to the holder (the two test files would cycle). The test
therefore runs under --std-module=testing. Every kind of document is
generated (flow and block mappings, anchors, aliases, merge keys, wrong
types, unknown keys under strict), and a decode error is compared as the
class: std/yaml names a type with Xo's spelling ("into Int") where
yaml.v3 says "into int", which decision #717 keeps. With that covered,
internal/stdtest/yamlfuzz_test.go is removed; the committed yamlfuzz
corpus and its generator stay, and TestStdCorpora runs them.

## 2026-12-05: fix: an empty document is a null node and encodes as null (bug #1481)

- Kind: fix
- Commit: this push
- Found by: ds-2's std/yaml Go-reference encode property (task #1395), which left empty and comment-only texts out for this divergence
- Go reference: gopkg.in/yaml.v3 v3.0.1 Unmarshal of "" into a Node (a zero Node) and Marshal of it ("null\n"); internal/goref/yaml answers 6e756c6c0a ("null\n") for both "" and "# c\n"
- Test: std/yaml_test.xo "an empty or comment-only document is a null node that encodes as null" (fails at the base: the Document's content is empty, want the null scalar), and the encode property now includes the empty and comment-only texts (5000 cases on each of seeds 1 to 4)
- Timing: none
- Shipped in: not yet released

`parse("")` (a comment-only or whitespace-only text too) answered a Document
with no content, whose `encode_node` was the emitter's "expected SCALAR,
SEQUENCE-START, MAPPING-START, or ALIAS, but got document end". The
document's one node is now the null scalar (the text `null`), so
`encode_node` writes yaml.v3's `null\n`; a hand built Document node with no
content still ends with the emitter's error.

## 2026-12-04: test: Go-reference properties of to_json and encode_node (task #1395)

- Kind: test
- Commit: this commit
- Found by: task #1395 (the std test gaps: the corpus carries yaml.v3's answers for generated texts but no property test asks the reference live)
- Go reference: gopkg.in/yaml.v3 v3.0.1 Unmarshal into an any and json.Marshal of it, and Unmarshal into a yaml.Node and Marshal of it
- Test: std/yaml_test.xo "std/yaml decodes generated YAML as yaml.v3 into an any" and "std/yaml encodes generated YAML as yaml.v3's Marshal": internal/goref/yaml answers for generated texts (a mapping of scalars, a nested block, a top level sequence, flow collections, anchors and aliases, block scalars, two documents, and text yaml.v3 refuses, empty and comment-only included); 5000 cases on each of seeds 1 to 4
- Shipped in: not yet released
- Timing: none

The encode property leaves empty and comment-only texts out: yaml.v3's
Unmarshal leaves a zero Node (Kind 0) for them and Marshal writes "null\n"
or "\n", while parse gives a Document with no content, whose encode_node is
the emitter's "expected SCALAR, SEQUENCE-START, MAPPING-START, or ALIAS, but
got document end". The decode property keeps them, where to_json and Go's
Unmarshal agree on null.

## 2026-12-04: docs: to_json writes a non-string mapping key as its text (owner question #663)

- Kind: docs
- Commit: this push
- Found by: owner question #663 (kept as is by the owner); task #1374
- Go reference: gopkg.in/yaml.v3 v3.0.1 and encoding/json: decoding `a: {b: c, 1: d}` into an `any` makes a map[interface{}]interface{}, which json.Marshal refuses
- Test: std/yaml_test.xo's unmarshalTests row `a: {b: c, 1: d}` pins `{"a":{"1":"d","b":"c"}}`; `xo test --std-module=yaml`
- Shipped in: not yet released

No behavior changed: `spec/std.md` 63 and `yaml.to_json`'s doc now state
the rule, and the test row that was left out for it is in.

## 2026-12-03: test: gopkg.in/yaml.v3 v3.0.1's decode_test.go unmarshalTests rows (task #1302)

- Kind: test
- Commit: this push
- Found by: task #1302 (DeepSeek trial, owner 2026-12-03)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode_test.go (Copyright (c) 2011-2019 Canonical Ltd., MIT): unmarshalTests, the scalar forms (0b/0o/0x/dec, .inf/-.inf/.nan, the 1.2 and 1.1 bool spellings), block and flow sequences and maps, quoted values, explicit and non-specific tags, anchors, aliases, merge keys and the literal and folded scalars
- Test: std/yaml_test.xo, 2 tests: 47 scalar rows checked on the parser's node (tag and value) and 24 documents checked through to_json; `xo test --std-module=yaml` 11 passed
- Shipped in: not yet released

No std/yaml behavior changed. The typed decode of the same rows stays in
internal/stdtest/testdata/corpus/yaml: a struct in std/yaml that derives
Yaml re-imports std/yaml (the generated code names the package, XO0604),
so the module test cannot derive it. One row is left out: yaml.v3's decode
of `a: {b: c, 1: d}` fails in json.Marshal, std/yaml's to_json writes the
integer key as a string (xw question #663).

## 2026-11-24: fix: a Duration field under any tag yaml.v3 does not resolve (b59)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b59 (task #871)
- Go reference: gopkg.in/yaml.v3 v3.0.1 resolve.go resolvableTag and decode.go's durationType case
- Test: the yaml corpus (scripts/stdcorpus/yamloracle) rows `d: !!sr 5s`, `d: !!foo 1m`, `d: !!binary MXM=`, `d: !!timestamp 5s` and `d: !!merge 2s`, failing before
- Shipped in: not yet released

A Duration field refused a `!!` tag that is not a core tag (`!!sr 5s`,
`!!foo 1m`) and a `!!binary`, where yaml.v3 leaves the first as text and
decodes the second from base64 before ParseDuration reads it.

## 2026-11-24: fix: a BOM inside a scalar at the end of the input no longer faults

- Kind: fix
- Commit: this push
- Found by: task #867, the owner's v0.55.1 evaluation (decision #380)
- Go reference: gopkg.in/yaml.v3 v3.0.1 (scannerc.go yaml_parser_scan_to_next_token)
- Test: std/yaml_test.xo ("a BOM inside a scalar on the last line stays in the text, as yaml.v3's"): four texts and yaml.v3's scalar values; it faulted before the fix
- Shipped in: not yet released

`parse("\"\u{feff}\"\n")` and `a: \u{feff}1` read past the input when checking for a byte order mark at column 0 on the last line (repro b58). The scanner now checks the buffer's end first; the BOM stays in the scalar's text, as yaml.v3 keeps it.

## 2026-11-20: behavior: to_json escapes <, >, & and U+2028/U+2029

- Kind: behavior
- Commit: this push
- Found by: task #239 (xw decision #224)
- Go reference: encoding/json encode.go (Marshal's HTMLEscape: `\u003c`, `\u003e`, `\u0026`, `\u2028`, `\u2029`)
- Test: internal/stdtest/testdata/corpus/yaml (scripts/stdcorpus/yamloracle cases/c493.yaml; the oracle's jsonShow no longer turns SetEscapeHTML off)
- Shipped in: not yet released

`yaml.to_json` writes `<`, `>`, `&`, U+2028 and U+2029 inside strings as `\u003c`, `\u003e`, `\u0026`, `\u2028` and `\u2029`, as json.Marshal and std/json's default writer do; they were written as is.

## 2026-11-20: fix: derive Yaml reads and writes sized integer fields

- Kind: fix
- Commit: this push
- Found by: task #239 (a test struct with an Int32 field did not build: `yaml_zero__Int32` not found; xw decision #222)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (d.scalar: OverflowInt and OverflowUint, a float through int64(f) or uint64(f))
- Test: internal/stdtest/testdata/corpus/yaml (SZ, scripts/stdcorpus/yamloracle szCases)
- Shipped in: not yet released

A struct that derives Yaml may hold `Int8`, `Int16`, `Int32`, `Int64`, `UInt8`, `UInt16`, `UInt32` and `UInt64` fields (and lists, maps and options of them): a value that overflows the field is yaml.v3's type error (`cannot unmarshal !!int `128` into Int8`), a float is truncated as Go's conversion on arm64 does (`a: 1.5` is 1; an unsigned field takes `-1.0` as 0 and 2^64 as `UInt64.max`), and `UInt64` reads and writes all 64 bits. Before, such a struct did not compile.

## 2026-11-20: behavior: decode errors spell the type as Xo does

- Kind: behavior
- Commit: this push
- Found by: task #239 (xw decision #222)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (d.terror writes `cannot unmarshal TAG into TYPE` with TYPE from reflect)
- Test: internal/stdtest/testdata/corpus/yaml and yamlfuzz (scripts/stdcorpus/yamloracle norm maps Go's names to Xo's)
- Shipped in: not yet released

A decode error names the target type in Xo's spelling everywhere: `Int`, `Str`, `Float`, `Bool`, `Bytes`, `UInt8`, `Duration`, `Time` and `time.Civil` for scalars, as `List[Int]`, `Map[Str, Str]` and struct names already were. yaml.v3 names Go's types (`int`, `string`, `float64`, `bool`, `[]uint8`, `uint8`, `time.Duration`, `time.Time`); the rest of the message is yaml.v3's, so `cannot unmarshal !!str `x` into int` is now `cannot unmarshal !!str `x` into Int`. Before, scalars used Go's names and composites Xo's.

## 2026-11-20: fix: decode_all reads the stream as yaml.v3's Decoder, and a custom tag on a Duration is its text

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b39 and b40 (task #239)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (parser.anchors lives for the stream; Decoder.Decode parses and decodes one document at a time; d.scalar parses a resolved string into time.Duration), resolve.go (a tag of its own resolves as the text)
- Test: internal/stdtest/testdata/corpus/yaml (allCases and rtCases from scripts/stdcorpus/yamloracle)
- Shipped in: not yet released

`decode_all` now reports a document's type error before a syntax error in a later document (`n: 1\n---\nn: x\n---\nn: [` was the syntax error), and an anchor stays defined for the documents after it (`n: &a 1\n---\nm: {a: *a}` was "unknown anchor"). A Duration field reads a scalar with a tag of its own (`d: !custom 1s`) as its text, as yaml.v3; it was a type error.

## 2026-11-20: fix: to_json writes an integer past Int that fits uint64 exactly

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation (task #239); xw decision #221 chose exact digits
- Go reference: gopkg.in/yaml.v3 v3.0.1 resolve.go (ParseUint gives uint64; a floatTag scalar converts only int and int64); encoding/json writes a uint64 with strconv.FormatUint
- Test: std/yaml_test.xo "to_json writes an integer past Int that fits uint64 as its exact digits"
- Shipped in: not yet released

`x: 9223372036854775808`, `18446744073709551615` and `0xFFFFFFFFFFFFFFFF` gave rounded floats (9223372036854776000); to_json now writes their decimal digits, as yaml.v3's uint64 through json.Marshal. `!!float 9223372036854775808` is yaml.v3's resolve error ("cannot decode !!int ... as a !!float") instead of a float. Past uint64, or negative past Int, the value stays a float as in Go.

## 2026-11-20: fix: a leading BOM no longer ends the stream after the first line

- Kind: fix
- Commit: this push
- Found by: comparing to_json with yaml.v3 for the owner's v0.51.1 evaluation (task #239)
- Go reference: gopkg.in/yaml.v3 v3.0.1 readerc.go (yaml_parser_determine_encoding), scannerc.go (yaml_parser_scan_to_next_token), yamlprivateh.go (is_bom reads buffer[0])
- Test: std/yaml_test.xo "a BOM in to_json, as yaml.v3's reader and scanner"
- Shipped in: not yet released

Input starting with a UTF-8 byte order mark decoded only its first line: `\ufeffa: 1\nb: 2` gave {"a":1} and a syntax error on a later line was not reported. The scanner now starts past the BOM, as yaml.v3's decoded buffer does. A BOM later in the input follows yaml.v3 too: it stays in the text (a key `\ufeffb`), and a second leading BOM skips the first character of each line, as yaml.v3's is_bom reads the start of its buffer.

## 2026-11-20: fix: a !!float int resolves as yaml.v3's int, and to_json names a non-finite float as Go

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b39 and b40 (task #239)
- Go reference: gopkg.in/yaml.v3 v3.0.1 resolve.go (a floatTag scalar resolved as an int becomes float64 of it); encoding/json's UnsupportedValueError (strconv.FormatFloat's text)
- Test: std/yaml_test.xo "a !!float int and a non-finite float in to_json, as yaml.v3 and json.Marshal"
- Shipped in: not yet released

`!!float 017` decoded as 17 and `!!float 0x1F` as the string "0x1F". yaml.v3 resolves the text as an int first, giving 15 and 31, in to_json and in Float and Int fields. to_json's error for an infinity or a NaN now names it as json.Marshal does (`+Inf`, `-Inf`, `NaN`), not as the YAML text (`.inf`).

## 2026-11-20: fix: a merge alias inside its own anchor ends the decode with yaml.v3's error, not a stack overflow

- Kind: fix
- Commit: this push
- Found by: the owner's v0.51.1 evaluation, b38 (task #239)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (merge decodes an alias through d.alias, which refuses an anchor it is already decoding)
- Test: std/yaml_test.xo "a merge alias inside its own anchor ends to_json as yaml.v3's error" (a stack overflow before)
- Shipped in: not yet released

`to_json("inner: &a {<<: *a}")` recursed in the merge until the stack ran out (SIGBUS). A merge alias now enters its anchor as yaml.v3 does, for the merged keys and for the decode of their values, so `inner: &a {<<: *a}`, `inner: &a {<<: [*a]}`, `x: &a {<<: {<<: *a}}` and `a: &a {b: {<<: *a}}` end with `yaml: anchor 'a' value contains itself`. Merging the same anchor twice, or an anchor that itself merges, decodes as before.

## 2026-11-19: fix: an alias inside its own anchor no longer overflows the stack in parse

- Kind: fix
- Commit: this push
- Found by: Go's TestNodeRoundtrip and TestUnmarshalErrors tables run through std/yaml (stdproven gotests, task #403)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (parser.alias points the alias at the anchored node, a pointer cycle)
- Test: std/yaml_test.xo "an alias to an enclosing anchor parses and encodes as yaml.v3's" (a stack overflow before), std/evidence/yaml/gotests
- Shipped in: not yet released

`parse("a: &a\n  b: *a\n")` recursed until the stack ran out. yaml.v3 builds a Node whose alias points back at the enclosing node; a Node is a value, so the alias's `alias` is now None, and `encode_node` writes it back as yaml.v3 does (`*a`).

## 2026-11-19: fix: a sequence or mapping as a key ends to_json with yaml.v3's invalid map key

- Kind: fix
- Commit: this push
- Found by: Go's TestUnmarshalErrors table run through std/yaml (stdproven gotests, task #403)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (mapping: failf("invalid map key: %#v", k) for a slice or map key)
- Test: std/yaml_test.xo "a collection key ends to_json as yaml.v3's invalid map key" (each case failed before), std/evidence/yaml/gotests
- Shipped in: not yet released

`to_json("{[.]}")` said ``unmarshal errors:\n  line 1: cannot unmarshal !!seq into string``, the typed decode's text. It now ends with yaml.v3's `invalid map key: []interface {}{"."}`, the key as Go's %#v prints it.

## 2026-11-19: fix: the emitter names an unexpected event as yaml.v3 does

- Kind: fix
- Commit: this push
- Found by: Go's TestUnmarshal table run through std/yaml (stdproven gotests, task #403)
- Go reference: gopkg.in/yaml.v3 v3.0.1 yamlh.go (eventStrings)
- Test: std/yaml_test.xo "an empty document encodes to yaml.v3's error" (failed before)
- Shipped in: not yet released

`encode_node` of an empty Document failed with `... but got 4`; it now says `... but got document end`, as yaml.v3's Marshal of that Node.

## 2026-11-16: fix: a key with an explicit tag yaml.v3 cannot resolve is an error

- Kind: fix
- Commit: this push
- Found by: the #98 sharded fuzz (TestYamlFuzz seed 118 on linux/arm64 host 3, after 580000 cases passed)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (a mapping's keys are decoded, so resolve fails on them as on values)
- Test: internal/stdtest/testdata/corpus/yaml, cases c488 to c492 of scripts/stdcorpus/yamloracle (each failed before the change), TestYamlFuzz seeds 118 to 250 (arm64, llvm)
- Shipped in: not yet released

A key such as `!!bool yes` or `!!int x` was read as its text; yaml.v3 decodes the key and fails with ``cannot decode !!str `yes` as a !!bool`` when the entry is reached. decode and to_json now end with that error.

## 2026-11-16: fix: error order and texts as yaml.v3's (merge keys, repeated keys, large floats, null keys)

- Kind: fix
- Commit: this push
- Found by: the #98 sharded fuzz (TestYamlFuzz seed 5 on linux/arm64 host 3), then seeds 2 to 60 locally (task #98)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (merge, mapping, terror, scalar's float to int)
- Test: internal/stdtest/testdata/corpus/yaml, cases c467 to c487 of scripts/stdcorpus/yamloracle (each failed before the change), TestYamlFuzz seeds 2 to 60 (arm64, llvm)
- Shipped in: not yet released

Five differences from yaml.v3, all found by the fuzz:

- A mapping with a merge key first decodes all its keys as yaml.v3's merge does, so a bad tag in a key (`? n: !!int x`) is the error even when the merge value is bad or the merge is fine.
- A mapping decoded into a type that cannot hold it (a key into a string, a field's value) reports its repeated keys first (`mapping key "o" already defined`), as yaml.v3's mapping checks them before the type.
- A key node with a local tag gives yaml.v3's text (``cannot unmarshal !seq `` into string``), and a scalar tagged `!!seq` or `!!map` its value after the tag (`!!seq1]`).
- A float into an Int is taken up to 2^63 as yaml.v3 on arm64 takes it: 2^63 and above is Int.max, below -2^63 (and `-.inf`) Int.min (Go's int64 conversion saturates on arm64; amd64's gives Int.min for any out of range value); `.inf` and `.nan` stay errors.
- to_json decodes the value of a null key too, so an error in it is the document's; the entry is still left out of the JSON.

## 2026-11-12: fix: a field with the key `-` (`as "-,"`) is read back

- Kind: fix
- Commit: this commit
- Found by: Xo Lang 3 (decision 0622's derive_skip golden)
- Go reference: gopkg.in/yaml.v3: a field tagged `yaml:"-,"` has the key `-`
- Test: golden derive_skip
- Shipped in: not yet released

`derive Yaml` wrote a field tagged `-,` under the key `-`, as yaml.v3 does, but its decoder took the key text `-` for its own skip marker and never read the field (a round trip lost it). The marker is now internal, and the field reads back.

## 2026-11-11: fix: time.Civil fields read and write years outside 1677 to 2262

- Kind: fix
- Commit: this push
- Found by: decision 0614
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode and encode of time.Time for years 1 to 9999
- Test: golden time_civil_codecs (go, arm64, llvm; text, unix seconds and offsets from yaml.v3)
- Timing: none (the wide check runs only after parse_rfc3339 refuses)
- Shipped in: not yet released

A plain or quoted RFC 3339 text outside Time's range failed (`parsing time ... cannot parse`) for a `time.Civil` field, and
a year below 1000 was written without its leading zeros (`1-01-01T00:00:00Z`, yaml.v3 `0001-01-01T00:00:00Z`).

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/yaml's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-05: feature: inline Map fields

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 6)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (InlineMap), encode.go (structv)
- Test: testdata/corpus/yaml (IM: 10 documents decoded into a struct with an inline struct and an inline map, marshaled back, plain and strict)

`m yaml ",inline": Map[Str, V]` collects the keys no field names and writes them after the fields. Deviation: a colliding key is written, where yaml.v3 panics.

## 2026-11-05: feature: Time and time.Civil fields

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 6), decision 0094 (Time is an instant, Civil carries the zone)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (resolve timestamps, TextUnmarshaler), encode.go (time.Time as RFC3339Nano)
- Test: testdata/corpus/yaml (TM: 32 documents, the UnixNano of t and p; CV: the same documents decoded into time.Civil and written back with their offsets; four Marshal outputs)

A `Time` field reads a YAML timestamp as its instant and a `time.Civil` field keeps its offset. Deviations: a `Time` is written in UTC, the zero is the epoch, and a timestamp outside 1677 to 2262 is an error for a `Time`.

## 2026-11-05: fix: an error text cutting a long value inside a UTF-8 sequence faulted

- Kind: fix
- Commit: this commit
- Found by: TestYamlFuzz seed 4
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go terror (cuts the value at 7 bytes)
- Test: testdata/corpus/yamlfuzz (seed 4 document)

`cannot unmarshal !!str `...` into int` cut a value longer than 10 bytes at byte 7 with a Str slice, which faults inside a multi-byte character; it now cuts the bytes and writes an incomplete character as U+FFFD (yaml.v3's text holds the cut bytes; an Xo Str holds only valid text).

## 2026-11-05: fix: Node.alias is a Node?

- Kind: fix
- Commit: this commit
- Found by: decision 0512 (stage 5), after f84e0258f (the compiler boxes a std struct that reaches itself)
- Test: testdata/corpus/yaml (NODES, ND)

`yaml.Node.alias` is `Node?` (None unless the node is an Alias), as decision 0512 sketched; it was a `List[Node]` of zero or one node while the compiler did not box recursive std structs. Breaking, one hour old.

## 2026-11-05: feature: Node fields

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 5)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go unmarshal (the nodeType check), encode.go nodev
- Test: testdata/corpus/yaml (ND: 12 documents decoded into a struct with a `yaml.Node` field; ND_MARSHALED: Marshal of such a struct)

A field of type `yaml.Node` in a struct that derives Yaml reads the node of its key as it is and writes it back with its tags, styles, anchors and comments.

## 2026-11-05: feature: comments in Node

- Kind: feature
- Commit: this commit
- Found by: decision 0512 stage 4
- Go reference: gopkg.in/yaml.v3 v3.0.1 scannerc.go (scan_comments, scan_line_comment), parserc.go (unfold_comments, stem and document comments), decode.go (comment assignment in the composer), emitterc.go (head, line, foot and tail comments), encode.go node
- Test: testdata/corpus/yaml (NODES and EMITS compare the three comments and the Marshal text on 466 documents, 24 of them hand written comment cases), a 40,000 document comment mutation differential run once against yaml.v3

`yaml.Node` has `head_comment`, `line_comment` and `foot_comment`, filled by `parse` and `parse_all` and written by `encode_node` as yaml.v3 does. The scanner keeps comments instead of skipping them (two token lookahead, the head to foot transform when indents unroll, the line comment under a sequence entry), and the emitter ports the trailing item states for flow collections and the foot comment separation. A scanner error met by a lookahead that the stem comment split ignores is now reported by the composer, as yaml.v3 does.

## 2026-11-05: feature: to_json

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 3)
- Go reference: gopkg.in/yaml.v3 v3.0.1 Unmarshal into an any, encoding/json Marshal
- Test: testdata/corpus/yaml (JSONS: the JSON text of 442 documents less those with non-string keys, large integers, timestamps or invalid UTF-8)

`yaml.to_json(text)` converts the first document to JSON text (keys sorted). `<`, `>` and `&` are not escaped.

## 2026-11-05: feature: encode_node

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 3)
- Go reference: gopkg.in/yaml.v3 v3.0.1 encode.go node
- Test: testdata/corpus/yaml (EMITS: the text yaml.v3 writes for the Node each of 295 documents parses into)

`yaml.encode_node(n, indent: 4)` writes a Node tree as YAML, keeping styles, anchors, aliases and explicit tags.

## 2026-11-05: feature: parse and parse_all (Node trees); std/yamlcodec merged into std/yaml

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 3)
- Go reference: gopkg.in/yaml.v3 v3.0.1 Node, Decoder.Decode into a yaml.Node
- Test: testdata/corpus/yaml (NODES: the trees of 442 documents, every kind, tag, style, value, anchor, line, column and alias)

`yaml.parse(text)` and `yaml.parse_all(text)` return `yaml.Node` trees. The helpers of derive Yaml's generated code, which were
the module std/yamlcodec, are now in std/yaml itself (a public Node API there needs the parser, and the two modules would
import each other); `yaml.Node` is the public tree and the arena node is `yaml.RawNode`.

## 2026-11-05: feature: Duration and Bytes fields

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 3)
- Go reference: gopkg.in/yaml.v3 v3.0.1 decode.go (time.Duration through ParseDuration, `[]byte` as a sequence), encode.go (Duration.String)
- Test: testdata/corpus/yaml (RT: 50 documents decoded into a struct with Duration, Bytes and optional Duration fields, five Marshal outputs)

A `Duration` field reads a string in Go's duration syntax and writes Go's Duration.String; `Bytes` reads and writes a sequence of ints 0 to 255, as yaml.v3 does for a `[]byte` (it is not base64).

## 2026-11-05: feature: strict decode, decode_all, encode_all

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 2)
- Go reference: gopkg.in/yaml.v3 v3.0.1 Decoder.KnownFields, Decoder.Decode, Encoder.Encode
- Test: testdata/corpus/yaml (STRICT, ALL, MARSHALED_ALL: values, error texts and bytes equal yaml.v3's)

`yaml.decode[T](text, strict: true)` reports a key no field takes; `yaml.decode_all[T]` decodes every document of a stream; `yaml.encode_all[T]` writes a list of documents.

## 2026-11-05: feature: inline and skipped fields

- Kind: feature
- Commit: this commit
- Found by: decision 0512 (stage 2)
- Go reference: gopkg.in/yaml.v3 v3.0.1 getStructInfo (`yaml:",inline"`, `yaml:"-"`)
- Test: testdata/corpus/yaml (the INLINE cases: seven documents decoded into a struct with an inline struct and a skipped field, with yaml.v3's values and error texts; Marshal bytes)

A field whose `yaml` wire string is `,inline` (a struct that derives Yaml) reads and writes its fields in the enclosing mapping, and a field whose wire name is `-` is left out of both directions.

## 2026-11-05: port: std/yaml and std/yamlcodec, yaml.v3's typed decode and encode

- Kind: port
- Commit: this commit
- Found by: roadmap (Xo Lead), decision 0512 (Accepted by the owner 2026-11-05)
- Go reference: gopkg.in/yaml.v3 v3.0.1 (reader, scanner, parser, node composer, resolver, decoder, emitter, encoder, sorter)
- Test: testdata/corpus/yaml (442 documents: 91 typed cases and the yaml-test-suite's documents, with yaml.v3's value or error text; alias expansion documents; Marshal output at indent 4 and 2; omitempty and flow), testdata/corpus/yamlfuzz (seed 1, 2,000 seeded random documents against yaml.v3), `TestYamlFuzz` (fresh seeds; 8,000 documents of seeds 1 to 3 agree), golden yaml_derive, bench/perf/yamlderive (twincheck)

New `derive Yaml` (decision 0315's rule; `as "name"` is the shared wire name, `yaml "name,omitempty,flow"` a YAML only one) and the module `std/yaml`: `yaml.decode[T: Yaml](text) -> T ! YamlErr` and `yaml.encode_value[T: Yaml](v, indent = 4) -> Str ! YamlErr`. Decoding is type directed as yaml.v3's: a scalar is read as its field's type (`1` into a Str is `1`, `yes` is true only into a Bool, a float into an Int truncates), a null leaves a field alone, only the first document is read, every type error is reported together in yaml.v3's text, merge keys and aliases work, and yaml.v3's alias expansion and nesting limits apply. Encoding writes `yaml.Marshal`'s bytes. Supported fields: Str, Int, Float, Bool, Option, List, Map with Str keys, and nested structs that derive Yaml; not yet `inline`, Time, Duration, Bytes, `Node`, several documents, comments (decision 0512's later stages).

One pure source, `std/native/yaml.xo` (about 5,000 lines), serves every backend (std/go_compiled.txt); `std/yamlcodec` holds the declarations of the helpers the generated code calls and is not for programs. bench/perf/yamlderive on linux/arm64 against yaml.v3 (Xo/Go wall, `--ab`): decode 0.62 (0.607 to 0.639), encode 0.604 (0.595 to 0.618) (bench/results/yaml-2026-11-05.md).

License: the port is of gopkg.in/yaml.v3, which is MIT licensed, and of libyaml (Apache-2.0), as yaml.v3's NOTICE says; the notice text is in the header of std/native/yaml.xo:

```
std/yamlcodec on every backend (decision 0512): a port of gopkg.in/yaml.v3
v3.0.1 (MIT): reader, scanner, parser, node composer, resolver, the type
directed reads that derive Yaml's decoder calls, and the emitter its encoder
calls.
Copyright (c) 2011-2019 Canonical Ltd
Copyright (c) 2006-2010 Kirill Simonov
Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:
The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.
THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

The parts translated from libyaml are also covered by the Apache License,
Version 2.0 (yaml.v3's NOTICE and LICENSE).```
