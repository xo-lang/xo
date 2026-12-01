package main

// std/uuid (spec/std.md 24) against google/uuid v1.6.0, std/publicsuffix
// (83) against x/net/publicsuffix v0.60.0, std/httpproxy (82) against
// x/net/http/httpproxy v0.60.0.

import (
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/net/http/httpproxy"
	"golang.org/x/net/publicsuffix"
)

var uuidAlpha = []string{"-", "{", "}", "g", "G", "0", "f", "F", "é", "ü", "€", "😀", "́", " ",
	"urn:uuid:", "\x00", "ff", "--", "ß", "Ā"}

func uuidFields(u uuid.UUID) []string {
	sec, nsec := u.Time().UnixTime()
	return []string{"OK", u.String(), fmt.Sprint(int(u.Version())), u.Variant().String(), u.URN(),
		fmt.Sprint(int64(u.Time())), fmt.Sprint(sec), fmt.Sprint(nsec), fmt.Sprint(u.ClockSequence()),
		hex.EncodeToString(u.NodeID())}
}

func genUUID(g *gen, n int) {
	for i := 0; i < 40*n; i++ {
		var b [16]byte
		for j := range b {
			b[j] = byte(g.r.IntN(256))
		}
		u := uuid.UUID(b)
		s := u.String()
		switch g.r.IntN(8) {
		case 0:
			s = strings.ToUpper(s)
		case 1:
			s = g.pick([]string{"urn:uuid:", "URN:UUID:", "Urn:Uuid:", "urn:uid::"}) + s
		case 2:
			s = g.pick([]string{"{", "(", "x", "é"}) + s + g.pick([]string{"}", ")", "y", "é"})
		case 3:
			s = strings.ReplaceAll(s, "-", "")
		case 4:
			s = g.pick([]string{"00000000-0000-0000-0000-000000000000", "ffffffff-ffff-ffff-ffff-ffffffffffff",
				"6ba7b810-9dad-11d1-80b4-00c04fd430c8", "", "-", "urn:uuid:", "{}", "0"})
		}
		if g.r.IntN(2) == 0 {
			s = g.mutate(s, uuidAlpha)
		}
		// multi-byte runes replacing bytes keep some byte lengths at 36,
		// 38, 45 or 32 (0.55.0: some of these faulted)
		if g.r.IntN(6) == 0 {
			bs := []rune(s)
			if len(bs) > 2 {
				k := g.r.IntN(len(bs) - 1)
				bs[k] = []rune(g.pick([]string{"é", "€", "😀"}))[0]
				s = string(bs)
			}
		}
		if u2, err := uuid.Parse(s); err != nil {
			g.add("uuid", []string{s}, []string{"E", err.Error()})
		} else {
			g.add("uuid", []string{s}, uuidFields(u2))
		}
	}
	// multi-byte runes in place of as many bytes: the byte length is one
	// of the lengths Parse takes (36, 38, 45, 32), the runes are not
	// (0.55.0 fixed a fault building this error)
	for i := 0; i < 20*n; i++ {
		var b [16]byte
		for j := range b {
			b[j] = byte(g.r.IntN(256))
		}
		u := uuid.UUID(b)
		s := g.pick([]string{u.String(), "{" + u.String() + "}", "urn:uuid:" + u.String(),
			strings.ReplaceAll(u.String(), "-", "")})
		for k := 1 + g.r.IntN(3); k > 0; k-- {
			rr := g.pick([]string{"é", "€", "😀", "\u0300", "ß"})
			p := g.r.IntN(len(s) - len(rr) + 1)
			if utf8.ValidString(s[:p] + rr + s[p+len(rr):]) {
				s = s[:p] + rr + s[p+len(rr):]
			}
		}
		if _, err := uuid.Parse(s); err != nil {
			g.add("uuid", []string{s}, []string{"E", err.Error()})
		} else {
			u2, _ := uuid.Parse(s)
			g.add("uuid", []string{s}, uuidFields(u2))
		}
	}
	// version 6 UUIDs whose first 8 bytes, read as google/uuid's Time,
	// are near Int's smallest
	for i := 0; i < 2*n; i++ {
		var b [16]byte
		for j := range b {
			b[j] = byte(g.r.IntN(256))
		}
		b[0] = byte(0x80 + g.r.IntN(3))
		b[6] = 0x60 | b[6]&0x0f
		b[8] = 0x80 | b[8]&0x3f
		u := uuid.UUID(b)
		g.add("uuid", []string{u.String()}, uuidFields(u))
	}
	for i := 0; i < 5*n; i++ {
		b := make([]byte, g.pick2([]int{16, 16, 16, 15, 17, 0}))
		for j := range b {
			b[j] = byte(g.r.IntN(256))
		}
		if u, err := uuid.FromBytes(b); err != nil {
			g.add("uuidbytes", []string{hex.EncodeToString(b)}, []string{"E", err.Error()})
		} else {
			g.add("uuidbytes", []string{hex.EncodeToString(b)}, uuidFields(u))
		}
	}
	spaces := map[string]uuid.UUID{"dns": uuid.NameSpaceDNS, "url": uuid.NameSpaceURL, "oid": uuid.NameSpaceOID, "x500": uuid.NameSpaceX500}
	for i := 0; i < 5*n; i++ {
		sp := g.pick([]string{"dns", "url", "oid", "x500"})
		name := g.pick([]string{"", "example.com", "https://example.com/x", "é", "a\x00b"}) + fmt.Sprint(g.r.IntN(1000))
		g.add("uuidname", []string{sp, name}, []string{uuid.NewMD5(spaces[sp], []byte(name)).String(),
			uuid.NewSHA1(spaces[sp], []byte(name)).String()})
	}
}

