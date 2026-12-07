// Command tomlgotests writes the corpus that runs github.com/pelletier/go-toml/v2's
// own test documents through std/toml (task #1616): every TOML document an
// exported-API test holds, its decode answer from go-toml (through
// internal/goref/toml, kind decode: "err N" or the JSON), and for each
// document go-toml decodes, its re-encode (kind encode: the TOML text or
// "err"). The corpus is internal/stdtest/testdata/corpus/tomlgotests,
// which TestStdCorpora runs on every backend.
//
//	go run ./scripts/tomlgotests          # print the corpus
//	go run ./scripts/tomlgotests -write   # write it
//
// The answer comparison is canonical: a JSON value renders as t_n, t_f, a
// number n<int> or f<float64 bits>, a string s<hex>, lists in order and
// objects with keys sorted (the style internal/stdtest/testdata/corpus/tomltest
// uses), so key order and 1 vs 1.0 do not matter, and an error is its line.
//
// A candidate is a string literal of a Test* function of the files below,
// valid UTF-8, up to 32 KiB, holding = or [ (a document), that go-toml
// either decodes or refuses with a DecodeError position. Each case line
// carries its Go test name (the // go: TestName citation scripts/gotestparity
// counts).
//
// Skipped, with reasons:
//
//	TestIssue710's documents                             go-toml's any decode holds a toml.LocalTime, whose
//	                                                    text truncates fractional seconds to its precision; std
//	                                                    keeps the document's RFC 3339 text, as spec/std.md 19
//	                                                    says, so the value models differ, not the parse
//	documents holding inf or nan                         std/toml's to_json is a JSON text, which cannot
//	                                                    hold a non-finite float (json.encode writes null),
//	                                                    and it refuses the document; go-toml's Unmarshal
//	                                                    into any holds +Inf, -Inf and NaN (TestMarshalFloats)
//	toml_testgen_support_test.go                       testgenInvalid's helper, no Test functions
//	                                                   (toml_testgen_test.go's documents are in
//	                                                   since task #1651: they cite the
//	                                                   TestTOMLTest_* names the frozen corpus
//	                                                   tomltest's rows stand for)
//	localtime_test.go and the LocalDate, LocalTime, LocalDateTime tests
//	                                                    go-toml's local date and time values; std
//	                                                    keeps the document's RFC 3339 text as a
//	                                                    Str (spec/std.md 19), no local value type
//	Encoder option and struct-tag tests               Go structs and EncoderOptions, not documents
//	unmarshaler_internal_test.go, audit_flags_test.go   tests of unexported internals
//	fuzz_test.go                                        fuzz targets, no documents
//	example_*_test.go                                   runnable examples
//	TestUnmarshalRichDocIntoNamedKeyMap                 reads benchmark/benchmark.toml from disk, no literal
//	the local time and date tests (TestLocalDate_String,   go-toml's toml.LocalDate, LocalTime and
//	TestLocalDate_MarshalText, TestLocalDate_UnmarshalMarshalText,   LocalDateTime are Go types; std/toml
//	TestLocalTime_*, TestLocalDateTime_*)                  keeps a document's RFC 3339 text (spec 19)
//	TestMarshalTextMarshaler_*, TestMarshalerInterface*,   Go interfaces and error types on Go values;
//	TestEncodeToBrokenWriter, TestDecodeReaderError,        std's encoder writes from a json.Value
//	TestDecoderReadError, TestMarshalElementErrors,
//	TestMarshalRootErrors, TestMarshalNestedTableValueError,
//	TestMarshalInlineTableKeyError, TestMarshalOmitemptyUncommonKind,
//	TestMarshalUint64Overflow, TestMarshalMapKeysMore,
//	TestMarshalStringEscapes, TestEncoderOmitzero*
//	TestDecodeError_Accessors, TestAuditDecodeErrorTypes    DecodeError's accessors and types
//	TestUnmarshalInvalidTarget                             Go target types
//	TestKeyLocationEmptyKeyPanics                          a panic
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	modPath = "github.com/pelletier/go-toml/v2"
	version = "v2.4.3"
)

