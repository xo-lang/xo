// Command cborgotests writes two things from fxamacker/cbor v2.9.0's own
// tests (task #1621, the CG_TABLE property; task #1679, the parity corpus):
//
//   - std/cbor_test.xo's CG_TABLE block: the CBOR items of decode_test.go's
//     unmarshalTests and invalidCBORUnmarshalTests, and encode_test.go's
//     marshalTests (their encoded data), which the property draws from; and
//   - internal/stdtest/testdata/corpus/cborgotests: those items plus every
//     []byte field of diagnose_test.go's, valid_test.go's and decode_test.go's
//     Test* functions, and simplevalue_test.go's loop-built 256 heads, each
//     answered by internal/goref/cbor (task #1679) for four kinds: diag
//     (cbor.Diagnose), wf (cbor.Wellformed), canon (Unmarshal into any, then
//     the RFC 8949 4.2.1 encoding) and prefix (UnmarshalFirst, its encoding
//     and the bytes it took). std/cbor's answer is compared as an exact
//     string; an error is compared as "err" (fxamacker's invalid and limit
//     errors do not map one to one onto std's Invalid and Limit names).
//
//	go run ./scripts/cborgotests          # print the CG_TABLE block
//	go run ./scripts/cborgotests -write   # write both outputs
//
// Each row carries every Go test whose table or fixtures hold the item: the
// // go: citations scripts/gotestparity counts. A test that reuses another
// test's item is cited on that item's rows, so its name is named without a
// duplicate row.
//
// The classes are std/cbor's CborErr names: syntax (SyntaxError), invalid
// (SemanticError, ExtraneousDataError), limit (MaxNestedLevelError,
// MaxArrayElementsError, MaxMapPairsError) and truncated (io.ErrUnexpectedEOF,
// io.EOF). fxamacker's defaults bound the nesting at 32 levels where std's
// decode defaults to 128, so the corpus calls std with max_depth: 32;
// diagnose has no depth argument, so a diag row over an item nested deeper
// than 32 is skipped (std's diagnose reads it, fxamacker's Diagnose refuses
// it) and counted.
//
// Skipped, with reasons (the generated headers repeat them):
//
//	decode_test.go's reflect.Type tables   the target Go type, not a CBOR item
//	invalidUnmarshalTests                  the same (a Go type); its data is not the subject
//	TestDepth, TestDepthError              depth built by loops under DecOptions, not a table
//	TestDiagnoseOptions, TestInvalidDiagnoseOptions  option structs, not items
//	simplevalue_test.go                     ported (its loops' 256 heads); TestMarshalSimpleValue's
//	                                        own Marshal rows are not (std encode(Simple) is compared instead)
//	bytestring_test.go                      Go types (ByteString, structs), not items
//	tag_test.go, stream_test.go            the Go tag registry and io interfaces
//	encode_test.go besides marshalTests    Go structs marshalled; the output bytes are the item, not the input
//	bench_test.go, example_test.go, json_test.go  benchmarks, examples, the JSON options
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
	"sort"
	"strconv"
	"strings"
)

// table is one Go test table to port.
type table struct {
	file, name, field, test string
}

// tables are the fxamacker test tables whose []byte fields hold CBOR items.
var tables = []table{
	{"decode_test.go", "unmarshalTests", "data", "TestUnmarshalToEmptyInterface"},
	{"decode_test.go", "invalidCBORUnmarshalTests", "data", "TestInvalidCBORUnmarshal"},
	{"encode_test.go", "marshalTests", "wantData", "TestValid1"},
}

// funcFiles are the Go test files whose Test* functions' []byte fields also
// hold CBOR items (task #1679).
var funcFiles = []string{"diagnose_test.go", "valid_test.go", "decode_test.go"}

// byteFields are the field (or local variable) names whose []byte value is a
// CBOR item.
var byteFields = map[string]bool{"cbor": true, "data": true, "raw": true, "b": true}