func (g *gen) pick2(xs []int) int { return xs[g.r.IntN(len(xs))] }

var pslSuffixes = []string{"com", "co.uk", "uk", "ck", "www.ck", "kawasaki.jp", "city.kawasaki.jp",
	"x.kawasaki.jp", "github.io", "blogspot.com", "s3.amazonaws.com", "compute.amazonaws.com",
	"us-east-1.compute.amazonaws.com", "appspot.com", "xn--p1ai", "jp", "tokyo.jp", "kyoto.jp", "bd",
	"er", "mm", "nom.br", "br", "gov.uk", "pvt.k12.ma.us", "k12.ma.us", "ma.us", "us", "bar", "local",
	"example", "test", "onion", "arpa", "in-addr.arpa", "ip6.arpa", "cy", "com.cy", "zz", "xn--90a3ac",
	"platform.sh", "pages.dev", "web.app", "nyc.mn", "co", "io", "de", "fr", "gouv.fr", "net.au",
	"ac.uk", "sch.uk", "nhs.uk", "1", "123", "a", "-", "xn--", "*", "!www", ""}

// pslRules: x/net's own list of rules (its table_test.go), when run.sh
// names it in PSL_RULES
func pslRules() []string {
	path := os.Getenv("PSL_RULES")
	if path == "" {
		return nil
	}
	var out []string
	for _, l := range readLines(path) {
		if strings.HasPrefix(l, "\t\"") && strings.HasSuffix(l, "\",") {
			out = append(out, l[2:len(l)-2])
		}
	}
	return out
}

func genPSL(g *gen, n int) {
	rules := pslRules()
	labels0 := []string{"www", "a", "x", "example", "0", "xn--bcher-kva"}
	for i := 0; i < 60*n && len(rules) > 0; i++ {
		r := g.pick(rules)
		// a rule's wildcard gets a label, an exception rule is its name,
		// and 0 to 2 labels go in front
		r = strings.TrimPrefix(r, "!")
		r = strings.ReplaceAll(r, "*", g.pick(labels0))
		for j := g.r.IntN(3); j > 0; j-- {
			r = g.pick(labels0) + "." + r
		}
		if g.r.IntN(10) == 0 {
			r = g.mutate(r, []string{".", "-", "a", "0", "*", "!", "_", "xn--"})
		}
		ps, icann := publicsuffix.PublicSuffix(r)
		f := []string{ps, b2s(icann)}
		if e, err := publicsuffix.EffectiveTLDPlusOne(r); err != nil {
			f = append(f, "E", err.Error())
		} else {
			f = append(f, "OK", e)
		}
		g.add("psl", []string{r}, f)
	}
	labels := []string{"www", "example", "foo", "a", "b", "xn--bcher-kva", "s3", "my-app", "x", "0",
		"city", "pvt", "k12", "compute", "test"}
	for i := 0; i < 40*n; i++ {
		d := g.pick(pslSuffixes)
		for j := g.r.IntN(4); j > 0; j-- {
			d = g.pick(labels) + "." + d
		}
		switch g.r.IntN(12) {
		case 0:
			d = d + "."
		case 1:
			d = "." + d
		case 2:
			d = g.pick([]string{"127.0.0.1", "1.2.3.4", "::1", "[::1]", "999.1.1.1", "localhost", "", ".", ".."})
		case 3:
			d = strings.Replace(d, ".", "..", 1)
		}
		if g.r.IntN(8) == 0 {
			d = g.mutate(d, []string{".", "-", "a", "0", "*", "!", "_"})
		}
		ps, icann := publicsuffix.PublicSuffix(d)
		f := []string{ps, b2s(icann)}
		if e, err := publicsuffix.EffectiveTLDPlusOne(d); err != nil {
			f = append(f, "E", err.Error())
		} else {
			f = append(f, "OK", e)
		}
		g.add("psl", []string{d}, f)
	}
}

