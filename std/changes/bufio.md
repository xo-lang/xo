# std/bufio changes

## 2026-12-14: test: the chunking and scanner properties ask Go, not an Xo model (task #2239)

- Kind: test
- Commit: this commit
- Found by: ds-1's #2234 method over ds-3's #2177 oracle audit: the
  chunking property built its want with the Xo model bf_want/BfModel, and
  internal/goref/bufio's ops kind (L/U/E/P/R) and scan kind had no
  g.expect caller.
- Go reference: bufio.Reader and bufio.Scanner (go1.26.11) through
  internal/goref/bufio's new chunkops and chunkscan kinds, which take the
  source's chunk sizes (std's BfFake) and answer neutral tokens.
- Test: std/bufio_test.xo's two properties, 2000 cases each against Go on
  arm64: chunkops over the range both readers share (a read first, peek
  within the 4096 byte buffer, a short peek compares its bytes not Go's
  io.EOF), chunkscan over the scanner rows. bf_want/BfModel are deleted;
  the model had compared Xo with Xo.
- Not changed, and why: peek past the buffer (Go's ErrBufferFull where
  this module joins chunks) and the end-of-stream peek (Go's io.EOF where
  std's TestPeek is "the end reads empty, not an error") are documented
  deviations; the properties stay in the range both share, as test 455
  (bg_ops) already did.

## 2026-12-08: fix: Writer.read_from stops on 100 empty reads with Go's no-progress error (task #1777)

- Kind: fix
- Commit: this commit
- Found: a Stream whose read returns empty bytes on every call made
  read_from loop forever; Go's bufio.Writer.ReadFrom fails with
  io.ErrNoProgress after bufio's maxConsecutiveEmptyReads (100).
  Reader.next_chunk already had that guard; Writer.read_from did not.
- Fix: Writer.read_from counts consecutive empty pieces and returns
  CopyErr.Read(NetErr.Io(ERR_NO_PROGRESS)) at 100, the same error and
  text next_chunk uses. TestWriterReadFromErrNoProgress is a running row
  that hung before the fix (it failed the 2 s real-time limit) and
  passes now.
- Also: Go's bufio parity is 77 of 77 named, with 5 new rows
  (read_from to EOF, read_from after buffered data, write_to's write
  error, read_from's read and write errors, the no-progress error) and
  11 cites in std/bufio_test.xo.

## 2026-12-08: feature: Go's Writer and the rest of its Reader (task #1738)

- Kind: feature
- Commit: this commit
- Found by: task #1730 (Go unit-test parity: 35 of 72 bufio tests were cite-only)
- Go reference: bufio.Writer (Write, WriteByte, WriteRune, WriteString, Flush, ReadFrom, Available, Buffered, Size, Reset) and bufio.Reader's ReadByte, UnreadByte, ReadRune, UnreadRune, Discard, WriteTo, Size and Reset (go1.26.11, bufio.go; Copyright 2009 The Go Authors, BSD-style license)
- Test: std/bufio_test.xo, Go's TestReadRune, TestUnreadRune, TestUnreadByte, TestUnreadByteMultiple, TestUnreadRuneError, TestUnreadRuneAtEOF, the six TestNoUnread*After* tests, TestReadWriteRune, TestReaderDiscard, TestReaderSize, TestWriterSize, TestNew*SizeIdempotent, TestReaderReset, TestWriterReset, TestWriter, TestWriteErrors, TestWriteString, TestReaderWriteTo and TestWriterReadFrom ported
- Timing: none
- Shipped in: not yet released

`bufio.writer(s, size)` is Go's buffered Writer over any Stream; a failed stream write is kept and returned by every later write and flush until `reset`. The Reader gains `read_byte`, `unread_byte`, `read_rune`, `unread_rune`, `discard`, `write_to`, `size` and `reset`, with Go's rules for when an unread is allowed. `BufErr` gains `InvalidUnreadByte`, `InvalidUnreadRune` and `NegativeCount`. Go's ReadWriter, ReadSlice/ErrBufferFull and the tests of reads or writes that return partial results with an error are recorded as out of scope in spec/std.md 55.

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
