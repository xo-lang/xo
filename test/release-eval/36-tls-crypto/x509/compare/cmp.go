package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// fieldDiff names the k=v fields of two answers that differ.
func fieldDiff(goA, xoA string) string {
	gf, xf := strings.Fields(goA), strings.Fields(xoA)
	if len(gf) == 0 || len(xf) == 0 || gf[0] != xf[0] || !strings.Contains(goA, "=") {
		return fmt.Sprintf("go=[%s] xo=[%s]", short(dehex(goA)), short(dehex(xoA)))
	}
	m := map[string]string{}
	for _, f := range xf {
		k, v, _ := strings.Cut(f, "=")
		m[k] = v
	}
	var o []string
	for _, f := range gf {
		k, v, ok := strings.Cut(f, "=")
		if ok && m[k] != v {
			o = append(o, fmt.Sprintf("%s: go=%s xo=%s", k, short(dehex(v)), short(dehex(m[k]))))
		}
	}
	return strings.Join(o, "; ")
}

func short(s string) string {
	if len(s) > 160 {
		return s[:160] + "..."
	}
	return s
}

// dehex shows hex tokens of an answer as text where they are printable.
func dehex(s string) string {
	var o []string
	for _, f := range strings.Fields(s) {
		if b, err := hex.DecodeString(f); err == nil && len(f) > 2 && printable(b) {
			o = append(o, fmt.Sprintf("%q", b))
		} else if strings.Contains(f, ",") {
			var p []string
			for _, x := range strings.Split(f, ",") {
				if b, err := hex.DecodeString(x); err == nil && len(x) > 2 && printable(b) {
					p = append(p, fmt.Sprintf("%q", b))
				} else {
					p = append(p, x)
				}
			}
			o = append(o, strings.Join(p, ","))
		} else {
			o = append(o, f)
		}
	}
	return strings.Join(o, " ")
}

func printable(b []byte) bool {
	for _, c := range b {
		if c < 0x20 || c > 0x7e {
			return false
		}
	}
	return true
}

func text(h string) string {
	b, err := hex.DecodeString(h)
	if err != nil {
		return h
	}
	return string(b)
}

// spec: differences the spec documents (spec/std.md 41, std/x509.xo),
// with the reason; "" for none.
func spec(kind, args, want, got string) string {
	gw, xw := strings.Fields(want), strings.Fields(got)
	if kind == "key" && strings.HasPrefix(want, "OK *ecdh.") && len(xw) > 0 && xw[0] == "E" {
		// x509.xo parse_pkcs8_private_key: "an X25519 one is an Err:
		// std/crypto has no X25519 private key"; parse_pkix_public_key
		// returns a crypto.PublicKey, whose KeyAlg has no X25519 (spec 41:
		// "public_key is None for a key std/crypto has none for (DSA,
		// X25519, ...)")
		return "x25519-key"
	}
	if kind == "csr" && len(gw) == 2 && len(xw) == 2 && gw[0] == "E" && xw[0] == "E" &&
		strings.HasPrefix(text(gw[1]), "asn1: ") && text(xw[1]) == "x509: malformed certificate request" {
		// x509.xo parse_request: "Malformed DER is CertErr("x509: malformed
		// certificate request") where Go reports encoding/asn1's text"
		return "csr-asn1-text"
	}
	if len(gw) > 0 && gw[0] == "OK" && len(xw) > 0 && xw[0] == "OK" {
		// spec 41 Oid: "An Oid built from other contents displays as \"\"":
		// a policy OID whose DER does not read (an arc cut short) is ""
		// in policies and policy_mappings; Go's String prints the arcs
		// that read
		d := diffFields(want, got)
		if only(d, "pm", "pol") {
			ok := true
			for _, v := range d {
				gi, xi := strings.Split(v[0], ","), strings.Split(v[1], ",")
				if len(gi) != len(xi) {
					ok = false
					break
				}
				for i := range gi {
					gp, xp := strings.Split(gi[i], ">"), strings.Split(xi[i], ">")
					for j := range gp {
						if j < len(xp) && gp[j] != xp[j] && xp[j] != "" {
							ok = false
						}
					}
				}
			}
			if ok {
				return "invalid-oid-displays-empty"
			}
		}
	}
	if kind == "key" && len(gw) == 2 && len(xw) == 2 && gw[0] == "E" && xw[0] == "E" {
		// x509.xo, key encodings: "encoding/asn1's errors are std/crypto's
		// texts (x509: malformed private key, x509: malformed public key,
		// ...: malformed DER)"
		g, x := text(gw[1]), text(xw[1])
		if i := strings.Index(g, "asn1: "); i >= 0 && strings.HasPrefix(x, g[:i]) {
			switch x[i:] {
			case "x509: malformed private key", "x509: malformed public key", "malformed DER":
				return "key-asn1-text"
			}
		}
	}
	if os.Getenv("GOBACKEND") != "" && (strings.Contains(text(lastField(want)), "IPv4-mapped") || strings.Contains(text(lastField(got)), "IPv4-mapped")) {
		// --backend=go compiles std/x509 as the host Go's crypto/x509; a
		// Go older than 1.27 accepts a 16 byte IPv4-mapped SAN that Go
		// 1.27.4 (the reference, and native std/x509) refuses
		return "go-backend-host-go-ipv4-mapped"
	}
	if strings.HasPrefix(kind, "mk") && len(xw) == 2 && xw[0] == "E" &&
		text(xw[1]) == "x509: unknown elliptic curve" && strings.Contains(args, "2b81040021") {
		// spec 41 create_certificate: "a P-224 key is CertErr("x509:
		// unknown elliptic curve")" (x509.xo: "Go cannot sign with one";
		// Go 1.27 does), checked before the template's other errors
		return "p224-signer"
	}
	return ""
}

