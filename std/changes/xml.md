# std/xml changes

## 2026-12-16: feature: Decoder.DefaultSpace through default_space on tokens, reader, stream and parse (task #2364, decision #931)

- Kind: feature (task #2364, decision #931)
- Commit: this commit
- Go reference: encoding/xml Decoder.DefaultSpace and Decoder.translate
- Change: `tokens`, `reader`, `stream` and `parse` take `default_space: Str = ""`: an unprefixed element name with no default `xmlns` in scope gets that namespace URL (a scoped `xmlns="..."` and prefixed names keep theirs; attributes are unchanged); raw tokens are unchanged.
- Test: std/xml_test.xo "DefaultSpace: unprefixed elements use it where no xmlns is in scope (Go Decoder.DefaultSpace)"
- Shipped in: not yet released

## 2026-12-06: test: Go's encoding/xml tests named, 10 ported and 31 skip-cited (task #1695)

- Kind: test (task #1695)
- Ported in std/xml_test.xo: TestEncodeToken's whole table (33 token streams: namespaces, reserved prefixes, char data escaping, and the writer's errors), TestProcInstEncodeToken, TestDecodeEncode, TestTrailingRawToken, TestEscapeTextInvalidChar, TestMalformedComment, TestIsValidDirective
- Ported by the derive property in std/testing_test.xo: TestMarshalZeroValue, TestUnmarshalWhitespaceValues, TestUnmarshalWhitespaceAttrs
- Skipped: 31, each naming what it needs: CopyToken (a Token owns its strings), the UnmarshalXML hook and its recursion limits, xml.TokenReader/NewTokenDecoder, namespace tags and XMLName, EscapeText's io.Writer, Marshal's reflect errors and io.Writer, MarshalIndent's XMLName/innerxml/any tags, CharsetReader, interface-typed tokens, runtime tag-path validation, `any` fields, nil destinations and XMLName without a type
- Test: gotestparity -module xml: 69 of 69 named, 0 tests and 0 cases missing; std/xml's tests pass (20 passed, 2 skipped without --real)
- Shipped in: not yet released

## 2026-12-04: test: Go's encoding/xml token tables ported (task #1278)

- Kind: test
- Commit: this push
- Found by: task #1278 (std test gaps, DeepSeek trial)
- Go reference: Go 1.26.11's encoding/xml/xml_test.go (Copyright 2009 The Go Authors, BSD-3-Clause)
- Test: std/xml_test.xo: tokens and raw_tokens on Go's testInput (namespaces, CDATA, a comment), its 40 syntax error inputs, nested directives, directives with comments, 9 disallowed characters with Go's messages, the error's line, trailing space and an entity in CDATA; 8 tests pass (the clock test runs with --real)
- Shipped in: not yet released
- Timing: none

The static tables of Go's TestToken, TestRawToken, TestSyntax, TestNestedDirectives, TestDirectivesWithComments, TestSyntaxErrorLineNum, TestDisallowedCharacters, TestTrailingToken and TestEntityInsideCDATA, read through tokens and raw_tokens. testInput drops its <query> element, whose entities come from a custom map std/xml has no argument for. TestUnquotedAttrs and TestValuelessAttrs are left out: strict: false does not read an unquoted or valueless attribute yet (xw ask #651). Go's reader-only tests (InputPos, charset converters, CopyToken) and its encoder tests have no counterpart here.

## 2026-11-24: fix: numeric character references are read in linear time

- Kind: fix (security: CPU denial of service on peer input)
- Commit: this push
- Found by: the owner's v0.55.1 evaluation (bug b79, High; task #870)
- Go reference: encoding/xml (linear)
- Measured: 40,000 references (280 KB) 1.96 s to under 0.01 s of CPU on the Mac Studio; 400,000 in 0.01 s
- Test: std/xml_test.xo "numeric character references are read in linear time, in text and in attribute values"
  (decision 0769's scaling guard: 10 n at most 15 times n; before, n alone ran for about a minute)
- Shipped in: not yet released

`tokens`, `parse`, `decode` and `raw_tokens` took time quadratic in a text or attribute value holding numeric
character references (`&#65;`, `&#x41;`): each reference took its own bytes off the text read so far by copying
all of it (std/native/xml.xo `buf = buf[0..before]`). They are popped off the end now. A comment inside a
directive copied the directive read so far the same way and is fixed with it. Named entities were linear.

## 2026-11-19: security: not affected by GO-2026-6088 (DecodeElement reset the depth counter)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #401), Go vulnerability database entries fixed after Go 1.26.0
- Go reference: encoding/xml read.go unmarshal and xml.go stkDepth (Go 1.26.11, the fix for GO-2026-6088)
- Change: none; Xo was not affected
- Measured: not applicable
- Test: golden internal/llvm/testdata/golden/xml_depth (an element 10,000 deep is "exceeded max depth", 1,000,000 deep too)
- Affected: no release
- Shipped in: not yet released

In Go a type's UnmarshalXML could call DecodeElement, which counted depth from zero again, so nesting through such types was unbounded. Xo has no custom element decoder: `decode` parses the tree without recursion and derive Xml's decoder threads one depth from the root through every nested struct (`xmlcodec.depth_check`), so no call restarts the count.

## 2026-11-16: security: decode stops at elements 10000 deep (Go's maxUnmarshalDepth)

- Kind: security
- Commit: this push
- Found by: Xo Lang 1, checking the other derives after #132 (task #133): an element nested 8M deep overflowed the stack in derive Xml's decoder
- Go reference: go1.26.1 encoding/xml read.go maxUnmarshalDepth, errUnmarshalDepth
- Test: golden xml_depth (arm64, LLVM): 9999 levels decode, 10000 and 1000000 are "exceeded max depth", and the same through a list field
- Timing: none (one compare per nested element)

`xml.decode` of a derive Xml type fails with "exceeded max depth" for an
element 10000 deep under the root, as Go's Unmarshal does (derive Xml's
merge counts the depth through xmlcodec.depth_check). Before, any peer
could crash a program that decodes untrusted XML by nesting deeply.

## 2026-11-16: fix: a second root or text outside the root is the error before a later syntax error

- Kind: fix
- Commit: this push
- Found by: the #98/#108 sharded fuzz (TestXmlcodecFuzz seed 193 on linux/arm64 host 3, after 955000 cases passed)
- Go reference: encoding/xml's Decoder reads token by token, so the first problem in document order is the error
- Test: internal/stdtest/testdata/corpus/xmlcodec (fixed documents of scripts/stdcorpus/xmlcodec.go; failed before the change)
- Shipped in: not yet released

parse and parse_root read the whole token list before building the tree, so `<a/><b><c></d></b>` reported the bad close tag instead of `xml: more than one root element` (and text outside the root likewise). They now read token by token, as Go does, on every backend (std/rt/xml.go too).

## 2026-11-16: feature: xml.stream, Go's Decoder over an io.Reader

- Kind: feature
- Commit: this push
- Found by: task #109 (std-coverage.md encoding/xml row: streaming missing)
- Go reference: encoding/xml NewDecoder over an io.Reader, Decoder.Token and RawToken (go1.26.1)
- Test: xml corpus: every DOCS row read through `stream` and `raw_stream` with 1, 7 and 4,096 bytes a read (Go's tokens of the whole document), and CUTS (300 documents whose source fails at a random byte, Go's tokens over that reader), on go, arm64, llvm
- Shipped in: not yet released

`stream(src, strict)` and `raw_stream(src)` give `reader`'s tokens of a
document a source function gives in pieces: None at its end, or an error
text, which `next` returns (line 0) after the tokens the bytes before it
complete, as Go's Decoder returns its reader's error. The Go backend runs
encoding/xml's Decoder over an io.Reader calling src. Native code decodes
the bytes it has; a token that reaches their end is decoded again from
its start once at least twice as many bytes came.

## 2026-11-11: feature: xml.writer, Go's Encoder a token at a time

- Kind: feature
- Commit: this push
- Found by: std audit 2026-11-11 gap 18
- Go reference: encoding/xml Encoder.EncodeToken, Indent, Flush, Close (go1.26.1)
- Test: xml corpus WRITES (400 random step lists: tags, mismatched and namespaced ends, text, comments, processing instructions, directives, elements, takes, steps after close), from Go, on go, arm64, llvm
- Shipped in: not yet released

`writer(indent)` gives a Writer whose `token`, `element`, `take` and
`close` are EncodeToken, a tree's tokens, Flush and Close. The text is
taken rather than written to an io sink: a program writes each `take()`
where it wants. The Go backend runs encoding/xml's Encoder; native code
reuses the Printer of `encode` with Go's open-tag stack.

## 2026-11-03: feature: Reader, tokens one at a time

- Kind: feature
- Commit: this commit
- Go reference: encoding/xml Decoder.Token and RawToken (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xml (a Reader against tokens and raw_tokens on every document, go, arm64, LLVM), xmlfuzz (every fuzz case reads through a Reader too), bench/perf/xml stream

`xml.reader(text, strict: true)`, `xml.raw_reader(text)` and `Reader.next() -> Token? ! XmlErr` (decision 0463): the tokens of `tokens` and `raw_tokens` one at a time, None at the end, the same error again after a failure. `tokens` and `parse` are unchanged. bench/perf/xml `stream` against `tokens`, host 1 (std-twin-rows8-2026-11-03.md): peak memory 0.70 of Go's against 7.2 for the list, wall 1.18 against 1.17.

## 2026-11-03: perf: character data with a standard entity stays on the fast path

- Kind: perf
- Commit: this commit
- Found by: bench/perf/xml (new twin, bench/results/std-twin-rows-2026-11-03.md): tokens 1.57x Go's wall on host 1; XO_PROF=cpu showed Dec.getc 21% and Dec.text 14% flat
- Go reference: encoding/xml xml.go Decoder.text (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xml and xmlfuzz (go, arm64, LLVM), TestXmlFuzz

Character data and attribute values of printable ASCII and the five standard entities (`&lt;`, `&gt;`,
`&amp;`, `&apos;`, `&quot;`) are read in the fast path (text_entities); any other byte (a numeric or
other entity, `]`, `\r`, a byte over 126) still takes the byte by byte path from the same position, so
results and errors are unchanged. Quiet `xo bench --ab` on host 1, 15 rounds, Xo / Go wall: tokens 1.572
to 1.148, tree 1.245 to 0.945.

## 2026-10-27: feature: escape_to appends Go's EscapeText of a string to a builder

- Kind: feature
- Commit: this commit
- Found by: derive Xml's encoder writing into one builder (std/changes/xmlcodec.md 2026-10-27)
- Go reference: encoding/xml xml.go EscapeText (it writes to an io.Writer) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xmlcodec (escape_to of every piece text against escape; go, arm64, LLVM)

New: `xml.escape_to(out, s)` appends the text `xml.escape(s)` returns to
the StrBuilder `out`, with no string of its own.

## 2026-10-27: perf: encode keeps no stack of open tags

- Kind: perf
- Commit: this commit
- Found by: bench/perf/xmlcodec encode's CPU profile after the escape runs (Printer.pop_prefix 8.3%, write_end 6.7%, write_start 6.2%)
- Go reference: encoding/xml marshal.go (printer.writeStart, writeEnd, markPrefix, popPrefix) (go1.26.1)
- Test: internal/llvm/testdata/golden/xml_basic and xml_derive (arm64, LLVM); internal/stdtest/testdata/corpus/xml and xmlcodec (go, arm64, LLVM); twincheck bench/perf/xmlcodec; an encode differential (attribute prefixes declared on siblings, reused when nested, numbered on a clash, the xml prefix, an empty name, a comment holding -->) equal to the earlier std on go, arm64 and llvm

Element.encode writes each end tag from the element it started, so Go's
checks of an end tag against a stack of open tags cannot fail and the
stack is gone; the attribute prefixes an element declares are undeclared
back to a length kept for it, where a "" marker was pushed and popped
for every element. Output is unchanged. Quiet --ab, 15 rounds, the
parent's std as A: bench/perf/xmlcodec encode wall 0.801 (0.795 to
0.805), instructions 0.835.

## 2026-10-27: perf: encode copies the text between escapes whole

- Kind: perf
- Commit: this commit
- Found by: bench/perf/xmlcodec encode at 1.79x encoding/xml; its CPU profile (obj.rs_append 12%, move_at 6.9%, Printer.write_start 6.1%)
- Go reference: encoding/xml xml.go (EscapeText, escapeText: the run since the last escape is written in one call) and marshal.go (printer.writeStart, writes each piece) (go1.26.1)
- Test: internal/llvm/testdata/golden/xml_basic and xml_derive (arm64, LLVM); internal/stdtest/testdata/corpus/xml and xmlcodec (go, arm64, LLVM); twincheck bench/perf/xmlcodec; an escape and encode differential (control bytes, U+FFFE and U+FFFF, emoji, CJK, namespaces, with and without indent) equal on go, arm64 and llvm

Escaping writes each run of plain text between two escapes in one append,
and a text with nothing to escape whole, where it appended a string per
character. Start and end tags and attributes are written piece by piece
into the printer's builder instead of through string interpolation.
Output is unchanged. Quiet --ab, 15 rounds, the parent's std as A:
bench/perf/xmlcodec encode wall 0.687 (0.677 to 0.694), instructions 0.632.

## 2026-10-22: perf: parse reads spaces, names and plain text without a call per byte

- Kind: perf
- Commit: 9c3403e02
- Found by: XO_PROF=cpu (Dec.getc 19% and read_name, mustgetc 15%, the per-rune checks of text)
- Go reference: encoding/xml xml.go (Decoder.getc, name, text) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xml and internal/llvm/testdata/golden/xml_basic (arm64, LLVM, go)

`parse` and the token reader skip spaces in one loop, take an ASCII name
and plain character data (printable ASCII, tab, newline) as slices of the
text, and fall back to the byte by byte reading of Go's decoder for anything
else (an entity, `]`, `\r`, non-ASCII bytes, CDATA). A 1.7 MB document,
parsed 8 times, native arm64: 574 ms to 258 ms wall (`xo bench --ab`, 0.449,
interval 0.438 to 0.490); 8,004 M to 3,768 M instructions, Go's Token loop 3,760 M.
Results are the same.

## 2026-10-21: feature: derive Xml, Go's Marshal and Unmarshal for structs

- Kind: feature
- Commit: 03854dd2
- Found by: decision 0315 (owner choice B: expansion in the checker)
- Go reference: encoding/xml marshal.go (marshalStruct, the parent stack, marshalSimple) and read.go (unmarshal, copyValue) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xml (1,500 documents decoded and re-encoded); test/errorcheck/derive_xml

New: `xml.encode_value(v, indent)` and `xml.decode[T](text)` for a struct
with `derive Xml`, its fields tagged with `xml "..."` strings in Go's tag
text (`ID,attr`, `,chardata`, `a>b>c`, `,omitempty`, `-`). `Node` gains
`Raw(s)`, text `encode` writes as it is. The helpers are the new
std/xmlcodec, written once for every backend. Differences from Go are in
spec std 34.

## 2026-10-21: port: std/xml, Go's encoding/xml tokens and a tree

- Kind: port
- Commit: 2a2edc53
- Found by: survey (SOAP, SAML, sitemaps, TwiML, S3 bodies; decision 0314)
- Go reference: encoding/xml xml.go (Decoder: Token, RawToken, text, names, the HTML tables), marshal.go (EncodeToken, Indent) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/xml; internal/llvm/testdata/golden/xml_basic

New module: `tokens` and `raw_tokens` give Go's Decoder tokens, with
namespaces resolved and Go's errors. `parse` builds an element tree,
with `attr`, `child`, `children_named`, and `text`. `encode` writes it as
Go's Encoder does, and `escape` is EscapeText. `strict: false` is Go's
HTML leniency.
