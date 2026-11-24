package main

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// The canonical text of what a parse gave, written the same way by
// main.xo: `OK k=v ...` or `E hex(msg)`.

var kuNames = []string{"DigitalSignature", "ContentCommitment", "KeyEncipherment", "DataEncipherment", "KeyAgreement", "CertSign", "CrlSign", "EncipherOnly", "DecipherOnly"}

func kuList(ku x509.KeyUsage) string {
	var o []string
	for i, n := range kuNames {
		if ku&(1<<i) != 0 {
			o = append(o, n)
		}
	}
	return list(o)
}

// Go's named extended key usages: the seven Xo names, the rest by OID
// (Xo's ExtKeyUsage.Other).
var ekuName = map[x509.ExtKeyUsage]string{
	x509.ExtKeyUsageAny:                            "Any",
	x509.ExtKeyUsageServerAuth:                     "ServerAuth",
	x509.ExtKeyUsageClientAuth:                     "ClientAuth",
	x509.ExtKeyUsageCodeSigning:                    "CodeSigning",
	x509.ExtKeyUsageEmailProtection:                "EmailProtection",
	x509.ExtKeyUsageTimeStamping:                   "TimeStamping",
	x509.ExtKeyUsageOCSPSigning:                    "OcspSigning",
	x509.ExtKeyUsageIPSECEndSystem:                 "1.3.6.1.5.5.7.3.5",
	x509.ExtKeyUsageIPSECTunnel:                    "1.3.6.1.5.5.7.3.6",
	x509.ExtKeyUsageIPSECUser:                      "1.3.6.1.5.5.7.3.7",
	x509.ExtKeyUsageMicrosoftServerGatedCrypto:     "1.3.6.1.4.1.311.10.3.3",
	x509.ExtKeyUsageNetscapeServerGatedCrypto:      "2.16.840.1.113730.4.1",
	x509.ExtKeyUsageMicrosoftCommercialCodeSigning: "1.3.6.1.4.1.311.2.1.22",
	x509.ExtKeyUsageMicrosoftKernelCodeSigning:     "1.3.6.1.4.1.311.61.1.1",
}

func ekuList(k []x509.ExtKeyUsage, u []asn1.ObjectIdentifier) string {
	var o []string
	for _, e := range k {
		o = append(o, ekuName[e])
	}
	for _, e := range u {
		o = append(o, e.String())
	}
	sort.Strings(o)
	return list(o)
}

func extList(es []pkix.Extension) string {
	var o []string
	for _, e := range es {
		o = append(o, fmt.Sprintf("%s:%s:%s", e.Id, b01(e.Critical), sha8(e.Value)))
	}
	return list(o)
}

// sanURIs are the URI names of the SAN extension as written (spec 41:
// "uris are each URI name's text as written (Go keeps a parsed url.URL,
// whose String() re-escapes)").
func sanURIs(es []pkix.Extension) []string {
	var o []string
	for _, e := range es {
		if !e.Id.Equal(asn1.ObjectIdentifier{2, 5, 29, 17}) {
			continue
		}
		var s asn1.RawValue
		if _, err := asn1.Unmarshal(e.Value, &s); err != nil {
			return o
		}
		rest := s.Bytes
		for len(rest) > 0 {
			var v asn1.RawValue
			r, err := asn1.Unmarshal(rest, &v)
			if err != nil {
				break
			}
			rest = r
			if len(v.FullBytes) > 0 && v.FullBytes[0] == 0x86 {
				o = append(o, string(v.Bytes))
			}
		}
	}
	return o
}

func ipList(ips []fmt.Stringer) string {
	var o []string
	for _, i := range ips {
		o = append(o, i.String())
	}
	return list(o)
}

func ips(c []byte) {}

func pkSum(pk any) string {
	if pk == nil {
		return "none"
	}
	b, err := x509.MarshalPKIXPublicKey(pk)
	if err != nil {
		return "none"
	}
	return sha8(b)
}

func optInt(v int, zero bool) string {
	// Go keeps a negative value as read (and treats it as absent)
	if v != 0 || zero {
		return fmt.Sprint(v)
	}
	return "-"
}

