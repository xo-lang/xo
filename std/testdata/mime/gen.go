//go:build ignore

// Writes Go's answers for its own mime test tables (tables.go, extracted
// from Go's encodedword_test.go and mediatype_test.go) as hex rows for
// std/mime_test.xo (task #1340). Each Go test's own expectation is checked
// first, so a row is both Go's table and Go's behavior.
package main

import (
	"encoding/hex"
	"fmt"
	"mime"
	"os"
	"runtime"
	"sort"
	"strings"
)

func x(s string) string { return hex.EncodeToString([]byte(s)) }

func enc(e mime.WordEncoder) string {
	if e == mime.BEncoding {
		return "B"
	}
	return "Q"
}

func params(p map[string]string) string {
	var ks []string
	for k := range p {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var out []string
	for _, k := range ks {
		out = append(out, x(k)+"="+x(p[k]))
	}
	if len(out) == 0 {
		return "-"
	}
	return strings.Join(out, ",")
}

func errText(err error) string {
	if err == nil {
		return "-"
	}
	return x(err.Error())
}

func main() {
	var b strings.Builder
	fmt.Fprintf(&b, "# Go's mime test tables (%s encodedword_test.go, mediatype_test.go; BSD-3-Clause, Copyright The Go Authors)\n", runtime.Version())
	fmt.Fprintf(&b, "# with Go's answers; strings in hex, - for none. Rows: enc E CHARSET SRC OUT | len E SRC OUT | word SRC OUT ERR | header SRC OUT ERR | parse IN TYPE PARAMS ERR | bad IN TYPE ERR | format TYPE PARAMS OUT\n")
	for _, t := range encodeTests {
		got := t.enc.Encode(t.charset, t.src)
		if got != t.exp {
			panic("encode " + t.src)
		}
		fmt.Fprintf(&b, "enc\t%s\t%s\t%s\t%s\n", enc(t.enc), t.charset, x(t.src), x(got))
	}
	for _, t := range lengthTests {
		fmt.Fprintf(&b, "len\t%s\t%s\t%s\n", enc(t.enc), x(t.src), x(t.enc.Encode("utf-8", t.src)))
	}
	for _, t := range decodeWordTests {
		got, err := new(mime.WordDecoder).Decode(t.src)
		if (err != nil) != t.hasErr || (err == nil && got != t.exp) {
			panic("word " + t.src)
		}
		fmt.Fprintf(&b, "word\t%s\t%s\t%s\n", x(t.src), x(got), errText(err))
	}
	for _, t := range decodeHeaderTests {
		got, err := new(mime.WordDecoder).DecodeHeader(t.src)
		if err != nil || got != t.exp {
			panic("header " + t.src)
		}
		fmt.Fprintf(&b, "header\t%s\t%s\t%s\n", x(t.src), x(got), errText(err))
	}
	for _, t := range parseMediaTypeTests {
		mt, p, err := mime.ParseMediaType(t.in)
		if (err == nil) != (t.t != "") || (err == nil && mt != t.t) {
			panic("parse " + t.in)
		}
		fmt.Fprintf(&b, "parse\t%s\t%s\t%s\t%s\n", x(t.in), x(mt), params(p), errText(err))
	}
	for _, t := range badMediaTypeTests {
		mt, _, err := mime.ParseMediaType(t.in)
		if err == nil || err.Error() != t.err {
			panic("bad " + t.in)
		}
		fmt.Fprintf(&b, "bad\t%s\t%s\t%s\n", x(t.in), x(mt), errText(err))
	}
	for _, t := range formatTests {
		got := mime.FormatMediaType(t.typ, t.params)
		if got != t.want {
			panic("format " + t.typ)
		}
		fmt.Fprintf(&b, "format\t%s\t%s\t%s\n", x(t.typ), params(t.params), x(got))
	}
	if err := os.WriteFile(os.Args[1], []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
}
