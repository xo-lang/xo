//go:build ignore

// Writes want.txt (task #1350): Go encoding/json's answer for every
// JSONTestSuite test_parsing file, which std/native/json_test.xo checks.
// Rows, tab separated: NAME VALID UNMARSHAL, VALID is json.Valid's true or
// false, UNMARSHAL is "ok" or "err HEX(message)" from json.Unmarshal into
// an any.
//
// Run from this directory: go run gen.go
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func main() {
	names, err := filepath.Glob("test_parsing/*.json")
	if err != nil {
		panic(err)
	}
	sort.Strings(names)
	var b strings.Builder
	fmt.Fprintf(&b, "# go run gen.go (task #1350): JSONTestSuite test_parsing with %s encoding/json Valid and Unmarshal(any)\n", runtime.Version())
	for _, p := range names {
		data, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		res := "ok"
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			res = "err " + hex.EncodeToString([]byte(err.Error()))
		}
		fmt.Fprintf(&b, "%s\t%v\t%s\n", filepath.Base(p), json.Valid(data), res)
	}
	if err := os.WriteFile("want.txt", []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
	goRows()
}

// Rows from Go's decode_test.go, encode_test.go and scanner_test.go
// (go1.26.11) that std/json's API can express, written to go_rows.txt:
// `dec HEX(input) HEX(result)`, result "ok " + Marshal(Unmarshal(input)
// into an any) or "err " + Unmarshal's error ("ok depth" for the nesting
// rows); `enc HEX(string) HEX(Marshal(string))`. Objects have one key,
// since Marshal sorts a map's keys and json.Value keeps the text's order.
var decRows = []string{
	// number forms (decode_test.go TestUnmarshal numbers, number_test.go)
	`0`, `-0`, `1`, `-1`, `1.5`, `-1.5e3`, `1e2`, `1E+2`, `1e-2`, `0.000001`, `1e21`, `1e20`,
	`123456789012345678`, `9007199254740993`, `1.7976931348623157e308`, `5e-324`, `4.9e-324`,
	`[1.0, 2.50, 3e0, -0.0]`, `01`, `1.`, `.1`, `+1`, `1e`, `1e+`, `-`, `0x10`, `NaN`, `-Infinity`, `1e400`, `-1e400`,
	// escapes (decode_test.go TestUnmarshal strings and lone surrogates)
	`"Aé€😀"`, `"\"\\\/\b\f\n\r\t"`, `"\u0000"`, `"\u001f"`,
	`"\ud800"`, `"\udc00"`, `"\ud800\ud800"`, `"\ud800A"`, `"\udc00\ud800"`, `"😀\ud800x"`,
	`"𝄞"`, `"\u12"`, `"\u12g4"`, `"\x41"`, `"\'"`, "\"a\tb\"", "\"a\x7fb\"",
	// invalid UTF-8 (decode_test.go: each bad byte becomes U+FFFD)
	"\"hello\xffworld\"", "\"\xc2\"", "\"\xed\xa0\x80\"", "\"\xf4\x90\x80\x80\"", "\"\xe2\x82\"", "\"a\xc3\x28b\"",
	"\xff", "[\"x\"]\xff",
	// html: decoding keeps < > &, Marshal escapes them
	`"<a href=\"x\">&amp;</a>"`, `"  "`,
	// duplicate keys: the last value wins
	`{"a":1,"a":2}`, `{"a":{"b":1},"a":[2]}`, `{"a":null,"a":3}`,
	// structure (scanner_test.go TestValid, TestIndentErrors)
	`{}`, `[]`, `{"a":[{}]}`, `[[],[[]]]`, ` [ 1 , 2 ] `, `{"a":1,}`, `[1,]`, `{"a" 1}`, `{"a":1 "b":2}`,
	`[1 2]`, `{`, `[`, `}`, `]`, `"x`, `tru`, `nul`, `true false`, "[\"\x00\"]",
}

// encode_test.go TestHTMLEscape, TestStringBytes and the control rows.
var encRows = []string{
	"<script>alert(1)</script>", "a&b", " x ", "\x00\x01\x1f\x7f", "\"\\/", "é€\U0001f600", "�", "\t\n\r\b\f",
}

func goRows() {
	var b strings.Builder
	fmt.Fprintf(&b, "# go run gen.go (task #1350): Go %s rows, Unmarshal into any then Marshal, and Marshal of a string\n", runtime.Version())
	row := func(kind, in, out string) {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", kind, hex.EncodeToString([]byte(in)), hex.EncodeToString([]byte(out)))
	}
	for _, in := range decRows {
		row("dec", in, unmarshal(in, false))
	}
	// maxNestingDepth (10000): one deeper is "exceeded max depth"
	for _, d := range []int{10000, 10001} {
		in := strings.Repeat("[", d) + strings.Repeat("]", d)
		row("dec", in, unmarshal(in, true))
		in = strings.Repeat(`{"a":`, d) + "1" + strings.Repeat("}", d)
		row("dec", in, unmarshal(in, true))
	}
	for _, s := range encRows {
		out, err := json.Marshal(s)
		if err != nil {
			panic(err)
		}
		row("enc", s, string(out))
	}
	if err := os.WriteFile("go_rows.txt", []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
}

func unmarshal(in string, deep bool) string {
	var v any
	if err := json.Unmarshal([]byte(in), &v); err != nil {
		return "err " + err.Error()
	}
	if deep {
		return "ok depth"
	}
	out, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return "ok " + string(out)
}
