// Command tlsgotests writes std/tls's Go-reference corpus, the exported
// tables of crypto/tls (go1.26.11) whose answers std/tls's API can state
// (task #1636):
//
//   - the cipher suites of tls.CipherSuites and tls.InsecureCipherSuites
//     (id, name, supported versions, insecure) and tls.CipherSuiteName,
//     tls.VersionName and tls.CurveID.String for their ids and for ids Go
//     does not know (TestCipherSuites);
//   - ClientHelloInfo.SupportsCertificate over Go's own table of client
//     hellos and its RSA, P-256 and Ed25519 test certificates
//     (TestClientHelloInfo_SupportsCertificate): each case's answer is
//     Go's, ok or the error text.
//
// The corpus (internal/stdtest/testdata/corpus/tlsgotests) asks std/tls the
// same questions.
//
// Skipped, with reasons:
//
//	the rows of TestClientHelloInfo_SupportsCertificate that set a Config
//	  on the ClientHelloInfo: std/tls's ClientHelloInfo carries no config
//	  (its doc: Go's default settings)
//	the row that passes a certificate with SupportedSignatureAlgorithms:
//	  std/tls's TlsCert holds no per-certificate override of them
//	the TestHandshakeClient* and TestHandshakeServer* families: they
//	  replay Go's recorded handshake transcripts (testdata/Transcript,
//	  the internal handshake test harness), which std/tls cannot consume;
//	  scripts/tlsinterop covers the live-handshake cases (ALPN, SNI,
//	  verification, ClientAuth) as std/tls_test.xo tables
//	Config.Clone (TestCloneFuncFields, TestCloneNonFuncFields,
//	  TestCloneNilConfig): std/tls's configs are immutable value structs,
//	  with no Clone
//	TestX509KeyPairPopulateCertificate and
//	  TestBuildNameToCertificate_doesntModifyCertificates: std/tls's
//	  TlsCert is opaque and its configs have no NameToCertificate
//
//	go run ./scripts/tlsgotests          # print the file
//	go run ./scripts/tlsgotests -write   # write it
package main

import (
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	write := flag.Bool("write", false, "write the corpus test file (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	certs, err := loadCerts()
	check(err)
	out := render(certs)
	if *write {
		dir := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "tlsgotests")
		check(os.MkdirAll(dir, 0o755))
		p := filepath.Join(dir, "tlsgotests_test.xo")
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "tlsgotests: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(out)
}

// certData is one of Go's test certificates with its key.
type certData struct {
	name, certPEM, keyPEM string
	goCert                tls.Certificate
}

// loadCerts reads the DER constants of crypto/tls's handshake_test.go and
// builds the three certificates TestClientHelloInfo_SupportsCertificate
// uses.
func loadCerts() ([]certData, error) {
	goroot, err := goroot()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(goroot, "src", "crypto", "tls", "handshake_test.go"))
	if err != nil {
		return nil, err
	}
	der := hexVars(string(b))
	get := func(name string) ([]byte, error) {
		h, ok := der[name]
		if !ok {
			return nil, fmt.Errorf("crypto/tls's handshake_test.go has no %s", name)
		}
		return h, nil
	}
	var out []certData
	rsaCert, err := get("testRSACertificate")
	if err != nil {
		return nil, err
	}
	rsaKey, err := get("testRSAPrivateKey")
	if err != nil {
		return nil, err
	}
	k1, err := x509.ParsePKCS1PrivateKey(rsaKey)
	if err != nil {
		return nil, err
	}
	out = append(out, certData{
		name:    "rsa",
		certPEM: pemStr("CERTIFICATE", rsaCert),
		keyPEM:  pemStr("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(k1)),
		goCert:  tls.Certificate{Certificate: [][]byte{rsaCert}, PrivateKey: k1},
	})
	p256Cert, err := get("testP256Certificate")
	if err != nil {
		return nil, err
	}
	p256Key, err := get("testP256PrivateKey")
	if err != nil {
		return nil, err
	}
	k2, err := x509.ParseECPrivateKey(p256Key)
	if err != nil {
		return nil, err
	}
	ecDER, err := x509.MarshalECPrivateKey(k2)
	if err != nil {
		return nil, err
	}
	out = append(out, certData{
		name:    "p256",
		certPEM: pemStr("CERTIFICATE", p256Cert),
		keyPEM:  pemStr("EC PRIVATE KEY", ecDER),
		goCert:  tls.Certificate{Certificate: [][]byte{p256Cert}, PrivateKey: k2},
	})
	edCert, err := get("testEd25519Certificate")
	if err != nil {
		return nil, err
	}
	edKey, err := get("testEd25519PrivateKey")
	if err != nil {
		return nil, err
	}
	k3 := ed25519.PrivateKey(edKey)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(k3)
	if err != nil {
		return nil, err
	}
	out = append(out, certData{
		name:    "ed25519",
		certPEM: pemStr("CERTIFICATE", edCert),
		keyPEM:  pemStr("PRIVATE KEY", pkcs8),
		goCert:  tls.Certificate{Certificate: [][]byte{edCert}, PrivateKey: k3},
	})
	return out, nil
}

// hexVars is each `var NAME[, _] = ...fromHex("HEX")` in a Go test file.
func hexVars(src string) map[string][]byte {
	re := regexp.MustCompile(`(?m)^var (\w+)(?:, _)? = .*?fromHex\("([0-9a-fA-F]+)"\)`)
	out := map[string][]byte{}
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		b, err := hex.DecodeString(m[2])
		if err == nil {
			out[m[1]] = b
		}
	}
	return out
}

