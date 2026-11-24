// std/x509 against Go's crypto/x509.
//
//	compare gen W N SEED  writes W/cases.txt (`KIND id args`), W/expect.txt
//	                      (`id answer`) and W/mk.txt (Go's documents for the
//	                      create cases); N mutations per base document
//	compare cmp W         compares W/xo.txt with W/expect.txt and prints
//	                      PASS/FAIL/KNOWN lines
//
// Answers are written the same way by ../main.xo: parse results are
// `OK k=v ...` (summary.go) or `E hex(msg)`; verify-type results `OK ...`
// or `E KIND hex(msg)` with Go's error type (decision 0643).
package main

import (
	"bufio"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"fmt"
	mrand "math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type gen struct {
	cases, expect, mk, lax *bufio.Writer
	n                      int
}

func (g *gen) out(kind, args, want string) {
	g.n++
	fmt.Fprintf(g.cases, "%s %d %s\n", kind, g.n, args)
	fmt.Fprintf(g.expect, "%d %s\n", g.n, want)
}

func parseAns(kind string, der []byte) string {
	switch kind {
	case "cert":
		c, err := x509.ParseCertificate(der)
		if err != nil {
			return errAns(err)
		}
		return certSummary(c)
	case "csr":
		c, err := x509.ParseCertificateRequest(der)
		if err != nil {
			return errAns(err)
		}
		return csrSummary(c)
	default:
		c, err := x509.ParseRevocationList(der)
		if err != nil {
			return errAns(err)
		}
		return crlSummary(c)
	}
}

func okOr(err error) string {
	if err != nil {
		return errKindAns(err)
	}
	return "OK"
}

func main() {
	switch os.Args[1] {
	case "gen":
		n, _ := strconv.Atoi(os.Args[3])
		seed, _ := strconv.ParseInt(os.Args[4], 10, 64)
		doGen(os.Args[2], n, seed)
	case "cmp":
		os.Exit(doCmp(os.Args[2]))
	}
}

func create3(w string) (*os.File, *bufio.Writer) {
	f, err := os.Create(w)
	if err != nil {
		panic(err)
	}
	return f, bufio.NewWriterSize(f, 1<<20)
}

func doGen(w string, n int, seed int64) {
	f1, cases := create3(filepath.Join(w, "cases.txt"))
	f2, expect := create3(filepath.Join(w, "expect.txt"))
	f3, mk := create3(filepath.Join(w, "mk.txt"))
	f4, lax := create3(filepath.Join(w, "lax.txt"))
	g := &gen{cases: cases, expect: expect, mk: mk, lax: lax}
	r := mrand.New(mrand.NewSource(seed))
	k := newKeys()

	// 1. parse: bases and their mutations
	certs, csrs, crls, _ := k.bases()
	var good []base
	for _, b := range append(append(certs, csrs...), crls...) {
		g.out(b.kind, h(b.der), parseAns(b.kind, b.der))
		good = append(good, b)
		for i := 0; i < n; i++ {
			m, _ := mutate(r, b.der)
			g.out(b.kind, h(m), parseAns(b.kind, m))
			if !wellFormed(m) {
				fmt.Fprintf(g.lax, "%d\n", g.n)
			}
			if b.kind == "csr" {
				if c, err := x509.ParseCertificateRequest(m); err == nil {
					g.out("rsig", h(m), okOr(c.CheckSignature()))
					if !wellFormed(m) {
						fmt.Fprintf(g.lax, "%d\n", g.n)
					}
				}
			}
		}
		if b.kind == "csr" {
			c := must(x509.ParseCertificateRequest(b.der))
			g.out("rsig", h(b.der), okOr(c.CheckSignature()))
		}
	}
	// ParseCertificates and PEM of several, one of them mutated at times
	for i := 0; i < 20+n; i++ {
		var der []byte
		var pemText []byte
		for j := 0; j < 1+r.Intn(3); j++ {
			d := pick(r, certs).der
			if r.Intn(4) == 0 {
				d, _ = mutate(r, d)
			}
			der = append(der, d...)
			typ := "CERTIFICATE"
			if r.Intn(6) == 0 {
				typ = "PRIVATE KEY"
			}
			pemText = append(pemText, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: d})...)
		}
		cs, err := x509.ParseCertificates(der)
		g.out("certs", h(der), certsAns(cs, err))
		var pc []*x509.Certificate
		var perr error
		rest := pemText
		for {
			var b *pem.Block
			b, rest = pem.Decode(rest)
			if b == nil {
				break
			}
			if b.Type != "CERTIFICATE" {
				continue
			}
			c, err := x509.ParseCertificate(b.Bytes)
			if err != nil {
				perr = err
				break
			}
			pc = append(pc, c)
		}
		g.out("pem", h(pemText), certsAns(pc, perr))
	}

	// 2. signatures between the bases: each certificate by each root
	roots := certs[:5]
	for _, c := range certs {
		cc, err := x509.ParseCertificate(c.der)
		if err != nil {
			continue
		}
		for _, p := range roots {
			pc := must(x509.ParseCertificate(p.der))
			g.out("csig", h(c.der)+" "+h(p.der), okOr(cc.CheckSignatureFrom(pc)))
		}
		// a flipped signature byte
		m := append([]byte(nil), c.der...)
		m[len(m)-3] ^= 1
		if mc, err := x509.ParseCertificate(m); err == nil {
			for _, p := range roots {
				pc := must(x509.ParseCertificate(p.der))
				if pc.Subject.String() == mc.Issuer.String() {
					g.out("csig", h(m)+" "+h(p.der), okOr(mc.CheckSignatureFrom(pc)))
				}
			}
		}
	}
	for _, l := range crls {
		cl, err := x509.ParseRevocationList(l.der)
		if err != nil {
			continue
		}
		for _, p := range append(roots, certs[5:12]...) {
			pc := must(x509.ParseCertificate(p.der))
			g.out("lsig", h(l.der)+" "+h(p.der), okOr(cl.CheckSignatureFrom(pc)))
		}
	}

	// 3. chain verification scenarios
	for s := 0; s < 40+2*n; s++ {
		k.scenario(r, s, g.out)
	}

	// 4. OIDs, key encodings
	oidCases(g)
	k.keyCases(g, r)

	// 5. create_certificate, create_request, create_revocation_list
	k.mkCases(g, r, 30+n)

	for _, f := range []*bufio.Writer{cases, expect, mk, lax} {
		f.Flush()
	}
	f4.Close()
	f1.Close()
	f2.Close()
	f3.Close()
}

