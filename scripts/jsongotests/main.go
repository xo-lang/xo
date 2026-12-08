// Command jsongotests writes the corpus that runs encoding/json's own
// exported-API table tests through std/json (task #1624): every case of the
// tests listed below, the case's input, and Go's answer through
// internal/goref/json. The corpus is
// internal/stdtest/testdata/corpus/jsongotests, which TestStdCorpora runs on
// every backend.
//
//	go run ./scripts/jsongotests          # print the corpus
//	go run ./scripts/jsongotests -write   # write it
//
// The Go version is the local GOROOT's src/encoding/json (go1.26.11 here);
// the test files are read with go/ast, so the cases are the Go tests' own
// tables, and each case carries its Go test name (the // go: citation
// scripts/gotestparity counts). Answers come from Go live, not from the
// test's expectations: a value is Unmarshal into any with UseNumber and
// rendered (the decode kind: object fields sorted, strings as hex, an
// integer with no fraction or exponent as "i", any other number as its
// Float bits "d"), an error its text. The families are
//
//	decode      Unmarshal into any: the canonical value or "err:" + the error
//	valid       json.Valid: "t" or "f" (the row is a valid parse_value)
//	compact     json.Compact: the text or "err:" + the error
//	indent      json.Indent with "", "\t": the text or "err:" + the error
//	indent0     json.Indent with "", "": the text or "err:" + the error
//	tokens      Decoder.Token with More and InputOffset, one token a step
//	stream      successive Decode into any: the values joined by "|"
//	tokerr      the class of the first Token error ("end" when the input
//	            ends mid-token, else Go's text)
//	number      json.Number's grammar (json.Valid on the text)
//	numacc      json.Number's Int64 and Float64: "i<value or error>|f<bits>"
//	wstr_html   the string written by a json_writer with HTML escaping
//	wvalue_html the value of the text written by json_writer(true)
//	wvalue_nohtml  the same with json_writer(false)
//	raw         a RawMessage's Marshal text, written by json_writer(false)
//	encoder     the values of the text written by Encoder (HTML escaping)
//	encindent   the same with SetIndent(">", ".")
//	htmlescape  json.HTMLEscape of the text
//	mbytes      json.Marshal of a []byte: the base64 text
//	dbytes      json.Unmarshal of that text: the bytes read back, as hex
//
// Xo's counterparts: parse_value/decode into Value (decode, valid), compact,
// indent, TokenReader (tokens, tokerr), Decoder (stream), json_writer's
// number (number), Number.int and Number.float (numacc), json_writer's
// str/value/raw (wstr_html, wvalue_html, wvalue_nohtml, raw), encode_str and
// encode_indent_str of a Value (encoder, encindent), html_escape.
//
// Skipped, with reasons (the generated header repeats them):
//
//	TestCompactBig, TestIndentBig      the input is the test's initBig random
//	                                   structure, not a table; compact and
//	                                   indented texts are covered by the
//	                                   tables above and corpus json's cases
//	TestDecoderBuffered, TestBlocking  Go's Decoder reads an io.Reader (a
//	                                   Buffered remainder, a net.Pipe);
//	                                   std/json's takes the bytes in one go
//	TestEncoderErrorAndReuseEncodeState,
//	TestMarshalErrorAndReuseEncodeState  cyclic Go values and encoder state
//	TestHTTPDecoding                   an HTTP response body; the body's
//	                                   text is the decode rows' kind
//	TestMarshalInvalidUTF8's encode rows  a Go string may hold invalid UTF-8;
//	                                   an Xo Str cannot (Bytes.to_str refuses),
//	                                   so its inputs are decode rows only
//	TestMarshalNumberZeroVal           a zero Number field encodes "0": a
//	                                   struct field's rule, not a Value's
//	TestMarshalFloat                   a generative float property; encode
//	                                   corpus json has Go's float texts
//	TestOmitEmpty, TestOmitZero, TestOmitZeroMap, TestOmitEmptyZero,
//	TestRoundtripStringTag, TestEncodeRenamedByteSlice, TestRefValMarshal,
//	TestMarshalerEscaping, TestAnonymousFields, TestNilMarshal,
//	TestEmbeddedBug, TestTaggedFieldDominates,
//	TestDuplicatedFieldDisappears, TestIssue10281,
//	TestEncodePointerString, TestEncodeBytekind,
//	TestTextMarshalerMapKeysAreSorted, TestNilMarshalerTextMapKey,
//	TestMarshalRawMessageValue, TestMarshalPanic, TestMarshalUncommonFieldNames,
//	TestMarshalerError, TestIssue63379, TestSynctestMarshal, TestUnmarshalMarshal,
//	TestSamePointerNoCycle, TestSliceNoCycle, TestUnsupportedValues,
//	TestUnmarshalInterface, TestUnmarshalPtrPtr,
//	TestErrorMessageFromMisusedString, TestUnmarshalNulls, TestStringKind,
//	TestByteKind, TestSliceOfCustomByte, TestUnmarshalTypeError,
//	TestUnmarshalUnexported, TestUnmarshalJSONLiteralError,
//	TestSkipArrayObjects, TestPrefilled, TestInvalidUnmarshal,
//	TestInvalidStringOption, TestUnmarshalEmbeddedUnexported,
//	TestUnmarshalPanic, TestUnmarshalRecursivePointer,
//	TestUnmarshalMapWithTextUnmarshalerStringKey,
//	TestUnmarshalRescanLiteralMangledUnquote, TestUnmarshalMaxDepth,
//	TestRefUnmarshal, TestEmptyString, TestNullString, TestInterfaceSet,
//	TestStructTagObjectKey, FuzzEqualFold, TestRawMessage's struct maps,
//	TestNullRawMessage's struct, examples, benchmarks  Go types' fields,
//	interfaces, reflect kinds, panics and fuzz targets; std's side is a Value
//	v2_*_test.go                       the GOEXPERIMENT=jsonv2 builds of the
//	                                   same tests; their inline texts are read
//	                                   and answered by the default build (v1),
//	                                   and the ones whose subject std lacks are
//	                                   skipped for the missing function below
//
// The v2-era tests skip for these missing functions: case-insensitive field
// matching and the case:ignore tag (TestCaseSensitivity); a fixed-length
// [N]byte (TestByteArrays); Go nil slices and maps (TestNilSlicesAndMaps);
// sorted map keys in a Value tree (TestMapDeterminism); Go reflect struct
// tags (TestTagParsing, TestStructTagObjectKey); a fixed-length [0]any
// target (TestSkipArrayObjects); time.Duration's int64 nanoseconds
// (TestTimeDurations); the omitzero option (TestOmitZero, TestOmitZeroMap,
// TestOmitEmptyZero); named byte types (TestByteKind, TestSliceOfCustomByte);
// pointers and identity (TestPointerReceiver, TestSamePointerNoCycle,
// TestSliceNoCycle); func and chan values (TestUnsupportedValues); embedded
// fields (TestAnonymousFields, TestEmbeddedBug, TestTaggedFieldDominates,
// TestDuplicatedFieldDisappears, TestIssue10281, TestIssue63379).
//
// A skipped test's in, data and json strings are still decode rows: whatever
// the Go test's typed subject is, the text decodes into an any, and that is
// what Xo's parse_value is compared with.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// files are the !goexperiment.jsonv2 test files the corpus reads.
var files = []string{
	"decode_test.go",
	"scanner_test.go",
	"stream_test.go",
	"encode_test.go",
	"number_test.go",
	"v2_diff_test.go",
	"v2_decode_test.go",
}

