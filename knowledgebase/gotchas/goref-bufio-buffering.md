# A bufio Go reference must compare reads that do not depend on fill

Status: Observed (2026-12-04, task #1365)

## Symptom

The std/bufio property test against internal/goref/bufio failed on
`17:E9,P16,R3,R17,L,L,L`: after a peek, Xo's read of 17 returned the 16
bytes it had joined, Go's returned 14; and on
`15:R29,L,...` Go's first read returned 29 bytes where Xo returned 15.

## Cause

Both readers are correct; where they split the stream differs. Go's
`bufio.Reader.fill` reads only the free part of its buffer (after a 9 byte
read of a 17 byte buffer, a `Peek(16)` fills 9 of 11 remaining bytes, so 16
are buffered where Xo joins the whole next chunk and buffers 19). And
`Read(p)` with `len(p) >=` the buffer reads straight into `p` ("large
read"), bypassing the buffer, where std/bufio's `read` takes what is
buffered or one chunk. A reference that models one fill policy reports the
other as a mismatch.

## Fix

Compare only reads whose answer does not depend on the fill: a `read` comes
first on a fresh reader, with n under the buffer size, and later `read`s are
left out; `peek` stays at n at most size (Go refuses larger with
ErrBufferFull, std/bufio joins chunks and answers). `read_line`,
`read_until` and `read_exact` are fill insensitive and may be mixed freely.

## Also: a lone trailing CR is kept

The reference trimmed `"\r"` after `"\n"` (`strings.TrimSuffix` twice), which
also drops a CR with no newline; std/bufio keeps a `"\r"` that no `"\n"`
follows (its read_line doc), and Go's `ReadString('\n')` returns it. Trim the
CR only when a LF was trimmed first.
