# std/archive changes

## 2026-12-16: feature: tar header fields, link entries, PAX records, zip comment and Extra (task #2362, decision #931)

- Kind: feature (task #2362, decision #931)
- Commit: this commit
- Go reference: archive/tar Header (Typeflag, Linkname, Uid, Gid, Uname, Gname, PAXRecords), Header allowed formats and TestWriteLongHeader; archive/zip FileHeader.Comment and FileHeader.Extra (TestWriterUTF8, TestFileHeaderRoundTrip)
- Change: Entry and TarFile gain uid, gid, uname, gname, link, kind (a new EntryKind: File, Dir, Symlink, Hardlink) and pax (PAX extended header records as text); untar and tar_reader return symlink and hard link entries with empty data instead of refusing them (device, FIFO and contiguous entries stay refused); tar and tar_writer write the fields, choose PAX when a long field, id, time, PAXRecords or PAX-requiring value needs it, sort PAX records and return Go's cannot-encode-header error. Entry and ZipFile gain comment and extra: zip and ZipWriter.add write the comment in the central directory and the extra bytes before the extended timestamp, ZipFile and unzip read them back, add_raw and copy keep them, and the UTF-8 flag accounts for a non-ASCII comment.
- Test: std/archive_test.xo "tar writes Go's bytes for header fields, links and PAX records", "tar and tar_reader read the header fields and link entries", "zip writes and reads Entry comment and Extra like Go", "zip_writer add and add_raw keep Entry comment and Extra" (Go's archive/tar and archive/zip bytes for the same entries); internal/stdtest/testdata/corpus/archive (TAR_SYMLINK and TAR_HARDLINK now read); archivefuzz's 84 link-entry cases regenerated in internal/stdtest/testdata/corpus/archivefuzz
- Shipped in: not yet released

## 2026-12-14: fix: a PAX path that is not UTF-8 is quoted with its bytes again (task #2257)

- Kind: fix
- Commit: this commit
- Found by: stdproven fuzz archive (task #2257, seed 402, case 3700, corpus bc23d6582b6255e0); the task #2156 reference change had switched to quoting text() after this regression, which then disagreed with zip and raw header names
- Go reference: Go's strconv.Quote of the archive's name bytes, \xNN for a byte outside UTF-8, as std/archive's go_q does and as task a491b157a8 set for every name
- Change: parse_pax keeps the raw value bytes for path and GNU.sparse.name (task #1899's Bytes rewrite stored the scan.text_of conversion there, so a PAX path with a byte outside UTF-8 quoted U+FFFD); internal/goref/archive quotes the raw name bytes again for untar and unzip
- Test: std/testdata/fuzz/std_archive_untar_and_unzip_read_archives_as_go_s_archive_tar_and_archive_zip/6a1313c763021ce7 (a PAX path, fails before at the U+FFFD quote) and bc23d6582b6255e0 (a zip central directory name, fails before against the reference)
- Shipped in: not yet released

## 2026-12-09: fix: a PAX record whose length splits a UTF-8 sequence is an error, not a fault

- Kind: fix
- Commit: this push
- Found by: stdproven fuzz archive (task #1899, seed 360, case 468; shrunk corpus 804b8d5ba19ce46b)
- Go reference: archive/tar reader.go parsePAX (the records are parsed on the string's bytes, and ErrHeader comes only from a malformed record)
- Change: parse_pax reads the records on Bytes and slices by their byte lengths, so a length that lands inside a multi-byte UTF-8 sequence no longer reaches a Str slice and faults; keys and values keep std/archive's rule for outside bytes (scan.text_of, an invalid sequence as U+FFFD), and the error cases are Go's: a bad length prefix, a record without '=', or a record whose last byte is not a newline
- Measured: not applicable
- Test: std/testdata/fuzz/std_archive_untar_and_unzip_read_archives_as_go_s_archive_tar_and_archive_zip/804b8d5ba19ce46b (faults before, passes after)
- Affected: every release with PAX reading
- Shipped in: not yet released

## 2026-12-06: test: the last Go archive tests cited; 49 of 49 named (task #1685)

- Kind: test (task #1685), third batch
- The ten tests left after the corpus batches are cited as skips with reasons: TestFileReader and TestFileWriter (the reader's and writer's internal file operations and chunk sizes), TestWriteLongHeader (Linkname, Uname, Gname and PAXRecords are not on Entry), TestWriterErrors (states std's writer API cannot enter: before a header, a negative size, after close), zip's four FileHeaderRoundTrip tests and TestHeaderInvalidTagAndSize (a Header's Extra is written only from a read header, copy/add_raw), and TestUnderSize (it mutates an opened header in memory, which no archive bytes encode)
- Ported as corpus rows through this task: the nine tests of internal/stdtest/testdata/corpus/archivegotests (56 rows), and the four AddFS tests through the existing archive corpus's byte-for-byte add_fs tests
- Test: gotestparity -module archive: 49 of 49 named, 0 tests and 0 cases missing
- Shipped in: not yet released


## 2026-12-06: test: Go's writer tables, second batch (task #1685)

- Kind: test (task #1685), second batch
- More corpus rows: TestWriterTime (the -7h entry's time round trips to the same instant; Go's byte-for-byte archive is not matched because std's writer streams entries with data descriptors, so the row compares the instant), TestWriterCopy (copy() reproduces the entries), TestWriterOffset (a 9-byte offset archive reads whole, as Go's Reader does), TestUSTARLongName (a path needing the USTAR prefix split round trips). New goref kinds: ziptime, zipcopy, zipoffset, ustarlong
- TestWriterAddFS, TestWriterAddFSNonRegularFiles, zip.TestWriterAddFS and zip.TestFSWalkBadFile are already covered by internal/stdtest/testdata/corpus/archive's add_fs tests, which compare Go's Writer.AddFS bytes; cited there
- zip.TestWriterDir has no std surface (std's zip writer takes an entry's data whole; no writer object writes into a directory)
- A negative control (one row's answer prefixed) fails the writer test, as expected
- Test: arm64 and LLVM; gotestparity -module archive: 39 of 49 named, 10 tests and 64 cases left for the next batch
- Shipped in: not yet released


## 2026-12-06: test: Go's archive tables as a corpus (task #1685)

- Kind: test (task #1685), first batch
- Corpus: internal/stdtest/testdata/corpus/archivegotests (scripts/archivegotests) ports five of Go's in-memory archive tests, each row's answer asked of internal/goref/archive: TestReadTruncation (its four archive/tar testdata archives sliced at the table's 40 lengths, read header by header; the count and end class), TestWriterComment (the comment round trips, and 65536 bytes is refused), TestWriterUTF8's valid-UTF-8 rows (the header flags and names round trip), TestWriterDirAttributes (a directory's local header carries no method, sizes, crc or data descriptor), and TestOpenReaderInsecurePath (the archive Go flags ErrInsecurePath is refused; Go's own archive literal). New goref kinds: trunc, zipcomment, zipcommentlen, zipflags
- Departs from Go where std/archive does by design: a GNU sparse type entry is refused (not a file or a directory, std.md 18), so the sparse-format vectors end at that entry
- Skips, cited in std/archive_test.xo with reasons: the FileInfoHeader family, numeric and PAX record formatters, HeaderAllowedFormats and HeaderRoundTrip, the reader's buffering tests, the GNU sparse block builders, zip's AddFS bad file, and raw header tests (14 tests)
- Remaining (this task's next batch): TestFileReader, TestFileWriter, TestUSTARLongName, TestWriteLongHeader, TestWriterAddFS, TestWriterAddFSNonRegularFiles, TestWriterErrors, zip's FileHeaderRoundTrip four, TestHeaderInvalidTagAndSize, TestUnderSize, TestWriterAddFS, TestWriterCopy, TestWriterDir, TestWriterOffset and TestWriterTime (18 tests, all with a std surface)
- Test: the corpus passes on arm64 and LLVM; gotestparity -module archive: 31 of 49 named, 18 tests and 82 cases missing
- Shipped in: not yet released

## 2026-12-04: test: corrupt archives are errors, as Go's readers' tables

- Kind: test
- Commit: this commit
- Found by: task #1292 (the corpus carries Go's written archives; the named invalid-input rows were only in the property test)
- Go reference: archive/zip reader_test.go TestInvalidFiles, archive/tar reader_test.go Reader's end cases (go1.26.11)
- Test: std/archive_test.xo "as Go's archive readers: corrupt input is an error, and zero blocks end a tar"
- Shipped in: not yet released

Zeroes and a repeated end of central directory signature are not a zip
archive, one or two full zero blocks end a tar with no entries, and a bad
header is an error.

## 2026-11-23: fix: a zip64 directory size and offset past Int together are an error, not a fault

- Kind: fix
- Commit: this push
- Found by: xo vet XO0923 (task #803, decision 0761) over std
- Go reference: archive/zip reader.go readDirectoryEnd (baseOffset in int64, which wraps; the check on baseOffset + directoryOffset)
- Change: the base offset is computed with Go's wrapping arithmetic and the check is on the end offset minus the directory size, which cannot wrap; before, a zip64 end record with both fields near 2^63 faulted the reader
- Measured: not applicable
- Test: std/native/archive_test.xo "unzip of a zip64 end record whose directory size and offset pass Int together is an error, not a fault" (faults before, passes after)
- Affected: every release with zip64 reading
- Shipped in: not yet released

## 2026-11-19: security: GO-2026-4869 is the old GNU sparse map limit logged on 2026-11-13

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #401), Go vulnerability database entries fixed after Go 1.26.0
- Go reference: archive/tar reader.go readOldGNUSparseMap (Go 1.26.11, the fix for GO-2026-4869)
- Change: none; Xo was not affected
- Measured: not applicable
- Test: std/native/archive_test.xo "an old GNU sparse map past 1 MiB is too long (Go 1.26.11's readOldGNUSparseMap)"
- Affected: no release
- Shipped in: not yet released

The 2026-11-13 entry "an old GNU sparse map is read to 1 MiB at most" is the port of Go's fix for GO-2026-4869; this entry names the advisory. Nothing changed.

## 2026-11-17: perf: tar writes header digits in place and sizes its output once

- Kind: perf
- Commit: this push
- Found by: task #88, the tar row of bench/perf/archive at 1.080 of Go
- Go reference: archive/tar formatter.formatOctal, Writer (one buffer, zero padding written as a block)
- Test: internal/stdtest/testdata/corpus/archive (tar writes Go's bytes); std/archive module tests
- Timing: a 60,000 archive tar loop on the Mac, 4.24 to 2.07 s user (same checksum); host 1 xo bench --ab on bench/perf/archive tar: wall 14.72 to 7.73 ms (0.525, 95% 0.508 to 0.534), rss 1992 to 1672 KB

Octal header fields were built as strings and copied; they are now
written digit by digit into the header block. The checksum sums the two
spans around the checksum field without a per byte branch, padding and
the two end blocks are written as zeroed blocks, and `tar` sizes its
builder from the entries before writing.

## 2026-11-16: perf: zip_writer reuses one deflate stream and compares matches a word at a time

- Kind: perf
- Commit: this push
- Found by: task #101, the zip_writer row of bench/perf/archive over 1.05 (1.154 on host 1)
- Go reference: archive/zip Writer (compressors are reset per file, flate.Writer.Reset); compress/flate matchLen
- Test: std/native/llrt/flate_test.xo ("a reset stream writes what a new stream writes"); internal/stdtest/testdata/corpus/archive (zip_writer writes Go's bytes)
- Timing: bench/perf/archive zip_writer, 8.37G to 7.77G instructions retired on the Mac (-7%); host 1 --ab in std/evidence/archive/perf.md

Each entry a `ZipWriter` started built a new deflate stream, allocating
and zeroing its hash tables; it now resets the one stream in place, as
Go's Writer resets its compressor. The match finder compares 8 bytes at
a time without overflow checks. The written bytes are unchanged.

## 2026-11-16: fix: untar quotes a name that is not UTF-8 as Go does

- Kind: fix
- Commit: this push
- Found by: task #116, archive fuzz seed 2 case 4986 (a PAX path with a 0xbc byte)
- Go reference: archive/tar Reader (the header's Name holds the archive's bytes); std/rt quotes them with strconv.Quote
- Test: internal/stdtest/testdata/corpus/archivefuzz (afRegress {2, 4986})

An untar or tar_reader error that names an entry ("is not a file or a
directory", "entry path ... leaves the archive") quoted the entry's name
after its bytes outside UTF-8 became U+FFFD (decision 0259), while the Go
backend and unzip quote the archive's bytes as Go does (`\xbc`). It now
quotes the bytes for a header name, a GNU long name, a USTAR prefix and
a PAX path, so every backend gives the same message. The entry's path
is unchanged.

## 2026-11-16: perf: zip_writer buffers its writes (Go's 4096 byte bufio)

- Kind: perf
- Commit: this push
- Found by: task #101, the zip_writer row of bench/perf/archive over 1.05
- Go reference: archive/zip Writer (NewWriter wraps the destination in a 4096 byte bufio.Writer)
- Test: internal/stdtest/testdata/corpus/archive (zip_writer writes what unzip and zip_reader read; zip_writer with comments, stored entries, and an offset writes Go's bytes, small headers and 70000 byte bodies)
- Timing: bench/perf/archive zip_writer 1.278 to 0.904 of Go (Mac; host 1 row to follow)

A `ZipWriter` wrote each local header, body chunk, and central record
to its file as its own write call. It now collects them in a 4096 byte
buffer, as Go's Writer does, writes a chunk of 4096 bytes or more
straight through, and flushes at `close`. The archive bytes are the same.

## 2026-11-15: feature: TarWriter.add_fs and ZipWriter.add_fs (Go's Writer.AddFS)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): tar.Writer.AddFS, zip.Writer.AddFS
- Go reference: archive/tar writer.go and archive/zip writer.go AddFS (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archive (scripts/stdcorpus archive): a tree of directories and files with set modes and times (a 70000 byte file, an empty directory, a long UTF-8 name, an empty file) written by both writers, against Go's AddFS of the same tree as an fstest.MapFS: Go's archive bytes; a symbolic link's error and a missing root (arm64, LLVM, Go)
- Timing: none

`w.add_fs(src)` adds every directory and file of an Fs in walk order, with
their modes and times, reading each file in 64 KiB pieces. A symbolic link
is an error (Go's tar AddFS writes it as a link).

## 2026-11-15: feature: tar_reader, a tar archive read entry by entry (Go's tar.Reader)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): tar.NewReader, Reader, Reader.Next, Reader.Read
- Go reference: archive/tar reader.go (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archive (scripts/stdcorpus archive): every tar fixture (TAR_CASES, TAR_REFUSED) whole and cut at each block's start, 100 bytes in and its last byte, read in pieces of 1, 7, 512 and 100000 bytes, gives untar's entries or error (832 runs); a 200000 byte entry under a PAX name streamed and skipped
- Timing: none

`archive.tar_reader(f)` reads a tar archive from a File as Go's tar.Reader
does. The native backends run untar's header step over a buffer that
grows only for a header (a PAX or long name record up to 1 MiB, an old GNU
sparse map) or a sparse file's data, so `untar` and `tar_reader` share one
reader of the format.

## 2026-11-15: feature: tar_writer, a tar archive written entry by entry (Go's tar.Writer)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): tar.NewWriter, Writer, WriteHeader, Write, Flush, Close
- Go reference: archive/tar writer.go (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archive (scripts/stdcorpus archive): a file, a directory, a 70000 byte entry in 9000 byte writes, a long UTF-8 name with a nanosecond time (PAX), a write too long, missed bytes before flush and before the next entry: Go's archive bytes and each step's error text (arm64, LLVM, Go)
- Timing: none

`archive.tar_writer(f)` writes a tar archive to a File as Go's tar.Writer
does, holding one header in memory rather than the archive.


## 2026-11-15: feature: raw zip entries (Go's Writer.Copy, CreateRaw, File.OpenRaw, DataOffset)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655)
- Go reference: archive/zip (writer.go Copy, CreateRaw, writeHeader, fileWriter.writeDataDescriptor; reader.go OpenRaw, DataOffset) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archive (scripts/stdcorpus archive): Go's Writer.Copy of every entry of 4 Go-written archives (deflated, stored, a directory, an entry comment, an extra field, a UTF-8 name, after a prefix with and without SetOffset, zip64) with Go's bytes, each entry's DataOffset and OpenRaw bytes, the copy read back; 12 CreateRaw entries (stored and deflated, flags 0, 0x8, 0x800, a directory) with Go's bytes (arm64, LLVM, Go)
- Timing: none

`ZipWriter.copy(r, f)` copies an entry without inflating and deflating
it again, `ZipWriter.add_raw(f, raw)` writes already compressed bytes,
and `ZipReader.raw(f)` and `data_offset(f)` give an entry's stored bytes
and their offset.

## 2026-11-15: feature: zip comments, stored entries, and an offset after a prefix

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): zip.Writer.SetComment, zip.Store, zip.Writer.SetOffset
- Go reference: archive/zip (writer.go SetComment, SetOffset, CreateHeader; reader.go Comment) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archive (scripts/stdcorpus archive): 60 archives of 1 to 4 entries with comments of 0 to 65536 bytes, stored or deflated, with Go's bytes and read back; Go's Reader.Comment of 5 Go-written archives (one not UTF-8); the streamed writer with set_comment and stored entries; an archive after a 100 byte prefix in memory and streamed (arm64, LLVM, Go)
- Timing: none

`zip(entries, comment:, method:, offset:)`, `ZipWriter.add(e, method:)`,
`create(path, mode, method:)`, `set_comment` and `set_offset` write what
Go's zip.Writer writes; `ZipReader.comment()` reads the comment back.

## 2026-11-14: security: unzip and gunzip bound what they inflate; xo mod caps a module zip as Go

- Kind: security
- Commit: this commit
- Found by: Xo Lang 2, answering the lead's question on 0.51.0's callers of the flate decoders after the std/compress review
- Go reference: archive/zip reader.go checksumReader (ErrFormat once a file passes UncompressedSize64); golang.org/x/mod/zip (MaxZipFile, MaxGoMod, MaxLICENSE)
- Affected: Xo 0.51.0 and earlier: unzip and ZipReader.read inflated a deflated file to its end before comparing it with its declared size (native); unzip and gunzip had no output limit (every backend); `xo mod` fetches through a proxy
- Test: golden archive_inflate_limits (unzip at its declared total and one byte under, a file declaring 100 bytes that inflates to 10 MB, gunzip at and past max_size); a 204 KB zip whose one file declares 100 bytes and inflates to 200 MB: 276 MB peak in 0.51.0, 3.6 MB now, both `zip: not a valid zip file`
- Timing: none (the limits are checks on sizes already computed)
- Shipped in: 0.51.1

`unzip(data, max_size)` sums the sizes the central directory declares and fails with `unzip: zip: files exceed max_size (N bytes)` before inflating anything; each deflated file stops as its output passes its declared size, so a file cannot hold more than it declares. `gunzip(data, max_size)` stops as its output passes max_size (`gunzip: gzip: output exceeds max_size (N bytes)`), as std/compress's gunzip. Both default to 1 GiB. `xo mod` reads a module zip with max_size 500 MB (Go's MaxZipFile), and refuses an xo.mod or LICENSE over 16 MB (Go's MaxGoMod and MaxLICENSE).

## 2026-11-13: security: untar's sparse holes are 1 GiB at most per archive (native)

- Kind: security
- Commit: this commit
- Found by: Xo Lang 2's second read of the Go 1.26.11 tar port (a 10 KB archive took untar to 8.2 GB of memory)
- Go reference: none (archive/tar's sparse reader is lazy: Go returns no buffer)
- Affected: Xo 0.50.1 and earlier, native backends: untar
- Test: std/native/archive_test.xo: an 8 GiB sparse file is refused before any allocation, a 1 MiB one is expanded to its size (fails without the change)
- Timing: an exactly 1 GiB sparse file reads in 68 ms on the Mac (the zeros are written 64 KiB at a time, where they were written a byte at a time)
- Shipped in: not yet released

A PAX sparse entry declares its logical size, and untar built that many bytes in memory, so a small archive could declare terabytes. The holes of all sparse files in one archive now add at most 1 GiB (std/compress's max_size default); past it untar fails with `archive/tar: sparse files expand past 1 GiB`. Above some sizes the old code also returned an empty entry instead of its data.

## 2026-11-13: security: an old GNU sparse map is read to 1 MiB at most (untar, native)

- Kind: security
- Commit: this commit
- Found by: Go 1.26.11's archive/tar changes (Lang 2's toolchain bump list), reviewed against the port
- Go reference: archive/tar reader.go readOldGNUSparseMap (go1.26.11: maxSpecialFileSize, errSparseTooLong)
- Affected: Xo 0.50.1 and earlier, native backends: untar
- Test: std/native/archive_test.xo: 2047 extended blocks read, 2048 are "sparse map too long", as go1.27.4 (fails without the change)
- Timing: none
- Shipped in: not yet released

The extended blocks of an old GNU sparse header were read to the end of the chain however long; past 1 MiB of map (the header's 97 bytes and 512 a block) untar now stops with `archive/tar: sparse map too long`, as Go. No list was built, so this bounds work, not memory.

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/archive's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-04: feature: zip and zip_writer write zip64 as Go does

- Kind: feature
- Commit: this push
- Found by: the zip differential for the owner's v0.38.1 "not tested yet" list; decision 0499 (owner accepted 2026-11-04)
- Go reference: archive/zip Writer.Close (the zip64 end record and locator past 65,534 entries or 4 GB, the zip64 extra field for an entry past 4 GB or at an offset past it), fileWriter.close and writeDataDescriptor (reader version 45, 64-bit sizes in the data descriptor)
- Test: golden zip_entry_limit (65,534 to 65,537 entries, native bytes equal to the Go backend's), the zip differential harness against Go's reader
- Shipped in: not yet released

`zip` and `zip_writer` no longer refuse a 65,536th entry or an archive, entry or offset past 4 GB: they write zip64 records where Go's writer does, and the archive is byte for byte the Go backend's (Go's writer). An archive under the limits is unchanged.

## 2026-11-04: fix: zip refuses a 65,536th entry instead of writing a wrong count

- Kind: fix
- Commit: this push
- Found by: the zip differential for the owner's v0.38.1 "not tested yet" list (Xo Lang 2): native `zip` of 65,537 entries wrote 1 as the end record's count
- Go reference: archive/zip writes a zip64 end record past 65,534 entries or 4 GB; Xo writes no zip64 yet (std.md 18)
- Test: golden zip_entry_limit (65,535 entries, then the 65,536th, on every backend)
- Shipped in: not yet released

`zip` wrote the end record's 16-bit entry count modulo 65,536, so an archive of 65,537 entries said it held 1; Go's reader still read it (it compares the counts modulo 65,536), but a stricter reader does not. `zip` now refuses the 65,536th entry with `zip: more than 65535 entries (zip64 is not supported)` and an archive past 4 GB with `zip: archive larger than 4 GB (zip64 is not supported)`, the limits `zip_writer` already had natively. The Go backend's `zip` and `zip_writer`, which let Go write zip64, refuse at the same counts, so every backend gives the same result.

## 2026-11-04: fix: a NUL byte in an entry name is named, not "leaves the archive"

- Kind: fix
- Commit: this push
- Found by: the owner's v0.36.0 evaluation (darwin/amd64)
- Go reference: archive/zip and archive/tar take the name as it is; Xo's path rules (std.md 18) refuse a name with a NUL byte
- Test: archive_test.xo "unzip names a NUL byte, not the archive's root"
- Shipped in: not yet released

`unzip`, `untar` and `zip_reader` refused a name containing a NUL byte with `entry path "..." leaves the archive`. It now says `entry path "..." contains a NUL byte`; every other refused name keeps the old text.

## 2026-11-04: docs: a directory entry's data is empty whatever the archive stores

- Kind: docs
- Commit: this push
- Found by: the owner's v0.36.0 evaluation (the fuzz test: a zip entry whose Unix mode says directory but which has data)
- Go reference: archive/zip's Reader hands the entry's data to the caller
- Test: archive_test.xo "unzip keeps a directory's contract"
- Shipped in: not yet released

Decided: `Entry`'s contract stays (a directory's `data` is empty), so `unzip` of such an entry returns a directory with no data where Go would let the caller read the data. An error would refuse archives Go reads, and keeping the data would give a directory a body the writers ignore. The declaration's doc comment says so.

## 2026-11-04: perf: a ZipReader read no longer builds the fixed Huffman decoder

- Kind: perf
- Commit: this push
- Found by: the host 1 row zip_reader 1.147 of Go against unzip 0.995 for the same entries, and the Mac XO_PROF (flate.hdec_init 21 percent)
- Go reference: compress/flate's fixedHuffmanDecoder (built once, in a sync.Once)
- Test: corpora archive, compress, png on arm64 and the Go backend; flate_test.xo compares the constant with hdec_init
- Timing: host 1 A/B zip_reader 0.857 of before (0.848-0.879, n=6), about 0.95 of Go's wall
- Shipped in: not yet released

`flate.fixed_decoder()` is a constant 512 entry chunk table (no links: the fixed code has no code longer than 9 bits) in place of 288 pushes and an `hdec_init` on every call. `ZipReader.read` called it for each entry, and a small zip entry is often one fixed block; every gzip, zlib and zip reader call benefits.

## 2026-11-03: feature: zip_open (a zip archive read from a File)

- Kind: feature
- Commit: this commit
- Go reference: archive/zip (go1.26.1): `NewReader(io.ReaderAt, size)`
- Test: the archive corpus `zip_open reads a File as zip_reader reads the bytes` (every ZIP_CASES row) and `zip_open walks a large archive from the File`; a real file on macOS (2,000 entries) in a scratch program
- Timing: none yet

`zip_open(f, size)` reads the last 66 KiB, finds the end record and, if the directory lies before it, reads from the directory's start (the zip64 and prepended-data rules of `zip_directory_at` unchanged); `ZipReader.read` then reads one entry's local header and bytes with `File.read_at`. `ZipReader.read` `uses fs.read`.

## 2026-11-03: feature: zip_writer

- Kind: feature
- Commit: this commit
- Go reference: archive/zip (go1.26.1): `Writer.CreateHeader`, `Writer.Close`
- Test: the archive corpus `zip_writer writes what unzip and zip_reader read` and `zip_writer refuses a bad path and a write without create` (arm64, LLVM, Go backend)
- Timing: none yet (the writer is bound by the File)

`zip_writer(f)` writes local header, deflated data and data descriptor per entry to the File and the central directory at `close`. `zip` shares the header, descriptor and directory builders with it (`zip_new_header`, `zip_local_header`, `zip_descriptor`, `zip_central`), with the same bytes as before. The streamed entry is the writer's current one (`create` then `write`), not a separate `EntryWriter` as the decision sketched.

## 2026-11-03: feature: zip_reader, ZipReader.files and ZipReader.read

- Kind: feature
- Commit: this commit
- Go reference: archive/zip (go1.26.1): `NewReader`, `Reader.File`, `File.Open`
- Test: the archive corpus: `zip_reader reads one entry at a time what unzip reads` (every ZIP_CASES row and every ZIP_REFUSED row against `unzip`) and `zip_reader lists sizes and kinds before inflating`, on arm64, LLVM and the Go backend
- Timing: host row follows in std-twin-ziprd-2026-11-03.md (bench/perf/archive, workload zip_reader)

`zip_reader(data)` reads the central directory and applies `unzip`'s path and kind rules to every entry without inflating any; `files()` lists them (path, sizes, mode, time) and `read(f)` inflates one and checks its CRC. `unzip` is now the same two steps in a loop (`zip_directory`, `zip_meta`, `zip_read`), with unchanged results and errors. The native module's own header struct is `ZipHdr` (it was `ZipFile`, the public type's name).

## 2026-11-03: perf: zip writes every file with one flate stream

- Kind: perf
- Commit: this commit
- Found by: bench/perf/archive zip 1.35 of Go's wall on host 1 (bench/results/std-twin-rows-2026-11-03.md)
- Go reference: archive/zip writer.go (its compressor Writers come from a sync.Pool), compress/flate deflate.go reset (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archive and archivefuzz (go, arm64, LLVM), TestArchiveFuzz

`archive.zip` deflates all files with one flate Stream, reset between them, instead of a new Stream
(640 KB of hash tables) for each. The archive bytes are the same. Quiet `xo bench --ab` on host 1, 15
rounds, Xo / Go wall of zip: 1.352 to 1.203 (with the compress change above; the unused-tables change
alone gave 1.229).

## 2026-11-02: fix: untar and unzip of hostile archives no longer fault, and read as Go does

- Kind: fix, security
- Commit: this commit
- Found by: the archive fuzz harness (internal/stdtest/archivefuzz_test.go: archives from Go's tar and zip writers and hand-built tar headers, cut short or with fields changed, against the Go backend's untar and unzip), seeds 1 to 16
- Go reference: archive/zip reader.go (Reader.init, readDirectoryHeader, findBodyOffset, the NTFS extra time, unixModeToFileMode), archive/tar reader.go (Reader.next's global header, tryReadFull, readSpecialFile, readOldGNUSparseMap, validateSparseEntries), strings.Reader.ReadAt, time.Time.UnixNano (go1.26.1)
- Test: internal/stdtest/testdata/corpus/archivefuzz (2,010 cases: seed 1's and the later seeds' cases that found these) on arm64, LLVM and the Go backend; TestArchiveFuzz seeds 2 to 16; internal/llvm and internal/arm64 archive goldens; std/native archive module tests
- Timing: none (a correctness and security fix; the extra checks run once per header or directory entry)
- Shipped in: v0.11.0 (dbd0ec952, the native port: the zip local header read with no check for a negative offset, the tar, PAX and NTFS time conversions, the zip file type rule, the global header skip, the padding and special-header reads, the raw-name quoting) through v0.35.0; the zip directory count's `unexpected EOF` reply from v0.24.0 (004dd2d45) through v0.35.0; fixed in v0.36.0 (943e349c5)

On native builds an archive could crash the program instead of returning
an error: a zip whose central directory, with the base offset Go
computes, put a local header before the start of the data (an index out
of range; Go: `strings.Reader.ReadAt: negative offset`), a tar or PAX
modification time past the year 2262 or a zip NTFS time with its top bit
set (an integer overflow; Go wraps, as Time.UnixNano does). Each now
gives Go's answer, and a 64-bit field is read as Go's int64(uint64) with
a wrapping shift. The rest gave a
different answer from Go:

- a tar archive that ends inside an entry's padding, or without its two
  zero blocks after a header's padding, was `unexpected EOF`; Go reads
  the padding with tryReadFull, whose short read is the end of the
  archive, so the entries before it are returned;
- a PAX global header (`g`) was skipped before its name was checked; Go
  returns it from Next under its own name (or its own `path` record), so
  a global header named `.`, empty, or `../up` is the path error, and the
  records and long name read before it no longer apply to the next entry;
- an old GNU sparse header (`S`) in a non-GNU archive, or with an
  invalid sparse map, is `invalid tar header` before the type check;
- a PAX or long-name header claiming more than 1 MiB with fewer bytes
  left is `unexpected EOF`, not `header field too long`;
- a zip whose entry count disagrees with its directory now gives the
  reason the directory stopped (`zip: not a valid zip file` for a bad
  signature, `EOF` when nothing is left), not always `unexpected EOF`; a
  local header cut short is `EOF`;
- a zip entry name that is not UTF-8 is quoted in errors as Go quotes its
  bytes (`\xNN`);
- a zip entry with an unknown Unix file type in its attributes is a
  regular file, as in Go.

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

## 2026-10-21: fix: untar and unzip read as Go's archive/tar and archive/zip

- Kind: fix
- Commit: 004dd2d4
- Found by: differential test against Go
- Go reference: archive/tar Reader (parsePAX, validPAXRecord, readHeader's pre-Go 1.8 prefix, readGNUSparsePAXHeaders, readGNUSparseMap1x0 and 0x1, the sparse reader), archive/zip readDirectoryEnd, readDirectory64End, readDirectoryHeader's zip64 extra field (go1.26.1)
- Test: std/native/archive_test.xo (395 cases: gzip of generated data at 84 sizes and alphabets, gunzip of 150 streams of every level with corrupted, concatenated, and trailing-junk ones, tar and zip of 100 entry lists, and untar or unzip of Go's 61 small test archives)

Native builds read some archives differently from Go: a PAX path with
a zero byte, and a PAX header whose records were malformed at the end
of the archive, were accepted (Go: `archive/tar: invalid tar header`);
a header that Go 1.7 wrote with a USTAR prefix in a GNU header lost
the prefix; GNU sparse files described by PAX records (formats 0.0,
0.1, and 1.0) came out as their raw data under the `GNUSparseFile.0/`
name; and zip64 archives were an error. Each now gives Go's entries
or Go's error. gzip, gunzip, tar, and zip had no other difference.

## 2026-10-24: fix: a zero byte in an entry path is refused

- Kind: fix
- Found by: differential fuzzing against the Go backend
- Go reference: archive/tar Writer (validPAXRecord refuses a NUL in a path record)
- Test: internal/llvm/testdata/golden/archive_formats (nul path); unzip of a NUL name is by the shared archive_path

`archive.tar` wrote an entry path with a zero byte (`"a\0b"`) into the
header on native builds, and failed on the Go backend; `zip` and `unzip`
accepted it on every backend (Go's own zip does too). A zero byte is now
part of the entry-path rule, beside empty, absolute, and `../` paths
(a C API truncates the name at it): tar and zip return `archive: bad
entry path`, and unzip returns `entry path ... leaves the archive`, on
every backend. This is stricter than Go's zip, as the path rule already is.
