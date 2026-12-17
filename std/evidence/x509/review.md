kind: review
module: x509
part: certificate and PEM parsing, chain building, name constraints, policies, host names (std/x509.xo, std/native/x509.xo, std/native/llrt/x509cert.xo, x509verify.xo, tlsname.xo's PEM and host name code, cbyte.xo), std/asn1.xo, PKCS #12 (pkcs12.xo)
result: pass
commit: bd45cebe9d
source: 4c05c16d67628b4a387b3c17bfc2e551170828b0601af16b4e62b29bdf7c7388
date: 2026-12-17
host: darwin/arm64 (section 1 probes against go1.27.4, 2026-11-13; the 2026-12-12 refresh read code only, on go1.26.11), linux/arm64 host 1 (gates)
command: read against knowledgebase/infrastructure/std-security-checklist.md; Go vulnerability database sweep (crypto/x509, encoding/pem, encoding/asn1 and crypto/tls name handling entries), each compared with go1.27.4's source and checked by a probe; probes under the session scratchpad (x509nc, x509lim, x509nq, x509pool, pemq, x509host, x509ip, x509ext, x509pg, x509em, asnw, x509dd); the changes bcb217713..af4020e93 (one commit, ea994eb2c3: bigmod.from_bytes reached by RSA key parsing, per the refresh below)
measure: 25 Go advisories checked: 10 affected the native backends, 9 fixed with go1.27.4's behaviour and a test that fails without the fix; 8 more defects found by the readers and fixed (2 constraint bypasses: an IPv4-mapped SAN and constraints with host bits; 5 quadratic costs; 1 timing leak); the tenth, GO-2022-0171 (darwin trust settings), fixed after the owner's go in bd314f4ab with Go 1.16's rule; 0 fault sites reachable from input in 1000 PEM and 1000 certificate fuzz corpus cases; the 2026-12-12 refresh read the one change since bcb217713 (ea994eb2c3, bigmod.from_bytes) on the RSA key path, 0 new findings

Security review of std/x509 for decision 0616, by Xo Lang 3. First
reader: a read-only subagent's advisory sweep; second reader: another
read-only subagent, whose findings are section 6. Every claim was checked
by a probe against Go 1.27.4 (toolchain go1.27.4 darwin-arm64) before a
fix, and every fix has a test that fails without it.

The Go backend uses its Go toolchain's crypto/x509. On go1.26.1 it lacks
the fixes of GO-2026-4866, 4946, 4947, 5037, 5972 and 6809, and accepts
the IPv4-mapped SAN of section 6; moving the toolchain to the newest
release is with the owner (before 0.51).

## 1. Go's CVE history

| Advisory | Defect | Xo before | Fix and test |
|---|---|---|---|
| GO-2026-4866 (CVE-2026-33810) | an excluded DNS constraint missed a wildcard SAN in another case | affected | f95f1fad2; std/native/x509_test.xo A1 to A6 |
| GO-2025-4009 (CVE-2025-61723) | PEM quadratic in BEGIN lines | 1 MB: 45 s; differed from pem.Decode on 156 of 1000 texts | 416680e84 (pem_next is Go's pem.Decode); pemfuzz corpus, 1 MB linear test |
| GO-2026-5972 (CVE-2026-33818) | ASN.1 nesting unbounded | stack exhaustion | 35f40bbf8 (10000 levels); asn1_test.xo 9999, 10000, 200000 |
| GO-2026-4947 (CVE-2026-32280) | chain building past the signature check limit | worked past it | afd688ebf (every candidate counted, the limit ends the search); x509_test.xo D3, D4, TestPathologicalChains port (6adefd27a) |
| GO-2026-4946 (CVE-2026-32281) | policy graph pruned per mapping | per mapping | afd688ebf (once per certificate) |
| GO-2025-4155 (CVE-2025-61729) | host name error text quadratic | every name listed | 5a3af268f (100 names); HOST_CASES |
| GO-2026-5037 | host split per SAN | per SAN | 5a3af268f (once) |
| GO-2025-4007 (CVE-2025-58187) | name constraints quadratic | 4000 by 4000: 62 ms (Go 1.8 ms) | 598637444 (sorted sets, maps): 1 ms |
| GO-2026-6809 | distrusted intermediates accepted | no list | b9ff07cfc (x509cert.spki_distrusted, x509verify, and the macOS framework's chain) |
| GO-2026-4599 (CVE-2026-27137) | email constraints of one kind | not affected | 615 cases equal to go1.27.4 (78 in x509_test.xo); the error text for an empty host URI fixed in d9bc11905 |
| GO-2026-4600 (CVE-2026-27138) | fault on malformed names in constraint checks | not affected | the same 615 cases: no fault, Go's errors |
| GO-2022-0171 | darwin roots without their trust settings | system_roots listed the default anchors | bd314f4ab (Go 1.16's loadSystemRoots: a Deny for SSL drops an anchor, TrustRoot adds one, user over admin); std/native/llrt/tlscert_test.xo, six trust settings files from Apple's `security` (a throwaway keychain, deleted; no trust domain changed); a control ignoring Deny fails it |

Not affected (first reader's evidence, spot checked by probe): GO-2022-0223,
0191, 0229, 0433, 0434, 0535, 2598, 3373, 3421, 3749, 4011, 4013, 4175.
The first reader's claim that mailbox domains with '@' were mishandled
was disproved by probe. Its claim about IP constraints with host bits was
also marked disproved at first, wrongly: the probe used Go-made
certificates, which Go's encoder always masks; the second reader caught
it (section 6, item 4).

## 2. Limits on hostile input

A TLS peer sends certificates to every Xo server asking for client
certificates and to every Xo client; files and HTTP bodies reach
parse_pem and asn1.parse.

- PEM: linear (Go's Decode: the first END line, the last BEGIN before it).
- ASN.1 (std/asn1): 10000 levels (Go's maxDecodeDepth); read by offset, so
  linear on every backend, WebAssembly and Go included (3f456d5c7: a
  slice per level copied there, 800 KB of nesting ran wasm out of memory).
  9999 levels fit wasm's stack.
- Certificate parser (x509cert.xo, cryptobyte style): no recursion;
  duplicate extensions and policies found with maps (97ce69bc8; 30000
  extensions: 453 ms before, 4 ms after, Go 5 ms).
- Chain building: 100 signature checks counting every candidate (Go's
  maxChainSignatureChecks); candidates deduplicated among each
  certificate's parents (284287b6c; 8000 identical intermediates: 7 ms).
- Name constraints: sorted sets and maps (n log n); IP subtrees masked first (df9112a76).
- Policy graph: insertion ordered maps (4f7eed8bb; 3000 policies and
  3000 mappings: 29 ms before, 1 ms after, Go 1.9 ms).
- Host name errors: 100 names at most.
- RSA keys over 8192 bits refused (x509cert.rsa_too_large, Go's).

## 3. Constant time

Certificates, chains and names are public. The one secret comparison is
the PKCS #12 MAC, now ct.bytes_equal as Go's hmac.Equal (97ce69bc8; it
was `!=`). Private key parsing goes to std/crypto's key types, reviewed
with std/crypto.

## 4. Fault behaviour

x509fuzz (Go-made certificates from random templates and PKITS, half
mutated): no fault; parse returns Err with Go's text, on arm64, llvm and
go. pemfuzz: 1000 texts, no fault. The constraint cases of section 1: no
fault. Follow-up runs, recorded as their own evidence files when they
land: fuzz 10^6, race, stress (std/evidence/x509/stress/main.xo), perf.

## 5. Defaults

- verify with empty key_usages checks ServerAuth, as Go's nil.
- dns_name "" checks no host, as Go's empty DNSName; std/tls sets it from
  the server name.
- SHA-1 and MD5 signatures refused with Go's text; an unhandled critical
  extension refused; ML-DSA keys are not implemented and fail closed.
- The distrust list is always on, as Go's (no switch).
- system_roots: GO-2022-0171 above (fixed in bd314f4ab). Live check (owner's go, 2026-11-13, darwin/arm64): a test-only CA (SHA-1 A38A1A47...6496, 2 days) given a user-domain Deny with `security add-trusted-cert -r deny`: Xo's trust settings reader (tlscert.xo ts_domains) reported it denied on arm64 and llvm, and not trusted; before the Deny, not denied. macOS's SecTrustSettingsCopyCertificates (Go's call too) lists a setting only for a certificate in a keychain on the search list: with the CA in a throwaway keychain the Deny was stored (trust-settings-export) but listed by neither `security dump-trust-settings` nor Xo; the system anchors are always findable. Cleanup: the setting removed, the CA deleted from login, the throwaway keychain deleted; search list and both trust domains as before (no trust settings).

## 6. Second reader's findings

1. An IPv4-mapped IPv6 SAN (::ffff:10.0.0.5) matched an IPv4 host but was
   checked against the IPv6 constraints, so an excluded 10.0.0.0/8 missed
   it. Confirmed by probe (go1.26.1 shares it); fixed in 97ce69bc8 as
   go1.27.4: such an address in a SAN or an IP constraint is a parse
   error. x509_test.xo E3, E4.
2. Quadratic scans before any signature check (extension and policy
   duplicates) and after one (the policy graph): fixed, section 2.
3. PKCS #12 MAC comparison not constant time: fixed, section 3.
4. IP constraints with host bits were not masked before the sets sorted
   and searched them: an excluded 10.0.0.255/24 next to 10.0.0.1/32 did
   not exclude 10.0.0.5. The first probes missed it because Go's
   CreateCertificate masks what it encodes. Confirmed with hand-made
   constraint DER (go1.26.1 shares it); fixed in df9112a76 as go1.27.4's
   newIPNetConstraints. x509_test.xo H1 to H8.
5. Notes kept: in_chain is stricter than Go's alreadyInChain (it refuses
   more, never less); parse_ip refuses zones (fails closed); the macOS
   distrust check's text when the framework's chain does not parse
   differs from Go's (both refuse).
6. Not security: the public x509.verify parses every root and
   intermediate again per call (half its time with the 150 macOS roots);
   std/tls passes parsed roots and does not. Keeping the parsed form needs
   an API decision (a pool type).

## Sign-off

Signed by a second agent (Xo Lang 3 subagent), 2026-11-13: read at 79278fb32 (a lang3-x509review branch commit before its rebase onto main), with the fixes 97ce69bc8, 3f456d5c7, 4f7eed8bb, 284287b6c, d9bc11905 and df9112a76 (pushed as df9112a76 after a rebase; only a test label changed). I checked these against go1.27.4's crypto/x509 (parser.go, verify.go, constraints.go, x509.go, root_darwin.go), encoding/pem, encoding/asn1, cryptobyte and x/crypto pkcs12: x509cert.xo (the parser, extensions, SANs, name constraints, policies, the signature algorithm checks), x509verify.xo (chain building and its signature check limit, alreadyInChain, the constraint sets, the policy graph, the distrust list), tlsname.xo (pem_next, the host name match and its error text), tlscert.xo (apple_chain_distrusted), std/asn1.xo and pkcs12.xo. My findings, all fixed: an IPv4-mapped IPv6 SAN escaped IPv4 excluded ranges, now a parse error with Go's text in a SAN and in an IP constraint (97ce69bc8; E3, E4); IP constraints with host bits were sorted and searched unmasked, which the first probe missed because Go's CreateCertificate masks what it encodes (x509.go:1401-1402), now masked as Go's newIPNetConstraints (df9112a76; I decoded H1 to H8, confirmed their DER carries host bits, and their verdicts match my trace of the masked sets); duplicate extensions and policies were found by scans quadratic in their number before any signature check, now maps; the policy graph's list scans are insertion ordered maps (4f7eed8bb), and since valid policies are unique per stratum the lookups and results match the old code and verify.go:1065-1192; the PKCS #12 MAC compared with `!=`, now ct.bytes_equal as Go's hmac.Equal; asn1 sliced each nesting level, which copies on the WebAssembly and Go backends, now reads by offset (3f456d5c7) with every byte read bounded by lim and the depth cap unchanged at 10000; three wrong hashes in section 1's table were corrected and an OID figure without a committed source dropped. I agree with the not-affected verdicts I spot-checked (GO-2023-2598, GO-2024-3373, GO-2025-3749), and the review's figures match the commit messages and std/changes/x509.md and asn1.md. Notes kept, none a bypass: in_chain is stricter than Go's alreadyInChain; parse_ip refuses IPv6 zones (fails closed); the macOS framework chain's parse failure text differs from Go's (both refuse); MD5 and SHA-1 signatures are refused with Go's text; ML-DSA certificates fail closed. The result is the review's; the fuzz 10^6, race, stress and perf runs of section 4 are follow-ups with their own evidence files.

## Refresh 2026-12-01

Changes since df9112a76 read against the checklist (task #1072, Xo Lang
2; 26 commits touching std/x509.xo, std/native/x509.xo, the llrt
x509cert, x509verify, pkcs12 and cbyte files and std/asn1.xo): CertPool
(16beb59d95, 488832a08d add_cert_with_constraint), verify's lazy roots
(3f7c914b27), create_revocation_list (b9ebffc141), the Oid type with arcs
of any size (776c12fca4), CertErr kinds (a9f21224ef), certificate
policies in VerifyOptions (233cc684ee), parse_certificates (1bd6a4af96),
Go's key encodings and their format hints (c04767d1c1), request
attributes (f681ac295e), pkcs12_to_pem (552eba8af7), asn1 struct fields
(fac4a80b69, c08843f9ad) and the task #871 Go 1.27.4 parity fixes
(4f9d270c91, f546d0a91a, c16c58b3da, 5cc2c327fa, 6e395addbf).

- F-x1 (new, resources, section 2; fixed in 17a30d5ea7): each PKCS #12
  key derivation was capped at MAX_ITERATIONS, but a file could hold any
  number of encrypted bags, each with its own count, so the total work
  had no bound: each bag cost about 82 ms however small, so the work grew
  with the file without limit (a file of four empty bags at 1,048,576
  iterations and a MAC of 1, 8,388,609 in all, decoded). Fix: one file spends at most 8 * MAX_ITERATIONS
  derivations in all (the MAC's count, then 2 per encrypted bag), past
  which read fails with "pkcs12: iteration counts are too high in total";
  pkcs12.parse and pkcs12.bags (so parse_pkcs12 and pkcs12_to_pem) both
  go through read. Test: std/native/llrt/pkcs12_test.xo "the key
  derivations of one PKCS #12 file are bounded in all (review F-x1)"
  (fixtures over.p12 and fits.p12), failing before and passing after;
  std/changes/x509.md 2026-12-01.
- F-x2 (new, resources, section 2; fixed in a19831552): an OID arc
  longer than an Int (776c12fca4) was converted one decimal digit at a
  time, quadratic with a list per byte, and parse gives every policy as
  dotted text, so a 33 KB certificate with one long policy arc took
  4,146 ms to parse on darwin/arm64 (Go 1.26.11: under 1 ms; its String
  16 ms; probe ~/xo-lead/notes/xo-lang-2/prov/review/oidarc, gen and
  prog2). Fix: arcs past 18 digits or 8 base-128 groups go through
  std/big, whose text conversion is Go's divide and conquer; the same
  file parses in 4 ms. Tests: std/native/x509_test.xo "a certificate
  policy with a 16 KB arc is written and read in under 100 ms (review
  F-x2)", failing before and passing after, and "OIDs of any size are
  read and written as Go's ParseOID and String (review F-x2)" (29
  ParseOID rows and 5 contents rows from Go 1.26.11, at the Int, 2^28,
  10^8 and 2^56 edges). std/big joins xo's closure
  (scripts/lead/xo-closure.txt).
- CertPool (section 2): add and add_cert_with_constraint dedupe by raw
  DER in a map; append_certs_from_pem parses each CERTIFICATE block once;
  equal compares key sets. A constraint runs once per candidate verify
  tries, so it is under verify's candidate limit (GO-2026-4947, section
  1). No finding.
- certificate_verify (sections 2 and 5): roots_of parses only list roots
  whose raw subject is the issuer of the leaf or an intermediate (Go's
  lazyCert), a root without a raw subject always; key usages default to
  server auth as Go's. No finding.
- parse_certificates and parse_revocation_list (sections 2 and 4): the
  first consumes one SEQUENCE a step and fails on anything else; the
  second converts lx.parse_crl's entries, read in the df9112a76 review.
  No finding.
- Key format hints (ka_pkcs1_private, ka_ec_private, ka_pkcs8, ka_pkix,
  ka_pkcs1_public; section 4): each reads its SEQUENCE once, bounded by
  the input, in Go's field order (encoding/asn1's minimal INTEGER, BIT
  STRING padding, OID arcs of at most 5 bytes within int32, the EC key's
  optional [0] and [1] skipped as setDefaultValue does). No fault path.
- pkcs12_to_pem (section 5): Go's ToPEM, RSA keys as PKCS #1, EC as SEC 1,
  anything else "found unknown private key type in PKCS#8 wrapping".
- Arithmetic (section 4): the two byte and group shifts of the new OID
  code carry `xo:allow XO0923` with their bound (bits under 8, so under
  2^15).

Result: pass. F-x1 is fixed in 17a30d5ea7 and F-x2 in a19831552, the
commit this review is headed at, each with a test that fails before its
fix and passes after.

## Refresh 2026-12-12 (task #2069): the commits since a19831552

Read: `git log a19831552..bcb217713 -- std/**x509*`, nine commits. The advisory
sweep of section 1, the constant-time section 3, the fault section 4 and the
defaults section 5 are not touched by any of them, so they stand as written.
What changed, and what it means for the checklist:

- **F-x3, written in here for the first time (resources, section 2; fixed in
  73680ed42a, task #1739).** The row this refresh replaces never held an F-x3,
  yet 73680ed42a and its `std/changes/x509.md` entry both cite "review F-x3"
  as the finding they fix: the provenance was missing, so this refresh records
  it. `MAX_DERIVE` counted SHA-1 PKCS #12 KDF iterations (51 ns each on the Mac
  Studio, 2026-12-08) but a PBES2 item spent one unit per PBKDF2 HMAC whatever
  its PRF, and the per-PRF costs differ by an order of magnitude: 189 ns a
  block for HMAC-SHA-1, 83 for SHA-256, 485 for SHA-384, 473 for SHA-512. A
  crafted .p12 could therefore spend about 4 s of derivation inside a budget
  sized for 8 x 1,048,576 SHA-1 iterations. prf_weight now counts 4, 2 or 10
  units, and the test "a PBES2 item spends its PRF's cost of the derivation
  budget, not one unit an HMAC" fails at the base (2000 against 8000 units).
  Default files (2,048 iterations) are far inside the budget.
- **URI SANs (section 2, name constraints; fixed in 6625ec2dd5, task #1558).**
  A URI SAN was held as the DER text; Go keeps each as url.Parse's *url.URL, so
  its scheme reads back lowercased and its path escaped. The security question
  is whether anything *matches* on that text: verify builds `uri_hosts`
  separately (native/llrt/x509cert.xo:1097) and the constraints code lowercases
  the host, strips the port, handles IPv6 brackets, and rejects a URI with an
  empty host as Go does (x509verify.xo:1047-1060). Matching therefore never
  consumed the display text, and the fix aligns display without moving the
  constraint decision. No bypass before the fix; the row is now consistent.
- **parse_pem (section 2, hostile input; fixed in f0a96ba958, task #1072).**
  A header line that swallowed the END trailer ("-----END CERTIFICATE-----junk: x")
  made the reader skip past that END line and keep scanning, where Go's
  pem.Decode returns nil because endTrailerIndex goes below zero. The fix is
  `if trailer < q { return (n, "", -1) }`. This is the PEM-confusion class: a
  loader could accept a bundle boundary Go rejects. Test fails before (16
  passed, 1 failed) and passes after.
- **Request signature algorithm (912384f154, task #1733).** Parity: a
  mismatched algorithm is Go's error; RSA-PSS and any ECDSA hash on any curve
  as create_certificate. No new input surface.
- **CertPool parent lookup (2edf36a39d, task #922).** Performance only: parents
  found by raw subject as Go's byName does, with a 5,000-roots test. The
  scan it replaces was not a security property.
- **65aa0c8fa4** is release-eval parity outside this module's checklist.
- **Go vulnerability database checked for this refresh, 2026-12-12.** The
  refresh did not re-run section 1's advisory panel against a live go1.27.4
  (the only toolchain on this host is go1.26.11, `go version`), so it did the
  check that does not need it: every entry the Go vulnerability database
  published or modified on or after 2026-11-13, the date of section 1, was
  read for the four parser packages this review covers. Source:
  `https://vuln.go.dev/index/vulns.json` (4,960 entries) filtered to
  `modified >= 2026-11-13`, which is **265 entries**; each of the 265 was then
  fetched from `https://vuln.go.dev/ID/<ID>.json` and searched for
  `crypto/x509`, `encoding/pem`, `encoding/asn1` and `crypto/tls` (name
  handling). **Result: no entry among the 265 affects those four packages**,
  so there is no advisory published since section 1 that this module must
  answer. The search was validated against a known entry (GO-2026-4340, which
  does name crypto/tls, matches), so a zero result means zero, not a broken
  filter. A future refresh repeats this: fetch the index, keep entries at or
  after the row's date, fetch each and search for the four package prefixes.
  Checked 2026-12-12.
- **Timing recorded here, not only in the change log**: the per-iteration
  costs F-x3 rests on were measured on the Mac Studio on 2026-12-08 at
  1,048,576 iterations each: PKCS #12 SHA-1 KDF 51 ns, HMAC-SHA-1 189 ns a
  block, HMAC-SHA-256 83 ns, HMAC-SHA-384 485 ns, HMAC-SHA-512 473 ns. Those
  five figures are what turn "one unit an HMAC" into an about-4 s crafted
  input, so a reader can check the arithmetic without leaving this row.

No new advisory finding, no security defect in the reviewed surface, and no
finding left open. F-x3 is recorded here for the first time rather than
re-numbered: it was fixed in 73680ed42a and only its provenance was missing.
Result: pass.

## Refresh 2026-12-12 at af4020e93 (task #2089): bigmod.from_bytes

The one change since bcb217713 on this surface is std/native/llrt/bigmod.xo's
from_bytes (ea994eb2c3, 24 insertions, 7 deletions); the x509 files themselves
are unchanged. The x509 path reaches it through RSA keys and signatures:
std/native/llrt/rsa.xo's limbs_of for n, p and q, qinv and dp/dq in the
private key check and private_op, and the ciphertext reads in public_op
(:173) and ciphertext_in (:517), which key and certificate parsing and chain
verification call.

What it does now: it first checks the bytes above n limbs for zero and
returns None when any is not (the value needs more limbs, as before), then
reads eight bytes a limb from the end with rt.bytes_word(b, end - 8) and
swap_bytes, and assembles the front remainder in a loop over at most seven
bytes.

Security questions:

- **The over-limb refusal is unchanged and still before the read.** A
  non-zero byte above 8n returns None; the zero-padded case (a shorter
  value in n limbs) is accepted, and the 9-byte two-limb case puts the
  leftover byte in the high limb, as the byte a step form did.
  std/native/llrt/bigmod_test.xo compares from_bytes against that form for
  every length 0 to 40 and covers both boundaries.
- **Timing follows the input's length, not its bytes.** The high-byte zero
  check runs only when b.len() > 8n, which never happens for the fixed size
  key components (nl.len() comes from the key parsed here), and every loop
  is bounded by the input length. No value-dependent branch is added.
  ds-2's crypto refresh (2b6f270a84) re-ran dudect on host 1 over 12 pairs
  at 10^6 measurements, max |t| 2.147, pass.
- **No fault site is added.** rt.bytes_word(b, end - 8) is called only
  while end - start >= 8, so its bounds hold; the front loop indexes
  start..end inside the bytes.
- **The RSA operation is unchanged** (ct_bytes_mask, the masked
  exponentiation, and the callers' None refusal from the 0616 review's F5).

No new finding. Result: pass.

## Retake 2026-12-15 at b75257c614 (task #2263)

No x509 code changed since the 2026-12-12 pass (af4020e93). The rows went
stale on the *executed-code* window: `std/native/llrt/fsops.xo` gained 67
lines (10c1ada48d, task #2225) and x509's evidence calls fsops to read
certificate files. The 25-advisory table, the chain and name-constraint
findings and the checklist answers stand unchanged.

The changed lines are `write_ranges`/`start_write_ranges` and `clone_file`.
For a certificate reader the relevant question is whether any of them
touches certificate parsing or file reads. They do not: `write_ranges`
writes from a caller's `MutBytes` to a file the caller holds open, and
`clone_file` creates a new file (`O_EXCL` on all three platforms, verified
at fsops.xo:509/521/532) from an existing one, refusing a directory
(`fstat_mode` + `mode_dir`) and copying no bytes. See
std/evidence/tls/review.md's 2026-12-15 retake for the bounds reading. No
new path, offset or length reaches the certificate parser.

## Retake 2026-12-17 at bd45cebe9d (task #2413)

55 executed lines changed since b75257c614, in three commits; each was read
against knowledgebase/infrastructure/std-security-checklist.md.

- 1e6c969d81 changes module header comments only.
- 01008574a1 (task #2351): `Name.extra_names` as Go's ExtraNames, and the
  raw TBS, SubjectPublicKeyInfo and signature of a request and the raw TBS
  and signature of a revocation list. Writing a name now goes through
  `to_rdn_sequence`, Go's ToRDNSequence order: the fields, then each extra
  name as its own RDN, an extra name overriding the field of its OID. An
  OID that does not encode is now an error (`name_der` returns
  `CertErr`); before, it was written as an empty OID, so this tightens
  what a created certificate or request can hold. The extra names are a
  caller's own value, not parsed input, and the override check is one
  `contains` per field over them: linear in their count. The raw fields
  are views of bytes the parser already bounded; no new length or offset
  reaches a reader. Test: "Name.extra_names are written after the fields
  and override a field of their OID" and "a request and a revocation list
  keep their TBS, public key info and signature" (std/native/x509_test.xo).
- 4fb192385d (task #2326): a request attribute with an empty SET of values
  is skipped, as Go's parseCSRExtensions (`len(attr.Values) == 0`); the
  loop reads no element of an empty list. Test: "a request attribute with
  an empty SET of values is skipped" (std/native/x509_test.xo), and the
  x509create corpus.

No change to chain building, name constraints, host names, PEM or ASN.1
parsing, so the 25-advisory table and the earlier findings stand. Fresh
rows at the same commit: perf (linux/amd64 host, worst 0.927) and interop
(Go's crypto/x509 and encoding/pem go1.26.11, 3 properties of 2,000 cases).
