kind: review
module: region
result: pass
commit: b78ea15d61
source: e49a7a86e90a83627c2f985028c3982fab279cb8de7835fbb2d7951eee92d059
date: 2026-11-23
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
