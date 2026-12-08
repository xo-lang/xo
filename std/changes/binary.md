# std/binary changes

## 2026-12-08: test: the last 13 encoding/binary tests cited (task #1759)

- Kind: test
- Commit: this commit
- Found by: task #1759 (gotestparity: 7 of 27 named, 20 missing)
- Go reference: encoding/binary go1.26.11 binary_test.go: the struct Write and pointer Write tests, TestWriteT, the Size tests, and the Read error tests
- Test: the // go: block at the end of std/binary_test.xo, one reason each; gotestparity reports 27 of 27 named (xo symbols --dir=std output in the split note)
- Shipped in: not yet released

Seven of the 20 are now rows: task #1766 added floats, bools and
integer/float lists, which port TestReadSlice, TestWriteSlice,
TestReadBool, TestReadBoolSlice, the slice half of TestReadTruncated and
the float halves of the endian read tests. The 13 cited here need a
struct Read/Write, a ByteOrder type, Size, or io errors, none of which
std/binary has.

## 2026-12-08: feature: floats, bools and lists under a byte order (task #1766)

- Kind: feature
- Commit: this push
- Found by: task #1766 (ds-1's #1759: 20 of encoding/binary's 27 tests cite-only for want of these)
- Go reference: encoding/binary binary_test.go (go1.26.11) TestReadSlice, TestWriteSlice, TestReadBool, TestReadBoolSlice, TestReadTruncated's slice half, and the float fields of TestBigEndianRead and TestLittleEndianRead
- Test: std/binary_test.xo, five tests; std/binary 16 of 16
- Timing: none
- Shipped in: not yet released

f32_be/le and f64_be/le with their get_ forms; bool_byte and get_bool (0
false, other bytes true); ints_be/le and get_uints/get_ints_be/le of 2, 4
or 8 byte words; f64s and bools lists. A list read past the end is
BinaryErr.Eof or UnexpectedEof, as Go's Read. Struct codecs, Size and
complex numbers are recorded as not ported (spec/std.md section 22).

## 2026-12-04: test: Go's encoding/binary varint vectors as named tests

- Kind: test
- Commit: this commit
- Found by: task #1285 (test gaps; the generated corpus and the tables carry the bytes but not these named cases)
- Go reference: encoding/binary varint_test.go TestVarint, TestUvarint, TestBufferTooSmall, TestBufferTooBigWithOverflow, TestOverflow, TestNonCanonicalZero (go1.26.1)
- Test: std/binary_test.xo "as Go's encoding/binary ..." (five tests)
- Shipped in: not yet released

Go's varint vectors round trip in both signs and as unsigned words; a varint
cut short is none; ten bytes with the last above one, eleven bytes and a
thousand bytes overflow to none; MaxUint64 - 40 reads its value and length;
and a non-canonical zero still reads.

## 2026-11-19: perf: get_u64_le is one Or of its eight bytes

- Kind: perf
- Commit: this push
- Found by: task #417 (arm64 load combining works within one block; get_u64_le's two inlined get_u32_le halves joined in another)
- Go reference: encoding/binary LittleEndian.Uint64 (go1.26.1), unchanged
- Measured: one ldr on arm64 where it was two (test/codegen/ldcomb pattern on the Or form)
- Test: golden binary_basic; `xo test --std-module=binary`
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-10: perf: written with prelude operations, merged with its implementation

- Kind: perf
- Commit: this push
- Found by: decision 0597 part 2 (fast paths rewritten with prelude operations, --ab each)
- Go reference: encoding/binary ByteOrder and varint.go (go1.26.1), unchanged
- Test: the binary corpus on go, arm64 and llvm; `xo test --std-module=binary` on native and llvm; golden binary_basic on arm64 and Go parity
- Timing: bench/perf/binary fixed on linux/arm64 host 1, --ab against main ed13e688d (7 rounds): wall 0.823 (0.772 to 0.838, n=7)
- Shipped in: not yet released

The fixed size puts write with `BytesBuilder.write_le` and `write_be` (one allocation of the right size)
and the gets combine bytes after one range check, where they stored and loaded the word through raw
memory intrinsics; faster on the bench, and every backend now runs std/binary.xo's bodies (std/native/binary.xo
and std/rt/binary.go are gone).

## 2026-10-21: perf: fixed size words stored and loaded in place

- Kind: perf
- Commit: f0088114
- Found by: Xo Lang 2's allocator report (a per byte builder paid a uniqueness, capacity, and bounds check for each of the 4 bytes)
- Go reference: encoding/binary ByteOrder (go1.26.1)
- Test: internal/stdtest/testdata/corpus/binary (arm64, LLVM); golden binary_basic

`u16`, `u32`, and `u64` in both byte orders make one Bytes of the right size
and store the word in place (a big endian value is byte swapped first); the
getters load the word after one range check. 5,000,000 loops of
`get_u32_be(u32_be(i))`, median of 5: 113 ms to 101 ms (22.6 ns to 20.2 ns a
loop; the allocation is most of it, Go's AppendUint32 66 ms). The Go backend
still uses Go's encoding/binary: these are the runtime's memory intrinsics.

## 2026-10-20: port: std/binary from Go

- Kind: port
- Commit: 4c5b0df2
- Found by: survey
- Go reference: encoding/binary/binary.go and varint.go (go1.26.1)
- Test: std/native/binary_test.xo; internal/llvm/testdata/golden/binary_basic

New module: byte order writes and reads (16, 32, 64 bit, both orders, signed reads) and varints, with Go's results.
