# std/jpeg test images

The `*.jpeg` files are Go's image/testdata images (go1.26.11,
`$GOROOT/src/image/testdata`), copyright The Go Authors under the BSD
license in LICENSE. std/jpeg_test.xo's property test embeds them as the
seeds it mutates (decision 0764 stage F; the removed
internal/stdtest/jpegfuzz_test.go read them from GOROOT).

want.txt is Go's image/jpeg Decode and DecodeConfig of every `*.jpeg` and
`*.jpg` here (`go run std/testdata/jpeg/want.go` from the repository
root); std/jpeg_test.xo's corpus test matches it (task #1339). The `*.jpg`
files are inputs of Go's image/jpeg reader_test.go, kept out of the
property test's seeds: `issue10413.large-short.jpg`
(TestLargeImageWithShortData) and `issue28717.padded-rst.jpg`
(TestPaddedRSTMarker, its base64 image). `video-001.png` is Go's
image/testdata image TestWriter encodes. `dct_blocks.txt` holds Go's
dct_test.go TestDCT blocks: its testBlocks and the 100 random blocks it
draws from `rand.NewSource(123)` (Go's loop, run once with go1.26.11).