func certsAns(cs []*x509.Certificate, err error) string {
	if err != nil {
		return errAns(err)
	}
	var o []string
	for _, c := range cs {
		o = append(o, sha8(c.Raw))
	}
	return fmt.Sprintf("OK %d %s", len(cs), list(o))
}

func oidCases(g *gen) {
	for _, s := range []string{"1.2.3", "2.5.29.32.0", "0.39", "0.40", "1.39", "1.40", "2.40", "2.999999999999999999999", "3.1", "1", "", "1.2.", ".1.2", "1..2", "01.2", "1.02", "-1.2", "1.2.3a", "1.2.18446744073709551615", "1.2.18446744073709551616", "2.18446744073709551535", "2.18446744073709551536", " 1.2", "1.2 ", "+1.2", "1.2.2147483647", "1.2.2147483648", "2.47", "0.0", "1.2.0"} {
		o, err := x509.ParseOID(s)
		g.out("oid", "P "+hs(s), oidAns(o, err))
	}
	const max = ^uint64(0)
	for _, l := range [][]uint64{{1, 2}, {2, max}, {2, max - 80}, {2, max - 79}, {0, 39}, {0, 40}, {1}, {}, {3, 1}, {2, 999, 3}, {1, 2, max}, {2, 40}, {1, 39, 0}} {
		o, err := x509.OIDFromInts(l)
		var s []string
		for _, v := range l {
			s = append(s, strconv.FormatUint(v, 10))
		}
		g.out("oid", "I "+list(s), oidAns(o, err))
	}
	for _, l := range [][]int{{1, 2, 3}, {-1, 2}, {1, -2}, {2, 100}, {0, 40}, {1}, {2, 5, 29, 15}} {
		o, err := x509.OIDFromASN1OID(l)
		var s []string
		for _, v := range l {
			s = append(s, strconv.Itoa(v))
		}
		g.out("oid", "A "+list(s), oidAns(o, err))
	}
	for _, b := range []string{"2a03", "", "80", "2a80", "2a8001", "2a03ff", "2b0601", "8100", "ffffffffffffffffff7f", "7f", "2a0080", "88378101", "818080808080808080807f"} {
		var o x509.OID
		raw, _ := hexDecode(b)
		err := o.UnmarshalBinary(raw)
		g.out("oid", "B "+h(raw), oidAns(o, err))
	}
}

func oidAns(o x509.OID, err error) string {
	if err != nil {
		return errAns(err)
	}
	der, _ := o.MarshalBinary()
	a := "-"
	if ao, ok := toASN1(o); ok {
		a = ao.String()
	}
	return fmt.Sprintf("OK %s %s %s", h(der), hs(o.String()), a)
}

func keyAlg(k any) string {
	switch k := k.(type) {
	case *rsa.PrivateKey, *rsa.PublicKey:
		return "Rsa"
	case ed25519.PrivateKey, ed25519.PublicKey:
		return "Ed25519"
	case *ecdsa.PrivateKey:
		return "EcdsaP" + strings.TrimPrefix(k.Curve.Params().Name, "P-")
	case *ecdsa.PublicKey:
		return "EcdsaP" + strings.TrimPrefix(k.Curve.Params().Name, "P-")
	}
	return fmt.Sprintf("%T", k)
}

