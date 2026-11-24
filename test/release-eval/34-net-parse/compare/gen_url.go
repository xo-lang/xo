package main

// std/url (spec/std.md 20 and 20.1) against net/url.

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"
)

// fix is section 0's rule for decoded URL parts: each byte of an invalid
// UTF-8 sequence as its %XX escape (Go keeps the raw bytes).
func fix(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			fmt.Fprintf(&b, "%%%02X", s[i])
		} else {
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

var urlAlpha = []string{"%", "%2", "%25", "%zz", "%FF", "%E2%82", "%00", "%2F", "%3A", "%40", "%5B",
	"@", ":", "/", "//", "?", "#", "[", "]", " ", "\t", "\n", "\x00", "\x7f", "é", "€", "\\", "\"",
	"<", ">", "{", "}", "|", "^", "`", "'", ";", "&", "=", "+", "$", ",", "!", "*", "(", ")",
	"0", "9", "a", "F", "x", "-", ".", "..", "_", "~", "\r", "\x01", "%25", "%2e", "%5D", "[::1]", ":80", "@h", "%0A", "\u202e", "\ufeff", "😀"}

var urlSchemes = []string{"http", "https", "HTTP", "HtTpS", "ftp", "mailto", "file", "javascript",
	"git+ssh", "a1", "a.b-c", "urn", "ws", "1a", "", "h ttp", "-x"}
var urlUsers = []string{"", "", "", "user@", "user:pass@", "us%20er:p%40ss@", "a:b:c@", "@", ":@",
	"%zz@", "u ser@", "ü:ö@", "%FF@", "user:%FF@", "u%3Aser:x@", "!$&'()*+,;=:x@", "a@b@"}
var urlHosts = []string{"example.com", "EXAMPLE.com", "[::1]", "[fe80::1%25en0]", "[fe80::1%en0]",
	"[::1%25%41]", "[fe80::1%25%65n0]", "127.0.0.1", "1.2.3.4:80", "host:8080", "host:", "host:http",
	"host:1:2", "[::1]:443", "[::1]x", "[::1", "::1]", "::1", "exa mple.com", "xn--bcher-kva.example",
	"bücher.example", "%41.com", "a%2Fb", "host%00", "", "h_o_s_t", "*", "[v1.fe]",
	"[2001:db8::1]:65536", "host:-1", "1.2.3.4%25eth0", "[1.2.3.4]", "[::ffff:1.2.3.4]:8",
	"%E2%82%AC.com", "%c3%bc.de", "a.b.c.d.e.f", "[fe80::1%25]", "[::1]:", "x:0", "x:65535",
	"[]", "[fe80::1%25en0]:80", "%3A", "h%2525"}
var urlPaths = []string{"", "/", "/a/b", "/a%2Fb", "/%FF", "/a b", "/a%20b", "//x", "/../a", "./a",
	"a:b", "/%", "/%zz", "/é", "/;a", "/%E2%82", "/a%2F%2Fb", ":x", "/~u/", "/a/./b/../c",
	"/%2e%2e/", "/a+b", "/%41", "/x?", "/%c3%a9", "/%C3%A9", "a", "../", "/a%", "/%25", "/a%2fb"}
var urlQueries = []string{"", "", "?", "?a=1&b=2", "?a=1;b=2", "?a", "?%zz=1", "?a=%FF", "?q=a+b",
	"?&&a=&=b", "?a=1&a=2", "?x=%E2%82%AC", "?a=%", "?=", "?a=b=c", "?%26=%3D", "?;", "?a b=c d"}
var urlFrags = []string{"", "", "#", "#f", "#a b", "#%FF", "#%zz", "#%23", "#/a?b", "#é", "#%e2%82%ac",
	"#a#b", "#%2F"}
var urlRefs = []string{"", ".", "..", "../", "../../a", "../../../../g", "/x", "//h/p", "//h", "?q", "#f",
	"g;x", "g?y#s", "./g/.", "mailto:x", "http:g", "g/../h", ";x", "g;x?y#s", "/./g", "/../g", "g.",
	".g", "g..", "..g", "./../g", "g/./h", "g/../../h", "http://other/x", "HTTP://x", "//[::1]:8/p",
	"%2e%2e/x", "a%2Fb", "?", "#", "x:y", "./x:y", "/%FF", "//u@h", "file:///etc", ":", "//"}

func (g *gen) urlText() string {
	var s string
	switch g.r.IntN(12) {
	case 10, 11: // a scheme and pieces of the alphabet
		s = g.pick(urlSchemes) + g.pick([]string{":", "://", ":/", ""})
		for j := 1 + g.r.IntN(16); j > 0; j-- {
			s += g.pick(urlAlpha)
		}
	case 0: // opaque
		s = g.pick(urlSchemes) + ":" + g.pick([]string{"a@b", "opaque", "x:y", "%FF", "", "/", "a/b"}) +
			g.pick(urlQueries) + g.pick(urlFrags)
	case 1: // relative
		s = g.pick(urlPaths) + g.pick(urlQueries) + g.pick(urlFrags)
	case 2: // network path
		s = "//" + g.pick(urlUsers) + g.pick(urlHosts) + g.pick(urlPaths) + g.pick(urlQueries)
	default:
		sch := g.pick(urlSchemes)
		if g.r.IntN(8) == 0 {
			s = sch + ":" + g.pick(urlPaths) + g.pick(urlQueries) + g.pick(urlFrags)
		} else {
			s = sch + "://" + g.pick(urlUsers) + g.pick(urlHosts) + g.pick(urlPaths) + g.pick(urlQueries) +
				g.pick(urlFrags)
		}
	}
	if g.r.IntN(2) == 0 {
		s = g.mutate(s, urlAlpha)
	}
	return s
}

// urlFields: the fields main.xo prints for a parsed URL.
func urlFields(u *url.URL) []string {
	fixed := *u
	fixed.Host = fix(u.Host)
	user, uname, pwset, pw := "0", "", "0", ""
	if u.User != nil {
		user = "1"
		uname = fix(u.User.Username())
		p, ok := u.User.Password()
		pw = fix(p)
		if ok {
			pwset = "1"
			fixed.User = url.UserPassword(uname, pw)
		} else {
			fixed.User = url.User(uname)
		}
	}
	rawPath := u.RawPath
	if !utf8.ValidString(u.Path) {
		rawPath = u.EscapedPath()
	}
	rawFrag := u.RawFragment
	if !utf8.ValidString(u.Fragment) {
		rawFrag = u.EscapedFragment()
	}
	q := url.Values{}
	for k, vs := range u.Query() {
		for _, v := range vs {
			q.Add(fix(k), fix(v))
		}
	}
	return []string{"OK", u.Scheme, u.Opaque, user, uname, pwset, pw, fix(u.Host), fix(u.Path), rawPath,
		b2s(u.OmitHost), b2s(u.ForceQuery), u.RawQuery, fix(u.Fragment), rawFrag, fixed.String(),
		fixed.Redacted(), u.EscapedPath(), u.EscapedFragment(), fixed.Hostname(), fixed.Port(),
		u.RequestURI(), b2s(u.IsAbs()), q.Encode()}
}

func valuesFields(v url.Values) []string {
	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var all []string
	for _, k := range keys {
		all = append(all, fmt.Sprintf("%q=%q", k, v[k]))
	}
	return []string{v.Encode(), strings.Join(all, "\n")}
}

func genURL(g *gen, n int) {
	for i := 0; i < 60*n; i++ {
		s := g.urlText()
		if u, err := url.Parse(s); err != nil {
			g.add("url", []string{s}, []string{"E", err.Error()})
		} else {
			g.add("url", []string{s}, urlFields(u))
		}
	}
	for i := 0; i < 20*n; i++ {
		s := g.urlText()
		if g.r.IntN(2) == 0 {
			s = "/" + strings.TrimLeft(s, "/")
		}
		if u, err := url.ParseRequestURI(s); err != nil {
			g.add("urlreq", []string{s}, []string{"E", err.Error()})
		} else {
			g.add("urlreq", []string{s}, urlFields(u))
		}
	}
	for i := 0; i < 30*n; i++ {
		base := g.pick([]string{"http://a/b/c/d;p?q", "https://u:p@h:8/x/y/", "http://h", "http://h/",
			"mailto:a@b", "file:///a/b", "//h/a/b", "/a/b/c", "a/b", "", "http://[::1]/a/../b",
			"http://h/a%2Fb/c", "http://h/%FF/x"})
		if g.r.IntN(3) == 0 {
			base = g.urlText()
		}
		ref := g.pick(urlRefs)
		if g.r.IntN(3) == 0 {
			ref = g.mutate(ref, urlAlpha)
		}
		b, err := url.Parse(base)
		if err != nil {
			continue
		}
		if u, err := b.Parse(ref); err != nil {
			g.add("urlref", []string{base, ref}, []string{"E", err.Error()})
		} else {
			g.add("urlref", []string{base, ref}, urlFields(u))
			// the path go1.26.0 gives, when it is another
			if r, err := url.Parse(ref); err == nil && r.Scheme == "" && r.Host == "" && r.User == nil && r.Opaque == "" && r.Path != "" {
				if old := resolvePath1260(b.EscapedPath(), r.EscapedPath()); old != u.EscapedPath() {
					if p, err := url.PathUnescape(old); err == nil {
						g.alt([]string{fix(p)})
					}
				}
			}
		}
	}
	// JoinPath, the function and the method
	jp := []string{"a", "../b", "..", ".", "", "/", "c/", "%zz", "é", "a b", "//x", "%2F", "../../..", "x/./y", "?q", "#f"}
	for i := 0; i < 10*n; i++ {
		base := g.urlText()
		var elems []string
		for j := g.r.IntN(4); j > 0; j-- {
			elems = append(elems, g.pick(jp))
		}
		if strings.Join(elems, "\x1f") == "" {
			elems = nil // [""] would read back as []
		}
		f := []string{}
		if r, err := url.JoinPath(base, elems...); err != nil {
			f = append(f, "E", err.Error())
		} else {
			// Go's String of the joined URL, with section 0's rule for a
			// userinfo or host that is not UTF-8 (r itself when there is none)
			pu, _ := url.Parse(base)
			_ = r
			f = append(f, "OK", urlFields(pu.JoinPath(elems...))[15])
		}
		if u, err := url.Parse(base); err == nil {
			ju := u.JoinPath(elems...)
			f = append(f, urlFields(ju)...)
		} else {
			f = append(f, "BASE")
		}
		g.add("urljoin", []string{base, strings.Join(elems, "\x1f")}, f)
	}
	// escaping both ways
	for i := 0; i < 30*n; i++ {
		var s string
		if g.r.IntN(2) == 0 {
			for j := g.r.IntN(12); j > 0; j-- {
				s += g.pick(urlAlpha)
			}
		} else {
			s = g.urlText()
		}
		f := []string{url.QueryEscape(s), url.PathEscape(s)}
		if v, err := url.QueryUnescape(s); err != nil {
			f = append(f, "E", err.Error())
		} else {
			f = append(f, "OK", fix(v))
		}
		if v, err := url.PathUnescape(s); err != nil {
			f = append(f, "E", err.Error())
		} else {
			f = append(f, "OK", fix(v))
		}
		g.add("urlesc", []string{s}, f)
	}
	// parse_query (Go keeps the pairs around an error; Xo returns the
	// error alone: spec/std.md 20, so only the error is compared)
	qa := []string{"a", "b", "a=1", "b=2", "a=", "=1", "", "%zz", "%FF=%FE", "x=%E2%82%AC", "c=a+b",
		"d=1;e=2", "é=ü", "k%3D=v%26", "+=+", "a=b=c", "%41=%42"}
	for i := 0; i < 20*n; i++ {
		var parts []string
		for j := g.r.IntN(8); j >= 0; j-- {
			parts = append(parts, g.pick(qa))
		}
		s := strings.Join(parts, "&")
		if g.r.IntN(4) == 0 {
			s = g.mutate(s, urlAlpha)
		}
		v, err := url.ParseQuery(s)
		if err != nil {
			g.add("urlquery", []string{s}, []string{"E", err.Error()})
			continue
		}
		fv := url.Values{}
		for k, vs := range v {
			for _, x := range vs {
				fv.Add(fix(k), fix(x))
			}
		}
		g.add("urlquery", []string{s}, append([]string{"OK"}, valuesFields(fv)...))
	}
	// the parameter limit (10000) and a few big queries
	for _, k := range []int{9999, 10000, 10001, 20000} {
		parts := make([]string, k)
		for j := range parts {
			parts[j] = fmt.Sprintf("k%d=%d", j%5000, j)
		}
		s := strings.Join(parts, "&")
		if v, err := url.ParseQuery(s); err != nil {
			g.add("urlquery", []string{s}, []string{"E", err.Error()})
		} else {
			g.add("urlquery", []string{s}, append([]string{"OK"}, valuesFields(v)...))
		}
	}
	// Values operations past SMALL (16 keys, where 0.55.0 switches to a map)
	for i := 0; i < 10*n; i++ {
		nk := 1 + g.r.IntN(40)
		v := url.Values{}
		var ops []string
		for j := g.r.IntN(80); j >= 0; j-- {
			k := fmt.Sprintf("k%d", g.r.IntN(nk))
			if g.r.IntN(10) == 0 {
				k = g.pick([]string{"", "é", "a b", "&", "="})
			}
			x := fmt.Sprintf("v%d", g.r.IntN(5))
			switch g.r.IntN(6) {
			case 0, 1, 2:
				v.Add(k, x)
				ops = append(ops, "a", k, x)
			case 3, 4:
				v.Set(k, x)
				ops = append(ops, "s", k, x)
			case 5:
				v.Del(k)
				ops = append(ops, "r", k, "")
			}
		}
		probe := fmt.Sprintf("k%d", g.r.IntN(nk))
		f := valuesFields(v)
		first, has := "", "0"
		if v.Has(probe) {
			has = "1"
			first = "S" + v.Get(probe)
		}
		f = append(f, has, first, strings.Join(v[probe], ","))
		g.add("urlvalues", []string{probe, strings.Join(ops, "\x1f")}, f)
	}
}
