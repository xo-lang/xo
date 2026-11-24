// Command template is std/template's reference program (decision 0764
// item 7): each `ID KIND HEX` line in, Go's text/template answer out as
// `ID HEX(ANSWER)`, the answer the output or "err " and the error's text
// (invalid UTF-8 as U+FFFD, as an Xo Str holds it), over tmplData as
// std/rt/template.go converts it:
//
//   - tmpl: `M NUL SOURCE` (M 1: missingkey=error): New("t").Parse and
//     Execute;
//   - named: `KIND NUL M NUL NAME NUL MAIN`: the set of MAIN, plus "sub"
//     (KIND 1) or "a" calling "b" (KIND 2), and ExecuteTemplate(NAME).
//
// It replaces scripts/stdcorpus/template.go's generator and
// internal/stdtest/templatefuzz_test.go.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"text/template"
	"unicode/utf8"
)

// tmplData is the data every template runs on (as JSON).
const tmplData = `{"s":"hello","e":"","i":17,"neg":-3,"z":0,"f":3.25,"big":1e21,"small":0.0001,"t":true,"fa":false,"n":null,` +
	`"list":[1,2,3],"strs":["a","b","c"],"empty":[],"mixed":[1,"x",null,true,2.5],` +
	`"m":{"one":1,"two":2,"three":3},"em":{},"nested":{"a":{"b":{"c":"deep"}},"arr":[{"k":"v1"},{"k":"v2"}]},` +
	`"html":"<b>\"x\" & 'y'</b>","uni":"héllo wörld","num_str":"42","url":"a b&c=d/é"}`

// tmplAny is std/rt's jsonValueAny of JSON text: numbers as int64 when
// they parse as one, else float64.
func tmplAny(x any) any {
	switch t := x.(type) {
	case json.Number:
		if n, err := strconv.ParseInt(string(t), 10, 64); err == nil {
			return n
		}
		f, _ := strconv.ParseFloat(string(t), 64)
		return f
	case []any:
		for i := range t {
			t[i] = tmplAny(t[i])
		}
		// no spare capacity: text/template's slice checks an index against
		// cap, and encoding/json's append growth left room past len, which an
		// Xo List does not have (task #98 template fuzz seed 35: "invalid
		// slice index: 5 > 4" where an exact slice gives "index out of range")
		return t[:len(t):len(t)]
	case map[string]any:
		for k := range t {
			t[k] = tmplAny(t[k])
		}
		return t
	}
	return x
}

// tmplXoFuncs replaces the builtins whose Go result an Xo Str cannot hold:
// slice of a string cut inside a character gives U+FFFD for each byte of
// the cut sequence (decision 0259), where Go keeps the bytes (task #98
// template fuzz seed 128: urlquery of the cut "é" gave %A9 in Go).
var tmplXoFuncs = template.FuncMap{"slice": tmplXoSlice}

// tmplXoSlice is text/template's slice (Go's funcs.go, BSD-style license,
// Copyright 2011 The Go Authors) with a string result made valid as Xo
// makes it.
func tmplXoSlice(item reflect.Value, indexes ...reflect.Value) (reflect.Value, error) {
	for item.IsValid() && item.Kind() == reflect.Interface {
		item = item.Elem()
	}
	if !item.IsValid() {
		return reflect.Value{}, fmt.Errorf("slice of untyped nil")
	}
	for item.Kind() == reflect.Pointer {
		if item.IsNil() {
			return reflect.Value{}, fmt.Errorf("slice of nil pointer")
		}
		item = item.Elem()
	}
	if len(indexes) > 3 {
		return reflect.Value{}, fmt.Errorf("too many slice indexes: %d", len(indexes))
	}
	var cap int
	switch item.Kind() {
	case reflect.String:
		if len(indexes) == 3 {
			return reflect.Value{}, fmt.Errorf("cannot 3-index slice a string")
		}
		cap = item.Len()
	case reflect.Array, reflect.Slice:
		cap = item.Cap()
	default:
		return reflect.Value{}, fmt.Errorf("can't slice item of type %s", item.Type())
	}
	idx := [3]int{0, item.Len()}
	for i, index := range indexes {
		var x int64
		switch index.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			x = index.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			x = int64(index.Uint())
		case reflect.Invalid:
			return reflect.Value{}, fmt.Errorf("cannot index slice/array with nil")
		default:
			return reflect.Value{}, fmt.Errorf("cannot index slice/array with type %s", index.Type())
		}
		if x < 0 || int(x) < 0 || int(x) > cap {
			return reflect.Value{}, fmt.Errorf("index out of range: %d", x)
		}
		idx[i] = int(x)
	}
	if idx[0] > idx[1] {
		return reflect.Value{}, fmt.Errorf("invalid slice index: %d > %d", idx[0], idx[1])
	}
	if len(indexes) < 3 {
		r := item.Slice(idx[0], idx[1])
		if r.Kind() == reflect.String {
			return reflect.ValueOf(tmplLossy(r.String())), nil
		}
		return r, nil
	}
	if idx[1] > idx[2] {
		return reflect.Value{}, fmt.Errorf("invalid slice index: %d > %d", idx[1], idx[2])
	}
	return item.Slice3(idx[0], idx[1], idx[2]), nil
}

// tmplLossy is s with U+FFFD for each byte of an invalid sequence (std's
// lossy).
func tmplLossy(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

// textOf is s with U+FFFD for each byte of an invalid sequence.
func textOf(s string) string { return tmplLossy(s) }

func data() any {
	dec := json.NewDecoder(bytes.NewReader([]byte(tmplData)))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		panic(err)
	}
	return tmplAny(raw)
}

func run(t *template.Template, name string, d any, missingErr bool) string {
	if missingErr {
		t.Option("missingkey=error")
	}
	var b strings.Builder
	var err error
	if name == "" {
		err = t.Execute(&b, d)
	} else {
		err = t.ExecuteTemplate(&b, name, d)
	}
	if err != nil {
		return "err " + textOf(err.Error())
	}
	return textOf(b.String())
}

func answer(kind string, in string, d any) (string, bool) {
	switch kind {
	case "tmpl":
		m, src, ok := strings.Cut(in, "\x00")
		if !ok {
			return "", false
		}
		t, err := template.New("t").Funcs(tmplXoFuncs).Parse(src)
		if err != nil {
			return "err " + textOf(err.Error()), true
		}
		return run(t, "", d, m == "1"), true
	case "named":
		f := strings.SplitN(in, "\x00", 4)
		if len(f) != 4 {
			return "", false
		}
		t, err := template.New("main").Funcs(tmplXoFuncs).Parse(f[3])
		if err != nil {
			return "err " + textOf(err.Error()), true
		}
		switch f[0] {
		case "1":
			if _, err := t.New("sub").Parse("s:{{.s}}"); err != nil {
				return "err " + textOf(err.Error()), true
			}
		case "2":
			if _, err := t.New("a").Parse(`[{{template "b" .}}]`); err != nil {
				return "err " + textOf(err.Error()), true
			}
			if _, err := t.New("b").Parse("B{{.i}}"); err != nil {
				return "err " + textOf(err.Error()), true
			}
		}
		// ExecuteTemplate of "" is the name no template has
		name := f[2]
		if name == "" {
			var b strings.Builder
			if err := t.ExecuteTemplate(&b, "", d); err != nil {
				return "err " + textOf(err.Error()), true
			}
			return textOf(b.String()), true
		}
		return run(t, name, d, f[1] == "1"), true
	}
	return "", false
}

func main() {
	d := data()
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
		a, ok := answer(f[1], string(b), d)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "template: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
