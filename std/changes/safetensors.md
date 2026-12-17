# std/safetensors changes

## 2026-12-17: test: the feature audit (std/evidence/safetensors/features.md)

- Kind: test
- Commit: this push
- Found by: task #2405 (decision 0691): the feature audit found promised features with no test
- Reference: huggingface/safetensors
- Measured: no speed claim
- Test: std/safetensors_test.xo "load's and the readers' limits, and align's pad tensors", "floats reads F8_E4M3 and F8_E5M2"

## 2026-12-07: feature: File.floats support for F8_E4M3 and F8_E5M2 FP8 tensors

- Kind: feature
- Commit: this commit
- Found by: owner decision #770
- Go reference: none (Xo's own API; FP8 conversions live in std/quant)
- Test: std/safetensors_test.xo + std/quant_test.xo
- Shipped in: not yet released

Extended `File.floats` to decode `F8_E4M3` and `F8_E5M2` tensors via
`std/quant.e4m3_to_f32` and `std/quant.e5m2_to_f32`.

## 2026-12-04: test: the reference reader as a Go-reference property

- Kind: test
- Commit: this commit
- Found by: task #1442 (the format's rules property gained the reference reader)
- Go reference: github.com/nlpodyssey/safetensors v0.0.0-20250209183917, in internal/goref/safetensors
- Test: std/safetensors_test.xo "std/safetensors loads a file as the format's rules say, and a hostile one without a fault" (`xo test --fuzz --ref`, 5000 cases on seeds 1 to 4)
- Shipped in: not yet released

Each generated file is loaded by the reference reader too: when the module
accepts it, every tensor in the file's header order (name, dtype, shape,
offset, size, data) and the metadata must be the reference's. The
reference's dtype table is the 13 classic ones, so a file naming F4, F6 or
F8 (the format spec's newer dtypes, which the module supports) is not
compared, and a file the module refuses is not compared either: the
reference's element count wraps in uint64 and its json replaces a name's
invalid bytes, so it accepts some headers the format's rules refuse.

## 2026-11-23: fix: every dtype of the reference loads

- Kind: fix
- Commit: this commit
- Found by: security review for decision 0616 evidence, task #788 (differential against huggingface safetensors' Dtype and Metadata::validate)
- Go reference: none (Xo's own API; the Rust safetensors crate is the reference reader)
- Test: std/safetensors_test.xo ("every dtype of the reference loads, sized in bits, and null metadata is none")
- Shipped in: not yet released

`load` reads the reference's 8 bit floats (`F8_E5M2`, `F8_E4M3`, `F8_E8M0`, `F8_E4M3FNUZ`, `F8_E5M2FNUZ`), `C64`, and the 4 and 6 bit microscaling floats (`F4`, `F6_E2M3`, `F6_E3M2`), and a `__metadata__` of `null` (none), all of which it refused; FP8 checkpoints did not open. A tensor is sized in bits, as the reference sizes it, and one that does not fill whole bytes is an error. New `elem_bits(dtype)`; `elem_size` is None for F4 and F6.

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
