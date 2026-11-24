package main

import (
	"crypto"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"math/big"
	mrand "math/rand"
	"net"
	"net/url"
	"strings"
	"time"
)

// The create cases: a template (written `k=v;...` for main.xo) made into
// a certificate, request or CRL by Go here and by Xo there. Go's document
// goes to mk.txt; cmp checks Xo's against it: the same DER where the
// signature is deterministic (Ed25519, RSA PKCS #1 v1.5), else the same
// TBS and a signature Go accepts.

type tw struct{ parts []string }

func (t *tw) add(k, v string) { t.parts = append(t.parts, k+"="+v) }
func (t *tw) String() string {
	if len(t.parts) == 0 {
		return "-"
	}
	return strings.Join(t.parts, ";")
}

var sigAlgs = map[string]x509.SignatureAlgorithm{}

func init() {
	for a := x509.MD2WithRSA; a <= x509.PureEd25519; a++ {
		sigAlgs[a.String()] = a
	}
}

func pk8(k crypto.Signer) string { return h(must(x509.MarshalPKCS8PrivateKey(k))) }

func kuNamesOf(ku x509.KeyUsage) []string {
	var o []string
	for i, n := range kuNames {
		if ku&(1<<i) != 0 {
			o = append(o, n)
		}
	}
	return o
}