// skipTest names the Test* functions whose byte fields are not a CBOR item to
// port, with the reason the header gives.
var skipTest = map[string]string{
	"TestDepth":                  "the depths are built by loops under DecOptions",
	"TestDepthError":             "the depths are built by loops under DecOptions",
	"TestDiagnoseOptions":        "the rows are DiagnoseOptions, not items",
	"TestInvalidDiagnoseOptions": "the rows are DiagnoseOptions, not items",
}

// item is one CBOR item and the Go tests whose tables hold it.
type item struct {
	tests []string
	data  []byte
}

// row is one corpus case: item, kind and fxamacker's answer.
type row struct {
	tests []string
	hex   string
	kind  string
	want  string
}

func main() {
	write := flag.Bool("write", false, "write std/cbor_test.xo's CG_TABLE and the corpus (else print CG_TABLE)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	dir, err := moduleDir(root)
	check(err)
	var items []item
	index := map[string]int{}
	add := func(test string, b []byte) bool {
		if test == "" || len(b) == 0 {
			return false
		}
		h := hex.EncodeToString(b)
		if i, ok := index[h]; ok {
			for _, t := range items[i].tests {
				if t == test {
					return false
				}
			}
			items[i].tests = append(items[i].tests, test)
			return true
		}
		index[h] = len(items)
		items = append(items, item{tests: []string{test}, data: b})
		return true
	}
	for _, t := range tables {
		n := 0
		for _, b := range column(dir, t) {
			if add(t.test, b) {
				n++
			}
		}
		fmt.Fprintf(os.Stderr, "cborgotests: %s %s: %d citations\n", t.file, t.name, n)
	}
	for _, f := range funcFiles {
		n := 0
		for _, it := range funcItems(dir, f) {
			for _, test := range it.tests {
				if add(test, it.data) {
					n++
				}
			}
		}
		fmt.Fprintf(os.Stderr, "cborgotests: %s: %d citations\n", f, n)
	}
	// simplevalue_test.go's tests build their items in loops over the whole
	// range, so no table row holds them: 0..23 is one byte (false, true, null
	// and undefined at 20..23), 24..31 is two bytes with the reserved
	// additional information, and 32..255 two bytes.
	n := 0
	for i := 0; i <= 255; i++ {
		var b []byte
		switch {
		case i <= 23:
			b = []byte{0xe0 | byte(i)}
		default:
			b = []byte{0xf8, byte(i)}
		}
		for _, test := range []string{"TestUnmarshalSimpleValue", "TestMarshalSimpleValue"} {
			if add(test, b) {
				n++
			}
		}
	}
	fmt.Fprintf(os.Stderr, "cborgotests: simplevalue_test.go: %d citations\n", n)
	sort.Slice(items, func(i, j int) bool {
		if items[i].tests[0] != items[j].tests[0] {
			return items[i].tests[0] < items[j].tests[0]
		}
		return hex.EncodeToString(items[i].data) < hex.EncodeToString(items[j].data)
	})
	out := render(items)
	rows, depthSkipped, skipped, err := askAll(root, items)
	check(err)
	corpusText := corpus(rows, depthSkipped, skipped)
	if !*write {
		os.Stdout.WriteString(out)
		return
	}
	p := filepath.Join(root, "std", "cbor_test.xo")
	src, err := os.ReadFile(p)
	check(err)
	s2, err := replaceBlock(string(src), out)
	check(err)
	check(os.WriteFile(p, []byte(s2), 0o644))
	fmt.Fprintf(os.Stderr, "cborgotests: wrote %s (%d items)\n", p, len(items))
	cp := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "cborgotests", "cborgotests_test.xo")
	check(os.MkdirAll(filepath.Dir(cp), 0o755))
	check(os.WriteFile(cp, []byte(corpusText), 0o644))
	fmt.Fprintf(os.Stderr, "cborgotests: wrote %s (%d cases)\n", cp, len(rows))
}

