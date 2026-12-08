# std/uuid changes

## 2026-12-08: test: Validate and Value rows, two cites (task #1781)

- Kind: test
- Commit: this commit
- Ported: TestValidate's 8 parseable inputs (the bracket form is a
  Validate-only rule) and TestValue's string form.
- Cited: TestNodeAndTime (no time() or node() accessor) and
  TestRandomUUID_Pooled (no package rand pool; v4 takes a Rand).
- Result: gotestparity -module uuid reports 16 of 16 named (was 12 of
  16); the module's tests pass.

## 2026-12-04: test: a Go-reference property against google/uuid v1.6.0

- Kind: test
- Commit: this commit
- Found by: goref-gaps.md rank 20 (task #1389)
- Go reference: github.com/google/uuid v1.6.0 (uuid.go Parse, String, Version, Variant, FromBytes; hash.go NewMD5 and NewSHA1), internal/goref/uuid
- Test: std/testing_test.xo "std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0", `xo test --fuzz --ref --cases=5000` seeds 1 to 4
- Shipped in: not yet released

The property test draws a UUID in one of google/uuid's forms (raw hex,
dashed, urn:uuid:, braces, parentheses, doubled) and mutates it, or draws a
hostile run of hex or decimal digits, and asks the Go reference program for
Parse's answer, String, Version and Variant of 16 drawn bytes, FromBytes of
any length up to 20, and NewMD5 and NewSHA1 of a random namespace and name.
It lives in std/testing_test.xo, as std/log's slog property does, because
std/testing imports std/sql and std/sql imports std/uuid, so
std/uuid_test.xo cannot import std/testing. Tests only: no API or behavior
change.

## 2026-12-03: test: RFC 9562's Appendix A vectors and google/uuid's version, variant and coding tests

- Kind: test
- Commit: this commit
- Found by: the test survey in task #1264 (google/uuid v1.6.0 uuid_test.go and RFC 9562 Appendix A)
- Go reference: github.com/google/uuid v1.6.0 (uuid_test.go: TestUUID, TestCoding, TestFromBytes, TestMD5, TestSHA1, TestNew, TestVersion1, TestVersion6, TestWrongLength, TestConstants); RFC 9562 Appendix A.1 to A.6
- Test: std/uuid_test.xo ("version and variant of every nibble", "RFC 9562 Appendix A: the v1, v4, v6 and v7 example test vectors", "name based UUIDs", "nil and max", "google/uuid TestCoding and TestFromBytes", "google/uuid TestWrongLength", "google/uuid TestNew and TestVersion1")
- Shipped in: not yet released

Seven module tests pin the version and variant of every nibble, the RFC 9562
example vectors (v1, v3, v4, v5, v6, v7), nil and max with the byte order,
text, urn and byte round trips, the five-character length error, and the
version and variant of generated v1, v4 and v6 UUIDs. Tests only: no API or
behavior change.


## 2026-11-24: fix: unix_time of a version 6 UUID near Int.min wraps as google/uuid's

- Kind: fix
- Commit: this push
- Found by: task #867, the owner's v0.55.1 evaluation (decision #380)
- Go reference: github.com/google/uuid v1.6.0 (time.go Time.UnixTime)
- Test: std/uuid_test.xo ("unix_time wraps as google/uuid's on a version 6 time near Int.min"): google/uuid's answer; it faulted before the fix
- Shipped in: not yet released

`unix_time()` of a version 6 UUID whose first byte is 0x80 or 0x81 overflowed subtracting the 1582 epoch (repro b87). The subtraction wraps, as Go's int64 does: 81706a2a-ff13-676c-6c0e-1ec932053380 gives (920487863318, 492964400).

## 2026-11-16: feature: Uuid implements Json

- Kind: feature
- Commit: this push
- Found by: task #113 (pgx pgtype.UUID.MarshalJSON and UnmarshalJSON; google/uuid NullUUID's JSON rows)
- Go reference: github.com/google/uuid v1.6.0 (UUID.MarshalText, UnmarshalText), Copyright (c) 2009,2014 Google Inc., BSD-3-Clause; pgx v5.12.0 pgtype/uuid.go (UUID.MarshalJSON), MIT License
- Test: std/uuid_test.xo ("JSON: a string of the canonical text"): encode, decode in upper case, `Uuid?` null, a list, google/uuid's length error, a number refused; the same program on the Go backend and arm64 gave the same output
- Shipped in: not yet released

