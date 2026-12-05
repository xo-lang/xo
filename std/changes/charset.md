# std/charset changes

## 2026-12-05: UTF-8's boundary bytes in the Go reference property (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the corpus fuzz harness's TestCharsetFuzz retired)
- Go reference: golang.org/x/text and the WHATWG UTF-8 decoder (internal/goref/charset), unchanged
- Test: std/charset_test.xo "std/charset answers as golang.org/x/text ...": 5000 cases on each of seeds 1 to 4 pass
- Timing: none
- Shipped in: not yet released

Half the decoded inputs now draw from the corpus generator's UTF-8 edge alphabet (continuation edges, the narrowed leads E0, ED, F0, F4, bytes no UTF-8 holds), which uniform bytes seldom combine. internal/stdtest's TestCharsetFuzz and its stdproven line are removed; the committed corpus stays.

## 2026-12-05: speed: the multibyte tables are Bytes literals

- Kind: change (speed and build memory; no API or behavior change)
- Commit: this commit
- Found by: task #1521 (task #1509 traced the growth of the build-each heap test's first pass to 6e26dfbdd6, whose 140,000 (Int, Int) table tuples every program importing std/charset parsed: 454 MB at check.dirs for a std/asn1 program against 75 MB for std/base64)
- Change: the decode tables of Shift JIS, EUC-KR and GBK are direct Bytes tables (128 rows of 256 two byte runes, read by `dir_get`, no search); GB18030 decodes its one and two byte codes with GBK's table (scripts/charsettables checks they agree); the encode and four byte range tables are Bytes of six bytes a pair, searched as before. scripts/charsettables writes the new layout and reproduces every table
- Measure: ab-host origin/main (42abbeee3f) vs 85c7828e9a, name charsetdecode: wall 68.37 ms to 42.29 ms (B/A 0.619, 95% interval 0.51 to 0.636, 6 rounds); a packed table searched for decode instead measured B/A 1.497 and was dropped. check.dirs heap of a program importing std/charset over one importing std/base64: 176 MB to 8 MB (Mac)
- Test: cmd/xo TestCharsetParseHeap (budget 40 MB over std/base64; fails with the tuple tables at 176 MB); the x/text reference property and every charset test pass unchanged
- Shipped in: not yet released
## 2026-12-05: speed: multibyte decode and encode copy ASCII runs

