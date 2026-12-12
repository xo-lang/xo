kind: review
module: uuid
result: pass
commit: f36f47004a
source: 0f7b5eaffacc2347de38a9950fd945822078dc2a0a2b5c7a872cca907f236f31
date: 2026-12-12
host: darwin/arm64 (reading and tests), linux/arm64 host 2 (fuzz, stress, race), host 1 (perf)
command: none (section 3 does not apply: no secret is compared); read against knowledgebase/infrastructure/std-security-checklist.md
measure: 0 Go vulnerability entries for github.com/google/uuid (none in the database; 182 stdlib entries read, 2026-11-14); 2 inputs a peer controls (text to parse, bytes to from_bytes), each refused by its length before any other work; 1 defect found and fixed (F1: parse faulted on a 45 byte text with multi-byte text in its first 9 bytes, 9c3375e32, to ship in 0.51.2); 4 fault sites, none reachable from input; 0 insecure defaults (v4 and v7 draw from the operating system's generator)

Security review of std/uuid (std/uuid.xo, its primitives in
std/native/internal.xo uuid_word and uuid_half, and on the Go backend
std/rt/internal_lz4.go Internal_uuid_half) against
knowledgebase/infrastructure/std-security-checklist.md (decision 0616),
by Xo Lang 3. std/uuid follows github.com/google/uuid v1.6.0 (decision
0282): v4 and v7 generation, parse of the four text forms, from_bytes,
display and order. It reads text a peer sends: an id in a path, a
header, or a JSON body.

## 1. Go's CVE history

The Go vulnerability database (vuln.go.dev, searched 2026-11-14) has no
entry for github.com/google/uuid, and none of its 182 stdlib entries
covers UUIDs.

Sibling classes, checked:

- Predictable identifiers (the class behind session ids made from a
  weak generator): v4 draws 16 bytes and v7 10 bytes from the program's
  Rand capability, which spec/std.md 3.4 makes the operating system's
  generator (getentropy, getrandom) for a real program; only a test's
  seeded Rand is deterministic. google/uuid uses crypto/rand the same
  way. v7's 74 random bits follow the millisecond with no counter
  (uuid.xo:2), so two v7 ids in one millisecond do not reveal an order
  or a count.
- Error text built from input (the class F1 below is in): the one error
  that quotes the input quotes the first 9 bytes as Bytes, with Go's
  `%q` rules for a cut UTF-8 sequence, so it neither faults nor emits
  text that is not UTF-8.

## 2. Limits on hostile input

| Input a peer controls | Limit | Where | Test at and past it |
|---|---|---|---|
| Text to parse | the length first: 32, 36, 38 or 45 bytes, any other is refused with its length and nothing else read | uuid.xo parse (90-107) | fuzz TestUuidFuzz (every accepted length against every kind of byte at every position, against google/uuid); corpus testdata/corpus/uuid; std/uuid_test.xo |
| The hex digits and dashes of an accepted length | uuid_half checks the length against off before it reads, a 256 entry table maps each byte (0xff for a non-digit) | std/native/internal.xo uuid_half (699-728), UHEXVAL (656, 256 entries) | fuzz above; stress std/evidence/uuid/stress (64 texts, half near a valid form: cut, recased, multi-byte) |
| Bytes to from_bytes | exactly 16, else an error with the length | uuid.xo from_bytes (111-116) | fuzz above (0 to 32 bytes) |

Every input is at most 45 bytes once its length is checked, so time and
memory are constant per call.

## 3. Constant time

Not applicable: std/uuid compares no secret. A UUID used as a bearer
token is compared by the program, not by std/uuid.

## 4. Fault behaviour

### F1 (fixed in 9c3375e32, to ship in 0.51.2): parse faulted on multi-byte text in a urn prefix

For a 45 byte text whose first 9 bytes were not `urn:uuid:`, parse built
its error by slicing the input as a Str at byte 9. When byte 9 fell
inside a multi-byte UTF-8 sequence, the slice faulted, so a program
parsing a peer's UUID text stopped (an http handler answered 500 rather
than its 400). 0.51.0 and earlier, native and LLVM backends. Found by
the new fuzz harness on its first seed.

Fix: the error quotes the first 9 bytes as Bytes (`s[0..9].quote()`, uuid.xo:97),
which renders a cut sequence as `\xHH`, google/uuid's `%q` text. Tests:
std/uuid_test.xo "a 45 byte text with multi-byte text in its first 9
bytes is google/uuid's error, not a fault"; TestUuidFuzz on arm64, llvm
and go; std/changes/uuid.md.

### Fault sites

