kind: review
module: safetensors
result: pass
commit: 62daa739b
source: 2b37d241b842bfa1cde95ebdafe2d13b931a3c3b9f3cf83dd4cb03b68d977bff
date: 2026-12-08
host: darwin/arm64 (tests, probes), linux/arm64 host 2 and linux/amd64 (fuzz)
command: none (section 3 does not apply: no secret); read against knowledgebase/infrastructure/std-security-checklist.md
measure: the reference reader (huggingface safetensors lib.rs, its Metadata::validate and Dtype) and Trail of Bits' 2023 audit (TOB-SFTN-1) read 2026-11-23; 1 input a peer controls (a model file: an 8 byte length, a JSON header), bounded by MAX_HEADER (100,000,000 bytes, the reference's) and the file's length; 3 defects found and fixed (F1: shapes and offsets past Int faulted; F2: headers the reference refuses were loaded, TOB-SFTN-1's class; F3: dtypes and a null __metadata__ the reference loads were refused); 0 fault sites reachable from a file; 0 insecure defaults

Security review of std/safetensors (std/safetensors.xo) against
knowledgebase/infrastructure/std-security-checklist.md (decision 0616),
by xo-4c (task #788). std/safetensors reads safetensors model files in
place through std/region: load maps the file, parses the JSON header
with std/json and checks every tensor's range; a tensor's bytes are read
only when the program asks (region, mapped, floats). align writes a copy
with each tensor at a multiple of an alignment. A model file is
untrusted input: models are downloaded from hubs and shared.

## 1. CVE history

There is no Go package for safetensors; the reference is the Rust crate
(huggingface/safetensors). It has no CVE. Trail of Bits' 2023 audit
(for EleutherAI and Hugging Face) reported TOB-SFTN-1: header tensor
ranges that were not validated let one file be read as two different
models (a parser differential). The crate's fix is Metadata::validate:
the ranges, in order, must cover the data from 0 to its end. F2 brings
that rule here; F3 closes the differential in the other direction.

Sibling classes from model loaders (gguf's CVE-2025-53630 and
CVE-2026-27940, an integer overflow sizing a buffer): every product here
is checked_mul (tensor_of), and no buffer is sized from the header: a
tensor is a region slice inside the data.

## 2. Limits on hostile input

| Input a peer controls | Limit | Where | Test at and past it |
|---|---|---|---|
| Header length | 2 to MAX_HEADER (100,000,000, the reference's) and inside the file | load | "a tensor outside the file and a header that is not JSON are errors"; fuzz (lengths from hostile.Lengths(64)) |
| Header text | UTF-8, then std/json (its own depth and size limits, std/evidence/json/review.md) | load | fuzz (names not UTF-8, bytes flipped, cut and inserted) |
| Dtype | the reference's 22 names | elem_bits | "every dtype of the reference loads..."; fuzz (unknown names) |
| Shape | each entry an Int of 0 or more; bits times the shape, checked, in whole bytes | tensor_of | "a shape or offsets past Int are errors"; "every dtype..." (12 bits of F4 refused) |
| data_offsets | exactly 2 Ints, 0 <= begin <= end <= the data's length, end - begin equal to the size | tensor_of | "headers the reference refuses are errors"; fuzz |
| The ranges together | in order, from 0 to the data's end with no gap or overlap (TOB-SFTN-1) | load | same |
| __metadata__ | null, or an object of strings | load | same; "every dtype..." (null) |

Memory: the header is at most 100,000,000 bytes, parsed whole, as the
reference does; std/json's tree of it is a constant times that (bounded
by MAX_HEADER). The tensors' bytes are never copied by load.

## 3. Constant time

Not applicable: std/safetensors handles no secret.

## 4. Fault behaviour

### F1 (fixed in 6f6f37b15d): shapes and offsets past Int faulted

A header whose shape's product times the element size passed Int's
range faulted with an integer overflow at Tensor.count, so a hostile
model file stopped the program. Fix: the offsets are checked first and
the size is multiplied with checked steps. Test: "a shape or offsets
past Int are errors".

### F2 (fixed in an unpublished commit): headers the reference refuses were loaded

load accepted tensors whose ranges left a gap, overlapped, did not start
at 0 or stopped before the data's end, data_offsets of more than 2
numbers, and a __metadata__ that was not an object of strings. Two
tensors over the same bytes let one file read as two models
(TOB-SFTN-1). Fix: Metadata::validate's rule (sort by range, walk from
0 to the end). A name given twice cannot be seen: std/json keeps the
last value as serde's map does in the reference, and the first's bytes
are then a gap. Test: "headers the reference refuses are errors" (8
cases, and an out of order header with an empty tensor that loads).

