// The oracle of TestHttpproxyFuzz (internal/stdtest/httpproxyfuzz_test.go,
// task #115): seeded proxy settings (HTTP_PROXY, HTTPS_PROXY, NO_PROXY,
// CGI) and request URLs, answered by golang.org/x/net/http/httpproxy
// v0.62.0's Config.ProxyFunc. Each case prints
//
//	== i
//	c HTTPPROXY<TAB>HTTPSPROXY<TAB>NOPROXY<TAB>CGI<TAB>URL   (hex fields)
//	w nil | p SCHEME|HOST|PORT|USER|PWSET PASSWORD | error | skip
//
// error is Go's CGI refusal, and decision 0685's answer for a setting that
// is set but unusable (std/httpproxy fails the request where Go connects
// directly or keeps a proxy it cannot dial): error unless NO_PROXY
// excludes the request, which Go answers with good settings in its place.
// skip marks a request URL net/url cannot parse and a proxy port that is
// not a number.
//
//	go run . SEED N
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/http/httpproxy"
	"stdcorpus/httpproxyoracle/hostile"
)

var hosts = []string{
	"example.com", "sub.example.com", "a.b.example.com", "EXAMPLE.com", "example.com.",
	"notexample.com", "example.org", "foo.example.org", "localhost", "LOCALHOST",
	"127.0.0.1", "127.1.2.3", "10.1.2.3", "10.255.0.1", "192.168.1.1", "192.168.2.1",
	"8.8.8.8", "[::1]", "[2001:db8::1]", "[2001:db8:1::5]", "[fe80::1]", "[::ffff:10.1.2.3]",
	"bücher.example", "xn--bcher-kva.example", "münchen.de", "x", "1.2.3", "host-1.internal",
}

var ports = []string{"", "", "", ":80", ":443", ":8080", ":1234", ":0", ":65535"}

var paths = []string{"", "/", "/a/b", "/?q=1", "/x#frag"}

var noProxyItems = []string{
	"example.com", ".example.com", "*.example.com", "example.com:8080", ".example.com:443",
	"EXAMPLE.COM", "sub.example.com", "example.org", "*.org", ".org", "org",
	"localhost", "127.0.0.1", "10.0.0.0/8", "10.1.2.3", "10.1.2.3:8080", "192.168.1.0/24",
	"192.168.1.1/24", "192.168.0.0/16:80", "::1", "[::1]", "[::1]:80", "2001:db8::/32",
	"2001:db8::1", "[2001:db8::1]:443", "fe80::/10", "*", " example.com ", "", ":80",
	"bücher.example", "xn--bcher-kva.example", "münchen.de", "1.2.3", "host-1.internal",
	"*.", ".", "[", "]", "a:b:c", "10.0.0.0/33", "example.com:", "[::ffff:10.1.2.3]",
	"8.8.8.8/32", "0.0.0.0/0", "::/0", "%", "x",
}

var proxies = []string{
	"", "", "proxy", "proxy:3128", "proxy.corp:8080", "http://proxy:8080", "https://proxy",
	"https://secure.proxy:443", "http://user:pw@proxy:1", "user@proxy", "user:@proxy:2",
	"http://u%40x:p%3Ay@proxy", "127.0.0.1:8080", "http://127.0.0.1", "[::1]:3128",
	"http://[2001:db8::1]:8080", "socks5://127.0.0.1:1080", "foo://host", "http://proxy/path",
	"http://proxy:8080/", "%zz", "http://pro xy", "proxy:port", "HTTP://PROXY:9", "localhost",
	"cache.corp.example.com:1234", "http://", "://x", "proxy:08080",
}

func pick(r *rand.Rand, xs []string) string { return xs[r.Intn(len(xs))] }

func mutate(r *rand.Rand, s string) string {
	if s == "" || r.Intn(6) != 0 {
		return s
	}
	// by rune: an Xo Str (an environment value) is UTF-8
	b := []rune(s)
	i := r.Intn(len(b))
	switch r.Intn(4) {
	case 0:
		return string(b[:i]) + string(b[i+1:])
	case 1:
		return string(b[:i]) + strings.ToUpper(string(b[i:i+1])) + string(b[i+1:])
	case 2:
		return string(b[:i]) + pick(r, []string{".", ":", "/", "[", "]", "*", " ", ",", "0"}) + string(b[i:])
	default:
		return s + string(b[i:])
	}
}

