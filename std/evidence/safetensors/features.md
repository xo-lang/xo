# std/safetensors feature audit (decision 0691)

Every feature spec/std.md section 94 and decision 0754 promise for std/safetensors, each with the test that holds it
(`std/safetensors_test.xo:NAME` is the `test "NAME"` there). The reference is the format's specification and
implementation, huggingface/safetensors (its header rules: offsets from 0, contiguous, no gap or overlap, the data
ending at the file's end), checked against github.com/nlpodyssey/safetensors in std/evidence/safetensors/interop.md.
No Go package maps to the module in scripts/stdaudit/map.txt. Keep this list current in each std/safetensors change
(0691 item 4). Written 2026-12-17 (xo-1, task #2405).

- [x] load: the tensors and metadata, no tensor read | 0754 | std/safetensors_test.xo:load lists the tensors and the metadata without reading a tensor
- [x] load checks every tensor inside the file and equal to its shape times its element size | 0754 | std/safetensors_test.xo:a tensor outside the file and a header that is not JSON are errors
- [x] the reference's header rules (offsets from 0, no gap, no overlap, no byte past the data, metadata strings only) | spec 94 | std/safetensors_test.xo:headers the reference refuses are errors
- [x] a shape or offsets past Int are errors, not faults | spec 94 | std/safetensors_test.xo:a shape or offsets past Int are errors
- [x] MAX_HEADER: a longer header is a Format error; a missing file an Fs error | spec 94 | std/safetensors_test.xo:load's and the readers' limits, and align's pad tensors
- [x] elem_size and elem_bits for every dtype of the reference (F4 and F6 have no byte size); null metadata is none | spec 94 | std/safetensors_test.xo:every dtype of the reference loads, sized in bits, and null metadata is none
- [x] count and get (None for a missing name) | spec 94 | std/safetensors_test.xo:load lists the tensors and the metadata without reading a tensor
- [x] region: a tensor's bytes in place | spec 94 | std/safetensors_test.xo:floats reads F32, F16 and BF16
- [x] mapped: a tensor's bytes from a mapping of its own | spec 94 | std/safetensors_test.xo:floats reads F32, F16 and BF16
- [x] floats from F32, F16 and BF16 | spec 94 | std/safetensors_test.xo:floats reads F32, F16 and BF16
- [x] floats from F8_E4M3 and F8_E5M2, through std/quant | 0797 | std/safetensors_test.xo:floats reads F8_E4M3 and F8_E5M2
- [x] floats refuses another dtype; mapped and floats refuse a tensor of 4 GiB or more | spec 94 | std/safetensors_test.xo:load's and the readers' limits, and align's pad tensors
- [x] align: every tensor at a multiple of to, the values kept | spec 94 | std/safetensors_test.xo:align starts every tensor at a multiple and keeps the values
- [x] align: each gap a U8 tensor __pad_N, their count returned | spec 94 | std/safetensors_test.xo:load's and the readers' limits, and align's pad tensors
- [x] a generated or hostile file loads as the format's rules say, without a fault | 0764 | std/safetensors_test.xo:std/safetensors loads a file as the format's rules say, and a hostile one without a fault
- [x] a header of many tensors loads in linear time | 0760 | std/safetensors_test.xo:a header of many tensors loads in linear time (scaling guard: many_tensors)
