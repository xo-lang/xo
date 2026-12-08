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

- Draw on an `image.Canvas` (task #1743, owner 2026-12-08): `var cv =
  im.canvas()`, then `cv.set(x, y, c)` and `cv.at(x, y)` in place, and
  `cv.freeze()` for the image (std/png_test.xo `wr_fill`).
- Keep `Image.set` for a few writes.
