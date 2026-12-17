# std/textproto changes

## 2026-12-16: lines read in linear time on wasm (task #2385)

- Kind: perf
- Commit: this push
- Found by: task #2385 (a gate's stdwasm step: the one_key scaling guard measured growth 65.9 against 24 on wasm)
- Test: the one_key scaling guard now passes under `xo test --backend=wasm`; internal/selfhost TestWasmStdTests runs std/textproto (failed before)
- Timing: Node on the Mac, a whole process reading 200,000 lines: read_line loop 8,826 ms before, 109 ms after; read_header 9,055 ms before, 161 ms after (50,000 and 100,000 lines: 522 and 2,041 ms before, flat after); native keeps its one find (a target branch: windows on native measured 1.021 to 1.057 of base on header); final ab-host header B/A 1.035 (95% 0.992 to 1.046, within noise, 4 rounds, host 2)
- Shipped in: not yet released

## 2026-12-14: Header.entries() walks keys and values in one pass (task #2215)

- Kind: perf
- Commit: this push
- Found by: task #2215 (bench/perf/textproto header was 1.040 of Go on host 1; keys() then values(key) per key canonicalizes and scans the keys again where Go ranges its map)
- Test: std/textproto_test.xo checks entries() against keys() and values(key) in order; internal/arm64 TestTextCost/textproto walks a 12 field header 2,000,000 times at 65.4G instructions against a 68G ceiling (the old walk is 71.2G)
- Timing: host 1 --ab B/A 0.948 wall (95% 0.945 to 0.97, 4 rounds); amd64 perf row header 0.615, worst 0.738
- Shipped in: not yet released

## 2026-12-08: test: Go's net/textproto tests run through std/textproto (task #1754)

- Kind: test
- Commit: this push
- Found by: task #1754 (gotestparity: 1 of 23 named, 22 missing, 1 case)
- Go reference: Go 1.26.11's net/textproto tests (canonicalHeaderKeyTests, the reader, writer, MIME header and multiple-values tests) through internal/goref/textproto
- Test: internal/stdtest/testdata/corpus/textprotorestgotests, 559 cases passing on arm64 and LLVM; gotestparity now reports 23 of 23 tests named. 20 tests run as rows; TestReadDotLines and TestReadDotBytes run their first block (their second call returns lines together with ErrUnexpectedEOF, which a std TextErr result cannot carry); TestReaderUpcomingHeaderKeys, TestReadMIMEHeaderAllocations and TestReadMIMEHeaderShortLimitLongLine are cited in the corpus header (an unexported function, allocation counts, an internal read limit)
- Timing: none
- Shipped in: not yet released

## 2026-12-05: the full reader API in the Go reference property (task #1505)

- Kind: test
- Commit: this push
- Found by: task #1505 (decision 0764 stage F)
- Go reference: net/textproto's ReadLine, ReadContinuedLine, ReadCodeLine, ReadResponse, ReadDotBytes, a DotWriter, and a MIMEHeader's Add, Set, Del, Get and Values, added to internal/goref/textproto's kinds
- Test: std/testing_test.xo "std/textproto answers as Go's net/textproto": 5000 cases on each of seeds 1 to 4 pass
- Timing: none
- Shipped in: not yet released

