// Command encref is the Go side of tests/33-encodings: the same result
// lines as ../main.xo, from the packages std ports (Go 1.26's
// encoding/base64, encoding/base32, encoding/csv, encoding/xml, mime,
// mime/multipart, mime/quotedprintable, net/mail, net/textproto,
// net/http's DetectContentType; pelletier/go-toml/v2 v2.4.3;
// fxamacker/cbor/v2 v2.9.0).
//
//	encref file CORPUS [FIRST LAST [TAGS]]
//
// Where the spec documents a difference, the Go result is adjusted here
// (each place names the spec section), or the line is written as
// `TAG ID S reason` (skipped, not compared).
package main

import (
	"bufio"
	"bytes"
	"encoding/base32"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"mime/quotedprintable"
	"net/http"
	"net/mail"
	"net/textproto"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type out struct {
	w    *bufio.Writer
	id   string
	tags []string
}

func (o *out) on(tag string) bool {
	for _, t := range o.tags {
		if t == "all" || t == tag || t == strings.Split(tag, ".")[0] {
			return true
		}
	}
	return false
}

// ok and bad write text as Xo's Str holds it: bytes that are not UTF-8
// become U+FFFD (spec std.md 0, decision 0259)
func (o *out) ok(tag, s string) {
	fmt.Fprintf(o.w, "%s %s O %s\n", tag, o.id, hex.EncodeToString([]byte(lossy(s))))
}

func (o *out) bad(tag, s string) {
	fmt.Fprintf(o.w, "%s %s E %s\n", tag, o.id, hex.EncodeToString([]byte(lossy(s))))
}

func (o *out) skip(tag, why string) {
	fmt.Fprintf(o.w, "%s %s S %s\n", tag, o.id, strings.ReplaceAll(why, " ", "_"))
}

func (o *out) res(tag string, s string, err error) {
	if err != nil {
		o.bad(tag, err.Error())
	} else {
		o.ok(tag, s)
	}
}

func q(s string) string { return fmt.Sprintf("%d:%s", len(s), s) }

func qb(b []byte) string { return fmt.Sprintf("%d:%s", len(b), hex.EncodeToString(b)) }

// lossy is Xo's Bytes.to_str_lossy: each byte of an invalid sequence
// U+FFFD (spec std.md 0, decision 0259)
func lossy(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return string([]rune(s))
}

// ---- base64 and base32 ----

func b64(o *out, in []byte) {
	s := lossy(string(in))
	names := []string{"std", "url", "rawstd", "rawurl"}
	encs := []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding}
	for i, e := range encs {
		tag := "B64." + names[i]
		if o.on(tag) {
			b, err := e.DecodeString(s)
			o.res(tag, hex.EncodeToString(b), err)
		}
		tag2 := tag + ".strict"
		if o.on(tag2) {
			b, err := e.Strict().DecodeString(s)
			o.res(tag2, hex.EncodeToString(b), err)
		}
	}
	if o.on("B64.custom") {
		c := base64.NewEncoding("ZYXWVUTSRQPONMLKJIHGFEDCBAzyxwvutsrqponmlkjihgfedcba9876543210._").WithPadding('@')
		b, err := c.DecodeString(s)
		o.res("B64.custom", hex.EncodeToString(b), err)
	}
	if o.on("B64.enc") {
		var t strings.Builder
		for _, e := range encs {
			t.WriteString(e.EncodeToString(in) + "\n")
		}
		o.ok("B64.enc", t.String())
	}
}

func b32(o *out, in []byte) {
	s := lossy(string(in))
	names := []string{"std", "hex", "rawstd", "rawhex"}
	encs := []*base32.Encoding{base32.StdEncoding, base32.HexEncoding, base32.StdEncoding.WithPadding(base32.NoPadding), base32.HexEncoding.WithPadding(base32.NoPadding)}
	for i, e := range encs {
		tag := "B32." + names[i]
		if o.on(tag) {
			b, err := e.DecodeString(s)
			o.res(tag, hex.EncodeToString(b), err)
		}
	}
	z := base32.NewEncoding("ybndrfg8ejkmcpqxot1uwisza345h769")
	if o.on("B32.custom") {
		b, err := z.WithPadding('@').DecodeString(s)
		o.res("B32.custom", hex.EncodeToString(b), err)
	}
	if o.on("B32.enc") {
		var t strings.Builder
		for _, e := range encs {
			t.WriteString(e.EncodeToString(in) + "\n")
		}
		t.WriteString(z.WithPadding(base32.NoPadding).EncodeToString(in))
		o.ok("B32.enc", t.String())
	}
}

// ---- csv ----

func records(rs [][]string) string {
	var t strings.Builder
	for _, r := range rs {
		t.WriteString("[")
		for _, f := range r {
			t.WriteString(" " + q(f))
		}
		t.WriteString(" ]\n")
	}
	return t.String()
}