func genProxy(g *gen, n int) {
	proxies := []string{"", "", "proxy:8080", "http://proxy:3128", "https://sp:443", "socks5://s:1080",
		"http://u:p@proxy", "proxy", "http://", "[::1]:80", "http://[fe80::1%25en0]:3128", "ftp://f",
		"HTTP://Proxy.Example:80/", "http://proxy:3128/path?q=1", "p:0", "http://p:65536", "1.2.3.4",
		"https://u%40x:p%3A@p.example:8443", "proxy.example.com:3128 ", " proxy:1"}
	noTokens := []string{"*", "example.com", ".example.com", "*.example.com", "EXAMPLE.org", "10.0.0.0/8",
		"192.168.1.1", "192.168.1.1:8080", "[::1]", "::1", "2001:db8::/32", "host:80", ".", "", " foo.com ",
		"bücher.de", "xn--bcher-kva.de", "localhost", "127.0.0.2", "example.com:443", ".com", "a.example.com",
		"[2001:db8::5]:8080", "2001:db8::5", "*.", "*.*", "10.1.2.3/32", "10.1.2.3/33", "fe80::/10"}
	hosts := []string{"example.com", "a.example.com", "EXAMPLE.COM", "example.com.evil", "notexample.com",
		"10.1.2.3", "192.168.1.1", "[::1]", "[2001:db8::5]", "localhost", "127.0.0.1", "127.1.2.3",
		"bücher.de", "xn--bcher-kva.de", "foo.com", "host", "example.org", "b.a.example.com", "[fe80::2]",
		"LOCALHOST", "localhost.", "example.com.", "11.0.0.1"}
	for i := 0; i < 40*n; i++ {
		var toks []string
		for j := g.r.IntN(5); j > 0; j-- {
			toks = append(toks, g.pick(noTokens))
		}
		cfg := httpproxy.Config{HTTPProxy: g.pick(proxies), HTTPSProxy: g.pick(proxies),
			NoProxy: strings.Join(toks, g.pick([]string{",", ", ", " ,"}))}
		req := g.pick([]string{"http", "https"}) + "://" + g.pick(hosts) +
			g.pick([]string{"", "", ":80", ":443", ":8080"}) + "/x"
		u, err := url.Parse(req)
		if err != nil {
			continue
		}
		p, err := cfg.ProxyFunc()(u)
		f := []string{}
		switch {
		case err != nil:
			f = append(f, "E", err.Error())
		case p == nil:
			f = append(f, "D")
		default:
			f = append(f, "P", strings.ToLower(p.Scheme), p.Hostname(), p.Port(), p.User.Username())
		}
		why := ""
		setting, name := cfg.HTTPProxy, "HTTP_PROXY"
		if u.Scheme == "https" {
			setting, name = cfg.HTTPSProxy, "HTTPS_PROXY"
		}
		if proxyUnusable(setting) {
			// decision 0685: a setting that is set but unusable fails the
			// request unless NO_PROXY excludes it, where Go connects
			// directly or keeps a proxy it cannot dial
			why = "httpproxy: a setting that is set but unusable is an error unless NO_PROXY excludes the request (decision 0685)"
			good := httpproxy.Config{HTTPProxy: "http://good.invalid", HTTPSProxy: "http://good.invalid", NoProxy: cfg.NoProxy}
			if gp, gerr := good.ProxyFunc()(u); gerr == nil && gp == nil {
				f = []string{"D"}
			} else {
				f = []string{"E", name + " is set but is not an http or https proxy URL"}
			}
		}
		g.add("proxy", []string{cfg.HTTPProxy, cfg.HTTPSProxy, cfg.NoProxy, req}, f)
		if why != "" {
			g.note(why)
		}
	}
}

// proxyUnusable: a setting std/httpproxy cannot use (decision 0685): set
// (not blank) but not an http or https URL with a host, by itself or with
// "http://" before it (Go's parseProxy, which does not retry a value
// holding "://").
func proxyUnusable(v string) bool {
	if strings.TrimSpace(v) == "" {
		return false
	}
	pu, err := url.Parse(v)
	if err != nil || pu.Scheme == "" || pu.Host == "" {
		if strings.Contains(v, "://") {
			return true
		}
		if pu, err = url.Parse("http://" + v); err != nil {
			return true
		}
	}
	if pu.Scheme != "http" && pu.Scheme != "https" {
		return true
	}
	return pu.Host == "" || pu.Hostname() == ""
}
