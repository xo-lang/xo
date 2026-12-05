# std/otp changes

## 2026-12-05: test: pquerna/otp's RFC 4226 and RFC 6238 tables through stdproven gotests (task #1549)

- Kind: test
- Commit: this commit
- Found by: task #1549 (std test gaps: modules with a pinned Go module whose test tables were not run, notes/xo-lang-2/std-gaps-2026-12-05.md)
- Go reference: github.com/pquerna/otp v1.5.0 hotp/hotp_test.go and totp/totp_test.go rfcMatrixTCs
- Test: std/evidence/otp/gotests (hgen, hval: hotp at six digits by counter; tgen, tval: totp and verify at eight digits, period 30, skew 0); 56 cases, 0 mismatches on arm64 and llvm
- Shipped in: not yet released

Each row of both RFC matrices (SHA-1, SHA-256 and SHA-512 with the RFCs' per-algorithm secrets) generates and validates through std/otp and through pquerna/otp, the results compared.

## 2026-12-05: test: Key.image in the Go reference property; the differential harness goes (task #1495)

- Kind: test
- Commit: this commit
- Found by: task #1495 (decision 0764 stage F: retire a Go harness the property covers)
- Go reference: github.com/pquerna/otp v1.5.0 Key.Image and github.com/boombuler/barcode (qr.Encode at level M in Auto mode, barcode.Scale, MIT)
- Test: std/otp_test.xo, the property's new image kind (a generated URI, width and height 0 to 400, the size and the sha256 of the gray pixels); 5000 cases on each of seeds 1 to 4 pass

internal/goref/otp answers the image's size and the sha256 of its gray
pixels as pquerna's Key.Image does. The property now covers every case
TestOtpFuzz made (codes, validation, URIs, parsing and the image), so
the harness (internal/stdtest/otpfuzz_test.go), its oracle
(scripts/stdcorpus/otporacle) and the Xo side (scripts/otpdiff/xo) are
removed; the fixed corpus and its qrref generator stay. No std/otp
behavior changed.

## 2026-12-04: test: a Go reference property for codes, validation, URIs and parsing (task #1403)

- Kind: test
- Commit: this commit
- Found by: task #1403 (a Go reference property for std/otp against github.com/pquerna/otp)
- Go reference: github.com/pquerna/otp v1.5.0 (Copyright 2014 Paul Querna, Apache-2.0): hotp.GenerateCodeCustom, totp.GenerateCodeCustom, totp.ValidateCustom and its ValidateOpts (period, digits, algorithm, encoder, skew), totp.Generate, hotp.Generate, Key.String and NewKeyFromURL
- Test: std/otp_test.xo, one property test beside the 12 vector tests: `xo test --std-module=otp` 13 passed; `xo test --std-module=otp --fuzz --ref` 5000 cases on each of seeds 1 to 4 pass
- Shipped in: not yet released

internal/goref/otp answers codes, a validation, a Key's URL text and a
parsed Key's fields for generated inputs, and the property compares
hotp and totp over generated secrets, counters and times, periods, digit
counts (six to eight, or one to eight with Steam) and algorithms;
verify over a nearby step or a changed code, periods, digits,
algorithms, Steam and skew; the uri and hotp_uri text; and the fields of
a parsed Key. No std/otp behavior changed. One reference bug was found
and fixed while porting: ValidateOpts.Digits was unset, which made
pquerna refuse every non-empty code, so the verify cases had the wrong
answer until it was set.

## 2026-12-03: test: the last of pquerna/otp v1.5.0's hotp and totp cases (task #1301)

- Kind: test
- Commit: this push
- Found by: task #1301 (DeepSeek trial, owner 2026-12-03)
- Go reference: github.com/pquerna/otp v1.5.0 hotp/hotp_test.go and totp/totp_test.go (Copyright 2014 Paul Querna, Apache-2.0): TestGenerateCodeCustom's default six digits, TestGenerate's 20 byte secret and its given secret
- Test: std/otp_test.xo, 2 tests: hotp and totp with no digits named give six digits; a 20 byte secret is 32 base32 letters and a secret given to uri reads back from parse_uri; `xo test --std-module=otp` 12 passed
- Shipped in: not yet released

No std/otp behavior changed. The corpus (internal/stdtest) already runs
the same properties on random inputs.

## 2026-12-03: test: pquerna/otp's own unit test cases as std/otp_test.xo (task #1259)

- Kind: test
- Commit: this push
- Found by: task #1259 (std/otp's test gaps against pquerna/otp v1.5.0)
- Go reference: github.com/pquerna/otp v1.5.0 hotp/hotp_test.go and totp/totp_test.go (Copyright 2014 Paul Querna, Apache-2.0)
- Test: std/otp_test.xo, 10 tests (RFC 4226 appendix D, RFC 6238 appendix B over three algorithms, pquerna's skew window, invalid lengths, the padded and lowercase secrets of issue #10, a Google Key, a Steam Key, the secret sizes of Generate)
- Shipped in: not yet released

No std/otp change: the cases pass on the module as it is. `xo test
--std-module=otp` runs them; the seeded corpus
(internal/stdtest/testdata/corpus/otp) keeps the random cases over the
same properties. pquerna's Generate has no std/otp counterpart, so its
cases are written against `generate_secret` and `uri`.

## 2026-12-02: breaking: `Key.image` returns an `image.Image` (decision 0578 step 6)

- Kind: breaking
- Commit: this push
- Found by: decision 0578 step 6 (task #1101): png.Image is removed
- Go reference: pquerna/otp's Key.Image returns an image.Image
- Test: the otp corpus's QR case (a Gray image.Image that png encodes and decodes to the same pixels)
- Shipped in: not yet released

`Key.image(width, height)` returns a Gray `image.Image` with the same pixels; it returned a `png.Image`. Write `image.Image` where a program kept it; `png.encode` takes it as before.

## 2026-11-16: test: a differential fuzz against pquerna/otp, and a stress program (task #117)

- Kind: test
- Commit: this push
- Found by: task #117 (testing evidence)
- Go reference: github.com/pquerna/otp v1.5.0 (hotp and totp GenerateCodeCustom, totp.ValidateCustom, NewKeyFromURL and the Key's methods, totp.Generate and hotp.Generate, Key.Image)
- Test: TestOtpFuzz (internal/stdtest/otpfuzz_test.go; oracle scripts/stdcorpus/otporacle, Xo side scripts/otpdiff/xo), seeds 2 to 4, about 18,500 cases each, equal on amd64 and llvm; std/evidence/otp/stress
- Shipped in: not yet released

No difference found. The doc now names the departures the fuzz models: `totp` and `verify` take
the step as an integer quotient (pquerna floors a float64 quotient, which rounds past 2^53);
`verify` does not trim white space around a code and skips a step under 0 (pquerna wraps it);
`parse_uri` gives the default period or digits past Int (pquerna keeps the uint64) and its text
fields keep a byte that is not UTF-8 as its `%XX` escape (std/url's rule).

## 2026-11-16: perf: a decimal code's modulus without a loop

- Kind: perf
- Commit: this push
- Found by: bench/perf/otp (#118); XO_PROF: pow10 4.5% of a code
- Go reference: github.com/pquerna/otp v1.5.0 hotp.GenerateCodeCustom (math.Pow10 of the digits)
- Test: the otp corpus (go, arm64, llvm); twincheck bench/perf/otp; xo bench --ab on linux/arm64 host 1 with the HMAC-SHA256 pads change: bench/perf/otp sha256 0.897
- Shipped in: not yet released
- Timing: bench/perf/otp (std/evidence/otp/perf.md)

`hotp` computed 10 to the power of its 6 to 8 digits with a loop on each
code; it now picks the constant.

## 2026-11-15: fix: uri escapes as pquerna/otp does; feature: hotp_uri

- Kind: fix, feature
- Commit: this push
- Found by: the stdaudit gaps of pquerna/otp (hotp.Generate); porting pquerna's TestGenerate, whose `issuer=Snake%20Oil` uri did not write
- Go reference: github.com/pquerna/otp v1.5.0 totp.Generate, hotp.Generate, internal.EncodeQuery
- Test: internal/stdtest/testdata/corpus/otp (scripts/stdcorpus otp): the 80 totp URIs now built as pquerna builds them (42 failed before the fix) and 40 hotp URIs (go, arm64, llvm)
- Shipped in: not yet released
- Timing: none

`uri` escaped its parameters as a query (`issuer=Ex+ample`) and each
label part as a path segment (`a%2Fb`). pquerna/otp escapes the values
with url.PathEscape (`issuer=Ex%20ample`) and the label as the URL's
path (a `/` stays). `uri` now writes pquerna's bytes; apps read both.
`hotp_uri` writes hotp.Generate's `otpauth://hotp/` URI (algorithm,
digits, issuer, secret; no counter).

## 2026-11-15: feature: Key.image, a QR code of the URI

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): otp.Key.Image
- Go reference: github.com/pquerna/otp v1.5.0 Key.Image over github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc (qr.Encode at level M in Auto mode, barcode.Scale; MIT)
- Test: internal/stdtest/testdata/corpus/otp (scripts/stdcorpus otp): 296 cases (key URIs, numeric and alphanumeric contents, long URIs to version 40 and past it, 8 sizes) against Key.Image run by internal/stdtest/qrref, compared by the SHA-256 of the modules (go, arm64, llvm)
- Shipped in: not yet released
- Timing: none

`Key.image(width, height)` returns a Gray `png.Image` (0 dark, 255
light) with boombuler's modules, mask choice and scaling, and its error
texts. The penalty rules are boombuler's, not the QR standard's (rule 1
adds the run length minus 2), so the mask can differ from another
encoder's for the same text; the code reads the same.

## 2026-11-15: feature: parse_uri, Key and the Steam Guard encoder (pquerna/otp)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): otp.NewKeyFromURL, Encoder, EncoderDefault, EncoderSteam, Key.Encoder
- Go reference: github.com/pquerna/otp v1.5.0 otp.go and hotp/hotp.go (Apache-2.0)
- Test: internal/stdtest/testdata/corpus/otp (scripts/stdcorpus otp): 120 Steam codes (1 to 8 letters, three algorithms) by pquerna's GenerateCodeCustom written out in Go, and verify of each; 22 URIs read by a Go mirror of pquerna's Key methods on net/url (missing, bad, signed and overflowing numbers, escapes, white space, steam); secret_bytes and its error (arm64, LLVM, Go)
- Timing: none

`otp.parse_uri(s)` gives a `Key` read as pquerna's Key methods read the
URI; `encoder: otp.Encoder.Steam` writes and checks Steam Guard codes.
Key.Image (a QR code) is still a gap. hotp still refuses Md5: its 16 byte
MAC is shorter than RFC 4226's truncation reads (pquerna's index goes out
of range there).

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: internal/stdtest corpus otp on go, arm64 and llvm

std/otp.xo now holds the bodies of std/native/otp.xo (removed), and the Go
backend compiles them from it as its own package. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-03: perf: hotp with SHA-512 below Go's time

- Kind: perf
- Commit: c5fbea698 (Lang 1, SHA-512 instructions) and this push (SHA-2's finish)
- Found by: the std timing rows (std-twin-rows18: otp sha512 1.376 and sha256 1.327 of Go) and XO_PROF on linux/arm64
- Go reference: crypto/sha512 sha512block_arm64.s, crypto/sha256 checkSum
- Test: internal/stdtest corpora otp, crypto, aead and jwt on arm64 and Go; bench/perf/otp twincheck
- Timing: sha512 0.937 of Go's wall (was 1.376), sha256 1.316 (was 1.327) on linux/arm64 (bench/results/std-twin-otp-2026-11-03.md)
- Shipped in: not yet released

No change in std/otp itself: its codes come from crypto.hmac, whose
SHA-512 block now runs on arm64's SHA512 instructions and whose SHA-2
finish appends its padding at once (std/changes/crypto.md).

## 2026-11-03: perf: hotp follows crypto's faster HMAC and SHA-1

- Kind: perf
- Commit: 075763993, c5643cda2
- Found by: the std timing rows (std-twin-rows14: otp sha1 1.36 of Go) and XO_PROF on linux/arm64
- Go reference: crypto/hmac New (the pads), crypto/sha1 checkSum
- Test: internal/stdtest corpora otp, crypto and aead on arm64, LLVM and Go; bench/perf/otp twincheck
- Timing: otp sha1 1.071 of Go's wall (was 1.36), 0.969 of its CPU (bench/results/std-twin-rows18-2026-11-03.md)
- Shipped in: not yet released

No change in std/otp itself: its codes come from crypto.hmac, whose pads
and SHA-1 finish got faster (std/changes/crypto.md).

## 2026-11-03: feature: std/otp, HOTP and TOTP one time passwords

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-30 survey (std-coverage.md: TOTP, pquerna/otp); decision 0473 (Accepted, owner 2026-11-03)
- Go reference: RFC 4226 and RFC 6238 on crypto/hmac; pquerna/otp's Key.URL layout (reproduced with net/url, the module itself is not vendored)
- Test: internal/stdtest/testdata/corpus/otp (400 HOTP and 300 TOTP seeded cases over three algorithms and 6 to 8 digits, 80 URIs with awkward names, the RFC vectors, verify windows) on arm64, LLVM and the Go backend; bench/perf/otp twincheck
- Timing: bench/results/std-twin-rows11-2026-11-03.md (hotp: SHA-1 4.78, SHA-256 1.57, SHA-512 1.57 of Go's wall); after rt.sha1_block (b39aeaae1), bench/results/std-twin-rows14-2026-11-03.md: SHA-1 1.36, SHA-256 1.55, SHA-512 1.66; not Proven

`otp.hotp`, `totp`, `verify` (returns the matched step, `Int?`, so a caller can reject a replay), `generate_secret`, `uri` (spec/std.md 57).
