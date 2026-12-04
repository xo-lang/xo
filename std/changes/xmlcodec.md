# std/xmlcodec changes

## 2026-12-04: test: Go's encoding/xml path and escaping cases ported (task #1278)

- Kind: test
- Commit: this push
- Found by: task #1278 (std test gaps, DeepSeek trial)
- Go reference: Go 1.26.11's encoding/xml/read_test.go (pathTestString) and marshal_test.go (the printer's escaping; Copyright 2009 The Go Authors, BSD-3-Clause)
- Test: std/xmlcodec_test.xo: TestUnmarshalPaths read through events and direct_text (Before, After, Items>Item1, Items>Item1>Value, Items>Item2>Value, Items>_>Value) and build's escaping (newline as &#xA;, tab as &#x9;, quotes, and U+FFFD for a character outside XML's range); 12 tests pass on arm64 and llvm
- Shipped in: not yet released
- Timing: none

The path cases of Go's TestUnmarshalPaths, as events with paths, and the escaping Go's Marshal applies in text and attribute values. Namespace-matched Unmarshal cases (TestUnmarshalNS) have no counterpart: attr_of and events match on the local name.

## 2026-11-24: fix: derive Xml's decode skips text before the root element (b86)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b86 (task #871)
- Go reference: go1.26 encoding/xml read.go Decoder.DecodeElement (reads tokens to the first StartElement)
- Test: std/xmlcodec_test.xo "parse_root skips text before the root element, as Go's Unmarshal (b86)" (fails before); the property test against Go (internal/goref/xmlcodec root now skips that text too)
- Timing: none

`parse_root`, which derive Xml's decoder calls, refused a document with
text before its root element (`junk<Doc>...</Doc>` was "xml: text outside
the root element") where Go's Unmarshal skips it; a text with no element
(`junk`) is now `EOF`, as Go's. Text after the root and a second root are
still errors, and `xml.parse` itself is unchanged. The frozen corpus row
and stress evidence row for `text` are `EOF` now.

## 2026-11-16: fix: character data and comments close the open parents, as Go's Marshal

- Kind: fix
- Commit: this push
- Found by: task #90 (module tests against Go's Marshal)
- Go reference: go1.25 encoding/xml marshal.go marshalStruct (s.trim for fCharData and fComment)
- Test: std/xmlcodec_test.xo (fails before)
- Timing: none

`build`'s chardata and comment pieces and `write_chardata` (derive Xml's
encoder) close the parent elements the previous field opened before
writing, as Go's printer does: a struct with `p>b` then `,chardata` then
`p>q>c` is `<p><b>b</b></p>t<p><q><c>c</c></q></p>` (it was
`<p><b>b</b>t<q><c>c</c></q></p>`). The stdcorpus contract had the same
mistake; its rows and the stress evidence rows are regenerated.

## 2026-11-16: feature: depth_check, derive Xml's nesting limit

- Kind: feature
- Commit: this push
- Found by: task #133 (derive Xml decode had no depth limit)
- Go reference: go1.26.1 encoding/xml read.go maxUnmarshalDepth
- Test: golden xml_depth (arm64, LLVM)
- Timing: none

`xmlcodec.depth_check(d)` is "exceeded max depth" from depth 10000, which
derive Xml's generated decoder calls once per nested element.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus xmlcodec on go, arm64 and llvm

std/xmlcodec.xo now holds the bodies of std/native/xmlcodec.xo (removed), and the Go
backend compiles them from it as its own package. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-10-27: perf: derive Xml writes its text with no element tree

- Kind: perf
- Commit: this commit
- Found by: bench/perf/xmlcodec encode's CPU profile (the tree derive Xml built and dropped before encoding it, xml_tree__Order and its leaves about 31%, its drops about 10%)
- Go reference: encoding/xml marshal.go (marshalValue writes to the printer as it walks the struct; parentStack trim and push) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xmlcodec (a Writer given each comment-free piece list writes, compact and indented, the text build's tree encodes to); internal/stdtest/testdata/corpus/xml (1,500 documents decoded and re-encoded against Go); internal/llvm/testdata/golden/xml_derive (arm64, LLVM); test/errorcheck/derive_xml; twincheck bench/perf/xmlcodec

New: `Writer`, with `writer`, `write_start`, `write_open`, `write_leaf`,
`write_chardata`, `write_end` and `written`: the text `build` and
`Element.encode` give for the same pieces, written as they come, with no
tree. The code `derive Xml` generates (`xml_write__T` in place of
`xml_tree__T`) writes a struct through it. `leaf` and `chardata` keep
their text as given and `build` escapes it. Output is unchanged. Quiet
--ab, 15 rounds, the parent's std and xo as A: bench/perf/xmlcodec
encode wall 0.548 (0.544 to 0.553), instructions 0.598.

## 2026-10-25: fix: float_of names an overflowing float as out of range

- Kind: fix
- Commit: (filled in after the push)
- Found by: the xmlcodec corpus's float inputs against Go's ParseFloat
- Go reference: strconv atof.go (special, readFloat, underscoreOK) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xmlcodec (1e309, -1e309, 1e100000, a 400 digit mantissa, and the syntax rows; go, arm64, LLVM)

`float_of` answered every failing parse with `invalid syntax`. Go's
`ParseFloat` says `value out of range` for a text that is well formed but
overflows, so a decoded float field reported the wrong reason. It now
tells the two apart the way `int_of` already does: when `Float.parse`
answers None, a text that `ParseFloat` would accept (its `inf`, `infinity`
and `nan` words, decimal and hexadecimal forms, and underscore rule,
`float_syntax` in std/native/xmlcodec.xo) is out of range and anything
else is a syntax error. `Float.parse` itself is unchanged: it still
answers None for both, as Go returns an error for both.