// diffFields are the k=v fields of two OK answers that differ, with
// Go's and Xo's values.
func diffFields(goA, xoA string) map[string][2]string {
	m := map[string]string{}
	for _, f := range strings.Fields(xoA) {
		k, v, _ := strings.Cut(f, "=")
		m[k] = v
	}
	d := map[string][2]string{}
	for _, f := range strings.Fields(goA) {
		if k, v, ok := strings.Cut(f, "="); ok && m[k] != v {
			d[k] = [2]string{v, m[k]}
		}
	}
	return d
}

func only(d map[string][2]string, keys ...string) bool {
	if len(d) == 0 {
		return false
	}
	for k := range d {
		ok := false
		for _, x := range keys {
			ok = ok || k == x
		}
		if !ok {
			return false
		}
	}
	return true
}

// explain names the filed bug that explains one field's difference.
func explain(k, g, x string) string {
	switch k {
	case "iss", "sub":
		// see bugs/b105-x509-names-follow-go126: an attribute of an OID
		// with no short name and a string value is "OID=#DER" in
		// display(); Go 1.27's Name.String writes the string
		if strings.Contains(text(x), "=#") {
			return "b105-x509-names-follow-go126"
		}
	case "crldp", "ocsp", "iurl":
		// see bugs/b108-x509-non-utf8-uri-dropped: a URL that is not
		// UTF-8 loses its text (Go keeps its bytes)
		for _, it := range strings.Split(g, ",") {
			if !utf8.ValidString(text(it)) {
				return "b108-x509-non-utf8-uri-dropped"
			}
		}
	case "pka":
		// see bugs/b107-x509-public-key-algorithm-trailing: an SPKI with
		// bytes after its BIT STRING parses, but public_key_algorithm is "0"
		if x == "0" {
			return "b107-x509-public-key-algorithm-trailing"
		}
	case "sa":
		// see bugs/b106-x509-pss-params-lax: RSASSA-PSS parameters Go
		// refuses (MGF1 hash parameters not NULL, an MGF that is not a
		// SEQUENCE) name a PSS algorithm natively
		if g == "0" && strings.HasSuffix(x, "-RSAPSS") {
			return "b106-x509-pss-params-lax"
		}
	case "uri":
		// a doc mismatch (kb/findings/v0.55.1.md, x509-go-backend-uri-normalized): --backend=go gives
		// Go's url.URL String() (scheme lowercased, re-escaped), not the text
		if os.Getenv("GOBACKEND") != "" {
			gs, xs := strings.Split(g, ","), strings.Split(x, ",")
			if len(gs) != len(xs) {
				return ""
			}
			for i := range gs {
				u, err := url.Parse(text(gs[i]))
				if err != nil || u.String() != text(xs[i]) {
					return ""
				}
			}
			return "doc-x509-go-backend-uri-normalized"
		}
	}
	return ""
}

