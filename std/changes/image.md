# std/image changes

## 2026-12-10: perf: to_rgba of YCbCr writes two pixels a push (task #1936)

- Kind: perf (decision 0806)
- Commit: this push
- Change: to_rgba's YCbCr loop computes each pixel inline (ycc_rgba_word), writes two pixels as one 8 byte push and finds the chroma column by a shift where the corner is not negative; same pixels; bench/perf/jpeg rgba on linux/amd64 1.059 (30 rounds) to 1.000 of Go (21 interleaved rounds)
- Go reference: image/draw (go1.26.11) drawYCbCr
- Test: std/image_test.xo "to_rgba's YCbCr and Gray fast paths give at()'s pixels (task #1936)"
- Shipped in: not yet released

## 2026-12-10: perf: to_rgba's YCbCr pixel with Go's clamp and unchecked sums (task #1936)

- Kind: perf (decision 0806)
- Commit: this push
- Change: the YCbCr to RGBA pixel of to_rgba uses wrapping arithmetic (its sums stay inside 32 bits) and Go's mask clamp instead of checked arithmetic and branches; same pixels; bench/perf/jpeg rgba on linux/amd64 1.066 to 1.025 of Go (21 interleaved rounds)
- Go reference: image/color (go1.26.11) YCbCrToRGB
- Test: std/image_test.xo "to_rgba's YCbCr and Gray fast paths give at()'s pixels (task #1936)"
- Shipped in: not yet released

## 2026-12-10: perf: Image.to_rgba of YCbCr and Gray reads the samples (task #1936)

- Kind: perf (decision 0806)
- Commit: this push
- Change: to_rgba converts a YCbCr image with YCbCrToRGB a pixel (chroma row once a row) and a Gray image by copying the sample, as Go's draw.Draw fast paths, instead of a Color through at() a pixel; same pixels; bench/perf/jpeg rgba on linux/amd64 0.17 s to 0.13 s (Go 0.12)
- Go reference: image/draw (go1.26.11) drawYCbCr and the Gray loop of drawRGBA
- Test: std/image_test.xo "to_rgba's YCbCr and Gray fast paths give at()'s pixels (task #1936)"
- Shipped in: not yet released

## 2026-12-08: perf: Image.set writes through Bytes.put_be (task #1805)