// column reads each row's field from the named table.
func column(dir string, t table) [][]byte {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, t.file), nil, 0)
	check(err)
	var out [][]byte
	found := false
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != t.name || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		found = true
		for _, e := range cl.Elts {
			row, ok := e.(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, el := range row.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				id, ok := kv.Key.(*ast.Ident)
				if !ok || id.Name != t.field {
					continue
				}
				if b, ok := bytesOf(kv.Value); ok {
					out = append(out, b)
				}
			}
		}
		return false
	})
	if !found {
		fmt.Fprintf(os.Stderr, "cborgotests: %s: %s not found\n", t.file, t.name)
	}
	return out
}

// funcItems reads every CBOR item in a test file's Test* functions: a
// composite literal field (or an assignment) named in byteFields whose value
// bytesOf can evaluate. A function in skipTest is passed over.
func funcItems(dir, file string) []item {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	var out []item
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || !strings.HasPrefix(fd.Name.Name, "Test") || fd.Body == nil {
			continue
		}
		if skipTest[fd.Name.Name] != "" {
			continue
		}
		seen := map[string]bool{}
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			var key ast.Expr
			var val ast.Expr
			switch y := x.(type) {
			case *ast.KeyValueExpr:
				key, val = y.Key, y.Value
			case *ast.AssignStmt:
				if len(y.Lhs) != 1 || len(y.Rhs) != 1 {
					return true
				}
				key, val = y.Lhs[0], y.Rhs[0]
			default:
				return true
			}
			id, ok := key.(*ast.Ident)
			if !ok || !byteFields[id.Name] {
				return true
			}
			b, ok := bytesOf(val)
			if !ok || len(b) == 0 {
				return true
			}
			h := hex.EncodeToString(b)
			if !seen[h] {
				seen[h] = true
				out = append(out, item{tests: []string{fd.Name.Name}, data: b})
			}
			return true
		})
	}
	return out
}

// bytesOf evaluates a []byte field: mustHexDecode("HEX"), []byte{...} or
// []byte(nil).
func bytesOf(e ast.Expr) ([]byte, bool) {
	switch x := e.(type) {
	case *ast.CallExpr:
		if fn, ok := x.Fun.(*ast.Ident); ok && (fn.Name == "mustHexDecode" || fn.Name == "hexDecode") {
			if len(x.Args) == 1 {
				if lit, ok := x.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					s, err := strconv.Unquote(lit.Value)
					if err != nil {
						return nil, false
					}
					b, err := hex.DecodeString(s)
					return b, err == nil
				}
			}
			return nil, false
		}
		if _, ok := x.Fun.(*ast.ArrayType); ok && len(x.Args) == 1 {
			// []byte(nil) and []byte("...")
			if id, ok := x.Args[0].(*ast.Ident); ok && id.Name == "nil" {
				return nil, true
			}
			if lit, ok := x.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					return nil, false
				}
				return []byte(s), true
			}
		}
	case *ast.CompositeLit:
		// []byte{0x01, 2, ...}
		var out []byte
		for _, el := range x.Elts {
			lit, ok := el.(*ast.BasicLit)
			if !ok || lit.Kind != token.INT {
				return nil, false
			}
			v, err := strconv.ParseInt(lit.Value, 0, 64)
			if err != nil || v < 0 || v > 255 {
				return nil, false
			}
			out = append(out, byte(v))
		}
		return out, true
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			// &[]byte{...}: the same bytes
			return bytesOf(x.X)
		}
	}
	return nil, false
}

// kinds are the four answers the corpus asks for.
var kinds = []string{"diag", "wf", "canon", "prefix"}

// maxDepth is fxamacker's default nesting limit, which the corpus passes to
// std/cbor so the two read the same items.
const maxDepth = 32

