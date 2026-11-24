# std/jpeg test images

The `*.jpeg` files are Go's image/testdata images (go1.26.11,
`$GOROOT/src/image/testdata`), copyright The Go Authors under the BSD
license in LICENSE. std/jpeg_test.xo's property test embeds them as the
seeds it mutates (decision 0764 stage F; the removed
internal/stdtest/jpegfuzz_test.go read them from GOROOT).
