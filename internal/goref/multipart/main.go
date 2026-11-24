// Command multipart is std/multipart's reference program (decision 0764
// stage F; was internal/stdtest/multipartfuzz_test.go, task #90): each
// `ID KIND HEX` line in, Go's mime/multipart answer out as `ID ANSWER`,
// the answer the hex of its text. The input is the boundary, a NUL, and
// the body; KIND is
//
//   - parse: Reader.NextPart with each part read whole, "parts N" then
//     each part as "part NAME FILE", its "h KEY: VALUE" lines (keys
//     sorted, the first value) and "data HEX"; or "error " and the error;
//   - form: Reader.ReadForm(32 MB), "v KEY VALUE" lines (keys sorted, each
//     value), then each file as a part tagged "f KEY"; or the error; or
//     "skip" for a body with a name or file name that is not UTF-8 (std/mime
//     leaves out a parameter value that is not UTF-8, which changes which
//     parts ReadForm keeps), which the property test does not send as a
//     form.
//
// Texts are as std's Str holds outside bytes: each byte of an invalid
// sequence U+FFFD (decision 0259); NAME, FILE, VALUE are quoted, FILE "-"
// when there is none.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// text: s with each byte of an invalid UTF-8 sequence as U+FFFD.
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

func quote(s string) string { return strconv.Quote(text(s)) }

func part(b *strings.Builder, tag, name, filename string, h map[string][]string, data []byte) {
	f := "-"
	if filename != "" {
		f = quote(filename)
	}
	fmt.Fprintf(b, "%s %s %s\n", tag, quote(name), f)
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, text(k))
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "h %s: %s\n", k, quote(h[k][0]))
	}
	fmt.Fprintf(b, "data %x\n", data)
}

// names: the part's form name and file name as std/multipart has them,
// Go's of the header as text, "" for a value that is not UTF-8; ok is
// false when that is not Go's.
func names(p *multipart.Part) (string, string, bool) {
	gname, gfile := p.FormName(), p.FileName()
	disp, params, err := mime.ParseMediaType(text(p.Header.Get("Content-Disposition")))
	if err != nil {
		return "", "", gname == "" && gfile == ""
	}
	name, file := "", ""
	if v := params["name"]; disp == "form-data" && utf8.ValidString(v) {
		name = v
	}
	if v := params["filename"]; v != "" && utf8.ValidString(v) {
		file = filepath.Base(v)
	}
	return name, file, name == text(gname) && file == text(gfile)
}

func parse(boundary string, body []byte) string {
	var b strings.Builder
	r := multipart.NewReader(bytes.NewReader(body), boundary)
	n := 0
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "error " + err.Error() + "\n"
		}
		data, err := io.ReadAll(p)
		if err != nil {
			return "error " + err.Error() + "\n"
		}
		name, file, _ := names(p)
		part(&b, "part", name, file, p.Header, data)
		n++
	}
	return fmt.Sprintf("parts %d\n", n) + b.String()
}

func form(boundary string, body []byte) string {
	scan := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		p, err := scan.NextPart()
		if err != nil {
			break
		}
		if _, _, ok := names(p); !ok {
			return "skip\n"
		}
	}
	f, err := multipart.NewReader(bytes.NewReader(body), boundary).ReadForm(32 << 20)
	if err != nil {
		return "error " + err.Error() + "\n"
	}
	defer f.RemoveAll()
	var b strings.Builder
	var keys []string
	for k := range f.Value {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return text(keys[i]) < text(keys[j]) })
	for _, k := range keys {
		for _, v := range f.Value[k] {
			fmt.Fprintf(&b, "v %s %s\n", quote(k), quote(v))
		}
	}
	keys = keys[:0]
	for k := range f.File {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return text(keys[i]) < text(keys[j]) })
	for _, k := range keys {
		for _, fh := range f.File[k] {
			rd, err := fh.Open()
			if err != nil {
				return "error open " + err.Error() + "\n"
			}
			data, _ := io.ReadAll(rd)
			rd.Close()
			part(&b, "f "+quote(k), k, fh.Filename, fh.Header, data)
		}
	}
	return b.String()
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
		i := bytes.IndexByte(in, 0)
		if err != nil || i < 0 || (f[1] != "parse" && f[1] != "form") {
			fmt.Fprintf(os.Stderr, "multipart: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		boundary, body := string(in[:i]), in[i+1:]
		a := parse(boundary, body)
		if f[1] == "form" {
			a = form(boundary, body)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
