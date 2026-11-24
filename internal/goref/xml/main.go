// Command xml is std/xml's reference program (decision 0764 item 7): each
// `ID KIND HEX` line in, Go's encoding/xml answer out as `ID ANSWER`, the
// answer the hex of its text. The input is a document; KIND is
//
//   - strict: Decoder.Token to EOF;
//   - html: Decoder.Token with Strict false, AutoClose HTMLAutoClose and
//     Entity HTMLEntity;
//   - raw: Decoder.RawToken to EOF.
//
// The text is "err " and the error, or "ok " and every token, "," joined:
// S, E, T, C, P or D and the name (SPACE:LOCAL in hex), attributes
// ( NAME=VALUE) or data in hex, as std/xml_test.xo's xf_tok writes them.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

func name(n xml.Name) string { return fmt.Sprintf("%x:%x", n.Space, n.Local) }

func render(t xml.Token) string {
	switch t := t.(type) {
	case xml.StartElement:
		s := "S" + name(t.Name)
		for _, a := range t.Attr {
			s += fmt.Sprintf(" %s=%x", name(a.Name), a.Value)
		}
		return s
	case xml.EndElement:
		return "E" + name(t.Name)
	case xml.CharData:
		return fmt.Sprintf("T%x", []byte(t))
	case xml.Comment:
		return fmt.Sprintf("C%x", []byte(t))
	case xml.ProcInst:
		return fmt.Sprintf("P%x|%x", t.Target, t.Inst)
	case xml.Directive:
		return fmt.Sprintf("D%x", []byte(t))
	}
	panic(fmt.Sprintf("render: %T", t))
}

func want(kind, doc string) (string, bool) {
	if kind != "strict" && kind != "html" && kind != "raw" {
		return "", false
	}
	d := xml.NewDecoder(strings.NewReader(doc))
	if kind == "html" {
		d.Strict = false
		d.AutoClose = xml.HTMLAutoClose
		d.Entity = xml.HTMLEntity
	}
	var toks []string
	for {
		var t xml.Token
		var err error
		if kind == "raw" {
			t, err = d.RawToken()
		} else {
			t, err = d.Token()
		}
		if err == io.EOF {
			return "ok " + strings.Join(toks, ","), true
		}
		if err != nil {
			return "err " + err.Error(), true
		}
		toks = append(toks, render(t))
	}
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
		a, ok := want(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "xml: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
