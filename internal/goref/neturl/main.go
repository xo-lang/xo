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
package main

import (
	"bufio"
	"encoding/hex"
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

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 || (f[1] != "lparse" && f[1] != "lpreq") {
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
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(string(b), f[1] == "lpreq"))))
	}
}
