// Command neturl is the reference program of the runtime's URL parser,
// std/native/llrt/neturl's url_parse (which std/http's request targets and
// std/x509's name checks use; decision 0764 item 7, task #1539, the port
// of internal/stdtest/httpurlfuzz_test.go). Each `ID KIND HEX` line in,
// `ID ANSWER` out, the answer the hex of its text. Kinds:
//
//   - lparse: url.Parse of the input cut at its first '#' (every caller
//     cuts the fragment first);
//   - lpreq: url.ParseRequestURI of the input; an empty input is http1's
//     own `err empty url`.
//
// The answer is `err TEXT` (a *url.Error's inner error) or
// `ok SCHEME|HOST|PATH|RAWQUERY`, the host and path with each byte that is
// not part of valid UTF-8 kept as its %XX escape (decision 0259).
//
// The corpus kinds (task #1644, scripts/urlgotests) take the input as a
// JSON array of strings and answer Go's exported API in full: parse and
// request (url.Parse and ParseRequestURI: the *url.Error's text or
// URL.String), resolve (base, ref), escape and unescape (`query` or
// `path`, text), query (url.ParseQuery then Values.Encode), hostport
// (Hostname|Port of the Host field), encode (k, v, k, v ... through
// Values.Add, then Values.Encode), and join (base, elements).
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode/utf8"
)

// textOf keeps each byte of an invalid UTF-8 sequence as its %XX escape.
func textOf(s string) string {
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

func answer(in string, viaRequest bool) string {
	if !viaRequest {
		if i := strings.IndexByte(in, '#'); i >= 0 {
			in = in[:i]
		}
	}
	if viaRequest && in == "" {
		return "err empty url"
	}
	var u *url.URL
	var err error
	if viaRequest {
		u, err = url.ParseRequestURI(in)
	} else {
		u, err = url.Parse(in)
	}
	if err != nil {
		if ue, ok := err.(*url.Error); ok {
			return "err " + ue.Err.Error()
		}
		return "err " + err.Error()
	}
	return "ok " + u.Scheme + "|" + textOf(u.Host) + "|" + textOf(u.Path) + "|" + u.RawQuery
}

// corpus answers the kinds scripts/urlgotests asks (task #1644).
func corpus(kind string, in []byte) (string, bool) {
	var f []string
	if err := json.Unmarshal(in, &f); err != nil {
		return "", false
	}
	parsed := func(u *url.URL, err error) string {
		if err != nil {
			return "err " + err.Error()
		}
		return "ok " + u.String()
	}
	switch kind {
	case "parse":
		u, err := url.Parse(f[0])
		return parsed(u, err), true
	case "request":
		u, err := url.ParseRequestURI(f[0])
		return parsed(u, err), true
	case "resolve":
		base, err := url.Parse(f[0])
		if err != nil {
			return "err " + err.Error(), true
		}
		rel, err := url.Parse(f[1])
		if err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + base.ResolveReference(rel).String(), true
	case "escape":
		if f[0] == "query" {
			return "ok " + url.QueryEscape(f[1]), true
		}
		return "ok " + url.PathEscape(f[1]), true
	case "unescape":
		var s string
		var err error
		if f[0] == "query" {
			s, err = url.QueryUnescape(f[1])
		} else {
			s, err = url.PathUnescape(f[1])
		}
		if err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + s, true
	case "query":
		v, err := url.ParseQuery(f[0])
		if err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + v.Encode(), true
	case "hostport":
		// the Host field itself, as TestURLHostnameAndPort builds it
		u := &url.URL{Host: f[0]}
		return "ok " + u.Hostname() + "|" + u.Port(), true
	case "string":
		return "ok " + urlFrom(f).String(), true
	case "redacted":
		return "ok " + urlFrom(f).Redacted(), true
	case "requ":
		return "ok " + urlFrom(f).RequestURI(), true
	case "encode":
		var v url.Values = url.Values{}
		for i := 0; i+1 < len(f); i += 2 {
			v.Add(f[i], f[i+1])
		}
		return "ok " + v.Encode(), true
	case "join":
		s, err := url.JoinPath(f[0], f[1:]...)
		if err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + s, true
	}
	return "", false
}

// urlFrom builds a URL from the field list scripts/urlgotests sends: the
// fields of url.URL its tables set, in a fixed order.
func urlFrom(f []string) *url.URL {
	u := &url.URL{
		Scheme:      f[0],
		Opaque:      f[1],
		Host:        f[6],
		Path:        f[7],
		RawPath:     f[8],
		RawQuery:    f[9],
		ForceQuery:  f[10] == "1",
		Fragment:    f[11],
		RawFragment: f[12],
		OmitHost:    f[13] == "1",
	}
	if f[3] == "1" {
		if f[4] == "1" {
			u.User = url.UserPassword(f[2], f[5])
		} else {
			u.User = url.User(f[2])
		}
	}
	return u
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			fmt.Fprintf(os.Stderr, "neturl: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "neturl: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		var ans string
		if f[1] == "lparse" || f[1] == "lpreq" {
			ans = answer(string(b), f[1] == "lpreq")
		} else if a, ok := corpus(f[1], b); ok {
			ans = a
		} else {
			fmt.Fprintf(os.Stderr, "neturl: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
}
