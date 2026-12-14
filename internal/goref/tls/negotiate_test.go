// Task #2209: the negotiate op answers std/tls's inline negotiation
// tables. These are the rows of std/tls_test.xo's TLS_ALPN, TLS_SUITE,
// TLS_CURVE and TLS_SNI against Go's crypto/tls, so a change in Go's
// selection behavior shows up here.
package main

import "testing"

func TestNegotiate(t *testing.T) {
	cases := []struct{ spec, want string }{
		{"alpn - -", "ok "},
		{"alpn h2 -", "ok "},
		{"alpn - h2", "ok "},
		{"alpn h2 h2", "ok h2"},
		{"alpn h2 http/1.1", "ok "},
		{"alpn h2,http/1.1 http/1.1", "ok http/1.1"},
		{"alpn http/1.1,h2 h2,http/1.1", "ok http/1.1"},
		{"alpn h2 h2,x", "ok h2"},
		{"alpn h2,http/1.1 x,http/1.1", "ok http/1.1"},

		{"suite 49161 771", "ok TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA"},
		{"suite 49162 771", "ok TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA"},
		{"suite 49195 771", "ok TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256"},
		{"suite 49196 771", "ok TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384"},
		{"suite 52393 771", "ok TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256"},

		{"curve 29 29", "ok X25519"},
		{"curve 23 23", "ok CurveP256"},
		{"curve 29,23 23,29", "ok X25519"},
		{"curve 23 29", "err remote error: tls: handshake failure"},
		{"curve 29 23", "err remote error: tls: handshake failure"},

		{"sni alt.example", "ok alt.example"},
		{"sni localhost", "ok localhost"},
	}
	for _, c := range cases {
		if got := negotiate(c.spec); got != c.want {
			t.Errorf("negotiate(%q) = %q, want %q", c.spec, got, c.want)
		}
	}
}