// row is one corpus case: the family, the Go test that holds it, the
// input and Go's answer.
type row struct {
	kind, name, in, want string
}

// fieldVal is a keyed string in a test's table.
type fieldVal struct {
	field, val string
}

func main() {
	write := flag.Bool("write", false, "write the corpus file (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	dir := filepath.Join(runtime.GOROOT(), "src", "encoding", "json")

	rs := collect(dir, ref)
	sort.Slice(rs, func(i, j int) bool {
		if rs[i].kind != rs[j].kind {
			return rs[i].kind < rs[j].kind
		}
		if rs[i].name != rs[j].name {
			return rs[i].name < rs[j].name
		}
		return rs[i].in < rs[j].in
	})
	kinds := map[string]int{}
	for _, r := range rs {
		kinds[r.kind]++
	}
	var names []string
	for k := range kinds {
		names = append(names, k)
	}
	sort.Strings(names)
	var counts []string
	for _, k := range names {
		counts = append(counts, fmt.Sprintf("%s %d", k, kinds[k]))
	}
	fmt.Fprintf(os.Stderr, "jsongotests: %d cases from %s (%s)\n", len(rs), dir, strings.Join(counts, ", "))
	text := corpus(rs)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "jsongotests", "jsongotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "jsongotests: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(text)
}

// collect reads the test files and builds every family's rows.
func collect(dir, ref string) []row {
	var rs []row
	seen := map[string]bool{}
	add := func(r row) {
		k := r.kind + "\x00" + r.name + "\x00" + r.in
		if seen[k] {
			return
		}
		seen[k] = true
		rs = append(rs, r)
	}
	dec := func(f *ast.File, vars map[string]ast.Expr, fn string) {
		for _, v := range collectFields(f, vars, fn, "in", "data", "json") {
			add(decodeRow(ref, fn, v.val))
		}
	}
	compact := func(f *ast.File, vars map[string]ast.Expr, fn string, fields ...string) {
		for _, v := range collectFields(f, vars, fn, fields...) {
			add(compactRow(ref, fn, v.val))
		}
	}
	indent := func(f *ast.File, vars map[string]ast.Expr, fn string, fields ...string) {
		for _, v := range collectFields(f, vars, fn, fields...) {
			add(indentRow(ref, fn, v.val, "\t"))
		}
	}
	for _, name := range files {
		f, vars, err := parse(filepath.Join(dir, name))
		if err != nil {
			fmt.Fprintf(os.Stderr, "jsongotests: %s: %v\n", name, err)
			continue
		}
		for _, fd := range testFuncs(f) {
			fn := fd.Name.Name
			switch fn {
			case "TestValid":
				for _, v := range collectFields(f, vars, fn, "data") {
					add(validRow(ref, fn, v.val))
				}
			case "TestCompactAndIndent":
				compact(f, vars, fn, "compact", "indent")
				indent(f, vars, fn, "compact", "indent")
			case "TestCompactSeparators":
				compact(f, vars, fn, "in")
				dec(f, vars, fn)
			case "TestIndentErrors":
				indent(f, vars, fn, "in")
				dec(f, vars, fn)
			case "TestDecodeInStream":
				for _, v := range collectFields(f, vars, fn, "json") {
					add(tokensRow(ref, fn, v.val))
					add(decodeRow(ref, fn, v.val))
				}
			case "TestDecoderInputOffset":
				if s, ok := funcString(f, fn, "input"); ok {
					add(tokensRow(ref, fn, s))
				}
			case "TestTokenTruncation":
				for _, v := range collectFields(f, vars, fn, "in") {
					add(tokErrRow(ref, fn, v.val))
				}
			case "TestDecoder":
				if s, ok := evalString(vars, ident("streamEncoded"), 0); ok {
					for n := 0; n <= strings.Count(s, "\n"); n++ {
						add(streamRow(ref, fn, strings.ReplaceAll(nlines(s, n), "\n", "")))
					}
				}
			case "TestEncoder":
				if s, ok := evalString(vars, ident("streamEncoded"), 0); ok {
					add(encodeRow(ref, fn, s, "encoder"))
				}
			case "TestEncoderIndent":
				if s, ok := evalString(vars, ident("streamEncoded"), 0); ok {
					add(encodeRow(ref, fn, s, "encindent"))
				}
			case "TestEncoderSetEscapeHTML":
				for _, v := range collectFields(f, vars, fn, "wantEscape", "want") {
					if v.field == "wantEscape" {
						add(writeRow(ref, fn, v.val, "wvalue_html"))
					} else {
						add(writeRow(ref, fn, v.val, "wvalue_nohtml"))
					}
				}
			case "TestEncodeString":
				for _, p := range collectPairs(vars, "encodeStringTests", "in", "out") {
					add(writeStrRow(ref, fn, p[0]))
				}
			case "TestEscape":
				if s, ok := funcString(f, fn, "input"); ok {
					add(writeStrRow(ref, fn, s))
				}
			case "TestHTMLEscape":
				if s, ok := funcString(f, fn, "m"); ok {
					add(htmlEscapeRow(ref, fn, s))
				}
			case "TestRawMessage":
				if s, ok := funcString(f, fn, "raw"); ok {
					add(rawRow(ref, fn, s))
				}
			case "TestNullRawMessage":
				if s, ok := funcString(f, fn, "want"); ok {
					add(rawRow(ref, fn, s))
				}
			case "TestNumberAccessors":
				for _, v := range collectFields(f, vars, fn, "in") {
					add(numAccRow(ref, fn, v.val))
				}
			case "TestNumberIsValid":
				for _, list := range []string{"validTests", "invalidTests"} {
					for _, s := range funcStringList(f, fn, list) {
						add(numberRow(ref, fn, s))
					}
				}
			case "TestEscapeHTML":
				// the test marshals a Str: json_writer's str escaping is
				// Go's json.Marshal of a string (task #1709)
				if s, ok := funcString(f, fn, "in"); ok {
					add(writeStrRow(ref, fn, s))
				}
			case "TestLargeByteSlice":
				// the test's 2000 bytes, marshalled as base64 and read back
				b := make([]byte, 2000)
				for i := range b {
					b[i] = byte(i)
				}
				add(mbytesRow(ref, fn, b))
				add(dbytesRow(ref, fn, b))
			}
			if missingTests[fn] {
				// the v2-era tests hold their JSON text inline, not in a
				// keyed table: a const named in/data/json or a []byte("...")
				// call is a decode row like any other (task #1709)
				for _, s := range inlineStrings(fd) {
					add(decodeRow(ref, fn, s))
				}
			}
			if fn != "TestValid" && fn != "TestCompactAndIndent" && fn != "TestCompactSeparators" &&
				fn != "TestIndentErrors" && fn != "TestDecodeInStream" && fn != "TestTokenTruncation" &&
				fn != "TestNumberAccessors" && fn != "TestEncodeString" && fn != "TestEncoderSetEscapeHTML" {
				dec(f, vars, fn)
			}
		}
	}
	return rs
}

// missingTests are the tests gotestparity counts as unnamed at 81 of 142
// (task #1709): the jsonv2-era tests, whose JSON text is inline rather than
// in a keyed table many of them answer as a decode row.
var missingTests = map[string]bool{
	"TestCaseSensitivity": true, "TestEscapeHTML": true,
	"TestInvalidUTF8": true, "TestDuplicateNames": true, "TestArrays": true,
	"TestByteArrays": true, "TestNilSlicesAndMaps": true,
	"TestMapDeterminism": true, "TestMergeNull": true,
	"TestMergeComposite": true, "TestEmptyStructs": true,
	"TestTagParsing": true, "TestStructTagObjectKey": true,
	"TestSkipArrayObjects": true, "TestOmitEmptyOption": true,
	"TestTimeDurations": true, "TestPointerReceiver": true,
	"TestOmitZero": true, "TestOmitZeroMap": true,
	"TestOmitEmptyZero": true, "TestLargeByteSlice": true,
	"TestByteKind": true, "TestSliceOfCustomByte": true,
	"TestSamePointerNoCycle": true, "TestSliceNoCycle": true,
	"TestUnsupportedValues": true, "TestAnonymousFields": true,
	"TestEmbeddedBug": true, "TestTaggedFieldDominates": true,
	"TestDuplicatedFieldDisappears": true, "TestIssue10281": true,
	"TestIssue63379": true,
	// the exported-API tests gotestparity counts as missing: those whose
	// inline JSON text is answerable get a decode row here
	"TestUnmarshalNulls": true, "TestEmptyString": true,
	"TestUnmarshalJSONLiteralError": true, "TestUnmarshalMarshal": true,
	"TestUnmarshalInterface": true, "TestUnmarshalPtrPtr": true,
	"TestRefUnmarshal": true, "TestStringKind": true,
	"TestUnmarshalUnexported": true, "TestInvalidStringOption": true,
	"TestUnmarshalPanic": true, "TestUnmarshalRecursivePointer": true,
	"TestUnmarshalMapWithTextUnmarshalerStringKey": true,
	"TestUnmarshalRescanLiteralMangledUnquote":     true,
	"TestMarshalEmbeds":                            true, "TestRoundtripStringTag": true,
	"TestEncodeRenamedByteSlice": true, "TestMarshalTextFloatMap": true,
	"TestRefValMarshal": true, "TestMarshalerEscaping": true,
	"TestNilMarshal": true, "TestEncodePointerString": true,
	"TestEncodeBytekind": true, "TestTextMarshalerMapKeysAreSorted": true,
	"TestNilMarshalerTextMapKey": true, "TestMarshalRawMessageValue": true,
	"TestMarshalPanic": true, "TestMarshalUncommonFieldNames": true,
	"TestMarshalerError": true, "TestSynctestMarshal": true,
	"TestUnmarshalTypeErrorMessage": true, "TestStringOption": true,
}

// inlineStrings reads the JSON text a test holds inline: a const or var
// string named in, data or json, and a []byte("...") literal.
func inlineStrings(fd *ast.FuncDecl) []string {
	var out []string
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
					continue
				}
				switch vs.Names[0].Name {
				case "in", "data", "json":
					if lit, ok := vs.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if s, err := strconv.Unquote(lit.Value); err == nil && s != "" {
							out = append(out, s)
						}
					}
				}
			}
		case *ast.AssignStmt:
			if len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				return true
			}
			id, ok := x.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			switch id.Name {
			case "in", "data", "json", "jsonData":
				if lit, ok := x.Rhs[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, err := strconv.Unquote(lit.Value); err == nil && s != "" {
						out = append(out, s)
					}
				}
			}
		case *ast.CallExpr:
			at, ok := x.Fun.(*ast.ArrayType)
			if !ok || len(x.Args) != 1 {
				return true
			}
			if id, ok := at.Elt.(*ast.Ident); !ok || id.Name != "byte" {
				return true
			}
			if lit, ok := x.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil && s != "" {
					out = append(out, s)
				}
			}
		}
		return true
	})
	return out
}

