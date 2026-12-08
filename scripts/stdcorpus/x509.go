package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	mbits "math/bits"
	"math/big"
	"math/rand"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The API this corpus covers, as std/x509.xo declares it: parse,
// parse_pem, every Certificate field, Name.display and attributes, and
// Certificate.verify (Go's crypto/x509 ParseCertificate, pkix.Name.String
// and Certificate.Verify).
//
// The inputs: every certificate of Go's crypto/x509/testdata and
// crypto/tls/testdata, every fifth of the NIST PKITS certificates
// (testdata/nist-pkits/certs), and the PEM constants of verify_test.go,
// each parsed by Go here and summarized field by field; truncated and
// bit-flipped copies of a few of them, with Go's error text or summary;
// and verify_test.go's verifyTests rows (those with roots: the others
// use the system's), with Go's chains (each certificate's subject) or
// its error text. Go's tests and testdata are Copyright 2009 The Go
// Authors, BSD-style license; the NIST PKITS certificates are a work of
// the US government.

type x509Row struct {
	der  []byte
	want string // Go's summary, or "error: " and Go's text
	why  string
}

// x509Summary is the line the corpus's summary function writes for a
// certificate: every Certificate field std/x509 has.
func x509Summary(c *x509.Certificate) string {
	var ips []string
	for _, ip := range c.IPAddresses {
		if a, ok := netip.AddrFromSlice(ip); ok {
			ips = append(ips, a.String())
		}
	}
	var uris []string
	for _, u := range c.URIs {
		uris = append(uris, u.String())
	}
	mpl := "none"
	if c.BasicConstraintsValid && (c.MaxPathLen > 0 || c.MaxPathLenZero) {
		mpl = strconv.Itoa(c.MaxPathLen)
	}
	var ku []string
	for i := 0; i < 9; i++ {
		if c.KeyUsage&(1<<i) != 0 {
			ku = append(ku, strconv.Itoa(i))
		}
	}
	var eku []string
	for _, e := range c.Extensions {
		if e.Id.Equal(asn1.ObjectIdentifier{2, 5, 29, 37}) {
			var oids []asn1.ObjectIdentifier
			if _, err := asn1.Unmarshal(e.Value, &oids); err == nil {
				for _, o := range oids {
					eku = append(eku, o.String())
				}
			}
		}
	}
	var exts []string
	for _, e := range c.Extensions {
		exts = append(exts, fmt.Sprintf("%s/%v/%d", e.Id, e.Critical, len(e.Value)))
	}
	key := "none"
	switch k := c.PublicKey.(type) {
	case *rsa.PublicKey:
		key = "Rsa"
	case *ecdsa.PublicKey:
		switch k.Curve {
		case elliptic.P224():
			key = "EcdsaP224"
		case elliptic.P256():
			key = "EcdsaP256"
		case elliptic.P384():
			key = "EcdsaP384"
		case elliptic.P521():
			key = "EcdsaP521"
		}
	case ed25519.PublicKey:
		key = "Ed25519"
	}
	els := x509NameElements(c.RawSubject)
	var attrs []string
	for i, a := range c.Subject.Names {
		v := x509AttrText(a.Value)
		if _, ok := a.Value.(string); !ok && len(els) == len(c.Subject.Names) {
			v = "#" + hex.EncodeToString(els[i])
		}
		attrs = append(attrs, a.Type.String()+"="+v)
	}
	serial := []byte{}
	if c.SerialNumber != nil {
		serial = c.SerialNumber.Bytes()
	}
	return fmt.Sprintf("v=%d serial=%x sig=%s subj=%s iss=%s nb=%d na=%d dns=%s ip=%s email=%s uri=%s ca=%v mpl=%s ku=%s eku=%s ski=%x aki=%x ext=%s key=%s attrs=%s",
		c.Version, serial, c.SignatureAlgorithm, c.Subject, c.Issuer, x509Clamp(c.NotBefore), x509Clamp(c.NotAfter),
		strings.Join(c.DNSNames, ","), strings.Join(ips, ","), strings.Join(c.EmailAddresses, ","), strings.Join(uris, ","),
		c.IsCA, mpl, strings.Join(ku, ","), strings.Join(eku, ","), c.SubjectKeyId, c.AuthorityKeyId,
		strings.Join(exts, ","), key, strings.Join(attrs, ";"))
}

// x509Fields is the text of the Certificate fields x509Summary leaves
// out, as the corpus test prints std/x509's.
func x509Fields(c *x509.Certificate) string {
	h := func(b []byte) string {
		d := sha256.Sum256(b)
		return hex.EncodeToString(d[:8])
	}
	ranges := func(ns []*net.IPNet) string {
		var q []string
		for _, n := range ns {
			a, ok := netip.AddrFromSlice(n.IP)
			if !ok {
				continue
			}
			bits := 0
			for _, m := range n.Mask {
				bits += mbits.OnesCount8(m)
			}
			if bits <= a.BitLen() {
				q = append(q, netip.PrefixFrom(a, bits).String())
			}
		}
		return strings.Join(q, ",")
	}
	oids := func(os []x509.OID) string {
		var q []string
		for _, o := range os {
			q = append(q, o.String())
		}
		return strings.Join(q, ",")
	}
	var maps []string
	for _, m := range c.PolicyMappings {
		maps = append(maps, m.IssuerDomainPolicy.String()+">"+m.SubjectDomainPolicy.String())
	}
	opt := func(n int, zero bool) string {
		if n == 0 && !zero {
			return "none"
		}
		return strconv.Itoa(n)
	}
	var uce []string
	for _, o := range c.UnhandledCriticalExtensions {
		uce = append(uce, o.String())
	}
	return fmt.Sprintf("tbs=%s spki=%s sig=%s pka=%s bcv=%v ocsp=%s aia=%s crldp=%s pdc=%v pdns=%s edns=%s pip=%s eip=%s pem=%s eem=%s puri=%s euri=%s pol=%s pmap=%s iap=%s ipm=%s rep=%s uce=%s",
		h(c.RawTBSCertificate), h(c.RawSubjectPublicKeyInfo), h(c.Signature), c.PublicKeyAlgorithm, c.BasicConstraintsValid,
		strings.Join(c.OCSPServer, ","), strings.Join(c.IssuingCertificateURL, ","), strings.Join(c.CRLDistributionPoints, ","),
		c.PermittedDNSDomainsCritical, strings.Join(c.PermittedDNSDomains, ","), strings.Join(c.ExcludedDNSDomains, ","),
		ranges(c.PermittedIPRanges), ranges(c.ExcludedIPRanges), strings.Join(c.PermittedEmailAddresses, ","), strings.Join(c.ExcludedEmailAddresses, ","),
		strings.Join(c.PermittedURIDomains, ","), strings.Join(c.ExcludedURIDomains, ","), oids(c.Policies), strings.Join(maps, ","),
		opt(c.InhibitAnyPolicy, c.InhibitAnyPolicyZero), opt(c.InhibitPolicyMapping, c.InhibitPolicyMappingZero), opt(c.RequireExplicitPolicy, c.RequireExplicitPolicyZero),
		strings.Join(uce, ","))
}

