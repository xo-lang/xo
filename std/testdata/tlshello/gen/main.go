// Command gen writes want.txt: Go's crypto/tls ClientHello for each client
// configuration std/tls_test.xo builds the same way (task #1399), with the
// random parts masked so the bytes compare as text.
//
// Run from std/testdata/tlshello: go run ./gen > want.txt
//
// One row per case:
//
//	CASE ver=VVVV sid=N suites=S,S,... comp=CC exts=T[:HEX],T[:HEX],...
//
// sid is the session ID's length; each extension is its type in decimal,
// with its body in hex unless it is masked: key_share (51) prints
// GROUP/LEN per share, pre_shared_key and ECH are not used here.
package main

import (
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
)

type tcase struct {
	name string
	cfg  *tls.Config
}

func main() {
	cases := []tcase{
		{"default", &tls.Config{ServerName: "example.com"}},
		{"ip_host", &tls.Config{ServerName: "127.0.0.1"}},
		{"alpn", &tls.Config{ServerName: "example.com", NextProtos: []string{"h2", "http/1.1"}}},
		{"min13", &tls.Config{ServerName: "example.com", MinVersion: tls.VersionTLS13}},
		{"min13_alpn", &tls.Config{ServerName: "example.com", MinVersion: tls.VersionTLS13, NextProtos: []string{"h2"}}},
		{"max12", &tls.Config{ServerName: "example.com", MaxVersion: tls.VersionTLS12}},
		{"no_tickets", &tls.Config{ServerName: "example.com", SessionTicketsDisabled: true}},
		{"min13_no_tickets", &tls.Config{ServerName: "example.com", MinVersion: tls.VersionTLS13, SessionTicketsDisabled: true}},
		{"curves_x25519", &tls.Config{ServerName: "example.com", CurvePreferences: []tls.CurveID{tls.X25519}}},
		{"curves_p256_x25519", &tls.Config{ServerName: "example.com", CurvePreferences: []tls.CurveID{tls.CurveP256, tls.X25519}}},
		{"suites", &tls.Config{ServerName: "example.com", CipherSuites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256}}},
		{"trailing_dot", &tls.Config{ServerName: "example.com."}},
		{"cache", &tls.Config{ServerName: "example.com", ClientSessionCache: tls.NewLRUClientSessionCache(4)}},
		{"min13_cache", &tls.Config{ServerName: "example.com", MinVersion: tls.VersionTLS13, ClientSessionCache: tls.NewLRUClientSessionCache(4)}},
		{"max12_cache", &tls.Config{ServerName: "example.com", MaxVersion: tls.VersionTLS12, ClientSessionCache: tls.NewLRUClientSessionCache(4)}},
		{"cache_no_tickets", &tls.Config{ServerName: "example.com", ClientSessionCache: tls.NewLRUClientSessionCache(4), SessionTicketsDisabled: true}},
	}
	for _, c := range cases {
		fmt.Printf("%s %s\n", c.name, hello(c.cfg))
	}
}

// hello runs a client over a pipe and returns its ClientHello as a row.
func hello(cfg *tls.Config) string {
	a, b := net.Pipe()
	go func() {
		tls.Client(a, cfg).Handshake()
		a.Close()
	}()
	hdr := make([]byte, 5)
	if _, err := readFull(b, hdr); err != nil {
		panic(err)
	}
	n := int(binary.BigEndian.Uint16(hdr[3:5]))
	body := make([]byte, n)
	if _, err := readFull(b, body); err != nil {
		panic(err)
	}
	b.Close()
	return row(body)
}

func readFull(c net.Conn, p []byte) (int, error) {
	got := 0
	for got < len(p) {
		k, err := c.Read(p[got:])
		got += k
		if err != nil {
			return got, err
		}
	}
	return got, nil
}

// row formats a ClientHello handshake message (type, length, body).
func row(m []byte) string {
	p := m[4:]
	ver := hex.EncodeToString(p[0:2])
	p = p[2+32:]
	sl := int(p[0])
	p = p[1+sl:]
	cl := int(binary.BigEndian.Uint16(p))
	var suites []string
	for i := 0; i < cl; i += 2 {
		suites = append(suites, hex.EncodeToString(p[2+i:4+i]))
	}
	p = p[2+cl:]
	compl := int(p[0])
	comp := hex.EncodeToString(p[1 : 1+compl])
	p = p[1+compl:]
	el := int(binary.BigEndian.Uint16(p))
	p = p[2 : 2+el]
	var exts []string
	for len(p) > 0 {
		t := int(binary.BigEndian.Uint16(p))
		l := int(binary.BigEndian.Uint16(p[2:]))
		d := p[4 : 4+l]
		p = p[4+l:]
		switch t {
		case 51:
			var ks []string
			q := d[2:]
			for len(q) > 0 {
				g := binary.BigEndian.Uint16(q)
				kl := int(binary.BigEndian.Uint16(q[2:]))
				ks = append(ks, fmt.Sprintf("%d/%d", g, kl))
				q = q[4+kl:]
			}
			exts = append(exts, fmt.Sprintf("%d:%s", t, strings.Join(ks, "+")))
		default:
			if l == 0 {
				exts = append(exts, fmt.Sprint(t))
			} else {
				exts = append(exts, fmt.Sprintf("%d:%s", t, hex.EncodeToString(d)))
			}
		}
	}
	return fmt.Sprintf("ver=%s sid=%d suites=%s comp=%s exts=%s", ver, sl, strings.Join(suites, ","), comp, strings.Join(exts, ","))
}