func noProxy(r *rand.Rand) string {
	n := r.Intn(5)
	var items []string
	for i := 0; i < n; i++ {
		items = append(items, mutate(r, pick(r, noProxyItems)))
	}
	if n == 4 {
		// a CIDR whose prefix length is a hostile digit run (task #352),
		// chosen by the first item's length so the stream stays as it was
		ds := hostile.Digits()
		items = append(items, "10.0.0.0/"+ds[len(items[0])%len(ds)])
	}
	return strings.Join(items, pick(r, []string{",", ",", ", ", " ,"}))
}

func reqURL(r *rand.Rand) string {
	scheme := "http"
	if r.Intn(2) == 0 {
		scheme = "https"
	}
	h, p := pick(r, hosts), pick(r, ports)
	if len(h)%7 == 3 {
		// a port that is a hostile digit run (task #352): past 65535 and
		// past Int, chosen by the host's length
		ds := hostile.Digits()
		p = ":" + strings.TrimPrefix(ds[len(h)%len(ds)], "+")
	}
	return scheme + "://" + h + p + pick(r, paths)
}

func hx(s string) string { return hex.EncodeToString([]byte(s)) }

// unusable: a setting that is set (not blank) but that std/httpproxy cannot
// use (decision 0685): it parses as an http or https URL with a host
// neither by itself nor with "http://" before it (Go's parseProxy, which
// does not retry a value holding "://").
func unusable(v string) bool {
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

func answer(c httpproxy.Config, raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "skip"
	}
	setting := c.HTTPProxy
	if u.Scheme == "https" {
		setting = c.HTTPSProxy
	}
	if (u.Scheme == "http" || u.Scheme == "https") && unusable(setting) {
		// decision 0685: std/httpproxy refuses an http request under CGI
		// with HTTP_PROXY set, and fails any other request this setting
		// would carry; NO_PROXY's verdict is Go's with good settings
		if u.Scheme == "http" && c.CGI {
			return "error"
		}
		good := httpproxy.Config{HTTPProxy: "http://good.invalid", HTTPSProxy: "http://good.invalid", NoProxy: c.NoProxy}
		if p, err := good.ProxyFunc()(u); err == nil && p == nil {
			return "nil"
		}
		return "error"
	}
	p, err := c.ProxyFunc()(u)
	if err != nil {
		return "error"
	}
	if p == nil {
		return "nil"
	}
	port := p.Port()
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil {
			return "skip"
		}
		port = strconv.Itoa(n)
	}
	user, pw, pwset := "", "", "0"
	if p.User != nil {
		user = p.User.Username()
		if q, ok := p.User.Password(); ok {
			pw, pwset = q, "1"
		}
	}
	return "p " + hx(p.Scheme) + "|" + hx(strings.ToLower(p.Hostname())) + "|" + port + "|" + hx(user) + "|" + pwset + hx(pw)
}

func main() {
	seed, _ := strconv.ParseInt(os.Args[1], 10, 64)
	n, _ := strconv.Atoi(os.Args[2])
	r := rand.New(rand.NewSource(seed))
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for i := 0; i < n; i++ {
		c := httpproxy.Config{
			HTTPProxy:  mutate(r, pick(r, proxies)),
			HTTPSProxy: mutate(r, pick(r, proxies)),
			NoProxy:    noProxy(r),
			CGI:        r.Intn(10) == 0,
		}
		raw := reqURL(r)
		cgi := "0"
		if c.CGI {
			cgi = "1"
		}
		fmt.Fprintf(w, "== %d\nc %s\t%s\t%s\t%s\t%s\nw %s\n", i, hx(c.HTTPProxy), hx(c.HTTPSProxy), hx(c.NoProxy), cgi, hx(raw), answer(c, raw))
	}
}
