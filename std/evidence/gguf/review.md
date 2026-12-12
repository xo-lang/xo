kind: review
module: gguf
result: pass
commit: c39bf2e3b5
source: 093807e1187b6f004c80ff2a8164305a3710f106c4293d90591c68d3011ef4b1
date: 2026-12-10
host: darwin/arm64 (tests, probes), linux/arm64 host 2 and linux/amd64 (fuzz)
command: none (section 3 does not apply: no secret); read against knowledgebase/infrastructure/std-security-checklist.md
measure: 8 llama.cpp/ggml advisories read (CVE-2026-27940, CVE-2025-53630, CVE-2024-25664 to 25668, CVE-2024-21825, CVE-2024-23496, CVE-2024-32878; 2026-11-23); 1 input a peer controls (a model file: header, metadata, tensor table), every count and length bounded by the bytes left before anything is allocated or read; 3 defects found and fixed (F0: hostile lengths, alignments, shapes and offsets faulted with an integer overflow; F1: a table of unknown types sized in n^2 steps; F2: 10 kinds of file ggml refuses were loaded (the tenth, a metadata array of arrays, from the second read), a parser differential); 0 fault sites reachable from a file; 0 insecure defaults; refresh 2026-12-10: 18 changed lines read (Q8_1 36 bytes a block, File.data_start, an empty array of an unknown element type refused), 0 new findings

Security review of std/gguf (std/gguf.xo) against
knowledgebase/infrastructure/std-security-checklist.md (decision 0616),
by xo-4c (task #788). std/gguf reads GGUF model files (ggml's format,
versions 2 and 3) in place through std/region: load maps the file and
reads the header, the metadata and the tensor table; a tensor's bytes
are read only when the program asks (region, or the floats of a known
type). A model file is untrusted input: models are downloaded from hubs
and shared between users.

## 1. CVE history

There is no Go package for GGUF; the reference is ggml's gguf.cpp
(llama.cpp), whose parser has these advisories (read 2026-11-23):

