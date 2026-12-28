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
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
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

// names: the part's form name and file name as std/multipart (and Go
// 1.26.12's mime/multipart via internal/mediatype.Parse/ParseParams) has
// them, "" for a value that is not UTF-8; ok is false when that differs
// from the host Go's Part.FormName/FileName (so form() skips under Go
// 1.26.11 when RFC 2231 continuations or duplicate unknown params differ).
func names(p *multipart.Part) (string, string, bool) {
	gname, gfile := p.FormName(), p.FileName()
	name, file := parseContentDisposition(text(p.Header.Get("Content-Disposition")))
	if !utf8.ValidString(name) {
		name = ""
	}
	if file != "" && utf8.ValidString(file) {
		file = filepath.Base(file)
	} else {
		file = ""
	}
	return name, file, name == text(gname) && file == text(gfile)
}

// parseContentDisposition mirrors Go 1.26.12's mime/multipart
// Part.parseContentDisposition (internal/mediatype.Parse + ParseParams:
// strict token/value syntax, no RFC 2231 continuation join, unknown
// parameters validated and ignored, filename* decoded for US-ASCII/UTF-8
// and overriding plain filename).
func parseContentDisposition(v string) (string, string) {
	base, rest, hasSemi := strings.Cut(v, ";")
	mt := strings.TrimSpace(strings.ToLower(base))
	if !validMediaTypeDisposition(mt) {
		return "", ""
	}
	if !hasSemi {
		return "", ""
	}
	rest = ";" + rest
	type mpParam struct {
		name     string
		allowExt bool
		isSet    bool
		val      string
		extSet   bool
		extVal   string
	}
	ps := []mpParam{
		{name: "name", allowExt: false},
		{name: "filename", allowExt: true},
	}
	for len(rest) > 0 {
		trimmed := strings.TrimLeftFunc(rest, unicode.IsSpace)
		if trimmed == "" {
			break
		}
		rawKey, val, next := consumeMediaParam(trimmed)
		if rawKey == "" {
			if strings.TrimSpace(next) == ";" {
				break
			}
			return "", ""
		}
		rest = next
		isExt := strings.HasSuffix(rawKey, "*")
		key := rawKey
		if isExt {
			key = rawKey[:len(rawKey)-1]
		}
		for i := range ps {
			if ps[i].name != key {
				continue
			}
			if isExt {
				if !ps[i].allowExt {
					break
				}
				if ps[i].extSet && ps[i].extVal != val {
					return "", ""
				}
				ps[i].extVal = val
				ps[i].extSet = true
				break
			}
			if ps[i].isSet && ps[i].val != val {
				return "", ""
			}
			ps[i].val = val
			ps[i].isSet = true
			break
		}
	}
	for i := range ps {
		if ps[i].extSet {
			if dec, ok := decodeExtValue(ps[i].extVal); ok {
				ps[i].val = dec
				ps[i].isSet = true
			}
		}
	}
	name := ""
	if mt == "form-data" {
		name = ps[0].val
	}
	return name, ps[1].val
}

func isTSpecial(r rune) bool {
	return strings.ContainsRune(`()<>@,;:\"/[]?=`, r)
}

func isTokenChar(r rune) bool {
	return r > 0x20 && r < 0x7f && !isTSpecial(r)
}

func isNotTokenChar(r rune) bool {
	return !isTokenChar(r)
}

func consumeToken(v string) (string, string) {
	notPos := strings.IndexFunc(v, isNotTokenChar)
	if notPos == -1 {
		return v, ""
	}
	if notPos == 0 {
		return "", v
	}
	return v[:notPos], v[notPos:]
}

func validMediaTypeDisposition(v string) bool {
	t, rest := consumeToken(v)
	if t == "" {
		return false
	}
	if rest == "" {
		return true
	}
	if !strings.HasPrefix(rest, "/") {
		return false
	}
	rest = rest[1:]
	sub, rest := consumeToken(rest)
	return sub != "" && rest == ""
}

func consumeValue(v string) (string, string) {
	if v == "" {
		return "", ""
	}
	if v[0] != '"' {
		return consumeToken(v)
	}
	var buf strings.Builder
	for i := 1; i < len(v); i++ {
		r := v[i]
		if r == '"' {
			return buf.String(), v[i+1:]
		}
		if r == '\\' && i+1 < len(v) && isTSpecial(rune(v[i+1])) {
			buf.WriteByte(v[i+1])
			i++
			continue
		}
		if r == '\r' || r == '\n' {
			return "", v
		}
		buf.WriteByte(r)
	}
	return "", v
}

func consumeMediaParam(v string) (string, string, string) {
	rest := strings.TrimLeftFunc(v, unicode.IsSpace)
	if !strings.HasPrefix(rest, ";") {
		return "", "", v
	}
	rest = strings.TrimLeftFunc(rest[1:], unicode.IsSpace)
	param, rest := consumeToken(rest)
	param = strings.ToLower(param)
	if param == "" {
		return "", "", v
	}
	rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
	if !strings.HasPrefix(rest, "=") {
		return "", "", v
	}
	rest = strings.TrimLeftFunc(rest[1:], unicode.IsSpace)
	val, rest2 := consumeValue(rest)
	if val == "" && rest2 == rest {
		return "", "", v
	}
	return param, val, rest2
}

func decodeExtValue(v string) (string, bool) {
	charset, rest, ok := strings.Cut(v, "'")
	if !ok {
		return "", false
	}
	_, enc, ok := strings.Cut(rest, "'")
	if !ok {
		return "", false
	}
	cs := strings.ToLower(charset)
	if cs != "us-ascii" && cs != "utf-8" {
		return "", false
	}
	var out []byte
	for i := 0; i < len(enc); i++ {
		if enc[i] != '%' {
			out = append(out, enc[i])
			continue
		}
		if i+2 >= len(enc) {
			return "", false
		}
		b, err := hex.DecodeString(enc[i+1 : i+3])
		if err != nil {
			return "", false
		}
		out = append(out, b[0])
		i += 2
	}
	if !utf8.Valid(out) {
		return "", false
	}
	return string(out), true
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