- uuid_word (internal.xo:724-729) faults when fewer than 8 bytes follow
  i. Its callers pass b from from_bytes after its 16 byte check, or
  r.bytes(16) and r.bytes(10) at offsets 0, 8 and 2; not reachable from
  input.
- urn_at (uuid.xo:67-79) indexes s[0..9] only when parse saw 45 bytes
  (uuid.xo:95); not reachable.
- uuid_half reads through raw addresses only after `s.len() - off >= n`
  (36 or 32), and for half 0 and half 1 the largest offset it reads is
  n - 1 (35 dashed, 31 undashed); the table read is a zero extended byte
  (rt.xo:277) into 256 entries.
- uuid_half does not check `half` (internal.xo:731-760): a half other
  than 0 or 1 would read past the text natively and panic on the Go
  backend (internal_lz4.go:293). Its only callers pass 0 and 1
  (uuid.xo:83-84), and it is internal to std, so it is not reachable.
  The two backends also differ inside the primitive (the Go backend
  checks all 32 digits for either half, native only its own half's), but
  decode always asks for both halves, so parse answers the same on both.

## 5. Defaults

- v4 and v7 use the program's Rand; a real program's is the operating
  system's generator. No option selects a weaker one.
- parse accepts google/uuid's four forms and, as google/uuid, does not
  check the braces of the 38 byte form (uuid.xo:103); this accepts
  no more than a 36 byte id with one byte on each side and changes no
  decoded bit.

## Sign-off

Second reader: a subagent of Xo Lang 3 (2026-11-14), reading the code
separately: needs changes (uuid_half's unchecked half and the two
backends' differences inside it, the fault site count, the release
wording, line numbers), all made above; it confirmed uuid_half's offsets
for both halves, the zero extended table read, UHEXVAL's 256 entries and
the length checks.

## Refresh 2026-12-01

Changes since 2f2582761 read against the checklist (task #1072, Xo Lang 2):
4ccafc37cb (v3, v5 and hash with the NAMESPACE_* constants, v1 and v6,
variant, urn, time, unix_time, clock_sequence, node_id), fe25253a2c (a
Uuid's JSON form is its canonical text, decoded through parse) and
b9d5b90ad2 (unix_time of a version 6 UUID with a first byte 0x80 or
0x81 wraps as Go's int64 subtraction, where it faulted: eval b87).

- Input (section 1): JSON decodes through parse, the reviewed text
  reader; no new reader of untrusted bytes.
- Arithmetic on a parsed UUID (section 3): time() masks each field
  before it shifts (version 7: a 48-bit count times 10000 plus G1582,
  under 2^62); unix_time subtracts with wrapping_sub (b87's fault, test
  in std/uuid_test.xo); clock_sequence and variant mask to their bits.
- hash() reads two words of the digest at 0 and 8: every crypto.Hash
  gives at least 16 bytes (Md5 16, the rest 20 or more), so the reads
  are in range for any h a caller passes.
- v1 and v6 take their clock sequence and node from the caller's Rand
  (multicast bit set, as google/uuid without an interface address), so
  they leak no host address (section 6).

No new finding. Result: pass.

Refresh 2026-12-08 at 62daa739b (task #1558, xo-lang-2): since be43f0da1
std/uuid.xo is unchanged; the own-code lines that moved are in
std/internal.xo and std/native/internal.xo: the xo debug FreeBSD
dispatch (dbgfreebsd launch, attach, threads, read, write, regs, step,
resume, wait, kill, close), the heap counters 35 to 37 (taken units,
resident total, sweep now) and their doc lines. None is reached from
uuid's parse, from_bytes, text, time or hash paths (uuid_byte and the
hex table at native/internal.xo 736 to 760 are unchanged), and none
reads input a peer controls. No new finding. Result: pass.

Refresh 2026-12-12 at f36f47004a (task #2009, ds-2): since 62daa739b
std/uuid.xo is unchanged; the own-code lines that moved are the 16 added
lines of std/crypto.xo's Signer behind a function (#1733, owner decision
#791): signer, signer_of, public_key and Sign. uuid reaches crypto only
through hash() (crypto.hash_new and sum for v3 and v5), whose names and
behaviour are unchanged, and it never takes a Signer, a signature or a
key; none of the added lines reads input a peer controls. No new
finding. Result: pass.
Advisories checked 2026-12-12 (https://vuln.go.dev, fetched 2026-12-12): the entries published since this row's 2026-12-12 check (six on 2026-12-08, in net/http, net/http/httputil, mime/multipart, encoding/json and golang.org/x/net idna) touch none of the Go packages this module ports; 0 new.
