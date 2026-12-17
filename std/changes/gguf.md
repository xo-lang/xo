# std/gguf changes

## 2026-12-17: test: the feature audit (std/evidence/gguf/features.md)

- Kind: test
- Commit: this push
- Found by: task #2405 (decision 0691): the feature audit found promised features with no test
- Reference: llama.cpp's gguf.cpp reader
- Measured: no speed claim
- Test: std/gguf_test.xo "version 2 loads, a missing file is an Fs error, and a shape stays in ggml's order"

## 2026-12-08: fix: a metadata array of an unknown element type is refused, also when empty (task #1832)

- Kind: fix
- Commit: this push
- Found by: fuzzrot run 28 (host 3), the Go-reference property at seed 404
- Go reference: gpustack/gguf-parser-go v0.28.4 ("invalid array element type") and ggml's gguf.cpp
- Change: an array's element type outside 0 to 12 is a Format error before its count is read; an empty array of type 65545 loaded as an empty list
- Test: gguf_test.xo "files ggml refuses are errors" (empty array of an unknown type), and the saved fuzz case std/testdata/fuzz/std_gguf_loads_a_file_as_the_format_s_rules_say_and_a_hostile_one_without_a_fault/54ed88f34abfdacb, both failing before the fix

## 2026-12-04: fix: a Q8_1 tensor is 36 bytes a block, as ggml's block_q8_1

- Kind: fix
- Commit: this commit
- Found by: task #1443's reference property (a tensor the module sized 80
  bytes was 72 to github.com/gpustack/gguf-parser-go v0.28.4)
- Go reference: ggml's block_q8_1 (two 2 byte halves, d and s, then 32
  quants) and gguf-parser-go's GGMLTypeQ8_1 trait (BlockSize 32, TypeSize
  36)
- Test: std/gguf_test.xo "a Q8_1 tensor is 36 bytes a block, as ggml's
  block_q8_1" (fails before: "gguf: w: 80 bytes at 0 outside the data's
  72"), the property's reference comparison now covers the kind, and the
  frozen gguffuzz corpus's three Q8_1 cases carry the corrected sizes
- Shipped in: not yet released

`kind_info` sized Q8_1 as 40 bytes a block, where a block is 36: a Q8_1
tensor was 4 bytes a block too large, so a file whose next tensor starts
where ggml puts it was refused as short, and a tensor's reported size was
wrong. Every other kind's size matched the reference's table.

## 2026-12-04: feature: File.data_start gives the byte offset where tensor data starts

- Kind: feature
- Commit: this commit
- Found by: xo-ai request (task #934), task #942
- Go reference: none (Xo's own API; ggml's gguf.cpp computes the same offset)
- Test: std/gguf_test.xo ("data_start is the table's end rounded up to the alignment, and a tensor's bytes are there in the file (task #942)")
- Shipped in: not yet released

`data_start()` is the file offset of the tensor data: the end of the tensor table rounded up to the alignment, or the file's length when it has no tensors. A tensor's bytes are at `data_start() + offset`, so a reader can read them with plain file reads (examples/llm's expert tensors) instead of keeping a separate index.

## 2026-11-23: fix: files ggml refuses are errors, and a table of unknown types loads in linear time

- Kind: fix, security, perf
- Commit: this commit
- Found by: security review for decision 0616 evidence, task #788 (checked against llama.cpp's gguf.cpp)
- Go reference: none (Xo's own API; ggml's gguf.cpp is the reference reader)
- Test: std/gguf_test.xo ("a table of 200,000 tensors of an unknown type loads in linear time", "files ggml refuses are errors", "a file of metadata only needs no padding, and an unknown type ends at the next tensor")
- Shipped in: not yet released

`load` refuses what ggml refuses, so a file reads the same way in both: an empty or repeated metadata key, a `general.alignment` that is not a uint32 or not a power of two, a repeated tensor name or one of 64 bytes or more, more than 4 dimensions, a row that is not whole blocks of its type, and a tensor whose offset is not where the tensors before it end (rounded up to the alignment; after a type this module does not know, any aligned offset past it), and a metadata array whose elements are arrays (it read arrays nested 9 deep, each level reserving room for up to the bytes left). A file with no tensors needs no padding after its header. A tensor of an unknown type was sized by comparing its offset with every other tensor's, so a table of n such tensors took n squared steps (160,000 took 12.5 s on an M2 Ultra); it is one pass now.

## 2026-11-23: fix: hostile lengths and shapes are errors, not faults

- Kind: fix, security
- Commit: this commit
- Found by: review for decision 0616 evidence, task #788
- Go reference: none (Xo's own API)
- Test: std/gguf_test.xo ("lengths, alignments, shapes and offsets past Int are errors", "a shape whose count passes Int is an error for a kind not known too")
- Shipped in: not yet released

`load` of a file whose string length, alignment, tensor dimension or offset is near or past Int's range returns a `Format` error. A tensor whose shape's product passes Int is an error for every type, as ggml's gguf.c refuses it: one of a type this module does not know loaded, and its `count` faulted. It faulted with an integer overflow (a hostile model file stopped the program): `text` added the length to the position, the data start added the alignment, and a tensor's size multiplied its dimensions unchecked. A negative dimension is now an error too.

## 2026-11-23: feature: GGUF files, versions 2 and 3

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/gguf_test.xo ("load reads the metadata and the tensor table" and two more)
- Shipped in: not yet released

New module. `load` maps the file and reads the header, the metadata and the tensor table, checked; `get`, `region`, `str`, `int`, and `kind_info` for a tensor type number's name and block size. No tensor is read at load.
