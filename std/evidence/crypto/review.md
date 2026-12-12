kind: review
module: crypto
part: RSA encryption and decryption (decision 0618): crypto.encrypt_oaep, decrypt_oaep, encrypt_pkcs1v15, decrypt_pkcs1v15; std/native/llrt/rsa.xo encrypt_oaep_fn, decrypt_oaep_fn, encrypt_pkcs1v15, decrypt_pkcs1v15, ciphertext_in, ct_bytes_mask
result: pass
commit: 79925de57
source: 6cc3a0854eb33e08a869f086a4e95257bb52e436452d4745d0de417595affa14
date: 2026-12-12
host: linux/arm64 host 1 (timing)
command: go run ./scripts/stdproven timing -n 1000000 -backends arm64,llvm -pairs oaep_first:oaep_lhash,oaep_lhash:oaep_sep,v15_head:v15_nozero,v15_nozero:v15_short,oaep_sep:oaep_sep,v15_nozero:v15_nozero -host "linux/arm64 host 1" crypto rsa_decrypt
measure: 4 Go vulnerability entries checked (1 shared, in std/tls, fixed); 3 limits; 2 constant time operations, dudect max |t| 2.147 over 12 pairs (A/A included) of 10^6 measurements; 0 fault sites reachable from input; 1 legacy scheme documented; the 2026-12-11 refresh read the 7 files changed since 2687f4966 (283 insertions): the Signer API, AES-GCM/GHash and ChaCha20-Poly1305 performance paths, bigmod's per-product CPU test and json's decoder, 0 new findings, 0 new fault sites; the 2026-12-12 refresh re-ran the timing (12 pairs, max |t| 2.147) and read bigmod.from_bytes's 26 lines (ea994eb2c3), 0 new findings

Security review of std/crypto's RSA encryption against
knowledgebase/infrastructure/std-security-checklist.md (decision 0616),
by Xo Lang 3. The RSA private operation itself (bigmod's constant time
exponentiation, decision 0222) is outside this part; it has its own
codegen and LLVM constant time tests (test/codegen/consttime,
internal/llvm TestConstantTimeLLVM).

## 1. Go's CVE history

The Go vulnerability database (vuln.go.dev, downloaded 2026-11-12, 4801
entries) has no entry whose affected package is crypto/rsa. Four stdlib
entries concern RSA:

- GO-2021-0160 (CVE-2015-8618), math/big: Int.Exp's Montgomery carry
  propagation gave wrong results, risking RSA private keys. Not shared:
  Xo's RSA uses std/native/llrt/bigmod, not a port of math/big's Exp. The
  private operation checks its result with the public operation
  (rsa.xo private_op), so a wrong exponentiation is refused, not
  released. Test: Go's OAEP known answer vectors decrypt
  (std/native/crypto_test.xo "go rsa: OAEP known answers"), and golden
  crypto_rsa_encrypt's 140 Go ciphertexts.
- GO-2023-1987 (CVE-2023-29409), crypto/tls: huge RSA keys in a peer's
  certificate chain made verification expensive. SHARED: Xo's native TLS
  had no upper bound (rsa.xo public_key checks only the lower one). Fixed
  in e2a58a0fd: x509cert.rsa_too_large, Go's 8192 bit cap and text at the
  four places a peer's chain is parsed. Test: std/native/llrt/tls12_test.xo
  (8192 bits allowed, 8193 refused, certificates from Go).
- GO-2023-2375 (CVE-2023-45287), crypto/tls before Go 1.20: removing
  PKCS #1 v1.5 padding after math/big's variable time arithmetic leaked
  timing. Not shared: Xo's TLS offers no RSA key exchange (no
  DecryptPKCS1v15SessionKey, decision 0618), and decrypt_pkcs1v15's
  padding removal is constant time (item 3, timing test v15_*).
- GO-2025-3421 (CVE-2025-22865), crypto/x509: ParsePKCS1PrivateKey
  panicked on a key missing its CRT values. Not shared: Xo computes absent
  CRT values only when they are absent (spec/std.md 5), and a key whose
  CRT values are present but zero is Go's error, "x509: private key
  contains zero or negative value", a KeyErr. Test:
  std/native/crypto_test.xo "CVE-2025-22865: a PKCS #1 key with zero CRT
  values is Go's error, not a fault" (the key from Go's test).