- Kind: change (speed; no API or behavior change)
- Commit: this commit
- Found by: task #1469 (the decode of a mixed Shift JIS text spent 81% of its samples in the per-byte binary search of mb_get)
- Change: `decode_mb` copies a run of bytes below 0x80 as it is, all four multibyte codecs mapping 0x00 to 0x7F to themselves (x/text's decoders do the same); `encode_mb` and `encode_mb4` write an ASCII rune directly. The binary search runs per multibyte character only.
- Measure: ab-host origin/main vs ds-1-1469, name charsetdecode, the new bench/perf/charsetdecode program (20 + 20 + 20 decodes of 1 MiB): wall 584.4 ms to 69.09 ms (B/A 0.118, 95% interval 0.113 to 0.122, 4 rounds, Linux aarch64); max rss unchanged at 17644 KiB
- Test: a time-budget test in std/charset_test.xo decodes 20 MiB of Shift JIS under 150 ms (about 25 ms on the host with the change, 190 ms without); the x/text reference property is unchanged and passes at 5000 cases on seeds 1 to 4
- Shipped in: not yet released
## 2026-12-05: feature: GB18030

- Kind: feature
- Commit: this commit
- Found by: task #1468 (follow-up to #1457, which left the four byte plane out)
- Go reference: golang.org/x/text v0.42.0 encoding/simplifiedchinese.GB18030; the one and two byte planes as GBK, the four byte plane as x/text's pointer arithmetic plus its range table (207 ranges, probed by scripts/charsettables: every pointer below 39420 and every rune, with attribution as in #1457)
- Change: `Charset` gains `Gb18030` and the "gb18030" label; `decode` follows x/text's four byte rules (a short or malformed sequence fails at its lead, one byte read), `encode` uses the one and two byte tables and then the ranges and linear planes, U+20AC as A2E3
- Test: x/text's simplifiedchinese all_test.go GB18030 vectors (decodes across the four byte windows and the U+FFFD rules, the U+0081..U+10000 plane string, the poem, the euro), a round trip with a supplementary character, the label; the reference property includes gb18030 at 5000 cases on each of seeds 1 to 4; the corpus label list gained "gb18030" and the 12 corpus tests pass
- Timing: none measured; the four byte path adds a binary search over 207 ranges to the GBK path
- Affected: a program matching `Charset` without a wildcard arm must name the new variant; no existing behavior changed
- Shipped in: not yet released
## 2026-12-05: feature: Shift JIS, EUC-KR and GBK

- Kind: feature
- Commit: this commit
- Found by: task #1457 (std/charset: the multibyte encodings x/text has)
- Go reference: golang.org/x/text v0.42.0 encoding/japanese (ShiftJIS), encoding/korean (EUCKR) and encoding/simplifiedchinese (GBK); scripts/charsettables probes those encoders (every 1 and 2 byte sequence decodes, every rune encodes and decodes back) into sorted Xo tables instead of copying their private tables
- Change: `Charset` gains `Sjis`, `EucKr` and `Gbk`, with the WHATWG labels x/text accepts; `decode` fails at the first byte x/text's decoder would replace and `lossy` writes the replacement there, with each codec's own invalid byte rules (shift_jis and euc-kr read an ASCII byte again, gbk reads any byte outside its trail ranges again); `encode` fails at the byte of a character the codec cannot hold. GB18030 arrived in task #1468, with its four byte plane as ranges
- Test: `xo test --std-module=charset` 17 passed, 6 new: x/text's japanese/korean/simplifiedchinese all_test.go non-repertoire cases, the labels, round trips, and a reference property (`internal/goref/charset`, extended with the three codecs and a strict kind) at 5000 cases on each of seeds 1 to 4; the charset corpus's label test now expects the three labels to resolve (regenerated, `go run ./scripts/stdcorpus charset`, 12 tests pass)
- Timing: Mac arm64, 20 decodes of a 1 MiB Shift JIS stream (18 M characters): 0.20 s with `std/charset`, 0.05 s with x/text's decoder in Go, about 4x (binary search over the probed tables)
- Affected: a program matching `Charset` without a wildcard arm must name the three new variants; no existing behavior changed
- Shipped in: not yet released

## 2026-12-04: test: a Go reference property for decoding and encoding

- Kind: test
- Commit: this commit
- Found by: task #1421 (a Go reference property for std/charset against golang.org/x/text/encoding)
- Go reference: golang.org/x/text v0.43.0 encoding/unicode (UTF-16 with IgnoreBOM and UseBOM), encoding/charmap (ISO8859_1, Windows1252), and the WHATWG Encoding Standard's UTF-8 decoder, as scripts/stdcorpus/charsetoracle applies them (the same rules the committed corpus is measured against: Go's utf16.Decode for UTF-16, and the Encoding Standard's five windows-1252 bytes Microsoft left unassigned)
- Test: std/charset_test.xo, 11 tests: one reference property; `xo test --std-module=charset` 11 passed; `xo test --std-module=charset --fuzz --ref` 5000 cases on each of seeds 1 to 4 pass
- Shipped in: not yet released

internal/goref/charset decodes random bytes and encodes random texts in
the module's six charsets both ways: a decode is compared with lossy
(x/text and the Encoding Standard replace, they never refuse), an encode
either matches the bytes or both refuse a character the charset cannot
hold. The module's Charset has no Shift JIS, EUC-KR or GBK, so they are
not part of the property. No std/charset behavior changed.

## 2026-12-04: fix: lossy UTF-8 decode writes one U+FFFD per maximal subpart

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.58 evaluation via xw ask #656, and x/net/html/charset's TestDecode row
- Go reference: golang.org/x/net v0.60.0 html/charset and x/text's UTF-8 decoder (the WHATWG Encoding Standard); Go's range over a string gives one U+FFFD per byte instead
- Test: std/charset_test.xo "as x/net/html/charset TestDecode: an ill-formed UTF-8 sequence is one U+FFFD per maximal subpart" (fails before: "R\xC3\xA9s\xE1\x80um\xC3\xA9" gave two U+FFFD for E1 80)
- Shipped in: not yet released

`decode(..., lossy: true)` replaced each invalid UTF-8 byte with U+FFFD, as
Go ranges over a string. It now replaces each maximal subpart of an
ill-formed sequence with one U+FFFD, as the WHATWG Encoding Standard and
x/net/html/charset decode it: E1 80 followed by "u" is one U+FFFD then "u",
where Go's decoder gives two. Valid input decodes unchanged, and the
non-lossy error offset is the subpart's first byte.

## 2026-12-04: test: x/net/html/charset's decode and encode tables as module tests

- Kind: test
- Commit: this commit
- Found by: task #1287 (test gaps; the corpus carries generated decode tables but not x/net's named cases)
- Go reference: golang.org/x/net v0.60.0 html/charset charset_test.go TestDecode, TestEncode
- Test: std/charset_test.xo "as x/net/html/charset TestDecode/TestEncode" (three tests)
- Shipped in: not yet released

The decode and encode tables for the charsets the module supports (UTF-8,
UTF-16LE and -BE, latin1, ASCII, windows-1252) round trip, every label
resolves in either case and an unknown one does not. The module has no
DetermineEncoding or NewReader, so x/net's sniffing, meta and XML tests are
not ported; an xw ask (#656) reports that lossy UTF-8 decode replaces each
bad byte instead of Go's maximal subpart, so that case is left out.

## 2026-11-16: perf: decode builds its Str without a second UTF-8 check

- Kind: perf
- Commit: this push
- Found by: task #88, the w1252_decode row of bench/perf/charset over 1.05 (a profile: the to_str check was 28% of the decode)
- Go reference: golang.org/x/text/encoding/charmap and unicode decoders (they return the bytes they wrote, unchecked)
- Test: internal/stdtest/testdata/corpus/charset and std/charset_test.xo (decode of every byte and of invalid UTF-16 against x/text)
- Timing: bench/perf/charset w1252_decode 1.27 of Go before, 0.87 to 0.93 after (Mac, three runs); the other rows 0.61 to 0.83 (host 1 row to follow)

`decode` wrote every rune it made as its UTF-8 encoding (U+FFFD for
what is invalid) and then checked the result as UTF-8 again. It now
takes the bytes as they are. The results are the same.

## 2026-11-15: feature: UTF-8 steps from the end and stream checks (Go's utf8 DecodeLastRune, DecodeLastRuneInString, FullRune, FullRuneInString, RuneStart)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655)
- Go reference: unicode/utf8 utf8.go (go1.26.1)
- Test: internal/stdtest/testdata/corpus/charset (scripts/stdcorpus/charsetoracle): 769 byte strings (utf8_test.go's utf8map runes cut from both ends, its invalid sequences, 600 seeded random strings over lead, continuation and invalid bytes) with Go's DecodeLastRune and FullRune, the Str forms where the bytes are UTF-8; RuneStart of every byte (arm64, LLVM, Go)
- Timing: none

`utf8_decode_last_rune` reads the last rune of a buffer, `utf8_full_rune`
says whether a buffer starts with a whole sequence (for decoding a
stream in pieces), and `utf8_rune_start` whether a byte can start one,
each as Go's unicode/utf8 does.

## 2026-11-15: feature: one-rune UTF-16 steps and REPLACEMENT_CHAR (Go's utf16 AppendRune, DecodeRune, EncodeRune, IsSurrogate, RuneLen; unicode.ReplacementChar)

- Kind: feature
- Commit: this push
- Found by: scripts/stdaudit gaps utf16.AppendRune, DecodeRune, EncodeRune, IsSurrogate, RuneLen and unicode.ReplacementChar (decision 0655)
- Go reference: unicode/utf16 utf16.go and utf16_test.go (go1.26.11; Copyright 2010 The Go Authors, BSD-style license)
- Test: std/charset_test.xo, Go's TestRuneLen, TestAppendRune, TestEncodeRune, TestDecodeRune and TestIsSurrogate tables (arm64, llvm; corpus charset on go)
- Shipped in: not yet released

The functions take code points and units as Int, as Go's take rune and uint16 values, so a surrogate, -1 and 0x110000 behave as in Go.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus charset on go, arm64 and llvm

std/charset.xo now holds the bodies of std/native/charset.xo (removed), and the Go
backend compiles them from it as its own package; std/rt/charset.go (the Go backend's display methods) is removed, the
module's own `display` serves it. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-03: feature: std/charset, UTF-16, Latin-1 and Windows-1252 decode and encode

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 backend survey (std-coverage.md rank 4: Excel's Unicode Text and legacy Windows-1252 exports); decision 0470
- Go reference: golang.org/x/text v0.43.0 encoding/unicode (UTF16) and charmap (ISO8859_1, Windows1252), htmlindex labels, Go's unicode/utf16
- Test: internal/stdtest/testdata/corpus/charset (x/text's decoders and encoders on hand picked and seeded random bytes and texts, Go's utf16.Encode and Decode, htmlindex's labels) on arm64, LLVM and the Go backend; bench/perf/charset twincheck
- Timing: see bench/results/std-twin-rows9-2026-11-03.md

`charset.decode`, `encode`, `lookup`, `utf16_units` and `from_utf16_units` (spec/std.md 54). One source (std/native/charset.xo) for the native backends and, through std/go_compiled.txt, the Go backend. Differs from x/text where the Encoding Standard does: the five unassigned Windows-1252 bytes map to U+0081 and friends in both directions; and a lone low UTF-16 surrogate gets its own U+FFFD, as in utf16.Decode.
