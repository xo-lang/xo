# std/bufio changes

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
