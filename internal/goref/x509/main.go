// Command x509 is std/x509's reference program (decision 0764 item 7, task
// #1485): each `ID KIND HEX` line in, Go's crypto/x509 answer out as
// `ID ANSWER`, the answer the hex of its text. The input holds the case's
// arguments joined by "\n"; KIND is
//
//   - parse D: ParseCertificate(D);
//   - mutate D: the same, for DER that may be cut or a bit flipped;
//   - verify L I... R... N T: ParseCertificate(L), the intermediates I...
//     and roots R... (one per line), then Certificate.Verify with DNSName
//     N and CurrentTime T (unix seconds).
//
// Answers are the lines std/x509_test.xo's xp_answer writes: the parsed
// fields joined by "|", or "err " and Go's error text.
package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

// sanURIs are the URI names of the SAN extension as written (spec 41:
// "uris are each URI name's text as written (Go keeps a parsed url.URL,
// whose String() re-escapes)"). The evaluation's summary.go reads them the
// same way.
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

func x509Summary(c *x509.Certificate) string {
	var ips []string
	for _, ip := range c.IPAddresses {
		if a, ok := netip.AddrFromSlice(ip); ok {
			ips = append(ips, a.String())
		}
	}
	uris := sanURIs(c.Extensions)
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

// x509InvalidReasons are Go's InvalidReason names, in Go's order.
var x509InvalidReasons = []string{"NotAuthorizedToSign", "Expired", "CaNotAuthorizedForThisName", "TooManyIntermediates", "IncompatibleUsage", "NameMismatch", "NameConstraintsWithoutSans", "UnconstrainedName", "TooManyConstraints", "CaNotAuthorizedForExtKeyUsage", "NoValidChains"}

// x509KindOf is " {KIND}": the error's type as std/x509's CertErrKind
// shows it (kind_text in the test).

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	der := func(s string) ([]byte, bool) {
		b, err := hex.DecodeString(s)
		return b, err == nil
	}
	switch kind {
	case "parse", "mutate":
		if len(f) != 1 {
			return "", false
		}
		b, ok := der(f[0])
		if !ok {
			return "", false
		}
		c, err := x509.ParseCertificate(b)
		if err != nil {
			return hex.EncodeToString([]byte("err " + err.Error())), true
		}
		return hex.EncodeToString([]byte(x509Summary(c))), true
	case "verify":
		if len(f) < 3 {
			return "", false
		}
		leafb, ok := der(f[0])
		if !ok {
			return "", false
		}
		leaf, err := x509.ParseCertificate(leafb)
		if err != nil {
			return hex.EncodeToString([]byte("err " + err.Error())), true
		}
		// the last two lines are the DNS name and the time; between them
		// and the leaf, the intermediates then the roots (a blank line
		// separates the two groups)
		n := len(f)
		unix, err := strconv.ParseInt(f[n-1], 10, 64)
		if err != nil {
			return "", false
		}
		dns, ok := der(f[n-2])
		if !ok {
			return "", false
		}
		var inter, roots []*x509.Certificate
		inRoots := false
		for _, l := range f[1 : n-2] {
			if l == "" && !inRoots {
				inRoots = true
				continue
			}
			if l == "" {
				continue
			}
			b, ok := der(l)
			if !ok {
				return "", false
			}
			c, err := x509.ParseCertificate(b)
			if err != nil {
				return hex.EncodeToString([]byte("err " + err.Error())), true
			}
			if inRoots {
				roots = append(roots, c)
			} else {
				inter = append(inter, c)
			}
		}
		pool := x509.NewCertPool()
		for _, r := range roots {
			pool.AddCert(r)
		}
		chains, err := leaf.Verify(x509.VerifyOptions{
			DNSName:       string(dns),
			Roots:         pool,
			Intermediates: poolOf(inter),
			CurrentTime:   time.Unix(unix, 0).UTC(),
		})
		if err != nil {
			return hex.EncodeToString([]byte("err" + x509KindOf(err) + ": " + err.Error())), true
		}
		return hex.EncodeToString([]byte("ok " + strconv.Itoa(len(chains)))), true
	}
	return "", false
}

func poolOf(cs []*x509.Certificate) *x509.CertPool {
	p := x509.NewCertPool()
	for _, c := range cs {
		p.AddCert(c)
	}
	return p
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "x509: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