// askAll asks internal/goref/cbor for every item's four answers. A "skip"
// answer (canon or prefix over an item the Go interface decode cannot hold as
// the bytes are) is left out; its count is returned as skipped.
func askAll(root string, items []item) ([]row, int, int, error) {
	ref, err := buildRef(root)
	if err != nil {
		return nil, 0, 0, err
	}
	var reqs []string
	var rows []row
	depthSkipped := 0
	for _, it := range items {
		h := hex.EncodeToString(it.data)
		for _, k := range kinds {
			if k == "diag" && depthOf(it.data) > maxDepth {
				// std's diagnose has no max_depth and reads the item;
				// fxamacker's Diagnose refuses it at 32 levels
				depthSkipped++
				continue
			}
			reqs = append(reqs, strconv.Itoa(len(reqs))+" "+k+" "+h)
			rows = append(rows, row{tests: it.tests, hex: h, kind: k})
		}
	}
	answers, err := ask(ref, reqs)
	if err != nil {
		return nil, 0, 0, err
	}
	var kept []row
	skipped := 0
	for i := range rows {
		if answers[i] == "skip" {
			skipped++
			continue
		}
		rows[i].want = answers[i]
		kept = append(kept, rows[i])
	}
	return kept, depthSkipped, skipped, nil
}

// depthOf is the nesting depth of a well formed item: its arrays, maps and
// tags; 0 for a primitive, and the deepest item read when the data is not
// well formed.
func depthOf(data []byte) int {
	i := 0
	var item func() int
	item = func() int {
		if i >= len(data) {
			return 0
		}
		ib := data[i]
		major, ai := ib>>5, ib&31
		i++
		var arg uint64
		switch {
		case ai < 24:
			arg = uint64(ai)
		case ai == 24:
			if i < len(data) {
				arg = uint64(data[i])
			}
			i++
		case ai == 25:
			i += 2
		case ai == 26:
			i += 4
		case ai == 27:
			i += 8
		case ai == 31:
			switch major {
			case 2, 3:
				for i < len(data) && data[i] != 0xff {
					item()
				}
				i++
			case 4:
				for i < len(data) && data[i] != 0xff {
					item()
				}
				i++
				return 1
			case 5:
				for i < len(data) && data[i] != 0xff {
					item()
					item()
				}
				i++
				return 1
			}
			if i < len(data) {
				i++
			}
			return 0
		}
		switch major {
		case 2, 3:
			i += int(arg)
			return 0
		case 4:
			d := 0
			for k := uint64(0); k < arg; k++ {
				if v := item(); v > d {
					d = v
				}
			}
			return 1 + d
		case 5:
			d := 0
			for k := uint64(0); k < 2*arg; k++ {
				if v := item(); v > d {
					d = v
				}
			}
			return 1 + d
		case 6:
			return 1 + item()
		}
		return 0
	}
	d := item()
	return d
}

// buildRef builds internal/goref/cbor and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "cborgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-cbor")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "cbor")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/cbor: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref over the requests, returning each answer's text.
func ask(ref string, reqs []string) ([]string, error) {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader(strings.Join(reqs, "\n") + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("goref/cbor: %v", err)
	}
	answers := make([]string, len(reqs))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			return nil, fmt.Errorf("goref/cbor: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(answers) {
			return nil, fmt.Errorf("goref/cbor: bad id %q", f[0])
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return nil, fmt.Errorf("goref/cbor: bad answer hex %q", f[1])
		}
		answers[id] = string(b)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(answers) != len(reqs) {
		return nil, fmt.Errorf("goref/cbor: %d answers for %d requests", len(answers), len(reqs))
	}
	return answers, nil
}

// begin and end mark the generated block in std/cbor_test.xo.
const (
	begin = "// BEGIN GENERATED scripts/cborgotests: fxamacker/cbor v2.9.0's test tables"
	end   = "// END GENERATED scripts/cborgotests"
)

