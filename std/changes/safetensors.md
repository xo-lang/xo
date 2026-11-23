# std/safetensors changes

## 2026-11-23: feature: safetensors files of any size

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/safetensors_test.xo ("load lists the tensors and the metadata without reading a tensor" and three more)
- Shipped in: not yet released

New module. `load` maps the file, parses and checks the header and reads no tensor; `get`, `region` (a tensor in place), `mapped` (a mapping of its own), `floats` (F32, F16 or BF16 as `List[Float32]`) and `align` (a copy of the file with every tensor at a multiple of a given offset).
