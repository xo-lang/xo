// Command tlsinterop writes the live-handshake tables of std/tls's Go
// reference (task #1636): Go 1.26.11 crypto/tls's answers for the ALPN,
// SNI and certificate-verification cases Go's handshake tests cover with
// its internal harness. Each case runs a real Go server and client over
// net.Pipe here; the answer is what Go's client sees: "ok <value>" or
// "err <text>". std/tls_test.xo runs the same cases over a loopback
// socket and compares.
//
// The block between the markers in std/tls_test.xo is replaced; the tests
// that read the tables are written by hand beside it.
//
//	go run ./scripts/tlsinterop          # print the block
//	go run ./scripts/tlsinterop -write   # replace it in std/tls_test.xo
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"flag"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	write := flag.Bool("write", false, "write the block into std/tls_test.xo")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	out := render()
	if *write {
		p := filepath.Join(root, "std", "tls_test.xo")
		src, err := os.ReadFile(p)
		check(err)
		s2 := replaceBlock(string(src), out)
		check(os.WriteFile(p, []byte(s2), 0o644))
		fmt.Fprintf(os.Stderr, "tlsinterop: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(out)
}

// begin and end mark the generated block.
const (
	begin = "// BEGIN GENERATED scripts/tlsinterop: Go's crypto/tls answers to live handshakes"
	end   = "// END GENERATED scripts/tlsinterop"
)

func replaceBlock(src, out string) string {
	i := strings.Index(src, begin)
	j := strings.Index(src, end)
	if i < 0 || j < i {
		return src + "\n" + begin + "\n" + out + end + "\n"
	}
	return src[:i] + begin + "\n" + out + end + src[j+len(end):]
}

// certs builds the certificates the cases use.
func certs() (localhost, alt, both tls.Certificate, pool *x509.CertPool, err error) {
	mk := func(names ...string) (tls.Certificate, error) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return tls.Certificate{}, err
		}
		now := time.Now()
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(1),
			Subject:      pkix.Name{CommonName: names[0]},
			DNSNames:     names,
			NotBefore:    now.Add(-time.Hour),
			NotAfter:     now.Add(24 * time.Hour),
			KeyUsage:     x509.KeyUsageDigitalSignature,
			ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
		if err != nil {
			return tls.Certificate{}, err
		}
		return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
	}
	if localhost, err = mk("localhost"); err != nil {
		return
	}
	if alt, err = mk("alt.example"); err != nil {
		return
	}
	if both, err = mk("localhost", "alt.example"); err != nil {
		return
	}
	pool = x509.NewCertPool()
	for _, c := range [][]byte{localhost.Certificate[0], alt.Certificate[0], both.Certificate[0]} {
		crt, err := x509.ParseCertificate(c)
		if err != nil {
			return localhost, alt, both, nil, err
		}
		pool.AddCert(crt)
	}
	return
}

// issueCA and issueLeaf build a self-signed CA and a leaf it signs.
func issueCA(name string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	crt, err := x509.ParseCertificate(der)
	return crt, key, err
}

func issueLeaf(ca *x509.Certificate, caKey *ecdsa.PrivateKey, name string, eku x509.ExtKeyUsage) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: name},
		DNSNames:     []string{name},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{eku},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// run performs one handshake over net.Pipe and is what Go's client sees
// after it: "ok <neg>", "ok <CN>" or "err <text>".
func run(server, client *tls.Config, kind string) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	check(err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		raw, err := l.Accept()
		if err != nil {
			return
		}
		sc := tls.Server(raw, server)
		sc.Handshake()
		// keep the connection open so a rejected client certificate's
		// alert reaches the client before the close
		time.Sleep(300 * time.Millisecond)
		sc.Close()
	}()
	raw, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		l.Close()
		<-done
		return "err " + err.Error()
	}
	cli := client.Clone()
	if cli.ServerName == "" {
		host, _, _ := net.SplitHostPort(l.Addr().String())
		cli.ServerName = host
	}
	cc := tls.Client(raw, cli)
	err = cc.Handshake()
	var st tls.ConnectionState
	if err == nil {
		st = cc.ConnectionState()
	}
	if err == nil && kind == "plain" {
		// TLS 1.3 reports a rejected client certificate after the
		// client's handshake returns: read for a moment.
		raw.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		var one [1]byte
		_, rerr := cc.Read(one[:])
		raw.SetReadDeadline(time.Time{})
		if rerr != nil {
			if ne, ok := rerr.(net.Error); ok && ne.Timeout() {
				err = nil
			} else {
				err = rerr
			}
		}
	}
	cc.Close()
	l.Close()
	<-done
	if err != nil {
		return "err " + err.Error()
	}
	switch kind {
	case "alpn":
		return "ok " + st.NegotiatedProtocol
	case "suite":
		return "ok " + tls.CipherSuiteName(st.CipherSuite)
	case "curve":
		return "ok " + st.CurveID.String()
	case "cert":
		if len(st.PeerCertificates) == 0 {
			return "ok "
		}
		c := st.PeerCertificates[0]
		if len(c.DNSNames) > 0 {
			return "ok " + c.DNSNames[0]
		}
		return "ok " + c.Subject.CommonName
	}
	return "ok"
}

