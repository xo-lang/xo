# std/brotli's Decompressor does not copy Go Reader's damaged-stream error by read size

Status: Decided (2026-12-10, owner decision; task #1902, decision 0841)

- Symptom: a 34-byte damaged stream was answered `brotli: BLOCK_LENGTH_2`
  by `decode` and by Go's Reader when the whole stream was available, and
  `brotli: BLOCK_LENGTH_1` by the Decompressor when it was written in
  pieces. The fuzz property that fed both sides the same steps flagged the
  difference.
- Cause: andybalholm/brotli's Reader raises BLOCK_LENGTH_1 when it wants
  more input after a command ran past its meta-block, and the proactive
  ring flush then sees `meta_block_remaining_len < 0`. Whether that
  happens depends on how many bytes its source returns at a time, so the
  same bytes get different errors at different read sizes.
- Decision: `std/brotli`'s Decompressor keeps the contract at
  `decompressor()`: its error on a damaged stream equals `decode`'s for
  the whole input, whatever the chunking. It holds back that
  BLOCK_LENGTH_1 while `more` is true and settles it at `finish`, where
  the decode is the one-shot decode's.
- Consequence: `internal/goref/brotli` decodes the reference one-shot; the
  stepped property compares the stepped Decompressor against that answer.
  Do not "fix" a stepped-versus-one-shot difference by feeding the
  reference the steps: that was tried and the corpora test
  (`TestStdCorpora/*/brotli`) caught it, because the release contract is
  one-shot equivalence.