## 2. Limits on hostile input

A decrypting party gets the ciphertext and, for OAEP, the label from a
peer; an encrypting party gets the peer's public key.

- Ciphertext length: longer than the key, or a value not below the
  modulus, is the decryption error before any private operation
  (rsa.xo ciphertext_in: the length at std/native/llrt/rsa.xo:503, below
  the modulus at rsa.xo:513); shorter is padded on the left, as Go. Tests:
  golden crypto_rsa_encrypt (one byte longer with a leading zero, a
  trailing byte added, the modulus, all 0xff) and TestRsaFuzz.
- Label: any length, hashed once (public data, linear time).
- Peer public key size for encryption: from 1024 bits (Go's floor, the
  insecure key text; std/native/crypto.xo:1480 rsa_public_err) with no upper bound, as Go's crypto/rsa (only its
  TLS caps peers at 8192); the cost is one public exponentiation with
  e below 2^31 (rsa.xo check_public), linear in e's bit length. TLS
  peers are capped at 8192 bits (item 1).

## 3. Constant time

- OAEP decoding (rsa.xo decrypt_oaep_fn): the first byte check, the label
  hash compare (ct_bytes_mask, every byte through ct.barrier), and the
  search for the 0x01 separator (a loop over every byte of DB, with
  ct.mask_eq and ct.pick, no early exit) combine into one mask; the only
  branch is on the combined answer, and the message's position is read
  from a masked index after it. As Go's crypto/internal/fips140/rsa
  decryptOAEP.
- PKCS #1 v1.5 decoding (rsa.xo decrypt_pkcs1v15): the 0x00 0x02 head,
  the first zero after it (a loop over every byte, masks only) and the
  eight byte minimum (ct.mask_lt) combine into one mask, one branch. As
  Go's crypto/rsa decryptPKCS1v15.
- The private operation's own fault check (rsa.xo private_op, the
  result run back through the public operation) compared with Bytes
  `==`, which may stop at the first differing byte; it now uses
  ct.bytes_equal, as Go's constant time Equal (fixed in bfaaaed19, the
  second reader's F7). The result was never released on a mismatch.
- Every failure, whichever check failed, returns the one KeyErr text
  (crypto.xo decryption_error), so neither the error nor its timing tells
  the padding checks' causes apart. ciphertext_in's refusals (longer
  than the key, not below the modulus) return before the private
  operation; both conditions are public, and Go refuses them the same
  way.
- Timing tests, two levels:
  - the padding checks alone (std/native/llrt/rsa_test.xo dudect, run
    by `xo test --real`, decision 0619): rsa.oaep_unpad and
    pkcs1_unpad on fixed blocks of each class, XO_DUDECT measurements a
    pair (default 10^5), with A/A pairs and a deliberately early exit control that
    must fail. The classes share one pool in alternating runs of 32
    (knowledgebase/gotchas/dudect-pool-layout.md: alternating slot by
    slot made the page crossing blocks one class, which failed even the
    A/A pairs). Results: decision 0619's Results and the gotcha
    (linux/arm64 native with DIT, the whole unpad, max |t| 2.4; the
    MGF1-only A/A pair 3.1; amd64 LLVM -O2 2.1). The 10^6 measurement
    figures of this review are the end to end run below.
  - the whole decryption, end to end (std/evidence/crypto/timing-rsa_decrypt.md):
    four pairs of ciphertext classes that fail different checks (OAEP:
    first byte vs label hash, label hash vs separator; PKCS #1 v1.5:
    head vs no zero, no zero vs short padding), every block checked by
    scripts/ctgen to fail its class's check (and, but for oaep_first,
    only that check: an oaep_first block has a random data block, so it
    also fails the label hash and the separator; the pair still sets the
    first byte check against a block that passes it), one pool in runs of 32,
    10^6 measurements each, on arm64 and LLVM, a 1024-bit key, with
    two A/A pairs (oaep_sep, v15_nozero against themselves) as the
    noise floor: every pair passes, max |t| 3.357 (arm64 oaep_first vs
    oaep_lhash; the A/A pairs reach 1.44 and 1.62), the threshold 4.5,
    on linux/arm64 host 1 at 716c0f0e7.

