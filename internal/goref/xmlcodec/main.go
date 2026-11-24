// Command xmlcodec is the Go reference for std/xmlcodec_test.xo's property
// tests (decision 0764 stage F): each stdin line is `ID KIND HEX`, HEX the
// case's input, and the reply is `ID HEX` of Go's answer.
//
//   - root: parse_root's element encoded with two-space indent (or the
//     error), attr_of for id, class, lang and x, direct_text, and int_of,
//     float_of and bool_of of that text, NUL separated, from a Decoder
//     token walk;
//   - build: a build row (NUL separated: root, attribute count, name and
//     value pairs, then each piece's kind, parent count, parents, name and
//     text) as the token stream Go's marshal printer writes, or the
//     Encoder's error;
//   - parse: int_of, float_of and bool_of of the text (strconv);
//   - float: float_text of the Float whose bits are the decimal text;
//   - derive, derive_bad: Unmarshal into XBasic, then Marshal and
//     MarshalIndent; for derive_bad (a document the strict Decoder
//     refuses) a value error gives way to the Decoder's first error, as
//     std reads the document before decoding (spec std 34).
//
// The answers are the removed scripts/stdcorpus/xmlcodec.go and
// xmlderive.go's. Go's encoding/xml and strconv are Copyright 2009 The Go
// Authors, BSD-style license.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

func errText(err error) string {
	var se *xml.SyntaxError
	if errors.As(err, &se) {
		return fmt.Sprintf("err %d %s", se.Line, se.Msg)
	}
	return "err 0 " + err.Error()
}

func tokText(t xml.Token) string {
	n := func(x xml.Name) string { return x.Space + ":" + x.Local }
	switch v := t.(type) {
	case xml.StartElement:
		var as []string
		for _, a := range v.Attr {
			as = append(as, n(a.Name)+"="+a.Value)
		}
		return "S(" + n(v.Name) + "[" + strings.Join(as, ",") + "])"
	case xml.EndElement:
		return "E(" + n(v.Name) + ")"
	case xml.CharData:
		return "T(" + string(v) + ")"
	case xml.Comment:
		return "C(" + string(v) + ")"
	case xml.ProcInst:
		return "P(" + v.Target + "," + string(v.Inst) + ")"
	case xml.Directive:
		return "D(" + string(v) + ")"
	}
	return "?"
}

func root(doc string) string {
	d := xml.NewDecoder(strings.NewReader(doc))
	depth, roots := 0, 0
	var inside []xml.Token
	var start *xml.StartElement
	var text strings.Builder
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errText(err) + "\x00\x00\x00"
		}
		switch v := t.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots > 1 {
					return "err 0 xml: more than one root element\x00\x00\x00"
				}
				vv := v
				start = &vv
			}
			depth++
		case xml.EndElement:
			depth--
			if depth == 0 {
				inside = append(inside, xml.CopyToken(t))
				continue
			}
		case xml.CharData:
			if depth == 0 {
				// Unmarshal skips text before the root (b86); after it
				// Go stops reading, where parse_root is xml.parse's error
				if roots > 0 && strings.TrimLeft(string(v), " \t\r\n") != "" {
					return "err 0 xml: text outside the root element\x00\x00\x00"
				}
				continue
			}
			if depth == 1 {
				text.WriteString(string(v))
			}
		}
		if depth > 0 {
			inside = append(inside, xml.CopyToken(t))
		}
	}
	if roots == 0 {
		// parse_root maps std's "xml: no root element" to EOF
		return "err 0 EOF\x00\x00\x00"
	}
	var as []string
	for _, want := range []string{"id", "class", "lang", "x"} {
		got := "none"
		for _, a := range start.Attr {
			if a.Name.Local == want {
				got = "some:" + a.Value
				break
			}
		}
		as = append(as, want+"="+got)
	}
	dt := text.String()
	rest := "\x00" + strings.Join(as, " ") + "\x00" + dt + "\x00" + parse3(dt)
	var b bytes.Buffer
	enc := xml.NewEncoder(&b)
	enc.Indent("", "  ")
	for _, t := range inside {
		if err := enc.EncodeToken(t); err != nil {
			// parse_root still returns the element; only its encoding fails
			return errText(err) + rest
		}
	}
	if err := enc.Flush(); err != nil {
		return errText(err) + rest
	}
	return "ok " + b.String() + rest
}

