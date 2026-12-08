# std/mail changes

## 2026-12-08: test: remaining tests ported or cited (task #1781)

- Kind: test
- Commit: this commit
- Why: TestDateParsing, TestAddressParsing, TestAddressParsingError and TestAddressString are cited on the existing rows with the same tables; TestAddressParser is cited: std/mail parses a whole address or list and has no streaming AddressParser.
- Result: gotestparity -module mail reports all named; the module tests pass (xo symbols in notes/ds-1/1781-mail-html-split.md).

## 2026-12-04: test: the address round trips, empty address and date CFWS tables from Go's message_test.go

- Kind: test
- Commit: this commit
- Found by: task #1298 (the ONE, LIST, DATE_CASES and MSG_CASES tables carry Go's parsing rows; its formatting, empty address and CFWS tests were not ported)
- Go reference: net/mail message_test.go TestAddressParsingAndFormatting, TestAddressFormattingAndParsing, TestEmptyAddress, TestDateParsingCFWS (go1.26.11)
- Test: std/mail_test.xo "as Go's net/mail TestAddressParsingAndFormatting: every good form round trips, every bad form errors", "as Go's net/mail TestAddressFormattingAndParsing: a name and address survive display and parse", "as Go's net/mail TestEmptyAddress: the empty string, a lone comma and two bare addresses are errors", "as Go's net/mail TestDateParsingCFWS: folding whitespace, comments and HTAB"
- Shipped in: not yet released

27 good address forms parse, display, parse and display as the same text, 17 bad forms
error, 8 name and address pairs survive display and parse, the empty string, a lone comma
and two bare addresses are errors, and date strings with folding whitespace, comments and
HTAB parse or fail as Go's.

## 2026-11-24: fix: a non-ASCII character after a date's zone sign is an error, not a fault

- Kind: fix
- Commit: this push
- Found by: task #867, the owner's v0.55.1 evaluation (decision #380)
- Go reference: Go 1.26 net/mail (message.go ParseDate)
- Test: std/mail_test.xo ("a non-ASCII character after the zone sign is an error, as Go's ParseDate"), and the two inputs in the property test's dates; it faulted before the fix
- Shipped in: not yet released

`parse_date("1 Jan 2020 00:00 +000\u{e9}")` sliced the text inside the UTF-8 sequence (repro b78). The date is cut as bytes, as Go cuts it, and the result is Go's "mail: header could not be parsed".

## 2026-11-19: security: not affected by GO-2026-4977 and GO-2026-4986 (quadratic phrase and comment parsing)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #401), Go vulnerability database entries fixed after Go 1.26.0
- Go reference: net/mail message.go consumePhrase and consumeComment (Go 1.26.11, the fixes for GO-2026-4977 and GO-2026-4986)
- Change: none; Xo was not affected
- Measured: not applicable
- Test: std/mail_test.xo "a display name of many encoded words parses in linear time (GO-2026-4977)" and "long and deeply nested comments parse in linear time (GO-2026-4986)" (guards; they pass before and after)
- Affected: no release
- Shipped in: not yet released

Go built a display name of many encoded words, and a long or deeply nested comment, by string concatenation that copied the whole result each time. Xo's `s = s + w` on a variable with one owner appends in place, so `consume_phrase` and the comment reader were already linear: 200,000 encoded words and 200,000 nested parentheses parse in well under a second. The tests keep it that way.

## 2026-11-15: fix: a comment after an encoded word in a display name is not skipped (Go 1.26's consumePhrase)

- Kind: fix
- Commit: this push
- Found by: the mail corpus after its inputs were pinned to Go 1.26.11's message_test.go (the lead's stdcorpus -check follow-up)
- Go reference: net/mail message.go consumePhrase (go1.26.11): a run of encoded words is held apart from the phrase's words, so CFWS is skipped only after a plain word
- Test: the mail corpus (seeded inputs, go, arm64, llvm); std/mail_test.xo's four rows Go 1.26.11 answers differently from go1.26.1
- Timing: none
- Shipped in: not yet released

`parse_address("=?UTF-8?Q?a_b?=((unclosed)")` and the like now answer
Go's `mail: no angle-addr` or `mail: missing '@' or angle-addr` instead
of `mail: misformatted parenthetical comment`: std/mail skipped a
comment after an encoded word, where Go stops the phrase there.