`derive Json(via: Str, to: json_text, from: parse)` on Uuid: a UUID travels as its canonical text, and decoding reports `parse`'s error at its path.

## 2026-11-15: feature: v3, v5, hash, v1, v6, max and the field readers (google/uuid)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): uuid.NewMD5, NewSHA1, NewHash, NameSpace*, NewUUID, NewV6, Max, Variant, URN, Time, ClockSequence, NodeID
- Go reference: github.com/google/uuid v1.6.0 hash.go, version1.go, version6.go, time.go, uuid.go
- Test: internal/stdtest/testdata/corpus/uuid (scripts/stdcorpus uuidoracle): NewMD5, NewSHA1 and NewHash(sha256, 8) over the four namespaces and 40 random ones with 46 names; Variant, URN, Time, UnixTime, ClockSequence and NodeID of 203 UUIDs of every version; v1 and v6 against the clock (version, variant, multicast node, order, time)
- Timing: none

`v1` and `v6` take a random clock sequence and node for each UUID, as
there is no package state for google/uuid's sequence and hardware
address.

## 2026-11-14: security: parse answers google/uuid's error for multi-byte text instead of a fault

- Kind: security
- Commit: this push
- Found by: the new std/uuid fuzz harness (decision 0616, TestUuidFuzz seed 1 against github.com/google/uuid v1.6.0)
- Go reference: google/uuid Parse: `invalid urn prefix: %q` of the first 9 bytes, a cut UTF-8 sequence as \xHH
- Test: std/uuid_test.xo "a 45 byte text with multi-byte text in its first 9 bytes is google/uuid's error, not a fault"; TestUuidFuzz on arm64, llvm and go
- Affected: native and LLVM backends, 0.51.1 and earlier: the error text sliced the input as a Str, which faults when the cut splits a UTF-8 sequence, so a program parsing a peer's UUID text could be stopped (an http handler answered 500)
- Shipped in: not yet released

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/uuid's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-11-10: fix: `UuidErr.msg` is readable outside std again

- Kind: fix
- Commit: this commit
- Found by: the lead's 2-hourly check (test/errorcheck/std_internal_fields)
- Go reference: none
- Test: test/errorcheck/std_internal_fields