### F3 (fixed in b78ea15d61): files the reference loads were refused

The reference's Dtype has 22 names; load knew 13 and refused FP8
checkpoints (F8_E4M3 and the others), C64, and the 4 and 6 bit
microscaling floats, which the reference sizes in bits. It also refused
a __metadata__ of null, which the reference reads as none. A refusal is
safe, but a differential: fixed so a file reads the same in both. Fix:
elem_bits with every reference dtype; a tensor sized in bits and
refused unless whole bytes, as the reference (MisalignedSlice). Test:
"every dtype of the reference loads, sized in bits, and null metadata
is none".

### Fault sites

- None reachable from a file: every region read in load follows the
  length checks; every tensor is inside the data before its Tensor is
  made.
- region, mapped and floats take a Tensor: one from this File is inside
  the data; one built by the caller or from another File faults in
  Region.slice or Region.bytes when outside it, a caller contract.
  floats reads b[i + 1] only for a size that is even (F16 and BF16
  tensors are whole elements by the size check).

## 5. Defaults

- MAX_HEADER is the reference's 100,000,000 bytes.
- No option weakens a check.

## Sign-off

Second read point (2026-11-23): leading whitespace before the header's '{'
is accepted, as by the reference: the crate's InvalidHeaderStart check is
commented out at v0.4.0 (safetensors/src/tensor.rs:309) and gone on main,
which hands the header to serde_json::from_str (accepts leading
whitespace). Not a differential; no change.

Second reader: lead (Xo lead), 2026-11-23.

Refresh 2026-12-08 at 62daa739b (task #1558, xo-lang-2): own code
changed since b78ea15d61 in two commits.

- 430a097e1d, std/region's unaligned readers (u16_le, u32_le, u64_le,
  i32_le, f32_le, f64_le) read in place. Each fast path runs only when
  `0 <= i <= r.size - n` and the n bytes lie in one piece
  (`at & MASK <= CHUNK - n`); anything else takes the `_slow` path,
  which keeps the old `r.check(i, n)` fault. r.size bounds base + i + n
  inside the mapped data, and the loads index a Bytes, which is
  bounds-checked, so a wrong piece length would fault, not read outside
  memory. SHIFT and MASK equal the old division and remainder for the
  non-negative offsets region has (base and i are both >= 0 on the fast
  path). No change to what a header can make region read.
- e9d51a8a2d, floats reads F8_E4M3 and F8_E5M2 through std/quant: one
  output value per tensor byte, after the same `t.size < 4 GiB` check
  and the same f.data.bytes(t.offset, t.size) bounds the other dtypes
  use (t.offset and t.size were checked against the data at open, as
  reviewed). The decoders map each of the 256 byte values (total, no
  fault). Note, not a finding: an F8 tensor's Float32 list is four times
  its bytes (F16 and BF16 are twice), so a caller sizing memory by the
  file reads the dtype first; spec/std.md's floats line names the
  dtypes.

No new finding. Result: pass.
Advisories checked 2026-12-12 (https://vuln.go.dev, fetched 2026-12-12): the entries published since this row's 2026-12-08 check (six on 2026-12-08, in net/http, net/http/httputil, mime/multipart, encoding/json and golang.org/x/net idna) touch none of the Go packages this module ports; 0 new.