## 4. Fault behaviour

No decryption input reaches a fault. private_op returns exactly
size(n) bytes, so the slices of oaep_unpad (rsa.xo:566, called by
decrypt_oaep_fn) (em[0], em[1..1 + hl],
em[1 + hl..kk], db[0..hl], db[index + 1..]) and of pkcs1_unpad (rsa.xo:629, called by decrypt_pkcs1v15)
(em[0], em[1], em[i] for i below kk, em[index + 1..kk]) are in range;
kk < 2 hl + 2 and kk < 11 are refused first. bigmod.from_bytes of
ciphertext_in cannot fail for kk bytes and the modulus's limb count, and
its None arm returns None (the decryption error), since below() would
read past an empty list rather than refuse it. A failed
private operation (a fault in the CRT, caught by the public check) is
the decryption error. Tests: internal/stdtest TestRsaFuzz, against Go's
crypto/rsa for a fresh 2048-bit key: one ciphertext of every length from
0 to k + 2, then random cases (Go's ciphertexts changed at random, hand
built blocks failing each check, valid ones at random message lengths):
seed 3 with 4,000 random cases (4,259 with the lengths; 1,463 decrypt in
Go) on arm64 and LLVM, and seed 2 with 600 (859; 221 decrypt) on arm64,
LLVM and Go, linux/arm64 host 1 at 716c0f0e7's code: no fault, every
outcome Go's.

encrypt_pkcs1v15 draws nonzero padding from the program's Rand until it
has enough: a Rand that only returns zeros (a test stream) never ends,
as Go's nonZeroRandomBytes. Rand is the program's own capability, not
peer input.

## 5. Defaults

OAEP is the documented scheme; PKCS #1 v1.5 encryption is named legacy
in each function's doc comment, spec/std.md 5 and std/changes, as the
owner's condition on decision 0618 and Go's Deprecated notice. Leaving
out DecryptPKCS1v15SessionKey is a mitigation, not only a gap: its
use is TLS RSA key exchange, the Bleichenbacher setting, which Xo's TLS
does not offer. No option weakens either scheme (no separate MGF1 hash).
OAEP accepts Md5 and Sha1 as its hash, as Go's does: OAEP's security
does not rest on the hash's collision resistance, and both are needed to
read data from older systems.

encrypt_pkcs1v15 refuses a key below 1024 bits before it checks the
message's length, as Go's EncryptPKCS1v15 (fixed in this review; before,
a long message with a small key gave "message too long").

## Sign-off

