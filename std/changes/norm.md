# std/norm changes

## 2026-12-16: api: Form properties, boundaries and span (task #2359)

- Kind: api
- Commit: this commit
- Go reference: golang.org/x/text v0.43.0 unicode/norm (Form.Properties, PropertiesString and Properties methods; FirstBoundary, FirstBoundaryInString, NextBoundary, NextBoundaryInString, LastBoundary; QuickSpan, QuickSpanString, Span, SpanString)
- Test: std/norm_test.xo tests "properties of runes", "first_boundary", "next_boundary", "last_boundary", "span and quick_span" (x/text's TestProperties, TestFirstBoundary, TestNextBoundary, TestLastBoundary, TestSpan vectors)
- Shipped in: not yet released

`Form.properties(b)` and `properties_string(s)` return a `Properties` with
`size()`, `ccc()`, `lead_ccc()`, `trail_ccc()`, `decomposition()`,
`boundary_before()` and `boundary_after()`. `first_boundary`,
`first_boundary_in_string`, `next_boundary`, `next_boundary_in_string`
and `last_boundary` give the boundary offsets; `quick_span`,
`quick_span_string`, `span` and `span_string` the normalized prefix,
`Span` naming `SpanEnd.EndOfSpan` or `SpanEnd.ShortSrc` (Go's
transform errors). `scripts/gennorm` now also emits the two property
tables and their block indexes (about 248 KB).

## 2026-12-08: test: decomposition and is_normalized rows, 8 tests cited (task #1773)

- Kind: test
- Commit: this commit
- Found by: task #1773 (gotestparity: 5 of 15 named, 10 missing)
- Go reference: golang.org/x/text v0.43.0 unicode/norm composition_test.go TestDecomposition (decompositionNFDTest, decompositionNFKDTest) and normalize_test.go TestIsNormalString (isNormalTests, isNormalNFDTests, isNormalNFCTests, isNormalNFKXTests)
- Test: two tests in std/norm_test.xo; the // go: block with eight reasons (AppendString, IterNext, IterSegmentation, NextBoundary, Span, Properties, Transform, TransformNorm); gotestparity reports 15 of 15 named
- Shipped in: not yet released

The cited eight need APIs std/norm does not have: AppendString, the Iter
iterator, boundary offsets, Span, Form properties, and
transform.Transformer; std exposes Form, normalize, is_normalized and
unicode_version.

## 2026-12-04: test: a Go reference property for the four forms (task #1417)

- Kind: test
- Commit: this commit
- Found by: task #1417 (std test gaps; the differential was the generated corpus only, no property against the Go library)
- Go reference: golang.org/x/text v0.43.0 unicode/norm (Form.String and Form.IsNormalString, Unicode 15.0.0, which is also the tables' version)
- Test: std/norm_test.xo "as golang.org/x/text/unicode/norm: NFC, NFD, NFKC and NFKD" (internal/goref/norm)
- Shipped in: not yet released

Each case draws a form and a text: combining marks over a base, Hangul syllables and jamo, compatibility characters, random bytes and bytes cut from a valid string. A Str is valid UTF-8, so the bytes are taken as Bytes.to_str_lossy takes them (the reference does the same), then the form's output, and whether the output and the input are normalized, are compared with Go's.

## 2026-12-04: test: Unicode 15's NormalizationTest.txt rows ported (task #1279)

- Kind: test
- Commit: this push
- Found by: task #1279 (std test gaps, DeepSeek trial)
- Go reference: Unicode 15.0.0's NormalizationTest.txt (www.unicode.org/Public/15.0.0/ucd/), the conformance data golang.org/x/text/unicode/norm's tests read
- Test: std/norm_test.xo: Part 0's specific cases, Part 3 (PRI #29) and every twentieth row of Part 2's canonical ordering (293 rows) under the conformance clauses for NFC, NFD, NFKC and NFKD, and is_normalized; 6 tests pass on arm64 and llvm
- Shipped in: not yet released
- Timing: none

The official conformance data beside the generated corpus, which draws its rows at random.

## 2026-11-14: fix: a rune of class 0 that combines backward counts in the stream-safe count

- Kind: fix
- Commit: this push
- Found by: TestNormFuzz seed 59 on linux/arm64 host 2 (decision 0616's fuzz kind): a run starting with U+11930 put U+034F one mark later than x/text
- Go reference: x/text v0.43.0 unicode/norm, nLeadingNonStarters (a rune that combines backward, U+0B57, U+0CC2, U+11930, counts as one non-starter though its class is 0)
- Change: scripts/gennorm measured the stream-safe counts of only the runes a form changes or of a class above 0, so the runes of class 0 that combine backward had none; it now measures those too, and STREAM_SAFE and SS_IDX regenerate with them
- Measured: no change to text without such a rune
- Test: std/norm_test.xo "a rune of class 0 that combines backward counts as a non-starter" (11 leads, x/text's offsets); TestNormFuzz seeds 59, 60 and 61 at 5000 strings on arm64 and llvm; TestStdCorpora norm on go, arm64, llvm; xo test --std-module=norm native and llvm
- Affected: every backend, the stream-safe text only (3a99cbf9e, not released)
- Shipped in: not yet released

## 2026-11-14: perf: unstable runes found through a per block index

- Kind: perf
- Commit: this push
- Found by: the stream-safe fix's --ab (2 to 3% slower on bench/perf/norm); every non-ASCII rune's unstable lookup binary searched the whole NFC_UNSTABLE or NFKC_UNSTABLE table
- Go reference: x/text's norm looks properties up in a trie, one load per byte
- Change: scripts/gennorm writes NFC_UIDX and NFKC_UIDX (per block of 256 runes up to U+20000, the first record ending in it, as SS_IDX does for STREAM_SAFE), and unstable reads the few records of the rune's block; gennorm also fails if a rune leads with more than 2 or trails more than 3 non-starters, which flush_run's 20 byte shortcut assumes. The other tables regenerate byte for byte
- Measured: bench/perf/norm on linux/arm64 host 1, --ab against 33b6ee453: nfc 0.853 (0.84 to 0.855, n=6), nfkc 0.904 (0.896 to 0.913, n=6), nfd 1.004 (0.999 to 1.018, n=11, within noise)
- Test: xo test --std-module=norm native and llvm; TestNormFuzz on arm64, llvm and go; TestStdCorpora norm and idna on go, arm64, llvm; stdgen -check
- Shipped in: not yet released

## 2026-11-14: security: x/text's stream-safe text, so a long run of combining marks normalizes in linear time

- Kind: security
- Commit: this push
- Found by: the new std/norm fuzz harness (decision 0616, TestNormFuzz seed 1 against golang.org/x/text/unicode/norm v0.43.0: 3,464 of 16,000 checks differed)
- Go reference: x/text unicode/norm's streamSafe (UAX #15 section 13): past 30 non-starters in a row (maxNonStarters) a U+034F goes in; each rune counts its decomposition's leading non-starters (Jamo V and T as one), and a starter sets the count to its trailing ones
- Test: std/norm_test.xo (x/text's U+034F offsets for runs of 29 to 61 marks, Jamo V, U+0344, U+1E08, U+FF9E and a U+034F in the text; 200,000 marks in linear time); TestNormFuzz on arm64, llvm and go; TestStdCorpora norm and idna
- Affected: every backend, 0.38.0 to 0.51.1: normalize and is_normalized never put a U+034F in, so text with more than 30 non-starters in a row normalized differently from Go, and the canonical ordering of one run of marks was quadratic in its length (32,000 marks 88 ms on a Mac, about 22 s for 1 MB), reachable from any program normalizing a peer's text (std/idna, std/httpproxy's host names); now 1 ms for 32,000
- Cost: +2.8 KB of tables (STREAM_SAFE, 554 ranges, and SS_IDX, generated by scripts/gennorm, which gains the count probe)
- Shipped in: not yet released

## 2026-11-11: refactor: std/norm is one file (decisions 0588, 0597)

- Kind: refactor
- Commit: this push
- Found by: decision 0597's merges
- Go reference: none (no behavior change)
- Test: TestStdCorpora norm, backoff, idna, otlp on go, arm64, llvm; golden otlp_export (arm64, llvm, Go parity); TestStdChecks; repotest
- Shipped in: not yet released

std/native/norm.xo moved into std/norm.xo; its two `_ =>` arms over Form name the forms (XO0305 in a merged module).

## 2026-11-03: feature: std/norm, Unicode normalization forms

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 backend survey (std-coverage.md row 12: Unicode normalization (NFC) and IDNA); decision 0476 (std/norm Accepted, owner 2026-11-03)
- Go reference: golang.org/x/text v0.43.0 unicode/norm (Unicode 15.0.0 tables), BSD-style license
- Test: internal/stdtest/testdata/corpus/norm (every rune a form changes, 700 seeded strings of decomposable runes, combining marks of every class, Hangul and ASCII, with `is_normalized`, against x/text; known cases) on arm64, LLVM and the Go backend; bench/perf/norm twincheck against x/text
- Cost (decision 0476 asked for it): a program that imports std/norm and calls `normalize`, against one that prints the same string without it, built with `xo build --release` for darwin/arm64: binary 227 KB to 519 KB (+292 KB), `__text` 135,552 to 222,300 bytes (+86,748), `__const` 7,011 to 206,755 bytes (+199,744). The tables are 8.5 thousand runes of decompositions as `Int` lists, 8 bytes each; a 4 byte element list or a packed table would halve the data.
- Timing: bench/results/std-twin-rows12-2026-11-03.md: NFC 5.67, NFD 2.09, NFKC 3.84, ASCII 1.17 of x/text's wall, peak memory 1.6 to 2.0; not Proven, a quick check scan and table lookup are next

`norm.Form`, `norm.normalize`, `norm.is_normalized`, `norm.unicode_version` (spec/std.md 60).

## 2026-11-03: perf: normalize copies the text that needs nothing and works only on the runs that do

- Kind: perf
- Commit: this commit
- Test: the corpus above, unchanged (arm64, LLVM, Go backend)
- Timing: Mac iteration (not evidence), bench/perf/norm: NFC 2.3, NFD 1.4, NFKC 1.7 of x/text's time, from 5.7, 2.1, 3.8 on host 1; host rows in bench/results/std-twin-rows16-2026-11-03.md: NFC 1.64, NFD 1.13, NFKC 1.11 of x/text

Runes below 0xC0 (0xA0 for the compatibility forms) are their own normalization and never combine with a rune before them, so `normalize` copies them as slices and runs decomposition, reordering and composition only on each run of runes from there up plus the one starter before it; a rune below 0x300 skips the composition pair lookup; the result is built in a `BytesBuilder` with `write_rune`.

## 2026-11-03: perf: the tables are byte records with block indexes, and normalize allocates less

- Kind: perf
- Commit: this commit
- Test: the corpus above, unchanged (arm64, LLVM, Go backend)
- Cost: a program importing std/norm grows by 66,480 bytes (was 299,008): tables 58 KB of `Bytes` constants (was 200 KB of `List[Int]`), code +9.4 KB (was +87 KB); Go's x/text/unicode/norm adds 100,096 (stripped), see bench/results/std-idna-size-2026-11-03.md
- Timing: Mac iteration (not evidence) bench/perf/norm: NFC 2.2 of x/text, NFD 1.3, NFKC 1.4; host rows in bench/results/std-twin-rows16-2026-11-03.md: NFC 1.64, NFD 1.13, NFKC 1.11 of x/text

Decompositions are 7 byte records (a rune or a run of runes at one delta, then the delta or a position in a pool of varint runes) found by a binary search bounded by a 64 rune block index; composition pairs by a search bounded by an index on the first rune; the segment loop walks the bytes, one class list per run.

## 2026-11-03: perf: NFC and NFKC skip runes that are their own normalization

- Kind: perf
- Commit: this commit
- Test: the corpus above, unchanged (arm64, LLVM, Go backend)
- Cost: +2.9 KB of tables (4 byte records of ranges: NFC_UNSTABLE 281, NFKC_UNSTABLE 455; see scripts/gennorm) and +0.8 KB of code; a program importing std/norm grows 82,848 bytes (file, Mac), 17 percent less than Go's +100,096 stripped; table data 64.0 KB against Go's 64.5 KB
- Timing: Mac iteration (not evidence) bench/perf/norm: NFC 172 to 97 ms (Go 88), NFKC 177 to 119 (Go 118); host row follows in bench/results/std-twin-norm-2026-11-03.md

For NFC and NFKC the segment loop starts a run only at a rune from U+C0 that NFC (NFKC) can change, reorder or combine with its predecessor (a generated table of ranges), so text that is already normalized is copied without a decomposition, a reorder or a composition (Go's quickSpan).

## 2026-11-03: perf: the output is not revalidated as UTF-8

- Kind: perf
- Commit: this commit
- Test: the corpus above (arm64, LLVM, Go backend)
- Timing: host 1 (bench/results/std-twin-norm-2026-11-03.md, section "After rt.cast"): NFC 0.74, NFD 0.925, NFKC 0.70 of x/text, all faster; Mac iteration before: NFD 143 to 127 ms

`normalize` converts its output bytes (valid UTF-8 by construction: normalized runes of valid input) to a Str with `rt.cast[Bytes, Str]`, as html and csv do, without the validation pass `to_str` makes. The Go backend lowers it to `rt.Rt_cast` in std/rt/str.go: Bytes is an immutable string there, so the conversion is free (no copy, no unsafe).
