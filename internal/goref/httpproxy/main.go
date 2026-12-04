// Command httpproxy is std/httpproxy's reference program (decision 0764
// item 7, task #1367): each `ID KIND HEX` line in, golang.org/x/net
// v0.62.0's http/httpproxy answer out as `ID ANSWER`, the answer the hex
// of its text. One kind, p: the input is eight lines, HTTPProxy,
// HTTPSProxy, NoProxy, "1" for CGI or "0", and the request URL's scheme,
// host, port ("" for none) and path. The answer is "nil" (connect
// directly), "err", or the proxy URL's text.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"

	"golang.org/x/net/http/httpproxy"
)

func answer(kind, in string) (string, bool) {
	if kind != "p" {
		return "", false
	}
	f := strings.Split(in, "\n")
	if len(f) != 8 {
		return "", false
	}
	host := f[5]
	if f[6] != "" {
		host += ":" + f[6]
	}
	u := &url.URL{Scheme: f[4], Host: host, Path: f[7]}
	cfg := &httpproxy.Config{HTTPProxy: f[0], HTTPSProxy: f[1], NoProxy: f[2], CGI: f[3] == "1"}
	p, err := cfg.ProxyFunc()(u)
	switch {
	case err != nil:
		return "err", true
	case p == nil:
		return "nil", true
	}
	return p.String(), true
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
			fmt.Fprintf(os.Stderr, "httpproxy: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