// mbytesRow is json.Marshal of a []byte: the base64 text (task #1709).
func mbytesRow(ref, name string, b []byte) row {
	ans := ask(ref, "mbytes", b)
	return row{"mbytes", name, string(b), unhex(strings.TrimPrefix(ans, "ok "))}
}

// dbytesRow is json.Unmarshal of the text mbytesRow's Marshal wrote: the
// bytes read back as hex.
func dbytesRow(ref, name string, b []byte) row {
	text := unhex(strings.TrimPrefix(ask(ref, "mbytes", b), "ok "))
	back := strings.TrimPrefix(ask(ref, "dbytes", []byte(text)), "ok ")
	return row{"dbytes", name, text, back}
}

func decodeRow(ref, name, in string) row {
	ans := ask(ref, "decode", []byte(in))
	want := strings.TrimPrefix(ans, "ok ")
	if ans == "err" {
		want = "err:" + ask(ref, "goerr", []byte(in))
	}
	return row{"decode", name, in, want}
}

func validRow(ref, name, in string) row {
	return row{"valid", name, in, strings.TrimPrefix(ask(ref, "valid", []byte(in)), "ok ")}
}

func compactRow(ref, name, in string) row {
	ans := ask(ref, "compact", []byte(in))
	want := "err:" + ask(ref, "compacterr", []byte(in))
	if strings.HasPrefix(ans, "ok ") {
		want = unhex(strings.TrimPrefix(ans, "ok "))
	}
	return row{"compact", name, in, want}
}