func (k *keys) mkCases(g *gen, r *mrand.Rand, n int) {
	type ca struct {
		c   *x509.Certificate
		key crypto.Signer
	}
	var cas []ca
	for i, key := range []crypto.Signer{k.rsa[0], k.p256[0], k.ed[0], k.p384} {
		t := caTmpl(fmt.Sprint("mk ca ", i))
		cas = append(cas, ca{create(t, nil, key.Public(), key), key})
	}
	{
		t := caTmpl("mk ca no crlsign")
		t.KeyUsage = x509.KeyUsageCertSign
		cas = append(cas, ca{create(t, nil, k.p256[1].Public(), k.p256[1]), k.p256[1]})
		t2 := tmpl("mk not ca")
		t2.KeyUsage = x509.KeyUsageCRLSign
		cas = append(cas, ca{create(t2, cas[0].c, k.p256[2].Public(), cas[0].key), k.p256[2]})
	}
	subjKeys := append(k.signers(), k.rsa[0], k.p224, k.p521)
	hexs := func(xs []string) string {
		var o []string
		for _, x := range xs {
			o = append(o, hs(x))
		}
		return list(o)
	}
	name := func(t *tw, nm *pkix.Name) {
		nm.CommonName = pick(r, []string{"mk", "mk leaf", "Zürich", "", "a,b+c"})
		if nm.CommonName != "" {
			t.add("cn", hs(nm.CommonName))
		}
		if r.Intn(2) == 0 {
			nm.Organization = subset(r, []string{"Org", "Two"}, 0.6)
			t.add("o", hexs(nm.Organization))
		}
		if r.Intn(3) == 0 {
			nm.OrganizationalUnit = []string{"Unit"}
			t.add("ou", hexs(nm.OrganizationalUnit))
		}
		if r.Intn(3) == 0 {
			nm.Country = []string{"US"}
			t.add("c", hexs(nm.Country))
		}
		if r.Intn(5) == 0 {
			nm.Locality, nm.Province, nm.StreetAddress, nm.PostalCode, nm.SerialNumber = []string{"L"}, []string{"P"}, []string{"S"}, []string{"9"}, "SN"
			t.add("l", hexs(nm.Locality))
			t.add("st", hexs(nm.Province))
			t.add("street", hexs(nm.StreetAddress))
			t.add("pc", hexs(nm.PostalCode))
			t.add("snm", hs(nm.SerialNumber))
		}
	}
	sans := func(t *tw, dns, em *[]string, ips *[]net.IP, uris *[]*url.URL) {
		*dns = subset(r, []string{"mk.example.com", "*.mk.example", "UP.example", "bücher.example"}, 0.3)
		if len(*dns) > 0 {
			t.add("dns", hexs(*dns))
		}
		*em = subset(r, []string{"a@example.com", "ü@example.com"}, 0.2)
		if len(*em) > 0 {
			t.add("em", hexs(*em))
		}
		var is []string
		for _, a := range subset(r, []string{"192.0.2.1", "2001:db8::5", "::ffff:1.2.3.4"}, 0.25) {
			*ips = append(*ips, net.ParseIP(a))
			is = append(is, a)
		}
		if len(is) > 0 {
			t.add("ip", hexs(is))
		}
		var us []string
		for _, a := range subset(r, []string{"spiffe://td/x", "https://example.com/a?b", "urn:mk"}, 0.2) {
			*uris = append(*uris, must(url.Parse(a)))
			us = append(us, a)
		}
		if len(us) > 0 {
			t.add("uri", hexs(us))
		}
	}
	xexts := func(t *tw) []pkix.Extension {
		var es []pkix.Extension
		var o []string
		if r.Intn(5) == 0 {
			e := ext("1.2.3.4.7", r.Intn(2) == 0, []byte{5, 0})
			es = append(es, e)
		}
		if r.Intn(8) == 0 {
			e := ext("2.5.29.17", false, seq(tlv(0x82, []byte("replaced.example"))))
			es = append(es, e)
		}
		for _, e := range es {
			o = append(o, fmt.Sprintf("%s:%s:%s", e.Id, b01(e.Critical), h(e.Value)))
		}
		if len(o) > 0 {
			t.add("xext", list(o))
		}
		return es
	}
	when := func() time.Time {
		switch r.Intn(6) {
		case 0:
			return time.Date(2051, 3, 4, 5, 6, 7, 0, time.UTC)
		case 1:
			return time.Date(1949, 12, 31, 23, 59, 59, 0, time.UTC)
		}
		return T0.Add(time.Duration(r.Intn(1000)-500) * time.Hour)
	}

	// certificates
	for i := 0; i < n; i++ {
		t := &tw{}
		key := pick(r, subjKeys)
		var parent *ca
		if r.Intn(3) != 0 {
			p := cas[r.Intn(4)]
			parent = &p
		}
		c := &x509.Certificate{}
		sn := make([]byte, 1+r.Intn(20))
		rand.Read(sn)
		sn[0] &= 0x7f
		if sn[0] == 0 {
			sn[0] = 1
		}
		c.SerialNumber = new(big.Int).SetBytes(sn)
		t.add("sn", h(sn))
		name(t, &c.Subject)
		c.NotBefore, c.NotAfter = when(), when()
		t.add("nb", fmt.Sprint(c.NotBefore.Unix()))
		t.add("na", fmt.Sprint(c.NotAfter.Unix()))
		sans(t, &c.DNSNames, &c.EmailAddresses, &c.IPAddresses, &c.URIs)
		if r.Intn(3) == 0 {
			c.IsCA = true
			t.add("ca", "1")
		}
		switch r.Intn(6) {
		case 0:
			c.MaxPathLen, c.MaxPathLenZero = 0, true
			t.add("mpl", "0")
		case 1:
			c.MaxPathLen = 2
			t.add("mpl", "2")
		}
		if r.Intn(5) == 0 {
			t.add("bcv", "1")
			c.BasicConstraintsValid = true
		}
		if c.IsCA || c.MaxPathLenZero || c.MaxPathLen > 0 {
			c.BasicConstraintsValid = true
		}
		if r.Intn(2) == 0 {
			c.KeyUsage = x509.KeyUsage(r.Intn(512))
			if c.KeyUsage != 0 {
				t.add("ku", list(kuNamesOf(c.KeyUsage)))
			}
		}
		if r.Intn(2) == 0 {
			var en []string
			for _, e := range subset(r, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageAny, x509.ExtKeyUsageOCSPSigning, x509.ExtKeyUsageTimeStamping}, 0.4) {
				c.ExtKeyUsage = append(c.ExtKeyUsage, e)
				en = append(en, ekuName[e])
			}
			if r.Intn(3) == 0 {
				c.UnknownExtKeyUsage = []asn1.ObjectIdentifier{{1, 2, 3, 4}}
				en = append(en, "1.2.3.4")
			}
			if len(en) > 0 {
				t.add("eku", list(en))
			}
		}
		if r.Intn(4) == 0 {
			c.SubjectKeyId = []byte{9, 8, 7}
			t.add("ski", h(c.SubjectKeyId))
		}
		if r.Intn(4) == 0 {
			c.OCSPServer = []string{"http://ocsp.example"}
			c.IssuingCertificateURL = []string{"http://ca.example/c.crt"}
			c.CRLDistributionPoints = []string{"http://crl.example/1.crl"}
			t.add("ocsp", hexs(c.OCSPServer))
			t.add("iurl", hexs(c.IssuingCertificateURL))
			t.add("crldp", hexs(c.CRLDistributionPoints))
		}
		if r.Intn(5) == 0 {
			c.PermittedDNSDomainsCritical = r.Intn(2) == 0
			if c.PermittedDNSDomainsCritical {
				t.add("pdc", "1")
			}
			c.PermittedDNSDomains = []string{".example.com"}
			c.ExcludedDNSDomains = []string{"bad.example.com"}
			c.PermittedIPRanges = []*net.IPNet{ipnet("10.0.0.0/8")}
			c.ExcludedIPRanges = []*net.IPNet{ipnet("2001:db8::/32")}
			c.PermittedEmailAddresses = []string{"example.com"}
			c.ExcludedEmailAddresses = []string{"x@example.com"}
			c.PermittedURIDomains = []string{".example.com"}
			c.ExcludedURIDomains = []string{"bad.example.com"}
			t.add("pdns", hexs(c.PermittedDNSDomains))
			t.add("edns", hexs(c.ExcludedDNSDomains))
			t.add("pip", hexs([]string{"10.0.0.0/8"}))
			t.add("eip", hexs([]string{"2001:db8::/32"}))
			t.add("pem", hexs(c.PermittedEmailAddresses))
			t.add("eem", hexs(c.ExcludedEmailAddresses))
			t.add("puri", hexs(c.PermittedURIDomains))
			t.add("euri", hexs(c.ExcludedURIDomains))
		}
		if r.Intn(4) == 0 {
			ps := subset(r, []string{"1.2.3.4", "2.5.29.32.0", "1.2.99999999999999999999"}, 0.6)
			for _, p := range ps {
				c.Policies = append(c.Policies, must(x509.ParseOID(p)))
			}
			if len(ps) > 0 {
				t.add("pol", list(ps))
			}
		}
		signer := key
		if parent != nil {
			signer = parent.key
		}
		if r.Intn(5) == 0 {
			sa := pick(r, []string{"SHA384-RSA", "SHA512-RSA", "SHA256-RSAPSS", "SHA384-RSAPSS", "ECDSA-SHA384", "ECDSA-SHA512", "ECDSA-SHA256", "Ed25519", "SHA1-RSA"})
			c.SignatureAlgorithm = sigAlgs[sa]
			t.add("sa", sa)
		}
		c.ExtraExtensions = xexts(t)
		pc, pkh, pkey := c, "-", "-"
		if parent != nil {
			pc, pkh, pkey = parent.c, h(parent.c.Raw), pk8(parent.key)
		}
		args := fmt.Sprintf("%s %s %s %s", pk8(key), pkh, pkey, t)
		der, err := x509.CreateCertificate(rand.Reader, c, pc, key.Public(), signer)
		if err != nil {
			g.out("mkcert", args, errAns(err))
			continue
		}
		g.out("mkcert", args, "CHECK")
		fmt.Fprintf(g.mk, "%d %s %s\n", g.n, h(der), pkh)
	}

	// requests
	for i := 0; i < n/2; i++ {
		t := &tw{}
		key := pick(r, subjKeys)
		q := &x509.CertificateRequest{}
		name(t, &q.Subject)
		sans(t, &q.DNSNames, &q.EmailAddresses, &q.IPAddresses, &q.URIs)
		q.ExtraExtensions = xexts(t)
		args := fmt.Sprintf("%s %s", pk8(key), t)
		der, err := x509.CreateCertificateRequest(rand.Reader, q, key)
		if err != nil {
			g.out("mkcsr", args, errAns(err))
			continue
		}
		g.out("mkcsr", args, "CHECK")
		fmt.Fprintf(g.mk, "%d %s -\n", g.n, h(der))
	}

	// revocation lists
	for i := 0; i < n/2; i++ {
		t := &tw{}
		iss := pick(r, cas)
		l := &x509.RevocationList{}
		nb := make([]byte, r.Intn(22))
		rand.Read(nb)
		if len(nb) > 0 {
			nb[0] &= 0x7f
			if nb[0] == 0 {
				nb[0] = 1
			}
		}
		l.Number = new(big.Int).SetBytes(nb)
		t.add("num", h(nb))
		l.ThisUpdate = when()
		l.NextUpdate = l.ThisUpdate.Add(time.Duration(r.Intn(200)-20) * time.Hour)
		t.add("tu", fmt.Sprint(l.ThisUpdate.Unix()))
		t.add("nu", fmt.Sprint(l.NextUpdate.Unix()))
		var rv []string
		for j := 0; j < r.Intn(4); j++ {
			sn := make([]byte, 1+r.Intn(16))
			rand.Read(sn)
			sn[0] = 1 + sn[0]&0x3f
			e := x509.RevocationListEntry{SerialNumber: new(big.Int).SetBytes(sn), RevocationTime: when(), ReasonCode: pick(r, []int{0, 0, 1, 4, 6, 10})}
			var eo []string
			if r.Intn(4) == 0 {
				x := ext("2.5.29.24", false, mustMarshal(T0.Add(-time.Hour)))
				if r.Intn(5) == 0 {
					x = ext("2.5.29.21", false, mustMarshal(asn1.Enumerated(1)))
				}
				e.ExtraExtensions = append(e.ExtraExtensions, x)
				eo = append(eo, fmt.Sprintf("%s:%s:%s", x.Id, b01(x.Critical), h(x.Value)))
			}
			l.RevokedCertificateEntries = append(l.RevokedCertificateEntries, e)
			rv = append(rv, fmt.Sprintf("%s/%d/%d/%s", h(sn), e.RevocationTime.Unix(), e.ReasonCode, strings.ReplaceAll(list(eo), ",", "+")))
		}
		if len(rv) > 0 {
			t.add("rev", list(rv))
		}
		if r.Intn(5) == 0 {
			sa := pick(r, []string{"SHA384-RSA", "SHA256-RSAPSS", "ECDSA-SHA384", "ECDSA-SHA512", "Ed25519"})
			l.SignatureAlgorithm = sigAlgs[sa]
			t.add("sa", sa)
		}
		l.ExtraExtensions = xexts(t)
		args := fmt.Sprintf("%s %s %s", h(iss.c.Raw), pk8(iss.key), t)
		der, err := x509.CreateRevocationList(rand.Reader, l, iss.c, iss.key)
		if err != nil {
			g.out("mkcrl", args, errAns(err))
			continue
		}
		g.out("mkcrl", args, "CHECK")
		fmt.Fprintf(g.mk, "%d %s %s\n", g.n, h(der), h(iss.c.Raw))
	}
}