Signed by a second agent (Xo Lang 3 subagent), 2026-11-12: read at 716c0f0e7 with the evidence commit 3ee944a7f and the fix bfaaaed19. I checked rsa.xo's OAEP and PKCS #1 v1.5 encrypt and decrypt paths (encrypt_oaep_fn, decrypt_oaep_fn, encrypt_pkcs1v15, decrypt_pkcs1v15, ciphertext_in, oaep_unpad, pkcs1_unpad, ct_bytes_mask, private_op, check_public), ct.xo, and crypto.xo's RSA functions against Go 1.26's crypto/rsa and fips140/rsa. Before the single final branch I found no branch, early exit or index on secret data, and no fault reachable from a ciphertext or a label. I verified the four CVE entries, e2a58a0fd's four rsa_too_large call sites, the cited module tests, the 140-case golden crypto_rsa_encrypt, TestRsaFuzz's length sweep and case counts, scripts/ctgen's classes, and the timing figures against timing-rsa_decrypt.md. Findings: F1 to F6 were text errors (a stale None-arm description, slice locations, oaep_first purity, rsa_test's default of 10^5 measurements and its MGF1 A/A label, the timing claim for public refusals, missing file:line for the limits), all corrected in the text. F7 was private_op's fault check comparing with Bytes `==`, which may stop at the first differing byte; it was fixed in bfaaaed19 with ct.bytes_equal, as Go's constant time Equal. F8 was a text item: the review now names that commit and its header follows it.

## Refresh 2026-12-01

Changes since bfaaaed19 read against the checklist (task #1072, Xo Lang
2; 62 commits touching the files `stdproven hash crypto` covers): the
new public surface (Hasher marshal_binary, unmarshal_binary, reset,
size and block_size; Shake and cSHAKE; BLAKE2b keyed and XOF; pbkdf2;
aes_gcm_key_with_nonce_size and with_tag_size; ecdsa_public_key;
rsa_public_key, rsa_private_key and rsa_parts; the OAEP mgf_hash and
PSS salt_len options; the *_digest sign and verify forms; the ct_*
helpers and with_data_independent_timing; random_text), the 4 byte DER
length (f8a50a6774), ecdsa d over the order (9bd4b1f9a4, b104), the PSS
salt rule (fd6e4c63c7) and the arm64 and x86-64 digest kernels.

- F-c1 (new, faults and parity, sections 2 and 4; fixed in 2687f4966):
  unmarshal_binary takes a Hasher's byte count from the state, which Go
  holds as a uint64 that wraps. A state with a count near 2^63
  (corrupted, or from a peer) was accepted, and the next write or sum
  faulted on integer overflow (md5.xo:74 `9223372036854775792 + 300`;
  MD5's sum also multiplied by 8); SHA-1 and SHA-2 faulted in write the
  same way, and BLAKE2b dropped the counter's high word (Go's c[1]), so
  such a state's digest differed from Go's. Found by a probe that
  resumed 68,277 corrupted states (every byte set to 0, 1, 0x7f, 0x80
  and 0xff, every truncation, and a longer state, for 15 hashes and
  SHAKE128; ~/xo-lead/notes/xo-lang-2/prov/review/cryptostate). Fix:
  the counts wrap (MD5, SHA-1, SHA-2 and the Hasher wrapper), MD5 pads
  by n & 63, and BLAKE2b keeps, carries and writes back c[1] as Go's.
  Test: std/native/crypto_test.xo "a hash state whose byte count is at
  uint64's edges is resumed and summed as Go does (review F-c1)" (26
  rows from Go 1.26.11 and x/crypto v0.59.0), failing before and passing
  after; std/changes/crypto.md 2026-12-01. After the fix the probe
  resumes or refuses every state with no fault.
- Shake.unmarshal_binary of a squeezing state, then write: faults
  "sha3: Write after Read", as Go's panics. Parity, no finding.
- pbkdf2 (section 2): Go's checks in Go's order (keyLength at least 1,
  the block count within 2^32 - 1, with Go's overflow test); an
  iteration count of 1 or less gives one round, as Go's loop. The cost
  is the caller's choice, as Go's. No finding.
- aes_gcm_key_with_nonce_size and with_tag_size: Go's tag range 12 to
  16 and nonce at least 1, Go's texts. No finding.
- ecdsa_public_key: Go's ParseUncompressedPublicKey order (the 0x04
  prefix, the curve, then nistec's encoding, field and on-curve checks).
  No finding.
- rsa_public_key and rsa_private_key (sections 2 and 5): the modulus and
  exponent are checked where they are used with Go's checkPublicKey and
  checkKeySize texts (even modulus, exponent under 2 or even or over
  2^31 - 1, keys under 1024 bits); rsa_private_key runs Go's Validate
  and Precompute checks and refuses multi-prime keys as Go 1.26. No
  finding.
- PSS (fd6e4c63c7): sign_pss_salt refuses a salt not the hash's length,
  TLS's rule; sign_pss_digest and verify_pss_digest take Go's salt_len
  conventions. No finding.
- Constant time (section 3): the ct_* helpers are Go's subtle forms on
  Int words through llrt ct's masks with no branch (ct_copy faults on
  slices of different lengths, as Go's ConstantTimeCopy panics);
  with_data_independent_timing runs f under Arm's DIT (decisions 0619
  and 0656, the checker keeping f from parking). The RSA dudect rows of bfaaaed19 stand; the
  RSA code they measured changed only in the PSS salt check.

Result: pass. F-c1 is fixed in 2687f4966, the commit this review is
headed at, with a test that fails before the fix and passes after.

## Refresh 2026-12-11

Changes since 2687f4966 read against the checklist (task #1974 batch 9; 7
files, 283 insertions, in the files `stdproven hash crypto` covers):