// pemStr is the PEM encoding of b as a Str body (without quotes).
func pemStr(typ string, b []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b}))
}

// chi is one row of TestClientHelloInfo_SupportsCertificate that std/tls
// can state (no Config, no per-certificate signature overrides).
type chi struct {
	cert    string
	name    string
	suites  []uint16
	curves  []tls.CurveID
	points  []uint8
	sigs    []tls.SignatureScheme
	vers    []uint16
	wantErr string // the Go test's expected error substring, "" for ok
}

// rows mirrors Go's table minus the rows the corpus records as skipped.
// The want is checked by the generator against the answer Go gives, so a
// stale copy of the table fails here rather than in the corpus.
var rows = []chi{
	{cert: "rsa", name: "example.golang", sigs: []tls.SignatureScheme{tls.PSSWithSHA256}, vers: []uint16{tls.VersionTLS13}},
	{cert: "p256", sigs: []tls.SignatureScheme{tls.PSSWithSHA256, tls.ECDSAWithP256AndSHA256}, vers: []uint16{tls.VersionTLS13, tls.VersionTLS12}},
	{cert: "rsa", name: "example.com", sigs: []tls.SignatureScheme{tls.PSSWithSHA256}, vers: []uint16{tls.VersionTLS13}, wantErr: "not valid for requested server name"},
	{cert: "p256", sigs: []tls.SignatureScheme{tls.ECDSAWithP384AndSHA384}, vers: []uint16{tls.VersionTLS13}, wantErr: "signature algorithms"},
	{cert: "rsa", suites: []uint16{tls.TLS_RSA_WITH_AES_128_GCM_SHA256}, sigs: []tls.SignatureScheme{tls.PKCS1WithSHA1}, vers: []uint16{tls.VersionTLS13, tls.VersionTLS12}, wantErr: "signature algorithms"},
	{cert: "p256", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256}, vers: []uint16{tls.VersionTLS12}},
	{cert: "p256", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.ECDSAWithP384AndSHA384}, vers: []uint16{tls.VersionTLS12}},
	{cert: "p256", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{0}, vers: []uint16{tls.VersionTLS12}},
	{cert: "p256", suites: []uint16{tls.TLS_RSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256}, vers: []uint16{tls.VersionTLS12}, wantErr: "cipher suite"},
	{cert: "p256", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP384}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256}, vers: []uint16{tls.VersionTLS12}, wantErr: "certificate curve"},
	{cert: "p256", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{1}, sigs: []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256}, vers: []uint16{tls.VersionTLS12}, wantErr: "only incompatible point formats"},
	{cert: "p256", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.PSSWithSHA256}, vers: []uint16{tls.VersionTLS12}, wantErr: "signature algorithms"},
	{cert: "ed25519", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{tls.CurveP256}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.Ed25519}, vers: []uint16{tls.VersionTLS12}},
	{cert: "ed25519", suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}, curves: []tls.CurveID{}, points: []uint8{0}, sigs: []tls.SignatureScheme{tls.Ed25519}, vers: []uint16{tls.VersionTLS12}, wantErr: "doesn't support ECDHE"},
}