// known: filed bugs, by a stable pattern; "" for none.
func known(kind, args, want, got string) string {
	gw, xw := strings.Fields(want), strings.Fields(got)
	xt := ""
	if len(xw) >= 2 && xw[0] == "E" {
		xt = text(lastField(got))
	}
	gt := ""
	if len(gw) >= 2 && gw[0] == "E" {
		gt = text(lastField(want))
	}
	// see bugs/b105-x509-names-follow-go126: an attribute value of a type
	// other than Go's six string types (UniversalString, INTEGER, a
	// context tag, ...) is refused; Go 1.27 keeps it (readASN1Any)
	if strings.Contains(xt, "unsupported string type") || strings.Contains(got, "unsupported string type") {
		return "b105-x509-names-follow-go126"
	}
	// see bugs/b105-x509-names-follow-go126: the same parser's text for a
	// value that is not one ASN.1 element drops Go's ": invalid ASN.1
	// element"
	if gt == "x509: invalid RDNSequence: invalid attribute value: invalid ASN.1 element" && xt == "x509: invalid RDNSequence: invalid attribute value" {
		return "b105-x509-names-follow-go126"
	}
	if len(gw) > 0 && gw[0] == "OK" && len(xw) > 0 && xw[0] == "OK" {
		// every differing field must be explained, each by a filed bug
		d := diffFields(want, got)
		first := ""
		for _, k := range []string{"iss", "sub", "crldp", "ocsp", "iurl", "pka", "sa", "uri"} {
			if v, ok := d[k]; ok {
				if r := explain(k, v[0], v[1]); r != "" {
					delete(d, k)
					if first == "" {
						first = r
					}
				}
			}
		}
		if len(d) == 0 && first != "" {
			return first
		}
	}
	// see bugs/b106-x509-pss-params-lax: the same request's signature
	// check (Go: algorithm unimplemented)
	if kind == "rsig" && gt == "x509: cannot verify signature: algorithm unimplemented" && !strings.Contains(got, "algorithm unimplemented") {
		return "b106-x509-pss-params-lax"
	}
	// see bugs/b101-x509-csr-bad-subject-accepted: a request whose subject
	// Go refuses parses natively, with an empty subject
	if kind == "csr" && strings.Contains(gt, "invalid RDNSequence") && len(xw) > 0 && xw[0] == "OK" {
		return "b101-x509-csr-bad-subject-accepted"
	}
	// a doc mismatch (kb/findings/v0.55.1.md, x509-csr-error-texts): parse_request's texts for
	// malformed DER are neither Go's (encoding/asn1's) nor the spec's one
	// "x509: malformed certificate request"
	if kind == "csr" && gt != "" && xt != "" {
		return "doc-x509-csr-error-texts"
	}
	// see bugs/b109-x509-create-ipv4-mapped: an IPv4-mapped IPv6 address
	// (::ffff:a.b.c.d) in a template is refused; Go's CreateCertificate
	// writes it as the IPv4 address
	if strings.HasPrefix(kind, "mk") && xt == "x509: SAN iPAddress contains IPv4-mapped IPv6 address" && strings.Contains(args, hs("::ffff:")) {
		return "b109-x509-create-ipv4-mapped"
	}
	return ""
}

type group struct {
	name  string
	kinds []string
	verb  bool // verify-type answers: "E KIND hex"
}