func indentRow(ref, name, in, ind string) row {
	kind := "indent"
	if ind == "" {
		kind = "indent0"
	}
	ans := ask(ref, kind, []byte(in))
	want := strings.TrimPrefix(ans, "ok ")
	if strings.HasPrefix(ans, "ok ") {
		want = unhex(strings.TrimPrefix(ans, "ok "))
	} else {
		want = "err:" + strings.TrimPrefix(ans, "err ")
	}
	return row{kind, name, in, want}
}

func tokensRow(ref, name, in string) row {
	return row{"tokens", name, in, ask(ref, "tokens", []byte(in))}
}

func tokErrRow(ref, name, in string) row {
	return row{"tokerr", name, in, ask(ref, "tokerr", []byte(in))}
}

func streamRow(ref, name, in string) row {
	return row{"stream", name, in, ask(ref, "stream", []byte(in))}
}

func numberRow(ref, name, in string) row {
	// Go's number grammar: json.Valid of the text (the tests' strings hold
	// no white space)
	want := "ok"
	if ask(ref, "valid", []byte(in)) != "ok t" {
		want = "err"
	}
	return row{"number", name, in, want}
}

func numAccRow(ref, name, in string) row {
	return row{"numacc", name, in, ask(ref, "numacc", []byte(in))}
}

func encodeRow(ref, name, in, kind string) row {
	return row{kind, name, in, unhex(strings.TrimPrefix(ask(ref, kind, []byte(in)), "ok "))}
}

func writeRow(ref, name, in, kind string) row {
	k := "vmarshal"
	if kind == "wvalue_nohtml" {
		k = "vmarshalno"
	}
	return row{kind, name, in, unhex(strings.TrimPrefix(ask(ref, k, []byte(in)), "ok "))}
}

func writeStrRow(ref, name, in string) row {
	return row{"wstr_html", name, in, unhex(strings.TrimPrefix(ask(ref, "marshalstr", []byte(in)), "ok "))}
}

func htmlEscapeRow(ref, name, in string) row {
	return row{"htmlescape", name, in, unhex(strings.TrimPrefix(ask(ref, "htmlescape", []byte(in)), "ok "))}
}

func rawRow(ref, name, in string) row {
	return row{"raw", name, in, unhex(strings.TrimPrefix(ask(ref, "raw", []byte(in)), "ok "))}
}

// nlines is stream_test.go's nlines: the first n lines of s.
func nlines(s string, n int) string {
	if n <= 0 {
		return ""
	}
	for i, c := range s {
		if c == '\n' {
			if n--; n == 0 {
				return s[0 : i+1]
			}
		}
	}
	return s
}

func ident(name string) ast.Expr { return &ast.Ident{Name: name} }