func mag(n *big.Int) string {
	if n == nil {
		return "-"
	}
	return h(n.Bytes())
}

func certSummary(c *x509.Certificate) string {
	var w []string
	add := func(k, v string) { w = append(w, k+"="+v) }
	add("v", fmt.Sprint(c.Version))
	add("sn", mag(c.SerialNumber))
	add("sa", c.SignatureAlgorithm.String())
	add("iss", hs(c.Issuer.String()))
	add("sub", hs(c.Subject.String()))
	add("subraw", sha8(c.RawSubject))
	add("cn", hs(c.Subject.CommonName))
	add("nb", unix(c.NotBefore))
	add("na", unix(c.NotAfter))
	add("pka", c.PublicKeyAlgorithm.String())
	add("pk", pkSum(c.PublicKey))
	add("dns", hexList(c.DNSNames))
	add("em", hexList(c.EmailAddresses))
	var ipo []string
	for _, i := range c.IPAddresses {
		ipo = append(ipo, i.String())
	}
	add("ip", list(ipo))
	add("uri", hexList(sanURIs(c.Extensions)))
	add("ca", b01(c.IsCA))
	add("bcv", b01(c.BasicConstraintsValid))
	mpl := "-"
	if c.BasicConstraintsValid && (c.MaxPathLen > 0 || (c.MaxPathLen == 0 && c.MaxPathLenZero)) {
		mpl = fmt.Sprint(c.MaxPathLen)
	}
	add("mpl", mpl)
	add("ku", kuList(c.KeyUsage))
	add("eku", ekuList(c.ExtKeyUsage, c.UnknownExtKeyUsage))
	add("ski", h(c.SubjectKeyId))
	add("aki", h(c.AuthorityKeyId))
	add("ext", extList(c.Extensions))
	add("ocsp", hexList(c.OCSPServer))
	add("iurl", hexList(c.IssuingCertificateURL))
	add("crldp", hexList(c.CRLDistributionPoints))
	add("pdc", b01(c.PermittedDNSDomainsCritical))
	add("pdns", hexList(c.PermittedDNSDomains))
	add("edns", hexList(c.ExcludedDNSDomains))
	var pip, eip []string
	for _, n := range c.PermittedIPRanges {
		pip = append(pip, n.String())
	}
	for _, n := range c.ExcludedIPRanges {
		eip = append(eip, n.String())
	}
	add("pip", list(pip))
	add("eip", list(eip))
	add("pem", hexList(c.PermittedEmailAddresses))
	add("eem", hexList(c.ExcludedEmailAddresses))
	add("puri", hexList(c.PermittedURIDomains))
	add("euri", hexList(c.ExcludedURIDomains))
	var pol []string
	for _, p := range c.Policies {
		pol = append(pol, p.String())
	}
	add("pol", list(pol))
	var pm []string
	for _, m := range c.PolicyMappings {
		pm = append(pm, m.IssuerDomainPolicy.String()+">"+m.SubjectDomainPolicy.String())
	}
	add("pm", list(pm))
	add("iap", optInt(c.InhibitAnyPolicy, c.InhibitAnyPolicyZero))
	add("ipm", optInt(c.InhibitPolicyMapping, c.InhibitPolicyMappingZero))
	add("rep", optInt(c.RequireExplicitPolicy, c.RequireExplicitPolicyZero))
	var unh []string
	for _, o := range c.UnhandledCriticalExtensions {
		unh = append(unh, o.String())
	}
	add("unh", list(unh))
	add("tbs", sha8(c.RawTBSCertificate))
	add("spki", sha8(c.RawSubjectPublicKeyInfo))
	add("sig", sha8(c.Signature))
	return "OK " + strings.Join(w, " ")
}