Merging std/uuid with its implementation (decision 0588) left `UuidErr.msg` without `pub`, so reading it outside std
was XO0605; decision 0440 keeps every std field public except the `@internal` ones (Uuid's hi and lo).

## 2026-11-10: refactor: one file (decision 0588)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 1 (the first merged std module)
- Go reference: none (no behavior change)
- Test: std/uuid_test.xo, internal/stdtest corpus uuid on go, arm64 and llvm, the uuid goldens

std/uuid.xo now holds the bodies of std/native/uuid.xo (removed) and the Go
backend compiles them instead of std/rt/uuid.go (removed). The API, texts and
errors are unchanged; only `pub` items are exported, as before.

## 2026-10-30: behavior: a Uuid's words are private (breaking)

- Kind: behavior
- Commit: this commit
- Found by: darwin testing b19 (owner, 2026-10-30): `uuid.Uuid{hi: 1, lo: 2}` and `u.hi` checked clean in user code
- Go reference: google/uuid's UUID, a [16]byte whose bytes a caller reads by index (no named fields)
- Test: test/errorcheck/std_internal_fields (a field access, a struct literal, a pattern and `with` are XO0605; UuidErr's msg stays public)

Uuid is documented `@internal` (decision 0440), so user code that names
`hi` or `lo` is XO0605, as spec std 24 already said ("fields not visible
outside std"); std's modules still read them. Use `u.bytes()`,
`u.display()`, `uuid.from_bytes(b)` and `<` instead.

## 2026-10-28: perf: bytes() made and read in one function stays in the frame

- Kind: perf
- Commit: this commit
- Found by: bench/perf/uuid bytes at 1.966x Go (measured on main 55af0adc5); 39% of the run allocating and freeing the 16 byte Bytes
- Go reference: google/uuid's `u[:]` (a slice of the value's own array, kept on the stack by Go's escape analysis)
- Test: internal/gen TestStackSmallProperty (decision 0395); internal/llvm and internal/arm64 uuid_basic and parse_edge_formats; test/codegen/strs uuid_byte; twincheck's checksums agree on none, parse, string, bytes

No change to std/uuid itself: decision 0395's stack_small pass (arm64)
builds the 16 bytes of a uuid's bytes() in the caller's frame when the
caller only reads them (the index, the length, from_bytes, comparisons),
where each call allocated and freed a heap object. Quiet --ab, 15 rounds:
the parent's xo and std as A, bytes wall 0.504 (0.479 to 0.525), instructions 0.717, cycles 0.371; against Go 0.965 (0.931 to 1.001; was 1.966); parse, unchanged by this, 1.062 of Go.

## 2026-10-27: behavior: a Uuid is two Ints (breaking)

- Kind: behavior
- Commit: this commit
- Found by: decision 0387 part 2 (milestone 0.34.0 criterion 3): bench/perf/uuid bytes at 4.24x google/uuid, its profile all allocation (the 36 byte text from_bytes made)
- Go reference: github.com/google/uuid v1.6.0 (UUID is a [16]byte value; FromBytes copies, String formats)
- Test: internal/stdtest/testdata/corpus/uuid (Parse, FromBytes, Version and String on seeded texts and bytes; go, arm64, LLVM); std/native/uuid_test.xo; goldens uuid_basic, parse_edge_formats and gen's go_uuid; twincheck bench/perf/uuid

`Uuid` is `struct Uuid { hi: Int, lo: Int } derive Ord`, its 16 bytes as
two words (private, the top bit flipped so the derived signed order is
the bytes' order), where it was a newtype over its canonical text.
Equality and hashing compare two words; `display()` writes the text from
the words on each call (as google/uuid's String formats); `parse`,
`from_bytes`, `v4` and `v7` make no text; `bytes()` writes 16 bytes from
the words. `u.0`, the pattern `uuid.Uuid(p)` and `uuid.Uuid(s)`,
deprecated in 0.33.0 (XO0912), are type errors now, and vet no longer
reports XO0912. std/internal's uuid_text and uuid_decode are replaced by
uuid_half, uuid_text_words and uuid_bytes_words. Quiet --ab, 15 rounds,
the Go twin as A, Xo / Go wall: parse 1.181 (1.135 to 1.213), string 1.018 (0.999 to 1.061, within noise), bytes 1.749 (1.696 to 1.903), from 1.23, 0.35 and 4.24 with the text representation. bytes stays over 1.2x: what is
left is the 16 byte allocation and free (rs_with_cap, rs_new_n, about 40%
of its samples), where Go's allocator bumps a pointer.

## 2026-10-27: feature: a Uuid is Ord (`u < v`, sort, min, max)

- Kind: feature
- Commit: this commit
- Found by: decision 0387 (owner, 2026-10-27, option (c)): order with `u < v` instead of `u.0 < v.0`, which XO0912 deprecates
- Go reference: google/uuid's UUID is a [16]byte array, which Go orders with bytes.Compare
- Test: std/native/uuid_test.xo "v7 keys sort by time" (`<`, sort, max; arm64, LLVM); golden uuid_basic's order line (every backend)

`type Uuid struct(Str) derive Ord` (decision 0390): two UUIDs order as
their canonical texts, which is the order of their bytes, so v7 keys made
later sort later. The two Int representation of the next minor keeps the
same order.

## 2026-10-27: behavior: reading or building a Uuid's text directly is deprecated (vet XO0912)

- Kind: behavior
- Commit: this commit
- Found by: decision 0387 (owner, 2026-10-27, option (c)): the two Int representation the bytes row needs removes the text field next release
- Go reference: google/uuid's UUID is a [16]byte value with String()
- Test: cmd/xo TestVetUuidText (`.0`, the pattern, the constructor flagged once each; display(), parse and another newtype's `.0` not)

`u.0`, the pattern `uuid.Uuid(p)` and `uuid.Uuid(s)` keep working in
0.33.0, and `xo vet` reports each outside std as the warning XO0912.
`u.display()` (or `"${u}"`) gives the text and `uuid.parse` builds a
UUID from one. The next minor release makes a Uuid two Ints and removes
them. The repository's uses (bench/perf/uuid, golden uuid_basic,
std/native/uuid_test.xo) read `display()` now.

## 2026-10-27: perf: the text is written and read through std/internal hooks with tables

- Kind: perf
- Commit: this commit
- Found by: the uuid twin's bytes row (7.1x google/uuid, the worst row of the std timing audit) and its CPU profile (decoding a digit at a time through a call was 54% of bytes and of parse)
- Go reference: google/uuid's encodeHex and xvalues table
- Test: internal/stdtest/testdata/corpus/uuid (go, arm64, LLVM); twincheck bench/perf/uuid agrees on none, parse, string, bytes; internal/stdcoverage allow lines for the two hooks (reached through uuid)
- Timing: bench/perf/uuid, quiet --ab, 15 rounds, Xo / Go wall: bytes 7.14 to 4.24 (0.606 of the parent), parse 1.53 to 1.23 (0.801), string 0.35, none 0.88

std/internal's uuid_text (16 bytes to the canonical text) and uuid_decode
(the text, dashed or 32 digits, to 16 bytes, None when malformed) are
stores and loads into one buffer with a digit table and a value table
(google/uuid's xvalues: one load a digit, one test after the loop) on the
native backends, and Go code on the Go backend (std/rt). parse, from_bytes,
v4, v7 and bytes() go through them. Still over Go: bytes allocates the 16
bytes, the Result and the text, where google/uuid's FromBytes copies into a
value array.

## 2026-10-26: perf: parse, bytes and from_bytes write and read the canonical text directly

- Kind: perf
- Commit: this commit
- Found by: Xo Lang 2's twin against github.com/google/uuid (bench/perf/uuid, std-go-timing-audit)
- Go reference: google/uuid's Parse (xvalues by position) and encodeHex
- Test: internal/stdtest/testdata/corpus/uuid (go, arm64, LLVM); twincheck bench/perf/uuid agrees on none, parse, string, bytes
- Timing: bench/perf/uuid, quiet --ab, 15 rounds, Xo / Go wall: parse 2.79 to 1.53, bytes (bytes() and from_bytes) 9.66 to 7.14, string 0.35, none 0.90; against the parent: parse 0.541, bytes 0.739

parse writes the canonical text straight from the input's hex digits,
lowercased, by offset (it sliced, decoded 16 bytes, then formatted them
with to_hex and an interpolation, and built a list of positions per call);
from_bytes writes the 36 characters once; bytes() decodes the text in
place (it was a replace and from_hex). Still over Go: a Uuid holds its
text, so from_bytes formats where google/uuid copies 16 bytes, a write
call a character.

## 2026-10-21: behavior: the Go backend runs uuid.xo too

- Kind: behavior
- Commit: e8e2b322
- Found by: decision 0312 (std written once, the pilot's second module)
- Go reference: github.com/google/uuid v1.6.0, as ported in std/native/uuid.xo
- Test: internal/stdtest/testdata/corpus/uuid (go, arm64, LLVM); internal/llvm/testdata/golden/uuid_basic (Go parity)

The Go backend compiles std/native/uuid.xo instead of its own Go copy, so
every backend runs one implementation. The results are the same.

## 2026-10-20: port: std/uuid, RFC 9562 version 4 and 7 UUIDs

- Kind: port
- Commit: 662054a1
- Found by: survey
- Go reference: github.com/google/uuid v1.6.0 uuid.go, version4.go, version7.go (outside Go's std)
- Test: std/native/uuid_test.xo (google/uuid's Parse results on its test inputs and random UUIDs)

New module: `v4` and `v7` from the Rand and Clock capabilities, and
`parse` with google/uuid's accepted forms and error texts, on every
backend.