type csvOpts struct {
	sep, comment rune
	fields       int
	lazy, trim   bool
}

var csvSets = []csvOpts{
	{',', 0, -1, false, false},
	{';', '#', -1, false, false},
	{',', 0, 0, true, false},
	{',', '#', -1, true, true},
	{'\t', 0, 3, false, false},
	{'é', 0, -1, false, true},
	{',', '#', 0, false, true},
	{'|', ';', 2, true, false},
}

// csvFormat is csv.Writer, but a record of one empty field is written
// `""` (spec std.md 16: "the only, empty field of a record is written
// `""`")
func csvFormat(rows [][]string, sep rune, crlf bool) string {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Comma = sep
	w.UseCRLF = crlf
	for _, r := range rows {
		if len(r) == 1 && r[0] == "" {
			w.Flush()
			if crlf {
				b.WriteString("\"\"\r\n")
			} else {
				b.WriteString("\"\"\n")
			}
			continue
		}
		if err := w.Write(r); err != nil {
			return "ERROR " + err.Error()
		}
	}
	w.Flush()
	return b.String()
}

func csvCase(o *out, in []byte) {
	text := lossy(string(in))
	for k, c := range csvSets {
		tag := fmt.Sprintf("CSV.%d", k)
		if !o.on(tag) {
			continue
		}
		r := csv.NewReader(strings.NewReader(text))
		r.Comma, r.Comment, r.FieldsPerRecord, r.LazyQuotes, r.TrimLeadingSpace = c.sep, c.comment, c.fields, c.lazy, c.trim
		rs, err := r.ReadAll()
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				o.bad(tag, fmt.Sprintf("%s | %d %d %d", pe.Error(), pe.StartLine, pe.Line, pe.Column))
			} else {
				o.bad(tag, err.Error())
			}
			continue
		}
		o.ok(tag, records(rs))
		o.ok(fmt.Sprintf("CSVF.%d", k), csvFormat(rs, c.sep, k%2 == 1))
	}
}

func csvWrite(o *out, in []byte) {
	text := lossy(string(in))
	var rows [][]string
	for _, r := range strings.Split(text, "\x1e") {
		rows = append(rows, strings.Split(r, "\x1f"))
	}
	for k, s := range []rune{',', ';', '\t', 'é'} {
		tag := fmt.Sprintf("CSVW.%d", k)
		if o.on(tag) {
			o.ok(tag, csvFormat(rows, s, k%2 == 1))
		}
	}
}

// csvReader is csv.NewReader over a file, Read until the end or the first
// error, with FieldPos and InputOffset; fields as Xo's Str (lossy, the
// 0.55.0 fix: "each byte of an invalid sequence is now U+FFFD, error
// columns stay Go's")
func csvReader(o *out, in []byte) {
	for _, k := range []int{0, 3} {
		tag := fmt.Sprintf("CSVR.%d", k)
		if !o.on(tag) {
			continue
		}
		c := csvSets[k]
		r := csv.NewReader(bytes.NewReader(in))
		r.Comma, r.Comment, r.FieldsPerRecord, r.LazyQuotes, r.TrimLeadingSpace = c.sep, c.comment, c.fields, c.lazy, c.trim
		var t strings.Builder
		var rows [][]string
		for {
			rec, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.WriteString("! " + err.Error() + "\n")
				break
			}
			var row []string
			t.WriteString("[")
			for i, f := range rec {
				l, col := r.FieldPos(i)
				t.WriteString(fmt.Sprintf(" %d.%d:%s", l, col, q(lossy(f))))
				row = append(row, lossy(f))
			}
			t.WriteString(fmt.Sprintf(" ] %d\n", r.InputOffset()))
			rows = append(rows, row)
		}
		o.ok(tag, t.String())
		o.ok(fmt.Sprintf("CSVRF.%d", k), csvFormat(rows, c.sep, false))
	}
}

// ---- mail ----

func addr(a *mail.Address) string { return q(a.Name) + " " + q(a.Address) + " " + q(a.String()) }

func mailCase(o *out, in []byte) {
	s := lossy(string(in))
	if o.on("MA.addr") {
		a, err := mail.ParseAddress(s)
		if err != nil {
			o.bad("MA.addr", err.Error())
		} else {
			o.ok("MA.addr", addr(a))
		}
	}
	if o.on("MA.list") {
		l, err := mail.ParseAddressList(s)
		if err != nil {
			o.bad("MA.list", err.Error())
		} else {
			var t strings.Builder
			for _, a := range l {
				t.WriteString(addr(a) + "\n")
			}
			o.ok("MA.list", t.String())
		}
	}
}

