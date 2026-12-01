// Command go is the Go side of std/httpproxy's gotests evidence (decision 0720,
// task #403): main CASES prints, for each case line `KIND<TAB>B64...`, the
// base64 of package httpproxy's result as text;
// std/evidence/httpproxy/gotests/main.xo prints std/httpproxy's the same way. See
// scripts/stdproven/gotests.go.
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"golang.org/x/net/http/httpproxy"
	"net/url"
	"os"
	"strings"
)

const noProxy = "foobar.com, .barbaz.net, *.wildcard.io, 192.168.1.1, 192.168.1.2:81, 192.168.1.3:80, 10.0.0.0/30, 2001:db8::52:0:1, [2001:db8::52:0:2]:443, [2001:db8::52:0:3]:80, 2002:db8:a::45/64"

func useProxy(no, host string) string {
	cfg := &httpproxy.Config{HTTPProxy: "http://proxy.example.org", HTTPSProxy: "https://proxy.example.org", NoProxy: no}
	u, err := url.Parse("https://" + host + ":80")
	if err != nil {
		return "bad url"
	}
	p, err := cfg.ProxyFunc()(u)
	if err != nil {
		return "error"
	}
	return fmt.Sprint(p != nil)
}

// forURL is the proxy for a request URL under a Config given as JSON (Go's
// TestProxyForURL), "" to connect directly. Decision 0685 is modeled: a
// setting that is set but std/httpproxy cannot use (socks5://, a value
// that does not parse, no host) is an error naming it unless NO_PROXY
// excludes the request, and an http request under CGI with HTTPProxy set
// is Go's CGI refusal (std/httpproxy refuses before NO_PROXY, as Go does
// for a usable setting).
func forURL(cfgJSON, req string) string {
	var cfg httpproxy.Config
	if err := json.Unmarshal([]byte(cfgJSON), &cfg); err != nil {
		return "bad cfg " + err.Error()
	}
	u, err := url.Parse(req)
	if err != nil {
		return "bad url"
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		// http.Url holds http and https URLs only; ProxyFunc gives nil
		return "not http"
	}
	setting, name := cfg.HTTPProxy, "HTTP_PROXY"
	if u.Scheme == "https" {
		setting, name = cfg.HTTPSProxy, "HTTPS_PROXY"
	}
	if u.Scheme == "http" && cfg.CGI && strings.TrimSpace(setting) != "" {
		return "err refusing to use HTTP_PROXY value in CGI environment; see golang.org/s/cgihttpproxy"
	}
	if unusable(setting) {
		good := httpproxy.Config{HTTPProxy: "http://good.invalid", HTTPSProxy: "http://good.invalid", NoProxy: cfg.NoProxy}
		if gp, gerr := good.ProxyFunc()(u); gerr == nil && gp == nil {
			return ""
		}
		return "err " + name + " is set but is not an http or https proxy URL"
	}
	p, err := cfg.ProxyFunc()(u)
	if err != nil {
		return "err " + err.Error()
	}
	if p == nil {
		return ""
	}
	if p.Path == "" {
		// http.Url's path is "/" for a URL with none
		p.Path = "/"
	}
	return p.String()
}

// unusable: a setting std/httpproxy cannot use (decision 0685): set (not
// blank) but not an http or https URL with a host, by itself or with
// "http://" before it (Go's parseProxy, which does not retry a value
// holding "://").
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

func run(kind string, in []string) string {
	switch kind {
	case "use":
		return useProxy(noProxy, in[0])
	case "useall":
		return useProxy("*", in[0])
	case "forurl":
		return forURL(in[0], in[1])
	}
	return "unknown kind " + kind
}

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		in := make([]string, 0, len(f)-1)
		for _, s := range f[1:] {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			in = append(in, string(b))
		}
		fmt.Fprintln(w, base64.StdEncoding.EncodeToString([]byte(run(f[0], in))))
	}
}
