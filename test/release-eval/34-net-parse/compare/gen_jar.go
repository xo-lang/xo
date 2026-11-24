package main

// std/cookiejar (spec/std.md 59) against go1.26.11's net/http/cookiejar
// (copied to cookiejar/ for its time-taking setCookies and cookies), with
// and without x/net's public suffix list.

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/netparse/compare/cookiejar"
	"golang.org/x/net/publicsuffix"
)

const jarBase = int64(1_750_000_000_000) // ms

func genJar(g *gen, n int) {
	hosts := []string{"www.example.com", "example.com", "a.b.example.com", "EXAMPLE.com", "example.co.uk",
		"www.example.co.uk", "co.uk", "foo.github.io", "github.io", "127.0.0.1", "[::1]", "localhost",
		"192.168.0.1", "www.bücher.test", "www.xn--bcher-kva.test", "host.local", "example.com.",
		"www.ck", "x.ck", "com", "a.com", "b.a.com", "127.0.0.2", "[2001:db8::1]"}
	paths := []string{"/", "/a", "/a/b", "/a/b/", "/ab", "", "/a/b/c", "/b", "/A"}
	for i := 0; i < 25*n; i++ {
		psl := g.r.IntN(2) == 0
		var opts *cookiejar.Options
		if psl {
			opts = &cookiejar.Options{PublicSuffixList: publicsuffix.List}
		}
		jar, _ := cookiejar.New(opts)
		jar2, _ := cookiejar.New(opts) // the alt: IPv6 URLs with a port
		var out2 []string
		bracketed := false
		now := jarBase
		var ops []string
		var out []string
		site := hosts[g.r.IntN(len(hosts))]
		for k := 3 + g.r.IntN(10); k > 0; k-- {
			now += int64(g.r.IntN(4)) * g.pick64([]int64{1, 1000, 3_600_000, 86_400_000})
			host := site
			if g.r.IntN(3) == 0 {
				host = g.pick(hosts)
			}
			scheme := g.pick([]string{"http", "https"})
			raw := scheme + "://" + host + g.pick([]string{"", "", ":8080"}) + g.pick(paths)
			u, err := url.Parse(raw)
			if err != nil {
				continue
			}
			t := time.UnixMilli(now)
			u2 := u
			if strings.HasPrefix(u.Host, "[") && u.Port() == "" {
				bracketed = true
				x := *u
				x.Host = u.Host + map[string]string{"http": ":80", "https": ":443"}[u.Scheme]
				u2 = &x
			}
			if g.r.IntN(2) == 0 {
				var cs []*http.Cookie
				rec := []string{"S", raw, fmt.Sprint(now)}
				for c := 1 + g.r.IntN(3); c > 0; c-- {
					ck := &http.Cookie{
						Name:     g.pick([]string{"a", "b", "c", "A", "id", "x y"}),
						Value:    g.pick([]string{"1", "2", "v", "", "a b", "é"}) + fmt.Sprint(g.r.IntN(9)),
						Quoted:   g.r.IntN(6) == 0,
						Path:     g.pick([]string{"", "", "/", "/a", "/a/", "a", "/b", "/a/b", "/A"}),
						Domain:   g.pick([]string{"", "", "", host, "." + host, "example.com", ".example.com", "com", "co.uk", "github.io", "ck", "127.0.0.1", "other.com", "EXAMPLE.COM", "bücher.test", "xn--bcher-kva.test", "localhost", ".", "..example.com", "a.com", "::1"}),
						Secure:   g.r.IntN(4) == 0,
						HttpOnly: g.r.IntN(4) == 0,
					}
					exp := ""
					switch g.r.IntN(6) {
					case 0:
						e := now + g.pick64([]int64{-3_600_000, -1000, 0, 1000, 3_600_000, 400 * 86_400_000})
						ck.Expires = time.UnixMilli(e)
						exp = fmt.Sprint(e)
					}
					switch g.r.IntN(6) {
					case 0:
						ck.MaxAge = int(g.pick64([]int64{-1, 1, 3600, 86400 * 400}))
					}
					cs = append(cs, ck)
					rec = append(rec, ck.Name, ck.Value, b2s(ck.Quoted), ck.Path, ck.Domain, exp,
						fmt.Sprint(ck.MaxAge), b2s(ck.Secure), b2s(ck.HttpOnly))
				}
				jar.SetCookiesAt(u, cs, t)
				jar2.SetCookiesAt(u2, cs, t)
				ops = append(ops, strings.Join(rec, "\x1f"))
			} else {
				var got []string
				for _, c := range jar.CookiesAt(u, t) {
					got = append(got, fmt.Sprintf("%s=%s q=%v", c.Name, c.Value, c.Quoted))
				}
				ops = append(ops, strings.Join([]string{"G", raw, fmt.Sprint(now)}, "\x1f"))
				out = append(out, strings.Join(got, "\n"))
				got = nil
				for _, c := range jar2.CookiesAt(u2, t) {
					got = append(got, fmt.Sprintf("%s=%s q=%v", c.Name, c.Value, c.Quoted))
				}
				out2 = append(out2, strings.Join(got, "\n"))
			}
		}
		g.add("jar", []string{b2s(psl), strings.Join(ops, "\x1e")}, out)
		if bracketed {
			g.alt(out2)
		}
	}
}

func (g *gen) pick64(xs []int64) int64 { return xs[g.r.IntN(len(xs))] }
