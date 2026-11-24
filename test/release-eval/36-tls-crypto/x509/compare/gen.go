package main

import (
	"crypto"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"math/big"
	mrand "math/rand"
	"net"
	"net/url"
	"time"
)

// T0 is the generated certificates' "now".
var T0 = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

type keys struct {
	rsa    []*rsa.PrivateKey
	p224   *ecdsa.PrivateKey
	p256   []*ecdsa.PrivateKey
	p384   *ecdsa.PrivateKey
	p521   *ecdsa.PrivateKey
	ed     []ed25519.PrivateKey
	x25519 *ecdh.PrivateKey
}

func newKeys() *keys {
	k := &keys{}
	for i := 0; i < 2; i++ {
		r, _ := rsa.GenerateKey(rand.Reader, 2048)
		k.rsa = append(k.rsa, r)
	}
	k.p224, _ = ecdsa.GenerateKey(elliptic.P224(), rand.Reader)
	for i := 0; i < 6; i++ {
		p, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		k.p256 = append(k.p256, p)
	}
	k.p384, _ = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	k.p521, _ = ecdsa.GenerateKey(elliptic.P521(), rand.Reader)
	for i := 0; i < 2; i++ {
		_, e, _ := ed25519.GenerateKey(rand.Reader)
		k.ed = append(k.ed, e)
	}
	k.x25519, _ = ecdh.X25519().GenerateKey(rand.Reader)
	return k
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func create(t, parent *x509.Certificate, pub any, priv crypto.Signer) *x509.Certificate {
	if parent == nil {
		parent = t
	}
	der := must(x509.CreateCertificate(rand.Reader, t, parent, pub, priv))
	c, err := x509.ParseCertificate(der)
	if err != nil {
		return &x509.Certificate{Raw: der} // a base meant not to parse
	}
	return c
}

var serialN int64 = 1000

func tmpl(cn string) *x509.Certificate {
	serialN++
	return &x509.Certificate{
		SerialNumber: big.NewInt(serialN),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    T0.Add(-365 * 24 * time.Hour),
		NotAfter:     T0.Add(365 * 24 * time.Hour),
	}
}

func caTmpl(cn string) *x509.Certificate {
	t := tmpl(cn)
	t.IsCA = true
	t.BasicConstraintsValid = true
	t.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature
	return t
}

func oidOf(s string) asn1.ObjectIdentifier {
	a, ok := toASN1(must(x509.ParseOID(s)))
	if !ok {
		panic(s)
	}
	return a
}

func ext(oid string, crit bool, v []byte) pkix.Extension {
	return pkix.Extension{Id: oidOf(oid), Critical: crit, Value: v}
}

func ip(s string) net.IP { return net.ParseIP(s) }

func ipnet(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

func u(s string) *url.URL { return must(url.Parse(s)) }

// sanRaw is a SAN extension of raw GeneralNames (tag, body).
func sanRaw(names ...[]byte) pkix.Extension {
	return ext("2.5.29.17", false, seq(names...))
}

func intDER(n *big.Int) []byte { return mustMarshal(n) }

type base struct {
	kind string // cert, csr, crl
	der  []byte
}

// bases are the documents mutated later: every shape the coverage list
// names, made with Go's CreateCertificate (or edited and signed again).
func (k *keys) bases() (certs []base, csrs []base, crls []base, issuer map[string]*x509.Certificate) {
	issuer = map[string]*x509.Certificate{}
	addc := func(c *x509.Certificate) { certs = append(certs, base{"cert", c.Raw}) }
	rsaRoot := create(caTmpl("RSA Root"), nil, &k.rsa[0].PublicKey, k.rsa[0])
	p256Root := create(caTmpl("P256 Root"), nil, &k.p256[0].PublicKey, k.p256[0])
	p384Root := create(caTmpl("P384 Root"), nil, &k.p384.PublicKey, k.p384)
	p521Root := create(caTmpl("P521 Root"), nil, &k.p521.PublicKey, k.p521)
	edRoot := create(caTmpl("Ed25519 Root"), nil, k.ed[0].Public(), k.ed[0])
	for _, c := range []*x509.Certificate{rsaRoot, p256Root, p384Root, p521Root, edRoot} {
		addc(c)
	}
	// RSA signatures of each hash, PKCS #1 v1.5 and PSS
	for _, sa := range []x509.SignatureAlgorithm{x509.SHA256WithRSA, x509.SHA384WithRSA, x509.SHA512WithRSA, x509.SHA256WithRSAPSS, x509.SHA384WithRSAPSS, x509.SHA512WithRSAPSS} {
		t := tmpl("leaf " + sa.String())
		t.SignatureAlgorithm = sa
		t.DNSNames = []string{"rsa.example.com"}
		addc(create(t, rsaRoot, &k.p256[1].PublicKey, k.rsa[0]))
	}
	for _, sa := range []x509.SignatureAlgorithm{x509.ECDSAWithSHA256, x509.ECDSAWithSHA384, x509.ECDSAWithSHA512} {
		t := tmpl("leaf " + sa.String())
		t.SignatureAlgorithm = sa
		addc(create(t, p384Root, &k.rsa[1].PublicKey, k.p384))
	}
	// leaf keys of every kind
	for _, pub := range []any{&k.p224.PublicKey, &k.p521.PublicKey, k.ed[1].Public(), &k.rsa[1].PublicKey} {
		t := tmpl("leaf key")
		addc(create(t, edRoot, pub, k.ed[0]))
	}
	// SANs of every kind, odd names
	{
		t := tmpl("sans")
		t.DNSNames = []string{"www.example.com", "*.example.com", "xn--bcher-kva.example", "UPPER.Example.COM", "trailing.dot.", "under_score.test", "a..b", "*.*.example", "-lead.example", "a b.example", ""}
		t.EmailAddresses = []string{"a@example.com", "UPPER@EXAMPLE.COM", "weird\"q@ex", "@example.com", "noat"}
		t.IPAddresses = []net.IP{ip("192.0.2.1"), ip("2001:db8::1"), ip("::1"), ip("0.0.0.0"), ip("::ffff:10.0.0.1")}
		t.URIs = []*url.URL{u("https://example.com/a?b=c#d"), u("urn:x:y"), u("spiffe://td/ns/a"), u("https://example.com/a%7Bb/%41"), u("mailto:a@example.com"), u("https://[2001:db8::1]:443/")}
		addc(create(t, p256Root, &k.p256[2].PublicKey, k.p256[0]))
	}
	{
		// raw names: a 16 byte IPv4-mapped address, a 5 byte IP, otherName,
		// directoryName, registeredID, x400, an unparsed URI brace
		t := tmpl("raw sans")
		t.ExtraExtensions = []pkix.Extension{sanRaw(
			tlv(0x87, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 10, 0, 0, 2}),
			tlv(0xa0, append(mustMarshal(oidOf("1.3.6.1.4.1.311.20.2.3")), tlv(0xa0, mustMarshal("upn@example.com"))...)),
			tlv(0xa4, mustMarshal(pkix.Name{CommonName: "dir"}.ToRDNSequence())),
			tlv(0x88, []byte{0x2a, 0x03}),
			tlv(0x86, []byte("https://a{b}.example/|x")),
			tlv(0x82, []byte("raw.example")),
		)}
		addc(create(t, p256Root, &k.p256[2].PublicKey, k.p256[0]))
		t0 := tmpl("uri case")
		t0.ExtraExtensions = []pkix.Extension{sanRaw(tlv(0x86, []byte("HTTPS://Example.com/a%7bb")))}
		addc(create(t0, p256Root, &k.p256[2].PublicKey, k.p256[0]))
		t1 := tmpl("mapped ip")
		t1.ExtraExtensions = []pkix.Extension{sanRaw(tlv(0x87, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 10, 0, 0, 3}))}
		addc(create(t1, p256Root, &k.p256[2].PublicKey, k.p256[0]))
		t2 := tmpl("bad ip")
		t2.ExtraExtensions = []pkix.Extension{sanRaw(tlv(0x87, []byte{1, 2, 3, 4, 5}))}
		addc(create(t2, p256Root, &k.p256[2].PublicKey, k.p256[0]))
		t3 := tmpl("")
		t3.Subject = pkix.Name{}
		t3.DNSNames = []string{"nosubject.example"}
		addc(create(t3, p256Root, &k.p256[2].PublicKey, k.p256[0]))
		t4 := tmpl("empty san")
		t4.ExtraExtensions = []pkix.Extension{ext("2.5.29.17", false, seq())}
		addc(create(t4, p256Root, &k.p256[2].PublicKey, k.p256[0]))
		t5 := tmpl("non-ascii dns")
		t5.ExtraExtensions = []pkix.Extension{sanRaw(tlv(0x82, []byte("bücher.example")))}
		addc(create(t5, p256Root, &k.p256[2].PublicKey, k.p256[0]))
	}
	// key usages and extended key usages
	{
		t := tmpl("all ku")
		t.KeyUsage = 511
		t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageAny, x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageCodeSigning, x509.ExtKeyUsageEmailProtection, x509.ExtKeyUsageIPSECEndSystem, x509.ExtKeyUsageIPSECTunnel, x509.ExtKeyUsageIPSECUser, x509.ExtKeyUsageTimeStamping, x509.ExtKeyUsageOCSPSigning, x509.ExtKeyUsageMicrosoftServerGatedCrypto, x509.ExtKeyUsageNetscapeServerGatedCrypto, x509.ExtKeyUsageMicrosoftCommercialCodeSigning, x509.ExtKeyUsageMicrosoftKernelCodeSigning}
		t.UnknownExtKeyUsage = []asn1.ObjectIdentifier{{1, 2, 3, 4}, {2, 999, 1}}
		addc(create(t, rsaRoot, &k.p256[3].PublicKey, k.rsa[0]))
		t2 := tmpl("ku bits")
		t2.ExtraExtensions = []pkix.Extension{ext("2.5.29.15", true, mustMarshal(asn1.BitString{Bytes: []byte{0x80, 0x80}, BitLength: 9}))}
		addc(create(t2, rsaRoot, &k.p256[3].PublicKey, k.rsa[0]))
		t3 := tmpl("ku empty")
		t3.ExtraExtensions = []pkix.Extension{ext("2.5.29.15", true, mustMarshal(asn1.BitString{}))}
		addc(create(t3, rsaRoot, &k.p256[3].PublicKey, k.rsa[0]))
	}
	// basic constraints
	for i, m := range []struct {
		ca, bcv, zero bool
		n             int
	}{{true, true, true, 0}, {true, true, false, 0}, {true, true, false, 3}, {false, true, false, 0}, {true, true, false, -1}} {
		t := tmpl(fmt.Sprint("bc ", i))
		t.IsCA, t.BasicConstraintsValid, t.MaxPathLenZero, t.MaxPathLen = m.ca, m.bcv, m.zero, m.n
		addc(create(t, p256Root, &k.p256[3].PublicKey, k.p256[0]))
	}
	{
		t := tmpl("bc raw")
		t.ExtraExtensions = []pkix.Extension{ext("2.5.29.19", true, seq(mustMarshal(true), mustMarshal(-1)))}
		addc(create(t, p256Root, &k.p256[3].PublicKey, k.p256[0]))
		t2 := tmpl("bc huge")
		t2.ExtraExtensions = []pkix.Extension{ext("2.5.29.19", true, seq(mustMarshal(true), mustMarshal(new(big.Int).Lsh(big.NewInt(1), 70))))}
		addc(create(t2, p256Root, &k.p256[3].PublicKey, k.p256[0]))
	}
	// AIA, CRL distribution points, key IDs
	{
		t := tmpl("aia")
		t.OCSPServer = []string{"http://ocsp.example.com", "http://ocsp2.example.com/a b"}
		t.IssuingCertificateURL = []string{"http://ca.example.com/ca.crt"}
		t.CRLDistributionPoints = []string{"http://crl.example.com/1.crl", "ldap://crl.example.com/cn=x"}
		t.SubjectKeyId = []byte{1, 2, 3, 4, 5}
		addc(create(t, p256Root, &k.p256[3].PublicKey, k.p256[0]))
	}
	// policies, mappings, constraints, inhibitAnyPolicy
	{
		t := caTmpl("policies")
		t.Policies = []x509.OID{must(x509.ParseOID("1.2.3.4")), must(x509.ParseOID("2.5.29.32.0")), must(x509.ParseOID("1.2.3.18446744073709551616")), must(x509.ParseOID("2.999.1"))}
		pm := seq(seq(mustMarshal(oidOf("1.2.3.4")), mustMarshal(oidOf("1.2.3.5"))), seq(mustMarshal(oidOf("1.5")), mustMarshal(oidOf("1.6"))))
		pc := seq(tlv(0x80, []byte{0}), tlv(0x81, []byte{2}))
		t.ExtraExtensions = []pkix.Extension{ext("2.5.29.33", true, pm), ext("2.5.29.36", true, pc), ext("2.5.29.54", true, mustMarshal(1))}
		addc(create(t, rsaRoot, &k.p256[4].PublicKey, k.rsa[0]))
		t2 := caTmpl("policy constraints one")
		t2.ExtraExtensions = []pkix.Extension{ext("2.5.29.36", true, seq(tlv(0x81, []byte{0}))), ext("2.5.29.54", false, mustMarshal(0))}
		addc(create(t2, rsaRoot, &k.p256[4].PublicKey, k.rsa[0]))
		t3 := caTmpl("policy constraints empty")
		t3.ExtraExtensions = []pkix.Extension{ext("2.5.29.36", true, seq())}
		addc(create(t3, rsaRoot, &k.p256[4].PublicKey, k.rsa[0]))
	}
	// name constraints of every kind
	for i, crit := range []bool{true, false} {
		t := caTmpl(fmt.Sprint("nc ", i))
		t.PermittedDNSDomainsCritical = crit
		t.PermittedDNSDomains = []string{"example.com", ".example.org", ""}
		t.ExcludedDNSDomains = []string{"bad.example.com"}
		t.PermittedIPRanges = []*net.IPNet{ipnet("10.0.0.0/8"), ipnet("2001:db8::/32"), ipnet("0.0.0.0/0")}
		t.ExcludedIPRanges = []*net.IPNet{ipnet("10.1.0.0/16")}
		t.PermittedEmailAddresses = []string{"a@example.com", "example.com", ".example.net"}
		t.ExcludedEmailAddresses = []string{"bad@example.com"}
		t.PermittedURIDomains = []string{".example.com", "example.org"}
		t.ExcludedURIDomains = []string{"bad.example.com"}
		addc(create(t, rsaRoot, &k.p256[4].PublicKey, k.rsa[0]))
	}
	{
		// a raw IP subtree with an unmasked address, and one of 5 bytes
		t := caTmpl("nc raw")
		sub := func(name []byte) []byte { return seq(name) }
		t.ExtraExtensions = []pkix.Extension{ext("2.5.29.30", true, seq(tlv(0xa0, append(sub(tlv(0x87, []byte{10, 1, 2, 3, 255, 0, 0, 0})), sub(tlv(0xa4, mustMarshal(pkix.Name{CommonName: "dirnc"}.ToRDNSequence())))...))))}
		addc(create(t, rsaRoot, &k.p256[4].PublicKey, k.rsa[0]))
		t2 := caTmpl("nc bad mask")
		t2.ExtraExtensions = []pkix.Extension{ext("2.5.29.30", true, seq(tlv(0xa0, seq(tlv(0x87, []byte{10, 0, 0, 0, 255, 0, 255, 0})))))}
		addc(create(t2, rsaRoot, &k.p256[4].PublicKey, k.rsa[0]))
	}
	// unknown extensions
	{
		t := tmpl("unknown crit")
		t.ExtraExtensions = []pkix.Extension{ext("1.2.3.4.5", true, []byte{5, 0}), ext("1.2.3.4.6", false, []byte{1, 2, 3})}
		addc(create(t, p256Root, &k.p256[5].PublicKey, k.p256[0]))
		t2 := tmpl("dup ext")
		t2.ExtraExtensions = []pkix.Extension{ext("1.2.3.4.5", false, []byte{5, 0}), ext("1.2.3.4.5", false, []byte{5, 0})}
		addc(create(t2, p256Root, &k.p256[5].PublicKey, k.p256[0]))
	}
	// names: several RDNs, multi-valued, string kinds
	{
		t := tmpl("names")
		t.Subject = pkix.Name{Country: []string{"US", "DE"}, Organization: []string{"Org, Inc.", "Two+Plus"}, OrganizationalUnit: []string{"#hash", " space "}, Locality: []string{"Zürich"}, Province: []string{"P"}, StreetAddress: []string{"1 Main \"St\""}, PostalCode: []string{"12345"}, SerialNumber: "SN1", CommonName: "a=b<c>;d\\e",
			ExtraNames: []pkix.AttributeTypeAndValue{{Type: oidOf("1.2.840.113549.1.9.1"), Value: "e@example.com"}, {Type: oidOf("2.5.4.3"), Value: "second cn"}, {Type: oidOf("1.2.3.4"), Value: "unknown attr"}}}
		addc(create(t, p256Root, &k.p256[5].PublicKey, k.p256[0]))
		// raw subject: a multi-valued RDN and T61, BMP, Universal strings
		atv := func(oid string, tag byte, v []byte) []byte { return seq(mustMarshal(oidOf(oid)), tlv(tag, v)) }
		set := func(parts ...[]byte) []byte {
			var b []byte
			for _, p := range parts {
				b = append(b, p...)
			}
			return tlv(0x31, b)
		}
		subj := seq(
			set(atv("2.5.4.3", 0x0c, []byte("multi")), atv("2.5.4.10", 0x13, []byte("Printable"))),
			set(atv("2.5.4.11", 0x14, []byte("T61 \xe9t\xe9"))),
			set(atv("2.5.4.7", 0x1e, []byte{0, 'B', 0, 'M', 0x4e, 0x2d})),
			set(atv("2.5.4.8", 0x16, []byte("ia5"))),
			set(atv("2.5.4.9", 0x1c, []byte{0, 0, 0, 'U'})),
			set(atv("2.5.4.3", 0x0c, []byte("last cn"))),
		)
		t2 := tmpl("raw subject")
		t2.RawSubject = subj
		addc(create(t2, p256Root, &k.p256[5].PublicKey, k.p256[0]))
	}
	// surgery: v1, serials, times, other SPKIs, SHA-1 signatures
	leaf := create(tmpl("surgery"), rsaRoot, &k.p256[5].PublicKey, k.rsa[0])
	surg := func(alg x509.SignatureAlgorithm, f func([]asn1.RawValue) []asn1.RawValue) {
		certs = append(certs, base{"cert", resign(leaf.Raw, alg, k.rsa[0], f)})
	}
	surg(x509.SHA256WithRSA, func(e []asn1.RawValue) []asn1.RawValue { // v1: no version, no extensions
		return e[1:7]
	})
	surg(x509.SHA256WithRSA, func(e []asn1.RawValue) []asn1.RawValue { // v2 with extensions
		e[0] = asn1.RawValue{FullBytes: tlv(0xa0, mustMarshal(1))}
		return e
	})
	surg(x509.SHA256WithRSA, func(e []asn1.RawValue) []asn1.RawValue { // explicit v1 (DEFAULT written)
		e[0] = asn1.RawValue{FullBytes: tlv(0xa0, mustMarshal(0))}
		return e[:7]
	})
	for _, sn := range []*big.Int{big.NewInt(-5), big.NewInt(0), new(big.Int).SetBytes(make20(21)), new(big.Int).SetBytes(make20(30)), new(big.Int).Neg(new(big.Int).SetBytes(make20(20)))} {
		sn := sn
		surg(x509.SHA256WithRSA, func(e []asn1.RawValue) []asn1.RawValue {
			e[1] = asn1.RawValue{FullBytes: intDER(sn)}
			return e
		})
	}
	tm := func(tag byte, s string) []byte { return tlv(tag, []byte(s)) }
	for _, v := range [][2][]byte{
		{tm(0x17, "500101000000Z"), tm(0x17, "491231235959Z")},
		{tm(0x18, "19500101000000Z"), tm(0x18, "20500101000000Z")},
		{tm(0x17, "000101000000Z"), tm(0x18, "99991231235959Z")},
		{tm(0x18, "16000101000000Z"), tm(0x18, "22620411235947Z")},
		{tm(0x17, "2401010000Z"), tm(0x17, "250101000000+0100")},
		{tm(0x18, "20240101000000.5Z"), tm(0x18, "20250101000000")},
		{tm(0x18, "20240230000000Z"), tm(0x17, "240101000060Z")},
		{tm(0x17, "240101000000Z"), tm(0x13, "20250101000000Z")},
	} {
		v := v
		surg(x509.SHA256WithRSA, func(e []asn1.RawValue) []asn1.RawValue {
			e[4] = asn1.RawValue{FullBytes: seq(v[0], v[1])}
			return e
		})
	}
	x25519spki := must(x509.MarshalPKIXPublicKey(k.x25519.PublicKey()))
	unknownSpki := seq(seq(mustMarshal(oidOf("1.2.3.4.5.6"))), mustMarshal(asn1.BitString{Bytes: []byte{1, 2, 3}, BitLength: 24}))
	ed448Spki := seq(seq(mustMarshal(oidOf("1.3.101.113"))), mustMarshal(asn1.BitString{Bytes: make([]byte, 57), BitLength: 57 * 8}))
	for _, spki := range [][]byte{x25519spki, unknownSpki, ed448Spki} {
		spki := spki
		surg(x509.SHA256WithRSA, func(e []asn1.RawValue) []asn1.RawValue {
			e[6] = asn1.RawValue{FullBytes: spki}
			return e
		})
	}
	// SHA-1 and MD5 signature algorithm identifiers (signed with SHA-256:
	// parses; check_signature_from refuses)
	for _, oid := range []string{"1.2.840.113549.1.1.5", "1.2.840.113549.1.1.4", "1.2.840.10045.4.1", "1.2.3.4"} {
		alg := seq(mustMarshal(oidOf(oid)), []byte{5, 0})
		d := resign(leaf.Raw, x509.SHA256WithRSA, k.rsa[0], func(e []asn1.RawValue) []asn1.RawValue {
			e[2] = asn1.RawValue{FullBytes: alg}
			return e
		})
		o := elems(d)
		certs = append(certs, base{"cert", seq(o[0].FullBytes, alg, o[2].FullBytes)})
	}
	for _, c := range []*x509.Certificate{rsaRoot, p256Root, p384Root, p521Root, edRoot} {
		issuer[c.Subject.CommonName] = c
	}

	// ---- CSRs ----
	for i, key := range []crypto.Signer{k.rsa[1], k.p256[1], k.p384, k.p521, k.ed[1]} {
		r := &x509.CertificateRequest{Subject: pkix.Name{CommonName: fmt.Sprint("csr ", i), Organization: []string{"O"}},
			DNSNames: []string{"csr.example.com", "*.csr.example"}, EmailAddresses: []string{"c@example.com"},
			IPAddresses: []net.IP{ip("192.0.2.9"), ip("::2")}, URIs: []*url.URL{u("spiffe://td/csr")}}
		if i == 1 {
			r.ExtraExtensions = []pkix.Extension{ext("2.5.29.15", true, mustMarshal(asn1.BitString{Bytes: []byte{0x80}, BitLength: 1})), ext("1.2.3.4", false, []byte{5, 0})}
		}
		if i == 0 {
			r.SignatureAlgorithm = x509.SHA384WithRSAPSS
		}
		csrs = append(csrs, base{"csr", must(x509.CreateCertificateRequest(rand.Reader, r, key))})
	}
	{
		plain := must(x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: "attrs"}, DNSNames: []string{"attrs.example"}}, k.p256[1]))
		attr := func(oid string, vals ...[]byte) []byte {
			var b []byte
			for _, v := range vals {
				b = append(b, v...)
			}
			return seq(mustMarshal(oidOf(oid)), tlv(0x31, b))
		}
		pw := attr("1.2.840.113549.1.9.7", tlv(0x13, []byte("secret")))
		un := attr("1.2.840.113549.1.9.2", tlv(0x0c, []byte("unstructured")), tlv(0x16, []byte("second")))
		er := attr("1.2.840.113549.1.9.14", seq(seq(mustMarshal(oidOf("2.5.29.17")), tlv(0x04, seq(tlv(0x82, []byte("er.example")))))))
		er2 := attr("1.2.840.113549.1.9.14", seq(seq(mustMarshal(oidOf("1.2.3.9")), tlv(0x04, []byte{5, 0}))))
		notattr := tlv(0x04, []byte("x"))
		for _, attrs := range [][]byte{pw, append(pw, er...), append(append(un, er...), pw...), append(er, er2...), append(notattr, er...), {}} {
			attrs := attrs
			csrs = append(csrs, base{"csr", resign(plain, x509.ECDSAWithSHA256, k.p256[1], func(e []asn1.RawValue) []asn1.RawValue {
				e[3] = asn1.RawValue{FullBytes: tlv(0xa0, attrs)}
				return e
			})})
		}
		csrs = append(csrs, base{"csr", resign(plain, x509.ECDSAWithSHA256, k.p256[1], func(e []asn1.RawValue) []asn1.RawValue {
			e[0] = asn1.RawValue{FullBytes: mustMarshal(1)}
			return e
		})})
		csrs = append(csrs, base{"csr", resign(plain, x509.ECDSAWithSHA256, k.p256[1], func(e []asn1.RawValue) []asn1.RawValue {
			e[2] = asn1.RawValue{FullBytes: x25519spki}
			return e
		})})
	}

	// ---- CRLs ----
	for i, iss := range []struct {
		c   *x509.Certificate
		key crypto.Signer
	}{{rsaRoot, k.rsa[0]}, {p256Root, k.p256[0]}, {edRoot, k.ed[0]}, {p521Root, k.p521}} {
		var entries []x509.RevocationListEntry
		for r := 0; r <= 10; r++ {
			if r == 7 {
				continue
			}
			e := x509.RevocationListEntry{SerialNumber: big.NewInt(int64(100 + r)), RevocationTime: T0.Add(-time.Duration(r) * time.Hour), ReasonCode: r}
			if r == 3 {
				e.ExtraExtensions = []pkix.Extension{ext("2.5.29.24", false, mustMarshal(T0.Add(-48*time.Hour)))}
			}
			entries = append(entries, e)
		}
		rl := &x509.RevocationList{Number: new(big.Int).SetBytes(make20(i * 6)), ThisUpdate: T0, NextUpdate: T0.Add(7 * 24 * time.Hour), RevokedCertificateEntries: entries}
		if i == 1 {
			rl.ExtraExtensions = []pkix.Extension{ext("2.5.29.28", true, seq(tlv(0x81, []byte{0xff})))}
			rl.RevokedCertificateEntries = nil
		}
		crls = append(crls, base{"crl", must(x509.CreateRevocationList(rand.Reader, rl, iss.c, iss.key))})
	}
	{
		rl := must(x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(9), ThisUpdate: T0, NextUpdate: T0.Add(time.Hour), RevokedCertificateEntries: []x509.RevocationListEntry{{SerialNumber: big.NewInt(1), RevocationTime: T0}}}, p256Root, k.p256[0]))
		edits := []func([]asn1.RawValue) []asn1.RawValue{
			func(e []asn1.RawValue) []asn1.RawValue { return append(e[:4:4], e[5:]...) }, // no nextUpdate
			func(e []asn1.RawValue) []asn1.RawValue { return e[1:6] },                    // v1: no version, no extensions
			func(e []asn1.RawValue) []asn1.RawValue { // GeneralizedTime thisUpdate in 2050
				e[3] = asn1.RawValue{FullBytes: tm(0x18, "20500101000000Z")}
				e[4] = asn1.RawValue{FullBytes: tm(0x18, "20510101000000Z")}
				return e
			},
			func(e []asn1.RawValue) []asn1.RawValue { // an entry with a negative serial and an invalidity date
				e[5] = asn1.RawValue{FullBytes: seq(seq(intDER(big.NewInt(-3)), tm(0x17, "260101000000Z")), seq(intDER(big.NewInt(0)), tm(0x18, "20260101000000Z"), seq(seq(mustMarshal(oidOf("2.5.29.21")), tlv(0x04, tlv(0x0a, []byte{99}))))))}
				return e
			},
			func(e []asn1.RawValue) []asn1.RawValue { // an empty revoked list
				e[5] = asn1.RawValue{FullBytes: seq()}
				return e
			},
			func(e []asn1.RawValue) []asn1.RawValue { // a version of 2
				e[0] = asn1.RawValue{FullBytes: mustMarshal(2)}
				return e
			},
		}
		for _, f := range edits {
			crls = append(crls, base{"crl", resign(rl, x509.ECDSAWithSHA256, k.p256[0], f)})
		}
	}
	return
}