// replaceBlock puts out between the markers, appending the block when the
// file has none.
func replaceBlock(src, out string) (string, error) {
	i := strings.Index(src, begin)
	j := strings.Index(src, end)
	if i < 0 || j < i {
		return src + "\n" + begin + "\n" + out + end + "\n", nil
	}
	return src[:i] + begin + "\n" + out + end + src[j+len(end):], nil
}

// render is the generated CG_TABLE block.
func render(items []item) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/cborgotests from fxamacker/cbor v2.9.0's test tables\n")
	b.WriteString("// (MIT): decode_test.go's unmarshalTests and invalidCBORUnmarshalTests, and\n")
	b.WriteString("// encode_test.go's marshalTests (their encoded data). std/cbor_test.xo's\n")
	b.WriteString("// property draws from CG_TABLE, so each item is checked against fxamacker\n")
	b.WriteString("// through internal/goref/cbor (kind check). Each item carries every Go test\n")
	b.WriteString("// whose tables hold it: the // go: citations scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   decode_test.go's reflect.Type tables: the target Go type, not a CBOR item\n")
	b.WriteString("//   stream_test.go, bench_test.go: io interfaces and benchmarks\n")
	b.WriteString("//   example_test.go, json_test.go: the Go API's examples and JSON options\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/cborgotests -write\n")
	b.WriteString("/// CBOR items of fxamacker/cbor's own test tables, as hex.\n")
	b.WriteString("const CG_TABLE: List[Str] = [\n")
	for _, it := range items {
		for _, test := range it.tests {
			fmt.Fprintf(&b, "\t// go: %s\n", test)
		}
		fmt.Fprintf(&b, "\t%s,\n", xoStr(hex.EncodeToString(it.data)))
	}
	b.WriteString("]\n")
	return b.String()
}

