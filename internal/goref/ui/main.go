// Command ui is std/ui's reference program (decision 0764 stage F; was
// internal/stdtest/uifuzz_test.go, task #377): each `ID KIND HEX` line
// in, Go's answer out as `ID ANSWER`, the answer the hex of its text.
// KIND is
//
//   - render: the input a view as space separated tokens, `T xHEX` a
//     text, `E xTAG N (xNAME xVALUE)*N K KID*K` an element (each string
//     hex after an `x`); the answer the HTML: html.EscapeString of every
//     text and value, a URL attribute (href, src, action, formaction)
//     kept or replaced by about:invalid#xo-unsafe by std/ui's rule, void
//     elements with no close tag. The rule is also checked against a
//     model of how a browser reads a URL's scheme (the WHATWG URL parser:
//     leading and trailing C0 controls and spaces stripped, tabs and
//     newlines removed, a scheme an ASCII letter then letters, digits,
//     '+', '-', '.' up to ':'): a value the rule keeps whose scheme is
//     not http, https, mailto or tel answers "unsafe" and the value;
//   - sync: the input `CLIENTS (C OP ARG)*` (ops: 0 send ARG, 1 sync, 2
//     sync with the reply lost, 3 reload, 4 compact); the answer the
//     model the server ends with when every client drains at the end,
//     each Msg once in the order the server first took it, joined by
//     commas.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"strconv"
	"strings"
)

// urlKept is std/ui's rule (std/ui.xo safe_url): kept when there is no
// ':' or a '/', '?' or '#' comes before the first one, or the scheme
// before it, trimmed and lower cased, is http, https, mailto or tel.
func urlKept(v string) bool {
	t := strings.ToLower(strings.TrimSpace(v))
	i := strings.Index(t, ":")
	if i < 0 {
		return true
	}
	if j := strings.IndexAny(t, "/?#"); j >= 0 && j < i {
		return true
	}
	switch t[:i] {
	case "http", "https", "mailto", "tel":
		return true
	}
	return false
}

// browserScheme is the scheme a browser reads from an attribute's value,
// lower cased, "" for a relative URL.
func browserScheme(v string) string {
	s := strings.TrimFunc(v, func(r rune) bool { return r <= 0x20 })
	s = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, s)
	alpha := func(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
	if s == "" || !alpha(s[0]) {
		return ""
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ':':
			return strings.ToLower(s[:i])
		case alpha(c) || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.':
		default:
			return ""
		}
	}
	return ""
}

var void = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true,
	"img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

type toks struct {
	f   []string
	bad bool
}

func (t *toks) next() string {
	if len(t.f) == 0 {
		t.bad = true
		return ""
	}
	s := t.f[0]
	t.f = t.f[1:]
	return s
}

func (t *toks) str() string {
	s := t.next()
	b, err := hex.DecodeString(strings.TrimPrefix(s, "x"))
	if !strings.HasPrefix(s, "x") || err != nil {
		t.bad = true
	}
	return string(b)
}

func (t *toks) num() int {
	n, err := strconv.Atoi(t.next())
	if err != nil || n < 0 {
		t.bad = true
	}
	return n
}

// view renders the next view of t into b; "" or what makes it unsafe.
func view(t *toks, b *strings.Builder) string {
	switch t.next() {
	case "T":
		b.WriteString(html.EscapeString(t.str()))
		return ""
	case "E":
	default:
		t.bad = true
		return ""
	}
	tag := t.str()
	b.WriteString("<" + tag)
	for i, n := 0, t.num(); i < n && !t.bad; i++ {
		name, v := t.str(), t.str()
		out := v
		if name == "href" || name == "src" || name == "action" || name == "formaction" {
			if urlKept(v) {
				switch s := browserScheme(v); s {
				case "", "http", "https", "mailto", "tel":
				default:
					return fmt.Sprintf("unsafe %q kept, a browser reads scheme %q\n", v, s)
				}
			} else {
				out = "about:invalid#xo-unsafe"
			}
		}
		b.WriteString(" " + name + "=\"" + html.EscapeString(out) + "\"")
	}
	b.WriteString(">")
	var kids strings.Builder
	for i, n := 0, t.num(); i < n && !t.bad; i++ {
		if u := view(t, &kids); u != "" {
			return u
		}
	}
	if !void[tag] {
		b.WriteString(kids.String() + "</" + tag + ">")
	}
	return ""
}

func sync(f []string) (string, bool) {
	if len(f) < 1 || (len(f)-1)%3 != 0 {
		return "", false
	}
	clients, err := strconv.Atoi(f[0])
	if err != nil || clients < 1 {
		return "", false
	}
	type cl struct {
		sent []int64
		last int
	}
	cs := make([]cl, clients)
	var log []int64
	deliver := func(c int) {
		log = append(log, cs[c].sent[cs[c].last:]...)
		cs[c].last = len(cs[c].sent)
	}
	for i := 1; i < len(f); i += 3 {
		c, e1 := strconv.Atoi(f[i])
		op, e2 := strconv.Atoi(f[i+1])
		arg, e3 := strconv.ParseInt(f[i+2], 10, 64)
		if e1 != nil || e2 != nil || e3 != nil || c < 0 || c >= clients {
			return "", false
		}
		switch op {
		case 0:
			cs[c].sent = append(cs[c].sent, arg)
		case 1, 2:
			deliver(c)
		case 3:
			cs[c] = cl{}
		}
	}
	for c := range cs {
		deliver(c)
	}
	want := make([]string, len(log))
	for i, v := range log {
		want[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(want, ","), true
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
		in, err := hex.DecodeString(h)
		a, ok := "", err == nil
		switch {
		case !ok:
		case f[1] == "render":
			t := &toks{f: strings.Split(string(in), " ")}
			var b strings.Builder
			a = view(t, &b)
			if a == "" {
				a = b.String()
			}
			ok = !t.bad && len(t.f) == 0
		case f[1] == "sync":
			a, ok = sync(strings.Fields(string(in)))
		default:
			ok = false
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "ui: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