// deterministic: Go's signature is the same bytes every time.
func deterministic(sa x509.SignatureAlgorithm) bool {
	switch sa {
	case x509.PureEd25519, x509.SHA256WithRSA, x509.SHA384WithRSA, x509.SHA512WithRSA, x509.SHA1WithRSA:
		return true
	}
	return false
}

// checkMk is the verdict on Xo's document for create case id: "CHECK"
// when it matches Go's, else what differs.
func checkMk(kind, xoHex, goHex, parentHex string) string {
	xd, err := hexDecode(xoHex)
	if err != nil || xoHex == "" {
		return "xo answer not hex: " + xoHex[:min(len(xoHex), 60)]
	}
	gd, _ := hexDecode(goHex)
	switch kind {
	case "mkcert":
		xc, err := x509.ParseCertificate(xd)
		if err != nil {
			return "Go cannot parse Xo's certificate: " + err.Error()
		}
		gc := must(x509.ParseCertificate(gd))
		if string(xc.RawTBSCertificate) != string(gc.RawTBSCertificate) {
			return "TBS differs: " + fieldDiff(certSummary(gc), certSummary(xc))
		}
		parent := gc
		if parentHex != "-" {
			pd, _ := hexDecode(parentHex)
			parent = must(x509.ParseCertificate(pd))
		}
		if e1, e2 := fmt.Sprint(parent.CheckSignature(gc.SignatureAlgorithm, gc.RawTBSCertificate, gc.Signature)), fmt.Sprint(parent.CheckSignature(xc.SignatureAlgorithm, xc.RawTBSCertificate, xc.Signature)); e1 != e2 {
			return "signature: go " + e1 + ", xo " + e2
		}
		if deterministic(gc.SignatureAlgorithm) && string(xd) != string(gd) {
			return "DER differs (deterministic signature)"
		}
	case "mkcsr":
		xc, err := x509.ParseCertificateRequest(xd)
		if err != nil {
			return "Go cannot parse Xo's request: " + err.Error()
		}
		gc := must(x509.ParseCertificateRequest(gd))
		if string(xc.RawTBSCertificateRequest) != string(gc.RawTBSCertificateRequest) {
			return "TBS differs: " + fieldDiff(csrSummary(gc), csrSummary(xc))
		}
		if err := xc.CheckSignature(); err != nil {
			return "signature: " + err.Error()
		}
		if deterministic(gc.SignatureAlgorithm) && string(xd) != string(gd) {
			return "DER differs (deterministic signature)"
		}
	case "mkcrl":
		xc, err := x509.ParseRevocationList(xd)
		if err != nil {
			return "Go cannot parse Xo's CRL: " + err.Error()
		}
		gc := must(x509.ParseRevocationList(gd))
		if string(xc.RawTBSRevocationList) != string(gc.RawTBSRevocationList) {
			return "TBS differs: " + fieldDiff(crlSummary(gc), crlSummary(xc))
		}
		pd, _ := hexDecode(parentHex)
		ic := must(x509.ParseCertificate(pd))
		if err := ic.CheckSignature(xc.SignatureAlgorithm, xc.RawTBSRevocationList, xc.Signature); err != nil {
			return "signature: " + err.Error()
		}
		if deterministic(gc.SignatureAlgorithm) && string(xd) != string(gd) {
			return "DER differs (deterministic signature)"
		}
	}
	return "CHECK"
}
