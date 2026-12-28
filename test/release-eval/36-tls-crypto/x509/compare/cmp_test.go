package main

import (
	"encoding/hex"
	"testing"
)

func TestIsLaxStricterNonDERPSS(t *testing.T) {
	want := "E O " + hex.EncodeToString([]byte("crypto/rsa: verification error"))
	got := "E O " + hex.EncodeToString([]byte("x509: cannot verify signature: algorithm unimplemented"))
	if !isLaxStricter("rsig", want, got) {
		t.Fatalf("expected non-DER rsig algorithm unimplemented to be classified as stricter")
	}
	// Other error text mismatches on rsig must still be flagged even if lax.
	other := "E O " + hex.EncodeToString([]byte("x509: ECDSA verification failure"))
	if isLaxStricter("rsig", want, other) {
		t.Fatalf("unexpectedly classified unrelated rsig error mismatch as stricter")
	}
}