- CVE-2026-27940 (GHSA-3p4r-fq3f-q74v) and CVE-2025-53630
  (GHSA-vgg9-87g3-85w8): an integer overflow in gguf_init_from_file_impl
  sizes a heap buffer too small and a read writes past it. Here every
  size product is checked_mul (gguf.xo 246, the table's shape; 286, a
  known type's bytes), and no buffer is sized from the file: a tensor is
  a region slice, checked inside the data before it is made (295).
  Tests: "lengths, alignments, shapes and offsets past Int are errors",
  "a shape whose count passes Int is an error for a kind not known too".
- CVE-2024-25664 to CVE-2024-25668 (heap overflows from unchecked KV and
  tensor counts, string lengths and array element counts), CVE-2024-21825
  (GGUF_TYPE_ARRAY and GGUF_TYPE_STRING), CVE-2024-23496
  (gguf_fread_str): every read here goes through Cur.int (120), which
  checks the bytes are there, and Cur.text (129) and arrays (163) check a
  length against the bytes left before reading or reserving; counts are
  refused past the file's length (191). Tests: the two above, and the
  gguf fuzz corpus (cut and changed headers, every length field at
  hostile.Lengths' edges).
- CVE-2024-32878 (an uninitialized heap value freed): no manual memory;
  not applicable.
- Parser differentials (the class of safetensors' TOB-SFTN-1): a file
  that ggml refuses but this module loads can be read as two different
  models. F2 closes the ones found.

## 2. Limits on hostile input

| Input a peer controls | Limit | Where | Test at and past it |
|---|---|---|---|
| Tensor and KV counts | at most the file's length (each entry takes bytes) | load (191) | "lengths, alignments, shapes and offsets past Int are errors"; fuzz |
| String and array lengths | at most the bytes left, checked before the read or the with_capacity | Cur.text (131), value (163) | same; fuzz |
| Array nesting | none: an array of arrays is an error, as in ggml (gguf.cpp refuses GGUF_TYPE_ARRAY elements) | value (159) | "files ggml refuses are errors" (array of arrays); fuzz (the reference refuses it too) |
| A tensor name | under 64 bytes, unique, as ggml (GGML_MAX_NAME) | load (227-232) | "files ggml refuses are errors" (64 bytes refused) |
| Dimensions | at most 4 (GGML_MAX_DIMS), each 0 or more, the product checked | load (234-248) | same; "a shape whose count passes Int..." |
| Alignment | a uint32 power of two | load (212-222) | "files ggml refuses are errors" |
| Tensor offsets and sizes | in ggml's layout: each at the end of the one before rounded to the alignment, inside the data | load (264-299) | "files ggml refuses are errors"; "a file of metadata only..." |
| Work for n tensors of a type this module does not know | linear (F1) | load (264-299) | "a table of 200,000 tensors of an unknown type loads in linear time" (under 2 s) |

Allocation per input byte: an array of n elements reserves n Values
(with_capacity, 166) only after n is checked against the bytes left, and
each element takes at least one byte, so a file of B bytes reserves at
most B Values in all. Arrays do not nest (an array of arrays is an
error), so no level reserves again for the same bytes: memory is a
constant times the file's size. Bounded by the file a program chose to
open; a program taking models from peers bounds the file's size first.

## 3. Constant time

Not applicable: std/gguf handles no secret.

## 4. Fault behaviour

### F0 (fixed in 6f6f37b15d): hostile numbers faulted Int's arithmetic

Cur.text added a string's length to the position, the data start added
the alignment, and a tensor's size multiplied its shape unchecked, so a
header with a length, alignment or dimension near Int's range stopped
the program with an integer overflow fault (gguf.xo:131 before the fix).
Fix: lengths compared with the bytes left, products with checked_mul,
offsets checked before sizes, a negative dimension an error. Tests:
"lengths, alignments, shapes and offsets past Int are errors", "a shape
whose count passes Int is an error for a kind not known too".

### F1 (fixed in an unpublished commit): a table of unknown types took n^2 steps

A tensor of a type kind_info does not know is sized by the next tensor's
offset. load found the next tensor by scanning the table for each one,
so a table of n such tensors cost n^2 steps: 160,000 entries (an 11 MB
file) took 12.4 s on the Mac (t788/quad, `xo test` at eb498f5b4b), 0.64 s
after the fix, build included. Fix: the table is in ggml's order, so one pass
sizes each tensor from the one after it (264-299). Test: "a table of
200,000 tensors of an unknown type loads in linear time" (fails at the
base, passes in under 2 s).

### F2 (fixed in an unpublished commit): files ggml refuses were loaded

load accepted, where ggml's gguf.cpp refuses: an empty or repeated key,
a general.alignment not of type uint32 or not a power of two, a repeated
tensor name, a name of 64 bytes or more, more than 4 dimensions, a row
not a whole number of blocks, a tensor not at the offset the ones before
it end at, and padding demanded after a file with no tensors. Each makes
a file that two loaders read differently (the TOB-SFTN-1 class): a
repeated key or name loads one value here and is refused there. Fix:
each is an error with ggml's rule (201-299). Tests: "files ggml refuses
are errors" (13 cases), "a file of metadata only needs no padding, and
an unknown type ends at the next tensor"; the fuzz reference
(internal/stdtest/gguffuzz_test.go ggParse) applies the same rules.
The second read added a metadata array whose elements are arrays
(gguf.cpp refuses GGUF_TYPE_ARRAY as an element type; this module
followed them 8 levels deep, each level reserving room for the bytes
left): an error since a75a949b3a (value, 159), test "files ggml refuses
are errors" (array of arrays: loaded before, refused now; 14 cases).

### Fault sites

- None reachable from a file. Every region read in load follows Cur's
  bounds check; tensors[i + 1] is read only for i + 1 < len (279);
  checked_mul for every product; the alignment round up cannot pass Int
  (offset + size at most the data's length, alignment at most 2^32).
- File.region(t) and floats(t) slice the data at t's offset and size:
  for a Tensor from this File that is inside the data. A Tensor built by
  the caller, or from another File, faults in Region.slice when outside
  it: a caller contract.

## 5. Defaults

- Alignment 32 when the file has none, as ggml.
- No option weakens a check; there is no size limit beyond the file's
  own length (a program bounds the file it opens).

## Refresh 2026-12-10

Changes since a75a949b3a read against the checklist (task #1930, batch 4):
c2d21b9076 (Q8_1 is 36 bytes a block, as ggml's block_q8_1, and the
fuzz reference moved to gguf-parser-go v0.28.4), 9220a72e8c
(File.data_start(), the tensor table's end rounded up to the alignment)
and e6ed011ced (an array whose element type is not a value type is
refused before its count, as gguf.cpp; fuzzrot seed 404).

- Bounds (section 4): data_start is the round up load already made for
  the data's start (`(at + alignment - 1) / alignment * alignment`,
  refused when past the file's length), stored and returned unchanged; a
  caller reads at data_start plus a tensor's offset, both inside the
  file, and the getter adds no fault site. kind_info's Q8_1 entry is a
  constant; a tensor of n blocks is sized n * 36 instead of n * 40, and
  the size arithmetic is the checked multiply and divide already
  reviewed.
- Input (section 2): the element type check refuses a value that is not
  one of the 13 value types before the count is read, so a hostile empty
  array allocates nothing; ggml and gguf-parser-go refuse the same
  files. Tests: gguf's refusal table (empty array of type 65545) and
  seed 404.
- No new `!` unwrap, no new allocation sized by input, no insecure
  default.

No new finding. Result stays pass.

## Sign-off

Second reader: lead (Xo lead), 2026-11-23.
Advisories checked 2026-12-12 (https://vuln.go.dev, fetched 2026-12-12): the entries published since this row's 2026-12-10 check (six on 2026-12-08, in net/http, net/http/httputil, mime/multipart, encoding/json and golang.org/x/net idna) touch none of the Go packages this module ports; 0 new.
