# std/compress changes

## 2026-12-08: test: TestWriterBig's round trip and the last 13 tests cited (task #1768)

- Kind: test
- Commit: this commit
- Found by: task #1768 (gotestparity: 22 of 36 named, 14 missing)
- Go reference: compress/zlib writer_test.go TestWriterBig (a large stream through zlib at every level), and the flate/gzip writer and reader tests that need an io.Writer or unexported internals
- Test: std/compress_test.xo: a zlib round trip of a 1 MiB stream at 12 levels, and a // go: block with the 13 reasons; gotestparity reports 36 of 36 named
- Shipped in: not yet released

No other row is possible: std/compress has no io.Writer or io.Reader,
Compressor.write/flush never return an error, no Reset, and no
Multistream option (xo symbols --dir=std in the split note).

## 2026-11-24: fix: inflating holds its output once (peak memory)

- Kind: fix (memory: a regression since 0.51.1)
- Commit: this push
- Found by: the owner's v0.55.1 evaluation (bug b55; task #870)
- Go reference: none (the native runtime's list growth)
- Measured: gunzip of 1.1 GB of zeros stopped at the default max_size of 1 GiB: peak resident size 2.15 GB to
  1.08 GB on the Mac Studio (0.51.1: 1.12 GB); time unchanged (0.56 s to 0.51 s)
- Test: cmd/xo TestGunzipPeakMemory (a max_size of 256 MiB: peak at most 1.4 times it; 503 MB before, 260 MB after)
- Shipped in: not yet released

The inflater's match copy (std/native/llrt/raw.xo u8s_copy_back) grew a full output list by moving it to a new
list of twice the capacity: the old and the new bytes were held together, and the outgrown blocks stayed in the
large block cache, so `gunzip`, `inflate`, `unzlib` and archive readers held about twice their output at the
peak. A unique list of 4 MiB or more now grows as a push grows it, in place in its mapping.

## 2026-11-17: perf: the LSB LZW encoder (std/gif's writer) walks its code table in a small loop of its own

- Kind: perf
- Commit: this push
- Found by: task #88, bench/perf/gif encode at 1.251 of Go on host 1; a profile put 93% in lzw_encode, and the arm64 backend kept the loop index and data pointer on the stack in the table walk
- Go reference: compress/lzw writer.go Writer.Write (the same codes; Go's table and hashing)
- Test: TestLzwFuzz against Go's compress/lzw, seeds 7 and 8, 3000 cases each on arm64 and llvm, byte for byte; the committed lzwfuzz corpus
- Timing: host 1 `xo bench --ab` bench/perf/gif encode: 0.759 of before (wall 30.7 to 23.31 ms; max RSS 7296 to 7428 KB, the second encoder copy)

lzw_lsb runs its own copy of the encoder: the longest match of the input
from a position is found by lzw_match, whose few live values stay in
registers, and the bit buffer, code width and table are locals instead
of LzwEnc fields. A table reset makes a new table with List.filled (one
memset) instead of storing 16384 zeroes. The MSB order keeps LzwEnc.
Mac, 60 encodes of the benchmark's 5 frames: 0.46 s to 0.42 s user.

## 2026-11-16: perf: a reset Stream keeps its hash tables; the bit count row copy is one memmove

- Kind: perf
- Commit: this push
- Found by: task #101, a profile of bench/perf/archive zip_writer (_bzero from Deflater.reset at 5.3%, bit_counts at 8.3%)
- Go reference: compress/flate deflate.go compressor.reset (Go zeroes hashHead and hashPrev); huffman_code.go bitCounts (copy)
- Test: std/native/llrt/flate_test.xo "resets move the hash offset past old entries, then clear at the cap"; zip_writer output byte for byte the same
- Timing: bench/perf/archive zip_writer, 7.12G to 6.55G instructions retired on the Mac (-8.0%): 6.72G from the reset, 6.55G from the copy

Stream.reset no longer zeroes the 640 KB of hash tables: it moves the
hash offset past every stored entry, so each one reads as a position
before the window, and clears the tables only when the offset would
reach fill's rebase cap. ZipWriter resets one Stream per file. The
bit count builder copies a leaf count row with one memmove, as Go's
copy does.

## 2026-11-16: perf: Huffman bit counts and the match chain walk without checks

- Kind: perf
- Commit: this push
- Found by: task #101, a profile of bench/perf/archive zip_writer (bit_counts at 7.4%)
- Go reference: compress/flate huffman_code.go bitCounts (copy(leafCounts[level][:level], leafCounts[level-1]))
- Test: internal/stdtest/testdata/corpus/compress (deflate at every level writes Go's bytes); zip_writer output byte for byte the same
- Timing: bench/perf/archive zip_writer, 7.79G to 7.11G instructions retired on the Mac (-8.8%): 7.46G from the bit counts, 7.11G from the chain walk

The row copy in the bit count builder uses wrapping index math (row
offsets stay under 374), so the loop has no overflow checks. The match
finder reads the hash chain (hash_prev, its index masked into range)
through one raw pointer, as it reads the window.

## 2026-11-16: perf: deflate compares matches a word at a time

- Kind: perf
- Commit: this push
- Found by: task #101, a profile of bench/perf/archive zip_writer (match_len and find_match on top)
- Go reference: compress/flate matchLen
- Test: internal/stdtest/testdata/corpus/compress (deflate at every level writes Go's bytes)
- Timing: bench/perf/archive zip_writer, 8.37G to 8.17G instructions retired on the Mac (-2.5%) from this part

The deflate match finder compares 8 bytes at a time with wrapping
arithmetic, so the loop carries no overflow checks. Output is unchanged.

## 2026-11-15: feature: preset dictionaries and gzip header fields

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): flate.NewReaderDict, flate.NewWriterDict, zlib.NewReaderDict, zlib.NewWriterLevelDict, zlib.ErrDictionary, gzip.Header
- Go reference: compress/flate (deflate.go fillWindow, dict_decoder.go init), compress/zlib (writer.go writeHeader, reader.go Reset), compress/gzip (gzip.go writeHeader and writeString, gunzip.go readHeader) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/compress (scripts/stdcorpus compress): 240 dictionary writes (deflate and zlib, every level, one write or chunks with flushes, dictionaries of 0 to 40000 bytes) with Go's bytes; 108 dictionary reads (the right one, another, none, cut short) whole and in pieces with Go's results; compress/zlib TestDecompressor dictionary case; 120 gzip_with headers with Go's bytes and gzip.NewReader's header read back; 51 gzip_header reads (cut short, FHCRC right and wrong, bad magic) (arm64, LLVM, Go)
- Timing: none

`deflate`, `inflate`, `zlib`, `unzlib`, `compressor` and `decompressor`
take `dict:`, a preset dictionary, and write and read the bytes Go's
dictionary writers and readers do. `gzip_with(data, GzipHeader{...})`
writes a member with a name, comment, extra field, modification time
and OS byte, and `gzip_header(data)` reads them back.

## 2026-11-14: security: a Decompressor's first error is returned by every later write and finish

- Kind: security
- Commit: this push
- Found by: Xo Lang 3's second read of the std/compress security review (decision 0616, G1)
- Go reference: compress/flate, gzip and zlib readers (a reader's error is kept and returned by every later Read)
- Test: golden compress_stream_edges (arm64, LLVM, Go parity): a corrupt deflate stream, a corrupt zlib stream and a gzip stream over max_size, each followed by a fresh valid gzip stream twice and finish: every call gives the first error (deflate and zlib failed without the change)
- Timing: none
- Shipped in: 0.51.1

After an error the native Decompressor went on parsing whatever input later writes gave it, so the error changed from call to call, and nothing but the decoder's own state kept a later write from succeeding. It now keeps its first error, returns it from every later write and finish without decoding, and drops its decoder's buffers. The Go backend already behaved this way.

## 2026-11-14: security: a Decompressor write holds about twice its output, gives output as soon as the input holds it, and drops input after the end

- Kind: security
- Commit: this push
- Found by: the std/compress security review's sign-off (decision 0616; items 1 to 3 and 8), on 42dec4ba7
- Go reference: compress/flate and compress/gzip readers (output returned as decoded; a gzip header's FEXTRA read as its bytes arrive; nothing read past a zlib or raw stream's end; LimitReader of max_size + 1)
- Test: golden compress_stream_edges (arm64, LLVM, Go parity, wasm): streams cut across writes, junk after the end, FCOMMENT at 511 and 512, HLIT and HDIST at and past their limits, max_size + 1 bytes with a bad CRC-32; golden compress_limits; std/native/llrt/flate_test.xo (output on the push that completes a cut gzip header and a cut dynamic header, a byte at a time; junk after the end not kept); compress, compressfuzz and lzw corpora, TestCompressFuzz and TestLzwFuzz seed 11
- Timing: one write that inflates 1.3 MB to 206 MB: peak RSS 3.34 GB before, 420 MB after (one shot 419 MB)
- Shipped in: 0.51.1

The native Decompressor gave each write's output through a List[Int] (8 bytes a byte, twice), so one write could hold about 16 bytes of memory per output byte above max_size's bound; it now copies the output once into Bytes. 42dec4ba7 waited, when a header was cut short, until the input waiting doubled, which held back a stream already complete (a gzip member cut inside its name gave its body only at `finish`); a short gzip header now waits for the bytes it still needs (a whole FEXTRA field, else one more byte, Go's names being at most 511 bytes) and a dynamic block's header is read again on every write (it is at most about 700 bytes). Input written after a zlib or raw DEFLATE stream ended was kept; it is now dropped, as Go's readers stop at the end. A Decompressor with max_size answers max_size + 1 bytes and a bad checksum with the checksum error, as one shot gunzip does (on the Go backend too).

## 2026-11-14: security: a Decompressor fed one long block in small writes costs linear time

- Kind: security
- Commit: this push
- Found by: the std/compress security review (decision 0616, review F1, Xo Lang 2)
- Go reference: compress/flate inflate.go (its decompressor keeps its place inside a block between reads: huffmanBlock's step state, the stored block's copyLen)
- Test: internal/llvm/testdata/golden/compress_stream_hostile (arm64, LLVM, Go parity): a 1 MB fixed Huffman block in 64 byte writes, cut short, a 65535 byte FEXTRA, gzip names of 511, 512 and 1 MB bytes; the compress and compressfuzz corpora, TestCompressFuzz and TestLzwFuzz seed 7, http_gzip, http_gzip_responses and archive_formats goldens
- Timing: a 4 MB block in 16 KB writes 2706 ms before, 56 ms after (one shot inflate 20 ms; 7 byte writes 106 ms); one shot gunzip, inflate and unzlib are unchanged
- Shipped in: 0.51.1

The native Decompressor decoded a block whose input had not all arrived again from the block's start on every `write`, and copied all the input waiting on each one: one DEFLATE block of n bytes sent in writes of k bytes cost n * n / k (a hostile 64 MB block about 11 minutes of CPU on the Mac). A block in progress now goes on from its last whole symbol (a stored block from its next byte), its output is given out as it is decoded, and a header still short (a dynamic block's codes, a gzip header with FEXTRA up to 64 KB) is read again only once the waiting input has doubled. The bytes written are unchanged; how much each `write` returns can now be less than a block.

## 2026-11-09: feature: std/compress lzw_encode and lzw_decode (decision 0578 step 4)

- Kind: feature
- Commit: this push
- Found by: decision 0578 (std/gif needs LZW)
- Go reference: compress/lzw writer.go and reader.go (the clear code first, the table reset when the 12 bit codes run out, the end code; the reader's stale table entries for a first code equal to hi)
- Test: testdata/corpus/lzw: 284 encodings (both orders, literal widths 2 to 8, 0 to 30,000 bytes, bad widths and a byte too wide), their round trips, and Go's reader on 500 streams (truncated, with a flipped bit, random bytes, bad widths): output and error text equal Go's on arm64, LLVM and the Go backend
- Timing: lzw_decode is the reader gif_decode uses: bench/perf/gif decode 0.88 of Go's image/gif on the Mac (see std/changes/gif.md); lzw_encode inside encode_all 1.03
- Shipped in: not yet released

`LzwOrder`, `lzw_encode(data, order, lit_width)` and `lzw_decode(data, order, lit_width, max_size)` over whole buffers; the streaming pair of decision 0578 follows when something needs it.

## 2026-11-04: perf: deflate's Huffman setup and hash read faster

- Kind: perf
- Commit: this push
- Found by: bench/perf/archive zip 1.35 of Go's wall; Mac XO_PROF: Deflater.deflate 51 percent, bit_counts, Encoder.generate and index_tokens about 40 percent
- Go reference: compress/flate huffman_code.go (generate, bitCounts), deflate.go hash4
- Test: the archive, compress, png, http corpora (arm64, LLVM, Go backend; output bytes equal Go's) and `xo test --std-module=native/llrt/flate`
- Timing: host 1 A/B bench/perf/archive zip 0.922 of before (0.913-0.930, n=6) for the three changes
- Shipped in: not yet released

`Encoder.generate` hands out the canonical codes in literal order from each length's first code (no list and no sort for each bit length), `bit_counts` keeps its six tables in one allocation, and `hash4` reads the four bytes with one load and a byte swap; `find_match` reads the window bytes through one raw pointer (A/B zip 0.983 on its own, 0.977-0.994, n=15). The compressed bytes are unchanged. Every gzip, zlib, zip and png writer benefits.

## 2026-11-03: perf: the Adler-32 sum takes the modulus once per 5552 bytes

- Kind: perf
- Commit: this commit
- Found by: XO_PROF=cpu of bench/perf/png decode: compress.adler32 was 29% of the run (two modulus operations a byte)
- Go reference: hash/adler32 (nmax)
- Test: internal/stdtest/testdata/corpus/compress and compressfuzz, bench/perf/png

`adler32` (zlib's trailer, written and checked) summed with `% 65521` after every byte; it now adds up to
5552 bytes (hash/adler32's nmax, the most a 32 bit sum holds) before taking the modulus. Same sums.

## 2026-11-03: perf: a level 2 to 9 stream builds only its Deflater's tables

- Kind: perf
- Commit: this commit
- Found by: XO_PROF=cpu of bench/perf/archive zip on host 1: libcstr.memset 27% of the run (each file's stream zeroed 640 KB of hash tables plus 256 KB of the BestSpeed encoder's table it never used)
- Go reference: compress/flate deflate.go NewWriter (go1.26.1)
- Test: internal/stdtest/testdata/corpus/compress and compressfuzz (go, arm64, LLVM), TestCompressFuzz

`flate.new_stream` at levels 2 to 9 no longer builds the Stream's own Blocks and Fast tables (the
Deflater has its own Blocks). New `flate.deflate_again(s, data)` writes data as a stream of its own with
an existing Stream, its hash tables zeroed in place as Go's compressor.reset does; the bytes are the same.

## 2026-11-02: fix: inflating a back reference that grew the output read the old output after it was freed

- Kind: fix
- Commit: this commit
- Found by: Lang 1's race stress (http_gzip, http_gzip_responses and http_client_stream built with --race on linux/arm64: a heap-use-after-free in raw.u8s_copy_back)
- Go reference: none
- Test: internal/llvm TestRaceStdNoUseAfterFree/http_gzip (a --race build reports the use after free before the fix)
- Timing: none
- Shipped in: v0.34.0 (07a089cec, raw.xo) through v0.35.0

When a back reference (a DEFLATE length and distance) did not fit in the
output list's capacity, the inflater made a larger list and copied the
output into it, but the old list's last use was taking its address, so it
was released before the copy read it (gotchas/raw-address-outlives-bytes.md).
The copy read the right bytes as long as nothing reused the block in
between; a --race build reported it on the first growing back reference.
The old list now stays alive past the copy.

## 2026-10-28: perf: hdec_init builds its tables in locals

- Kind: perf
- Commit: this commit
- Found by: archive unzip's profile at main f516907c7 (hdec_init 13%, 44 of its 76 ms the fill loop's `h.chunks[off] = chunk`: a store through the struct's field each time)
- Go reference: compress/flate inflate.go (huffmanDecoder.init)
- Test: internal/stdtest/testdata/corpus/compress and archive (go, arm64, LLVM); TestSelfhostWasm crc32_vectors and archive_formats
- Timing: quiet --ab, 15 rounds, the parent's std as A: archive unzip instructions 0.951, wall 0.996 (0.974 to 1.013, within noise), cycles 0.988 (within noise). With the copy-back commit, against Go (twin.go.txt builds as A): unzip wall 1.036 (1.027 to 1.048), instructions 1.209; gunzip wall 1.01 (1.006 to 1.013), cycles 0.987

The chunk and link tables are local lists until the decoder is made at
the end, so the fill loop stores into a list it owns.

## 2026-10-28: perf: inflate copies a back-reference in bulk

- Kind: perf
- Commit: this commit
- Found by: archive unzip at about 1.26x Go; its CPU profile at main f516907c7 (huffman_block's byte at a time copy loop, `f.out[from + k]` then a push, 186 of 684 ms: 27%)
- Go reference: compress/flate dict_decoder.go (writeCopy: copy() in chunks, the overlapping case repeating its pattern)
- Test: std/native/llrt/raw_test.xo (u8s_copy_back against the byte loop for every distance and length up to 40, shared, unique and full lists); internal/stdtest/testdata/corpus/compress and archive (go, arm64, LLVM); TestSelfhostWasm crc32_vectors and archive_formats
- Timing: quiet --ab, 15 rounds, the parent's std as A: archive unzip wall 0.834 (0.825 to 0.852), instructions 0.814, cycles 0.835; compress gunzip wall 0.941 (0.927 to 0.949), instructions 0.889; compress inflate wall 0.938 (0.925 to 0.944), instructions 0.883. Against Go (bench/perf/archive and compress twin.go.txt builds as A): unzip wall 1.052 (1.037 to 1.062, was about 1.26), gunzip 1.002 (0.986 to 1.007, within noise)

huffman_block appends a back-reference with raw.u8s_copy_back: one
mem_copy when the distance covers the length, else chunks that double
from the pattern's start, in place when the output list is unique and
has room (a shared or full one moves to a list of twice the capacity
first). wasm, whose List[UInt8] holds a word an element, keeps the loop.

## 2026-10-28: perf: the CRC-32 table is a constant

- Kind: perf
- Commit: this commit
- Found by: bench/perf/compress and archive profiles (crc_table built for every inflate stream, every gzip write call, every zip reader)
- Go reference: hash/crc32 (its slicing-by-8 table is built once, ieeeOnce)
- Test: std/native/llrt/flate_test.xo (the constant equals the generating loop; hash/crc32's vectors); internal/stdtest/testdata/corpus/compress and archive (go, arm64, LLVM); TestSelfhostWasm crc32_vectors and archive_formats

crc_table() returns CRC_TABLE, the same 2,048 entries, where each call
built them (2,048 stores and a 2 KiB zeroing). Quiet --ab, 15 rounds,
the parent's std as A: archive unzip wall 0.997 (0.985 to 1.002, within noise), instructions 0.995, cycles 0.989; compress gunzip wall 0.983 (0.962 to 1.003, within noise), instructions 0.987, cycles 0.984. A small fixed cost per stream, not the inflate loop: the unzip and gunzip rows against Go stay where they were.

## 2026-10-28: perf: the deflater's hash tables hold UInt32, as Go's do

- Kind: perf
- Commit: this commit
- Found by: bench/perf/archive zip at 1.222x Go (measured on main 55af0adc5); its CPU profile (_bzero 12%: a new 131,072 and 32,768 entry table of 8 byte Ints zeroed for every deflate stream, one per zip entry)
- Go reference: compress/flate deflate.go (hashHead [hashSize]uint32, hashPrev [windowSize]uint32) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/compress and archive (go, arm64, LLVM; the compressed bytes equal Go's); internal/arm64 archive_formats, http_gzip, crc32_vectors; TestSelfhostWasm archive_formats and crc32_vectors; twincheck's checksums agree on zip, gzip, deflate, unzip

hash_head and hash_prev are List[UInt32] (raw.zero_u32s: packed four
bytes an element natively, a word an element on wasm), the same table
sizes, so the matches and the output are unchanged; half the bytes to zero
for each stream and to read in the match search. Quiet --ab, 15 rounds,
the parent's std as A: archive zip wall 0.959 (0.950 to 0.964); Xo / Go about 1.17 (estimate: 1.222 x 0.959), from 1.222, instructions 0.969; gzip
and deflate (one stream each) instructions within 0.2%.
## 2026-10-28: fix: gunzip and unzip on wasm

- Kind: fix
- Commit: this commit
- Found by: internal/selfhost TestSelfhostWasm archive_formats failing on main (zip checksum error); bisected to 124e378a9 (2026-10-27, inflate's output as a packed List[UInt8])
- Go reference: none (a layout difference between Xo's backends)
- Test: internal/llvm/testdata/golden/crc32_vectors (new: hash/crc32's values through gzip's trailer, every length 0 to 40 round-tripped, a zip of a stored and a deflated file; checked against zlib) on wasm, arm64, LLVM and the Go backend; archive_formats on wasm

flate.list_bytes copied a List[UInt8]'s bytes in one copy from the
native packed layout, which wasm lists do not have (a word an element),
so every inflate on wasm returned garbage (gotchas/packed-list-raw-copy-wasm.md).
On wasm it now copies a byte at a time; the native targets keep the one
copy.

## 2026-10-28: perf: CRC-32 a word a step with arm64's crc32x

- Kind: perf
- Commit: this commit
- Found by: bench/perf/archive unzip at 1.41x Go and compress gunzip at 1.23x (measured on main 55af0adc5); unzip's profile: flate.crc32 13%
- Go reference: hash/crc32 crc32_arm64.go (ieeeUpdate with the CRC32X instructions) (go1.26.1)
- Test: std/native/llrt/flate_test.xo (zlib's IEEE values, whole and split at every offset, crc32_list) and cpu_test.xo (crc32x against its body) on arm64 and llvm; internal/llvm and internal/arm64 archive_formats and http_gzip with Go parity; linux/arm64 in Docker (the AT_HWCAP path); fixed point; test/codegen/intrinsics flate.crc32

std/compress, std/archive and std/http's gzip share flate.crc32: where
the CPU has arm64's CRC32 instructions (every Apple arm64 CPU; Linux's
AT_HWCAP bit), it takes eight bytes a step with one crc32x (cpu.crc32x,
decision 0231's addendum of 2026-10-28), and keeps slicing-by-8
elsewhere (amd64, whose crc32 instruction is the Castagnoli polynomial,
and wasm). Results unchanged. Quiet --ab, 15 rounds, the parent's xo and
std as A: compress gunzip 0.949 (0.941 to 0.953), instructions 0.956;
archive unzip 0.893 (0.888 to 0.902), instructions 0.915. Xo / Go about
1.17 for gunzip (estimate: 1.228 x 0.949) and 1.26 for unzip (1.406 x
0.893).

## 2026-10-27: perf: CRC-32 reads a word a step and Huffman tables reverse codes without a loop

- Kind: perf
- Commit: this commit
- Found by: bench/perf/archive unzip at 1.46x Go; its CPU profile (flate.crc32 13.5%, eight checked byte reads a step; hdec_init 12.4%, a 16 step loop to reverse every code)
- Go reference: hash/crc32 crc32_generic.go slicingUpdate; math/bits Reverse16 as compress/flate inflate.go huffmanDecoder.init uses it (go1.26.1)
- Test: internal/stdtest/testdata/corpus/compress and archive (go, arm64, LLVM); TestStdModules native archive; internal/llvm and internal/arm64 archive_formats, http_gzip, http_gzip_responses; twincheck bench/perf/archive and bench/perf/compress; reverse16 equal to the loop for all 65,536 inputs

The CRC-32 of std/compress, std/archive and the gzip of std/http (one
function in std/native/llrt/flate.xo) takes its eight bytes a step as
one load, and a Huffman decoder reverses each code's bits by four
swaps. Results are the same. Quiet --ab, 15 rounds, the parent's std as
A: bench/perf/archive unzip wall 0.965 (0.958 to 0.984), instructions
0.923; bench/perf/compress gunzip wall 0.987 (0.982 to 0.997), instructions
0.986.

## 2026-10-27: perf: flate's write_tokens keeps the bit buffer in locals

- Kind: perf
- Commit: this commit
- Found by: bench/perf/compress gzip1 CPU profile at 1000 Hz after the code tables (BitWriter.write_bits a call per code, offset_code a call per match)
- Go reference: compress/flate huffman_bit_writer.go writeTokens, writeCode and writeBits (go1.26.1)
- Test: internal/llvm/testdata/golden/archive_formats, lz4_roundtrip, http_gzip, http_gzip_responses (and internal/arm64's); internal/stdtest corpora; twincheck bench/perf/compress and archive; the outputs of gzip, gzip1, deflate and zip byte for byte the parent's

write_tokens holds the pending bits and their count in locals over the
token loop and writes six bytes (put48) once 48 are pending, as Go's
writeTokens does with writeCode and writeBits inlined; the offset code is
computed inline. Quiet --ab, 15 rounds, the parent's std as A: gzip1
wall 0.987 (0.968 to 0.992), instructions 0.911.

## 2026-10-27: perf: flate's length and offset codes by Go's tables

- Kind: perf
- Commit: this commit
- Found by: bench/perf/compress gzip1 (BestSpeed) at 1.57x Go after the first flate fixes; its CPU profile (write_tokens and index_tokens about half)
- Go reference: compress/flate token.go lengthCodes, offsetCodes and offsetCode (go1.26.1)
- Test: internal/llvm/testdata/golden/archive_formats, lz4_roundtrip, http_gzip, http_gzip_responses (and internal/arm64's); internal/stdtest corpora; twincheck bench/perf/compress and archive; the outputs of gzip, gzip1, deflate and zip byte for byte the parent's

length_code and offset_code searched the base tables a step at a time for
every match token, twice a block (index_tokens counts, write_tokens
writes); they are now Go's 256 entry tables, an offset above 255 looked
up as off >> 7 (+ 14) or off >> 14 (+ 28). Quiet --ab, 15 rounds, the
parent's std as A: gzip1 0.553, gzip 0.917, archive zip 0.883. Against
Go: gzip1 0.858 (from 1.57).

## 2026-10-27: perf: packed byte output and Go's fast paths in flate

- Kind: perf
- Commit: this commit
- Found by: bench/perf/compress, the std Go twin (1.43x to 1.94x Go)
- Go reference: compress/flate deflate.go matchLen, deflatefast.go load32 and matchLen, huffman_bit_writer.go writeBits (go1.26.1)
- Test: internal/llvm/testdata/golden/archive_formats, lz4_roundtrip, http_gzip, http_gzip_responses (and internal/arm64's); internal/stdtest compress and archive corpora; bench/perf/compress and archive twincheck

The inflater's output and the bit writer's are a List[UInt8] (one byte an
element; a List[Int] took a word a byte), handed out as Bytes in one copy;
match lengths compare 8 bytes a step and BestSpeed's hash reads 4 bytes in
one load, as Go's do; the bit writer keeps up to 63 bits and writes 6 bytes
once 48 are pending (a streaming take still gives out every whole byte).
Quiet --ab, 10 rounds, the parent's std as A: gzip 0.876, gzip BestSpeed
0.897, gunzip 0.859, deflate 0.872, inflate 0.851. Against Go: gzip 1.25,
BestSpeed 1.57, gunzip 1.29, deflate 1.24, inflate 1.22 (archive zip 1.36,
unzip 1.46).

## 2026-10-27: perf: CRC-32 slicing-by-8, and gunzip checks a member without copying it

- Kind: perf
- Commit: this commit
- Found by: bench/perf/compress, the std Go twin (gunzip 1.95x Go; a third of its time in the checksum and the member copy before it)
- Go reference: hash/crc32 slicing8Update (go1.26.1; Go's arm64 build uses the CRC32 instructions)
- Test: internal/llvm/testdata/golden/archive_formats, lz4_roundtrip, http_gzip, http_gzip_responses; bench/perf/compress and archive twincheck

The IEEE table is eight tables (2048 words), and crc32 takes eight bytes a
step; gunzip computes a member's CRC over the output list in place
(crc32_list) instead of copying the member into a list and then into
Bytes. Quiet --ab, 15 rounds, the parent's std as A: gunzip wall 0.773
(instructions 0.869), about 1.51x Go; gzip and inflate within noise.
Also used by std/archive (zip and gzip).

## 2026-10-21: feature: streaming Compressor and Decompressor

- Kind: feature
- Commit: 11919936
- Found by: decision 0305
- Go reference: compress/flate Writer (Write, Flush, Close) and Reader, compress/gzip, compress/zlib (go1.26.1)
- Test: internal/stdtest/testdata/corpus/compress (160 chunked Compressors with flushes against Go's bytes; 431 streams fed to a Decompressor in pieces against the whole decoders)

`compress.compressor(format, level)` and `compress.decompressor(format,
max_size)` work push style, bytes in and bytes out. A Compressor's
outputs join to Go's bytes for the same writes and flushes. A
Decompressor's outputs join to what `gunzip`, `inflate`, or `unzlib`
gives. Both are move only, as the builders are (core 5.3).

## 2026-10-21: feature: std/compress, Go's gzip, flate, and zlib with max_size

- Kind: feature
- Commit: 6e3bdf2c
- Found by: the std coverage table (decision 0276; owner approval 2026-10-21, decision 0305)
- Go reference: compress/flate (deflate.go, deflatefast.go, huffman_bit_writer.go, inflate.go), compress/gzip, compress/zlib, hash/adler32 (go1.26.1)
- Test: internal/stdtest/testdata/corpus/compress (scripts/stdcorpus compress: 720 writes over every level, 431 decoder cases with Go's results)

`gzip`, `deflate`, and `zlib` write the bytes Go's writers write at every
level (HuffmanOnly, NoCompression, BestSpeed's own encoder, 2 to 9).
`gunzip`, `inflate`, and `unzlib` give Go's output or Go's error, and stop
at `max_size` (default 1 GiB) against decompression bombs. Natively, the
port of compress/flate that std/archive held at levels 5 and 6 moved to
std/native/llrt/flate.xo and gained every level.
