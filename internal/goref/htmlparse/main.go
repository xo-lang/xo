// Command htmlparse is std/htmlparse's reference program (decision 0764
// item 7, task #1422): each `ID KIND HEX` line in, golang.org/x/net
// v0.62.0's answer out as `ID ANSWER`, the answer the hex of its text.
// The dump and the error texts are scripts/stdcorpus/htmlparseoracle's,
// the ones the committed corpus is measured against. KIND is
//
//   - parse: the scripting flag, the fragment context (namespace and
//     tag, both empty for a document) and the text; html.Parse or
//     ParseFragment then the html5lib tree-construction dump, or "ERR "
//     and the error;
//   - render: the text parsed as a document and html.Render of it, or
//     "ERR " and the error.
//
// A case x/net/html panics on is an "ERR runtime error: ..." answer, as
// the oracle records it.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func dumpIndent(w io.Writer, level int) {
	io.WriteString(w, "| ")
	for i := 0; i < level; i++ {
		io.WriteString(w, "  ")
	}
}

type sortedAttributes []html.Attribute

func (a sortedAttributes) Len() int           { return len(a) }
func (a sortedAttributes) Less(i, j int) bool { return a[i].Key < a[j].Key }
func (a sortedAttributes) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

func dumpLevel(w io.Writer, n *html.Node, level int) error {
	dumpIndent(w, level)
	level++
	switch n.Type {
	case html.ElementNode:
		if n.Namespace != "" {
			fmt.Fprintf(w, "<%s %s>", n.Namespace, n.Data)
		} else {
			fmt.Fprintf(w, "<%s>", n.Data)
		}
		attr := sortedAttributes(append([]html.Attribute(nil), n.Attr...))
		sort.Stable(attr)
		for _, a := range attr {
			io.WriteString(w, "\n")
			dumpIndent(w, level)
			if a.Namespace != "" {
				fmt.Fprintf(w, `%s %s="%s"`, a.Namespace, a.Key, a.Val)
			} else {
				fmt.Fprintf(w, `%s="%s"`, a.Key, a.Val)
			}
		}
		if n.Namespace == "" && n.DataAtom == atom.Template {
			io.WriteString(w, "\n")
			dumpIndent(w, level)
			level++
			io.WriteString(w, "content")
		}
	case html.TextNode:
		fmt.Fprintf(w, `"%s"`, n.Data)
	case html.CommentNode:
		fmt.Fprintf(w, "<!-- %s -->", n.Data)
	case html.DoctypeNode:
		fmt.Fprintf(w, "<!DOCTYPE %s", n.Data)
		if n.Attr != nil {
			var p, s string
			for _, a := range n.Attr {
				switch a.Key {
				case "public":
					p = a.Val
				case "system":
					s = a.Val
				}
			}
			if p != "" || s != "" {
				fmt.Fprintf(w, ` "%s"`, p)
				fmt.Fprintf(w, ` "%s"`, s)
			}
		}
		io.WriteString(w, ">")
	default:
		return errors.New("unexpected node type")
	}
	io.WriteString(w, "\n")
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if err := dumpLevel(w, c, level); err != nil {
			return err
		}
	}
	return nil
}

func dump(n *html.Node) (string, error) {
	var b bytes.Buffer
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if err := dumpLevel(&b, c, 0); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

func parseCase(text, ns, tag string, scripting bool) (out string) {
	defer func() {
		if x := recover(); x != nil {
			out = fmt.Sprintf("ERR %v", x)
		}
	}()
	opt := html.ParseOptionEnableScripting(scripting)
	var doc *html.Node
	if tag == "" {
		d, err := html.ParseWithOptions(strings.NewReader(text), opt)
		if err != nil {
			return "ERR " + err.Error()
		}
		doc = d
	} else {
		ctx := &html.Node{Data: tag, DataAtom: atom.Lookup([]byte(tag)), Namespace: ns, Type: html.ElementNode}
		nodes, err := html.ParseFragmentWithOptions(strings.NewReader(text), ctx, opt)
		if err != nil {
			return "ERR " + err.Error()
		}
		doc = &html.Node{Type: html.DocumentNode}
		for _, n := range nodes {
			doc.AppendChild(n)
		}
	}
	s, err := dump(doc)
	if err != nil {
		return "ERR " + err.Error()
	}
	return s
}

func renderCase(text string) (out string) {
	defer func() {
		if x := recover(); x != nil {
			out = fmt.Sprintf("ERR %v", x)
		}
	}()
	doc, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return "ERR " + err.Error()
	}
	var b bytes.Buffer
	if err := html.Render(&b, doc); err != nil {
		return "ERR " + err.Error()
	}
	return b.String()
}

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	switch kind {
	case "parse":
		if len(f) != 4 {
			return "", false
		}
		t, err := hex.DecodeString(f[3])
		if err != nil {
			return "", false
		}
		return hex.EncodeToString([]byte(parseCase(string(t), f[1], f[2], f[0] == "1"))), true
	case "render":
		if len(f) != 1 {
			return "", false
		}
		t, err := hex.DecodeString(f[0])
		if err != nil {
			return "", false
		}
		return hex.EncodeToString([]byte(renderCase(string(t)))), true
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
			fmt.Fprintf(os.Stderr, "htmlparse: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
