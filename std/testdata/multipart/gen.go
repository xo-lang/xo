//go:build ignore

// Writes Go's answers for the bodies of Go's mime/multipart tests
// (tables.go extracted from multipart_test.go and formdata_test.go, plus
// the bodies written inline in Go's tests) for std/multipart_test.xo
// (task #1340). Rows, tab separated, strings in hex:
//
//	parse NAME SEP BODY err MSG
//	parse NAME SEP BODY ok N PART...   PART = name,filename,headers,data
//	form NAME SEP BODY err MSG
//	form NAME SEP BODY ok VALUES FILES VALUES = key=v|v;... FILES = key,filename,data;...
//
// headers is "Key: first value" lines joined by "\n", keys sorted, as
// std/multipart_test.xo's header_text; data over 4096 bytes is crc=N/LEN
// (CRC-32 IEEE). A body holding "[longline]" is testMultipartBody's: the
// reader puts Go's 1 MiB longLine there.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode/utf8"
)

func x(s string) string { return hex.EncodeToString([]byte(s)) }

func text(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += n
	}
	return b.String()
}

func data(d []byte) string {
	if len(d) > 4096 {
		return fmt.Sprintf("crc=%d/%d", crc32.ChecksumIEEE(d), len(d))
	}
	return hex.EncodeToString(d)
}

// names: std/multipart's Part name and filename (internal/goref/multipart).
func names(p *multipart.Part) (string, string) {
	disp, params, err := mime.ParseMediaType(text(p.Header.Get("Content-Disposition")))
	if err != nil {
		return "", ""
	}
	name, file := "", ""
	if v := params["name"]; disp == "form-data" && utf8.ValidString(v) {
		name = v
	}
	if v := params["filename"]; v != "" && utf8.ValidString(v) {
		file = filepath.Base(v)
	}
	return name, file
}

func parse(sep, body string) string {
	r := multipart.NewReader(strings.NewReader(body), sep)
	var parts []string
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "err\t" + x(err.Error())
		}
		d, err := io.ReadAll(p)
		if err != nil {
			return "err\t" + x(err.Error())
		}
		var keys []string
		for k := range p.Header {
			keys = append(keys, text(k))
		}
		sort.Strings(keys)
		var hs []string
		for _, k := range keys {
			hs = append(hs, k+": "+text(p.Header[k][0]))
		}
		n, f := names(p)
		parts = append(parts, x(n)+","+x(f)+","+x(strings.Join(hs, "\n"))+","+data(d))
	}
	return fmt.Sprintf("ok\t%d", len(parts)) + strings.Join(append([]string{""}, parts...), "\t")
}

func form(sep, body string) string {
	f, err := multipart.NewReader(strings.NewReader(body), sep).ReadForm(32 << 20)
	if err != nil {
		return "err\t" + x(err.Error())
	}
	defer f.RemoveAll()
	var vs, fs []string
	var keys []string
	for k := range f.Value {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		var hv []string
		for _, v := range f.Value[k] {
			hv = append(hv, x(v))
		}
		vs = append(vs, x(k)+"="+strings.Join(hv, "|"))
	}
	keys = keys[:0]
	for k := range f.File {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, fh := range f.File[k] {
			r, err := fh.Open()
			if err != nil {
				panic(err)
			}
			d, _ := io.ReadAll(r)
			r.Close()
			fs = append(fs, x(k)+","+x(fh.Filename)+","+data(d))
		}
	}
	dash := func(l []string) string {
		if len(l) == 0 {
			return "-"
		}
		return strings.Join(l, ";")
	}
	return "ok\t" + dash(vs) + "\t" + dash(fs)
}

func crlf(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }

func main() {
	var b strings.Builder
	fmt.Fprintf(&b, "# Go's mime/multipart test bodies (%s multipart_test.go, formdata_test.go; BSD-3-Clause, Copyright The Go Authors) with Go's NextPart and ReadForm(32 MiB) answers\n", runtime.Version())
	row := func(kind, name, sep, body, res string) {
		shown := body
		if strings.Contains(body, longLine) {
			shown = strings.Replace(body, longLine, "[longline]", 1)
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", kind, x(name), x(sep), x(shown), res)
	}
	// TestParse, TestParseAllSizes: parseTests and the round trip
	for _, t := range append(parseTests, roundTripParseTest()) {
		row("parse", "TestParse "+t.name, t.sep, t.in, parse(t.sep, t.in))
	}
	// TestMultipart, TestMultipartOnlyNewlines
	for _, nl := range []string{"\r\n", "\n"} {
		body := testMultipartBody(nl)
		row("parse", "TestMultipart "+x(nl), "MyBoundary", body, parse("MyBoundary", body))
	}
	// TestVariousTextLineEndings
	for _, e := range []string{"Foo\nBar", "Foo\nBar\n", "Foo\r\nBar", "Foo\r\nBar\r\n", "Foo\rBar", "Foo\rBar\r", "\x00\x01\x02\x09\x0a\x0b\x0c\x0d\x0e\x0f\x10"} {
		body := "--BOUNDARY\r\nContent-Disposition: form-data; name=\"value\"\r\n\r\n" + e + "\r\n--BOUNDARY--\r\n"
		row("parse", "TestVariousTextLineEndings", "BOUNDARY", body, parse("BOUNDARY", body))
	}
	// TestMultipartTruncated
	for _, body := range []string{"\nThis is a multi-part message.  This line is ignored.\n--MyBoundary\nfoo-bar: baz\n\nOh no, premature EOF!\n", "\nThis is a multi-part message.  This line is ignored.\n--MyBoundary\nfoo-bar: baz\n\nOh no, premature EOF!\n--MyBoundary-"} {
		row("parse", "TestMultipartTruncated", "MyBoundary", crlf(body), parse("MyBoundary", crlf(body)))
	}
	// TestLineContinuation
	lc := "\n--Apple-Mail-2-292336769\nContent-Transfer-Encoding: 7bit\nContent-Type: text/plain;\n\tcharset=US-ASCII;\n\tdelsp=yes;\n\tformat=flowed\n\nI'm finding the same thing happening on my system (10.4.1).\n\n\n--Apple-Mail-2-292336769\nContent-Transfer-Encoding: quoted-printable\nContent-Type: text/html;\n\tcharset=ISO-8859-1\n\n<HTML><BODY>I'm finding the same thing =\nhappening on my system (10.4.1).=A0 But I built it with XCode =\n2.0.</BODY></=\nHTML>=\n\r\n--Apple-Mail-2-292336769--\n"
	row("parse", "TestLineContinuation", "Apple-Mail-2-292336769", lc, parse("Apple-Mail-2-292336769", lc))
	// TestQuotedPrintableEncoding
	for _, cte := range []string{"quoted-printable", "Quoted-PRINTABLE"} {
		body := "--0016e68ee29c5d515f04cedf6733\r\nContent-Type: text/plain; charset=ISO-8859-1\r\nContent-Disposition: form-data; name=text\r\nContent-Transfer-Encoding: " + cte + "\r\n\r\nwords words words words words words words words words words words words wor=\r\nds words words words words words words words words words words words words =\r\nwords words words words words words words words words words words words wor=\r\nds words words words words words words words words words words words words =\r\nwords words words words words words words words words\r\n--0016e68ee29c5d515f04cedf6733\r\nContent-Type: text/plain; charset=ISO-8859-1\r\nContent-Disposition: form-data; name=submit\r\n\r\nSubmit\r\n--0016e68ee29c5d515f04cedf6733--"
		row("parse", "TestQuotedPrintableEncoding "+cte, "0016e68ee29c5d515f04cedf6733", body, parse("0016e68ee29c5d515f04cedf6733", body))
	}
	// TestNested: the outer body and its first part's inner body
	nested, err := os.ReadFile(filepath.Join(os.Args[1], "nested-mime"))
	if err != nil {
		panic(err)
	}
	row("parse", "TestNested outer", "e89a8ff1c1e83553e304be640612", string(nested), parse("e89a8ff1c1e83553e304be640612", string(nested)))
	p, err := multipart.NewReader(bytes.NewReader(nested), "e89a8ff1c1e83553e304be640612").NextPart()
	if err != nil {
		panic(err)
	}
	inner, _ := io.ReadAll(p)
	row("parse", "TestNested inner", "e89a8ff1c1e83553e004be640610", string(inner), parse("e89a8ff1c1e83553e004be640610", string(inner)))
	// TestNoBoundary
	row("parse", "TestNoBoundary", "", "", parse("", ""))
	// TestReadForm and its neighbours
	for _, m := range []struct{ name, body string }{
		{"TestReadForm", message},
		{"TestReadFormWithNamelessFile", messageWithFileWithoutName},
		{"TestReadFormWithFileName", messageWithFileName},
		{"TestReadFormWithTextContentType", messageWithTextContentType},
	} {
		row("form", m.name, boundary, crlf(m.body), form(boundary, crlf(m.body)))
	}
	if err := os.WriteFile(os.Args[2], []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
}
