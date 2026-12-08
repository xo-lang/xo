# std/base32 changes

## 2026-12-08: test: the remaining tests cited (task #1781)

- Kind: test
- Commit: this commit
- Why: the 6 encoding/base32 streaming-decoder tests are cited: std/base32 decodes a complete string and has no NewDecoder, io.Reader or Close.
- Result: gotestparity -module base32 now reports all named (xo symbols results in notes/ds-1/1781-term-base32-rate-split.md).

## 2026-12-04: test: Go's corrupt offsets, newline and padding cases ported (task #1289)

- Kind: test
- Commit: this push
- Found by: task #1289 (std test gaps, DeepSeek trial)
- Go reference: encoding/base32's base32_test.go: TestDecodeCorrupt, TestNewLineCharacters, TestDecodeWithWrongPadding, TestWithCustomPadding and TestWithoutPadding (Copyright 2009 The Go Authors, BSD-style license)
- Test: std/base32_test.xo: 23 corrupt inputs with Go's byte offsets, 11 newline examples, the wrong-padding refusals and the padding relations over 13 lengths; 17 tests pass on arm64 and llvm
- Shipped in: not yet released
- Timing: none

Go's buffering, Reader and Writer tests have no counterpart: std/base32 has no streams.

## 2026-11-15: feature: custom alphabets and padding (Go's NewEncoding, WithPadding)

- Kind: feature
- Commit: this commit
- Found by: scripts/stdaudit gap base32.NewEncoding (decision 0655)
- Go reference: encoding/base32 go1.26 (NewEncoding, WithPadding, NoPadding)
- Test: std/base32_test.xo "go base32 custom" (z-base-32 with `=`, `@` padding, unpadded; 42 cases from Go)

`base32.custom(alphabet, padding:)` makes an `Encoding` with `encode` and `decode`
over any 32 byte alphabet and padding byte (or none), with Go's output and error
offsets. An alphabet that is not 32 distinct bytes, or holds a newline or the
padding, is a fault, as Go panics.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: std/base32_test.xo (`xo test --std-module=base32` on native, llvm and go), internal/stdtest corpus base32 on go, arm64 and llvm, golden base64_basic

std/base32.xo now holds the bodies of std/native/base32.xo (removed), and the Go
backend compiles them from it (std_gen_base32.go and std_sigs_base32.go removed).
The API, texts and errors are unchanged; `DecodeErr.at` is declared `pub` so it
stays readable now that only `pub` items export.

## 2026-11-03: perf: decode copies its input only when a newline is to be dropped

- Kind: perf
- Commit: this commit
- Found by: bench/perf/base32 decode 1.76 of Go's wall (bench/results/std-twin-rows2-2026-11-03.md)
- Go reference: encoding/base32 decode (go1.26.1)
- Test: bench/perf/base32 (twincheck), `xo test --std-module=native/base32`

Every decode copied the text byte by byte into a builder to drop CR and LF; it now checks for
them first and decodes the text in place when there are none. Xo / Go wall of decode: 1.76 to 0.47
(`xo bench --ab`, host 1, 15 rounds).

## 2026-10-26: perf: encode takes whole five byte blocks as one word

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 2's twin against encoding/base32 (bench/perf/base32, std-go-timing-audit)
- Go reference: encoding/base32's Encode loop
- Test: internal/stdtest/testdata/corpus/base32 (go, arm64, LLVM); twincheck bench/perf/base32 agrees on none, encode, decode
- Timing: bench/perf/base32 (2000 buffers of 0 to 3,000 bytes, 20 passes), quiet --ab, Xo / Go wall: encode 2.08 to 1.13, decode 0.85, none 0.57; encode against the parent 0.524

Each whole block is read into one 40 bit word and written as eight
symbols, with no per byte test of the block's length; the last, partial
block keeps the general loop.

## 2026-10-21: perf: decode through a table, eight symbols at a time

- Kind: perf
- Commit: 4706a035
- Found by: XO_PROF=cpu (the per quantum lists were 40% of the native decode)
- Go reference: encoding/base32 decode (go1.26.1)
- Test: internal/stdtest/testdata/corpus/base32 (go, arm64, LLVM); golden base64_basic

Decode looks each byte up in a 256 byte table, reads eight plain symbols at
once as one 40 bit integer, and keeps the slow quantum (padding, errors,
short ends) with its symbols in an integer instead of two lists. 1 KB encode
and decode, 20,000 times, median of 5: native 296 ms to 74 ms (Go's package
61 ms), the Go backend 421 ms to 227 ms. Results and error offsets are the
same.

## 2026-10-21: behavior: the Go backend runs base32.xo too

- Kind: behavior
- Commit: f1100ad6
- Found by: decision 0312 (std written once)
- Go reference: encoding/base32 (go1.26.1), as ported in std/native/base32.xo
- Test: internal/stdtest/testdata/corpus/base32 (go, arm64, LLVM); internal/llvm/testdata/golden/base64_basic (Go parity)

The Go backend compiles std/native/base32.xo instead of calling Go's
encoding/base32, so every backend runs one implementation; results are the
same. On the Go backend a 1 KB encode and decode takes 27 us instead of 4 us
(20,000 loops: 538 ms against 86 ms), the cost of gen's byte loops.

## 2026-10-20: port: std/base32 from Go

- Kind: port
- Commit: 4c5b0df2
- Found by: survey
- Go reference: encoding/base32/base32.go (go1.26.1)
- Test: std/native/base32_test.xo; internal/llvm/testdata/golden/base64_basic

New module: Go's base32 alphabets (Std, Hex, RawStd, RawHex) with Go's decoding rules and error offsets.
