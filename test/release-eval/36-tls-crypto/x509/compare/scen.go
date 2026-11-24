package main

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	mrand "math/rand"
	"net"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Chain verification scenarios: a root, up to three intermediates and a
// leaf with random constraints, then several VerifyOptions per scenario.

var (
	dnsPool   = []string{"www.example.com", "example.com", "a.b.example.com", "bad.example.com", "x.other.org", "*.example.com", "WWW.Example.COM", "trailing.example.com."}
	ipPool    = []string{"10.1.2.3", "10.2.0.1", "192.168.1.1", "::1", "2001:db8::1"}
	emailPool = []string{"a@example.com", "b@bad.example.com", "c@other.org", "d@sub.example.com"}
	uriPool   = []string{"https://www.example.com/x", "spiffe://example.com/a", "https://other.org/", "https://bad.example.com"}
	ekuPool   = [][]x509.ExtKeyUsage{nil, nil, {x509.ExtKeyUsageServerAuth}, {x509.ExtKeyUsageClientAuth}, {x509.ExtKeyUsageAny}, {x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}, {x509.ExtKeyUsageCodeSigning}, {x509.ExtKeyUsageEmailProtection}}
	polPool   = []string{"1.2.3.4", "1.2.3.5", "2.5.29.32.0"}
	hostPool  = []string{"www.example.com", "example.com", "a.b.example.com", "foo.example.com", "x.other.org", "WWW.EXAMPLE.COM", "www.example.com.", "10.1.2.3", "::1", "[::1]", "2001:db8::1", "192.168.1.1", "", "*.example.com", "a..example.com"}
)

func pick[T any](r *mrand.Rand, xs []T) T { return xs[r.Intn(len(xs))] }

func subset[T any](r *mrand.Rand, xs []T, p float64) []T {
	var o []T
	for _, x := range xs {
		if r.Float64() < p {
			o = append(o, x)
		}
	}
	return o
}

func ncRandom(r *mrand.Rand, t *x509.Certificate) {
	if r.Intn(3) != 0 {
		return
	}
	t.PermittedDNSDomainsCritical = r.Intn(2) == 0
	t.PermittedDNSDomains = subset(r, []string{"example.com", ".example.com", "other.org"}, 0.4)
	t.ExcludedDNSDomains = subset(r, []string{"bad.example.com", "b.example.com"}, 0.3)
	for _, c := range subset(r, []string{"10.0.0.0/8", "192.168.0.0/16", "::/0"}, 0.3) {
		t.PermittedIPRanges = append(t.PermittedIPRanges, ipnet(c))
	}
	for _, c := range subset(r, []string{"10.2.0.0/16"}, 0.3) {
		t.ExcludedIPRanges = append(t.ExcludedIPRanges, ipnet(c))
	}
	t.PermittedEmailAddresses = subset(r, []string{"example.com", ".example.com", "c@other.org"}, 0.3)
	t.ExcludedEmailAddresses = subset(r, []string{"bad.example.com"}, 0.3)
	t.PermittedURIDomains = subset(r, []string{".example.com", "example.com", "other.org"}, 0.3)
	t.ExcludedURIDomains = subset(r, []string{"bad.example.com"}, 0.3)
}

func validity(r *mrand.Rand, t *x509.Certificate) {
	switch r.Intn(25) {
	case 0:
		t.NotAfter = T0.Add(-24 * time.Hour)
		t.NotBefore = T0.Add(-48 * time.Hour)
	case 1:
		t.NotBefore = T0.Add(24 * time.Hour)
	}
}

func polRandom(r *mrand.Rand, t *x509.Certificate) {
	for _, p := range subset(r, polPool, 0.3) {
		t.Policies = append(t.Policies, must(x509.ParseOID(p)))
	}
	if r.Intn(8) == 0 {
		t.ExtraExtensions = append(t.ExtraExtensions, ext("2.5.29.36", true, seq(tlv(0x80, []byte{byte(r.Intn(2))}))))
	}
	if r.Intn(12) == 0 {
		t.ExtraExtensions = append(t.ExtraExtensions, ext("2.5.29.54", true, mustMarshal(0)))
	}
	if r.Intn(12) == 0 {
		t.ExtraExtensions = append(t.ExtraExtensions, ext("2.5.29.33", true, seq(seq(mustMarshal(oidOf("1.2.3.4")), mustMarshal(oidOf("1.2.3.5"))))))
	}
}