The reference now covers every check the retired harness made: each
reader op on generated line protocol text, the dot-encoded writer, and
header edits with Get and Values read at each step. Errors compare as
"err" (their texts are the table tests' concern); input is UTF-8, so the
harness's non-UTF-8 bytes remain in the committed corpus only. The
committed corpora and their generators stay. internal/stdtest/
textprotofuzz_test.go is removed.

## 2026-07-16: the textproto module

## 2026-12-04: test: a Go-reference property for net/textproto (task #1384)

- Kind: test
- Commit: this push
- Found by: task #1384 (Go-reference properties, decision 0764 item 7)
- Go reference: Go 1.26.11's net/textproto (CanonicalMIMEHeaderKey, TrimString, Reader.ReadMIMEHeader, Reader.ReadDotLines)
- Test: std/testing_test.xo "std/textproto answers as Go's net/textproto (reference internal/goref/textproto)": 5000 cases, seeds 1 to 4, each asking Go (internal/goref/textproto); all pass. It lives in std/testing_test.xo because std/textproto's own test file cannot import std/testing: this module's tests import std/multipart, which imports std/textproto (XO0604). Go's io.EOF after a field is Xo's Ok with header_truncated, as read_header documents
- Shipped in: not yet released

No behavior change.

## 2026-11-19: security: not affected by GO-2026-5039 and GO-2026-6608 (unescaped input in errors, MIME header memory limit)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #401), Go vulnerability database entries fixed after Go 1.26.0
- Go reference: net/textproto reader.go ReadCodeLine, readMIMEHeader and Error (Go 1.26.11, the fixes for GO-2026-5039 and GO-2026-6608)
- Change: none; Xo was not affected
- Measured: not applicable
- Test: std/textproto_test.xo "errors quote the input they show (GO-2026-5039)" (a guard; its texts match Go 1.26.11's for the same inputs)
- Affected: no release
- Shipped in: not yet released

Go put the server's bytes into errors unescaped, so a line with terminal escapes could rewrite what a log showed. Every Xo error that shows input already quotes it (`short response: "2\x1b[2J"`, a Code error's `550 "no\x1b[2J"`, `malformed MIME header: missing colon`), the same texts as Go's fix. GO-2026-6608's memory limit lives in `parse_form`, fixed in std/multipart on 2026-11-13 (std/changes/multipart.md); std/textproto reads bytes already in memory and has no limit of its own to bypass.

## 2026-11-16: perf: read_header copies only folded lines and builds its error only on failure

- Kind: perf
- Commit: this push
- Found by: the std Proven perf line (bench/perf/textproto header 1.18 of Go on the Mac)
- Go reference: net/textproto reader.go (readContinuedLineSlice, readMIMEHeader)
- Test: std/textproto_test.xo (27 passed); the textproto, mail, mailfuzz, multipart and smtp corpora (go, arm64, llvm); twincheck bench/perf/textproto; Mac header 191 to 156 ms (host 1 row to follow)
- Affected: none (no behavior change)
- Shipped in: not yet released

A header line that no continuation line follows is now returned as a trimmed view of the input, where each line was
copied into a builder; and read_header built its "malformed MIME header line" error, with a quoted copy of the line,
for every line before checking it, which it now does only when the line is bad.

## 2026-11-15: perf: canonical_key checks a key in one pass

- Kind: perf
- Commit: this push
- Found by: the std Proven perf line (bench/perf/textproto canonical 1.257 and header 1.308 of Go on linux/arm64 host 1)
- Go reference: net/textproto reader.go (CanonicalMIMEHeaderKey, validHeaderFieldByte, canonicalMIMEHeaderKey)
- Test: the textproto, mail, mailfuzz, multipart and smtp corpora (go, arm64, llvm); xo bench --ab on linux/arm64 host 1, 3 rounds: canonical 100.6 to 71.9 ms (0.715, about 0.90 of Go from 1.257); header within noise (0.992)
- Affected: none (no behavior change)
- Shipped in: not yet released

canonical_key now scans a key only until the first letter whose case changes (Go's CanonicalMIMEHeaderKey) and builds the rest while checking it, so a key is read once instead of a validity scan, a canonical check and a copy; a header line's key that is already canonical is no longer copied; a field byte is tested against two 64 bit masks instead of a chain of comparisons, and the canonical form skips the UTF-8 check of its output, which is ASCII by construction.

## 2026-11-13: security: read_header is linear in the number of fields

- Kind: security
- Commit: this push
- Found by: the std/http security review (decision 0616), an extra finding (Go's ReadMIMEHeader keeps a map and is linear)
- Test: std/textproto_test.xo "read_header groups interleaved and repeated keys in first-seen order, also at 50000 fields"; measured on arm64: 40000 repeated fields 5771 ms before, 3 ms after
- Affected: every release up to 0.50.1 (all backends); reached by std/mail, std/multipart and std/smtp on untrusted input
- Shipped in: not yet released

read_header added each field to the Header it was building by searching the keys found so far and copying the lists, so a header block of many fields cost time quadratic in their number (a denial of service for a program reading mail or multipart headers it did not write). It now records the fields in order and groups them by key once at the end; keys and values come out in the same order as before.

## 2026-11-13: behavior: protocol errors quote the line, as Go 1.26.2 and later

- Kind: behavior
- Commit: this push
- Found by: the Go 1.26.1 to 1.26.11 toolchain trial (owner item 9, 2026-11-13: TestGoldenGoParity's http_client_responses differed)
- Go reference: net/textproto reader.go (readCodeLine, ReadCodeLine, readMIMEHeader) and textproto.go (Error.Error: `%03d %q`) (go1.26.11; go1.26.1 printed the text raw)
- Test: the textproto corpus regenerated with go1.26.11, on go, arm64, llvm
- Timing: none (error text only)
- Shipped in: not yet released

`malformed MIME header line`, `malformed MIME header initial line`, `short response`, `invalid response code` and `unexpected multi-line response` show the line as a Go quoted string (`": v"`, a control byte as `\x01`), and a reply's error reads `550 "5.1.1 no such user"`, as Go's net/textproto does since its quoting fix. A program that matched the old text must match the quoted one.

## 2026-11-11: feature: std/textproto, Go's net/textproto over bytes in memory

- Kind: feature
- Commit: this push
- Found by: the std audit of 2026-11-11 (bench/results/std-audit-2026-11-11.md, second gap), decision 0598
- Go reference: net/textproto reader.go, header.go, writer.go, textproto.go (go1.26.1)
- Test: `xo test --std-module=textproto` (native, LLVM; Go's reader, header and writer tests); the textproto corpus on go, arm64, llvm (400 keys, 1500 header blocks, 1200 replies, 1000 dot blocks against Go)
- Timing: none yet (no caller; stage 2 measures multipart with `--ab`)
- Shipped in: not yet released

A new merged, pure module: canonical_key, trim, Header (every value, field order), Reader (read_line, read_continued_line, read_header, read_code_line, read_response, read_dot_bytes, read_dot_lines, rest) and dot_encode, with Go's error texts (TextErr). spec/std.md 77.

## 2026-11-11: fix: trim strips carriage return and line feed (Go's TrimString)

- Kind: fix
- Commit: this commit
- Found by: the resolved std API coverage check: the new HEADER_OPS and TRIMS corpus tables
- Go reference: net/textproto textproto.go TrimString, isASCIISpace (go1.26.1)
- Test: testdata/corpus/textproto TRIMS (against Go's TrimString)
- Shipped in: not yet released

`trim` stripped spaces and tabs only. Go's TrimString strips ASCII space, tab, carriage return and line feed from both ends.

## 2026-11-16: fix: spaces at the end of the input after a line are EOF, and reply line errors quote the line's bytes

- Kind: fix
- Commit: this commit
- Found by: azure-1 (TestTextprotoFuzz, task #115: net/textproto go1.26.11 against std/textproto)
- Go reference: net/textproto reader.go readContinuedLineSlice (a continuation's readLineSlice error is returned), parseCodeLine and readCodeLine (%q of the line's string)
- Test: native/textproto "spaces at the end of the input after a line are io.EOF, as Go's readLineSlice there", "a reply line's errors quote its bytes, as Go's %q"
- Shipped in: not yet released

`read_continued_line` (and so `read_header`) on a line followed by spaces or tabs at the end of the input returned the line;
Go's continuation read there is io.EOF, which ReadContinuedLine returns and ReadMIMEHeader returns with the fields before it
(the field in progress dropped). `read_code_line` and `read_response` quoted a reply line's lossy text in their errors
(U+FFFD for each invalid byte), where Go's `%q` of the line shows `\xHH`; they now quote the line's bytes.
