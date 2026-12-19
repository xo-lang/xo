# std/mime changes

## 2026-12-18: security: the strict internal/mediatype parser for multipart Content-Disposition and http Content-Type (task #2483)

- Kind: security
- Commit: this push
- Found by: task #2483 (Go 1.26.12 CVE-2026-97048; Go issue 83243, https://go.dev/issue/83243, names the CVE; go commit 96d7537b57)
- Go reference: internal/mediatype/mediatype.go Parse, NextParam, ParseParams, DecodeExtValue (go1.26.12), which mime/multipart and net/http use; mime/mediatype.go ParseMediaType keeps the RFC 2231 continuation join
- Change: `parse_media_type` keeps Go's `mime.ParseMediaType` behavior. std/mime.xo now holds the ported internal/mediatype strict parser (parse_media_type_prefix, next_media_param, parse_params with MediaParam, decode_ext_value, percent_hex_bytes) and parse_content_disposition for mime/multipart; std/multipart and std/native/http use it (CVE-2026-97048: no continuation joining or allocation in those callers).
- Test: std/mime_test.xo ports the tests of Go 1.26.12 internal/mediatype: "Go 1.26.12 mediatype consume_token (TestConsumeToken)", "consume_value (TestConsumeValue)", "consume_media_param (TestConsumeMediaParam)", "Parse and NextParam (TestParseAndNextParam)", "DecodeExtValue (TestDecodeExtValue)" and "ParseParams (TestParseParams)"; the existing Go mime RFC 2231 tables still pass (parse_media_type unchanged)
- Shipped in: not yet released

## 2026-12-04: test: encoded words in the Go reference property (task #1415)

- Kind: test
- Commit: this commit
- Found by: task #1415, after its media type, format, sniff and extension items were found covered by the property of task #816
- Go reference: mime/encodedword.go (go1.26) WordEncoder.Encode, WordDecoder.Decode and DecodeHeader
- Test: std/testing_test.xo "std/mime parses, formats, sniffs and looks up types as Go's mime and net/http" (internal/goref/mime kinds wenc, wdec and hdec; 300 and 2000 cases with --ref pass)
- Shipped in: not yet released

The property asked Go's mime for ParseMediaType, FormatMediaType, DetectContentType and the builtin type table; the RFC 2047 encoded words were only in module tests. It now also asks WordEncoder.Encode (Q and B, five charsets, text with a tab, non-ASCII and long enough to split), WordDecoder.Decode and DecodeHeader (adjacent words, text between them, white space, an unhandled charset, broken base64 and Q escapes), one word or header in three with a byte changed or cut. A change inside a Q escape or a base64 body can decode to bytes that are not UTF-8; Go keeps them and a Str cannot (decision 0259), so the reference maps its decoded text through Xo's rule, one U+FFFD for each byte that does not start a valid rune (std/mime's to_text; Go's strings.ToValidUTF8 replaces a whole run, which would not match).

## 2026-12-04: test: Go's encoded word and media type tables, row for row

- Kind: test
- Commit: this commit
- Found by: task #1340 (std conformance with Go's own tests)
- Go reference: mime encodedword_test.go (encodeTests, lengthTests, decodeWordTests, decodeHeaderTests), mediatype_test.go (parseMediaTypeTests with RFC 2231, badMediaTypeTests, formatTests) (go1.26.11)
- Test: std/mime_test.xo "as Go's mime tests ..." with testdata/mime/go_tables.txt
- Shipped in: not yet released

Every row a Str can hold matches Go: 10 encodings, 5 length rows, 13
words, 28 headers, 83 media types, 13 bad media types (error text) and
19 formats that also parse back. Not compared: 5 encode rows whose source
is raw bytes (Latin-1, 0x80 runs), since encode_word takes a Str, and the
type Go returns beside a bad parameter's error, which MimeErr does not
carry. No behavior change.

## 2026-12-04: test: Go's TestExtensionsByType2 table as a module test

