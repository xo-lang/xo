package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Item struct {
	ID    int      `xml:"id,attr"`
	Name  string   `xml:"name"`
	Price float64  `xml:"price"`
	Tags  []string `xml:"tags>tag"`
}

type Doc struct {
	Version string  `xml:"version,attr"`
	Lang    string  `xml:"lang,attr,omitempty"`
	Title   string  `xml:"title"`
	Count   int     `xml:"count"`
	Ratio   float64 `xml:"ratio"`
	Ok      bool    `xml:"ok"`
	Note    *string `xml:"note,omitempty"`
	Opt     *int    `xml:"opt"`
	Items   []Item  `xml:"items>item"`
	Text    string  `xml:",chardata"`
	Skip    string  `xml:"-"`
	Nums    []int   `xml:"n"`
	Inner   *Item   `xml:"inner"`
	Deep    string  `xml:"a>b>c"`
}

func xname(n xml.Name) string { return q(n.Space) + " " + q(n.Local) }

func xdecoder(text string, strict bool) *xml.Decoder {
	d := xml.NewDecoder(strings.NewReader(text))
	if !strict {
		d.Strict = false
		d.AutoClose = xml.HTMLAutoClose
		d.Entity = xml.HTMLEntity
	}
	return d
}

func xtoken(t *strings.Builder, tok xml.Token) {
	switch v := tok.(type) {
	case xml.StartElement:
		t.WriteString("S " + xname(v.Name))
		for _, a := range v.Attr {
			t.WriteString(" " + xname(a.Name) + "=" + q(a.Value))
		}
	case xml.EndElement:
		t.WriteString("E " + xname(v.Name))
	case xml.CharData:
		t.WriteString("T " + q(string(v)))
	case xml.Comment:
		t.WriteString("C " + q(string(v)))
	case xml.ProcInst:
		t.WriteString("P " + q(v.Target) + " " + q(string(v.Inst)))
	case xml.Directive:
		t.WriteString("D " + q(string(v)))
	}
	t.WriteString("\n")
}

func xtokens(o *out, tag string, next func() (xml.Token, error)) {
	var t strings.Builder
	for {
		tok, err := next()
		if err == io.EOF {
			break
		}
		if err != nil {
			o.bad(tag, err.Error())
			return
		}
		xtoken(&t, tok)
	}
	o.ok(tag, t.String())
}

// the tree of std/xml's parse (spec std.md 34: the root element built
// from Token's tokens; outside it only whitespace, comments, processing
// instructions and directives)
type xnode struct {
	start    *xml.StartElement
	tok      xml.Token
	children []*xnode
}

func xparse(text string) (*xnode, error) { return xparseLead(text, false) }

// xparseLead is xparse; with skipLead, text before the root element is
// skipped as std/xmlcodec parse_root does since f54d1e7f2d (Go's
// Unmarshal reads tokens to the first start element), and the rest of
// the stream (a second root, text after the root) is still checked.
func xparseLead(text string, skipLead bool) (*xnode, error) {
	d := xdecoder(text, true)
	var stack []*xnode
	var root *xnode
	for {
		raw, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		tok := xml.CopyToken(raw)
		switch v := tok.(type) {
		case xml.StartElement:
			if len(stack) == 0 && root != nil {
				return nil, errors.New("xml: more than one root element")
			}
			stack = append(stack, &xnode{start: &v})
			continue
		case xml.EndElement:
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				root = n
			} else {
				p := stack[len(stack)-1]
				p.children = append(p.children, n)
			}
			continue
		case xml.CharData:
			if len(stack) == 0 {
				if (root != nil || !skipLead) && strings.TrimLeft(string(v), " \t\r\n") != "" {
					return nil, errors.New("xml: text outside the root element")
				}
				continue
			}
		}
		if len(stack) > 0 {
			p := stack[len(stack)-1]
			p.children = append(p.children, &xnode{tok: tok})
		}
	}
	if root == nil {
		return nil, errors.New("xml: no root element")
	}
	return root, nil
}

func xencode(n *xnode, indent string) (string, error) {
	var b bytes.Buffer
	e := xml.NewEncoder(&b)
	e.Indent("", indent)
	var walk func(n *xnode) error
	walk = func(n *xnode) error {
		if n.start == nil {
			return e.EncodeToken(n.tok)
		}
		if err := e.EncodeToken(*n.start); err != nil {
			return err
		}
		for _, c := range n.children {
			if err := walk(c); err != nil {
				return err
			}
		}
		return e.EncodeToken(n.start.End())
	}
	if err := walk(n); err != nil {
		return "", err
	}
	if err := e.Close(); err != nil {
		return "", err
	}
	return b.String(), nil
}

func xmlCase(o *out, in []byte) {
	s := lossy(string(in))
	if o.on("XT") {
		xtokens(o, "XT", xdecoder(s, true).Token)
	}
	if o.on("XN") {
		xtokens(o, "XN", xdecoder(s, false).Token)
	}
	if o.on("XR") {
		xtokens(o, "XR", xdecoder(s, true).RawToken)
	}
	if o.on("XP") {
		n, err := xparse(s)
		if err != nil {
			o.bad("XP", err.Error())
		} else {
			for _, p := range [][2]string{{"XP", ""}, {"XP.indent", "  "}} {
				t, err := xencode(n, p[1])
				if err != nil {
					o.bad(p[0], "encode: "+err.Error())
				} else {
					o.ok(p[0], t)
				}
			}
		}
	}
	if o.on("XD") {
		xmlDecode(o, s)
	}
	if o.on("XE") {
		var b bytes.Buffer
		xml.EscapeText(&b, []byte(s))
		o.ok("XE", b.String())
	}
}

func isSyntax(err error) bool {
	var se *xml.SyntaxError
	return errors.As(err, &se)
}

var _ = fmt.Sprint

// xmlDecode is Unmarshal then MarshalIndent, with spec std.md 34's
// difference: "the document is read whole before fields are set, so a
// syntax error anywhere wins over a value error before it, and text after
// the root element is a syntax error where Go stops reading": the first
// error of the whole token stream (as parse finds it) is the result.
// Text before the root element is skipped first, as xmlcodec
// parse_root does since f54d1e7f2d (xparseLead).
// Text before the root element (or text and no element: the spec says
// "a text with no element is EOF") is Go's answer here; an XDNOTE line
// marks such a case for compare.py.
func xmlDecode(o *out, s string) {
	var d Doc
	err := xml.Unmarshal([]byte(s), &d)
	before := textBeforeRoot(s)
	if before && (err == nil || err == io.EOF) {
		fmt.Fprintf(o.w, "XDNOTE %s text-before-root\n", o.id)
	}
	if _, perr := xparseLead(s, true); perr != nil && perr.Error() != "xml: no root element" && err != io.EOF {
		o.bad("XD", perr.Error())
		return
	}
	if err != nil {
		o.bad("XD", err.Error())
		return
	}
	for _, p := range [][2]string{{"XD", ""}, {"XD.indent", "\t"}} {
		b, err := xml.MarshalIndent(d, "", p[1])
		if err != nil {
			o.bad(p[0], "encode: "+err.Error())
		} else {
			o.ok(p[0], string(b))
		}
	}
}

// textBeforeRoot: non-space character data before the first start tag
// (or in a document without one)
func textBeforeRoot(s string) bool {
	d := xdecoder(s, true)
	for {
		tok, err := d.Token()
		if err != nil {
			return false
		}
		switch v := tok.(type) {
		case xml.StartElement:
			return false
		case xml.CharData:
			if strings.TrimLeft(string(v), " \t\r\n") != "" {
				return true
			}
		}
	}
}