func render() string {
	var b strings.Builder
	localhost, alt, both, pool, err := certs()
	check(err)

	b.WriteString("/// go: TestHandshakeServerALPN\n")
	b.WriteString("/// go: TestHandshakeClientALPNMatch\n")
	b.WriteString("/// go: TestHandshakeServerALPNFallback\n")
	b.WriteString("/// go: TestHandshakeServerALPNNotConfigured\n")
	b.WriteString("/// go: TestHandshakeServerALPNNoMatch\n")
	b.WriteString("/// (the server's protocols, the client's protocols, Go's answer: \"ok <negotiated>\" or \"err <text>\")\n")
	b.WriteString("const TLS_ALPN: List[(List[Str], List[Str], Str)] = [\n")
	alpn := []struct {
		srv, cli []string
	}{
		{nil, nil},
		{[]string{"h2"}, nil},
		{nil, []string{"h2"}},
		{[]string{"h2"}, []string{"h2"}},
		{[]string{"h2"}, []string{"http/1.1"}},
		{[]string{"h2", "http/1.1"}, []string{"http/1.1"}},
		{[]string{"http/1.1", "h2"}, []string{"h2", "http/1.1"}},
		{[]string{"h2"}, []string{"h2", "x"}},
		{[]string{"h2", "http/1.1"}, []string{"x", "http/1.1"}},
	}
	for _, c := range alpn {
		srv := &tls.Config{Certificates: []tls.Certificate{localhost}, NextProtos: c.srv}
		cli := &tls.Config{RootCAs: pool, ServerName: "localhost", NextProtos: c.cli}
		got := run(srv, cli, "alpn")
		fmt.Fprintf(&b, "\t(%s, %s, %s),\n", xoStrs(c.srv), xoStrs(c.cli), xoStr(got))
	}
	b.WriteString("]\n\n")

	b.WriteString("/// go: TestHandshakeServerSNI\n")
	b.WriteString("/// go: TestHandshakeServerSNIGetCertificate\n")
	b.WriteString("/// (the client's server name, Go's answer: \"ok <served CN>\" or \"err <text>\");\n")
	b.WriteString("/// the server answers alt.example with that certificate, else localhost's\n")
	b.WriteString("const TLS_SNI: List[(Str, Str)] = [\n")
	getCert := func(chi *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if chi.ServerName == "alt.example" {
			return &alt, nil
		}
		return &localhost, nil
	}
	for _, name := range []string{"alt.example", "localhost"} {
		srv := &tls.Config{Certificates: []tls.Certificate{alt}, GetCertificate: getCert}
		cli := &tls.Config{RootCAs: pool, ServerName: name}
		got := run(srv, cli, "cert")
		fmt.Fprintf(&b, "\t(%s, %s),\n", xoStr(name), xoStr(got))
	}
	b.WriteString("]\n\n")

	b.WriteString("/// go: TestVerifyHostname\n")
	b.WriteString("/// (the client's server name, Go's answer: \"ok <CN>\" or \"err <text>\");\n")
	b.WriteString("/// the server presents one certificate valid for localhost and alt.example\n")
	b.WriteString("const TLS_VERIFY: List[(Str, Str)] = [\n")
	for _, name := range []string{"localhost", "alt.example", "wrong.example", ""} {
		srv := &tls.Config{Certificates: []tls.Certificate{both}}
		cli := &tls.Config{RootCAs: pool, ServerName: name}
		got := run(srv, cli, "cert")
		fmt.Fprintf(&b, "\t(%s, %s),\n", xoStr(name), xoStr(got))
	}
	b.WriteString("]\n\n")

	// The TLS 1.2 suites std implements for an ECDSA certificate: Go's
	// answer is the suite it negotiated, or its error.
	b.WriteString("/// go: TestHandshakeClientECDHEECDSAAES\n")
	b.WriteString("/// go: TestHandshakeClientECDHEECDSAAESGCM\n")
	b.WriteString("/// go: TestHandshakeClientECDHEECDSAChaCha20\n")
	b.WriteString("/// go: TestHandshakeClientECDHEECDSAAES128CBCSHA256\n")
	b.WriteString("/// go: TestHandshakeServerECDHEECDSAAES\n")
	b.WriteString("/// (the offered TLS 1.2 suite, the version, Go's answer: \"ok <name>\" or \"err <text>\")\n")
	b.WriteString("const TLS_SUITE: List[(Int, Int, Str)] = [\n")
	for _, suite := range []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA,
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA,
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
	} {
		srv := &tls.Config{Certificates: []tls.Certificate{localhost}, MaxVersion: tls.VersionTLS12, CipherSuites: []uint16{suite}}
		cli := &tls.Config{RootCAs: pool, ServerName: "localhost", MaxVersion: tls.VersionTLS12, CipherSuites: []uint16{suite}}
		got := run(srv, cli, "suite")
		fmt.Fprintf(&b, "\t(%d, %d, %s),\n", suite, tls.VersionTLS12, xoStr(got))
	}
	b.WriteString("]\n\n")

	// The key exchange each side prefers: Go's CurveID wins from the
	// server's list, and a server that shares no curve with the client's
	// first offer asks for one (HelloRetryRequest).
	b.WriteString("/// go: TestHandshakeClientX25519\n")
	b.WriteString("/// go: TestHandshakeClientP256\n")
	b.WriteString("/// go: TestHandshakeServerX25519\n")
	b.WriteString("/// go: TestHandshakeServerP256\n")
	b.WriteString("/// go: TestHandshakeServerKeySharePreference\n")
	b.WriteString("/// go: TestHandshakeClientHelloRetryRequest\n")
	b.WriteString("/// go: TestHandshakeServerHelloRetryRequest\n")
	b.WriteString("/// (the server's curves, the client's curves, Go's answer: \"ok <curve>\" or \"err <text>\")\n")
	b.WriteString("const TLS_CURVE: List[(List[Int], List[Int], Str)] = [\n")
	curves := []struct {
		srv, cli []tls.CurveID
	}{
		{[]tls.CurveID{tls.X25519}, []tls.CurveID{tls.X25519}},
		{[]tls.CurveID{tls.CurveP256}, []tls.CurveID{tls.CurveP256}},
		{[]tls.CurveID{tls.X25519, tls.CurveP256}, []tls.CurveID{tls.CurveP256, tls.X25519}},
		{[]tls.CurveID{tls.CurveP256}, []tls.CurveID{tls.X25519}},
		{[]tls.CurveID{tls.X25519}, []tls.CurveID{tls.CurveP256}},
	}
	for _, c := range curves {
		srv := &tls.Config{Certificates: []tls.Certificate{localhost}, CurvePreferences: c.srv}
		cli := &tls.Config{RootCAs: pool, ServerName: "localhost", CurvePreferences: c.cli}
		got := run(srv, cli, "curve")
		fmt.Fprintf(&b, "\t(%s, %s, %s),\n", xoCurves(c.srv), xoCurves(c.cli), xoStr(got))
	}
	b.WriteString("]\n\n")

	// ClientAuth: Go's tls.ClientAuthType matrix over a CA it trusts.
	b.WriteString("/// go: TestClientAuth\n")
	b.WriteString("/// (Go's ClientAuthType number, version, the client certificate: \"none\",\n")
	b.WriteString("/// \"valid\" (signed by the server's client CA) or \"untrusted\", Go's answer)\n")
	b.WriteString("const TLS_CLIENT_AUTH: List[(Int, Int, Str, Str)] = [\n")
	ca, caKey, err := issueCA("tlsinterop CA")
	check(err)
	serverCert, err := issueLeaf(ca, caKey, "localhost", x509.ExtKeyUsageServerAuth)
	check(err)
	clientCert, err := issueLeaf(ca, caKey, "client.example", x509.ExtKeyUsageClientAuth)
	check(err)
	otherCA, otherKey, err := issueCA("tlsinterop other CA")
	check(err)
	untrustedCert, err := issueLeaf(otherCA, otherKey, "untrusted.example", x509.ExtKeyUsageClientAuth)
	check(err)
	caPool := x509.NewCertPool()
	caPool.AddCert(ca)
	for _, mode := range []tls.ClientAuthType{
		tls.NoClientCert, tls.RequestClientCert, tls.RequireAnyClientCert,
		tls.VerifyClientCertIfGiven, tls.RequireAndVerifyClientCert,
	} {
		for _, ver := range []uint16{tls.VersionTLS13, tls.VersionTLS12} {
			for _, which := range []string{"none", "valid", "untrusted"} {
				srv := &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientAuth: mode, ClientCAs: caPool, MaxVersion: ver}
				cli := &tls.Config{RootCAs: caPool, ServerName: "localhost", MaxVersion: ver}
				switch which {
				case "valid":
					cli.Certificates = []tls.Certificate{clientCert}
				case "untrusted":
					cli.Certificates = []tls.Certificate{untrustedCert}
				}
				got := run(srv, cli, "plain")
				fmt.Fprintf(&b, "\t(%d, %d, %s, %s),\n", int(mode), ver, xoStr(which), xoStr(got))
			}
		}
	}
	b.WriteString("]\n")
	return b.String()
}

// xoCurves is a List[Int] of Go's CurveID numbers.
func xoCurves(vs []tls.CurveID) string {
	var out []string
	for _, v := range vs {
		out = append(out, fmt.Sprintf("%d", int(v)))
	}
	return "[" + strings.Join(out, ", ") + "]"
}

func xoStrs(vs []string) string {
	var out []string
	for _, v := range vs {
		out = append(out, xoStr(v))
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "tlsinterop:", err)
		os.Exit(1)
	}
}
