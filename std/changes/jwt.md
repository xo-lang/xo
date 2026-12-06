# std/jwt changes

## 2026-12-05: fix: a required exp or nbf is reported after the dated checks and an expected claim

- Kind: fix (task #1402)
- Commit: this commit
- Found by: task #1402, the fuzz rotation's TestJwtFuzz seed 353 failure (the retired harness compared null registered claims with MapClaims)
- Go reference: github.com/golang-jwt/jwt v5.3.1 validator.go (the joined errors' category order: expired, not valid yet, issuer, audience, subject, then the required-claim error), with internal/goref/jwt's new kind `registered` parsing into `RegisteredClaims`
- Test: std/jwt_test.xo's reference property, 5000 cases on each of seeds 1 to 4 pass with nulls drawn for exp, nbf, iat, iss, sub and aud
- Shipped in: not yet released

golang-jwt checks every claim and names its category by priority, so a
missing required `exp` or `nbf` is reported only after a dated check and
an expected claim; std/jwt returned it first, so a token whose `exp` is
missing (or null) and whose `nbf` is in the future was Claim where
golang-jwt says not valid yet. The reference property now parses the
token into golang-jwt's `RegisteredClaims` for registered-claim checks,
the struct reading a null claim as absent (tasks #1373 and #1391), and
the generator writes nulls instead of leaving them out.

## 2026-12-04: test: a Go reference property for signing and parsing

- Kind: test
- Commit: this commit
- Found by: task #1420 (a Go reference property for std/jwt against github.com/golang-jwt/jwt/v5)
- Go reference: github.com/golang-jwt/jwt/v5 v5.3.1 (SigningMethodHS/RS/PS/ES/EdDSA, SignedString, NewParser with WithValidMethods, WithLeeway, WithTimeFunc, WithExpirationRequired, WithNotBeforeRequired, WithIssuedAt, WithIssuer, WithAudience, WithSubject), with scripts/stdcorpus/jwtoracle's fixed keys and category names
- Test: std/jwt_test.xo, 16 tests: one reference property; `xo test --std-module=jwt` 16 passed; `xo test --std-module=jwt --fuzz --ref` 5000 cases on each of seeds 1 to 4 pass, each case also asking both sides to reject an unsigned none, a signed none, the alg confusion attack (an HS256 token whose HMAC secret is the RSA public key's PEM, verified with the RSA key), a truncated token, a segment too many and a signature segment from another token
- Shipped in: not yet released

internal/goref/jwt signs claims with the oracle's keys and signs or
parses for the property: Xo signs every token and Go parses it (changed
as an attacker could, expired, not before, a wrong alg, none, malformed,
one wrong expected claim at most), and for the deterministic algorithms
(HS*, RS* and EdDSA) Go signs the same claims and the tokens are compared
byte for byte. PS* and ES* signatures are randomized, so only their
categories are compared. The other direction, Go's tokens under Xo's
parser, is the committed corpus and the jwtfuzz kind. Two mapping
choices, both accepted by the lead: a future iat is golang-jwt's
ErrTokenUsedBeforeIssued (an invalid claim) but std/jwt documents it as
NotYetValid, so the reference maps it so; and multi-error tokens are not
generated, because golang-jwt reports every claim error and jwtoracle
names the first of expired, notyet, issuer, audience, subject and claim,
while std/jwt returns the first error of its own check order. No std/jwt
behavior changed.

## 2026-12-04: fix: a null exp or nbf counts as absent, as golang-jwt's registered claims read it

- Kind: fix
- Commit: this commit
- Found by: bug report #1391 (the same rule as task #1373, which did iss, sub and iat)
- Go reference: github.com/golang-jwt/jwt v5.3.1 validator.go verifyExpiresAt and verifyNotBefore, and encoding/json's rule that a null leaves a *NumericDate nil
- Test: std/jwt_test.xo "a null exp or nbf claim is absent, as golang-jwt v5's registered claims read it" (fails before: Claim "exp is not a number")
- Shipped in: not yet released

`{"exp":null}` and `{"nbf":null}` were Claim errors ("exp is not a number"),
where golang-jwt v5 with its RegisteredClaims struct decodes a null into a
nil date, so the claim is missing: with `require_exp` (the default) or
`require_nbf` it is the missing-claim error ("exp is required", "nbf is
required"), and without them the token has no expiry or not-before. An
`exp` or `nbf` of another type still is a Claim error.

## 2026-12-04: fix: a null iss, sub or iat counts as absent, as golang-jwt's registered claims read it

- Kind: fix
- Commit: this commit
- Found by: owner ask #662 via task #1299; the case was left out of the ported tests ("a null one is not the same")
- Go reference: github.com/golang-jwt/jwt v5.3.1 map_claims.go parseString and parseNumericDate, validator.go verifyIssuer, verifySubject and verifyIssuedAt, and encoding/json's rule that null leaves a string field as it is and a pointer nil (parser_test.go's nilPointerClaim row)
- Test: std/jwt_test.xo "a null iss, sub or iat claim is absent, as golang-jwt v5's registered claims read it" (fails before: Claim "iss is not a string" where issuer is checked)
- Shipped in: not yet released

`{"iss":null}` and `{"sub":null}` were Claim errors ("iss is not a string"),
where golang-jwt v5 with its RegisteredClaims struct decodes a null into an
unchanged string, so the claim is missing: a required issuer or subject is
the missing-claim error (Issuer and Subject here). A null `iat` is no `iat`
too: `max_age` reports "iat is required" and `check_iat` has nothing to
check, where it was "iat is not a number". An `iss`, `sub` or `iat` of
another type still is a Claim error. golang-jwt's MapClaims reads a null as
"iss is invalid"; the module reads the token's JSON object and takes the
struct's answer.

## 2026-12-04: test: golang-jwt's malformed tokens, iat and max_age, iss and sub, and every method

- Kind: test
- Commit: this commit
- Found by: task #1299 (the corpus carries the generated token and option matrix; these named tables were not ported)
- Go reference: github.com/golang-jwt/jwt v5.3.1 parser_test.go, validator_test.go and the HS/RS/PS/ES/EdDSA method tests (MIT)
- Test: std/jwt_test.xo "as golang-jwt's parser tests: text that is not a compact token is Malformed", "as golang-jwt's validator tests: iat, check_iat, max_age and leeway", "as golang-jwt's validator tests: iss and sub missing, wrong, or of the wrong type", "as golang-jwt's method tests: HS, RS, PS, ES and EdDSA sign and verify"
- Shipped in: not yet released

Text that is not a compact token (and a token over max_size) is Malformed; check_iat,
max_age and leeway gate iat; a missing or wrong iss or sub is Issuer or Subject, and one of
the wrong type is Claim; all thirteen algorithms sign and verify with generated keys, and a
key of another type is Alg.

## 2026-11-22: fix: a payload that is not JSON is Malformed before the key and signature checks, as golang-jwt's

- Kind: fix
- Commit: this push
- Found by: the upstream sweep (task #413): TestJwtFuzz seeds 2000001 to 2000003 on linux/arm64, cases such as `"exp":+99999999999999999999` or `"exp":00000001` with a signature segment that is not base64url
- Go reference: github.com/golang-jwt/jwt/v5 v5.3.1 parser.go ParseUnverified (header, claims, then signature, before the method and key checks) (MIT license)
- Test: std/jwt_test.xo "a payload that is not JSON is Malformed before the key and signature checks, as golang-jwt" (failed before)
- Shipped in: v0.47.0 to v0.55.0 (the order since d2e208d1a2)

`verify` parsed the payload after the key and the signature segment's base64, so a token whose payload is not JSON and whose signature segment is not base64url was a Signature error, where golang-jwt reports the payload as malformed. The payload is now parsed right after the alg check (a disallowed alg stays an Alg error first); no claim is read until the signature holds, as before.

## 2026-11-18: fix: a NumericDate up to 9.2e18 seconds is a time, as golang-jwt's

- Kind: fix
- Commit: this push
- Found by: TestJwtFuzz with the hostile dictionary (task #352), case 456: `"nbf":9007199254740992`
- Go reference: github.com/golang-jwt/jwt/v5 v5.3.1 types.go NumericDate and validator.go verifyNotBefore (MIT license)
- Test: std/jwt_test.xo "a NumericDate of 2^53 seconds is a time" and "dates past 2262 do not overflow (b25)" (both failed before)
- Shipped in: not yet released

`exp`, `nbf` and `iat` past 1e11 seconds (the year 5138) were a Claim error ("out of range"), where golang-jwt reads any date short of Go's time wrapping (2^63 seconds) as a time: a far future `nbf` is not valid yet, a far future `exp` is not expired. The bound is now 9.2e18 seconds, as the oracle's; dates past it stay a Claim error.

## 2026-11-15: test: go-jose decrypts the tokens std/jwt encrypts

- Kind: test
- Commit: this push
- Found by: decision 0660's acceptance (owner, 2026-11-15): a Go side test in the reverse direction before jwt features count as Proven (task #39)
- Go reference: github.com/go-jose/go-jose/v4 v4.1.9 ParseEncryptedCompact and Decrypt
- Test: internal/stdtest TestJweGoJoseDecrypts: jweoracle `reverse` prints an Xo program that encrypts under every key algorithm and content encryption (96 combinations; empty, short and long payloads, deflate, typ and kid), and jweoracle `decrypt` decrypts each token with go-jose and checks the payload and kid; 96 of 96 on arm64, llvm and go
- Shipped in: not yet released
- Timing: none

No behavior change: until now the corpus checked go-jose's tokens in
std/jwt and std/jwt's tokens in std/jwt; go-jose now reads std/jwt's.

## 2026-11-15: feature: JWE compact tokens

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): jwt.behavior.jwe; decision 0660
- Go reference: github.com/go-jose/go-jose/v4 v4.1.9 (jwe.go, crypter.go, symmetric.go, asymmetric.go, cipher/; Apache 2.0)
- Test: internal/stdtest/testdata/corpus/jwe (scripts/stdcorpus jwe, run by scripts/stdcorpus/jweoracle): 96 go-jose tokens over every key algorithm and content encryption, with wrong keys and a changed character in each part, 615 cases decrypting or failing as go-jose's Decrypt; every combination encrypted by std/jwt and decrypted back (go, arm64, llvm)
- Shipped in: not yet released
- Timing: none

`encrypt(r, alg, enc, key, payload, opts)`, `decrypt(token, key, algs,
encs)` and `peek_jwe_header(token)`; `JwtErr` gains `Decrypt` (an open
enum, so a match with a wildcard arm keeps working). AES key wrap
(RFC 3394) and the Concat KDF are written in std/jwt over std/crypto's
AES block, GCM, CBC, HMAC, PBKDF2, OAEP and ECDH.

## 2026-11-15: feature: Options.all_audiences and Options.require_nbf (golang-jwt's WithAllAudiences, WithNotBeforeRequired)

- Kind: feature
- Commit: this push
- Found by: scripts/stdaudit gaps jwt.WithAllAudiences and jwt.WithNotBeforeRequired (decision 0655)
- Go reference: github.com/golang-jwt/jwt/v5 v5.3.1 validator.go verifyAudience and verifyNotBefore, parser_option.go (MIT license)
- Test: std/jwt_test.xo, the cases of validator_test.go Test_Validator_verifyAudience and Test_Validator_verifyNotBefore and map_claims_test.go's all-audience row (arm64, llvm; corpus jwt on go)
- Shipped in: not yet released

Every name in `all_audiences` must be in `aud` (a string or a list of strings), else `Audience`; with `require_nbf` a token without `nbf` is `Claim("nbf is required")`. Both default off: tokens that verified before still do.

## 2026-11-15: feature: `JwtErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`JwtErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-10: refactor: one file with its bodies (decision 0588 stage 2)

- Kind: refactor
- Commit: this commit
- Found by: decision 0588 stage 2 (pure modules merged with their implementation)
- Go reference: none (no behavior change)
- Test: std/jwt_test.xo (`xo test --std-module=jwt` on native and llvm); internal/stdtest corpus jwt on go, arm64 and llvm

std/jwt.xo now holds the bodies of std/native/jwt.xo (removed), and the Go
backend compiles them from it as its own package; std/rt/jwt.go (the Go backend's display methods) is removed, the
module's own `display` serves it. The API, texts and errors
are unchanged: every item the declaration file had is `pub`, with the same
parameter names.

## 2026-11-05: feature: extra protected header fields and x5c

- Kind: feature
- Commit: this commit
- Found by: the Azure SDK (azidentity's client assertion needs x5t#S256 and optionally x5c in the header)
- Go reference: RFC 7515 4.1.6 (x5c), golang-jwt Token.Header (any field)
- Test: jwt_test.xo "extra header fields and x5c follow alg, kid and typ in order of name"

`sign(..., header: Map[Str, Str] = {}, x5c: List[Str] = [])` writes the fields after `alg`, `kid`, `typ` in order of name; `Header` gains `extra` and `x5c`. Existing calls are unchanged and write the same header. Reserved names are refused.

## 2026-11-04: fix: an aud list holding a non string is refused; docs

- Kind: fix
- Commit: this push
- Found by: the owner's v0.38.1 evaluation (doc mismatches)
- Go reference: golang-jwt v5 ClaimStrings (a string or a list of strings; another element is ErrInvalidType)
- Test: jwt_test.xo "an aud list holding a non string is refused when the audience is checked"
- Shipped in: not yet released

With `Options.audience` set, an `aud` of `["x", 1]` was accepted for `"x"`; it is now `Claim("aud is not a string or a list of strings")`. The `JwtErr.Claim` description names what it covers, against Issuer, Audience and Subject. spec/std.md 62 no longer says every token is byte for byte Go's: a claim text with `<`, `>` or `&` is written as it is, where Go's encoding/json escapes it (both verify alike).

## 2026-11-04: fix: exp, nbf and iat past 2262 no longer fault

- Kind: fix
- Commit: this push
- Found by: the owner's v0.38.1 evaluation (b25): a correctly signed token with `exp` 32503680000 (year 3000) killed the process
- Go reference: golang-jwt v5 (time.Time holds such dates)
- Test: jwt_test.xo "dates past 2262 do not overflow (b25)"
- Shipped in: not yet released

The claims are kept as whole seconds and compared in seconds (leeway and `max_age` added without overflow), where they were multiplied into a nanosecond Duration. The `at` of `Expired` and `NotYetValid` for a date a Time cannot hold is clamped to about the year 2255.

## 2026-11-03: feature: std/jwt

- Kind: feature
- Commit: this push
- Found by: the std coverage page (JWT, JOSE: planned); decision 0486, Accepted by the owner 2026-11-03
- Go reference: github.com/golang-jwt/jwt/v5 v5.3.1
- Test: internal/stdtest corpus jwt on arm64, go and llvm (generated from golang-jwt by scripts/stdcorpus/jwtoracle); std/native/jwt_test.xo
- Timing: bench/results/std-twin-jwt-2026-11-03.md
- Shipped in: not yet released

New module: JWS compact tokens for HS256/384/512, RS256/384/512, PS256/384/512, ES256/384/512 and EdDSA.

- `sign(r, alg, key, claims, kid)` builds `{"alg","kid","typ"}.claims.signature`; the corpus has golang-jwt's exact token for every deterministic algorithm.
- `verify_with(token, key, opts)` and `verify(token, keys_fn, opts)` check size, structure, the allowed `alg`, the key's fit, the signature, then the claims, and return the claims decoded as the caller's type.
- No `none`, no JWE, `crit` refused, `alg` list required.
- `peek_header` and `jwks` for key selection by `kid`.