// keyCases: every key encoding Go writes, through each of std/x509's
// parsers (a parser of another form gives Go's hint), then back through
// the matching marshal.
func (k *keys) keyCases(g *gen, r *mrand.Rand) {
	var ders [][]byte
	privs := []crypto.Signer{k.rsa[0], k.p224, k.p256[0], k.p384, k.p521, k.ed[0]}
	for _, p := range privs {
		ders = append(ders, must(x509.MarshalPKCS8PrivateKey(p)), must(x509.MarshalPKIXPublicKey(p.Public())))
		switch p := p.(type) {
		case *rsa.PrivateKey:
			ders = append(ders, x509.MarshalPKCS1PrivateKey(p), x509.MarshalPKCS1PublicKey(&p.PublicKey))
		case *ecdsa.PrivateKey:
			ders = append(ders, must(x509.MarshalECPrivateKey(p)))
		}
	}
	ders = append(ders, must(x509.MarshalPKCS8PrivateKey(k.x25519)), must(x509.MarshalPKIXPublicKey(k.x25519.PublicKey())))
	n := len(ders)
	for i := 0; i < n; i++ {
		for j := 0; j < 4; j++ {
			m, _ := mutate(r, ders[i])
			ders = append(ders, m)
		}
	}
	for _, d := range ders {
		// a DER Go reads but would write differently is not DER
		canon := wellFormed(d)
		for _, fn := range []string{"pkcs1priv", "ecpriv", "pkcs8priv", "pkcs1pub", "pkixpub"} {
			if a := keyAns(fn, d); strings.HasPrefix(a, "OK ") && !strings.HasSuffix(a, " "+sha8(d)) {
				canon = false
			}
		}
		for _, fn := range []string{"pkcs1priv", "ecpriv", "pkcs8priv", "pkcs1pub", "pkixpub"} {
			g.out("key", fn+" "+h(d), keyAns(fn, d))
			if !canon {
				fmt.Fprintf(g.lax, "%d\n", g.n)
			}
		}
	}
}

func keyAns(fn string, d []byte) string {
	var k any
	var err error
	var back func() []byte
	switch fn {
	case "pkcs1priv":
		var p *rsa.PrivateKey
		p, err = x509.ParsePKCS1PrivateKey(d)
		k, back = p, func() []byte { return x509.MarshalPKCS1PrivateKey(p) }
	case "ecpriv":
		var p *ecdsa.PrivateKey
		p, err = x509.ParseECPrivateKey(d)
		k, back = p, func() []byte { return must(x509.MarshalECPrivateKey(p)) }
	case "pkcs8priv":
		k, err = x509.ParsePKCS8PrivateKey(d)
		back = func() []byte { return must(x509.MarshalPKCS8PrivateKey(k)) }
	case "pkcs1pub":
		var p *rsa.PublicKey
		p, err = x509.ParsePKCS1PublicKey(d)
		k, back = p, func() []byte { return x509.MarshalPKCS1PublicKey(p) }
	case "pkixpub":
		k, err = x509.ParsePKIXPublicKey(d)
		back = func() []byte { return must(x509.MarshalPKIXPublicKey(k)) }
	}
	if err != nil {
		return errAns(err)
	}
	return "OK " + keyAlg(k) + " " + sha8(back())
}

func hexDecode(s string) ([]byte, error) {
	var b []byte
	_, err := fmt.Sscanf(s, "%x", &b)
	if s == "" {
		return nil, nil
	}
	return b, err
}

var _ = rand.Reader

// toASN1 is Go's unexported OID.toASN1OID: the arcs when every base 128
// value fits 31 bits.
func toASN1(o x509.OID) (asn1.ObjectIdentifier, bool) {
	der, _ := o.MarshalBinary()
	var vals []int
	v := int64(0)
	for _, b := range der {
		v = v<<7 | int64(b&0x7f)
		if v > 1<<31-1 {
			return nil, false
		}
		if b&0x80 == 0 {
			vals = append(vals, int(v))
			v = 0
		}
	}
	if len(vals) == 0 {
		return nil, false
	}
	var out asn1.ObjectIdentifier
	switch {
	case vals[0] < 80:
		out = asn1.ObjectIdentifier{vals[0] / 40, vals[0] % 40}
	default:
		out = asn1.ObjectIdentifier{2, vals[0] - 80}
	}
	return append(out, vals[1:]...), true
}

// wellFormed: d is one DER element whose constructed elements (explicit
// tags included) are exactly filled by well-formed elements. Go's
// encoding/asn1 reads an explicit tag whose content runs past its length.
func wellFormed(d []byte) bool {
	rest, ok := element(d)
	return ok && len(rest) == 0
}

func element(d []byte) ([]byte, bool) {
	if len(d) < 2 || d[0]&0x1f == 0x1f {
		return nil, false
	}
	tag := d[0]
	n, off := int(d[1]), 2
	if d[1]&0x80 != 0 {
		k := int(d[1] & 0x7f)
		if k == 0 || k > 3 || len(d) < 2+k {
			return nil, false
		}
		n = 0
		for i := 0; i < k; i++ {
			n = n<<8 | int(d[2+i])
		}
		off = 2 + k
	}
	if len(d)-off < n {
		return nil, false
	}
	body := d[off : off+n]
	if tag&0x20 != 0 {
		for len(body) > 0 {
			r, ok := element(body)
			if !ok {
				return nil, false
			}
			body = r
		}
	}
	return d[off+n:], true
}