// csrAttrs are the request's attributes that read as (OID, SET OF ANY),
// each value's DER (spec 41: CertificateRequest.attributes).
func csrAttrs(tbs []byte) string {
	// as Go's ParseCertificateRequest reads them (x509.go
	// parseCSRExtensions): each [0] attribute that unmarshals as a
	// pkcs10Attribute with no rest and at least one value
	var t struct {
		Raw           asn1.RawContent
		Version       int
		Subject       asn1.RawValue
		PublicKey     asn1.RawValue
		RawAttributes []asn1.RawValue `asn1:"tag:0"`
	}
	if _, err := asn1.Unmarshal(tbs, &t); err != nil {
		return "?"
	}
	var o []string
	for _, ra := range t.RawAttributes {
		var a struct {
			Id     asn1.ObjectIdentifier
			Values []asn1.RawValue `asn1:"set"`
		}
		if rest, err := asn1.Unmarshal(ra.FullBytes, &a); err != nil || len(rest) != 0 || len(a.Values) == 0 {
			continue
		}
		var vs []string
		for _, v := range a.Values {
			vs = append(vs, sha8(v.FullBytes))
		}
		o = append(o, a.Id.String()+":"+strings.Join(vs, ";"))
	}
	return list(o)
}

func csrSummary(c *x509.CertificateRequest) string {
	var w []string
	add := func(k, v string) { w = append(w, k+"="+v) }
	add("v", fmt.Sprint(c.Version))
	add("sa", c.SignatureAlgorithm.String())
	add("sub", hs(c.Subject.String()))
	add("subraw", sha8(c.RawSubject))
	add("pk", pkSum(c.PublicKey))
	add("dns", hexList(c.DNSNames))
	add("em", hexList(c.EmailAddresses))
	var ipo []string
	for _, i := range c.IPAddresses {
		ipo = append(ipo, i.String())
	}
	add("ip", list(ipo))
	add("uri", hexList(sanURIs(c.Extensions)))
	add("ext", extList(c.Extensions))
	add("attr", csrAttrs(c.RawTBSCertificateRequest))
	add("raw", sha8(c.Raw))
	return "OK " + strings.Join(w, " ")
}

func crlSummary(l *x509.RevocationList) string {
	var w []string
	add := func(k, v string) { w = append(w, k+"="+v) }
	add("sa", l.SignatureAlgorithm.String())
	add("iss", hs(l.Issuer.String()))
	add("num", mag(l.Number))
	add("tu", unix(l.ThisUpdate))
	if l.NextUpdate.IsZero() {
		add("nu", "-")
	} else {
		add("nu", unix(l.NextUpdate))
	}
	var rv []string
	for _, e := range l.RevokedCertificateEntries {
		var eo []string
		for _, x := range e.Extensions {
			eo = append(eo, x.Id.String())
		}
		rv = append(rv, fmt.Sprintf("%s/%s/%d/%s", mag(e.SerialNumber), unix(e.RevocationTime), e.ReasonCode, strings.Join(eo, ";")))
	}
	add("rev", list(rv))
	add("aki", h(l.AuthorityKeyId))
	add("ext", extList(l.Extensions))
	add("raw", sha8(l.Raw))
	return "OK " + strings.Join(w, " ")
}

// errKind is Go's error type as main.xo writes CertErrKind (decision 0643).
func errKind(err error) string {
	var ci x509.CertificateInvalidError
	var hn x509.HostnameError
	var ua x509.UnknownAuthorityError
	var ia x509.InsecureAlgorithmError
	var cv x509.ConstraintViolationError
	var uc x509.UnhandledCriticalExtension
	switch {
	case errors.As(err, &ci):
		return fmt.Sprintf("CI:%d:%s", ci.Reason, hs(ci.Detail))
	case errors.As(err, &hn):
		return "HN:" + hs(hn.Host)
	case errors.As(err, &ua):
		return "UA"
	case errors.As(err, &ia):
		return "IA:" + x509.SignatureAlgorithm(ia).String()
	case errors.As(err, &cv):
		return "CV"
	case errors.As(err, &uc):
		return "UCE"
	}
	return "O"
}

func errAns(err error) string { return "E " + hs(err.Error()) }

func errKindAns(err error) string { return "E " + errKind(err) + " " + hs(err.Error()) }