## 2026-11-11: feature: parse_date_civil (dates of any year)

- Kind: feature
- Commit: this push
- Found by: decision 0614 (the lead's report: dates outside 1677 to 2262 are `mail: date out of range`)
- Go reference: net/mail ParseDate (go1.26.1) for years 1 to 9999
- Test: golden time_civil_wide's codecs twin time_civil_codecs (go, arm64, llvm; unix seconds and offsets from net/mail)
- Timing: none (parse_date keeps its path; try_layout also returns the offset)
- Shipped in: not yet released

## 2026-11-11: internal: read_message reads lines with std/textproto

- Kind: internal
- Commit: this push
- Found by: decision 0598 stage 2
- Go reference: net/textproto (go1.26.1)
- Test: `xo test --std-module=mail` (native, LLVM); the mail corpus on go, arm64, llvm
- Timing: none (header and DATA handling, not a hot path)
- Shipped in: not yet released

read_message keeps net/mail's own header rules and reads its lines and continued lines with std/textproto's Reader; canonical keys are textproto.canonical_key. Its private line reader, canonical_key and trim are removed. Output unchanged.

## 2026-11-10: refactor: width bounds as the type constants (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt32, MaxUint16, MaxUint32)
- Test: xo test --std-module=mail and its corpus where it has one

In std/mail, the IPv6 group check is against `Int(UInt16.max)`. No behavior change.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: std/mail_test.xo (`xo test --std-module=mail` on native and llvm); internal/stdtest corpus mail on go, arm64 and llvm

std/mail.xo now holds the bodies of std/native/mail.xo (removed), and the Go
backend compiles them from it as its own package; std/rt/mail.go (the Go backend's display methods) is removed, the
module's own `display` methods serve it. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-02: fix: parse_date reads a zone named by a signed hour (`-07`) as Go does

- Kind: fix
- Commit: this commit
- Found by: the mail fuzz harness (internal/stdtest/mailfuzz_test.go, addresses, address lists, messages and dates against Go's net/mail)
- Go reference: time/format.go parseTimeZone and parseSignedOffset (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mailfuzz (2,000 cases, the `+3`, `-23` and `-24` zones among them) on arm64, LLVM and the Go backend; TestMailFuzz seeds 2 to 6; the mail corpus and module tests
- Timing: none (one more branch for a zone that starts with a sign)
- Shipped in: v0.24.0 (100730e63, zone_name_len) through v0.36.0

`Mon, 02 Jan 2006 15:04:05 -07` was `mail: header could not be parsed`;
Go's time.Parse takes a sign and an hour of at most 23 as a zone name
with no offset it knows, so the date is read at offset zero, as `EST` or
any other name is on a machine whose local zone does not define it.

## 2026-10-28: perf: parse_date's layout lists are constants

- Kind: perf
- Commit: this commit
- Found by: xo vet --cost XO0914 (cmd/xo TestVetCostStd): four list literals inside parse_date's nested loops were made and freed on every iteration
- Go reference: net/mail parseDate (its layouts are a package-level slice built once)
- Test: internal/stdtest/testdata/corpus/mail (go, arm64, LLVM)

Not measured on its own (no mail date row); the same layouts in the same
order.

## 2026-10-27: perf: atoms and quoted strings are read without a rune at a time

- Kind: perf
- Commit: this commit
- Found by: bench/perf/mail list at 1.42x and addr at 1.38x Go; their CPU profiles (bytes_decode_rune 11 to 16%, is_atext 9%, a string per rune of a quoted string, contains("..") over each atom)
- Go reference: net/mail consumeAtom, consumeQuotedString, skipSpace (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mail (go, arm64, LLVM); internal/llvm and internal/arm64 mail_basic and mail_messages; twincheck bench/perf/mail

An atom's ASCII bytes are checked against a 128 bit mask, with its
leading, trailing and doubled dots noted as they go by (it searched the
atom for them after); a quoted string copies the runs between escapes
whole, and is the text itself when there is none (it wrote a string per
rune), a byte that is not UTF-8 still becoming U+FFFD; skip_space slices
only past a space. Results are the same. Quiet --ab, 15 rounds, the
parent's std as A: list wall 0.468 (0.465 to 0.471), instructions
0.497; addr wall 0.527 (0.517 to 0.534), instructions 0.511.

## 2026-10-27: perf: Address.display quotes a name by its bytes

- Kind: perf
- Commit: this commit
- Found by: bench/perf/mail, the std Go twin (display 2.80x Go: a rune list per check and a string per rune)
- Go reference: net/mail Address.String, quoteString (go1.26.1)
- Test: internal/stdtest mail corpus; bench/perf/mail twincheck

quote_string writes ASCII bytes straight to a BytesBuilder and decodes a
rune only at a byte of 128 or more (invalid UTF-8 still becomes U+FFFD),
and the printable ASCII test of the name is a byte loop instead of
`runes().all`. Quiet --ab, 15 rounds, the parent's std as A: display wall
0.361 (instructions 0.497), about 1.01x Go; addr within noise.

## 2026-10-22: perf: the Date header uses a time.Layout

- Kind: perf
- Commit: da2bdc4c9
- Found by: Xo Lead's survey of constant layouts (std/changes/time.md)
- Go reference: net/mail Header Date (time.RFC1123Z)
- Test: std module tests native/mail; goldens mail_basic and mail_messages

`compose` formats the Date with a module level `time.layout(...)` constant
instead of hand written civil date code. mail.compose, 200,000 messages:
1,954 M to 1,911 M instructions (-2%); with the earlier formatter the
layout was 13% slower.

## 2026-10-21: behavior: the Go backend runs mail.xo too

- Kind: behavior
- Commit: c471ed8d
- Found by: decision 0312 (std written once)
- Go reference: net/mail (go1.26.1), as ported in std/native/mail.xo
- Test: internal/stdtest/testdata/corpus/mail (go, arm64, LLVM); goldens mail_basic and mail_messages (Go parity)

The Go backend compiles std/native/mail.xo instead of wrapping Go's
net/mail; only the display methods stay in std/rt/mail.go. Results are the
same. 200,000 parse_address and display calls on the Go backend: 115 ms
(Go's package 148 ms, the old wrapper 114 ms).

## 2026-10-21: fix: parse_date reads fractional seconds, an unclosed quoted local part is Go's error

- Kind: fix
- Commit: 4f542fe1
- Found by: differential test against Go (the new corpus)
- Go reference: net/mail ParseDate (time.Parse reads a fractional second after the seconds though the layout has none), addrParser.consumeAddrSpec (go1.26.1)
- Test: internal/stdtest/testdata/corpus/mail (scripts/stdcorpus mail: 2,500 addresses, 1,000 lists, 2,000 dates, and 600 messages, random and from net/mail's tests, with Go's results; TestStdCorpora on go, arm64, and LLVM)

Natively, a date with a fractional second (`Mon, 1 Dec 2006 15:04:05.123
+0000`) was `mail: header could not be parsed`; Go reads it (the instant
keeps the fraction), so parse_date now does. An address whose local part
is an unclosed quoted string (`<"unclosed`) gave `mail: unclosed
quoted-string`; Go gives `mail: empty quoted string in addr-spec`, and
now so does the native port.

## 2026-10-20: port: messages, dates, and a message builder

- Kind: port
- Commit: 100730e6
- Found by: survey (rank 7: services send mail; decision 0290)
- Go reference: net/mail message.go ReadMessage, readHeader, ParseDate; net/textproto ReadContinuedLine; mime/quotedprintable writer.go; mime QEncoding; mime/multipart Writer (go1.26.1)
- Test: std/native/mail_test.xo (Go's results on Go's test inputs, 3,000 random dates, 21 messages); internal/llvm/testdata/golden/mail_messages (every backend; compose byte for byte as Go's writers)

`read_message` (fields in order), `Message.header`, `parse_date` (a zone
name keeps the wall clock as UTC's, as Go's ParseInLocation in UTC), and
`compose` (text or text and HTML, quoted-printable, RFC 2047 subject).

## 2026-10-20: port: std/mail, Go's net/mail address parsing

- Kind: port
- Commit: b83e86b8
- Found by: survey
- Go reference: net/mail/message.go, mime/encodedword.go, net/netip/netip.go (go1.26.1)
- Test: std/native/mail_test.xo (Go's results on message_test.go's inputs and random address strings); internal/llvm/testdata/golden/mail_basic

New module: `parse_address`, `parse_address_list`, and `Address.display`,
with RFC 2047 encoded names, groups, comments, and domain literals, with
Go's results and error texts on every backend.