func mailDate(o *out, in []byte) {
	s := lossy(string(in))
	t, err := mail.ParseDate(s)
	if o.on("MD.time") {
		switch {
		case err != nil:
			o.bad("MD.time", err.Error())
		case t.Before(time.Unix(0, math.MinInt64)) || t.After(time.Unix(0, math.MaxInt64)):
			// spec std.md 25: "A date outside the years 1678 to 2262 is
			// `mail: date out of range`"
			o.skip("MD.time", "spec 25 date out of range")
		default:
			o.ok("MD.time", strconv.FormatInt(t.UnixNano(), 10))
		}
	}
	if o.on("MD.civil") {
		if err != nil {
			o.bad("MD.civil", err.Error())
		} else {
			_, off := t.Zone()
			o.ok("MD.civil", fmt.Sprintf("%d %d %d", t.Unix(), t.Nanosecond(), off))
		}
	}
}

func mailMsg(o *out, in []byte) {
	if !o.on("MM") {
		return
	}
	m, err := mail.ReadMessage(bytes.NewReader(in))
	if err != nil {
		o.bad("MM", err.Error())
		return
	}
	type kv struct{ k, v string }
	var hs []kv
	for k, vs := range m.Header {
		for _, v := range vs {
			hs = append(hs, kv{lossy(k), lossy(v)})
		}
	}
	sort.SliceStable(hs, func(i, j int) bool { return hs[i].k < hs[j].k })
	var t strings.Builder
	for _, p := range hs {
		t.WriteString(q(p.k) + " " + q(p.v) + "\n")
	}
	body, _ := io.ReadAll(m.Body)
	t.WriteString("body " + qb(body))
	o.ok("MM", t.String())
}

// ---- textproto ----

// tpErr is err's text; a reply's message is Xo's Str (lossy) before Go's
// %q quotes it (spec 77: "Text that is not UTF-8 becomes U+FFFD")
func tpErr(err error) string {
	var te *textproto.Error
	if errors.As(err, &te) {
		return fmt.Sprintf("%03d %q", te.Code, lossy(te.Msg))
	}
	return err.Error()
}

func tpReader(in []byte) *textproto.Reader {
	return textproto.NewReader(bufio.NewReader(bytes.NewReader(in)))
}

func hdr(h textproto.MIMEHeader) string {
	// keys as Xo holds them (lossy text), sorted
	m := map[string][]string{}
	for k, vs := range h {
		lk := lossy(k)
		for _, v := range vs {
			m[lk] = append(m[lk], lossy(v))
		}
	}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var t strings.Builder
	for _, k := range keys {
		t.WriteString(q(k))
		for _, v := range m[k] {
			t.WriteString(" " + q(v))
		}
		t.WriteString("\n")
	}
	return t.String()
}

func rest(r *textproto.Reader) []byte {
	b, _ := io.ReadAll(r.R)
	return b
}

func tpCase(o *out, in []byte) {
	if o.on("TP.header") {
		r := tpReader(in)
		h, err := r.ReadMIMEHeader()
		switch {
		case err == io.EOF && len(h) == 0:
			// nothing read: Xo's TextErr.Eof (spec 77 returns the header
			// with header_truncated() only when Go returns one)
			o.bad("TP.header", "EOF")
		case err == io.EOF:
			o.ok("TP.header", hdr(h)+"trunc true rest "+qb(rest(r)))
		case err != nil:
			o.bad("TP.header", err.Error())
		default:
			o.ok("TP.header", hdr(h)+"trunc false rest "+qb(rest(r)))
		}
	}
	if o.on("TP.lines") {
		r := tpReader(in)
		var t strings.Builder
		for n := 0; n < 50; n++ {
			l, err := r.ReadContinuedLine()
			if err != nil {
				t.WriteString("! " + err.Error())
				break
			}
			t.WriteString(q(lossy(l)) + "\n")
		}
		o.ok("TP.lines", t.String())
	}
	if o.on("TP.dot") {
		r := tpReader(in)
		b, err := r.ReadDotBytes()
		if err != nil {
			o.bad("TP.dot", err.Error())
		} else {
			o.ok("TP.dot", qb(b)+" rest "+qb(rest(r)))
		}
	}
	if o.on("TP.dotlines") {
		r := tpReader(in)
		ls, err := r.ReadDotLines()
		if err != nil {
			o.bad("TP.dotlines", err.Error())
		} else {
			var t strings.Builder
			for _, l := range ls {
				t.WriteString(q(lossy(l)) + "\n")
			}
			o.ok("TP.dotlines", t.String())
		}
	}
	for _, expect := range []int{0, 2, 25, 250} {
		tag := fmt.Sprintf("TP.resp%d", expect)
		if o.on(tag) {
			c, m, err := tpReader(in).ReadResponse(expect)
			if err != nil {
				o.bad(tag, tpErr(err))
			} else {
				o.ok(tag, fmt.Sprintf("%d %s", c, q(lossy(m))))
			}
		}
	}
	if o.on("TP.code") {
		c, m, err := tpReader(in).ReadCodeLine(0)
		if err != nil {
			o.bad("TP.code", tpErr(err))
		} else {
			o.ok("TP.code", fmt.Sprintf("%d %s", c, q(lossy(m))))
		}
	}
	if o.on("TP.enc") {
		var b bytes.Buffer
		bw := bufio.NewWriter(&b)
		dw := textproto.NewWriter(bw).DotWriter()
		dw.Write(in)
		dw.Close()
		bw.Flush()
		o.ok("TP.enc", hex.EncodeToString(b.Bytes()))
	}
	if o.on("TP.key") {
		s := lossy(string(in))
		o.ok("TP.key", q(textproto.CanonicalMIMEHeaderKey(s))+" "+q(textproto.TrimString(s)))
	}
}

