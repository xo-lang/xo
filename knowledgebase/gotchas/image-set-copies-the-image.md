# Image.set copies the whole image on every call

Status: Observed (2026-12-08, task #1734)

## Symptom

std/png's "as Go's image/png TestWriteRGBA" timed out at the 60 s
per-test limit in stdmods on host 3 (ds-2's gate) and passed on the Mac.
Timed by phase on the Mac: filling four 640x480 RGBA images with
`image.Image.set` took 24541 ms, against 8.8 ms for the same fill in Go
(go1.26.11 image.RGBA.Set); png encode and decode were 2 to 9 ms each.
Under a loaded gate host the fill alone passed 60 s.

## Cause

`Image.pix` is `Bytes`, which is immutable, and there is no in-place
write for a `Bytes` value. `Image.set` (std/image.xo) copies pix into a
`BytesBuilder`, patches one pixel and freezes it again, so each call
costs time linear in the image and a loop over every pixel is quadratic.
A ported Go test or program that draws with Set in a loop hits it.

## Fix

- Build the pixels in a `BytesBuilder` (or a `List[UInt8]`) and make the
  image once: `image.Image{width: w, height: h, model: image.Model.RGBA,
  pix: b.freeze()}` (rows tight, from (0, 0); std/png_test.xo
  `wr_pixels` and `wr_image`). Check the layout against `Image.set` on a
  small image, as that test does.
- Keep `Image.set` for a few writes.
- A fast per-pixel API (image.Canvas, copy-on-write Bytes, or List pix)
  is owner question xw #788; the Canvas prototype filled the same images
  in 8 ms (~/xo-lead/notes/xo-lang-2/1734-png-writergba.md).