// testFiles are the exported-API test files whose documents make the
// corpus, and why each is in.
var testFiles = map[string]string{
	"unmarshaler_test.go":            "Unmarshal and Decoder into any, maps and structs",
	"decode_test.go":                 "Decode into a struct",
	"strict_test.go":                 "Decoder.DisallowUnknownFields's documents",
	"localtime_test.go":              "local date and time values",
	"marshaler_test.go":              "Marshal and Encoder examples",
	"marshaler_raw_test.go":          "Marshaler interfaces' raw values",
	"compliance_corners_test.go":     "the compliance suite's corner documents",
	"unmarshaler_astgeneric_test.go": "decoding into interface-typed fields",
	"errors_test.go":                 "DecodeError's documents and positions",
	"fast_test.go":                   "a simple document; its other tests are reflect-type tables",
	"toml_testgen_test.go":           "toml-test ref v2.1.0's generated invalid and valid documents (task #1651)",
}

// fileDocs are whole documents a test reads from a file of the module.
var fileDocs = []struct{ file, test string }{
	{"benchmark/benchmark.toml", "TestUnmarshalRichDocIntoNamedKeyMap"},
}

// negZero reports whether a compact JSON text holds the number token -0.
func negZero(b []byte) bool {
	s := string(b)
	for _, p := range []string{":-0,", ":-0}", "[-0,", "[-0]"} {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// kase is one document and the Go test that holds it.
type kase struct {
	name string
	doc  string
}

// decCase is one document, its Go test and go-toml's decode answer.
type decCase struct {
	name, doc, want string
}

// encCase is one decoded document's JSON, its Go test and go-toml's
// Marshal text.
type encCase struct {
	name, json, want string
}

func main() {
	write := flag.Bool("write", false, "write the corpus file (else print it)")
	flag.Parse()
	dir, err := moduleDir(modPath, version)
	check(err)
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)

	ks := documents(dir, ref)
	for _, fd := range fileDocs {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(fd.file)))
		if err != nil {
			fmt.Fprintf(os.Stderr, "tomlgotests: %s: %v\n", fd.file, err)
			continue
		}
		ks = append(ks, kase{name: fd.test, doc: string(b)})
	}
	fmt.Fprintf(os.Stderr, "tomlgotests: %d documents from %d files\n", len(ks), len(testFiles))

	// decode answers, and each decoded document's re-encode
	var decs []decCase
	var encs []encCase
	skippedNegZero := 0
	for _, k := range ks {
		ans := ask(ref, "decode", []byte(k.doc))
		if ans == nil {
			continue
		}
		decs = append(decs, decCase{name: k.name, doc: k.doc, want: canonAnswer(string(ans))})
		if strings.HasPrefix(string(ans), "err") || !json.Valid(ans) {
			continue
		}
		if negZero(ans) {
			// the JSON intermediate writes a negative zero as -0, and
			// go-toml's JSON -> any conversion reads that as integer 0
			// where std/toml's Value keeps the Float: the document's own
			// negative zero is the decode row's (TestTOMLTest_Valid_Float_Zero)
			skippedNegZero++
			continue
		}
		out := ask(ref, "encode", ans)
		if out != nil {
			encs = append(encs, encCase{name: k.name, json: string(ans), want: string(out)})
		}
	}
	sort.Slice(decs, func(i, j int) bool {
		if decs[i].name != decs[j].name {
			return decs[i].name < decs[j].name
		}
		return decs[i].doc < decs[j].doc
	})
	sort.Slice(encs, func(i, j int) bool {
		if encs[i].name != encs[j].name {
			return encs[i].name < encs[j].name
		}
		return encs[i].json < encs[j].json
	})

	text := corpus(decs, encs)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "tomlgotests", "tomlgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "tomlgotests: wrote %s (%d decode, %d encode, %d negative-zero encodes skipped)\n", p, len(decs), len(encs), skippedNegZero)
		return
	}
	os.Stdout.WriteString(text)
}

// documents reads the test files: each Test* function's TOML-looking
// strings, deduplicated by (test, text) so every test that holds a document
// cites it (scripts/gotestparity matches a test to its citations), that the
// reference decodes or refuses with a position. The classification asks
// internal/goref/toml, so the generator needs no go-toml import of its own.
func documents(dir, ref string) []kase {
	var out []kase
	seen := map[string]bool{}
	names := make([]string, 0, len(testFiles))
	for n := range testFiles {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "tomlgotests: %s: %v\n", n, err)
			continue
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Name == nil || !strings.HasPrefix(fd.Name.Name, "Test") || fd.Body == nil {
				continue
			}
			ast.Inspect(fd, func(x ast.Node) bool {
				lit, ok := x.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil || !utf8.ValidString(s) || len(s) == 0 || len(s) > 32<<10 {
					return true
				}
				if n != "toml_testgen_test.go" && !strings.ContainsAny(s, "=[") {
					// toml_testgen_test.go's functions hold one document each,
					// however short ("1.1\n" or "1\n" is an invalid key)
					return true
				}
				ans := ask(ref, "decode", []byte(s))
				if ans == nil || !(json.Valid(ans) || (strings.HasPrefix(string(ans), "err ") && !strings.HasSuffix(string(ans), " 0"))) {
					return true
				}
				if fd.Name.Name == "TestIssue710" {
					// a local time's fractional digits: go-toml's value truncates
					// them to its precision; std keeps the document's text
					return true
				}
				if string(ask(ref, "nonfinite", []byte(s))) == "yes" {
					// std/toml's to_json is a JSON text, which cannot hold a
					// non-finite float, and refuses the document
					return true
				}
				if seen[fd.Name.Name+"\x00"+s] {
					return true
				}
				seen[fd.Name.Name+"\x00"+s] = true
				out = append(out, kase{name: fd.Name.Name, doc: s})
				return true
			})
		}
	}
	return out
}