// x509Clamp is t in Unix seconds as std/x509 gives it: clamped to the
// times an Xo Time holds (1677 to 2262).
func x509Clamp(t time.Time) int64 {
	s := t.Unix()
	if s > 9223372035 {
		return 9223372035
	}
	if s < -9223372035 {
		return -9223372035
	}
	return s
}

// x509InvalidReasons are Go's InvalidReason names, in Go's order.
var x509InvalidReasons = []string{"NotAuthorizedToSign", "Expired", "CaNotAuthorizedForThisName", "TooManyIntermediates", "IncompatibleUsage", "NameMismatch", "NameConstraintsWithoutSans", "UnconstrainedName", "TooManyConstraints", "CaNotAuthorizedForExtKeyUsage", "NoValidChains"}

// x509KindOf is " {KIND}": the error's type as std/x509's CertErrKind
// shows it (kind_text in the test).
func x509KindOf(err error) string {
	var ci x509.CertificateInvalidError
	var he x509.HostnameError
	var ua x509.UnknownAuthorityError
	var ia x509.InsecureAlgorithmError
	var cv x509.ConstraintViolationError
	var uc x509.UnhandledCriticalExtension
	switch {
	case errors.As(err, &ci):
		return fmt.Sprintf(" {CertificateInvalid %s: %s}", x509InvalidReasons[ci.Reason], ci.Detail)
	case errors.As(err, &he):
		return fmt.Sprintf(" {Hostname %s}", he.Host)
	case errors.As(err, &ua):
		return " {UnknownAuthority}"
	case errors.As(err, &ia):
		return fmt.Sprintf(" {InsecureAlgorithm %s}", x509.SignatureAlgorithm(ia))
	case errors.As(err, &cv):
		return " {ConstraintViolation}"
	case errors.As(err, &uc):
		return " {UnhandledCriticalExtension}"
	}
	return " {Other}"
}

func x509Want(der []byte) string {
	c, err := x509.ParseCertificate(der)
	if err != nil {
		return "error: " + err.Error()
	}
	return x509Summary(c)
}

// x509Ders are the DERs of a file: its CERTIFICATE blocks, or the file
// itself when it holds none and parses as one.
func x509Ders(b []byte) [][]byte {
	var out [][]byte
	rest := b
	for {
		p, r := pem.Decode(rest)
		if p == nil {
			break
		}
		rest = r
		if p.Type == "CERTIFICATE" {
			out = append(out, p.Bytes)
		}
	}
	if len(out) == 0 && len(b) > 0 && b[0] == 0x30 {
		out = append(out, b)
	}
	return out
}

func x509Files(dir string, every int) []string {
	es, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus:", err)
		os.Exit(1)
	}
	var out []string
	n := 0
	for _, e := range es {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if n%every == 0 {
			out = append(out, filepath.Join(dir, e.Name()))
		}
		n++
	}
	return out
}

// goVerifyTest is a verifyTests row of verify_test.go with roots.
type goVerifyTest struct {
	name          string
	leaf          string
	intermediates []string
	roots         []string
	currentTime   int64
	dnsName       string
	keyUsages     []string // the ExtKeyUsage names, without the prefix
}

// goVerifyTests reads verify_test.go: its string constants and the
// verifyTests rows that name their roots.
// goFileStrings is a Go file's const and var string values: a literal, or a
// concatenation of literals.
// goStringArray is a Go file's []string value: a composite literal of string
// literals (or a name it is assigned from).
func goStringArray(path, name string) []string {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus:", err)
		os.Exit(1)
	}
	var out []string
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok {
			return out == nil
		}
		for i, n := range vs.Names {
			if n.Name != name || i >= len(vs.Values) {
				continue
			}
			cl, ok := vs.Values[i].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, e := range cl.Elts {
				if s, ok := stringExpr(e); ok {
					out = append(out, s)
				}
			}
		}
		return out == nil
	})
	return out
}

func goFileStrings(path string) map[string]string {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus:", err)
		os.Exit(1)
	}
	out := map[string]string{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || (g.Tok != token.CONST && g.Tok != token.VAR) {
			continue
		}
		for _, sp := range g.Specs {
			v, ok := sp.(*ast.ValueSpec)
			if !ok || len(v.Names) != 1 || len(v.Values) != 1 {
				continue
			}
			if s, ok := stringExpr(v.Values[0]); ok {
				out[v.Names[0].Name] = s
			}
		}
	}
	return out
}