- Kind: perf (decision 0806)
- Commit: this push
- Change: Image.set computes the write (color_store; the 16 bit models' four samples are one 8 byte word) and calls im.pix.put_be, in place when the image holds its pixels alone; same output as before
- Go reference: image (go1.26.11) RGBA.Set and the other models' Set
- Test: std/image_test.xo "Image.set fills 640 x 480 pixels in linear time (task #1742 guard)" and the Go reference property (models, draws)
- Shipped in: not yet released

## 2026-12-08: perf: Image.set writes the pixel buffer in place (task #1742)

- Kind: perf
- Commit: this commit
- Found by: task #1734 (a 640 x 480 fill through Image.set took about 6 s, a copy of the whole buffer per call); owner 2026-12-08, xw #788 option B
- Change: Image.set hands its pixel buffer to a builder (Bytes.into_builder, decision 0722) and back, so an image that holds its buffer alone is written in place and any other is copied once; a 640 x 480 RGBA fill takes 3.5 ms on the Mac (was about 6 s)
- Go reference: image (go1.26.11) RGBA.Set and the other models' Set
- Test: std/image_test.xo "Image.set fills 640 x 480 pixels in linear time (task #1742 guard)" (fails at the base: the cpu budget of 2 s is exceeded)
- Shipped in: not yet released

## 2026-12-08: feature: image.Canvas draws pixel by pixel in place (task #1743)

- Kind: feature
- Commit: this commit
- Found by: task #1734 (TestWriteRGBA's 640 x 480 fill took 24 s through Image.set); owner 2026-12-08, xw #788 option A
- Go reference: image (go1.26.11) RGBA.Set and At, and the other models' Set
- Test: std/image_test.xo "a Canvas sets and reads pixels as Image.set and at do" (eight models, a sub image, points outside) and the time-budget guard "a Canvas fills 640 x 480 pixels in linear time (task #1743 guard)"; std/png_test.xo TestWriteRGBA now draws through a Canvas
- Timing: bench/perf/image `set` (every pixel of 1024 x 768 against Go's RGBA.Set), measured in std/evidence/image/perf.md
- Shipped in: not yet released

`Image.canvas()` gives a `Canvas` holding a copy of the pixels; its `set`
and `at` are `Image.set` and `Image.at` in place, in constant time, and
`freeze()` gives the image back without a copy. A loop setting every pixel
is now linear in the image, as in Go.

## 2026-12-08: perf: Image.set copies the whole image per call (known, task #1734)

- Kind: perf
- Commit: this push
- Found by: task #1734 (std/png TestWriteRGBA timed out at 60 s in a host 3 gate)
- Go reference: image.RGBA.Set and the other Set methods write one pixel in place
- Test: std/png_test.xo TestWriteRGBA now builds its pixels in a BytesBuilder (checked against Image.set on an 8x4 image); no API change
- Timing: filling four 640x480 RGBA images with Image.set: 24541 ms on the Mac vs Go go1.26.11 8.8 ms; png encode 6 to 9 ms and decode 2 to 3 ms an image
- Shipped in: not yet released

`Image.set` copies the image's `pix` for every call (`Bytes` is immutable), so a loop setting every pixel takes time
quadratic in the image. Until a fast per-pixel API lands (owner question xw #788), build `pix` in a `BytesBuilder`
and make the image once; knowledgebase/gotchas/image-set-copies-the-image.md shows how.

## 2026-12-04: behavior: blank at width or height 0 gives an empty image, as Go's NewRGBA(Rectangle{}) (task #1345)

- Kind: behavior
- Commit: this push
- Found by: task #1345 (owner ask #677, xw decision #685: match Go)
- Go reference: image.NewRGBA and the other New* constructors (image.go pixelBufferLength: a zero area is an empty Pix, negative or huge dimensions panic)
- Test: std/image_test.xo "blank at width or height 0 is an empty image, as Go's NewRGBA(Rectangle{}) (task #1345, owner ask #677)" (faulted before)
- Shipped in: not yet released

`blank(width, height, model)` faulted for a width or height under 1. A width or height of 0 now gives an image with
no pixels; a negative size, or one whose pixel bytes pass `Int.max`, still faults, as Go's constructors panic.

## 2026-12-04: fix: scale with ApproxBiLinear copies when dr and sr have the same size (task #1353)

- Kind: fix
- Commit: this push
- Found by: the fuzzrot job (seed 208, case 4267, at f87675f47a): the property "Image.scale is golang.org/x/image/draw's Scale" against x/image v0.46.0
- Go reference: golang.org/x/image/draw ablInterpolator.Scale (impl.go: equal sizes become Copy, as nnInterpolator; kernelScaler has no such path)
- Test: the shrunk case std/testdata/fuzz/image_scale_is_golang_org_x_image_draw_s_scale/61f7ffb77d87c46b (fails at the base, passes after); 16 seeds of 5000 cases against Go pass
- Shipped in: not yet released

`scale` with Kernel.ApproxBiLinear and a destination rectangle the size of the source rectangle blended through premultiplied color, so an NRGBA pixel with alpha 0 lost its color bytes and others rounded by one. x/image's ApproxBiLinear draws those as a Copy, as NearestNeighbor does, and so does `scale` now; BiLinear and CatmullRom still interpolate, as x/image's kernel scalers do.

## 2026-12-04: fix: nearest palette entry of a color past 16 bits, and a Paletted source's opaque test (task #1342)

- Kind: fix
- Commit: this push
- Found by: porting Go's image, color and draw tests (task #1342); Go 1.26 rerun on the same values
- Go reference: image/color sqDiff and color_test.go TestSqDiff; image Paletted.Opaque and image_test.go TestImage
- Test: std/image_test.xo "as Go's color TestSqDiff and draw TestSqDiff" (faulted with integer overflow before) and "as Go's TestImage" (a Paletted sub-image of opaque pixels was not opaque before)
- Shipped in: not yet released (both since v0.49.0)

`palette_index`, `palette_convert` and the Paletted paths of draw and floyd_steinberg square the channel difference wrapping, as Go's uint32 sqDiff does, so a Color whose channels are past 16 bits (any uint32, as a Go Color's RGBA may be) no longer faults with "integer overflow". A Paletted image is opaque when every palette entry its pixels use is opaque (Go's Paletted.Opaque), not only when every entry is; draw's Over to Src shortcut in `scale` uses it, with the same output.

Also ported, tests only: Go's color TestYCbCrRoundtrip, TestCMYKRoundtrip, the YCbCr, NYCbCrA and CMYK gray tables and TestPalette; image TestImage, Test16BitsPerColorChannel and TestYCbCr (every sub-image of 20 rects, 6 subsamplings and 4 offsets); draw TestDraw (the drawTests table over 9 sub-image rects against makeGolden), TestDrawOverlap, TestNonZeroSrcPt, TestFill, TestDrawSrcNonpremultiplied, TestFloydSteinbergCheckerboard and TestClip. Not ported: Alpha and Alpha16 images (no such model), TestNewXxxBadRectangle (`blank` faults for a size under 1 where Go allows 0), TestPaletted (one Paletted type here) and geom_test.go (no Rect or Point methods).

## 2026-12-03: breaking: `from_png`, `Image.to_png`, `from_jpeg` and `Image.to_jpeg` are removed (task #1234)

- Kind: breaking
- Commit: this push
- Found by: decision 0775 removal of the 0.58 deprecations (task #1234, after #1101)
- Go reference: none (Xo compatibility names)
- Test: cmd/xo TestRemovedImageBridges (each use fails with XO0601 and a "removed in 0.59" note naming what to write); the corpus tests of the four bridges are removed with them
- Shipped in: not yet released

png.decode and jpeg.decode return an `Image` and png.encode and jpeg.encode take any `Image` (since 0.58), so drop the call: `image.from_png(p)` is `p`, and `png.encode(im.to_png()?)` is `png.encode(im)` (encode crops a sub image itself and refuses a model it has no layout for). Each name keeps a `// xo:removed 0.59` tombstone.

## 2026-12-02: feature: Subsample, blank, bytes_per_pixel and chroma sizes; the png and jpeg bridges are deprecated (decision 0578 step 6)

- Kind: feature
- Commit: this push
- Found by: decision 0578 step 6 (task #1101)
- Go reference: image.YCbCrSubsampleRatio, image.NewRGBA and friends, image.YCbCr's chroma rectangle
- Test: std/image_test.xo; the image corpus's from_png, to_png, from_jpeg and to_jpeg cases; cmd/xo TestDeprecatedImageBridges
- Shipped in: not yet released

std/png and std/jpeg now decode to and encode `Image`, so std/image no longer imports them. `Subsample` (moved from std/jpeg, the same variants), `Image.nrgba_at(x, y)` (Go's NRGBAModel.Convert(At(x, y)): NRGBA pixels and palette entries exactly, png's old `at`), `blank(width, height, model)` (a zeroed tight image; faults for a size under 1 or YCbCr), `Model.bytes_per_pixel` and `Image.chroma_width` and `chroma_height` are new. `from_png`, `to_png`, `from_jpeg` and `to_jpeg` now take and return `Image` and carry `// xo:deprecated 0.58` markers: drop the call (0.59 removes them).

`Color.nrgba()` of a channel over its alpha (an RGBA64 or RGBA pixel that is not a premultiplied color) keeps the low 8 bits of each channel, as Go's `uint8`; it spilled into the next channel (red 0x8000 over alpha 0x4000 gave 0x1ff000040, Go's 0xff000040). Found by std/png_test.xo's "an RGBA64 channel over its alpha wraps as Go's" once png's `at` became std/image's.

## 2026-12-02: perf: ApproxBiLinear scale reads an RGBA source's samples directly

- Kind: perf
- Commit: this push
- Found by: task #1156 (profile of an ApproxBiLinear Image.scale: Image.at 44.7% flat, called four times a pixel through abl_tap)
- Go reference: golang.org/x/image/draw ablInterpolator's RGBA source path (scale_RGBA_RGBA reads src.Pix directly)
- Change: abl_tap reads an RGBA source's four samples at the pixel's offset (min_x, min_y, stride) times 257 when the point is inside the image, as Image.at would give, and falls back to Image.at for other models and points outside
- Measured: callgrind on linux/arm64 (Docker on the Mac), 1024 by 768 to 1536 by 1152, 3 passes: 4,261,920,828 to 3,996,500,493 instructions (-6.2%), same output; xo bench --ab on host 1, 20 passes, 4 rounds: wall 890.1 to 860.3 ms, B/A 0.967 (95% 0.963 to 0.967)
- Test: std/image_test.xo "ApproxBiLinear's RGBA tap is Image.at's color, inside and outside, with an origin and a stride"; "Image.scale is golang.org/x/image/draw's Scale" (reference imagescale) unchanged

## 2026-11-19: perf: RGBA over RGBA rows compute two pixels written out

- Kind: perf
- Commit: this push
- Found by: task #271 (std/evidence/image/perf.md: over 1.069 of Go on the linux/amd64 host, the only case above 1.05); a profile put 96% of the draw in draw_rgba_rows_over's loop over its two pixels
- Go reference: image/draw drawCopyOver (no opaque shortcut)
- Change: draw_rgba_rows_over computes both pixels of each 8 byte store written out, not in a loop of two, and drops the opaque shortcut: at alpha 255 the general sum is the source's samples, as in Go
- Measured: the Mac, bench/perf/image over 300: 18.75G to 15.96G instructions, 0.63 to 0.52 s; xo bench --ab on host 1, over 1000, 6 rounds: 0.884 (0.75 to 1.037), within noise; std/evidence/image/perf.md: over 0.960 of Go (was 1.069), every case below 1
- Test: std/image_test.xo "draw's RGBA over and NRGBA src rows are draw_px's pixels" (alphas 0 and 255 included); the bench checksum is unchanged

## 2026-11-19: perf: draw with Op.Src writes the destination's samples in place

- Kind: perf
- Commit: this push
- Found by: task #271 (draw built a new destination buffer on every call; decision 0722)
- Go reference: image/draw drawCopySrc, drawNRGBASrc (Go draws into dst.Pix)
- Change: Image.draw with Op.Src onto an RGBA destination takes dst.pix with Bytes.into_builder and writes the rectangle in place (BytesBuilder.put for an RGBA source's rows), so a destination nothing else holds is not copied; a source sharing dst's samples is copied first. Op.Over keeps building new samples (reads through the builder cost more)
- Measured: xo bench --ab on linux/arm64 host 1, bench/perf/image copy 200, 7b55efd43 against the change: wall 107.0 to 23.07 ms, B/A 0.216 (95% 0.155 to 0.343), max RSS 0.691, 4 rounds; over 0.998 (within noise)
- Test: std/image_test.xo "draw in place changes only the rectangle, for every source and op", "an image drawn onto itself reads its samples as they were"

## 2026-11-19: fix: an RGBA source sample above its alpha drawn Over no longer carries into the next byte

- Kind: fix
- Commit: this push
- Found by: task #271 (a test of the new row loops against draw_px with random, not premultiplied, RGBA sources)
- Go reference: image/draw drawCopyOver (each sample stored as uint8, its low 8 bits)
- Test: std/image_test.xo "an RGBA source sample above its alpha drawn over wraps as Go's uint8" (pixel 0's alpha read 0x29 before, 0x28 after)
- Affected: Image.draw with Op.Over of an RGBA source whose red, green or blue exceeds its alpha (not valid premultiplied color): the sample's carry set a bit of the previous sample, and Go and Xo stored different pixels
- Shipped in: not yet released

## 2026-11-19: perf: RGBA Over and NRGBA Src draws compute pixels in the row loop

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/image over 1.129 and src 1.055 of Go on the linux/amd64 host; draw_px was a call a pixel there)
- Go reference: image/draw drawCopyOver, drawNRGBASrc
- Test: std/image_test.xo "draw's RGBA over and NRGBA src rows are draw_px's pixels" (widths 1 to 7, all four model and op pairs); bench/perf/image checksums unchanged
- Timing: linux/amd64 host, exclusive, 7 runs, medians: over 31 ms to 29 (Go 28), src 28 to 25 (Go 27); the Mac over 48.5 to 46, src flat
- Shipped in: not yet released

## 2026-11-18: perf: Over and NRGBA draws carry no overflow checks

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/image over 1.060 of Go on linux/amd64; 25 checked multiplies in draw_rgba_rows' row loop on arm64)
- Go reference: image/draw drawCopyOver, drawNRGBAOver, drawNRGBASrc (uint32 arithmetic)
- Test: std/image_test.xo (the multiply-shift divides against `/` across their ranges); TestStdCorpora image ("Image.draw is Go's draw.Draw"); bench/perf/image checksums unchanged
- Timing: bench/perf/image at 400 passes on the Mac, user time: over 1.12 s to 1.05 s, src 0.75 s to 0.69 s. Every product is under 2^33, so the per pixel math wraps as Go's uint32 math does, and x / 65535 and x / 255 are one multiply and a shift (exact over the range, no sign fixup)
- Shipped in: not yet released

## 2026-11-16: perf: Over and NRGBA draws check each pixel's bounds once

- Kind: perf
- Commit: this push
- Found by: task #103 lever 2 (Lang 2's #88 levers: eight bounds-checked byte loads per pixel)
- Go reference: image/draw drawCopyOver, drawNRGBAOver, drawNRGBASrc
- Test: TestStdCorpora image ("Image.draw is Go's draw.Draw"); bench/perf/image twincheck output matches Go
- Timing: bench/perf/image at 200 passes (new optional pass count), xo bench --ab on linux/arm64 host 1: over 0.954 (0.952 to 0.958), src 0.923 (0.827 to 0.998). Each pixel reads its last sample first, so that index check covers the other three; the arm64 backend does not yet merge sibling constant-offset checks itself
- Shipped in: not yet released

## 2026-11-16: perf: drawing a Gray image into an RGBA one replicates each sample

- Kind: perf
- Commit: this push
- Found by: task #88 (performance Early to Proven), a 200-pass run of bench/perf/image gray (the 5-pass bench is mostly setup)
- Go reference: image/draw drawGray
- Test: TestStdCorpora image ("Image.draw is Go's draw.Draw", Gray sources among them); bench/perf/image twincheck output matches Go
- Timing: 200 passes of a 1024 by 768 Gray draw on the Mac: 0.25 s to 0.11 s (Go 0.10 s)
- Shipped in: not yet released

Image.draw from a Gray source into an RGBA destination wrote each pixel through the general per-pixel path (three multiplies, shifts and the source-model branch). A gray sample y is the pixel y, y, y, 255, so pairs of pixels are now built with one multiply each.

## 2026-11-11: refactor: std/image is one file (decisions 0588, 0597)

- Kind: refactor
- Commit: this push
- Found by: decision 0597's merges (no native imports, so the module merges whole)
- Go reference: none (no behavior change)
- Test: TestStdCorpora image, gif, png, jpeg, jpegenc on go, arm64, llvm; std/rt go vet and build tags; bench/perf/image builds
- Shipped in: not yet released

std/native/image.xo moved into std/image.xo (the declarations take their
bodies, helpers stay private). std/image and std/binary are generated
into std/rt (std/rt_hosted.txt), since the Go backend's gif decoder
builds an image.

## 2026-11-11: feature: image/color's types and models over Color

- Kind: feature
- Commit: this push
- Found by: the std audit of 2026-11-11 (bench/results/std-audit-2026-11-11.md, the first gap), decision 0578's color step
- Go reference: image/color color.go, ycbcr.go (go1.26.1)
- Test: the image corpus on go, arm64, llvm (MODELS: AlphaModel to NYCbCrAModel of 511 colors; TYPES: each type's RGBA() of 500 inputs; PALETTES: Palette.Index and Convert of 400; IMAGE_CONVERT: ColorModel().Convert of an image of each model; the named colors)
- Timing: none (per color arithmetic the module already ran)
- Shipped in: not yet released

from_gray, from_gray16, from_alpha, from_alpha16, from_rgba, from_rgba64, from_nrgba64, from_cmyk, from_ycbcr and from_nycbcra (each Go type's RGBA()); Color.alpha, alpha16, rgba, nrgba64, cmyk, ycbcr and nycbcra (each Go model's Convert); black, white, transparent and opaque; palette_index and palette_convert; Image.convert (ColorModel().Convert). spec/std.md 75.

## 2026-11-09: feature: std/image Image.scale with BiLinear, CatmullRom and ApproxBiLinear (decision 0578 step 3b, 3c)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: golang.org/x/image v0.46.0 draw (Kernel.Scale, ablInterpolator; BSD license)
- Test: testdata/corpus/image: scale cases per interpolator (nearest neighbor 320; the others 4 destination models, 6 source models, both ops, five rectangles) byte for byte with x/image on arm64, LLVM and the Go backend
- Timing: none yet
- Shipped in: not yet released

`Kernel` gains `BiLinear`, `CatmullRom` (two pass float64 scalers with x/image's weights) and `ApproxBiLinear`. Details that the corpus caught: x/image computes an NRGBA source's premultiplied channels as R*(A*257)/255 in its specialised path (not NRGBA.RGBA()'s rounding), and only the nearest neighbor Scale turns equal sizes into a Copy (a kernel runs its weights even then).

## 2026-11-09: feature: std/image Image.scale with Kernel.NearestNeighbor (decision 0578 step 3a)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: golang.org/x/image v0.46.0 draw, NearestNeighbor.Scale (BSD license; std/image follows its generic paths, the type specific ones compute the same)
- Test: testdata/corpus/image: 320 scale cases (8 destination models, 8 source models, both ops, five rectangles including up and down scaling, a source sub rectangle, clipping and equal sizes, which draw) byte for byte with x/image on arm64, LLVM and the Go backend; the oracle is scripts/stdcorpus/imagescaleoracle, its own module so the repository's go.mod keeps no third party requirement
- Timing: none yet
- Shipped in: not yet released

`Image.scale(dr, src, sr, op, kernel)` with `Kernel.NearestNeighbor`; BiLinear, CatmullRom and ApproxBiLinear follow (3b).

## 2026-11-09: feature: std/image Image.draw_mask and Image.fill (decision 0578 step 2, part 3)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image/draw DrawMask (the general path and drawRGBA's formulas, which the glyph and mask fast paths equal), Draw from an image.Uniform
- Test: testdata/corpus/image: 192 DrawMask cases (every destination model, six source models, four mask models, both ops, clipping and offsets of source and mask) and 96 Uniform fills, byte for byte with Go on arm64, LLVM and the Go backend
- Timing: none yet (per pixel through Color; Go's glyph, mask and fill fast paths still to port)
- Shipped in: not yet released

`Image.draw_mask(r, src, sp_x, sp_y, mask, mp_x, mp_y, op)` is `draw.DrawMask`, with the alpha of any model as the mask (there is no Alpha model yet); `Image.fill(r, c, op)` is `draw.Draw` from a `Uniform`.

## 2026-11-09: feature: std/image Image.floyd_steinberg and draw onto Paletted (decision 0578 step 2, part 2)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image/draw drawPaletted (Src without and with Floyd-Steinberg), color.Palette.Index
- Test: testdata/corpus/image: the 252 draw cases now include Paletted destinations (288 cases, byte for byte with Go) and 36 Floyd-Steinberg draws onto a web safe Paletted image, from every source model including YCbCr, two rectangles each, on arm64, LLVM and the Go backend
- Timing: none yet (the palette search is Go's linear one)
- Shipped in: not yet released

`Image.floyd_steinberg(r, src, sp_x, sp_y)` is `draw.FloydSteinberg.Draw` onto a Paletted image (any other destination model is left alone); `Image.draw` onto a Paletted image
quantizes by Go's nearest palette entry.

## 2026-11-09: perf: std/image draw onto RGBA is closer to Go (decision 0578 step 2, speed round)

- Kind: perf
- Commit: this push
- Found by: lead request (draw over 1.50, src 1.50, gray 1.79 of Go)
- Go reference: image/draw drawCopyOver, drawCopySrc, drawNRGBAOver, drawGray
- Test: testdata/corpus/image unchanged and passing on arm64, LLVM and Go (output identical)
- Timing: bench/perf/image, Mac twincheck, Xo over Go: over 1.50 to 1.31, src 1.50 to 1.09, gray 1.79 to 1.32, copy 0.98; host 1 linux/arm64 --ab of bench/perf/image against the parent, 3 rounds: wall 0.85 (0.767 to 0.889), max RSS 0.73
- Shipped in: not yet released

The per-pixel work is one function over the source bytes (model tests hoisted out of the loop), two pixels are appended per 8 byte write, and a Src copy of RGBA samples is a row slice copy. Loading a pixel as one 32 bit word was slower and was dropped.

## 2026-11-09: perf: Image.draw row fast paths for an RGBA destination (decision 0578 step 2)

- Kind: perf
- Commit: this push
- Found by: bench/perf/image (new, this push): draw of 1024 by 768 images, 5 passes, against Go's draw.Draw
- Go reference: image/draw drawCopyOver, drawCopySrc, drawNRGBAOver, drawNRGBASrc, drawGray
- Test: the 252 draw cases of testdata/corpus/image unchanged and passing; twincheck bench/perf/image: 5 workloads, 0 mismatches
- Timing: `go run ./scripts/twincheck -time 3 bench/perf/image` on the Mac (a survey cut, medians, Xo over Go, setup included; the setup alone is 0.88): before the fast paths over 2.72, src 2.56, gray 2.95; after over 1.50, src 1.50, gray 1.79, copy (RGBA Src, Go's row copy) 0.95
- Shipped in: not yet released

For an RGBA destination with an RGBA, NRGBA or Gray source, `Image.draw` now builds the new samples front to back from the source bytes (one append per pixel, one slice copy per
row for an RGBA Src copy) instead of reading each pixel through `at()`. Output unchanged. The remaining gap to Go is the per pixel divide-and-append; the other models still use the generic path.

## 2026-11-09: feature: std/image draw, Image.draw and Op (decision 0578 step 2, part 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image/draw Draw (clip, drawRGBA and its fast paths, the RGBA64 fallback, NRGBA and NRGBA64 copy)
- Test: testdata/corpus/image: 252 draws from Go (seven destination models, nine source models including YCbCr, Over and Src, two rectangles with source offsets and clipping), the destination pixels compared byte for byte, on arm64, LLVM and the Go backend
- Timing: the samples are copied once per call and each pixel is read through at(); typed row fast paths and the timing row against Go's draw.Draw come next
- Shipped in: not yet released

`Image.draw(r, src, sp_x, sp_y, op)` is Go's `draw.Draw` with a nil mask for every destination model but Paletted and YCbCr (to come: Paletted with `floyd_steinberg`, masks, a uniform source).

## 2026-11-09: feature: std/image YCbCr (planes, at, sub_image) and from_jpeg, Image.to_jpeg (decision 0578 step 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image (YCbCr At and SubImage for the six subsampling ratios), image/color (YCbCr.RGBA)
- Test: testdata/corpus/image: 3 random 5 by 4 images for each of the six ratios, probed whole and through three sub images (inside, clipped, at the edge) with At from Go, on arm64, LLVM and the Go backend; from_jpeg and to_jpeg keep samples and subsampling
- Timing: at() is per pixel; the YCbCr fast paths come with draw (step 2)
- Shipped in: not yet released

`Image` gains the planes `y`, `cb`, `cr`, their strides `y_stride`, `c_stride` and `subsample` (std/jpeg's enum) for the YCbCr model. `at` and `sub_image` handle YCbCr;
`crop` returns the sub image for YCbCr (planes are not packed yet). `image.from_jpeg(j)` and `Image.to_jpeg()` convert to and from `jpeg.Image`
(`jpeg.Image` is unchanged, option A of decision 0578).

## 2026-11-09: feature: std/image from_png and Image.to_png (decision 0578 step 1, option A)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: none (a mapping between two Xo types; PNG's layouts are Go's)
- Test: testdata/corpus/image: a Paletted PNG image round trips with its pixels and palette; a Gray sub image is cropped by to_png; CMYK gives None
- Timing: the pixels move, no copy (a Bytes is a counted value); a sub image is cropped, which copies the rows
- Shipped in: not yet released

`image.from_png(p)` turns a decoded `png.Image` into an `image.Image` and `Image.to_png()` back (None for CMYK and YCbCr, which PNG has no layout for).
`png.Image` itself is unchanged, so nothing breaks (decision 0578, option A).

## 2026-11-09: feature: std/image Image.to_rgba and to_nrgba (decision 0578 step 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image/color (RGBAModel, NRGBAModel) applied pixel by pixel, as draw.Draw with Src does
- Test: testdata/corpus/image: 5 rounds of each of the 8 models, both conversions compared with Go's pix (NRGBA samples and palette entries are returned as they are, as Go's NRGBAModel does), on arm64, LLVM and the Go backend
- Timing: one at() per pixel; no Go-package timing row yet (the draw step of 0578 carries the fast paths)
- Shipped in: not yet released

## 2026-11-09: feature: std/image Image.sub_image and crop, Image.min_x/min_y (decision 0578 step 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image (SubImage of Gray, Gray16, Paletted, RGBA, NRGBA, RGBA64, NRGBA64, CMYK)
- Test: testdata/corpus/image: 5 rounds of each of the 8 models and three rectangles (inside, clipped, wholly outside): size, corner, stride, pix and At over the rectangle and a pixel around it, from Go, on arm64, LLVM and the Go backend; crop against the sub image's At
- Timing: sub_image shares the parent's pixels (a Bytes slice is a view); crop copies the rows
- Shipped in: not yet released

`Image` gains `min_x` and `min_y` (Go's `Bounds().Min`, 0 for a decoded image); `at` and `set` take Go's absolute coordinates. `sub_image(r)` clips r to
the image and keeps the parent's pixels and stride; `crop(r)` packs the part tightly. Additive: existing `Image` literals are unchanged.

## 2026-11-09: feature: std/image Image.set (decision 0578 step 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image (Set of Gray, Gray16, Paletted, RGBA, NRGBA, RGBA64, NRGBA64, CMYK), color.Palette.Index
- Test: testdata/corpus/image: 8 rounds of each of the 8 models, four colors set (one outside the image, opaque and transparent ones included), the pix compared with Go's, on arm64, LLVM and the Go backend
- Timing: a set copies the image (Bytes is immutable), so it is linear in the image size; bulk writers build their own buffers (the draw step of 0578)
- Shipped in: not yet released

`Image.set(x, y, c)` stores a color as Go's model conversion does (Paletted: Go's nearest entry by `Palette.Index`); a point outside the image is ignored.

## 2026-11-09: feature: std/image Image.at, web_safe and plan9 (decision 0578 step 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image (At of Gray, Gray16, Paletted, RGBA, NRGBA, RGBA64, NRGBA64, CMYK), image/color/palette (WebSafe, Plan9)
- Test: testdata/corpus/image: 6 images of each of the 8 models, probed inside and one pixel outside on every side, and both palettes in full, from Go, on arm64, LLVM and the Go backend
- Timing: scalar integer arithmetic on one pixel; no Go-package timing row yet (the draw step of 0578 is the first bulk user)
- Shipped in: not yet released

`Image.at(x, y)` returns the 16 bit premultiplied color Go's `At(x, y).RGBA()` gives, including Go's values outside the image. `web_safe()` and
`plan9()` return the palettes as `0xRRGGBBAA`.

## 2026-11-09: feature: std/image, Go's color conversions (decision 0578 step 1)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (owner accepted 2026-11-08)
- Go reference: image/color (GrayModel, Gray16Model, NRGBAModel, RGBToYCbCr, YCbCrToRGB, RGBToCMYK, CMYKToRGB, NRGBA.RGBA())
- Test: testdata/corpus/image (about 1,800 Go results: premultiplied edge and random colors, 8 bit triples with the YCbCr clamps) on arm64, LLVM and the Go backend
- Timing: pure integer arithmetic on scalars with no allocation; no Go-package timing row yet (the first user is the draw step of 0578)
- Shipped in: not yet released

New module std/image: `Rect`, `Color`, `Model` (the nine pixel models of std/png and std/jpeg), `Image`, and the conversions listed in spec/std.md 75.