// canonAnswer is a goref decode answer: an error as it is, JSON rendered
// canonically.
func canonAnswer(ans string) string {
	if !json.Valid([]byte(ans)) {
		return ans
	}
	d := json.NewDecoder(strings.NewReader(ans))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return ans
	}
	var b strings.Builder
	canon(&b, v)
	return b.String()
}

// canon writes v in the corpus's canonical form: keys sorted, numbers by
// value (an integral one as n<int>, else f<bits>), strings as s<hex>.
func canon(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("t")
		} else {
			b.WriteString("f")
		}
	case string:
		b.WriteString("s")
		b.WriteString(hex.EncodeToString([]byte(x)))
	case json.Number:
		if n, err := x.Int64(); err == nil && !strings.ContainsAny(x.String(), ".eE") {
			fmt.Fprintf(b, "n%d", n)
			return
		}
		f, _ := x.Float64()
		if f == float64(int64(f)) && f > -9.2e18 && f < 9.2e18 {
			fmt.Fprintf(b, "n%d", int64(f))
			return
		}
		fmt.Fprintf(b, "f%d", int64(math.Float64bits(f)))
	case []any:
		b.WriteString("[")
		for i, y := range x {
			if i > 0 {
				b.WriteString(",")
			}
			canon(b, y)
		}
		b.WriteString("]")
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("{")
		for i, k := range keys {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(hex.EncodeToString([]byte(k)))
			b.WriteString(":")
			canon(b, x[k])
		}
		b.WriteString("}")
	default:
		fmt.Fprintf(b, "?%v", x)
	}
}

