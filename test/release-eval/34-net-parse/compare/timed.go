package main

// Large inputs, timed: each NAME_s and NAME_l (10x the input) prints a
// digest main.xo's `time NAME` must print too.

import (
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"example.com/netparse/compare/cookiejar"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"golang.org/x/net/http/httpproxy"
	"golang.org/x/net/publicsuffix"
)

var timedNames = []string{"values_add", "query_parse", "query_unescape", "url_parse", "url_ref_dots",
	"addr_parse", "uuid_parse", "psl_lookup", "psl_long", "proxy_noproxy", "jar_cookies", "cron_rare"}

// size of NAME_s; NAME_l is 10x
var timedSize = map[string]int{"values_add": 20000, "query_parse": 1000, "query_unescape": 100000,
	"url_parse": 100000, "url_ref_dots": 10000, "addr_parse": 20000, "uuid_parse": 20000,
	"psl_lookup": 20000, "psl_long": 10000, "proxy_noproxy": 300, "jar_cookies": 300, "cron_rare": 20}

func digest(s string) string {
	if len(s) > 60 {
		return fmt.Sprintf("%d %s...%s", len(s), s[:30], s[len(s)-30:])
	}
	return fmt.Sprintf("%d %s", len(s), s)
}

func timed(name string) {
	switch name {
	case "list":
		for _, n := range timedNames {
			fmt.Println(n + "_s")
			fmt.Println(n + "_l")
		}
		return
	case "pairs":
		for _, n := range timedNames {
			fmt.Println(n + "_s:" + n + "_l")
		}
		return
	}
	base := name[:len(name)-2]
	n := timedSize[base]
	if strings.HasSuffix(name, "_l") {
		n *= 10
	}
	switch base {
	case "values_add":
		// distinct keys added, then each read back (0.55.0: linear)
		v := url.Values{}
		for i := 0; i < n; i++ {
			v.Add(fmt.Sprintf("k%d", i), fmt.Sprintf("v%d", i))
		}
		c := 0
		for i := 0; i < n; i += 7 {
			if v.Get(fmt.Sprintf("k%d", i)) != "" {
				c++
			}
		}
		fmt.Println(c, digest(v.Encode()))
	case "query_parse":
		// n distinct keys, n/10000 queries of up to 10000 pairs (the limit)
		var parts []string
		for i := 0; i < n; i++ {
			parts = append(parts, fmt.Sprintf("k%d=%%41%d", i, i))
		}
		total := 0
		for i := 0; i < len(parts); i += 10000 {
			j := min(i+10000, len(parts))
			v, err := url.ParseQuery(strings.Join(parts[i:j], "&"))
			if err != nil {
				fmt.Println("E", err)
				return
			}
			total += len(v)
		}
		fmt.Println(total)
	case "query_unescape":
		s := strings.Repeat("a%41+%e2%82%ac", n)
		v, err := url.QueryUnescape(s)
		if err != nil {
			fmt.Println("E", err)
			return
		}
		fmt.Println(digest(v))
	case "url_parse":
		s := "http://u:p@host:80/" + strings.Repeat("a%2Fb/", n) + "?" + strings.Repeat("q=1&", n) + "#f"
		u, err := url.Parse(s)
		if err != nil {
			fmt.Println("E", err)
			return
		}
		fmt.Println(digest(u.String()), len(u.Path))
	case "url_ref_dots":
		b, _ := url.Parse("http://h/" + strings.Repeat("d/", n))
		u, err := b.Parse(strings.Repeat("../", n/2) + strings.Repeat("./x/", n/2))
		if err != nil {
			fmt.Println("E", err)
			return
		}
		fmt.Println(digest(u.String()))
	case "addr_parse":
		c := 0
		for i := 0; i < n; i++ {
			a, err := netip.ParseAddr(fmt.Sprintf("2001:db8:%x::%x:%d.%d.%d.%d", i%65536, i/7%65536, i%256, i/3%256, i/5%256, i/11%256))
			if err == nil && a.IsPrivate() == false {
				c += len(a.String())
			}
		}
		fmt.Println(c)
	case "uuid_parse":
		c := 0
		for i := 0; i < n; i++ {
			u, err := uuid.Parse(fmt.Sprintf("%08x-%04x-4%03x-8%03x-%012x", i, i%65536, i%4096, i/3%4096, i*7919))
			if err == nil {
				c += int(u[15])
			}
		}
		fmt.Println(c)
	case "psl_lookup":
		tlds := []string{"com", "co.uk", "ck", "kawasaki.jp", "github.io", "zz", "s3.amazonaws.com"}
		c := 0
		for i := 0; i < n; i++ {
			s, _ := publicsuffix.PublicSuffix(fmt.Sprintf("a%d.b%d.%s", i, i%13, tlds[i%len(tlds)]))
			c += len(s)
		}
		fmt.Println(c)
	case "psl_long":
		d := strings.Repeat("a.", n) + "co.uk"
		e, err := publicsuffix.EffectiveTLDPlusOne(d)
		s, _ := publicsuffix.PublicSuffix(d)
		if err != nil {
			fmt.Println("E", err)
			return
		}
		fmt.Println(e, s)
	case "proxy_noproxy":
		var toks []string
		for i := 0; i < n; i++ {
			toks = append(toks, fmt.Sprintf(".d%d.example", i), fmt.Sprintf("10.%d.%d.0/24", i/256%256, i%256))
		}
		f := (&httpproxy.Config{HTTPProxy: "http://p:3128", NoProxy: strings.Join(toks, ",")}).ProxyFunc()
		c := 0
		for i := 0; i < 1000; i++ {
			u, _ := url.Parse(fmt.Sprintf("http://x.d%d.example/", i*7%(2*n)))
			if p, _ := f(u); p == nil {
				c++
			}
		}
		fmt.Println(c)
	case "jar_cookies":
		jar, _ := cookiejar.New(nil)
		now := time.UnixMilli(jarBase)
		u, _ := url.Parse("http://www.example.com/a/b")
		for i := 0; i < n; i++ {
			jar.SetCookiesAt(u, []*http.Cookie{{Name: fmt.Sprintf("c%d", i), Value: "v", Path: []string{"/", "/a", "/a/b"}[i%3]}}, now)
		}
		c := 0
		for i := 0; i < 100; i++ {
			c += len(jar.CookiesAt(u, now.Add(time.Duration(i)*time.Second)))
		}
		fmt.Println(c)
	case "cron_rare":
		// Feb 29 on a Monday, and Feb 30 (never: 5 years of searching)
		c := 0
		t := time.Unix(1_700_000_000, 0).UTC()
		for _, spec := range []string{"0 0 29 2 1", "0 0 30 2 *"} {
			s, _ := cron.ParseStandard(spec)
			for i := 0; i < n; i++ {
				nx := s.Next(t.Add(time.Duration(i) * time.Hour))
				if !nx.IsZero() {
					c += int(nx.Unix() % 1000)
				}
			}
		}
		fmt.Println(c)
	default:
		panic(name)
	}
}
