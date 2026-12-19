# std/multipart changes

## 2026-12-18: security: Content-Disposition read as Go 1.26.12's mime/multipart does (task #2483)

- Kind: security
- Commit: this push
- Found by: task #2483 (Go 1.26.12 security fixes; Go issues 83243 and 83244, https://go.dev/issue/83243 and https://go.dev/issue/83244, name CVE-2026-97048 and CVE-2026-97049; go commit 96d7537b57)
- Go reference: mime/multipart multipart.go Part.parseContentDisposition and internal/mediatype/mediatype.go Parse, NextParam, ParseParams, DecodeExtValue (go1.26.12); multipart_test.go TestNameAccessors
- Change: `names` read Content-Disposition with `mime.parse_media_type`, joining RFC 2231 continuations (CVE-2026-97048: many unused continuation parameters allocated and joined; `name*=` decoded a name), and returned slices of the header value (CVE-2026-97049: a short name in a long header pinned the header in memory). It now uses mime.parse_content_disposition: strict Parse and ParseParams, no continuation join (`filename*0`/`filename*1` ignored, `name*=` ignored), `filename*` (US-ASCII or UTF-8) overrides a plain filename, malformed parameters or a repeated name/filename with a different value leave both empty; a name or file name more than 64 bytes shorter than the header is cloned.
- Test: std/multipart_test.xo "Content-Disposition name and filename as Go 1.26.12 reads them (TestNameAccessors)" (Go multipart_test.go), the PARSE/FORM bodies updated for the new `name*=` result; std/debug_test.xo "CVE-2026-97048: RFC 2231 continuations in Content-Disposition allocate no joined values" (heap_allocs 80103 before, 22 after; mem_peak 7,352,928 bytes before, 0 after) and "CVE-2026-97049: a short name does not pin the part header after parse" (two parses: 4,194,304 bytes more mapped before, 0 after); std/mime_test.xo ports Go's internal/mediatype tests (consume_test.go and mediatype_test.go); release eval 33-encodings against Go 1.26.12: 0 different
- Affected: every release up to v0.65.0 (all backends)
- Shipped in: not yet released
- Remote trigger: any client posting a multipart body whose part Content-Disposition has many RFC 2231 continuation parameters (CVE-2026-97048, memory) or a long header with a short name (CVE-2026-97049, memory)

## 2026-12-08: test: the last 15 mime/multipart tests cited (task #1769)

- Kind: test
- Commit: this commit
- Found by: task #1769 (gotestparity: 14 of 29 named, 15 missing)
- Go reference: mime/multipart formdata_test.go (ReadForm and its limits), multipart_test.go (TestBoundaryLine, TestRawPart, TestWriterBoundaryGoroutines)
- Test: three already run as the go_bodies.txt form rows (TestReadForm, TestReadFormWithNamelessFile, TestReadFormWithTextContentType); the // go: block at the end of std/multipart_test.xo cites the other 12 with reasons; gotestparity reports 29 of 29 named
- Shipped in: not yet released

The cites name what std/multipart lacks: a max_memory parameter and
accounting, a Reader with EOF state, temp-file spill and GODEBUG distinct
files, per-value/file/header limits as options, and quoted-printable
decoding (Part.data is always raw).

## 2026-12-04: test: Go's multipart test bodies, part for part

- Kind: test
- Commit: this commit
- Found by: task #1340 (std conformance with Go's own tests)
- Go reference: mime/multipart multipart_test.go (parseTests and the round trip, TestMultipart with the 1 MiB longLine, TestMultipartOnlyNewlines, TestVariousTextLineEndings, TestMultipartTruncated, TestLineContinuation, TestQuotedPrintableEncoding, TestNested, TestNoBoundary), formdata_test.go's ReadForm messages (go1.26.11)
- Test: std/multipart_test.xo "as Go's mime/multipart tests ..." with testdata/multipart/go_bodies.txt
- Shipped in: not yet released

All 41 bodies give Go's parts (name, filename, headers, data) or Go's
error, parsed whole and streamed 1, 7 and 4096 bytes at a time, and the
4 ReadForm messages give Go's values and files. No behavior change.

## 2026-11-16: feature: a streaming Writer

- Kind: feature
- Commit: this push
- Found by: task #109 (the partial Go row of std/multipart: streaming parts, multipart/mixed responses)
- Go reference: go1.26 mime/multipart writer.go (NewWriter, SetBoundary, CreatePart, CreateFormField, CreateFormFile, WriteField, Close, FileContentDisposition)
- Test: std/multipart_test.xo, Go's writer_test.go (TestWriter, TestWriterSetBoundary, TestSortedHeader, TestFileContentDisposition) and a part by part body equal to `write`'s, on arm64 and LLVM; Go backend goldens multipart_basic, multipart_reader, http_multipart_stream (TestGoldenGoParity)
- Timing: none (the bytes `write` wrote, now one call a part)