func stringExpr(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, err := strconv.Unquote(x.Value)
			return s, err == nil
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			a, oka := stringExpr(x.X)
			b, okb := stringExpr(x.Y)
			return a + b, oka && okb
		}
	case *ast.ParenExpr:
		return stringExpr(x.X)
	}
	return "", false
}

func goVerifyTests() ([]goVerifyTest, map[string]string) {
	path := filepath.Join(runtime.GOROOT(), "src", "crypto", "x509", "verify_test.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus:", err)
		os.Exit(1)
	}
	consts := map[string]string{}
	var table *ast.CompositeLit
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range g.Specs {
			v, ok := s.(*ast.ValueSpec)
			if !ok || len(v.Values) != 1 {
				continue
			}
			if lit, ok := v.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING && g.Tok == token.CONST {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					consts[v.Names[0].Name] = s
				}
			}
			if v.Names[0].Name == "verifyTests" {
				table = v.Values[0].(*ast.CompositeLit)
			}
		}
	}
	str := func(e ast.Expr) string {
		switch x := e.(type) {
		case *ast.Ident:
			return consts[x.Name]
		case *ast.BasicLit:
			s, _ := strconv.Unquote(x.Value)
			return s
		}
		return ""
	}
	list := func(e ast.Expr) []string {
		var out []string
		if cl, ok := e.(*ast.CompositeLit); ok {
			for _, x := range cl.Elts {
				switch y := x.(type) {
				case *ast.SelectorExpr:
					out = append(out, strings.TrimPrefix(y.Sel.Name, "ExtKeyUsage"))
				case *ast.Ident:
					if strings.HasPrefix(y.Name, "ExtKeyUsage") {
						out = append(out, strings.TrimPrefix(y.Name, "ExtKeyUsage"))
					} else {
						out = append(out, consts[y.Name])
					}
				default:
					out = append(out, str(x))
				}
			}
		}
		return out
	}
	var out []goVerifyTest
	for _, el := range table.Elts {
		var t goVerifyTest
		for _, kv := range el.(*ast.CompositeLit).Elts {
			kv := kv.(*ast.KeyValueExpr)
			switch kv.Key.(*ast.Ident).Name {
			case "name":
				t.name = str(kv.Value)
			case "leaf":
				t.leaf = str(kv.Value)
			case "intermediates":
				t.intermediates = list(kv.Value)
			case "roots":
				t.roots = list(kv.Value)
			case "currentTime":
				t.currentTime, _ = strconv.ParseInt(kv.Value.(*ast.BasicLit).Value, 10, 64)
			case "dnsName":
				t.dnsName = str(kv.Value)
			case "keyUsages":
				t.keyUsages = list(kv.Value)
			}
		}
		// rows whose certificates are not string constants are left out
		ok := len(t.roots) > 0 && len(x509Ders([]byte(t.leaf))) > 0
		for _, x := range append(append([]string{}, t.roots...), t.intermediates...) {
			ok = ok && len(x509Ders([]byte(x))) > 0
		}
		if ok {
			out = append(out, t)
		} else if len(t.roots) > 0 {
			fmt.Fprintln(os.Stderr, "stdcorpus: x509: verifyTests row left out:", t.name)
		}
	}
	return out, consts
}

var x509EkuNames = map[string]x509.ExtKeyUsage{
	"Any": x509.ExtKeyUsageAny, "ServerAuth": x509.ExtKeyUsageServerAuth, "ClientAuth": x509.ExtKeyUsageClientAuth,
	"CodeSigning": x509.ExtKeyUsageCodeSigning, "EmailProtection": x509.ExtKeyUsageEmailProtection,
	"TimeStamping": x509.ExtKeyUsageTimeStamping, "OCSPSigning": x509.ExtKeyUsageOCSPSigning,
}

// x509Eku is a usage's ExtKeyUsage variant in the corpus.
func x509Eku(n string) string {
	if n == "OCSPSigning" {
		return "x509.ExtKeyUsage.OcspSigning"
	}
	return "x509.ExtKeyUsage." + n
}

// x509Verify is Go's Verify of a row: each chain's subjects joined by
// " > ", the chains sorted, joined by " | "; or "error: " and its text.
func x509Verify(t goVerifyTest) string {
	pool := func(pems []string) *x509.CertPool {
		p := x509.NewCertPool()
		for _, s := range pems {
			p.AppendCertsFromPEM([]byte(s))
		}
		return p
	}
	leaf, err := x509.ParseCertificate(x509Ders([]byte(t.leaf))[0])
	if err != nil {
		return "error: " + err.Error()
	}
	var usages []x509.ExtKeyUsage
	for _, u := range t.keyUsages {
		usages = append(usages, x509EkuNames[u])
	}
	chains, err := leaf.Verify(x509.VerifyOptions{
		Roots: pool(t.roots), Intermediates: pool(t.intermediates), DNSName: t.dnsName,
		CurrentTime: time.Unix(t.currentTime, 0), KeyUsages: usages,
	})
	if err != nil {
		return "error: " + err.Error() + x509KindOf(err)
	}
	var cs []string
	for _, ch := range chains {
		var names []string
		for _, c := range ch {
			names = append(names, c.Subject.String())
		}
		cs = append(cs, strings.Join(names, " > "))
	}
	sort.Strings(cs)
	return strings.Join(cs, " | ")
}

// ctMustOIDDER is a dotted OID's DER content octets (the value after the
// tag and length).
func ctMustOIDDER(s string) []byte {
	b, err := asn1.Marshal(mustParseOID(s))
	if err != nil {
		panic(err)
	}
	return b[2:]
}

func mustParseOID(s string) asn1.ObjectIdentifier {
	var oid asn1.ObjectIdentifier
	for _, p := range strings.Split(s, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			panic(err)
		}
		oid = append(oid, n)
	}
	return oid
}

