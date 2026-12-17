# std/gguf feature audit (decision 0691)

Every feature spec/std.md section 95 and decision 0754 promise for std/gguf, each with the test that holds it
(`std/gguf_test.xo:NAME` is the `test "NAME"` there). The reference is llama.cpp's ggml (gguf.cpp's reader: the
header, the typed metadata, the tensor table, the data at the alignment, ggml's block sizes per type), checked against
a reference reader in std/evidence/gguf/interop.md. No Go package maps to the module in scripts/stdaudit/map.txt.
Keep this list current in each std/gguf change (0691 item 4). Written 2026-12-17 (xo-1, task #2405).

- [x] load: the version, alignment, metadata and tensor table; no tensor read | 0754 | std/gguf_test.xo:load reads the metadata and the tensor table
- [x] str and int read metadata; None for a missing key | spec 95 | std/gguf_test.xo:load reads the metadata and the tensor table
- [x] count, get and region: a tensor's bytes in place | spec 95 | std/gguf_test.xo:load reads the metadata and the tensor table
- [x] versions 2 and 3 load; a missing file is an Fs error; a shape is kept in ggml's order | spec 95 | std/gguf_test.xo:version 2 loads, a missing file is an Fs error, and a shape stays in ggml's order
- [x] a file that is not GGUF, or of another version, is an error | spec 95 | std/gguf_test.xo:a file that is not GGUF or of another version is an error
- [x] the data starts at the table's end rounded up to the alignment | spec 95 | std/gguf_test.xo:data_start is the table's end rounded up to the alignment, and a tensor's bytes are there in the file (task #942)
- [x] every tensor's bytes checked inside the file; lengths, alignments, shapes and offsets past Int are errors | 0754 | std/gguf_test.xo:lengths, alignments, shapes and offsets past Int are errors
- [x] a shape whose count passes Int is an error for a type not known too | spec 95 | std/gguf_test.xo:a shape whose count passes Int is an error for a kind not known too
- [x] the files ggml refuses are errors | spec 95 | std/gguf_test.xo:files ggml refuses are errors
- [x] kind_info: a type number's name, values a block and bytes a block | spec 95 | std/gguf_test.xo:kind_info names a type and its block
- [x] ggml's block sizes (Q8_1 is 36 bytes a block) | spec 95 | std/gguf_test.xo:a Q8_1 tensor is 36 bytes a block, as ggml's block_q8_1 (task #1443)
- [x] a file of metadata only needs no padding; a tensor of an unknown type ends at the next tensor | spec 95 | std/gguf_test.xo:a file of metadata only needs no padding, and an unknown type ends at the next tensor
- [x] every metadata value type (Int, Num, Bool, Str, List) and a hostile file without a fault | 0764 | std/gguf_test.xo:std/gguf loads a file as the format's rules say, and a hostile one without a fault
- [x] a table of many tensors of an unknown type loads in linear time | 0760 | std/gguf_test.xo:a table of 200,000 tensors of an unknown type loads in linear time
- [x] a file of many metadata entries loads in linear time | 0760 | std/gguf_test.xo:a file of many metadata entries loads in linear time (scaling guard: many_kv)