`writer(boundary)` and `Writer.create_part`, `create_form_field`, `create_form_file`, `write_field` and `close` give
the bytes Go's Writer writes at each step, so a body (a multipart/mixed response, a large upload) is sent part by part
instead of built whole; `file_content_disposition` is Go's FileContentDisposition. `write` is this Writer over whole parts
(its output is unchanged).

## 2026-11-16: fix: parse_form goes on after a skipped quoted-printable part where Go's ReadForm does

- Kind: fix
- Commit: this push
- Found by: internal/stdtest TestMultipartFuzz (task #90) seed 4 case 15785 (a nameless quoted-printable part with a bad byte, its data past 4,096 bytes)
- Go reference: mime/multipart partReader.Read (scans br.Peek(br.Buffered()), Peek(len+1) to fill), Part.Close (drains through the decoder), quotedprintable.Reader over bufio.NewReader (4,096 bytes)
- Test: internal/stdtest TestMultipartSkipQP (fails on the old std: the form was read; passes now; Go's ReadForm checks it); TestMultipartFuzz seeds 2 to 6, 20,000 bodies each, arm64 and llvm
- Timing: bench/perf/multipart parse unchanged on the Mac (0.09 s both; the windowed scan's partial-boundary search looks only at the window's tail, as Go's can only match there)
- Shipped in: not yet released

## 2026-11-13: security: a part's header is read in time linear in its fields

- Kind: security
- Commit: this push
- Found by: Lang 2's review of the std/http security fixes (decision 0616); no Go advisory (Go's textproto keeps a map)
- Test: std/multipart_test.xo "a part's header of many fields keeps every value in order (read linearly)"; measured on arm64: a 989 KB form of 10 parts of 9999 fields, 1364 ms before, 13 ms after
- Affected: every release up to 0.50.1 (all backends: parse, parse_form, Reader)
- Shipped in: not yet released
- Remote trigger: any client posting a multipart body to a route that parses it (a denial of service: CPU)

Each field of a part's header searched the keys found so far, so a part of up to the 10000 field limit cost time quadratic in its fields, about 1.4 s of CPU per MB of form. The fields are now recorded in order and grouped by key once; keys and values come out in the same order as before.

## 2026-11-13: security: a streamed reader's header line stops at the header limit while it is read

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2024-2599 (CVE-2023-45290)
- Go reference: net/textproto reader.go readLineSlice(lim) (the limit applied while the line is read), fixed in go1.22.1
- Test: std/multipart_test.xo "a streamed header line stops at the header limit while it is read" (fails before the fix: all 64 MiB read)
- Affected: releases with multipart.reader (decision 0310 phase 3) up to 0.50.1, all backends
- Shipped in: not yet released

`multipart.reader` read a part's header line until its newline whatever its length, copying what it had so far with each piece the source gave, and only then checked the 10 MiB header limit. A client streaming one long header line made the server hold and copy all of it (a denial of service class). The line now stops just past the limit, and a long line is gathered once instead of being copied again with each piece.

- Remote trigger: any client of a `handle_stream` route that reads a multipart body with `multipart.reader`.

## 2026-11-13: behavior: a malformed header's error quotes the line, as Go 1.26.2 and later

- Kind: behavior
- Commit: this push
- Found by: the Go 1.26.1 to 1.26.11 toolchain trial (owner item 9, 2026-11-13: TestGoldenGoParity's http_client_responses differed)
- Go reference: net/textproto readMIMEHeader (go1.26.11; go1.26.1 printed the text raw)
- Test: the multipart corpus regenerated with go1.26.11, on go, arm64, llvm
- Timing: none (error text only)
- Shipped in: not yet released

A part header's `malformed MIME header line` and `malformed MIME header initial line` errors show the line as a Go quoted string (`"Content-Type: a\x01b"`), the key still canonical.
## 2026-11-13: security: parse_form's header limit never goes below zero (GO-2026-6608)

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), against GO-2026-6608
- Go reference: net/textproto reader.go readMIMEHeader and mime/multipart formdata.go readForm (the fix for GO-2026-6608)
- Test: none fails before the fix (the result is the same "message too large"); std/multipart_test.xo's parse_form tests cover the limits
- Affected: every release up to 0.50.1, all backends
- Shipped in: not yet released

When fewer than 400 bytes of `parse_form`'s memory budget were left at the start of a part, the part's header lines were read with no length limit, as in Go before its fix. In Xo the form is already in memory (at most the server's 64 MiB body), so the cost was one extra copy of that line before the same "message too large" error. The limit is now clamped at zero.

- Remote trigger: a client posting a multipart form, with a bounded cost.

## 2026-11-11: fix: a bad header value's error shows the key canonical, as Go's

- Kind: fix
- Commit: this push
- Found by: decision 0598 stage 2
- Go reference: net/textproto (go1.26.1)
- Test: `xo test --std-module=multipart` (a regression test with Go 1.26.1's text); the multipart corpus on go, arm64, llvm
- Timing: none (header and DATA handling, not a hot path)
- Shipped in: not yet released

Go's readMIMEHeader canonicalizes a key in place before it checks the value, so `content-type: a\x01b` fails with `malformed MIME header line: Content-Type: a\x01b`; multipart showed the key as written. PartHead.header_values canonicalizes its name with std/textproto.canonical_key.

## 2026-11-10: feature: Reader, Go's multipart.Reader over a streamed body; merged, one implementation

- Kind: feature
- Commit: this push
- Found by: decision 0597 part 3 (std/native/http used the streaming parser through a std-internal `pub`)
- Go reference: mime/multipart NewReader, Reader.NextPart, Part.Read, Part.Header (go1.26.1)
- Test: std/multipart_test.xo (the reader against parse on every PARSE body at 1, 7 and 4096 bytes a read; a source error; header_values), golden multipart_reader on arm64, LLVM and Go; the multipart corpus on go, arm64 and llvm; native/http's tests; goldens http_form, http_multipart_stream, multipart_basic
- Shipped in: not yet released

`multipart.reader(src, boundary)` reads parts as the body arrives: `src` gives the next bytes, None at
the end, or its error's text; `next_part` is NextPart (a `PartHead`: name, filename, the first value of
each header, and `header_values` for all of one), `read(max)` is Part.Read. It is effect generic
(`Reader[fx]`), so `src` may read a connection. `http.BodyReader.multipart` uses it. A source error
in a part's headers is now that error (it ended the parts as Go's io.EOF before). std/multipart.xo holds
the bodies; the Go backend runs them too, generated into std/rt (std/rt_hosted.txt), in place of
std/rt/multipart.go over Go's package.

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/multipart's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-04: perf: the boundary search of parse is a vectorized find

- Kind: perf
- Commit: this push
- Found by: the twin bench/perf/multipart (parse 1.399 of Go; XO_PROF: read_part 84% of the profile)
- Go reference: mime/multipart's scanUntilBoundary (bytes.Index)
- Test: the multipart corpus and std tests (arm64, LLVM, Go backend); twincheck bench/perf/multipart
- Timing: bench/results/std-twin-multipart-udp-2026-11-04.md: parse 1.399 to 0.222 of Go (n=6), write 0.243
- Shipped in: not yet released

index_of searched with a byte loop that called has_prefix at every offset;
it uses Bytes.find now.

## 2026-10-21: fix: parse_form skips a bad quoted-printable part as Go does

- Kind: fix
- Commit: bc998b26
- Found by: differential test against Go (scripts/stdcorpus multipart, 1,500 generated bodies)
- Go reference: mime/multipart Part.Close and formdata.go readForm; mime/quotedprintable Reader over bufio (go1.26.1)
- Test: internal/stdtest/testdata/corpus/multipart; std/native/multipart_test.xo

A part without a form name that parse_form skips is drained through its
quoted-printable decoder, as Go's Close does: at a bad line the reader
stops after the read that held it, inside the part, and parsing goes on
from there (Go then reports `multipart: unexpected line in Next()`).
Natively the part was skipped to its boundary. 4 of 1,500 bodies differed.

## 2026-10-20: port: std/multipart, Go's mime/multipart in memory

- Kind: port
- Commit: 4de48c2e
- Found by: survey
- Go reference: mime/multipart/multipart.go, formdata.go, writer.go; net/textproto/reader.go readMIMEHeader; mime/quotedprintable/reader.go (go1.26.1)
- Test: std/native/multipart_test.xo (Go's results on 1,400 generated bodies); internal/llvm/testdata/golden/multipart_basic

New module: `parse`, `parse_form`, `write`, `form_data_content_type`, and
`random_boundary`, with Go's results, limits, and error texts on every
backend, and `Request.multipart_form` in std/http.
