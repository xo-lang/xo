# into_builder on a field the callee still reads copies every time

Status: Observed (2026-12-08, task #1742)

## Symptom

`Image.set` rewritten as `var b = im.pix.into_builder()`, writes through `b`,
then `im.pix = b.freeze()` was still quadratic: the 640 x 480 fill guard
exceeded its 2 s cpu budget, exactly as with the old copy per call.

## Cause

`Bytes.into_builder` (decision 0722) keeps the object only when the value
holds it alone. Between the `into_builder` call and `im.pix = ...`, `im`
was passed to `store_color(b, im, ...)`, so `im.pix` was still live and
held the buffer too: count 2, a copy on every call. The compiler moves a
field into the call only when nothing reads the struct before the field
is set again.

## Fix

Since decision 0806, write through `x.f.put_le`, `put_be` or `put` (a `var`
Bytes method holds the buffer alone inside it). With a builder:
Hand the buffer over first, as the `into_builder` doc says:
`let p = im.pix`, `im.pix = b""`, `var b = p.into_builder()`, the writes,
then `im.pix = b.freeze()`. Check with a time-budget test on a loop of
writes (std/image_test.xo "Image.set fills 640 x 480 pixels in linear
time"): a copy per call does not show in a small test's output.
