# std/gguf changes

## 2026-11-23: fix: hostile lengths and shapes are errors, not faults

- Kind: fix, security
- Commit: this commit
- Found by: review for decision 0616 evidence, task #788
- Go reference: none (Xo's own API)
- Test: std/gguf_test.xo ("lengths, alignments, shapes and offsets past Int are errors")
- Shipped in: not yet released

`load` of a file whose string length, alignment, tensor dimension or offset is near or past Int's range returns a `Format` error. It faulted with an integer overflow (a hostile model file stopped the program): `text` added the length to the position, the data start added the alignment, and a tensor's size multiplied its dimensions unchecked. A negative dimension is now an error too.

## 2026-11-23: feature: GGUF files, versions 2 and 3

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/gguf_test.xo ("load reads the metadata and the tensor table" and two more)
- Shipped in: not yet released

New module. `load` maps the file and reads the header, the metadata and the tensor table, checked; `get`, `region`, `str`, `int`, and `kind_info` for a tensor type number's name and block size. No tensor is read at load.