func x509Corpus() string {
	var o strings.Builder
	o.WriteString(header("Go's crypto/x509 and crypto/tls testdata certificates, verify_test.go's certificates and verifyTests, the NIST PKITS certificates, and mutated copies, against std/x509 (Go's tests are Copyright 2009 The Go Authors, BSD-style license)"))
	o.WriteString("\nuse std/crypto\nuse std/netip\nuse std/x509\n")

	src := filepath.Join(runtime.GOROOT(), "src", "crypto")
	var rows []x509Row
	seen := map[string]bool{}
	add := func(der []byte, why string) {
		if seen[string(der)] {
			return
		}
		seen[string(der)] = true
		rows = append(rows, x509Row{der, x509Want(der), why})
	}
	var files []string
	files = append(files, x509Files(filepath.Join(src, "x509", "testdata"), 1)...)
	files = append(files, x509Files(filepath.Join(src, "tls", "testdata"), 1)...)
	files = append(files, x509Files(filepath.Join(src, "x509", "testdata", "nist-pkits", "certs"), 5)...)
	for _, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus:", err)
			os.Exit(1)
		}
		for i, der := range x509Ders(b) {
			add(der, fmt.Sprintf("%s#%d", filepath.Base(path), i))
		}
	}
	tests, consts := goVerifyTests()
	var names []string
	for n := range consts {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		for i, der := range x509Ders([]byte(consts[n])) {
			add(der, fmt.Sprintf("verify_test.go %s#%d", n, i))
		}
	}
	// x509_test.go's certificate constants, with the tests that parse them,
	// so the corpus cites those tests (task #1729)
	xconsts := goFileStrings(filepath.Join(src, "x509", "x509_test.go"))
	xcites := map[string][]string{}
	for _, c := range []struct {
		name  string
		tests []string
	}{
		{"pemCertificate", []string{"TestParseCertificateRawEquals"}},
		{"ed25519Certificate", []string{"TestEd25519SelfSigned"}},
		{"dsaCertPem", []string{
			"TestParseCertificateWithDsaPublicKey",
			"TestParseCertificateWithDSASignatureAlgorithm",
			"TestVerifyCertificateWithDSASignature",
		}},
		{"largeOIDPEM", []string{"TestLargeOID"}},
		{"certISOOID", []string{"TestISOOIDInCertificate"}},
		{"certMultipleRDN", []string{"TestMultipleRDN"}},
		{"certBytes", []string{"TestCertificateParse"}},
		{"ecdsaSHA1CertPem", []string{"TestECDSA"}},
		{"ecdsaSHA256p256CertPem", []string{"TestECDSA"}},
		{"ecdsaSHA256p384CertPem", []string{"TestECDSA"}},
		{"ecdsaSHA384p521CertPem", []string{"TestECDSA"}},
	} {
		v, ok := xconsts[c.name]
		if !ok {
			continue
		}
		ders := x509Ders([]byte(v))
		if len(ders) == 0 {
			if b, err := base64.StdEncoding.DecodeString(v); err == nil {
				if cs, err := x509.ParseCertificates(b); err == nil {
					for _, c := range cs {
						ders = append(ders, c.Raw)
					}
				} else if len(b) > 0 && b[0] == 0x30 {
					ders = append(ders, b)
				}
			}
		}
		for _, der := range ders {
			add(der, "x509_test.go "+c.name)
			xcites[string(der)] = append(xcites[string(der)], c.tests...)
		}
	}
	// TestCertificatePolicies: a certificate Go creates with both a
	// PolicyIdentifiers entry and a Policies OID whose arc is past 32 bits;
	// std's parse reads the policies extension
	{
		keys, _ := ctKeys()
		oid := x509.OID{}
		if err := oid.UnmarshalBinary(ctMustOIDDER("1.2.4294967296")); err != nil {
			panic(err)
		}
		t := &x509.Certificate{
			SerialNumber:      big.NewInt(1),
			Subject:           pkix.Name{CommonName: "Cert"},
			NotBefore:         time.Unix(1000, 0),
			NotAfter:          time.Unix(100000, 0),
			PolicyIdentifiers: []asn1.ObjectIdentifier{{1, 2, 3}},
			Policies:          []x509.OID{oid},
		}
		der := ctMust(x509.CreateCertificate(ctRand(), t, t, keys["rsa"].Public(), keys["rsa"]))
		add(der, "x509_test.go TestCertificatePolicies template")
		xcites[string(der)] = append(xcites[string(der)], "TestCertificatePolicies")
	}

	// mutated copies: truncations and single bit flips of a few
	// certificates (an RSA, an ECDSA and an Ed25519 one when present)
	r := rand.New(rand.NewSource(509))
	base := len(rows)
	for _, k := range []int{0, base / 3, 2 * base / 3} {
		der := rows[k].der
		for _, n := range []int{0, 1, 2, 4, 10, len(der) / 2, len(der) - 1} {
			add(der[:n], fmt.Sprintf("%s truncated to %d", rows[k].why, n))
		}
		for j := 0; j < 40; j++ {
			m := append([]byte(nil), der...)
			p := r.Intn(len(m))
			m[p] ^= byte(1 << r.Intn(8))
			add(m, fmt.Sprintf("%s bit flip at %d", rows[k].why, p))
		}
	}
	o.WriteString("\n/// (DER, Go's summary or error, where it comes from)\nconst PARSE_ROWS: List[(Bytes, Str, Str)] = [\n")
	for _, x := range rows {
		for _, t := range xcites[string(x.der)] {
			fmt.Fprintf(&o, "  // go: %s\n", t)
		}
		fmt.Fprintf(&o, "  (%s, %s, %s),\n", xbytes(x.der), xq(x.want), xq(x.why))
	}
	o.WriteString("]\n")

	// PKCS #10 requests from x509_test.go's csrBase64Array
	// (TestParseCertificateRequest)
	o.WriteString("\n/// (a certificate request's DER, Go's fields)\nconst REQUEST_ROWS: List[(Bytes, Str)] = [\n")
	for _, b64 := range goStringArray(filepath.Join(src, "x509", "x509_test.go"), "csrBase64Array") {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus: x509: csr base64:", err)
			os.Exit(1)
		}
		r, err := x509.ParseCertificateRequest(b)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus: x509: request:", err)
			os.Exit(1)
		}
		var ips []string
		for _, ip := range r.IPAddresses {
			ips = append(ips, ip.String())
		}
		want := fmt.Sprintf("v=%d sig=%s subj=%s dns=%s ip=%s email=%s",
			r.Version, r.SignatureAlgorithm, r.Subject.String(),
			strings.Join(r.DNSNames, ","), strings.Join(ips, ","),
			strings.Join(r.EmailAddresses, ","))
		fmt.Fprintf(&o, "  // go: TestParseCertificateRequest\n  (%s, %s),\n", xbytes(b), xq(want))
	}
	o.WriteString("]\n")

	// a Name's text (pkix.Name.String), for TestPKIXNameString's cases that
	// have no ExtraNames (std's Name has the common attributes only)
	o.WriteString("\n/// (CN, O, OU, L, ST, street, postal code, serial number, C, Go's text)\n")
	o.WriteString("const NAME_ROWS: List[(Str, List[Str], List[Str], List[Str], List[Str], List[Str], List[Str], Str, List[Str], Str)] = [\n")
	for _, n := range []pkix.Name{
		{
			CommonName:         "Steve Kille",
			Organization:       []string{"Isode Limited"},
			OrganizationalUnit: []string{"RFCs"},
			Locality:           []string{"Richmond"},
			Province:           []string{"Surrey"},
			StreetAddress:      []string{"The Square"},
			PostalCode:         []string{"TW9 1DT"},
			SerialNumber:       "RFC 2253",
			Country:            []string{"GB"},
		},
		{
			Organization: []string{"#Google, Inc. \n-> 'Alphabet\" "},
			Country:      []string{"US"},
		},
	} {
		fmt.Fprintf(&o, "  // go: TestPKIXNameString\n  (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s),\n",
			xq(n.CommonName), xqlist(n.Organization), xqlist(n.OrganizationalUnit),
			xqlist(n.Locality), xqlist(n.Province), xqlist(n.StreetAddress),
			xqlist(n.PostalCode), xq(n.SerialNumber), xqlist(n.Country), xq(n.String()))
	}
	o.WriteString("]\n")

	// the fields beyond the summary, for every row Go parses
	o.WriteString("\n/// (index in PARSE_ROWS, Go's other fields)\nconst FIELD_ROWS: List[(Int, Str)] = [\n")
	for i, x := range rows {
		if c, err := x509.ParseCertificate(x.der); err == nil {
			fmt.Fprintf(&o, "  (%d, %s),\n", i, xq(x509Fields(c)))
		}
	}
	o.WriteString("]\n")

	// VerifyHostname: each parseable certificate's names, and names
	// around them (a wildcard's label, case, a trailing dot, an IP)
	o.WriteString("\n/// (DER index in PARSE_ROWS, host, Go's VerifyHostname: ok or the error)\nconst HOST_ROWS: List[(Int, Str, Str)] = [\n")
	hosts := 0
	for i, x := range rows {
		c, err := x509.ParseCertificate(x.der)
		if err != nil || hosts > 400 {
			continue
		}
		cands := []string{"example.com", "127.0.0.1", "::1", "[::1]", ""}
		for _, d := range c.DNSNames {
			cands = append(cands, d, strings.ToUpper(d), d+".", "x."+strings.TrimPrefix(d, "*."), "a.b."+strings.TrimPrefix(d, "*."))
		}
		for _, a := range c.IPAddresses {
			cands = append(cands, a.String())
		}
		if c.Subject.CommonName != "" {
			cands = append(cands, c.Subject.CommonName)
		}
		for _, h := range cands {
			want := "ok"
			if err := c.VerifyHostname(h); err != nil {
				want = err.Error() + x509KindOf(err)
			}
			fmt.Fprintf(&o, "  (%d, %s, %s),\n", i, xq(h), xq(want))
			hosts++
		}
	}
	o.WriteString("]\n")

	// ParseCertificates: concatenations of the parse rows (one, two,
	// three, with a bad or cut or padded one among them, and empty)
	o.WriteString("\n/// (parts: PARSE_ROWS indexes, -1 a cut copy of the one before, -2 a zero byte; Go's ParseCertificates: each subject or the error and its type)\nconst CONCAT_ROWS: List[(List[Int], Str)] = [\n")
	cr := rand.New(rand.NewSource(15))
	concatOf := func(parts []int) []byte {
		var b []byte
		for k, i := range parts {
			switch i {
			case -1:
				prev := rows[parts[k-1]].der
				b = append(b, prev[:len(prev)/2]...)
			case -2:
				b = append(b, 0)
			default:
				b = append(b, rows[i].der...)
			}
		}
		return b
	}
	cases := [][]int{{}, {0}, {0, 1}, {-2}, {0, -2}, {0, 0, -1}}
	for k := 0; k < 120; k++ {
		n := 1 + cr.Intn(3)
		var parts []int
		for j := 0; j < n; j++ {
			parts = append(parts, cr.Intn(len(rows)))
		}
		switch cr.Intn(5) {
		case 0:
			parts = append(parts, parts[len(parts)-1], -1)
		case 1:
			parts = append(parts, -2)
		}
		cases = append(cases, parts)
	}
	for _, parts := range cases {
		want := ""
		cs, err := x509.ParseCertificates(concatOf(parts))
		if err != nil {
			want = "error: " + err.Error() + x509KindOf(err)
		} else {
			var subs []string
			for _, c := range cs {
				subs = append(subs, c.Subject.String()+" "+hex.EncodeToString(c.SerialNumber.Bytes()))
			}
			want = fmt.Sprintf("ok %d: %s", len(cs), strings.Join(subs, " | "))
		}
		var q []string
		for _, i := range parts {
			q = append(q, fmt.Sprint(i))
		}
		fmt.Fprintf(&o, "  ([%s], %s),\n", strings.Join(q, ", "), xq(want))
	}
	o.WriteString("]\n")

	// CheckSignatureFrom: each parseable certificate against the ones whose
	// subject is its issuer, and against a few others
	o.WriteString("\n/// (child index in PARSE_ROWS, parent index, Go's CheckSignatureFrom: ok or the error and its type)\nconst SIG_ROWS: List[(Int, Int, Str)] = [\n")
	var parsed []*x509.Certificate
	var at []int
	for i, x := range rows {
		if c, err := x509.ParseCertificate(x.der); err == nil {
			parsed = append(parsed, c)
			at = append(at, i)
		}
	}
	sigs := 0
	for a, c := range parsed {
		for b, p := range parsed {
			if sigs > 600 {
				break
			}
			if !bytes.Equal(c.RawIssuer, p.RawSubject) && (a*31+b)%97 != 0 {
				continue
			}
			want := "ok"
			if err := c.CheckSignatureFrom(p); err != nil {
				want = err.Error() + x509KindOf(err)
			}
			fmt.Fprintf(&o, "  (%d, %d, %s),\n", at[a], at[b], xq(want))
			sigs++
		}
	}
	o.WriteString("]\n")

	o.WriteString("\n/// verify_test.go's verifyTests with roots: (name, leaf, intermediates, roots, Unix time, DNS name, key usages, Go's chains or error)\nconst VERIFY_ROWS: List[(Str, Str, List[Str], List[Str], Int, Str, List[x509.ExtKeyUsage], Str)] = [\n")
	for _, t := range tests {
		var ks []string
		for _, u := range t.keyUsages {
			ks = append(ks, x509Eku(u))
		}
		var is, rs []string
		for _, s := range t.intermediates {
			is = append(is, xq(s))
		}
		for _, s := range t.roots {
			rs = append(rs, xq(s))
		}
		fmt.Fprintf(&o, "  (%s, %s, [%s], [%s], %d, %s, [%s], %s),\n", xq(t.name), xq(t.leaf), strings.Join(is, ", "), strings.Join(rs, ", "),
			t.currentTime, xq(t.dnsName), strings.Join(ks, ", "), xq(x509Verify(t)))
	}
	o.WriteString("]\n")

	// one Name with every escape RDNSequence.String writes, an unknown
	// attribute (shown as #hex of its marshaled value) and two values in
	// one RDN
	name := pkix.RDNSequence{
		{{Type: asn1.ObjectIdentifier{2, 5, 4, 6}, Value: "US"}},
		{{Type: asn1.ObjectIdentifier{2, 5, 4, 10}, Value: " a,b+c\"d\\e<f>g;h "}, {Type: asn1.ObjectIdentifier{2, 5, 4, 11}, Value: "#unit"}},
		{{Type: asn1.ObjectIdentifier{1, 2, 3, 4}, Value: "extra é"}},
		{{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: "common"}},
	}
	nder, err := asn1.Marshal(name)
	if err != nil {
		panic(err)
	}
	var pn pkix.Name
	pn.FillFromRDNSequence(&name)
	fmt.Fprintf(&o, "\nconst NAME_DER: Bytes = %s\nconst NAME_TEXT: Str = %s\n", xbytes(nder), xq(pn.String()))

	o.WriteString(`
fn shown(bad: List[Str]) -> List[Str] {
  bad[0..(if bad.len() < 20 { bad.len() } else { 20 })]
}

fn ku_index(u: x509.KeyUsage) -> Int {
  match u {
    DigitalSignature => 0
    ContentCommitment => 1
    KeyEncipherment => 2
    DataEncipherment => 3
    KeyAgreement => 4
    CertSign => 5
    CrlSign => 6
    EncipherOnly => 7
    DecipherOnly => 8
  }
}

fn eku_oid(u: x509.ExtKeyUsage) -> Str {
  match u {
    Any => "2.5.29.37.0"
    ServerAuth => "1.3.6.1.5.5.7.3.1"
    ClientAuth => "1.3.6.1.5.5.7.3.2"
    CodeSigning => "1.3.6.1.5.5.7.3.3"
    EmailProtection => "1.3.6.1.5.5.7.3.4"
    TimeStamping => "1.3.6.1.5.5.7.3.8"
    OcspSigning => "1.3.6.1.5.5.7.3.9"
    Other(oid) => oid
  }
}

fn key_name(k: crypto.PublicKey?) -> Str {
  match k {
    Some(x) => match x.alg() {
      Rsa => "Rsa"
      EcdsaP224 => "EcdsaP224"
      EcdsaP256 => "EcdsaP256"
      EcdsaP384 => "EcdsaP384"
      EcdsaP521 => "EcdsaP521"
      Ed25519 => "Ed25519"
    }
    None => "none"
  }
}

fn summary(c: x509.Certificate) -> Str {
  let ips = c.ip_addresses.map(fn(a) { a.display() }).join(",")
  let mpl = match c.max_path_len {
    Some(n) => "${n}"
    None => "none"
  }
  let ku = c.key_usage.map(fn(u) { "${ku_index(u)}" }).join(",")
  let eku = c.ext_key_usage.map(fn(u) { eku_oid(u) }).join(",")
  let ext = c.extensions.map(fn(e) { "${e.oid}/${e.critical}/${e.value.len()}" }).join(",")
  let attrs = c.subject.attributes().map(fn(a) { "${a.0}=${a.1}" }).join(";")
  "v=${c.version} serial=${c.serial.to_hex()} sig=${c.signature_algorithm} subj=${c.subject.display()} iss=${c.issuer.display()} nb=${c.not_before.unix()} na=${c.not_after.unix()} dns=${c.dns_names.join(",")} ip=${ips} email=${c.email_addresses.join(",")} uri=${c.uris.join(",")} ca=${c.is_ca} mpl=${mpl} ku=${ku} eku=${eku} ski=${c.subject_key_id.to_hex()} aki=${c.authority_key_id.to_hex()} ext=${ext} key=${key_name(c.public_key)} attrs=${attrs}"
}

fn h8(b: Bytes) -> Str { crypto.sha256(b)[0..8].to_hex() }

fn fields(c: x509.Certificate) -> Str {
  let opt = fn(n: Int?) -> Str {
    match n {
      Some(x) => "${x}"
      None => "none"
    }
  }
  let ranges = fn(ps: List[netip.Prefix]) -> Str { ps.map(fn(p) { p.display() }).join(",") }
  let maps = c.policy_mappings.map(fn(m) { "${m.issuer_domain_policy}>${m.subject_domain_policy}" }).join(",")
  "tbs=${h8(c.raw_tbs_certificate)} spki=${h8(c.raw_subject_public_key_info)} sig=${h8(c.signature)} pka=${c.public_key_algorithm} bcv=${c.basic_constraints_valid} ocsp=${c.ocsp_servers.join(",")} aia=${c.issuing_certificate_urls.join(",")} crldp=${c.crl_distribution_points.join(",")} pdc=${c.permitted_dns_domains_critical} pdns=${c.permitted_dns_domains.join(",")} edns=${c.excluded_dns_domains.join(",")} pip=${ranges(c.permitted_ip_ranges)} eip=${ranges(c.excluded_ip_ranges)} pem=${c.permitted_email_addresses.join(",")} eem=${c.excluded_email_addresses.join(",")} puri=${c.permitted_uri_domains.join(",")} euri=${c.excluded_uri_domains.join(",")} pol=${c.policies.join(",")} pmap=${maps} iap=${opt(c.inhibit_any_policy)} ipm=${opt(c.inhibit_policy_mapping)} rep=${opt(c.require_explicit_policy)} uce=${c.unhandled_critical_extensions.join(",")}"
}

test "a parsed certificate's raw parts, URLs, name constraints, policies and unhandled extensions are Go's" {
  var bad: List[Str] = []
  for (i, want) in FIELD_ROWS {
    let (der, _, why) = PARSE_ROWS[i]
    match x509.parse(der) {
      Ok(c) => {
        let got = fields(c)
        if got != want {
          bad.push("${why}:\n  got  ${got}\n  want ${want}")
        }
      }
      Err(e) => bad.push("${why}: ${e.display()}")
    }
  }
  expect(shown(bad)) == []
}

test "every certificate parses as Go's ParseCertificate, field by field, errors with Go's text" {
  var bad: List[Str] = []
  for (der, want, why) in PARSE_ROWS {
    let got = match x509.parse(der) {
      Ok(c) => summary(c)
      Err(e) => "error: ${e.display()}"
    }
    if got != want {
      bad.push("${why}:\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}

fn certs(pems: List[Str]) -> List[x509.Certificate] {
  var out: List[x509.Certificate] = []
  for p in pems {
    for c in x509.parse_pem(p.bytes()).ok() ?? [] {
      out.push(c)
    }
  }
  out
}

test "verify_test.go's verifyTests verify as Go's Verify: the chains or the error" {
  var bad: List[Str] = []
  for (name, leaf, inters, roots, at, dns, usages, want) in VERIFY_ROWS {
    let l = certs([leaf])[0]
    let opts = if usages.is_empty() {
      x509.VerifyOptions{roots: certs(roots), intermediates: certs(inters), dns_name: dns, at: Time.from_unix(at)}
    } else {
      x509.VerifyOptions{roots: certs(roots), intermediates: certs(inters), dns_name: dns, at: Time.from_unix(at), key_usages: usages}
    }
    let got = match l.verify(opts) {
      Ok(chains) => chains.map(fn(ch) { ch.map(fn(c) { c.subject.display() }).join(" > ") }).sort().join(" | ")
      Err(e) => "error: ${e.display()}${kind_text(e.kind)}"
    }
    if got != want {
      bad.push("${name}:\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}

/// A CertErrKind as x509KindOf shows Go's error type.
fn kind_text(k: x509.CertErrKind) -> Str {
  match k {
    Other => " {Other}"
    CertificateInvalid(reason, detail) => " {CertificateInvalid ${reason_text(reason)}: ${detail}}"
    Hostname(host) => " {Hostname ${host}}"
    UnknownAuthority => " {UnknownAuthority}"
    InsecureAlgorithm(algorithm) => " {InsecureAlgorithm ${algorithm}}"
    ConstraintViolation => " {ConstraintViolation}"
    UnhandledCriticalExtension => " {UnhandledCriticalExtension}"
  }
}

fn reason_text(r: x509.InvalidReason) -> Str {
  match r {
    NotAuthorizedToSign => "NotAuthorizedToSign"
    Expired => "Expired"
    CaNotAuthorizedForThisName => "CaNotAuthorizedForThisName"
    TooManyIntermediates => "TooManyIntermediates"
    IncompatibleUsage => "IncompatibleUsage"
    NameMismatch => "NameMismatch"
    NameConstraintsWithoutSans => "NameConstraintsWithoutSans"
    UnconstrainedName => "UnconstrainedName"
    TooManyConstraints => "TooManyConstraints"
    CaNotAuthorizedForExtKeyUsage => "CaNotAuthorizedForExtKeyUsage"
    NoValidChains => "NoValidChains"
  }
}

test "parse_certificates reads concatenated DERs as Go's ParseCertificates" {
  var bad: List[Str] = []
  for (parts, want) in CONCAT_ROWS {
    var b = BytesBuilder.new()
    var k = 0
    while k < parts.len() {
      let i = parts[k]
      if i == -1 {
        let prev = PARSE_ROWS[parts[k - 1]].0
        b.write(prev[0..(prev.len() / 2)])
      } else if i == -2 {
        b.write_byte(0)
      } else {
        b.write(PARSE_ROWS[i].0)
      }
      k += 1
    }
    let got = match x509.parse_certificates(b.freeze()) {
      Ok(cs) => "ok ${cs.len()}: ${cs.map(fn(c) { "${c.subject.display()} ${c.serial.to_hex()}" }).join(" | ")}"
      Err(e) => "error: ${e.display()}${kind_text(e.kind)}"
    }
    if got != want {
      bad.push("${parts}:\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}

test "check_signature_from answers as Go's CheckSignatureFrom: ok or the error and its type" {
  var bad: List[Str] = []
  for (i, j, want) in SIG_ROWS {
    let c = x509.parse(PARSE_ROWS[i].0).ok() ?? fault("parse")
    let p = x509.parse(PARSE_ROWS[j].0).ok() ?? fault("parse")
    let got = match c.check_signature_from(p) {
      Ok(_) => "ok"
      Err(e) => "${e.display()}${kind_text(e.kind)}"
    }
    if got != want {
      bad.push("${PARSE_ROWS[i].2} from ${PARSE_ROWS[j].2}:\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}

test "verify_hostname answers as Go's VerifyHostname: ok or the error" {
  var bad: List[Str] = []
  for (i, host, want) in HOST_ROWS {
    let c = x509.parse(PARSE_ROWS[i].0).ok() ?? fault("parse")
    let got = match c.verify_hostname(host) {
      Ok(_) => "ok"
      Err(e) => "${e.display()}${kind_text(e.kind)}"
    }
    if got != want {
      bad.push("${PARSE_ROWS[i].2} ${host.quote()}:\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}

test "a Name's text escapes as Go's RDNSequence.String" {
  let leaf = x509.parse(PARSE_ROWS[0].0).ok() ?? fault("parse")
  let n = x509.Name{country: ["US"], organization: [" a,b+c\"d\\e<f>g;h "], organizational_unit: ["#unit"], locality: [], province: [], street_address: [], postal_code: [], serial_number: "", common_name: "common", raw: NAME_DER}
  expect(n.display()) == NAME_TEXT
  expect(n.attributes().len()) == 5
  expect(leaf.subject.raw.len() > 0) == true
}

test "parse_pem reads every CERTIFICATE block and stops at the first bad one" {
  let pem = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
  match x509.parse_pem(pem.bytes()) {
    Ok(_) => fault("a bad certificate parsed")
    Err(e) => expect(e.display().starts_with("x509: ")) == true
  }
  expect((x509.parse_pem(b"no blocks").ok() ?? [x509.parse(PARSE_ROWS[0].0).ok() ?? fault("parse")]).len()) == 0
}

fn name_row(cn: Str, o: List[Str], ou: List[Str], l: List[Str], st: List[Str], street: List[Str], postal: List[Str], serial: Str, c: List[Str]) -> x509.Name {
  x509.Name{
    common_name: cn,
    organization: o,
    organizational_unit: ou,
    locality: l,
    province: st,
    street_address: street,
    postal_code: postal,
    serial_number: serial,
    country: c,
  }
}

test "a Name's text is Go's pkix.Name.String (task #1729)" {
  var bad: List[Str] = []
  for (cn, o, ou, l, st, street, postal, serial, c, want) in NAME_ROWS {
    let got = name_row(cn, o, ou, l, st, street, postal, serial, c).display()
    if got != want {
      bad.push("${want}:\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}

fn req_summary(r: x509.CertificateRequest) -> Str {
  "v=${r.version} sig=${r.signature_algorithm} subj=${r.subject.display()} dns=${r.dns_names.join(",")} ip=${r.ip_addresses.map(fn(a) { a.display() }).join(",")} email=${r.email_addresses.join(",")}"
}

test "parse_request reads Go's certificate requests (task #1729)" {
  var bad: List[Str] = []
  for (der, want) in REQUEST_ROWS {
    let got = match x509.parse_request(der) {
      Ok(r) => req_summary(r)
      Err(e) => "err ${e.display()}"
    }
    if got != want {
      bad.push("request: ${der.to_hex()}\n  got  ${got}\n  want ${want}")
    }
  }
  expect(shown(bad)) == []
}
`)
	return o.String()
}

