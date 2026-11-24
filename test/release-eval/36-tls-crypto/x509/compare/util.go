package main

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// h is the hex of a string or bytes, "-" when empty (main.xo's hx).
func h(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return hex.EncodeToString(b)
}

func hs(s string) string { return h([]byte(s)) }

// sha8 is the first 8 bytes of the SHA-256 of b, in hex.
func sha8(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

// list joins items with ",", "-" when there are none.
func list(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	return strings.Join(items, ",")
}

func hexList(xs []string) string {
	var o []string
	for _, x := range xs {
		o = append(o, hs(x))
	}
	return list(o)
}

func b01(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// Xo's Time holds 1677..2262 (Int64 nanoseconds); a time outside is
// clamped to the nearest end (spec 41: "A time outside what a Time holds
// (1677 to 2262) is clamped to its nearest end").
var (
	xoMinTime = time.Unix(0, -9223372036854775808)
	xoMaxTime = time.Unix(0, 9223372036854775807)
)

func unix(t time.Time) string {
	if t.Before(xoMinTime) {
		t = xoMinTime
	}
	if t.After(xoMaxTime) {
		t = xoMaxTime
	}
	// at the ends, "MIN" and "MAX": Xo's clamped value is a second or two
	// inside Go's time.Unix(0, ±2^63) (spec 41 says only "its nearest end")
	switch u := t.Unix(); {
	case u <= -9223372030:
		return "MIN"
	case u >= 9223372030:
		return "MAX"
	default:
		return fmt.Sprint(u)
	}
}

// ---- DER surgery: a SEQUENCE's elements, edited and put back ----

func elems(der []byte) []asn1.RawValue {
	var seq asn1.RawValue
	if _, err := asn1.Unmarshal(der, &seq); err != nil {
		panic(err)
	}
	var out []asn1.RawValue
	rest := seq.Bytes
	for len(rest) > 0 {
		var e asn1.RawValue
		r, err := asn1.Unmarshal(rest, &e)
		if err != nil {
			panic(err)
		}
		out = append(out, e)
		rest = r
	}
	return out
}

// tlv is a DER element of tag (class and constructed bits included) and body.
func tlv(tag byte, body []byte) []byte {
	n := len(body)
	var l []byte
	switch {
	case n < 128:
		l = []byte{byte(n)}
	case n < 256:
		l = []byte{0x81, byte(n)}
	case n < 65536:
		l = []byte{0x82, byte(n >> 8), byte(n)}
	default:
		l = []byte{0x83, byte(n >> 16), byte(n >> 8), byte(n)}
	}
	return append(append([]byte{tag}, l...), body...)
}

func seq(parts ...[]byte) []byte {
	var b []byte
	for _, p := range parts {
		b = append(b, p...)
	}
	return tlv(0x30, b)
}

func seqOf(es []asn1.RawValue) []byte {
	var parts [][]byte
	for _, e := range es {
		parts = append(parts, e.FullBytes)
	}
	return seq(parts...)
}

func mustMarshal(v any) []byte {
	b, err := asn1.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// sign signs tbs with key under the algorithm Go names alg.
func sign(key crypto.Signer, alg x509.SignatureAlgorithm, tbs []byte) []byte {
	var hf crypto.Hash
	switch alg {
	case x509.SHA256WithRSA, x509.ECDSAWithSHA256, x509.SHA256WithRSAPSS:
		hf = crypto.SHA256
	case x509.SHA384WithRSA, x509.ECDSAWithSHA384, x509.SHA384WithRSAPSS:
		hf = crypto.SHA384
	case x509.SHA512WithRSA, x509.ECDSAWithSHA512, x509.SHA512WithRSAPSS:
		hf = crypto.SHA512
	case x509.PureEd25519:
		s, err := key.Sign(rand.Reader, tbs, crypto.Hash(0))
		if err != nil {
			panic(err)
		}
		return s
	default:
		panic(fmt.Sprint("sign: ", alg))
	}
	var d []byte
	switch hf {
	case crypto.SHA256:
		s := sha256.Sum256(tbs)
		d = s[:]
	case crypto.SHA384:
		s := sha512.Sum384(tbs)
		d = s[:]
	default:
		s := sha512.Sum512(tbs)
		d = s[:]
	}
	var opts crypto.SignerOpts = hf
	if alg == x509.SHA256WithRSAPSS || alg == x509.SHA384WithRSAPSS || alg == x509.SHA512WithRSAPSS {
		opts = &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: hf}
	}
	s, err := key.Sign(rand.Reader, d, opts)
	if err != nil {
		panic(err)
	}
	return s
}

// resign rebuilds a signed structure (certificate, CSR, CRL) from its DER
// with the TBS elements edited by f, signed again with key.
func resign(der []byte, alg x509.SignatureAlgorithm, key crypto.Signer, f func([]asn1.RawValue) []asn1.RawValue) []byte {
	outer := elems(der)
	tbs := seqOf(f(elems(outer[0].FullBytes)))
	sig := sign(key, alg, tbs)
	return seq(tbs, outer[1].FullBytes, mustMarshal(asn1.BitString{Bytes: sig, BitLength: 8 * len(sig)}))
}

func pubOf(k crypto.Signer) any { return k.Public() }

var _ = ecdsa.PublicKey{}
var _ = ed25519.PublicKey{}