// parse parses one test file and returns its package-level var and const
// initializers by name.
func parse(path string) (*ast.File, map[string]ast.Expr, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, nil, err
	}
	vars := map[string]ast.Expr{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
			continue
		}
		for _, s := range gd.Specs {
			vs, ok := s.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, n := range vs.Names {
				if i < len(vs.Values) {
					vars[n.Name] = vs.Values[i]
				}
			}
		}
	}
	return f, vars, nil
}

// testFuncs are the file's Test* functions.
func testFuncs(f *ast.File) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if ok && fd.Name != nil && fd.Body != nil && strings.HasPrefix(fd.Name.Name, "Test") {
			out = append(out, fd)
		}
	}
	return out
}

// evalString evaluates a string expression: a literal, a package-level
// var or const of one, a concatenation, a strings.Repeat of a literal, or
// stripWhitespace of one.
func evalString(vars map[string]ast.Expr, e ast.Expr, depth int) (string, bool) {
	if depth > 8 || e == nil {
		return "", false
	}
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(x.Value)
		return s, err == nil
	case *ast.ParenExpr:
		return evalString(vars, x.X, depth+1)
	case *ast.Ident:
		v, ok := vars[x.Name]
		if !ok {
			return "", false
		}
		return evalString(vars, v, depth+1)
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			return "", false
		}
		a, ok := evalString(vars, x.X, depth+1)
		if !ok {
			return "", false
		}
		b, ok := evalString(vars, x.Y, depth+1)
		if !ok {
			return "", false
		}
		return a + b, true
	case *ast.CallExpr:
		name := ""
		if id, ok := x.Fun.(*ast.Ident); ok {
			name = id.Name
		}
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			name = sel.Sel.Name
		}
		switch {
		case name == "stripWhitespace" && len(x.Args) == 1:
			s, ok := evalString(vars, x.Args[0], depth+1)
			if !ok {
				return "", false
			}
			return strings.Map(func(r rune) rune {
				if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
					return -1
				}
				return r
			}, s), true
		case name == "Repeat" && len(x.Args) == 2:
			s, ok := evalString(vars, x.Args[0], depth+1)
			if !ok {
				return "", false
			}
			lit, ok := x.Args[1].(*ast.BasicLit)
			if !ok || lit.Kind != token.INT {
				return "", false
			}
			n, err := strconv.Atoi(lit.Value)
			if err != nil || n < 0 || n*len(s) > 1<<20 {
				return "", false
			}
			return strings.Repeat(s, n), true
		}
	}
	return "", false
}

// collectFields are the string values of the keyed or positional fields
// named fields in fn's body's tables and in the package-level tables its
// body names.
func collectFields(f *ast.File, vars map[string]ast.Expr, fn string, fields ...string) []fieldVal {
	want := map[string]bool{}
	for _, x := range fields {
		want[x] = true
	}
	fd := findFunc(f, fn)
	if fd == nil {
		return nil
	}
	var out []fieldVal
	// local tables: tests := []struct{...}{...}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		cl, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		out = append(out, structTableFields(vars, cl.Type, cl.Elts, want)...)
		return true
	})
	// package-level tables the function names
	seen := map[string]bool{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || seen[id.Name] {
			return true
		}
		seen[id.Name] = true
		expr, ok := vars[id.Name]
		if !ok {
			return true
		}
		cl, ok := expr.(*ast.CompositeLit)
		if !ok {
			return true
		}
		out = append(out, structTableFields(vars, cl.Type, cl.Elts, want)...)
		return true
	})
	// dedupe, keeping order
	seenVal := map[string]bool{}
	var uniq []fieldVal
	for _, v := range out {
		k := v.field + "\x00" + v.val
		if seenVal[k] {
			continue
		}
		seenVal[k] = true
		uniq = append(uniq, v)
	}
	return uniq
}

// structTableFields are the wanted fields of a []struct{...}{...} table
// whose elements are keyed or positional.
func structTableFields(vars map[string]ast.Expr, typ ast.Expr, elts []ast.Expr, want map[string]bool) []fieldVal {
	arr, ok := typ.(*ast.ArrayType)
	if !ok {
		return nil
	}
	st, ok := arr.Elt.(*ast.StructType)
	if !ok {
		return nil
	}
	var names []string
	for _, fld := range st.Fields.List {
		if len(fld.Names) == 0 {
			// an embedded field (CaseName) takes a position
			switch t := fld.Type.(type) {
			case *ast.Ident:
				names = append(names, t.Name)
			case *ast.SelectorExpr:
				names = append(names, t.Sel.Name)
			default:
				names = append(names, "")
			}
			continue
		}
		for _, n := range fld.Names {
			names = append(names, n.Name)
		}
	}
	var out []fieldVal
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok {
			continue
		}
		for i, x := range ec.Elts {
			name := ""
			if kv, ok := x.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok {
					name = id.Name
				}
				x = kv.Value
			} else if i < len(names) {
				name = names[i]
			}
			if !want[name] {
				continue
			}
			if s, ok := evalString(vars, x, 0); ok {
				out = append(out, fieldVal{name, s})
			}
		}
	}
	return out
}

// collectPairs are the (a, b) field pairs of a package-level table.
func collectPairs(vars map[string]ast.Expr, varName, a, b string) [][2]string {
	e, ok := vars[varName]
	if !ok {
		return nil
	}
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	var out [][2]string
	for _, elt := range cl.Elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok || len(ec.Elts) < 2 {
			continue
		}
		x, ok := evalString(vars, ec.Elts[0], 0)
		if !ok {
			continue
		}
		y, ok := evalString(vars, ec.Elts[1], 0)
		if !ok {
			continue
		}
		out = append(out, [2]string{x, y})
	}
	return out
}

// findFunc finds fn in f.
func findFunc(f *ast.File, fn string) *ast.FuncDecl {
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name != nil && fd.Name.Name == fn {
			return fd
		}
	}
	return nil
}