func label(c *x509.Certificate) string { return c.Subject.CommonName + ":" + sha8(c.Raw)[:4] }

func chainsAns(chains [][]*x509.Certificate) string {
	var o []string
	for _, ch := range chains {
		var l []string
		for _, c := range ch {
			l = append(l, label(c))
		}
		o = append(o, strings.Join(l, ">"))
	}
	sort.Strings(o)
	return fmt.Sprintf("OK %d %s", len(o), hs(strings.Join(o, "|")))
}

func hexCerts(cs []*x509.Certificate) string {
	var o []string
	for _, c := range cs {
		o = append(o, h(c.Raw))
	}
	return list(o)
}

type vcase struct{ line, want string }

func (k *keys) signers() []crypto.Signer {
	return []crypto.Signer{k.p256[0], k.p256[1], k.p256[2], k.p256[3], k.p256[4], k.p256[5], k.ed[0], k.ed[1], k.p384, k.rsa[1]}
}

// scenario makes one PKI and its verify, host and signature cases.
func (k *keys) scenario(r *mrand.Rand, s int, out func(kind, args, want string)) {
	sg := k.signers()
	key := func() crypto.Signer { return pick(r, sg) }
	rootKey := key()
	rt := caTmpl(fmt.Sprintf("root%d", s))
	if r.Intn(6) == 0 {
		ncRandom(r, rt)
	}
	if r.Intn(5) == 0 {
		polRandom(r, rt)
	}
	root := create(rt, nil, rootKey.Public(), rootKey)
	root2Key := key()
	root2 := create(caTmpl(fmt.Sprintf("root%db", s)), nil, root2Key.Public(), root2Key)

	var inters []*x509.Certificate
	var crossed []*x509.Certificate
	parent, pkey := root, rootKey
	ni := r.Intn(4)
	for i := 0; i < ni; i++ {
		ik := key()
		t := caTmpl(fmt.Sprintf("int%d.%d", s, i))
		switch r.Intn(5) {
		case 0:
			t.MaxPathLen, t.MaxPathLenZero = 0, true
		case 1:
			t.MaxPathLen = 1
		}
		t.ExtKeyUsage = pick(r, ekuPool)
		ncRandom(r, t)
		validity(r, t)
		polRandom(r, t)
		if r.Intn(30) == 0 {
			t.IsCA, t.MaxPathLen, t.MaxPathLenZero = false, 0, false
		}
		if r.Intn(30) == 0 {
			t.KeyUsage = x509.KeyUsageDigitalSignature
		}
		if r.Intn(30) == 0 {
			t.ExtraExtensions = append(t.ExtraExtensions, ext("1.2.3.4.5", true, []byte{5, 0}))
		}
		c := create(t, parent, ik.Public(), pkey)
		inters = append(inters, c)
		if i == 0 && r.Intn(3) == 0 {
			// the same intermediate cross-signed by root2
			t2 := *t
			t2.SerialNumber = nil
			serialN++
			t2.SerialNumber = tmpl("x").SerialNumber
			crossed = append(crossed, create(&t2, root2, ik.Public(), root2Key))
		}
		parent, pkey = c, ik
	}
	lk := key()
	lt := tmpl(fmt.Sprintf("leaf%d", s))
	lt.DNSNames = subset(r, dnsPool, 0.25)
	for _, a := range subset(r, ipPool, 0.15) {
		lt.IPAddresses = append(lt.IPAddresses, net.ParseIP(a))
	}
	lt.EmailAddresses = subset(r, emailPool, 0.15)
	for _, a := range subset(r, uriPool, 0.1) {
		lt.URIs = append(lt.URIs, must(url.Parse(a)))
	}
	if r.Intn(4) == 0 {
		lt.Subject.CommonName = pick(r, dnsPool)
	}
	lt.ExtKeyUsage = pick(r, ekuPool)
	if r.Intn(6) == 0 {
		lt.UnknownExtKeyUsage = append(lt.UnknownExtKeyUsage, oidOf("1.2.3.99"))
	}
	validity(r, lt)
	polRandom(r, lt)
	if r.Intn(25) == 0 {
		lt.ExtraExtensions = append(lt.ExtraExtensions, ext("1.2.3.4.6", true, []byte{5, 0}))
	}
	leaf := create(lt, parent, lk.Public(), pkey)
	if r.Intn(20) == 0 {
		// signed by a key of the same kind that is not the issuer's
		for _, o := range sg {
			if fmt.Sprintf("%T", o) == fmt.Sprintf("%T", pkey) && pkSum(o.Public()) != pkSum(pkey.Public()) {
				if e, ok := o.(*ecdsa.PrivateKey); ok && e.Curve != pkey.(*ecdsa.PrivateKey).Curve {
					continue
				}
				leaf = must(x509.ParseCertificate(resign(leaf.Raw, leaf.SignatureAlgorithm, o, func(e []asn1.RawValue) []asn1.RawValue { return e })))
				break
			}
		}
	}

	// verify cases
	for v := 0; v < 6; v++ {
		roots := []*x509.Certificate{root}
		switch r.Intn(10) {
		case 0:
			roots = nil
		case 1:
			roots = []*x509.Certificate{root2}
		case 2, 3:
			roots = []*x509.Certificate{root, root2}
		case 4:
			if len(inters) > 0 {
				roots = []*x509.Certificate{inters[0]}
			}
		}
		is := append([]*x509.Certificate{}, inters...)
		if len(crossed) > 0 && r.Intn(2) == 0 {
			is = append(is, crossed...)
		}
		r.Shuffle(len(is), func(i, j int) { is[i], is[j] = is[j], is[i] })
		if len(is) > 0 && r.Intn(8) == 0 {
			is = is[1:]
		}
		dns := ""
		if r.Intn(2) == 0 {
			dns = pick(r, hostPool)
		}
		at := T0
		switch r.Intn(12) {
		case 0:
			at = leaf.NotAfter
		case 1:
			at = leaf.NotAfter.Add(time.Second)
		case 2:
			at = leaf.NotBefore.Add(-time.Second)
		case 3:
			at = T0.Add(3 * 365 * 24 * time.Hour)
		}
		var kus []x509.ExtKeyUsage
		var kun []string
		for _, e := range subset(r, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageAny, x509.ExtKeyUsageCodeSigning, x509.ExtKeyUsageEmailProtection}, 0.2) {
			kus = append(kus, e)
			kun = append(kun, ekuName[e])
		}
		var pols []x509.OID
		var poln []string
		if r.Intn(4) == 0 {
			for _, p := range subset(r, polPool, 0.4) {
				pols = append(pols, must(x509.ParseOID(p)))
				poln = append(poln, p)
			}
		}
		rp := x509.NewCertPool()
		for _, c := range roots {
			rp.AddCert(c)
		}
		ip := x509.NewCertPool()
		for _, c := range is {
			ip.AddCert(c)
		}
		chains, err := leaf.Verify(x509.VerifyOptions{Roots: rp, Intermediates: ip, DNSName: dns, CurrentTime: at, KeyUsages: kus, CertificatePolicies: pols})
		want := ""
		if err != nil {
			want = errKindAns(err)
		} else {
			want = chainsAns(chains)
		}
		out("ver", fmt.Sprintf("%s %s %s %s %d %s %s", h(leaf.Raw), hexCerts(roots), hexCerts(is), hs(dns), at.Unix(), list(kun), list(poln)), want)
	}
	// host names
	for v := 0; v < 2; v++ {
		hn := pick(r, hostPool)
		err := leaf.VerifyHostname(hn)
		want := "OK"
		if err != nil {
			want = errKindAns(err)
		}
		out("host", h(leaf.Raw)+" "+hs(hn), want)
	}
	// signatures: the leaf by its issuer, by another, an intermediate by root
	all := append([]*x509.Certificate{root, root2, leaf}, inters...)
	for v := 0; v < 2; v++ {
		c := pick(r, all)
		p := pick(r, all)
		if v == 0 {
			c, p = leaf, parent
		}
		err := c.CheckSignatureFrom(p)
		want := "OK"
		if err != nil {
			want = errKindAns(err)
		}
		out("csig", h(c.Raw)+" "+h(p.Raw), want)
	}
	_ = pkix.Name{}
}