// corpus renders the parity corpus (task #1679).
func corpus(rows []row, depthSkipped, skipped int) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/cborgotests from fxamacker/cbor v2.9.0's own\n")
	b.WriteString("// tests (MIT; Go's tests are Copyright 2017 The Go Authors, BSD-style\n")
	b.WriteString("// license; task #1679). Each case is a CBOR item of a Go test's table or\n")
	b.WriteString("// fixture, a kind, and fxamacker's answer through internal/goref/cbor,\n")
	b.WriteString("// which std/cbor must give exactly:\n")
	b.WriteString("//\n")
	b.WriteString("//   diag   cbor.Diagnose: \"ok <notation>\", or \"err\" when it refuses\n")
	b.WriteString("//   wf     cbor.Wellformed: \"ok t\" or \"ok f\"\n")
	b.WriteString("//   canon  Unmarshal into any, then the RFC 8949 4.2.1 encoding:\n")
	b.WriteString("//          \"ok <hex>\" (std: encode deterministic)\n")
	b.WriteString("//   prefix UnmarshalFirst: \"ok <hex> <bytes used>\"\n")
	b.WriteString("//\n")
	b.WriteString("// A refusal is compared as an error, not by class: fxamacker's\n")
	b.WriteString("// SyntaxError, SemanticError and limits do not map one-to-one onto\n")
	b.WriteString("// std/cbor's syntax, invalid, limit and truncated.\n")
	b.WriteString("// The kinds call std with max_depth: 32 (fxamacker's default), so an\n")
	fmt.Fprintf(&b, "// item nested deeper is refused by both; %d diag cases over such items are\n", depthSkipped)
	b.WriteString("// left out, because std's diagnose has no max_depth and reads the item.\n")
	fmt.Fprintf(&b, "// %d canon and prefix cases are left out, over items the Go interface decode\n", skipped)
	b.WriteString("// cannot hold as the bytes are: a tag (made into a time.Time or big.Int,\n")
	b.WriteString("// or dropped for 55799), undefined (made nil), an indefinite length, or a\n")
	b.WriteString("// repeated or unhashable map key; diag and wf still read those, and the\n")
	b.WriteString("// fuzz corpus (corpus/cbor) checks their decode and encode.\n")
	b.WriteString("//\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   simplevalue_test.go: ported through its loops' 256 heads; its\n")
	b.WriteString("//     Marshal rows are not (std encode(Simple) is compared instead)\n")
	b.WriteString("//   bytestring_test.go: Go types (ByteString, structs), not items\n")
	b.WriteString("//   tag_test.go, stream_test.go: the Go tag registry and io interfaces\n")
	b.WriteString("//   the depth tests: the depths are built by loops under DecOptions\n")
	b.WriteString("//   the Diagnose option tests: option structs, not items\n")
	b.WriteString("//   encode_test.go besides marshalTests: Go values marshalled, so the output\n")
	b.WriteString("//     bytes are the item, not the input\n")
	b.WriteString("//   bench_test.go, example_test.go, json_test.go: benchmarks, examples and\n")
	b.WriteString("//     the JSON options\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/cborgotests -write\n")
	b.WriteString("\nuse std/cbor\n\n")
	b.WriteString("/// (the Go test, the item as hex, the kind, fxamacker's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		for _, test := range r.tests {
			fmt.Fprintf(&b, "\t// go: %s\n", test)
		}
		fmt.Fprintf(&b, "\t(%s, %s, %s, %s),\n", xoStr(strings.Join(r.tests, ", ")), xoStr(r.hex), xoStr(r.kind), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: std/cbor's answer for a kind. An error answer is
// "err": the class names are compared through std's own tests, not here.
const machinery = `fn cgt_enc(v: cbor.Value, prefixed: Bool, used: Int) -> Str {
	match cbor.encode(v, deterministic: true) {
		Err(_) => "err"
		Ok(b) => if prefixed { "ok " + b.to_hex() + " " + "${used}" } else { "ok " + b.to_hex() }
	}
}

fn cgt_answer(kind: Str, d: Bytes) -> Str {
	match kind {
		"diag" => match cbor.diagnose(d) {
			Ok(s) => "ok " + s
			Err(_) => "err"
		}
		"wf" => if cbor.well_formed(d, max_depth: 32) { "ok t" } else { "ok f" }
		"canon" => match cbor.decode(d, max_depth: 32) {
			Err(_) => "err"
			Ok(v) => cgt_enc(v, false, 0)
		}
		_ => match cbor.decode_prefix(d, max_depth: 32) {
			Err(_) => "err"
			Ok((v, n)) => cgt_enc(v, true, n)
		}
	}
}

fn cgt_check(cases: List[(Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (name, h, kind, want) in cases {
		let d = Bytes.from_hex(h) ?? b""
		let got = cgt_answer(kind, d)
		if got != want {
			bad.push("go: ${name}: ${kind} ${h}: got ${got} want ${want}")
		}
	}
	bad
}

test "std/cbor answers fxamacker/cbor's test items as it does (task #1679)" {
	let bad = cgt_check(CASES)
	if !bad.is_empty() {
		fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
	}
}

test "the corpus catches a wrong answer (task #1679)" {
	// the negative control: each answer with a byte appended must differ
	let bad = cgt_check(CASES.map(fn(c: (Str, Str, Str, Str)) -> (Str, Str, Str, Str) {
		(c.0, c.1, c.2, c.3 + "!")
	}))
	if bad.len() != CASES.len() {
		fault("${CASES.len() - bad.len()} of ${CASES.len()} corrupted answers were not caught")
	}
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

// moduleDir is the fxamacker module's source directory, as the reference's
// go.mod pins it.
func moduleDir(root string) (string, error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/fxamacker/cbor/v2")
	cmd.Dir = filepath.Join(root, "internal", "goref", "cbor")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list of github.com/fxamacker/cbor/v2: %v", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "cborgotests:", err)
		os.Exit(1)
	}
}