// x509AttrText is a Name attribute value as std/x509's attributes give
// it: a string's text, else "#" and the hex of its DER, as Go's
// RDNSequence.String writes it (asn1.Marshal; a RawValue's own bytes).
// Go 1.27.4's readASN1Any keeps values that are not strings (task #871);
// Go 1.26 refused them, so only a string reached here (task #1065).
func x509AttrText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case asn1.RawValue:
		return "#" + hex.EncodeToString(t.FullBytes)
	}
	b, err := asn1.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return "#" + hex.EncodeToString(b)
}

// x509AtvSET is one RDN, a SET OF attributes (encoding/asn1 reads a slice
// type whose name ends in SET as a SET OF).
type x509AtvSET []struct {
	Type  asn1.ObjectIdentifier
	Value asn1.RawValue
}

// x509NameElements is each attribute value's DER element in the Name der,
// in the order Go's parseName fills Names, or nil when encoding/asn1 does
// not read it. std/x509's attributes give a value that is not a string as
// "#" and its element as the certificate has it; Go's value may not keep
// it (Go 1.27.4 reads any NULL, content or not, as nil: task #1065).
func x509NameElements(der []byte) [][]byte {
	var rdns []x509AtvSET
	if rest, err := asn1.Unmarshal(der, &rdns); err != nil || len(rest) != 0 {
		return nil
	}
	var out [][]byte
	for _, rdn := range rdns {
		for _, a := range rdn {
			out = append(out, a.Value.FullBytes)
		}
	}
	return out
}
