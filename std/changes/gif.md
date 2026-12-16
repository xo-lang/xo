# std/gif changes

## 2026-12-16: feature: Config.model, the color model as Go's DecodeConfig (task #2355)

- Kind: feature
- Commit: this push
- Found by: the field-level std audit (owner decision 931, task #2343): image.Config.ColorModel was a gap for std/gif.Config (std/png and std/jpeg have `model`)
- Go reference: image/gif reader.go DecodeConfig (ColorModel: d.globalColorTable, a color.Palette even when empty)
- Change: `Config.model`, always `image.Model.Paletted`; a defaulted field, so a Config literal without it still builds
- Test: gif_test.xo "as Go's image/gif TestEncodeAllFramesOutOfBounds and TestEncodeImplicitConfigSize" (decode_config of a GIF with no global color table: model Paletted, palette empty)
- Timing: none
- Shipped in: not yet released

## 2026-12-08: test: the EncodeAll cites corrected, three rows ported (task #1826)

- Kind: test (audit)
- Commit: this commit
- Why: the task #1781 block said std/gif has no EncodeAll; std/gif.xo:59 declares encode_all (std/native/gif.xo:469 implements it) and the module's own tests call it. TestEncodeMismatchDelay, TestEncodeZeroGIF and TestEncodePalettes are ported as rows: encode_all's empty-GIF and mismatched delay/disposal errors, and each frame's palette surviving encode_all and decode_all.
- Corrected: TestEncodeAllGo1Dot4/1Dot5/1Dot5GlobalColorModel cite their Go testdata golden bytes (the encoder is checked through decode against internal/goref/gif in the property test); TestEncodeCroppedSubImages's nine SubImage windows and TestEncodeWrappedImage's video-001.gif fixture are not ported.
- Tool: none, test rows only

## 2026-12-08: test: the 8 EncodeAll tests cited (task #1781)

- Kind: test
- Commit: this commit
- Why: all 8 missing tests exercise image/gif's EncodeAll (multi-frame
  output, delays, disposal, loop count, global color model, palettes,
  zero GIF, cropped sub-images, wrapped images); std/gif has
  encode(im, num_colors) for one image and no EncodeAll (xo symbols
  --dir=std, quoted in notes/ds-1/1781-gif-split.md).
- Result: gotestparity -module gif reports 19 of 19 named (was 11 of
  19); the module's tests pass.

## 2026-12-04: test: Go's image/gif named reader and writer cases

- Kind: test
- Commit: this commit
- Found by: task #1277 (test gaps; the generated corpus carries the bytes but not these named cases)
- Go reference: image/gif reader_test.go and writer_test.go TestDecodeMemoryConsumption, TestBounds, TestEncodeBadPalettes, TestEncodeAllFramesOutOfBounds, TestEncodeImplicitConfigSize, TestEncodeNonZeroMinPoint, TestLoopCount, TestTransparentIndex (go1.26.1)
- Test: std/gif_test.xo "as Go's image/gif ..." (six tests)

The max_pixels and frame-bounds decoder refusals, the empty, oversized and
too-wide encoder refusals, the implicit config size, the origin shift of
Encode, and loop counts with a transparent palette entry are module tests now.

## 2026-11-15: fix: the bad version error quotes as Go's %q

- Kind: fix
- Commit: this commit
- Found by: the new differential fuzz harness TestGifFuzz (seed 7: 4 of 2,000 mutated streams)
- Go reference: image/gif reader.go readHeaderAndScreenDescriptor (`fmt.Errorf("gif: can't recognize format %q", ...)`, strconv.Quote)
- Test: testdata/corpus/giffuzz (seed 1 plus six versions with \a, \b, \f, \v, a UTF-8 rune and invalid bytes; three fail before the fix)
- Shipped in: not yet released

`gif: can't recognize format "..."` wrote a BEL as `\x07` where Go writes
`\a` (likewise `\b`, `\f`, `\v`), and escaped a printable UTF-8 rune
Go keeps: it now uses `Bytes.quote`, Go's strconv.Quote.

## 2026-11-09: feature: std/gif (decision 0578 step 5)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (a GIF codec on the shared std/image Image)
- Go reference: image/gif reader.go and writer.go (error texts, blockReader's too much image data check through a resumable batch LZW reader, interlace, transparent index beyond the palette, local table reuse of the global one, NETSCAPE2.0 loop block)
- Test: testdata/corpus/gif: encoded animations, truncations, byte changes, hand built streams for each error text, Encode over Paletted, RGBA, NRGBA and Gray, EncodeAll over 40 animations
- Timing: bench/perf/gif twincheck on the Mac against Go's image/gif, 5 rounds: encode_all 1.03, decode_all 0.88, setup 0.92 (the decoder's LZW batch writes each span back to front through the prefix table, as Go's does; it was 1.31 with a per-byte builder). host-1 row to follow in the next survey
- Shipped in: not yet released

`decode`, `decode_all`, `decode_config`, `encode`, `encode_all`, `Gif`, `Config`, `GifErr`. std/compress gains a resumable LZW reader for it (native, not public API).