- Kind: test
- Commit: this commit
- Found by: task #1290 (test gaps; the PARSE and FORMAT tables already carried mediatype_test.go)
- Go reference: mime/type_test.go TestExtensionsByType2 (go1.26.11)
- Test: std/mime_test.xo "go extensions_by_type: the builtin types and their extensions (TestExtensionsByType2)"
- Shipped in: not yet released

The 45 builtin types and their sorted extensions answer as Go's, and an
unknown type has no extensions and no error. TestTypeByExtension's and
TestExtensionsByType's local and system mime.types setup has no counterpart
(the module's table is builtin), and TestExtensionsByTypeCase is local data.

## 2026-11-24: fix: split UTF-8 sequences join, and a continued value that is not UTF-8 is dropped (b85)

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, bug b85 (task #871)
- Go reference: mime WordDecoder.DecodeHeader and ParseMediaType's continuation buffer (Go 1.26)
- Change: `decode_header` writes a UTF-8 word's bytes as they are and makes text of the whole result once; `parse_media_type` joins an RFC 2231 value's sections as bytes, then drops the value if they are not UTF-8
- Test: std/mime_test.xo "a UTF-8 sequence split across encoded words or RFC 2231 sections joins, and a value that is not UTF-8 is dropped whole (b85)" (fails before, passes after); std/testing's mime property test against Go passes, 3,000 cases
- Shipped in: not yet released

`=?utf-8?q?=C3?= =?utf-8?q?=A9?=` decoded to two U+FFFD (each word
was made text alone); it is now "é", as Go's. `title*0*=utf-8''%CA9`
kept `title` with the bad section left out (empty, or "x" with a
`title*1=x`); the whole value is now dropped, as the single section
form `title*=` already was, and as spec std.md says. A sequence split
across sections (`%C3` then `%A9`) now joins.

## 2026-11-24: fix: format_media_type is linear in its parameters (b81)

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, bug b81 (task #871)
- Go reference: mime FormatMediaType (Go 1.26), which sorts the attributes
- Change: past 16 parameters `format_media_type` sorts the (attribute, value) pairs once (`sort_by`) instead of inserting each in order
- Measured: the eval repro, 40,000 parameters, 0.67 s user before and 0.00 s after (Mac Studio, arm64)
- Test: std/mime_test.xo "format_media_type of 160,000 parameters takes linear time, in order (b81)" (fails its 2 s budget before, passes after)
- Shipped in: not yet released

The insertion sort that orders a few parameters without a second map
lookup was quadratic in their count, so a proxy formatting a peer's
Content-Type with many parameters spent seconds on it. Output is
unchanged.

## 2026-11-20: fix: decode_header is linear on wasm too

- Kind: fix
- Commit: this push
- Found by: task #559, the lead's tier 918 stdwasm step ("the test did not finish within 1m0s of real time" on host 4)
- Go reference: mime encodedword.go WordDecoder.DecodeHeader (Go 1.26.11)
- Change: `decode_header_by` keeps an offset into the header instead of re-slicing its rest after each encoded word
- Measured: wasm (Node, Mac) mime module 12 tests in 3.55 s; before, the GO-2026-5038 test passed 60 s (n = 20,000 0.76 s, 40,000 2.59 s: quadratic)
- Test: std/mime_test.xo "decode_header on many invalid encoded words is linear (GO-2026-5038)" under `xo test --backend=wasm` (fails before, passes after)
- Affected: wasm builds since 2026-11-19 (not released)
- Shipped in: not yet released

The 2026-11-19 entry's linear claim held only natively: a wasm Str slice
copies (decision 0330 makes slices views on arm64, x86 and LLVM only), so
`h = h[end..]` per word copied the rest of the header each time. The loop
now finds `=?`, `?` and `?=` from an offset (`find_from`) and slices only
the pieces it writes; native output and speed are unchanged.

## 2026-11-19: security: not affected by GO-2026-5038 (quadratic decode_header on invalid encoded words)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #401), Go vulnerability database entries fixed after Go 1.26.0
- Go reference: mime encodedword.go WordDecoder.DecodeHeader (Go 1.26.11, the fix for GO-2026-5038)
- Change: none; Xo was not affected
- Measured: not applicable
- Test: std/mime_test.xo "decode_header on many invalid encoded words is linear (GO-2026-5038)" (a guard; it passes before and after)
- Affected: no release
- Shipped in: not yet released

Go rescanned the rest of the header after each invalid encoded word, so many invalid words cost quadratic time. `decode_header_by` already continues past an invalid word as Go's fixed loop does; 200,000 invalid words come back unchanged in linear time.

## 2026-11-18: perf: parse_media_type copies less

- Kind: perf
- Commit: this push
- Found by: task #271 (std/evidence/mime/perf.md: parse 1.179 of Go's mime.ParseMediaType wall on linux/arm64 host 1, 2026-11-15)
- Go reference: go1.26 mime/mediatype.go ParseMediaType, consumeValue
- Test: mime module test "quoted values: a view without a backslash, unescaped with one, errors when unterminated or broken by CR or LF"; the go parse_media_type cases
- Timing: Mac, bench/perf/mime parse 40,000,000 values: 4.27 s to 3.75 s user (3 runs each)
- Shipped in: not yet released

A quoted parameter value was copied byte by byte into a builder; one with
no backslash is now a view of the input (a long input's values are still
copied out, decision 0330). The RFC 2231 pass, which listed the
continuation map's entries, is skipped when no parameter name has a `*`.

## 2026-11-16: feature: decode_word_with and decode_header_with (Go's WordDecoder.CharsetReader)

- Kind: feature
- Commit: this push
- Found by: task #89 (std Proven; scripts/stdaudit/map.txt mime.WordDecoder.CharsetReader gap row)
- Go reference: go1.26 mime/encodedword.go (convert: the charset in lower case to CharsetReader, its error returned)
- Test: std/mime_test.xo, Go's TestCharsetDecoder and TestCharsetDecoderError, arm64, llvm and go (mime corpus unchanged)
- Timing: none (decode_word and decode_header take the same path; the reader runs only for another charset)
- Shipped in: not yet released

## 2026-11-16: feature: quoted-printable, qp_encode and qp_decode (Go's mime/quotedprintable)

- Kind: feature
- Commit: this push
- Found by: task #89 (std Proven; scripts/stdaudit/map.txt quotedprintable gap row)
- Go reference: go1.26 mime/quotedprintable reader.go and writer.go (ported, BSD-3-Clause); its 4096 byte bufio limit on a line kept
- Test: std/mime_test.xo (Go's TestReader and testWriter tables, a round trip, the line limit); corpus internal/stdtest/testdata/corpus/qp (scripts/stdcorpus qp.go: 412 decodes and 204 encodes of random inputs against Go's package, 12 and 6 of them lines past 4090 bytes), arm64, llvm and go
- Timing: bench/perf/mime against Go's package, host 1, xo bench --ab 15 rounds, Xo / Go wall: qpenc 0.856 (0.782 to 0.895; 2.08 before plain runs went out as slices instead of a byte at a time through a line buffer), qpdec 0.262 (Go allocates a Reader and its bufio buffer a pass), none 1.12 (about 1 ms); max RSS 0.08. std/mail and std/multipart keep their own decoders
- Shipped in: not yet released

## 2026-11-15: feature: RFC 2047 encoded words

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): mime.* (WordEncoder, WordDecoder)
- Go reference: mime encodedword.go (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mime (scripts/stdcorpus mime): Go's encodedword_test.go inputs plus 60 seeded random strings encoded in 3 charsets and both encodings, 25 words and 82 headers decoded, all against Go (go, arm64, llvm)
- Shipped in: not yet released
- Timing: none

`encode_word(s, charset:, encoding:)`, `decode_word(word)` and
`decode_header(header)`, Go's WordEncoder.Encode, WordDecoder.Decode and
DecodeHeader with no CharsetReader. std/mime keeps its own base64 error
offset walk, since on the Go backend it is compiled without std/base64.

## 2026-11-10: internal: std/mime merged, and the Go backend runs the Xo port

- Kind: internal (behavior on the Go backend)
- Commit: this push
- Found by: decisions 0588 (one file per module) and 0597 part 3 (one implementation)
- Go reference: mime (ParseMediaType, FormatMediaType, TypeByExtension, ExtensionsByType) and net/http sniff.go (go1.26.1), unchanged
- Test: the mime and mimefuzz corpora on go, arm64 and llvm; `xo test --std-module=mime` on native and llvm; TestGoldenGoParity and TestGoldenRun http_form, http_multipart_stream, http_serve_content, http_gzip*
- Shipped in: not yet released

std/mime.xo holds the bodies (std/native/mime.xo is gone). The Go backend no longer calls Go's mime
package through hand written std/rt/mime.go: scripts/stdgen generates the Xo port into std/rt
(std_gen_mime.go, listed in std/rt_hosted.txt), which std/rt's http calls, so every backend runs one
implementation. Results unchanged on the corpora.

## 2026-11-04: perf: the content sniffing table is data

- Kind: perf (size)
- Commit: this push
- Found by: the wasm component size breakdown (decision 0447 queue, component size): `const[mime.SIGS]` was 6,279
  bytes of a hello component's code, its 51 enum literals built one by one
- Go reference: net/http sniff.go's sniffSignatures (same table, same order)
- Test: the mime module's tests (`xo test --std-module=mime`, Go's DetectContentType cases), TestWasm* goldens
- Size: a wasm hello component 318,749 to 315,164 bytes (-3,585)
- Shipped in: not yet released

`SIGS` is decoded once from `SIG_DATA`, one Bytes literal of 555 bytes
(a kind, a length, the pattern and mask, a content type index per
record), and `SIG_TYPES`, one literal split at its newlines; the
signatures, their order and detect_content_type's results are unchanged.

## 2026-11-04: perf: format_media_type scans each token once and sorts parameters by one walk

- Kind: perf
- Commit: this push
- Found by: bench/perf/mime format 1.31 of Go's wall (std-twin rows)
- Go reference: mime.FormatMediaType (sorts the parameter names, checks isToken and needsEncoding)
- Test: the mime corpus (arm64, LLVM, Go backend) and `xo test --std-module=mime`
- Timing: host 1 A/B format 0.625 of before (0.605-0.652, n=6), about 0.82 of Go's wall
- Shipped in: not yet released

Each type, attribute and value is classified in one scan (token and lower case, or token and needs encoding), and the parameters are collected in one walk of the map with an insertion sort, in place of `keys().sort()` and a hashed lookup per key.

## 2026-11-03: perf: format_media_type writes a lower case token as it is

- Kind: perf
- Commit: this commit
- Found by: bench/perf/mime format 1.31 of Go's wall on host 1 (bench/results/std-twin-rows-2026-11-03.md)
- Go reference: mime mediatype.go FormatMediaType, strings.ToLower (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mime and mimefuzz (go, arm64, LLVM), TestMimeFuzz

The type, subtype and attribute names are written as they are when they have no upper case letter (they are
tokens, so ASCII), where `to_lower()` copied them. Xo / Go wall of format: 1.313 to 1.284 (quiet `xo bench
--ab`, host 1, 15 rounds).

## 2026-10-28: perf: format_media_type escapes a quoted value in one pass

- Kind: perf
- Commit: this commit
- Found by: bench/perf/mime format at 1.204x Go (measured on main 55af0adc5)
- Go reference: mime.FormatMediaType (one loop over the value, a backslash before each `"` and `\`) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mime (go, arm64, LLVM); twincheck's checksums agree on none, parse, format, ext, detect

A parameter value that is not a token is written quoted in one pass, the
runs between `"` and `\` copied whole, where two replace calls each
scanned and copied it. Output is unchanged. Quiet --ab, 15 rounds, the
parent's std as A: format wall 0.961 (0.938 to 0.991); Xo / Go about 1.16 (estimate: 1.204 x 0.961), from 1.204, instructions 0.953.

## 2026-10-27: perf: detect_content_type makes a type only on a match

- Kind: perf
- Commit: this commit
- Found by: bench/perf/mime, the std Go twin (detect 1.22x Go; 30% in releasing the empty Str each signature that did not match returned)
- Go reference: net/http sniff.go DetectContentType (go1.26.1)
- Test: internal/stdtest mime corpus; bench/perf/mime twincheck

Each signature's test returns a Bool and the content type is made once,
for the signature that matched. Quiet --ab, 15 rounds: detect wall 0.723
against the parent, 0.885x Go.

## 2026-10-26: perf: detect_content_type matches by offset over constant signatures; type_by_extension is a match

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 2's twin against Go's mime and net/http (bench/perf/mime, std-go-timing-audit)
- Go reference: net/http sniff.go (DetectContentType, sniffSignatures) and mime.TypeByExtension's builtin table
- Test: internal/stdtest/testdata/corpus/mime (go, arm64, LLVM); std/native/mime_test.xo: builtin_type answers every BUILTIN pair; twincheck bench/perf/mime agrees on none, parse, format, ext, detect
- Timing: bench/perf/mime (200,000 passes each), quiet --ab, Xo / Go wall: detect 8.26 to 1.22, ext 5.45 to 0.76, format 1.23 and parse 1.05 unchanged, none 0.67

The signatures are a constant (sigs() built the list, and every HTML
pattern's Bytes, on each call) and are matched by offset into the data
(each HTML pattern sliced a copy of the data from its first non space
byte). type_by_extension is a match generated from BUILTIN (it walked the
list of pairs twice), and an extension with no upper case or non ASCII
byte skips the lowered pass.

## 2026-10-22: perf: parse_media_type copies its tokens of a long value

- Kind: perf
- Commit: 4438a0bf0
- Found by: memory probe (300 values of 1 MiB, one kept token: 318 MB retained)
- Go reference: mime/mediatype.go ParseMediaType (go1.26.1)
- Test: internal/llvm/testdata/golden/views_parsers (arm64, LLVM, go)

Slices are views (decision 0330), so a kept kind or parameter of a long media
type held all of it. Over 4 KiB the kind, names and values are copied: 318 MB
to 6 MB in the probe; shorter values keep slices (copying every token is
+14.7% instructions on a three parameter type, copying only long values
+1.4%; bench/results/views-parsers-clone-2026-10-22.md).

- Kind: perf
- Commit: 2e840b6f
- Found by: XO_PROF=cpu (is_tspecial's fifteen comparisons per byte were 23% of parse_media_type)
- Go reference: mime/grammar.go isTokenChar (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mime (go, arm64, LLVM)

`is_token_char` reads a 256 byte table instead of comparing against the
fifteen tspecials. 200,000 parses of a media type with three parameters,
median of 5, native arm64: 105 ms to 87 ms (Go's package 54 ms). Results are
the same.

## 2026-10-21: fix: detect_content_type finds MP4 on the Go backend

- Kind: fix
- Commit: f72d02b2
- Found by: differential test against Go (scripts/stdcorpus mime: 2,500 media types, 600 formats, 1,500 sniffed prefixes)
- Go reference: net/http/sniff.go mp4Sig (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mime

The Go backend's copy of Go's sniffer had its MP4 brand literal renamed
along with the identifiers (`"mimeMP4"` for `"mp4"`), so MP4 data was
`application/octet-stream` there. The native backends were right.

## 2026-10-20: port: std/mime, Go's media types, extension table, and content sniffing

- Kind: port
- Commit: 4bdf96d7
- Found by: survey
- Go reference: mime/mediatype.go, mime/type.go, net/http/sniff.go (go1.26.1)
- Test: std/native/mime_test.xo (Go's results on mediatype_test.go's inputs, random strings, and sniff_test.go's table); internal/llvm/testdata/golden/mime_basic

New module: `parse_media_type`, `format_media_type`, `type_by_extension`,
`extensions_by_type` (Go's builtin table only), and `detect_content_type`,
with Go's results and error texts on every backend.