// corpus renders the generated Xo test file.
func corpus(decs []decCase, encs []encCase) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/tomlgotests from github.com/pelletier/go-toml/v2 " + version + "'s own test files\n")
	b.WriteString("// (MIT): every TOML document an exported-API test holds, go-toml's decode answer\n")
	b.WriteString("// (through internal/goref/toml, kind decode; canonical as tomltest's t_ helpers),\n")
	b.WriteString("// and for each document go-toml decodes, its re-encode (kind encode).\n")
	b.WriteString("// Each case carries its Go test name: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   TestIssue710's documents: go-toml's any decode holds a toml.LocalTime whose text\n")
	b.WriteString("//     truncates fractional seconds; std keeps the document's RFC 3339 text (spec 19)\n")
	b.WriteString("//   documents holding inf or nan: std/toml's to_json is a JSON text, which cannot\n")
	b.WriteString("//     hold a non-finite float (json.encode writes null), and refuses the document;\n")
	b.WriteString("//     go-toml's Unmarshal into any holds +Inf, -Inf and NaN (TestMarshalFloats)\n")
	b.WriteString("//   toml_testgen_support_test.go: testgenInvalid's helper, no Test functions;\n")
	b.WriteString("//     toml_testgen_test.go's documents and their TestTOMLTest_* names are in since\n")
	b.WriteString("//     task #1651\n")
	b.WriteString("//   encode rows whose JSON intermediate holds -0: go-toml's JSON to any reads it as\n")
	b.WriteString("//     integer 0 where std/toml keeps the Float (the document's own negative zero is\n")
	b.WriteString("//     the decode row's, TestTOMLTest_Valid_Float_Zero)\n")
	b.WriteString("//   TestTOMLTest_Invalid_Tests_Invalid_Encoding_BadUtf8InString{,Literal}: the\n")
	b.WriteString("//     document is not UTF-8, and std/toml's parse takes a Str\n")
	b.WriteString("//   TestLocalDate_*, TestLocalTime_*, TestLocalDateTime_* (10): go-toml's local\n")
	b.WriteString("//     date and time types' String and MarshalText; std/toml holds a TOML local\n")
	b.WriteString("//     date or time as a json.Value/Time, not as a Go type with those methods\n")
	b.WriteString("//   TestAuditEncoderOptionMatrix, TestMarshalerInterfaceErrorPropagation,\n")
	b.WriteString("//     TestMarshalTextMarshaler_*, TestEncoderOmitzeroCustomIsZero*,\n")
	b.WriteString("//     TestMarshalRootErrors, TestMarshalOmitemptyUncommonKind,\n")
	b.WriteString("//     TestMarshalElementErrors, TestMarshalNestedTableValueError,\n")
	b.WriteString("//     TestMarshalInlineTableKeyError (14): Go struct tags and the custom\n")
	b.WriteString("//     Marshaler/TextMarshaler interfaces and their error texts; std/toml encodes\n")
	b.WriteString("//     Xo values by derive and has neither\n")
	b.WriteString("//   TestUnmarshalNumericForms: a Go struct's fields from one document; its values\n")
	b.WriteString("//     are Go types, and the document's forms are covered by the toml_testgen rows\n")
	b.WriteString("//   localtime_test.go and the LocalDate, LocalTime and LocalDateTime tests: go-toml's\n")
	b.WriteString("//     local values; std keeps the document's RFC 3339 text as a Str (spec 19)\n")
	b.WriteString("//   the Encoder option and struct-tag tests: Go structs, not documents\n")
	b.WriteString("//   unmarshaler_internal_test.go, audit_flags_test.go: unexported internals\n")
	b.WriteString("//   fuzz_test.go: fuzz targets; example_*_test.go: runnable examples\n")
	b.WriteString("//   TestUnmarshalRichDocIntoNamedKeyMap: reads benchmark/benchmark.toml, no literal\n")
	b.WriteString("//   the local date and time tests (TestLocalDate_*, TestLocalTime_*, TestLocalDateTime_*):\n")
	b.WriteString("//     go-toml's LocalDate, LocalTime and LocalDateTime are Go types; std/toml keeps\n")
	b.WriteString("//     a document's RFC 3339 text (spec 19)\n")
	b.WriteString("//   the marshaler interface, encoder omitzero, error-type and Go-target tests\n")
	b.WriteString("//     (TestMarshalTextMarshaler_*, TestMarshalerInterface*, TestEncoderOmitzero*,\n")
	b.WriteString("//     TestMarshal*Errors, TestEncodeToBrokenWriter, TestDecodeReaderError,\n")
	b.WriteString("//     TestDecoderReadError, TestMarshalStringEscapes, TestMarshalMapKeysMore,\n")
	b.WriteString("//     TestMarshalUint64Overflow, TestDecodeError_Accessors, TestAuditDecodeErrorTypes,\n")
	b.WriteString("//     TestUnmarshalInvalidTarget, TestKeyLocationEmptyKeyPanics): Go interfaces,\n")
	b.WriteString("//     types and panics, where std's side is a json.Value\n")
	b.WriteString("//   example_*_test.go: runnable examples\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/tomlgotests -write\n")
	b.WriteString("\nuse std/json\nuse std/toml\n\n")
	b.WriteString("/// A value as the corpus compares it: keys sorted, integers and integral\n")
	b.WriteString("/// floats by value, strings as their hex, so key order and 1 vs 1.0 are not\n")
	b.WriteString("/// differences.\n")
	b.WriteString("fn tg_r(v: json.Value) -> Str {\n")
	b.WriteString("\tmatch v {\n")
	b.WriteString("\t\tjson.Value.Null => \"null\"\n")
	b.WriteString("\t\tjson.Value.Bool(x) => if x { \"t\" } else { \"f\" }\n")
	b.WriteString("\t\tjson.Value.Int(n) => \"n${n}\"\n")
	b.WriteString("\t\tjson.Value.Num(f) => {\n")
	b.WriteString("\t\t\tif f == f.floor() && f.abs() < 9.2e18 {\n")
	b.WriteString("\t\t\t\treturn \"n${Int(f)}\"\n")
	b.WriteString("\t\t\t}\n")
	b.WriteString("\t\t\t\"f${f.to_bits()}\"\n")
	b.WriteString("\t\t}\n")
	b.WriteString("\t\tjson.Value.Str(s) => \"s\" + s.bytes().to_hex()\n")
	b.WriteString("\t\tjson.Value.Trusted(..) => \"trusted\"\n")
	b.WriteString("\t\tjson.Value.List(items) => {\n")
	b.WriteString("\t\t\tvar parts: List[Str] = []\n")
	b.WriteString("\t\t\tfor x in items {\n")
	b.WriteString("\t\t\t\tparts.push(tg_r(x))\n")
	b.WriteString("\t\t\t}\n")
	b.WriteString("\t\t\t\"[\" + parts.join(\",\") + \"]\"\n")
	b.WriteString("\t\t}\n")
	b.WriteString("\t\tjson.Value.Object(fields) => {\n")
	b.WriteString("\t\t\tvar parts: List[Str] = []\n")
	b.WriteString("\t\t\tfor (k, x) in fields.sort_by(fn(p) -> Str { p.0 }) {\n")
	b.WriteString("\t\t\t\tparts.push(k.bytes().to_hex() + \":\" + tg_r(x))\n")
	b.WriteString("\t\t\t}\n")
	b.WriteString("\t\t\t\"{\" + parts.join(\",\") + \"}\"\n")
	b.WriteString("\t\t}\n")
	b.WriteString("\t}\n}\n\n")

	b.WriteString("/// (the Go test, the document as hex, go-toml's answer: \"err N\" or the\n")
	b.WriteString("/// canonical value)\n")
	b.WriteString("const TG_DECODE: List[(Str, Str, Str)] = [\n")
	for _, d := range decs {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s),\n", d.name, xoStr(d.name), xoStr(hex.EncodeToString([]byte(d.doc))), xoStr(d.want))
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (the Go test, the JSON of go-toml's decoded value, go-toml's Marshal text)\n")
	b.WriteString("const TG_ENCODE: List[(Str, Str, Str)] = [\n")
	for _, e := range encs {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s),\n", e.name, xoStr(e.name), xoStr(hex.EncodeToString([]byte(e.json))), xoStr(hex.EncodeToString([]byte(e.want))))
	}
	b.WriteString("]\n\n")

	b.WriteString(`test "go-toml v2.4.3's test documents decode as go-toml (task #1616)" {
	var bad: List[Str] = []
	for (name, h, want) in TG_DECODE {
		let text = Bytes.from_hex(h).or_fault("the case's hex").to_str() ?? ""
		let got = match toml.to_json(text) {
			Ok(s) => match json.decode[json.Value](s.bytes()) {
				Ok(v) => tg_r(v)
				Err(_) => "notjson"
			}
			Err(e) => "err ${e.line}"
		}
		if got != want {
			bad.push("go: ${name}: ${h}: got ${got} want ${want}")
		}
	}
	if !bad.is_empty() {
		fault("${bad.len()} of ${TG_DECODE.len()} documents differ, first: ${bad[0]}")
	}
}

test "go-toml v2.4.3's test documents re-encode as go-toml's Marshal (task #1616)" {
	var bad: List[Str] = []
	for (name, h, want) in TG_ENCODE {
		let text = Bytes.from_hex(h).or_fault("the case's hex").to_str() ?? ""
		let got = match json.decode[json.Value](text.bytes()) {
			Ok(v) => match toml.encode[json.Value](v) {
				Ok(s) => s.bytes().to_hex()
				Err(_) => "err"
			}
			Err(_) => "err"
		}
		if got != want {
			bad.push("go: ${name}: ${h}: got ${got} want ${want}")
		}
	}
	if !bad.is_empty() {
		fault("${bad.len()} of ${TG_ENCODE.len()} cases differ, first: ${bad[0]}")
	}
}
`)
	return b.String()
}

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

// moduleDir downloads the module and returns its source directory.
func moduleDir(mod, ver string) (string, error) {
	dir, err := os.MkdirTemp("", "tomlgotests-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module tomlgotests\n\ngo 1.21\n"), 0o644); err != nil {
		return "", err
	}
	cmd := exec.Command("go", "mod", "download", "-json", mod+"@"+ver)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	var j struct{ Dir string }
	if err := json.Unmarshal(out, &j); err != nil {
		return "", err
	}
	return j.Dir, nil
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

// buildRef builds internal/goref/toml and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "tomlgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-toml")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "toml")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/toml: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref on one kind and input, returning the answer's text.
func ask(ref, kind string, in []byte) []byte {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		return nil
	}
	f := strings.Fields(sc.Text())
	if len(f) < 2 {
		return nil
	}
	b, err := hex.DecodeString(f[1])
	if err != nil {
		return nil
	}
	return b
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "tomlgotests:", err)
		os.Exit(1)
	}
}