- The Signer interface (912384f154, task #1733, owner decision #791):
  crypto.Signer as signer(public_key, sign), signer_of(k) and the three
  methods. signer_of's dispatch against Go's crypto.Signer: RSA PSS with
  the salt as long as the hash (sign_pss_digest's -1), RSA PKCS #1 v1.5
  over the digest, ECDSA over the digest (hedged, as ecdsa_sign_digest),
  Ed25519 over the data it is given. A None hash with an RSA or ECDSA key
  is refused, as Go's signers refuse a zero HashFunc (the text is the
  module's, not Go's); a Some hash with an Ed25519 key still signs the
  data, where Go's ed25519.Signer refuses a non-zero HashFunc with
  ErrInvalidHash. The bytes signed are the message under any hash (the
  hash is ignored, not used to digest), so no digest substitution
  results; it is a lenient parity divergence, not a security difference.
  The key handling is the caller's: signer holds a public key and a
  function; x509's create_certificate_with takes it and its tests (a bad
  signature refused, every key kind) cover the use.
- AES-GCM and GHash (tasks #1091 and #1076): ghash_hw takes the four
  fields it reads instead of the Gcm (a stack copy removed), tail_word
  builds a 1 to 7 byte tail from two overlapping loads instead of a byte
  loop (the lengths are public and the loads stay inside the slice), and
  the tag mask is computed first and read back (mask_at, tag_m). The
  hashing and the tag compare are unchanged: their loops still run over
  the public lengths with no branch or index on a secret, and the tag
  check is the same ct.bytes_equal in the same final branch.
- ChaCha20-Poly1305 (task #1090): small4 picks cpu.chacha_blocks2_vl
  where HW_AVX512VL is set, one vprold a rotation of public constants,
  tested against chacha_blocks2 on 7 states on the amd64 host (the
  scalar path stays the comparison); small_tag lays a small input out in
  the thread's scratch (sizes public) and hashes it in one call.
- bigmod (task #1578): cpu.hw is tested once a product or square instead
  of once a row; mac_row_gen is the same portable row, the ADX kernel
  still the same; no change to the arithmetic, only where the feature
  test sits.
- The json and base64 files in the hash are crypto's decoding
  dependencies (keys through JSON): their changes are decoder fixes
  covered by std/json's evidence (tasks #1917 and #1918); no crypto path
  changed.

- Constant time (section 3): the changed code adds no branch or memory
  index on a secret, and the private operation it calls (private_op over
  bigmod, DIT masked) is the one bfaaaed19's dudect rows measured; the
  signing entry points share it. No new timing run was needed for these
  changes; the rows stand.

Result: pass. The RSA encryption and decryption part is unchanged in this
window (rsa.xo has no change since 2687f4966) and its review, sign-off
and dudect rows stand; the new Signer surface and the performance changes
above add no finding.

Re-read 2026-12-12 at 79925de57: the 26 lines that staled this row since 02975987d are std/native/llrt/bigmod.xo's from_bytes (ea994eb2c3, 24 insertions, 7 deletions), which the RSA private and public paths reach through rsa.xo's six callers (qinv, limbs_of, dp, dq, ciphertext_in at 173 and 517). It now reads eight bytes a limb from the end with rt.bytes_word and swap_bytes, checks the bytes above n limbs for zero before the read, then assembles the front remainder in a fixed length loop. Its timing follows the input's length, not its bytes: the high-byte check only runs when len > 8n, which never happens for the fixed size key components, and every other loop has an input length bound, so no value dependent branch was added. The word read's bounds hold (end - 8 >= 0 and end <= len), so no fault site was added, and std/native/llrt/bigmod_test.xo checks every length 0 to 40 against the byte a step form plus the over-limb and zero-lead boundaries. The RSA operation itself (ct_bytes_mask and the cramer-shoup masked exponentiation) is unchanged, and the row's dudect command re-ran on host 1 over 12 pairs at 10^6 measurements: max |t| 2.147, pass. No new finding. Result: pass.
Advisories checked 2026-12-12 (https://vuln.go.dev, fetched 2026-12-12): the entries published since this row's 2026-12-12 check (six on 2026-12-08, in net/http, net/http/httputil, mime/multipart, encoding/json and golang.org/x/net idna) touch none of the Go packages this module ports; 0 new.
