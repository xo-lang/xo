// Command textproto is std/textproto's reference program (decision 0764
// item 7, task xws-1380): each `ID KIND HEX` line in, Go 1.26.11's
// net/textproto answer out as `ID ANSWER`, the hex of its text. KIND is
//
//   - canon S: CanonicalMIMEHeaderKey;
//   - trim S: TrimString;
//   - mime B: Reader.ReadMIMEHeader as "ok" and, per key in sorted order,
//     a line "HEXKEY HEXVALUE..." (one HEXVALUE per value), or "err";
//   - dot B: ReadDotLines as "ok" and, per line, a line with its hex, or
//     "err";
//   - line B, cont B: ReadLine and ReadContinuedLine, "ok HEX" or "err";
//   - code B, resp B: ReadCodeLine and ReadResponse with the first line's
//     expected code (decimal), "ok CODE HEX" or "err";
//   - dotb B: ReadDotBytes, "ok HEX" or "err";
//   - dotenc B: a DotWriter given B then closed, "enc HEX";
//   - hops T: a MIMEHeader through lines "a:K:V" (Add), "s:K:V" (Set),
//     "d:K" (Del), "g:K" (Get and Values), K and V hex; "ok" then per op
//     "get HEXKEY HEXVALUE HEXVALUE..." ("none" when absent) and
//     "all HEXKEY=HEX,HEX;..." sorted, or "err".
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"sort"
	"strconv"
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
	case "line", "cont":
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(in)))
		var (
			v   string
			err error
		)
		if kind == "line" {
			v, err = r.ReadLine()
		} else {
			v, err = r.ReadContinuedLine()
		}
		if err != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		return hex.EncodeToString([]byte("ok " + hex.EncodeToString([]byte(v)))), true
	case "resperr":
		f := strings.SplitN(in, "\n", 2)
		if len(f) != 2 {
			return "", false
		}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			return "", false
		}
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(f[1])))
		_, _, rerr := r.ReadResponse(n)
		if rerr != nil {
			return hex.EncodeToString([]byte(rerr.Error())), true
		}
		return hex.EncodeToString([]byte("ok")), true
	case "code", "resp":
		f := strings.SplitN(in, "\n", 2)
		if len(f) != 2 {
			return "", false
		}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			return "", false
		}
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(f[1])))
		var (
			c    int
			m    string
			rerr error
		)
		if kind == "code" {
			c, m, rerr = r.ReadCodeLine(n)
		} else {
			c, m, rerr = r.ReadResponse(n)
		}
		if rerr != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		return hex.EncodeToString([]byte(fmt.Sprintf("ok %d %s", c, hex.EncodeToString([]byte(m))))), true
	case "dotb":
		r := textproto.NewReader(bufio.NewReader(strings.NewReader(in)))
		b, err := r.ReadDotBytes()
		if err != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		return hex.EncodeToString([]byte("ok " + hex.EncodeToString(b))), true
	case "dotenc":
		var buf bytes.Buffer
		bw := bufio.NewWriter(&buf)
		dw := textproto.NewWriter(bw).DotWriter()
		dw.Write([]byte(in))
		dw.Close()
		bw.Flush()
		return hex.EncodeToString([]byte("enc " + hex.EncodeToString(buf.Bytes()))), true
	case "hops":
		h := textproto.MIMEHeader{}
		var out []string
		for _, op := range strings.Split(in, "\n") {
			if op == "" {
				continue
			}
			f := strings.SplitN(op, ":", 3)
			switch f[0] {
			case "a", "s":
				if len(f) != 3 {
					return "", false
				}
				k, err1 := hex.DecodeString(f[1])
				v, err2 := hex.DecodeString(f[2])
				if err1 != nil || err2 != nil {
					return "", false
				}
				if f[0] == "a" {
					h.Add(string(k), string(v))
				} else {
					h.Set(string(k), string(v))
				}
			case "d":
				k, err := hex.DecodeString(f[1])
				if err != nil {
					return "", false
				}
				h.Del(string(k))
			default:
				k, err := hex.DecodeString(f[1])
				if err != nil {
					return "", false
				}
				vs := h.Values(string(k))
				g := "none"
				// Get is "" both for no key and for key with an empty
				// value; Values tells them apart (std's get is None only
				// when there is no value)
				if len(vs) > 0 {
					g = hex.EncodeToString([]byte(h.Get(string(k))))
				}
				line := "get " + hex.EncodeToString(k) + " " + g
				for _, v := range vs {
					line += " " + hex.EncodeToString([]byte(v))
				}
				out = append(out, line)
			}
		}
		ks := make([]string, 0, len(h))
		for k := range h {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		var parts []string
		for _, k := range ks {
			var vs []string
			for _, v := range h[k] {
				vs = append(vs, hex.EncodeToString([]byte(v)))
			}
			parts = append(parts, hex.EncodeToString([]byte(k))+"="+strings.Join(vs, ","))
		}
		out = append(out, "all "+strings.Join(parts, ";"))
		return hex.EncodeToString([]byte(strings.Join(out, "\n"))), true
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