// ---- mime ----

func params(m map[string]string) string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var t strings.Builder
	for _, k := range keys {
		t.WriteString(" " + q(k) + "=" + q(m[k]))
	}
	return t.String()
}

func mimeType(o *out, in []byte) {
	s := lossy(string(in))
	if o.on("MT.parse") {
		kind, ps, err := mime.ParseMediaType(s)
		if err != nil {
			o.bad("MT.parse", err.Error())
		} else {
			// spec std.md 23: "A value that decodes to bytes that are not
			// UTF-8 is dropped."
			for k, v := range ps {
				if !utf8.ValidString(v) {
					delete(ps, k)
				}
			}
			o.ok("MT.parse", q(kind)+params(ps))
			o.ok("MT.format", mime.FormatMediaType(kind, ps))
		}
	}
}

func mimeWord(o *out, in []byte) {
	s := lossy(string(in))
	dec := new(mime.WordDecoder)
	if o.on("MW.word") {
		r, err := dec.Decode(s)
		o.res("MW.word", r, err)
	}
	if o.on("MW.header") {
		r, err := dec.DecodeHeader(s)
		o.res("MW.header", r, err)
	}
	if o.on("MW.enc") {
		o.ok("MW.enc", mime.QEncoding.Encode("utf-8", s)+"\n"+mime.BEncoding.Encode("utf-8", s)+"\n"+mime.QEncoding.Encode("iso-8859-1", s))
	}
}

func mimeQP(o *out, in []byte) {
	if o.on("QP.dec") {
		b, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(in)))
		o.res("QP.dec", hex.EncodeToString(b), err)
	}
	if o.on("QP.enc") {
		enc := func(bin bool) string {
			var b bytes.Buffer
			w := quotedprintable.NewWriter(&b)
			w.Binary = bin
			w.Write(in)
			w.Close()
			return hex.EncodeToString(b.Bytes())
		}
		o.ok("QP.enc", enc(false)+" "+enc(true))
	}
	if o.on("SN") {
		o.ok("SN", http.DetectContentType(in))
	}
}

// ---- dispatch ----

func one(o *out, kind string, in []byte) {
	switch kind {
	case "b64":
		b64(o, in)
	case "b32":
		b32(o, in)
	case "csv":
		csvCase(o, in)
	case "csvr":
		csvReader(o, in)
	case "csvw":
		csvWrite(o, in)
	case "maddr":
		mailCase(o, in)
	case "mdate":
		mailDate(o, in)
	case "mmsg":
		mailMsg(o, in)
	case "tp":
		tpCase(o, in)
	case "mtype":
		mimeType(o, in)
	case "mword":
		mimeWord(o, in)
	case "qp":
		mimeQP(o, in)
	default:
		more(o, kind, in)
	}
}

func main() {
	if len(os.Args) < 3 || os.Args[1] != "file" {
		fmt.Fprintln(os.Stderr, "usage: encref file CORPUS [FIRST LAST [TAGS]]")
		os.Exit(2)
	}
	first, last := 1, 1000000000
	if len(os.Args) > 4 {
		first, _ = strconv.Atoi(os.Args[3])
		last, _ = strconv.Atoi(os.Args[4])
	}
	tags := []string{"all"}
	if len(os.Args) > 5 {
		tags = strings.Split(os.Args[5], ",")
	}
	f, err := os.Open(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<28)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	n := 0
	for sc.Scan() {
		n++
		if n < first || n > last {
			continue
		}
		fs := strings.SplitN(sc.Text(), " ", 2)
		in, err := hex.DecodeString(fs[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "line", n, err)
			os.Exit(1)
		}
		o := &out{w: w, id: strconv.Itoa(n), tags: tags}
		func() {
			defer func() {
				if x := recover(); x != nil {
					fmt.Fprintf(w, "PANIC %d %v\n", n, x)
				}
			}()
			one(o, fs[0], in)
		}()
	}
}