// parse3 is int_of, float_of and bool_of's contract: strconv of the
// trimmed text, zero or false when empty.
func parse3(s string) string {
	t := strings.TrimSpace(s)
	i, f, bo := "ok 0", "ok 0", "ok false"
	if t != "" {
		if n, err := strconv.ParseInt(t, 10, 64); err != nil {
			i = "err " + err.Error()
		} else {
			i = "ok " + strconv.FormatInt(n, 10)
		}
		if x, err := strconv.ParseFloat(t, 64); err != nil {
			f = "err " + err.Error()
		} else {
			f = "ok " + strconv.FormatFloat(x, 'g', -1, 64)
		}
		if v, err := strconv.ParseBool(t); err != nil {
			bo = "err " + err.Error()
		} else {
			bo = "ok " + strconv.FormatBool(v)
		}
	}
	return "i=" + i + " f=" + f + " b=" + bo
}

// build is build's contract, from Go's marshal.go printer: the parents
// shared with the open stack stay open, the rest close, then the new ones
// open, and the leaf is written; character data and comments close every
// open parent first. The answer is the token stream (build's element is
// encoded and read back on the Xo side).
func build(in string) (string, bool) {
	f := strings.Split(in, "\x00")
	at := 0
	next := func() (string, bool) {
		if at >= len(f) {
			return "", false
		}
		at++
		return f[at-1], true
	}
	count := func() (int, bool) {
		s, ok := next()
		if !ok {
			return 0, false
		}
		n, err := strconv.Atoi(s)
		return n, err == nil
	}
	name, ok := next()
	if !ok {
		return "", false
	}
	start := xml.StartElement{Name: xml.Name{Local: name}}
	na, ok := count()
	if !ok {
		return "", false
	}
	for i := 0; i < na; i++ {
		n, ok1 := next()
		v, ok2 := next()
		if !ok1 || !ok2 {
			return "", false
		}
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: n}, Value: v})
	}
	toks := []xml.Token{start}
	var open []string
	closeTo := func(n int) {
		for i := len(open) - 1; i >= n; i-- {
			toks = append(toks, xml.EndElement{Name: xml.Name{Local: open[i]}})
		}
		open = open[:n]
	}
	addText := func(text string) {
		// the decoder reads one text token per segment, and an empty one
		// leaves none
		if text == "" {
			return
		}
		if n := len(toks); n > 0 {
			if last, ok := toks[n-1].(xml.CharData); ok {
				toks[n-1] = xml.CharData(string(last) + text)
				return
			}
		}
		toks = append(toks, xml.CharData(text))
	}
	for at < len(f) {
		kind, ok := count()
		if !ok {
			return "", false
		}
		np, ok := count()
		if !ok {
			return "", false
		}
		var parents []string
		for i := 0; i < np; i++ {
			p, ok := next()
			if !ok {
				return "", false
			}
			parents = append(parents, p)
		}
		pname, ok1 := next()
		text, ok2 := next()
		if !ok1 || !ok2 {
			return "", false
		}
		switch kind {
		case 3:
			closeTo(0)
			addText(text)
			continue
		case 4:
			closeTo(0)
			toks = append(toks, xml.Comment(text))
			continue
		}
		keep := 0
		for keep < len(parents) && keep < len(open) && parents[keep] == open[keep] {
			keep++
		}
		closeTo(keep)
		for _, n := range parents[keep:] {
			toks = append(toks, xml.StartElement{Name: xml.Name{Local: n}})
			open = append(open, n)
		}
		if kind == 1 {
			toks = append(toks, xml.StartElement{Name: xml.Name{Local: pname}})
			addText(text)
			toks = append(toks, xml.EndElement{Name: xml.Name{Local: pname}})
		}
	}
	closeTo(0)
	toks = append(toks, xml.EndElement{Name: xml.Name{Local: name}})
	// an encoder error is the row's answer: a comment cannot hold "-->"
	enc := xml.NewEncoder(io.Discard)
	for _, t := range toks {
		if err := enc.EncodeToken(t); err != nil {
			return errText(err), true
		}
	}
	var texts []string
	for _, t := range toks {
		texts = append(texts, tokText(t))
	}
	return strings.Join(texts, " "), true
}