// render is the generated corpus file.
func render(certs []certData) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/tlsgotests from crypto/tls's own test tables (BSD),\n")
	b.WriteString("// asked of Go 1.26.11 through its exported API. Each block cites the Go test\n")
	b.WriteString("// it ports (the // go: citation scripts/gotestparity counts). Skipped, with\n")
	b.WriteString("// reasons:\n")
	b.WriteString("//   the SupportsCertificate rows that set a Config on the ClientHelloInfo:\n")
	b.WriteString("//     std/tls's ClientHelloInfo carries no config (its doc: Go's defaults)\n")
	b.WriteString("//   the row whose certificate sets SupportedSignatureAlgorithms: std/tls's\n")
	b.WriteString("//     TlsCert holds no per-certificate override\n")
	b.WriteString("//   the TestHandshakeClient* and TestHandshakeServer* families and\n")
	b.WriteString("//     TestClientAuth: Go's recorded handshake transcripts, which std/tls\n")
	b.WriteString("//     cannot consume (its interop evidence covers live handshakes)\n")
	b.WriteString("//   Config.Clone tests: std/tls's configs are immutable value structs\n")
	b.WriteString("//   TestX509KeyPairPopulateCertificate, TestBuildNameToCertificate_doesntModifyCertificates:\n")
	b.WriteString("//     TlsCert is opaque and configs have no NameToCertificate\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/tlsgotests -write\n")
	b.WriteString("\nuse std/tls\n\n")

	// Cipher suites and names.
	b.WriteString("/// go: TestCipherSuites\n")
	b.WriteString("/// (id, name, supported versions) of tls.CipherSuites, in Go's order\n")
	b.WriteString("const TLS_SUITES: List[(Int, Str, List[Int])] = [\n")
	for _, c := range tls.CipherSuites() {
		fmt.Fprintf(&b, "\t(%d, %s, %s),\n", c.ID, xoStr(c.Name), xoInts(c.SupportedVersions))
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (id, name, supported versions) of tls.InsecureCipherSuites\n")
	b.WriteString("const TLS_INSECURE: List[(Int, Str, List[Int])] = [\n")
	for _, c := range tls.InsecureCipherSuites() {
		fmt.Fprintf(&b, "\t(%d, %s, %s),\n", c.ID, xoStr(c.Name), xoInts(c.SupportedVersions))
	}
	b.WriteString("]\n\n")

	ids := map[uint16]bool{}
	var names [][2]any
	for _, c := range append(tls.CipherSuites(), tls.InsecureCipherSuites()...) {
		if !ids[c.ID] {
			ids[c.ID] = true
			names = append(names, [2]any{c.ID, tls.CipherSuiteName(c.ID)})
		}
	}
	for _, id := range []uint16{0x0000, 0x0abc, 0xffff} {
		names = append(names, [2]any{id, tls.CipherSuiteName(id)})
	}
	b.WriteString("/// (id, name) of tls.CipherSuiteName: Go's suites and ids it does not name\n")
	b.WriteString("const TLS_SUITE_NAMES: List[(Int, Str)] = [\n")
	for _, r := range names {
		fmt.Fprintf(&b, "\t(%d, %s),\n", r[0], xoStr(r[1].(string)))
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (id, name) of tls.VersionName: Go's versions and ids it does not name\n")
	b.WriteString("const TLS_VERSION_NAMES: List[(Int, Str)] = [\n")
	for _, id := range []uint16{0x0300, tls.VersionTLS10, tls.VersionTLS11, tls.VersionTLS12, tls.VersionTLS13, 0x0305, 0x1234} {
		fmt.Fprintf(&b, "\t(%d, %s),\n", id, xoStr(tls.VersionName(id)))
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (id, name) of CurveID.String: Go's curves and ids it does not name\n")
	b.WriteString("const TLS_CURVE_NAMES: List[(Int, Str)] = [\n")
	for _, id := range []tls.CurveID{tls.CurveP256, tls.CurveP384, tls.CurveP521, tls.X25519, tls.X25519MLKEM768, 0x1234} {
		fmt.Fprintf(&b, "\t(%d, %s),\n", id, xoStr(id.String()))
	}
	b.WriteString("]\n\n")

	// Certificates.
	b.WriteString("/// (name, certificate PEM, key PEM): Go's test certificates\n")
	b.WriteString("const TLS_CERTS: List[(Str, Str, Str)] = [\n")
	for _, c := range certs {
		fmt.Fprintf(&b, "\t(%s, %s, %s),\n", xoStr(c.name), xoPEM(c.certPEM), xoPEM(c.keyPEM))
	}
	b.WriteString("]\n\n")

	// ClientHelloInfo cases.
	b.WriteString("/// go: TestClientHelloInfo_SupportsCertificate\n")
	b.WriteString("/// One row of Go's table: the certificate, the client hello's fields, and\n")
	b.WriteString("/// Go's answer, \"ok\" or its error text.\n")
	b.WriteString("struct TlsChiCase {\n")
	b.WriteString("\tcert: Str\n\tserver_name: Str\n\tcipher_suites: List[Int]\n\tcurves: List[Int]\n\tpoints: List[Int]\n")
	b.WriteString("\tsigs: List[Int]\n\tversions: List[Int]\n\twant: Str\n}\n\n")
	b.WriteString("const TLS_CHI: List[TlsChiCase] = [\n")
	for i, r := range rows {
		var c tls.Certificate
		for _, cd := range certs {
			if cd.name == r.cert {
				c = cd.goCert
			}
		}
		got := "ok"
		err := r.SupportsCertificate(&c)
		if err != nil {
			got = err.Error()
			if r.wantErr == "" || !strings.Contains(got, r.wantErr) {
				fmt.Fprintf(os.Stderr, "tlsgotests: row %d: Go answers %q, the test expects %q\n", i, got, r.wantErr)
				os.Exit(1)
			}
		} else if r.wantErr != "" {
			fmt.Fprintf(os.Stderr, "tlsgotests: row %d: Go succeeds, the test expects an error %q\n", i, r.wantErr)
			os.Exit(1)
		}
		fmt.Fprintf(&b, "\tTlsChiCase{cert: %s, server_name: %s, cipher_suites: %s, curves: %s, points: %s, sigs: %s, versions: %s, want: %s},\n",
			xoStr(r.cert), xoStr(r.name), xoInts(r.suites), xoCurves(r.curves), xoPoints(r.points), xoSigs(r.sigs), xoInts(r.vers), xoStr(got))
	}
	b.WriteString("]\n\n")

	// Tests.
	b.WriteString(`fn tls_cert(name: Str) -> tls.TlsCert {
	for (n, cp, kp) in TLS_CERTS {
		if n == name {
			match tls.cert(cp.bytes(), kp.bytes()) {
				Ok(c) => return c
				Err(e) => fault("certificate ${name}: ${e}")
			}
		}
	}
	fault("no certificate ${name}")
}

fn tls_versions_text(v: List[Int]) -> Str {
	var out: List[Str] = []
	for x in v {
		out.push("${x}")
	}
	"[" + out.join(", ") + "]"
}

test "the cipher suite, version and curve names answer as go's (task #1636)" {
	for (id, name) in TLS_SUITE_NAMES {
		expect(tls.cipher_suite_name(id)) == name
	}
	for (id, name) in TLS_VERSION_NAMES {
		expect(tls.version_name(id)) == name
	}
	for (id, name) in TLS_CURVE_NAMES {
		expect(tls.curve_name(id)) == name
	}
	// std's implemented suites are Go's rows, in id order
	var last = -1
	for s in tls.cipher_suites() {
		expect(s.id > last) == true
		last = s.id
		let row = TLS_SUITES.find(fn(r: (Int, Str, List[Int])) -> Bool { r.0 == s.id }).or_fault("suite ${s.id} in Go's list")
		expect(s.name) == row.1
		expect(s.supported_versions) == row.2
		expect(s.insecure) == false
	}
	var last_i = -1
	for s in tls.insecure_cipher_suites() {
		expect(s.id > last_i) == true
		last_i = s.id
		let row = TLS_INSECURE.find(fn(r: (Int, Str, List[Int])) -> Bool { r.0 == s.id }).or_fault("suite ${s.id} in Go's insecure list")
		expect(s.name) == row.1
		expect(s.supported_versions) == row.2
		expect(s.insecure) == true
	}
}

test "ClientHelloInfo.supports_certificate answers as Go's SupportsCertificate (task #1636)" {
	for c in TLS_CHI {
		let crt = tls_cert(c.cert)
		let chi = tls.ClientHelloInfo{cipher_suites: c.cipher_suites, server_name: c.server_name, supported_curves: c.curves, supported_points: c.points, signature_schemes: c.sigs, supported_protos: [], supported_versions: c.versions, extensions: [], local_addr: "", remote_addr: ""}
		match chi.supports_certificate(crt) {
			Ok(_) => expect(c.want) == "ok"
			Err(e) => expect(e.display()) == c.want
		}
	}
}
`)
	return b.String()
}

func (r chi) SupportsCertificate(c *tls.Certificate) error {
	return (&tls.ClientHelloInfo{
		CipherSuites:      r.suites,
		ServerName:        r.name,
		SupportedCurves:   r.curves,
		SupportedPoints:   r.points,
		SignatureSchemes:  r.sigs,
		SupportedVersions: r.vers,
	}).SupportsCertificate(c)
}

func xoInts[T ~uint16 | ~uint8](vs []T) string {
	var out []string
	for _, v := range vs {
		out = append(out, strconv.Itoa(int(v)))
	}
	return "[" + strings.Join(out, ", ") + "]"
}

func xoCurves(vs []tls.CurveID) string { return xoInts(vs) }
func xoPoints(vs []uint8) string       { return xoInts(vs) }
func xoSigs(vs []tls.SignatureScheme) string {
	var out []string
	for _, v := range vs {
		out = append(out, strconv.Itoa(int(v)))
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// xoPEM is s as an Xo string literal with newlines escaped.
func xoPEM(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '"':
			b.WriteString("\\\"")
		case '\\':
			b.WriteString("\\\\")
		case '$':
			b.WriteString("\\$")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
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

// goroot is the Go toolchain's root, whose crypto/tls tests hold the
// tables.
func goroot() (string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOROOT: %v", err)
	}
	return strings.TrimSpace(string(out)), nil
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
		fmt.Fprintln(os.Stderr, "tlsgotests:", err)
		os.Exit(1)
	}
}
