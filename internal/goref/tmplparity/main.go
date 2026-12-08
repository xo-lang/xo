// Command tmplparity answers the parity corpus of Go's html/template test
// tables for std/template (task #1711), next to internal/goref/template,
// which serves the property test: each `ID KIND HEX` line in, the answer
// out. The request is a JSON object
//
//	{"html":bool,"ops":[{"name":str,"src":str}],"render":str,
//	 "left":str,"right":str,"missing_key":bool,"data":<JSON value>}
//
// and the answer is the template's output, or "err:" and Go's error text.
//
// The oracle is Go's own text/template and html/template: the first op
// parses name/src, every later one is t.New(name).Parse(src), and
// render's template runs with data decoded from JSON.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	htemplate "html/template"
	"os"
	"strings"
	ttemplate "text/template"
)

type op struct {
	Name string `json:"name"`
	Src  string `json:"src"`
}

type request struct {
	HTML       bool            `json:"html"`
	Ops        []op            `json:"ops"`
	Render     string          `json:"render"`
	Left       string          `json:"left"`
	Right      string          `json:"right"`
	MissingKey bool            `json:"missing_key"`
	Data       json.RawMessage `json:"data"`
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 3 {
			fmt.Fprintf(os.Stderr, "goref/template: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		if f[1] != "render" {
			fmt.Fprintf(os.Stderr, "goref/template: unknown kind %q\n", f[1])
			os.Exit(2)
		}
		in, err := hex.DecodeString(f[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "goref/template: bad hex: %v\n", err)
			os.Exit(2)
		}
		var r request
		if err := json.Unmarshal(in, &r); err != nil {
			fmt.Fprintf(os.Stderr, "goref/template: bad request: %v\n", err)
			os.Exit(2)
		}
		ans := render(r)
		fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "goref/template:", err)
		os.Exit(2)
	}
}

func render(r request) string {
	if len(r.Ops) == 0 {
		return "err:no templates"
	}
	left, right := r.Left, r.Right
	if left == "" {
		left = "{{"
	}
	if right == "" {
		right = "}}"
	}
	var data any
	if len(r.Data) > 0 && string(r.Data) != "null" {
		if err := json.Unmarshal(r.Data, &data); err != nil {
			return "err:bad data: " + err.Error()
		}
	}
	var buf bytes.Buffer
	if r.HTML {
		t := htemplate.New(r.Ops[0].Name).Delims(left, right)
		if r.MissingKey {
			t = t.Option("missingkey=error")
		}
		var err error
		if t, err = t.Parse(r.Ops[0].Src); err != nil {
			return "err:" + err.Error()
		}
		for _, o := range r.Ops[1:] {
			if t, err = t.New(o.Name).Parse(o.Src); err != nil {
				return "err:" + err.Error()
			}
		}
		if err = t.ExecuteTemplate(&buf, r.Render, data); err != nil {
			return "err:" + err.Error()
		}
		return buf.String()
	}
	t := ttemplate.New(r.Ops[0].Name).Delims(left, right)
	if r.MissingKey {
		t = t.Option("missingkey=error")
	}
	var err error
	if t, err = t.Parse(r.Ops[0].Src); err != nil {
		return "err:" + err.Error()
	}
	for _, o := range r.Ops[1:] {
		if t, err = t.New(o.Name).Parse(o.Src); err != nil {
			return "err:" + err.Error()
		}
	}
	if err = t.ExecuteTemplate(&buf, r.Render, data); err != nil {
		return "err:" + err.Error()
	}
	return buf.String()
}
