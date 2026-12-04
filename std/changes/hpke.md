# std/hpke changes

## 2026-12-04: test: every KEM's key bytes re-serialize, and every identifier maps to one value

- Kind: test
- Commit: this commit
- Found by: task #1295 (the RFC vectors cover the wire format; Go's TestRoundTrip and TestSingletons were not ported)
- Go reference: crypto/hpke hpke_test.go TestRoundTrip, TestSingletons (go1.26.11)
- Test: std/hpke_test.xo "as Go's crypto/hpke TestRoundTrip: every KEM's keys re-serialize through their bytes" and "as Go's crypto/hpke TestSingletons: every identifier maps to its one value"
- Shipped in: not yet released

The property and RFC vector tests pin the wire format; these pin every KEM's key bytes
through private_key and public_key, and the identifier errors ("unsupported KEM",
"unsupported KDF 0012", "unsupported AEAD 0004").

## 2026-12-03: test: the RFC 9180 base mode vectors in std/hpke_test.xo (task #1259)

- Kind: test
- Commit: this push
- Found by: task #1259 (std/hpke's test gaps against Go's crypto/hpke)
- Go reference: Go 1.26 crypto/hpke hpke_test.go TestVectors and testdata/rfc9180.json (Copyright 2024 The Go Authors, BSD-style license)
- Test: std/hpke_test.xo, the 24 base mode vectors (KEMs P-256, P-521 and X25519 with HKDF-SHA256 and HKDF-SHA512, AEADs AES-128-GCM, AES-256-GCM, ChaCha20-Poly1305 and export only, the accumulated encryptions and exports, DeriveKeyPair of the vector's ikmR)
- Shipped in: not yet released

No std/hpke change: the vectors pass with the module's own Rand, which
answers the ephemeral bytes the vector gives. The property test beside
them (Go's crypto/hpke through internal/goref) keeps the random cases,
and the seeded corpus runs every vector too.

## 2026-11-16: feature: new_sender and seal perform only what their Rand performs

- Kind: feature
- Commit: this push
- Found by: task #141 (decision 0652 step 4a): the TLS client's ECH kept its own HPKE because these declared `uses rand`
- Go reference: none (an effect change; Go has no effects)
- Test: golden hpke_pure_rand (a pure function seals with a Rand[()]; XO0701 before), tls_ech golden and tls13srv tests unchanged
- Shipped in: not yet released
- Timing: none (no code change)

They dropped `uses rand`: given a `Rand[()]` (std/random.seeded or fixed) they are pure (decision 0652).

## 2026-11-15: feature: std/hpke, Hybrid Public Key Encryption

- Kind: feature
- Commit: this push
- Found by: Lang 3's crypto and TLS gap audit (C13), for TLS ECH (T13)
- Go reference: crypto/hpke, go1.26.11
- Test: corpus hpke (Go's testdata/rfc9180.json and hpke-pq.json base mode vectors, DeriveKeyPair, messages Go sealed, Go's errors, TestRoundTrip), native, go and llvm; 8 of 8 mutants caught
- Shipped in: not yet released

New module: RFC 9180's base mode with DHKEM over P-256, P-384, P-521 and X25519, ML-KEM-768 and ML-KEM-1024, and the hybrids ML-KEM-768 with X25519 or P-256 and ML-KEM-1024 with P-384; HKDF-SHA256/384/512 and the SHAKE128 and SHAKE256 one stage KDFs; AES-128-GCM, AES-256-GCM, ChaCha20-Poly1305 and export only. Sender and Recipient are move only, so a copy cannot seal twice under one nonce.