func make20(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(0x5a + i)
	}
	if n > 0 {
		b[0] = 0x7f
	}
	return b
}

// mutate returns a mutated copy of der.
func mutate(r *mrand.Rand, der []byte) ([]byte, string) {
	b := append([]byte(nil), der...)
	n := 1 + r.Intn(3)
	what := ""
	for i := 0; i < n; i++ {
		if len(b) == 0 {
			break
		}
		p := r.Intn(len(b))
		// bias toward the start, where the headers and the TBS are
		if r.Intn(2) == 0 {
			p = r.Intn(min(len(b), 400))
		}
		switch r.Intn(7) {
		case 0:
			b[p] ^= 1 << r.Intn(8)
			what += "flip "
		case 1:
			b[p] = byte(r.Intn(256))
			what += "byte "
		case 2:
			b = b[:p]
			what += "trunc "
		case 3:
			b = append(b[:p:p], append([]byte{byte(r.Intn(256))}, b[p:]...)...)
			what += "insert "
		case 4:
			// a length byte: the byte after a tag-looking byte
			for j := p; j < len(b)-1; j++ {
				if b[j] == 0x30 || b[j] == 0x04 || b[j] == 0x02 || b[j] == 0x06 || b[j] == 0xa0 || b[j] == 0xa3 || b[j] == 0x31 || b[j] == 0x0c || b[j] == 0x13 || b[j] == 0x17 {
					if r.Intn(2) == 0 {
						b[j+1]++
					} else {
						b[j+1]--
					}
					break
				}
			}
			what += "len "
		case 5:
			// a tag byte replaced by another tag
			tags := []byte{0x30, 0x31, 0x02, 0x04, 0x05, 0x06, 0x0c, 0x13, 0x14, 0x16, 0x17, 0x18, 0x1e, 0x80, 0x81, 0x82, 0x86, 0x87, 0xa0, 0xa3}
			for j := p; j < len(b); j++ {
				for _, t := range tags {
					if b[j] == t {
						b[j] = tags[r.Intn(len(tags))]
						j = len(b)
						break
					}
				}
			}
			what += "tag "
		case 6:
			// delete a run
			q := min(len(b), p+1+r.Intn(8))
			b = append(b[:p:p], b[q:]...)
			what += "delete "
		}
	}
	return b, what
}
