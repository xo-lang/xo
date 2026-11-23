# std/safetensors changes

## 2026-11-23: fix: headers the reference reader refuses are errors

- Kind: fix, security
- Commit: this commit
- Found by: security review for decision 0616 evidence, task #788 (checked against huggingface safetensors' Metadata::validate and Trail of Bits' 2023 audit, TOB-SFTN-1)
- Go reference: none (Xo's own API; the Rust safetensors crate is the reference reader)
- Test: std/safetensors_test.xo ("headers the reference refuses are errors")
- Shipped in: not yet released

`load` refuses what the reference refuses, so a file reads as one model in both: tensors whose byte ranges, in order, leave a gap, overlap, do not start at 0, or end before the data does; `data_offsets` of other than two numbers; a `__metadata__` that is not an object of strings. Two tensors over the same bytes let one file read as two different models.

## 2026-11-23: fix: hostile lengths and shapes are errors, not faults

- Kind: fix, security
- Commit: this commit
- Found by: review for decision 0616 evidence, task #788
- Go reference: none (Xo's own API)
- Test: std/safetensors_test.xo ("a shape or offsets past Int are errors")
- Shipped in: not yet released

`load` of a header whose shape's product, times the element size, passes Int's range returns a `Format` error. It faulted with an integer overflow at `Tensor.count` (a hostile model file stopped the program); the byte count is now multiplied with checked steps, after the offsets are checked.

## 2026-11-23: feature: safetensors files of any size

- Kind: feature
- Commit: this commit
- Found by: decision 0754, task #637
- Go reference: none (Xo's own API)
- Test: std/safetensors_test.xo ("load lists the tensors and the metadata without reading a tensor" and three more)
- Shipped in: not yet released

New module. `load` maps the file, parses and checks the header and reads no tensor; `get`, `region` (a tensor in place), `mapped` (a mapping of its own), `floats` (F32, F16 or BF16 as `List[Float32]`) and `align` (a copy of the file with every tensor at a multiple of a given offset).
