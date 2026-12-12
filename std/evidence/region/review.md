kind: review
module: region
result: pass
commit: 5bc100489d
source: 996b3073caa15476768239b7e94ea6ed249355fa69fb07a1251748574a37d9e1
date: 2026-12-11
host: darwin/arm64 (tests, probes), linux/arm64 host 2 and linux/amd64 (fuzz, stress)
command: none (section 3 does not apply: no secret); read against knowledgebase/infrastructure/std-security-checklist.md
measure: no Go package (the class read: Go's syscall.Mmap and golang.org/x/exp/mmap users, mapped files changed under a reader); inputs a peer controls are offsets and lengths a format reader takes from a file (std/safetensors, std/gguf), each checked against the region before any read; 0 defects found (2 notes: an offset and length summing past Int fault with Int's overflow rather than Region's message, both faults; the u8 doc comment sat above view, moved); 1 bound documented (G1: the file must not be truncated or changed while a Region is alive, read_mapped's rule); every read outside a region is a documented fault, a caller contract; 0 insecure defaults

Security review of std/region (std/region.xo) against
knowledgebase/infrastructure/std-security-checklist.md (decision 0616),
by xo-4c (task #788). A Region is a read-only window over a file mapped
in 1 GiB pieces (decision 0754): slice is O(1), the accessors read in
place, bytes returns a view in one piece and a copy across pieces.
Format readers (std/safetensors, std/gguf) pass it offsets and lengths
from untrusted files, after their own checks.

## 1. CVE history

Go has no mapped region package. The classes from mapped file readers:

- Out of range reads from a length the file gives (the gguf and
  safetensors CVEs, section 1 of their reviews): every accessor here
  calls check(offset, n) before indexing a piece; a read outside the
  region faults with Region's message, never reads another piece's or
  another mapping's bytes. Tests: "a slice shares the file and is
  bounded by itself"; fuzz TestRegionFuzz (slices of slices, reads at
  the edges, Go's encoding/binary as the reference).
- A mapped file truncated under the reader (SIGBUS in mmap users): G1.

## 2. Limits on hostile input

| Input a peer controls | Limit | Where | Test at and past it |
|---|---|---|---|
| An offset and length (slice, bytes, view, the readers) | 0 <= offset, 0 <= n, offset + n <= the region's size, or a fault | check | "a slice shares the file and is bounded by itself"; fuzz (reads ending at the last byte, empty slices) |
| A length for bytes | under 4 GiB, or a fault (a Bytes' limit) | bytes | stress (reads across the 1 GiB pieces, files past 1 GiB) |
| A copy across pieces | the bytes asked for, no more | bytes | fuzz; stress |
| A file larger than CHUNK where files are not mapped | an error, never a whole read | map | "read_mapped_at gives a range of a file" |

## 3. Constant time

Not applicable: std/region handles no secret.

## 4. Fault behaviour

### Fault sites

- check (every accessor): a range outside the region faults, documented
  on each accessor ("A fault outside r"). A reader of a file format
  checks its file's numbers first (safetensors and gguf do, their
  reviews section 4) and returns an error.
- An offset and length whose sum passes Int (each near 2^62) fault with
  Int's overflow in check rather than Region's message: a fault either
  way, as documented; noted, not changed.
- bytes faults for 4 GiB or more (a Bytes' limit); view for a count
  whose byte size passes Int faults with Int's overflow.

### G1 (bound documented): the file must not change while mapped

As read_mapped's rule (decision 0754): a file truncated or written in
place while a Region of it, or a Bytes taken from one, is alive gives
changed bytes or a bus error on a read past the new end. map stats the
file and maps what it saw. A program loading a model a peer can still
write must copy it to a path only it controls first. Documented in
region.xo's header and spec/std.md.

## 5. Defaults

- CHUNK is 1 GiB; where files cannot be mapped (Windows, wasm, the Go
  backend, a test's Fs) a file over CHUNK is an error, not a silent
  multi-gigabyte read.

## Sign-off

Doc fix from the second read: the u8 doc comment sat above view; it sits on u8 since b78ea15d61 (source hash above is after it).

Second reader: lead (Xo lead), 2026-11-23.

## Refresh 2026-12-01

Since b78ea15d61 the one change to std/region.xo is 430a097e1d (task #788):
u16_le, u32_le, u64_le, i32_le, f32_le and f64_le read a value that
lies in one 1 GiB piece straight from it, the piece and the offset in it
found by `at >> SHIFT` and `at & MASK` (CHUNK is 1 << 30 and an offset
is never negative), in place of a bytes view and a binary.get_* call.
Read against the checklist:

- Limits (section 2): the fast path runs only when `i >= 0 && i <=
  r.size - n` (n 2, 4 or 8) and `o <= CHUNK - n`; neither subtraction can
  overflow (r.size is at least 0, CHUNK is a constant). Every other case,
  a value across pieces, a negative i or one past the end, goes to the
  `_slow` twin, which calls r.check(i, n) first, the same fault with the
  same text as before. The byte reads `b[o + k]` stay bounds checked by
  Bytes indexing, so a short last piece could only fault, never read
  outside its mapping; with `i <= r.size - n` the bytes lie inside the
  mapped range in any case.
- Fault behaviour (section 4): unchanged; the faults come from r.check,
  as before.
- Constant time and defaults (sections 3 and 5): no secret, no default
  changed.
- Values: region_test.xo's property test reads every accessor near the
  edges of a file of a hostile length against a model built by shifts;
  the slow path, a value across two pieces, is read by nothing in the
  repository at OLD: region_test.xo says such reads are the stress
  program's, but its largest file is 1048579 bytes (SIZES). Finding
  F-r1 (test gap, no fault seen): closed by the golden
  region_cross_piece (internal/llvm/testdata/golden, task #1072), which
  maps a sparse file of CHUNK + 16 bytes and checks every accessor at
  every offset of 16 known bytes across the piece boundary, on the whole
  region and on a slice. A unit test cannot do it: maps_files is false
  in xo test's world (testworld), even with --real, so map refuses the
  file. Mutation check: u16_le_slow returning 0 fails the golden at
  offset 7 on darwin/arm64; it passes on arm64 (TestGoldenRun) and llvm
  (TestGolden).

Sections 1 to 5 above stand as written at be43f0da1. Read by Xo Lang 2 (task
#1072).

## Refresh 2026-12-11

Since be43f0da1 std/region.xo changed in two commits, both fast paths of
the readers; read against the checklist by Xo Lang 2 (task #2017):

- 4d15c866ba (task #1888): the bounds tests are `i <= r.size.wrapping_sub(n)`
  and the address `r.base.wrapping_add(i)`. Int is signed, so for a region
  shorter than n the bound is negative and `i >= 0` fails: the read goes to
  the checked path and faults as before. The address cannot wrap: i is
  below size, and base + size is an offset in the mapped file.
- 96931dab3f (task #1950): a Region keeps `head`, its bytes from base to the
  end of base's piece, at most size of them (head_of: `end` is the smaller
  of the piece's end and `o + size`). The accessors read there when
  `i <= head.len() - n`, so a read through head lies inside the region by
  construction and never shows a byte past it; a slice computes its head
  after `r.check`, so no head is built for a slice outside its parent.
  head's indexing stays bounds checked by Bytes. Every other read goes to
  the `_far` twin, the pre-#1950 code, with the same fault text.
- Fault behaviour (section 4), constant time and defaults (sections 3 and
  5): unchanged; no secret, no default changed.
- Values: region_test.xo's property "a region reads the file's values as
  encoding/binary does" reads every accessor at random offsets of slices
  against Go's encoding/binary (the head path, files under one piece), and
  the golden region_cross_piece still reads every accessor across the
  piece boundary on the whole region and a slice (the `_far` path, and a
  head that ends at the boundary).

0 defects found. Sections 1 to 5 stand as written at be43f0da1.
Advisories checked 2026-12-12 (https://vuln.go.dev, fetched 2026-12-12): the entries published since this row's 2026-12-11 check (six on 2026-12-08, in net/http, net/http/httputil, mime/multipart, encoding/json and golang.org/x/net idna) touch none of the Go packages this module ports; 0 new.
