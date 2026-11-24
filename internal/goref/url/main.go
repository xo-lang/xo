// Command url is std/url's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's net/url answer out as `ID ANSWER`,
// the answer the hex of its text (a text may hold any byte). Kinds:
//
//   - qesc, pesc: QueryEscape and PathEscape of the input;
//   - qun, pun: QueryUnescape and PathUnescape of the input, `ok TEXT`
//     or `err TEXT`, a decoded byte that is not UTF-8 kept as its %XX
//     escape (spec/std.md 20, decision 0259);
//   - query: ParseQuery's error as `err TEXT`, or `ok ENCODE` of its
//     Values under the same rule; `dup` when two keys Go keeps apart
//     become one text under it (the Xo side asks only for queries whose
//     keys hold no %);
//   - edits: lines `KIND KEYHEX VALUEHEX` (0 Add, 1 Set, 2 Del) applied
//     to an empty url.Values, then Encode;
//   - parse, preq: Parse and ParseRequestURI, `err TEXT` or `ok` and the
//     URL's String, Hostname, Port, RequestURI, Redacted, EscapedPath,
//     EscapedFragment and Query().Encode() joined by ` | `, the host and
//     userinfo under the same rule (std/url keeps the path's and
//     fragment's escaped text);
//   - resolve: lines base, ref: the base's URL.Parse of ref, `ok STRING`
//     or `err TEXT`;
//   - join: lines base, then the elements: JoinPath, `ok STRING` or
//     `err TEXT`.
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

// textOf is std/url's rule for decoded bytes: each byte of an invalid
// UTF-8 sequence as its %XX escape (upper case hex).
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

func unescaped(s string, err error) string {
	if err != nil {
		return "err " + err.Error()
	}
	return "ok " + textOf(s)
}

func query(s string) string {
	v, err := url.ParseQuery(s)
	if err != nil {
		return "err " + err.Error()
	}
	m := url.Values{}
	for k, xs := range v {
		tk := textOf(k)
		if _, dup := m[tk]; dup {
			return "dup"
		}
		for _, x := range xs {
			m[tk] = append(m[tk], textOf(x))
		}
	}
	return "ok " + m.Encode()
}

func edits(s string) (string, bool) {
	v := url.Values{}
	for _, line := range strings.Split(s, "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, " ")
		if len(f) != 3 {
			return "", false
		}
		k, err1 := hex.DecodeString(f[1])
		x, err2 := hex.DecodeString(f[2])
		if err1 != nil || err2 != nil {
			return "", false
		}
		switch f[0] {
		case "0":
			v.Add(string(k), string(x))
		case "1":
			v.Set(string(k), string(x))
		case "2":
			v.Del(string(k))
		default:
			return "", false
		}
	}
	return v.Encode(), true
}

// ruled is u under the rule for decoded bytes that are not UTF-8 (spec
// std 20.1): the host and the user's name and password hold each such
// byte as its %XX escape.
func ruled(u *url.URL) *url.URL {
	r := *u
	r.Host = textOf(u.Host)
	if u.User != nil {
		if p, ok := u.User.Password(); ok {
			r.User = url.UserPassword(textOf(u.User.Username()), textOf(p))
		} else {
			r.User = url.User(textOf(u.User.Username()))
		}
	}
	return &r
}

// ruledQuery is Query().Encode() with each key and value under the rule.
func ruledQuery(u *url.URL) string {
	v := url.Values{}
	for k, xs := range u.Query() {
		for _, x := range xs {
			v[textOf(k)] = append(v[textOf(k)], textOf(x))
		}
	}
	return v.Encode()
}

func parsed(u *url.URL, err error) string {
	if err != nil {
		return "err " + textOf(err.Error())
	}
	r := ruled(u)
	return "ok " + strings.Join([]string{
		r.String(), r.Hostname(), r.Port(), u.RequestURI(),
		r.Redacted(), u.EscapedPath(), u.EscapedFragment(), ruledQuery(u),
	}, " | ")
}

func resolve(in string) (string, bool) {
	f := strings.Split(in, "\n")
	if len(f) != 2 {
		return "", false
	}
	u, err := url.Parse(f[0])
	if err != nil {
		return "", false
	}
	ru, err := u.Parse(f[1])
	if err != nil {
		return "err " + textOf(err.Error()), true
	}
	return "ok " + ruled(ru).String(), true
}

func join(in string) string {
	f := strings.Split(in, "\n")
	if _, err := url.JoinPath(f[0], f[1:]...); err != nil {
		return "err " + textOf(err.Error())
	}
	u, _ := url.Parse(f[0])
	return "ok " + ruled(u.JoinPath(f[1:]...)).String()
}

func answer(kind string, in string) (string, bool) {
	switch kind {
	case "qesc":
		return url.QueryEscape(in), true
	case "pesc":
		return url.PathEscape(in), true
	case "qun":
		return unescaped(url.QueryUnescape(in)), true
	case "pun":
		return unescaped(url.PathUnescape(in)), true
	case "query":
		return query(in), true
	case "edits":
		return edits(in)
	case "parse":
		return parsed(url.Parse(in)), true
	case "preq":
		return parsed(url.ParseRequestURI(in)), true
	case "resolve":
		return resolve(in)
	case "join":
		return join(in), true
	}
	return "", false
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
			fmt.Fprintf(os.Stderr, "url: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
