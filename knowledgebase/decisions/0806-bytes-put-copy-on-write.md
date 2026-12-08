# 0806: Bytes.put_le, put_be and put write a `var` Bytes, copy on write

Status: Accepted (owner, 2026-12-08, xw decision #802; xo-lang-1, task
#1805; found by #1742). Built: std/prelude.xo declarations, native
prelude bytes_put_le, bytes_put_be, bytes_put over bytes_into_builder;
std/image's Image.set uses put_be.

## Context

Bytes is an immutable value with views (decision 0330). Writing one byte
of a large buffer meant a builder: `into_builder` (decision 0722) keeps
the buffer when the value holds it alone, else copies. Used on a struct
field, it is easy to get wrong: std/image's Image.set called
`im.pix.into_builder()` and then passed `im` to a helper, so the field
still held the buffer, the count was 2, and every call copied the whole
image (gotchas/into-builder-field-still-held.md). A 640 x 480 fill took
about 6 s. The fix needed the buffer handed over by hand (task #1742,
ea64eae3b1). The runtime part was already there: llrt raw.put and the
wasm runtime's $rs_put write in place on a count 1 object and copy
otherwise.

## Decision

Three prelude methods on a `var` Bytes, the BytesBuilder writers' names
and meaning (decisions 0399, 0722):

- `put_le(at, v, n)` and `put_be(at, v, n)`: the n (1, 2, 4 or 8) low
  bytes of v at at..at + n, lowest or highest first; a fault for another
  n or a range outside len().
- `put(at, data)`: data's bytes at at..at + data.len(); a fault outside
  len(). None grows b.

Each hands b to `into_builder`, writes through the builder, and hands the
buffer back. The method's `var` receiver is the only holder inside it, so
callers cannot hit the field trap: `im.pix.put_be(at, v, n)` in a `var`
method writes in place when the image holds its pixels alone. A buffer
held elsewhere (another variable, a view's parent, a literal, a mapped
file) is copied once first and the other holders keep their bytes: the
value semantics of decision 0003 hold.

No new compiler intrinsic: the methods are native prelude functions, so
arm64, LLVM and wasm share them.

## Consequences

- A loop of writes to a `var` Bytes held alone is linear (guards:
  std/binary_test.xo "Bytes.put_le on a buffer held alone is linear",
  std/image_test.xo "Image.set fills 640 x 480 pixels in linear time").
- Each put is a call that checks the count, not an inline store; a hot
  loop over one buffer is still better off with a BytesBuilder, whose
  4 and 8 byte puts are inline (decision 0399).
- golden bytes_put shows the shared cases (a second variable, a view, a
  literal, a struct copied before a var method) keeping their bytes;
  bytes_put_fault the range fault.

## Alternatives

- Leave the idiom in the into_builder doc (the state before): the field
  trap stays silent, a copy per call with right output.
- A compiler intrinsic with in-place lowering per backend (the task's
  first framing): the runtime already decides by the count, so an
  intrinsic would add three lowerings for an inline store only.
- `b[i] = v` index assignment on Bytes: a syntax change; not asked for.
