// Command htmltok is std/htmltok's reference program (decision 0764 item
// 7, task #1392): each `ID KIND HEX` line in, golang.org/x/net v0.62.0's
// html Tokenizer answer out as `ID ANSWER`, the answer the hex of its
// token stream. One kind, tok: the input is three lines, the mode (0
// plain, 1 AllowCDATA, 2 to 6 the fragment contexts title, textarea,
// script, plaintext and style, as scripts/stdcorpus/htmltokoracle's), the
// maximum buffer (0 for none) and the source. One line per token: its
// type, data and attributes, then the raw text, and the error's text at
// the end (scripts/stdcorpus/htmltokoracle's render).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// modes: 0 plain, 1 AllowCDATA, 2 title, 3 textarea, 4 script, 5 plaintext,
// 6 style (a fragment context)
var ctx = []string{"", "", "title", "textarea", "script", "plaintext", "style"}

// q renders s with the escapes scripts/stdcorpus/htmltokoracle's q writes.
func q(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '"':
			b.WriteString(`\"`)
		case c == '$':
			b.WriteString(`\$`)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func render(in string, mode, maxBuf int) string {
	z := html.NewTokenizerFragment(strings.NewReader(in), ctx[mode])
	if mode == 1 {
		z.AllowCDATA(true)
	}
	if maxBuf > 0 {
		z.SetMaxBuf(maxBuf)
	}
	var b strings.Builder
	for {
		tt := z.Next()
		raw := string(z.Raw())
		if tt == html.ErrorToken {
			fmt.Fprintf(&b, "E %s\n", z.Err())
			break
		}
		t := z.Token()
		fmt.Fprintf(&b, "%s %s", tt, q(t.Data))
		for _, a := range t.Attr {
			fmt.Fprintf(&b, " [%s=%s]", q(a.Key), q(a.Val))
		}
		fmt.Fprintf(&b, " <%s>\n", q(raw))
	}
	return b.String()
}

func answer(kind, in string) (string, bool) {
	if kind != "tok" {
		return "", false
	}
	f := strings.SplitN(in, "\n", 3)
	if len(f) != 3 {
		return "", false
	}
	mode, err := strconv.Atoi(f[0])
	if err != nil || mode < 0 || mode >= len(ctx) {
		return "", false
	}
	maxBuf, err := strconv.Atoi(f[1])
	if err != nil || maxBuf < 0 {
		return "", false
	}
	return hex.EncodeToString([]byte(render(f[2], mode, maxBuf))), true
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
			fmt.Fprintf(os.Stderr, "htmltok: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
