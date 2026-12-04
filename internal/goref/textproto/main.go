// Command textproto is std/textproto's reference program (decision 0764
// item 7, task xws-1380): each `ID KIND HEX` line in, Go 1.26.11's
// net/textproto answer out as `ID ANSWER`, the hex of its text. KIND is
//
//   - canon S: CanonicalMIMEHeaderKey;
//   - trim S: TrimString;
//   - mime B: Reader.ReadMIMEHeader as "ok" and, per key in sorted order,
//     a line "HEXKEY HEXVALUE..." (one HEXVALUE per value), or "err";
//   - dot B: ReadDotLines as "ok" and, per line, a line with its hex, or
//     "err".
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"sort"
	"strings"
)

func answer(kind, in string) (string, bool) {
	switch kind {
	case "canon":
		return hex.EncodeToString([]byte(textproto.CanonicalMIMEHeaderKey(in))), true
	case "trim":
		return hex.EncodeToString([]byte(textproto.TrimString(in))), true
	case "mime":
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(in)))
		h, err := r.ReadMIMEHeader()
		// Go reports io.EOF when the input ends after a field (the caller
		// treats it as the end of the block); std/textproto's read_header
		// documents Ok then, with header_truncated true. With no field at
		// all both are Eof.
		if err != nil && !(err == io.EOF && len(h) > 0) {
			return hex.EncodeToString([]byte("err")), true
		}
		var ks []string
		for k := range h {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		var b strings.Builder
		b.WriteString("ok")
		for _, k := range ks {
			b.WriteString("\n")
			b.WriteString(hex.EncodeToString([]byte(k)))
			for _, v := range h[k] {
				b.WriteString(" ")
				b.WriteString(hex.EncodeToString([]byte(v)))
			}
		}
		return hex.EncodeToString([]byte(b.String())), true
	case "dot":
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(in)))
		ls, err := r.ReadDotLines()
		if err != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		var b strings.Builder
		b.WriteString("ok")
		for _, l := range ls {
			b.WriteString("\n")
			b.WriteString(hex.EncodeToString([]byte(l)))
		}
		return hex.EncodeToString([]byte(b.String())), true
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
			fmt.Fprintf(os.Stderr, "textproto: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
