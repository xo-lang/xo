# std/idna changes

## 2026-12-14: test: the x/net table tests and advisory cases ask x/net through the goref (task #2242)

- Kind: test
- Commit: this commit
- Found by: ds-3's #2177 oracle audit with ds-1's #2234 method: six
  tests named x/net parity but stated their answers inline
  (TestIDNA, TestIDNASeparators, TestPunycode, TestPunycodeErrors, the
  long-label table and the three advisory cases), and internal/goref/idna
  answered them but no test asked it for those rows.
- Change: each row now also calls g.expect with internal/goref/idna's
  ascii/unicode answer for its profile (ri_answer's "ok HEX" or "err
  CODE"), so the table and the error codes are checked against x/net on
  every --fuzz --ref run. The readable assertions stay.
- Go reference: golang.org/x/net/idna v0.60.0 ToASCII/ToUnicode (the four
  profiles, the RFC 5891 error codes)
- Test: std/idna_test.xo, 2000 cases each against Go on arm64, 9 passed
  0 failed; the UTS 46 IdnaTestV2 rows are unchanged (they are checked
  against the Unicode file, a spec oracle, not a small x/net table).
- No std code changed, so no CHANGELOG line.

## 2026-12-14: perf: the decode path builds no rune list per label (task #2215)

- Kind: perf (decision 0806)
- Commit: this push
- Change: validate_from_puny walked s.runes(), a List per punycode label, and decode grew its output List from empty; it now decodes the label's bytes in place with Bytes.decode_rune and sizes the output list once. Same names and errors (an invalid byte decodes to U+FFFD in both)
- Go reference: golang.org/x/net/idna v0.64.0 (decode's range over the basic code points and validateFromPunycode's range, with no rune list)
- Test: internal/arm64 TestIdnaDecodeCost (to_unicode of bench/perf/idna's 8 dec names, 4,000 rounds; 302,203,008 to 283,435,718 instructions on the Mac, ceiling 295M); std/idna_test.xo unchanged and passing
- Timing: bench/perf/idna dec on linux/amd64 (30 rounds) 0.882 of Go before to 0.794 after (Xo 14.6 to 13.4 ms), the module's worst row 0.828; the old arm64 host 1 row was 1.047
- Shipped in: not yet released

## 2026-12-12: fix: a label longer than 63 code points is invalid before its conversion (GO-2026-7051, task #2084)

- Kind: security
- Commit: this push
- Found by: task #2084 (a sweep of the Go vulnerability database against the review rows; the advisory was published 2026-12-08, after the std/idna row's 2026-11-14 check, https://vuln.go.dev/GO-2026-7051, fetched 2026-12-12)
- Go reference: golang.org/x/net/idna v0.64.0 (net/http idnaASCII's length check before ToASCII)
- Fixed: to_ascii checked a label's 63 byte limit only after punycode encoding it, so a long label was converted first; under the DNS length limit (Profile.Registration) it now checks the label's code point count before the conversion. The punycode of k code points is at least k characters, so a label past 63 can never fit, the accepted names do not change, and the error names the label as it came in rather than its punycode.
- Test: std/idna_test.xo "a label past 63 code points is invalid before conversion (GO-2026-7051)"
- Timing: the 64,000 distinct rune label test stays n log n (the encoder is the n log n form of RFC 3492), so the advisory's ordering is what changes, not a measured cost
- Shipped in: not yet released

## 2026-12-04: test: a Go-reference property for x/net/idna (task #1385)

- Kind: test
- Commit: this push
- Found by: task #1385 (Go-reference properties, decision 0764 item 7)
- Go reference: golang.org/x/net v0.60.0's idna Lookup and Punycode profiles, ToASCII and ToUnicode
- Test: std/idna_test.xo "std/idna answers as x/net/idna (reference internal/goref/idna)": 5000 generated domains, seeds 1 to 4, in both profiles, both directions; errors compare as fail or pass; all pass
- Shipped in: not yet released

No behavior change.

## 2026-12-03: test: the UTS 46 IdnaTestV2 conformance rows (task #1332)

- Kind: test
- Commit: this push
- Found by: task #1332: the module test carried x/net's tables but not the UTS 46 conformance file
- Go reference: https://www.unicode.org/Public/idna/15.0.0/IdnaTestV2.txt (the 2022-05-26 file, Unicode 15.0.0)
- Test: std/idna_test.xo: 6,235 rows, each checked as toUnicode and toAsciiN (Transitional false); 29 toUnicode and 65 toAsciiN rows are the answers of Profile.Registration (empty labels, the DNS length rule), the rest Profile.Lookup
- Shipped in: not yet released

No behavior change. The file's transitional column (toAsciiT, which differs from the non transitional one in 531 rows) has no profile, as the API is non transitional only.

## 2026-12-04: test: x/net/idna's test tables as named module tests

- Kind: test
- Commit: this commit
- Found by: task #1286 (test gaps; the module test and corpus carry long labels and the GO-2026-5026 cases but not these tables)
- Go reference: golang.org/x/net v0.60.0 idna_test.go TestIDNA, TestIDNASeparators; punycode_test.go TestPunycode, TestPunycodeErrors
- Test: std/idna_test.xo "as x/net/idna ..." (four tests)
- Shipped in: not yet released

The label and domain pairs round trip both ways; the three Unicode
separators are handled as each profile says (Punycode keeps them, Lookup
and Display map them, Registration refuses them); the RFC 3492 vectors
encode and decode, a leading hyphen included; and bad punycode is an error.

## 2026-11-19: security: not affected by GO-2026-5026 (a punycode label that decodes to ASCII)

- Kind: security
- Commit: this push
- Found by: scripts/stdadvisories (task #398), a Go vulnerability database entry fixed after Go 1.26.0
- Go reference: golang.org/x/net/idna idna10.0.0.go process (the fix for GO-2026-5026: an xn-- label whose decoding is all ASCII is invalid)
- Change: none; Xo was not affected (std/idna.xo rejects such a label already)
- Measured: not applicable
- Test: std/idna_test.xo "a punycode label that decodes to ASCII only is an invalid label (GO-2026-5026)" (a guard: it fails with the check removed)
- Affected: no release
- Shipped in: not yet released

## 2026-11-14: perf: the rune table's block index covers the whole BMP

- Kind: perf
- Commit: this push
- Found by: the stdproven perf run for std/idna (linux/arm64 host 1: dec 1.060 of Go's wall, the only case over 1.05) and an XO_PROF profile of dec (lookup about 24%)
- Go reference: golang.org/x/net/idna reads its trie, a constant number of steps a rune
- Before: lookup's block index (BLOCKS) stopped at U+3400, so a rune above it (CJK, Hangul, the compatibility forms) binary searched all 7,380 ranges, several times a rune (mapping, validation, Bidi)
- Fix: BLOCKS covers every 64 rune block to U+10000 (2 KB more); scripts/genidna writes it, and std/idna.xo regains its END GENERATED marker, which the one-file merge (decision 0597) dropped, so genidna runs again. The other tables are unchanged. bench/perf/idna dec on linux/arm64 host 1, --ab against 7c0857749: 0.948 (0.92 to 0.975, n=6; 14.06 to 13.34 ms).
- Test: xo test --std-module=idna; TestStdCorpora idna and norm on go, arm64, llvm; TestIdnaFuzz
- Shipped in: not yet released

## 2026-11-14: perf, security: punycode encodes a long label in n log n

- Kind: perf, security
- Commit: this push
- Found by: the decision 0616 std/idna review (Xo Lang 3): RFC 3492's encode scans the label once per distinct non-ASCII code point, so a label of n distinct runes cost n squared steps; the Lookup profile (to_ascii's default, std/httpproxy's) has no length limit
- Go reference: golang.org/x/net/idna punycode.go encode, the same quadratic loop (64,000 distinct runes: x/net v0.60.0 20.4 s on a Mac); no vulndb entry
- Change: a label over 64 runes encodes through encode_long, which takes the runes in order of code point then position and counts the runes below the current code point between two emissions with a Fenwick tree over positions: the same deltas, output and int32 overflow errors in n log n. Shorter labels keep RFC 3492's loop
- Measured (Mac, native, distinct CJK runes): 16,000 runes 260 ms to 1 ms; 64,000 runes 1.27 s to 6 ms; bench/perf/idna (short names) on linux/arm64 host 1, --ab against the stream-safe norm commit, 11 rounds: enc 1.005 (0.989 to 1.028), mixed 1.003 (0.988 to 1.019), long 1.01 (0.999 to 1.05), within noise
- Test: std/idna_test.xo (x/net's answers for 6 labels of 65 to 464 runes, the 64,000 rune label, and decode's 1024 rune cap at and past it, as x/net); TestIdnaFuzz on arm64, llvm and go; TestStdCorpora idna on go, arm64, llvm
- Affected: every backend; bounded by what a caller passes (Registration refuses a label over 63 bytes, after encoding it)
- Shipped in: not yet released

## 2026-11-11: refactor: std/idna is one file (decisions 0588, 0597)

- Kind: refactor
- Commit: this push
- Found by: decision 0597 part 1 (rt.cast is a portable intrinsic)
- Go reference: none (no behavior change)
- Test: TestStdCorpora idna on go, arm64, llvm; TestStdChecks
- Shipped in: not yet released

std/native/idna.xo moved into std/idna.xo; std/rt/idna.go (IdnaErr's display on the Go backend) and the generated std_gen_idna.go and std_sigs_idna.go are gone: the Go backend compiles the module with the program.

## 2026-11-10: refactor: width bounds as the type constants (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt32, MaxUint16, MaxUint32)
- Test: xo test --std-module=idna and its corpus where it has one

In std/idna, MAX_I32 is `Int(Int32.max)`. No behavior change.

## 2026-11-04: fix: a punycode label that decodes to a surrogate no longer faults

- Kind: fix (security: a denial of service)
- Commit: this push
- Found by: the owner's v0.38.1 evaluation (b27): `xn--ib9b` (U+D800) stopped a process, whatever the profile
- Go reference: x/net/idna (go1.26, v0.60.0): the decoded rune is converted with `string(rune)`, a surrogate becoming U+FFFD, which the Lookup, Display and Registration profiles refuse (`idna: invalid label "\ufffd"`) and the Punycode profile passes
- Test: golden std_surrogate_decoders (every backend, the Go outputs)
- Shipped in: not yet released

`idna.to_ascii` and `to_unicode` faulted (`Rune(55296)`) on a name with a label like `xn--ib9b`. The decoded surrogate is now U+FFFD as in Go. The error text also prints a printable non-ASCII rune as it is (Go's %q), where it escaped every one.

## 2026-11-03: feature: std/idna, internationalised domain names

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 backend survey (std-coverage.md row 12: Unicode normalization (NFC) and IDNA); decision 0476 (std/idna Accepted, owner 2026-11-03)
- Go reference: golang.org/x/net v0.60.0 idna (idna.go, punycode.go) and golang.org/x/text v0.43.0 secure/bidirule, BSD-style license
- Test: internal/stdtest/testdata/corpus/idna (about 1,000 names on the four profiles, ToASCII and ToUnicode, with the error code, compared with x/net; 31 punycode vectors of x/net's punycode_test.go; known names) on arm64, LLVM and the Go backend; bench/perf/idna twincheck against x/net
- Cost and timing: bench/results/std-idna-size-2026-11-03.md (size beside Go's, verdict) and bench/results/std-twin-rows16-2026-11-03.md (timing)

`idna.to_ascii`, `idna.to_unicode`, `idna.Profile`, `idna.IdnaErr`, `idna.unicode_version` (spec/std.md 61). Plain ASCII names (letters, digits, hyphen, dot) skip the table.

## 2026-11-03: perf: ASCII index, in place decoding, Punycode and plain ASCII fast paths

- Kind: perf
- Commit: 1e5f98fe6, 45cac086e, f0b7c8596, 277420e69
- Test: the corpus above, unchanged (arm64, LLVM, Go backend)
- Timing: host 1, every workload at or faster than x/net/idna (mixed 0.94, long 0.94, map 0.91, enc 0.98, dec 0.96, ascii 0.71): bench/results/std-twin-idna-2026-11-03.md, section "After the ASCII skip and rt.cast"

Runes below U+80 index their range directly (128 bytes), `validate_and_map` and `validate_label` decode UTF-8 in place (no rune list per label), Punycode writes into a BytesBuilder (a string per rune before), its output Str is not revalidated (`rt.cast`), and plain ASCII runes skip the table.