func doCmp(w string) int {
	read := func(name string) map[string]string {
		m := map[string]string{}
		f, err := os.Open(filepath.Join(w, name))
		if err != nil {
			return m
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<26)
		for sc.Scan() {
			id, rest, _ := strings.Cut(sc.Text(), " ")
			m[id] = rest
		}
		return m
	}
	kinds := map[string]string{}
	argsOf := map[string]string{}
	{
		f, _ := os.Open(filepath.Join(w, "cases.txt"))
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<26)
		for sc.Scan() {
			p := strings.SplitN(sc.Text(), " ", 3)
			kinds[p[1]] = p[0]
			argsOf[p[1]] = p[2]
		}
		f.Close()
	}
	expect, xo, mk, bad, lax := read("expect.txt"), read("xo.txt"), read("mk.txt"), read("bad"), read("lax.txt")
	groups := []group{
		{"parse", []string{"cert", "csr", "crl", "certs", "pem"}, false},
		{"signatures", []string{"csig", "rsig", "lsig"}, true},
		{"verify", []string{"ver", "host"}, true},
		{"oids", []string{"oid"}, false},
		{"key encodings", []string{"key"}, false},
		{"create", []string{"mkcert", "mkcsr", "mkcrl"}, false},
	}
	fails := 0
	specN := map[string]int{}
	knownN := map[string]int{}
	for _, g := range groups {
		in := map[string]bool{}
		for _, k := range g.kinds {
			in[k] = true
		}
		var ids []string
		count := map[string]int{}
		for id := range expect {
			if in[kinds[id]] {
				ids = append(ids, id)
				count[kinds[id]]++
			}
		}
		sort.Slice(ids, func(i, j int) bool { return len(ids[i]) < len(ids[j]) || len(ids[i]) == len(ids[j]) && ids[i] < ids[j] })
		var diffs, tdiffs []string
		diffKinds := map[string]int{}
		for _, id := range ids {
			if _, b := bad[id]; b {
				continue
			}
			kind, want := kinds[id], expect[id]
			got, ok := xo[id]
			if !ok {
				diffs = append(diffs, fmt.Sprintf("%s %s: no answer", kind, id))
				diffKinds[kind]++
				continue
			}
			if want == got {
				continue
			}
			if r := spec(kind, argsOf[id], want, got); r != "" {
				specN[r]++
				continue
			}
			if _, l := lax[id]; l && isLaxStricter(kind, want, got) {
				// Go's encoding/asn1 accepted bytes that are not DER (an
				// explicit tag's content past its length, elements after a
				// SEQUENCE's last field, or a key Go would write otherwise)
				// and Xo refused them: Xo is the stricter, not a bug
				specN["go-accepts-non-der"]++
				continue
			}
			if r := known(kind, argsOf[id], want, got); r != "" {
				knownN[r]++
				continue
			}
			if want == "CHECK" {
				if strings.HasPrefix(got, "E ") {
					diffs = append(diffs, fmt.Sprintf("%s %s: Go made it, xo: %s", kind, id, short(text(strings.Fields(got)[1]))))
					diffKinds[kind]++
					continue
				}
				gp := strings.Fields(mk[id])
				if v := checkMk(kind, got, gp[0], gp[1]); v != "CHECK" {
					diffs = append(diffs, fmt.Sprintf("%s %s: %s [%s]", kind, id, v, short(argsOf[id][strings.LastIndex(argsOf[id], " ")+1:])))
					diffKinds[kind]++
				}
				continue
			}
			main := func(a string) string {
				f := strings.Fields(a)
				if len(f) > 0 && f[0] == "E" {
					if g.verb && len(f) > 1 {
						return "E " + f[1]
					}
					return "E"
				}
				return a
			}
			if main(want) != main(got) {
				diffs = append(diffs, fmt.Sprintf("%s %s: %s", kind, id, fieldDiff(want, got)))
				diffKinds[kind]++
			} else if want != got {
				tdiffs = append(tdiffs, fmt.Sprintf("%s %s: go=%q xo=%q", kind, id, text(lastField(want)), text(lastField(got))))
			}
		}
		var cs []string
		for _, k := range g.kinds {
			if count[k] > 0 {
				cs = append(cs, fmt.Sprintf("%s %d", k, count[k]))
			}
		}
		res := func(name string, d []string, extra string) {
			if len(d) == 0 {
				fmt.Printf("PASS  %s\n", name)
				return
			}
			fails++
			ex := d[:min(4, len(d))]
			fmt.Printf("FAIL  %s: %d differ%s: %s\n", name, len(d), extra, strings.Join(ex, " || "))
		}
		var dk []string
		for k, n := range diffKinds {
			dk = append(dk, fmt.Sprintf("%s %d", k, n))
		}
		sort.Strings(dk)
		res(fmt.Sprintf("%s: same verdict and fields as Go (%s)", g.name, strings.Join(cs, ", ")), diffs, " ("+strings.Join(dk, ", ")+")")
		res(fmt.Sprintf("%s: same error texts as Go", g.name), tdiffs, "")
		if os.Getenv("ALLDIFF") != "" {
			for _, d := range append(diffs, tdiffs...) {
				fmt.Println("  ", d)
			}
		}
	}
	for r, n := range specN {
		fmt.Printf("SPEC  %s: %d\n", r, n)
	}
	for r, n := range knownN {
		fmt.Printf("KNOWN %s: %d\n", r, n)
	}
	return fails
}

func isLaxStricter(kind, want, got string) bool {
	if kind == "key" || strings.HasPrefix(want, "OK") || strings.HasPrefix(got, "P ") {
		return true
	}
	// A non-DER CSR/cert/CRL whose signature AlgorithmIdentifier parameters
	// (e.g. an RSASSA-PSS explicit tag whose length runs past its inner
	// SEQUENCE) Go's encoding/asn1 accepted while Xo's strict DER parser
	// treated as an unknown signature algorithm (#2612).
	if (kind == "rsig" || kind == "csig" || kind == "lsig") && text(lastField(got)) == "x509: cannot verify signature: algorithm unimplemented" {
		return true
	}
	return false
}

func lastField(a string) string {
	f := strings.Fields(a)
	if len(f) == 0 {
		return ""
	}
	return f[len(f)-1]
}