// XInner and XBasic are the test's structs with the same tags.
type XInner struct {
	Name string `xml:"name"`
	N    int    `xml:"n,attr"`
}

type XBasic struct {
	ID    int      `xml:"id,attr"`
	Title string   `xml:"title"`
	Score float64  `xml:"score"`
	Ok    bool     `xml:"ok"`
	Note  *string  `xml:"note,omitempty"`
	Tags  []string `xml:"tags>tag"`
	Count int      `xml:"count,omitempty"`
	Lang  string   `xml:"lang,attr,omitempty"`
	Inner XInner   `xml:"inner"`
	Items []XInner `xml:"item"`
	Opt   *XInner  `xml:"opt"`
	Skip  string   `xml:"-"`
	Text  string   `xml:",chardata"`
}

// xoFloat is Xo's text of a Float: Go's shortest 'g' text, with ".0" when
// it reads as an integer.
func xoFloat(f float64) string {
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eEIN") {
		s += ".0"
	}
	return s
}

func showInner(v XInner) string { return fmt.Sprintf("I{%s %d}", strconv.Quote(v.Name), v.N) }

func showBasic(v XBasic) string {
	note := "nil"
	if v.Note != nil {
		note = strconv.Quote(*v.Note)
	}
	var tags []string
	for _, t := range v.Tags {
		tags = append(tags, strconv.Quote(t))
	}
	var items []string
	for _, t := range v.Items {
		items = append(items, showInner(t))
	}
	opt := "nil"
	if v.Opt != nil {
		opt = showInner(*v.Opt)
	}
	return fmt.Sprintf("B{id=%d title=%s score=%s ok=%t note=%s tags=[%s] count=%d lang=%s inner=%s items=[%s] opt=%s skip=%s text=%s}",
		v.ID, strconv.Quote(v.Title), xoFloat(v.Score), v.Ok, note, strings.Join(tags, ","), v.Count,
		strconv.Quote(v.Lang), showInner(v.Inner), strings.Join(items, ","), opt, strconv.Quote(v.Skip), strconv.Quote(v.Text))
}

func derive(doc string, bad bool) string {
	var v XBasic
	if err := xml.Unmarshal([]byte(doc), &v); err != nil {
		var se *xml.SyntaxError
		if bad && !errors.As(err, &se) {
			d := xml.NewDecoder(strings.NewReader(doc))
			for {
				if _, err2 := d.Token(); err2 != nil {
					if err2 != io.EOF {
						err = err2
					}
					break
				}
			}
		}
		return "err " + err.Error() + "\x00\x00"
	}
	m, err := xml.Marshal(v)
	if err != nil {
		return "ok " + showBasic(v) + "\x00err " + err.Error() + "\x00"
	}
	mi, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		return "ok " + showBasic(v) + "\x00" + string(m) + "\x00err " + err.Error()
	}
	return "ok " + showBasic(v) + "\x00" + string(m) + "\x00" + string(mi)
}

func answer(kind, in string) (string, bool) {
	switch kind {
	case "root":
		return root(in), true
	case "build":
		return build(in)
	case "parse":
		return parse3(in), true
	case "float":
		b, err := strconv.ParseInt(in, 10, 64)
		if err != nil {
			return "", false
		}
		return strconv.FormatFloat(math.Float64frombits(uint64(b)), 'g', -1, 64), true
	case "derive":
		return derive(in, false), true
	case "derive_bad":
		return derive(in, true), true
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
			fmt.Fprintf(os.Stderr, "xmlcodec: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
