// Command cookiejar is std/cookiejar's reference program (decision 0764
// item 7, task #1367): each `ID KIND HEX` line in, net/http/cookiejar's
// answer out as `ID ANSWER`, the answer the hex of its text. One kind, j:
// the input is lines, the set URL's scheme, host, port ("" for none) and
// path, then the query URL's four, then one line per cookie
// `name|value|domain|path|secure|maxage|expires` (secure "1"; expires "-",
// "past" for 2000-01-01 or "future" for 2100-01-01). The jar is
// cookiejar.New over golang.org/x/net v0.62.0's publicsuffix.List, the
// list std/publicsuffix carries (same public_suffix_list.dat revision).
// The answer is "none", or the query's cookies as `name=value` joined by
// ",".
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

func at(f []string, i int) *url.URL {
	host := f[i+1]
	if f[i+2] != "" {
		host += ":" + f[i+2]
	}
	return &url.URL{Scheme: f[i], Host: host, Path: f[i+3]}
}

func answer(kind, in string) (string, bool) {
	if kind != "j" {
		return "", false
	}
	f := strings.Split(in, "\n")
	if len(f) < 8 {
		return "", false
	}
	j, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		return "", false
	}
	var cs []*http.Cookie
	for _, l := range f[8:] {
		if l == "" {
			continue
		}
		g := strings.Split(l, "|")
		if len(g) != 7 {
			return "", false
		}
		maxAge, err := strconv.Atoi(g[5])
		if err != nil {
			return "", false
		}
		c := &http.Cookie{Name: g[0], Value: g[1], Domain: g[2], Path: g[3], Secure: g[4] == "1", MaxAge: maxAge}
		switch g[6] {
		case "past":
			c.Expires = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
		case "future":
			c.Expires = time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
		}
		cs = append(cs, c)
	}
	j.SetCookies(at(f, 0), cs)
	var got []string
	for _, c := range j.Cookies(at(f, 4)) {
		got = append(got, c.Name+"="+c.Value)
	}
	if len(got) == 0 {
		return "none", true
	}
	return strings.Join(got, ","), true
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
			fmt.Fprintf(os.Stderr, "cookiejar: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
