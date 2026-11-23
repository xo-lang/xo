# std/gguf changes

## 2026-11-23: feature: GGUF files, versions 2 and 3

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/gguf_test.xo ("load reads the metadata and the tensor table" and two more)
- Shipped in: not yet released

New module. `load` maps the file and reads the header, the metadata and the tensor table, checked; `get`, `region`, `str`, `int`, and `kind_info` for a tensor type number's name and block size. No tensor is read at load.