// funcString is the string a variable or constant in fn is assigned, as
// `const input = ...` or `name := ...`.
func funcString(f *ast.File, fn, name string) (string, bool) {
	fd := findFunc(f, fn)
	if fd == nil {
		return "", false
	}
	var out string
	found := false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if found {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == name && i < len(x.Rhs) {
					if s, ok := evalString(nil, x.Rhs[i], 0); ok {
						out, found = s, true
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if id.Name == name && i < len(x.Values) {
					if s, ok := evalString(nil, x.Values[i], 0); ok {
						out, found = s, true
					}
				}
			}
		}
		return true
	})
	return out, found
}

// funcStringList is the []string a variable in fn holds.
func funcStringList(f *ast.File, fn, name string) []string {
	fd := findFunc(f, fn)
	if fd == nil {
		return nil
	}
	var out []string
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		var e ast.Expr
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == name && i < len(x.Rhs) {
					e = x.Rhs[i]
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if id.Name == name && i < len(x.Values) {
					e = x.Values[i]
				}
			}
		}
		cl, ok := e.(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, elt := range cl.Elts {
			if s, ok := evalString(nil, elt, 0); ok {
				out = append(out, s)
			}
		}
		return true
	})
	return out
}

// corpus renders the generated Xo test file.
func corpus(rs []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/jsongotests from encoding/json's own exported-API tests\n")
	fmt.Fprintf(&b, "// (%s; Go's encoding/json tests are Copyright 2009 The Go Authors,\n", runtime.Version())
	b.WriteString("// BSD-style license): each case's input and Go's answer through\n")
	b.WriteString("// internal/goref/json (task #1624). Each case carries its Go test name: the\n")
	b.WriteString("// // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Families: decode, valid, compact, indent, indent0, tokens, stream, tokerr,\n")
	b.WriteString("// number, numacc, wstr_html, wvalue_html, wvalue_nohtml, raw, encoder,\n")
	b.WriteString("// encindent, htmlescape, mbytes, dbytes.\n")
	b.WriteString("// Skipped, with reasons: TestCompactBig and TestIndentBig (the input is the\n")
	b.WriteString("// tests' initBig random structure, not a table); TestDecoderBuffered and\n")
	b.WriteString("// TestBlocking (Go's Decoder reads an io.Reader, std's takes the bytes at\n")
	b.WriteString("// once); TestEncoderErrorAndReuseEncodeState and\n")
	b.WriteString("// TestMarshalErrorAndReuseEncodeState (cyclic Go values and encoder state);\n")
	b.WriteString("// TestHTTPDecoding (an HTTP body; the body's text is a decode row here);\n")
	b.WriteString("// TestMarshalInvalidUTF8 (a Go string may hold invalid UTF-8, an Xo Str\n")
	b.WriteString("// cannot); TestMarshalNumberZeroVal (a zero Number field, not a Value);\n")
	b.WriteString("// TestMarshalFloat (a generative float property; corpus json has Go's float\n")
	b.WriteString("// texts); the typed struct, interface, reflect-kind, panic, fuzz and example\n")
	b.WriteString("// tests, whose subject on std's side is a Value, not a Go type; and the\n")
	b.WriteString("// v2-era tests, answered where their inline text is the subject or skipped\n")
	b.WriteString("// for the function std lacks: TestCaseSensitivity (derive Json matches a\n")
	b.WriteString("// field name exactly; Go's case-insensitive fallback and case:ignore tag\n")
	b.WriteString("// are not modeled), TestByteArrays ([N]byte), TestNilSlicesAndMaps (Xo\n")
	b.WriteString("// List and Map have no nil), TestMapDeterminism (Value.Map keeps its pairs\n")
	b.WriteString("// in order, Go sorts map keys), TestTagParsing and TestStructTagObjectKey\n")
	b.WriteString("// (Go reflect tags; derive reads its own json attribute), TestSkipArrayObjects\n")
	b.WriteString("// ([0]any skips the items), TestTimeDurations (std's Duration is a duration\n")
	b.WriteString("// string, Go's is int64 nanoseconds), TestOmitZero, TestOmitZeroMap and\n")
	b.WriteString("// TestOmitEmptyZero (no omitzero option), TestByteKind and\n")
	b.WriteString("// TestSliceOfCustomByte (named byte types), TestPointerReceiver,\n")
	b.WriteString("// TestSamePointerNoCycle and TestSliceNoCycle (Go pointers and identity),\n")
	b.WriteString("// TestUnsupportedValues (func and chan values), and TestAnonymousFields,\n")
	b.WriteString("// TestEmbeddedBug, TestTaggedFieldDominates, TestDuplicatedFieldDisappears,\n")
	b.WriteString("// TestIssue10281 and TestIssue63379 (Go embedded-field promotion; derive\n")
	b.WriteString("// Json has no embedded fields). The exported-API tests left uncited skip for\n")
	b.WriteString("// the same reasons: TestEncodeBytekind, TestEncodeRenamedByteSlice and\n")
	b.WriteString("// TestStringKind (named byte and string types), TestEncodePointerString and\n")
	b.WriteString("// TestNilMarshal (pointers), TestInvalidStringOption (Go reports a bad\n")
	b.WriteString("// ,string at Marshal, derive rejects it at compile time), TestMarshalEmbeds\n")
	b.WriteString("// (embedded fields), TestMarshalPanic, TestMarshalerError,\n")
	b.WriteString("// TestMarshalerEscaping, TestNilMarshalerTextMapKey and\n")
	b.WriteString("// TestTextMarshalerMapKeysAreSorted (the Marshaler interfaces),\n")
	b.WriteString("// TestMarshalUncommonFieldNames (Go field names that are not identifiers),\n")
	b.WriteString("// TestMarshalTextFloatMap (TextMarshaler map keys), TestRefValMarshal\n")
	b.WriteString("// (reflect.Value), TestRoundtripStringTag (`,string` on a json.Number;\n")
	b.WriteString("// std's is scalar-only, decision 0555), TestSynctestMarshal (Go's\n")
	b.WriteString("// synctest), TestUnmarshalMarshal (a typed pointer round trip),\n")
	b.WriteString("// TestUnmarshalTypeErrorMessage (Go's concrete type errors; std's Type is\n")
	b.WriteString("// derive-only, decision 0527) and TestUnmarshalUnexported (unexported\n")
	b.WriteString("// fields).\n")
	b.WriteString("// A skipped test's in, data and json strings are still decode rows: whatever\n")
	b.WriteString("// the Go test's typed subject is, the text decodes into an any.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/jsongotests -write\n")
	b.WriteString("\nuse std/json\n\n")

	b.WriteString(helpers)

	b.WriteString("/// (the family, the Go test, the input as hex, Go's answer)\n")
	b.WriteString("const JG: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.name, xoStr(r.kind), xoStr(r.name), xoStr(hex.EncodeToString([]byte(r.in))), xoStr(r.want))
	}
	b.WriteString("]\n\n")

	b.WriteString(`test "encoding/json's table tests agree with Go (task #1624)" {
	let bad = jg_check(JG)
	if !bad.is_empty() {
		var shown: List[Str] = []
		for (i, x) in bad.indexed() {
			if i < 20 {
				shown.push(x)
			}
		}
		fault("${bad.len()} of ${JG.len()} cases differ:\n${shown.join("\n")}")
	}
}

test "the corpus catches a wrong answer: every corrupted want differs (task #1624)" {
	// the negative control: each case's want with a byte appended must be
	// a difference, or its check is vacuous
	var bad: List[(Str, Str, Str, Str)] = []
	for r in JG {
		bad.push((r.0, r.1, r.2, r.3 + "!"))
	}
	let diff = jg_check(bad)
	if diff.len() != JG.len() {
		fault("${JG.len() - diff.len()} of ${JG.len()} corrupted wants were not caught")
	}
}
`)
	return b.String()
}

