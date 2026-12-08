# std/bufio changes

## 2026-12-08: test: Go test parity for the Reader's read-line and partial-read edges (task #1730)

- Kind: test
- Commit: this commit
- Found by: task #1730 (Go unit-test parity: 35 of 72 tests named, 37 missing)
- Go reference: bufio's TestReadLineNonNilLineOrError and TestPartialReadEOF (go1.26.11)
- Test: corpus/bufiogotests (259 cases through goref/bufio), passing on arm64 and LLVM; gotestparity
  now reports 37 of 72 tests named (35 missing, 46 cases)
- Skipped, with reasons (the header repeats them): the Writer, ReadWriter, Scanner, ReadRune,
  Unread*, Discard, WriteTo, Reset, Size, ClearError and allocation tests (std/bufio has the Reader's
  line, until, exact, peek, read and buffered only), and TestReadZero (std's read consumes a source's
  empty chunk rather than returning it, so the read count differs while both deliver the data)

## 2026-12-07: feature: Go's bufio.Scanner (xw decision #762, task #1651)

- Kind: feature
- Commit: this commit
- Found by: task #1651 (std/json changed to Go's semantics by xw decision #758; the owner asked for
  bufio's Scanner the same day)
- Go reference: bufio ScanLines, ScanWords, ScanRunes, ScanBytes and scan_test.go's commaSplit
  (go1.26.11)
- Test: corpus/bufioscan (36 scanner cases through goref/bufio, 5 read_line cases kept), std/bufio_test.xo
  "as Go's bufio Scanner: lines, words, runes, bytes and a custom split"

`scanner(s)` reads through a Reader and hands out tokens: Go's ScanLines, ScanWords, ScanRunes and
ScanBytes exactly (a rune cut by a chunk waits for the rest, one bad byte is one U+FFFD), or a Custom
SplitFn of `(data, at_eof) -> (advance, token, end)` where a Final token ends the scan, empty included
(Go's ErrFinalToken). max_token (default 1 MiB) bounds the bytes buffered for a token, the delimiter
included; past it TooLong, as Go's ErrTooLong. read_line keeps its own rules (a final CR is kept, where
ScanLines drops it), so the corpus keeps both tables.

## 2026-12-04: test: Go's bufio edge cases the corpus lacks