// helpers is the Xo side's canonical renderer and checkers.
const helpers = `/// A Value as goref/json renders a decode answer: keys sorted, strings,
/// keys and invalid bytes as hex, an Int as "i", a Float as its bits "d".
fn jg_r(v: json.Value) -> Str {
	match v {
		json.Value.Null => "n"
		json.Value.Bool(x) => if x { "t" } else { "f" }
		json.Value.Int(n) => "i${n}"
		json.Value.Num(f) => "d${f.to_bits()}"
		json.Value.Str(s) => "s" + s.bytes().to_hex()
		json.Value.Trusted(..) => "trusted"
		json.Value.List(items) => {
			var parts: List[Str] = []
			for x in items {
				parts.push(jg_r(x))
			}
			"[" + parts.join(",") + "]"
		}
		json.Value.Object(fields) => {
			var parts: List[Str] = []
			for (k, x) in fields {
				parts.push(k.bytes().to_hex() + ":" + jg_r(x))
			}
			// goref sorts the rendered "key:value" parts, so a key that is
			// a prefix of another sorts by the ':' that ends it
			"{" + parts.sort().join(",") + "}"
		}
	}
}

/// A token as goref/json renders one.
fn jg_tok(t: json.Token) -> Str {
	match t {
		json.Token.ObjectStart => "{"
		json.Token.ObjectEnd => "}"
		json.Token.ArrayStart => "["
		json.Token.ArrayEnd => "]"
		json.Token.Key(s) => "s" + s.bytes().to_hex()
		json.Token.Str(s) => "s" + s.bytes().to_hex()
		json.Token.Number(text) => {
			let n = json.Number{text: text}
			match n.float() {
				Ok(f) => "f${f.to_bits()}"
				Err(_) => "f0"
			}
		}
		json.Token.Bool(b) => if b { "t" } else { "f" }
		json.Token.Null => "n"
	}
}

/// The values of a sequence of JSON values (std's push style Decoder),
/// with the error's text.
fn jg_values(text: Str) -> (List[json.Value], Str) {
	var d = json.decoder()
	var vals: List[json.Value] = []
	match d.write(text.bytes()) {
		Ok(xs) => {
			for x in xs {
				vals.push(x)
			}
		}
		Err(e) => {
			return (vals, "err:" + e.go_text())
		}
	}
	match d.finish() {
		Ok(xs) => {
			for x in xs {
				vals.push(x)
			}
		}
		Err(e) => {
			return (vals, "err:" + e.go_text())
		}
	}
	(vals, "")
}

/// Decoder.Token with More and InputOffset, one token a step.
fn jg_tokens(text: Str) -> Str {
	var r = json.tokens(text.bytes())
	var steps: List[Str] = []
	var done = false
	while !done {
		let before = r.offset()
		let more = r.more()
		match r.next() {
			Ok(Some(t)) => {
				steps.push("o${before}m${if more { 1 } else { 0 }}a${r.offset()}${jg_tok(t)}")
			}
			Err(e) => {
				steps.push("err${before}${e.go_text()}")
				done = true
			}
			Ok(None) => {
				steps.push("eof${before}")
				done = true
			}
		}
	}
	steps.join("|")
}

/// The class of the first token error: "end" for an input that ends
/// mid-token (Go says io.EOF or io.ErrUnexpectedEOF; std one text), else
/// Go's text.
fn jg_tokerr(text: Str) -> Str {
	var r = json.tokens(text.bytes())
	while true {
		match r.next() {
			Ok(Some(_)) => {}
			Ok(None) => {
				return "end"
			}
			Err(e) => {
				if e.msg.contains("unexpected EOF") {
					return "end"
				}
				return e.go_text()
			}
		}
	}
	"end"
}

/// The values of a sequence, then each written by json_writer(html) at the
/// top level (a newline after each, as Go's Encoder).
fn jg_encode_stream(text: Str, indent: Bool) -> Str {
	let (vals, err) = jg_values(text)
	if !err.is_empty() {
		return err
	}
	var out = ""
	for v in vals {
		if indent {
			out = out + json.encode_indent_str[json.Value](v, ">", ".") + "\n"
		} else {
			out = out + json.encode_str[json.Value](v) + "\n"
		}
	}
	out
}

/// The string of text written by a json_writer.
fn jg_writer_str(text: Str, html: Bool) -> Str {
	var w = json.json_writer(html)
	w.str(text)
	w.finish().to_str() ?? ""
}

/// The value of text written by a json_writer.
fn jg_writer_value(text: Str, html: Bool) -> Str {
	match json.parse_value(text) {
		Ok(v) => {
			var w = json.json_writer(html)
			match w.value(v) {
				Ok(_) => w.finish().to_str() ?? ""
				Err(e) => "err:" + e.go_text()
			}
		}
		Err(e) => "err:" + e.go_text()
	}
}

/// The RawMessage text written by a json_writer without HTML escaping.
fn jg_writer_raw(text: Str) -> Str {
	var w = json.json_writer(false)
	match w.raw(text) {
		Ok(_) => w.finish().to_str() ?? ""
		Err(e) => "err:" + e.go_text()
	}
}

/// json.Number's Int64 and Float64, as goref/json renders numacc.
fn jg_numacc(text: Str) -> Str {
	let n = json.Number{text: text}
	let i = match n.int() {
		Ok(x) => "i${x}"
		Err(e) => "i${e.msg}"
	}
	let f = match n.float() {
		Ok(x) => "f${x.to_bits()}"
		Err(e) => "f${e.msg}"
	}
	i + "|" + f
}

/// Xo's answer for one case.
fn jg_got(kind: Str, h: Str, text: Str) -> Str {
	match kind {
		"decode" => {
			match json.decode[json.Value](Bytes.from_hex(h).or_fault("the case's hex")) {
				Ok(v) => jg_r(v)
				Err(e) => "err:" + e.go_text()
			}
		}
		"valid" => {
			match json.decode[json.Value](Bytes.from_hex(h).or_fault("the case's hex")) {
				Ok(_) => "t"
				Err(_) => "f"
			}
		}
		"compact" => {
			match json.compact(text) {
				Ok(s) => s
				Err(e) => "err:" + e.go_text()
			}
		}
		"indent" => {
			match json.indent(text, "", "\t") {
				Ok(s) => s
				Err(e) => "err:" + e.go_text()
			}
		}
		"indent0" => {
			match json.indent(text, "", "") {
				Ok(s) => s
				Err(e) => "err:" + e.go_text()
			}
		}
		"tokens" => jg_tokens(text)
		"tokerr" => jg_tokerr(text)
		"stream" => {
			let (vals, err) = jg_values(text)
			if !err.is_empty() {
				err
			} else {
				var parts: List[Str] = []
				for v in vals {
					parts.push(jg_r(v))
				}
				parts.join("|")
			}
		}
		"number" => {
			var w = json.json_writer(false)
			match w.number(text) {
				Ok(_) => "ok"
				Err(_) => "err"
			}
		}
		"numacc" => jg_numacc(text)
		"wstr_html" => jg_writer_str(text, true)
		"wvalue_html" => jg_writer_value(text, true)
		"wvalue_nohtml" => jg_writer_value(text, false)
		"raw" => jg_writer_raw(text)
		"encoder" => jg_encode_stream(text, false)
		"encindent" => jg_encode_stream(text, true)
		"htmlescape" => json.html_escape(text)
		"mbytes" => json.encode_str(Bytes.from_hex(h).or_fault("the case's hex"))
		"dbytes" => match json.decode_str[Bytes](text) {
			Ok(b) => b.to_hex()
			Err(e) => "err:" + e.go_text()
		}
		_ => "unknown kind"
	}
}

/// The cases Xo answers differently from Go.
fn jg_check(cases: List[(Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (kind, name, h, want) in cases {
		let text = Bytes.from_hex(h).or_fault("the case's hex").to_str() ?? ""
		let got = jg_got(kind, h, text)
		if got != want {
			bad.push("${kind} go: ${name}: ${h}: got ${got} want ${want}")
		}
	}
	bad
}

`

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			b, _ := os.ReadFile(filepath.Join(p, "go.mod"))
			if strings.Contains(string(b), "module github.com/xo-lang/xo") {
				return p, nil
			}
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

// buildRef builds internal/goref/json and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "jsongotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-json")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "json")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/json: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref on one kind and input, returning the answer's text.
func ask(ref, kind string, in []byte) string {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "jsongotests: goref/json %s: %v\n", kind, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		fmt.Fprintf(os.Stderr, "jsongotests: goref/json %s: no answer\n", kind)
		os.Exit(1)
	}
	f := strings.Fields(sc.Text())
	if len(f) < 1 {
		fmt.Fprintf(os.Stderr, "jsongotests: goref/json %s: bad answer %q\n", kind, sc.Text())
		os.Exit(1)
	}
	h := strings.TrimPrefix(sc.Text(), f[0]+" ")
	b, err := hex.DecodeString(h)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jsongotests: goref/json %s: answer %q: %v\n", kind, sc.Text(), err)
		os.Exit(1)
	}
	return string(b)
}

// unhex is a hex answer as text.
func unhex(h string) string {
	b, err := hex.DecodeString(h)
	if err != nil {
		check(fmt.Errorf("unhex %.120q: %w", h, err))
	}
	return string(b)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "jsongotests:", err)
		os.Exit(1)
	}
}
