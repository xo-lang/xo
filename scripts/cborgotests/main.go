// Command cborgotests writes two things from fxamacker/cbor v2.9.0's own
// tests (task #1621, the CG_TABLE property; task #1679, the parity corpus):
//
//   - std/cbor_test.xo's CG_TABLE block: the CBOR items of decode_test.go's
//     unmarshalTests and invalidCBORUnmarshalTests, and encode_test.go's
//     marshalTests (their encoded data), which the property draws from; and
//
//   - internal/stdtest/testdata/corpus/cborgotests: those items plus every
//     []byte field of the test files' Test* functions and module-level tables
//     (diagnose, valid, decode, simplevalue, bytestring, tag, stream, encode),
//     simplevalue_test.go's loop-built 256 heads, TestDiagnoseEmptyData's
//     empty input, the self-described-tag items TestUnmarshalTagNum55799
//     builds, and the encode-side values of the big.Int and Time tests. Each
//     is answered by internal/goref/cbor (task #1679) for ten kinds: diag
//     (cbor.Diagnose), wf (cbor.Wellformed), canon (Unmarshal into any, then
//     the RFC 8949 4.2.1 encoding), prefix (UnmarshalFirst, its encoding and
//     the bytes it took), time (to_time), big (to_big), depth (Unmarshal at
//     MaxNestedLevels 4, 10 and 32), nobig (BignumTagForbidden), bigenc
//     (Marshal of a big.Int) and timeenc (Marshal of a time). std/cbor's
//     answer is compared as an exact string; an error is compared as "err"
//     (fxamacker's invalid and limit errors do not map one to one onto
//     std's Invalid and Limit names).
//
//     go run ./scripts/cborgotests          # print the CG_TABLE block
//     go run ./scripts/cborgotests -write   # write both outputs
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
//	TestDiagnoseOptions, TestInvalidDiagnoseOptions  option structs, not items
//	TestUnmarshalDeepNesting               65,534 levels, past decode's 128 default
//	the derive/struct marshal tests, the large-value encodes  the input is a Go value, not a table item
//	the Go tag registry, the Go decoder modes, the Go marshaler interfaces, io interfaces  no std/cbor function
//	timeenc mode 1 (TimeUnixMicro)         Go writes a 64-bit double; std writes the shortest float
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
var funcFiles = []string{"diagnose_test.go", "valid_test.go", "decode_test.go",
	"simplevalue_test.go", "bytestring_test.go", "tag_test.go", "stream_test.go", "encode_test.go"}

// byteFields are the field (or local variable) names whose []byte value is a
// CBOR item.
var byteFields = map[string]bool{
	"cbor": true, "data": true, "raw": true, "b": true, "in": true,
	"cborRFC3339Time": true, "cborUnixTime": true,
	"wantCborData": true, "wantCBORData": true, "wantData": true, "input": true,
}

// skipTest names the Test* functions whose byte fields are not a CBOR item to
// port, with the reason the header gives.
var skipTest = map[string]string{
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
	text  bool // hex holds the input text (bigenc, timeenc)
}

// textRows are the encode-side cases whose input is a value, not an item:
// the big integers of TestMarshalPosBigInt and TestMarshalNegBigInt, and the
// times of TestEncodeTime and TestEncodeTimeWithTag.
func textRows() []row {
	var rows []row
	for _, t := range []struct {
		test string
		vals []string
	}{
		{"TestMarshalPosBigInt", []string{"0", "1000", "1000000", "1000000000000", "18446744073709551615", "18446744073709551616"}},
		{"TestMarshalNegBigInt", []string{"-1", "-1000", "-1000000", "-1000000000000", "-9223372036854775808", "-9223372036854775809", "-18446744073709551616", "-18446744073709551617"}},
	} {
		for _, v := range t.vals {
			rows = append(rows, row{tests: []string{t.test}, hex: v, kind: "bigenc", text: true})
		}
	}
	// mode 9 is Go's zero Time; 0 to 4 are the EncOptions time modes
	times := []struct {
		name  string
		mode  string
		nanos string
	}{
		{"zero time", "9", "0"},
		{"2013-03-21T20:04:00Z", "", "1363896240000000000"},
		{"2013-03-21T20:04:00.5Z", "", "1363896240500000000"},
		{"1969-03-21T20:04:00Z", "", "-24638160000000000"},
	}
	// mode 1 (TimeUnixMicro) is left out: Go always writes a 64-bit double,
	// std's encode writes the shortest float that holds the value (a
	// documented difference, like encode's other shortest-form rules)
	modes := []string{"0", "2", "3", "4"}
	for _, tm := range times {
		for _, mode := range modes {
			m := mode
			if tm.mode != "" {
				m = tm.mode
			}
			rows = append(rows,
				row{tests: []string{"TestEncodeTime"}, hex: m + " " + tm.nanos + " 0", kind: "timeenc", text: true})
			if tm.mode == "" {
				rows = append(rows,
					row{tests: []string{"TestEncodeTimeWithTag"}, hex: m + " " + tm.nanos + " 1", kind: "timeenc", text: true})
			}
		}
	}
	// the large-value encodes: the head (first 9 bytes) at the length
	// boundaries Go's tests walk. Go's list also has 10000000, left out:
	// the corpus stores the head, and a ten-million item Value is not worth
	// building in Xo to read nine bytes
	strLens := []int{0, 1, 2, 22, 23, 24, 254, 255, 256, 65534, 65535, 65536}
	colLens := []int{0, 1, 2, 22, 23, 24, 254, 255, 256, 65534, 65535, 65536, 131072}
	for _, t := range []struct {
		test, kind string
		lens       []int
	}{
		{"TestMarshalLargeByteString", "largebytes", strLens},
		{"TestMarshalLargeTextString", "largetext", strLens},
		{"TestMarshalLargeArray", "largearray", colLens},
		{"TestMarshalLargeMap", "largemap", colLens},
		{"TestMarshalLargeMapCanonical", "largemapcanon", colLens},
	} {
		for _, n := range t.lens {
			rows = append(rows, row{tests: []string{t.test}, hex: t.kind + " " + strconv.Itoa(n), kind: "large", text: true})
		}
	}
	// the derived-struct marshal cases (TestMarshalStruct and
	// TestMarshalStructVariableLength); the Xo structs are in the corpus
	for _, d := range []struct{ test, kase string }{
		{"TestMarshalStruct", "outer"},
		{"TestMarshalStructVariableLength", "omitempty0"},
		{"TestMarshalStructVariableLength", "omitempty1"},
		{"TestMarshalStructVariableLength", "vl23"},
		{"TestMarshalStructVariableLength", "vl24"},
	} {
		rows = append(rows, row{tests: []string{d.test}, hex: d.kase, kind: "derive", text: true})
	}
	// TestUnmarshalIntoMapError: both maps hold a value Go refuses
	for _, h := range []string{"a36161614161fe614361626142", "a361616141616361fe61626142"} {
		rows = append(rows, row{tests: []string{"TestUnmarshalIntoMapError"}, hex: h, kind: "decode"})
	}
	return rows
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
		bs := column(dir, t)
		n := 0
		for _, b := range bs {
			if add(t.test, b) {
				n++
			}
		}
		// a test that ranges over the table (rather than holding a literal)
		// is its reader too
		for _, u := range tableUsers(dir, t.name) {
			for _, b := range bs {
				add(u, b)
			}
		}
		fmt.Fprintf(os.Stderr, "cborgotests: %s %s: %d citations\n", t.file, t.name, n)
	}
	// TestUnmarshalTagNum55799 builds its items by prefixing the
	// self-described tag to unmarshalTests' items (twice, once nested), so
	// neither file's table holds them.
	for _, b := range column(dir, tables[0]) {
		one := append([]byte{0xd9, 0xd9, 0xf7}, b...)
		two := append([]byte{0xd9, 0xd9, 0xf7, 0xd9, 0xd9, 0xf7}, b...)
		add("TestUnmarshalTagNum55799", one)
		add("TestUnmarshalTagNum55799", two)
	}
	for _, f := range funcFiles {
		n := 0
		for _, vt := range varTables(dir, f) {
			users := tableUsers(dir, vt.name)
			for _, u := range users {
				for _, b := range vt.data {
					add(u, b)
				}
			}
			if len(users) > 0 {
				fmt.Fprintf(os.Stderr, "cborgotests: %s %s: %d readers\n", f, vt.name, len(users))
			}
		}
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
	// TestDiagnoseEmptyData's item is the empty input: diagnose refuses it
	if _, ok := index[""]; !ok {
		index[""] = len(items)
		items = append(items, item{tests: []string{"TestDiagnoseEmptyData"}})
	}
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

// tableUsers are the Test* functions of the package whose body refers to the
// named table variable.
func tableUsers(dir, name string) []string {
	files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return nil
	}
	var out []string
	for _, p := range files {
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !strings.HasPrefix(fd.Name.Name, "Test") {
				continue
			}
			hit := false
			ast.Inspect(fd.Body, func(x ast.Node) bool {
				if id, ok := x.(*ast.Ident); ok && id.Name == name {
					hit = true
				}
				return !hit
			})
			if hit {
				out = append(out, fd.Name.Name)
			}
		}
	}
	sort.Strings(out)
	return out
}

// varTable is a module-level `var X = []struct{...}{...}` table and the
// CBOR items its rows hold.
type varTable struct {
	name string
	data [][]byte
}

// varTables reads every module-level table in a test file whose rows have a
// byte field named in byteFields.
func varTables(dir, file string) []varTable {
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file), nil, 0)
	check(err)
	var out []varTable
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
				continue
			}
			cl, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			vt := varTable{name: vs.Names[0].Name}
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
					if !ok || !byteFields[id.Name] {
						continue
					}
					if b, ok := bytesOf(kv.Value); ok && len(b) > 0 {
						vt.data = append(vt.data, b)
					}
				}
			}
			if len(vt.data) > 0 {
				out = append(out, vt)
			}
		}
	}
	return out
}

// funcItems reads every CBOR item in a test file's Test* functions: a
// composite literal field (or an assignment) named in byteFields whose value
// bytesOf can evaluate, or a local variable holding one. A function in
// skipTest is passed over.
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
		// a local []byte first: rows name it rather than repeat the literal
		env := map[string][]byte{}
		var locals []item
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			as, ok := x.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
				return true
			}
			id, ok := as.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			if b, ok := bytesOf(as.Rhs[0]); ok && len(b) > 0 {
				env[id.Name] = b
				locals = append(locals, item{tests: []string{fd.Name.Name}, data: b})
			}
			return true
		})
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
			if !ok {
				if v, isIdent := val.(*ast.Ident); isIdent {
					b, ok = env[v.Name]
				}
			}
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
		// a hex-decoded local the rows never name is the test's item too
		for _, it := range locals {
			h := hex.EncodeToString(it.data)
			if !seen[h] {
				seen[h] = true
				out = append(out, it)
			}
		}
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

// kinds are the answers the corpus asks for.
var kinds = []string{"diag", "wf", "canon", "prefix", "time", "big", "depth", "nobig"}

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
			if k == "depth" && !hasTest(it, "TestDepthError") && !hasTest(it, "TestDepth") {
				continue
			}
			if k == "nobig" && !hasTest(it, "TestBignumTagMode") {
				continue
			}
			reqs = append(reqs, strconv.Itoa(len(reqs))+" "+k+" "+h)
			rows = append(rows, row{tests: it.tests, hex: h, kind: k})
		}
	}
	for _, tr := range textRows() {
		reqs = append(reqs, strconv.Itoa(len(reqs))+" "+tr.kind+" "+hex.EncodeToString([]byte(tr.hex)))
		rows = append(rows, tr)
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

// hasTest reports whether the item is held by the named Go test.
func hasTest(it item, name string) bool {
	for _, t := range it.tests {
		if t == name {
			return true
		}
	}
	return false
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
				d := 0
				for i < len(data) && data[i] != 0xff {
					if v := item(); v > d {
						d = v
					}
				}
				i++
				return 1 + d
			case 5:
				d := 0
				for i < len(data) && data[i] != 0xff {
					if v := item(); v > d {
						d = v
					}
					if v := item(); v > d {
						d = v
					}
				}
				i++
				return 1 + d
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
	b.WriteString("//   time   Unmarshal into time.Time: \"ok <unix nanos>\" (std: to_time)\n")
	b.WriteString("//   big    Unmarshal into any when it yields a big.Int: \"ok <decimal>\"\n")
	b.WriteString("//          (std: to_big)\n")
	b.WriteString("//   depth  Unmarshal at MaxNestedLevels 4, 10 and 32: \"limit <k>\" for\n")
	b.WriteString("//          the first that refuses it, else \"ok\" (TestDepthError)\n")
	b.WriteString("//   nobig  Unmarshal with BignumTagForbidden: \"ok\" or \"err\"\n")
	b.WriteString("//   bigenc Marshal of a big.Int from decimal text (TestMarshalPosBigInt,\n")
	b.WriteString("//          TestMarshalNegBigInt): \"ok <hex>\" (std: from_big)\n")
	b.WriteString("//   timeenc Marshal of a time from \"<mode> <nanos> <tag>\": \"ok <hex>\"\n")
	b.WriteString("//          (TestEncodeTime, TestEncodeTimeWithTag; std: from_time_as)\n")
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
	b.WriteString("//   the Go tag registry (AddTag, registered tags, shared tags, RawTag): no\n")
	b.WriteString("//     registry in std/cbor, the Value tree keeps a tag\n")
	b.WriteString("//   the Go decoder modes std does not have (DefaultByteStringType,\n")
	b.WriteString("//     ByteStringToString, FieldNameByteString, tag to any, the text and\n")
	b.WriteString("//     binary unmarshaler modes, and their invalid-value twins)\n")
	b.WriteString("//   the Go marshaler interfaces and nil Go targets\n")
	b.WriteString("//   io interfaces (a Decoder over an io.Reader, its buffering and read errors)\n")
	b.WriteString("//   the derive/struct marshal tests and the large-value encodes: the input is\n")
	b.WriteString("//     a Go value built in code, not a table item\n")
	b.WriteString("//   TestUnmarshalDeepNesting: an item 65,534 levels deep, past decode's 128\n")
	b.WriteString("//     default and more than the corpus reads in one call\n")
	b.WriteString("//   timeenc mode 1 (TimeUnixMicro): Go always writes a 64-bit double, std's\n")
	b.WriteString("//     encode writes the shortest float that holds the value\n")
	b.WriteString("//   the Diagnose option tests: option structs, not items\n")
	b.WriteString("//   bench_test.go, example_test.go, json_test.go: benchmarks, examples and\n")
	b.WriteString("//     the JSON options\n")
	b.WriteString(citeReasons)
	b.WriteString("// Do not edit: regenerate with go run ./scripts/cborgotests -write\n")
	b.WriteString("\nuse std/cbor\nuse std/big\n\n")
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

fn cgt_timeenc(d: Bytes) -> Str {
	let f = (d.to_str() ?? "").split(" ")
	let mode = Int.parse(f[0]) ?? -1
	let nanos = Int.parse(f[1]) ?? 0
	let tag = f[2] == "1"
	if mode == 9 {
		return if tag { cgt_enc(cbor.Value.Tag(num: 0, v: cbor.Value.Null), false, 0) } else { "ok f6" }
	}
	let fmt = match mode {
		0 => cbor.TimeFormat.Unix
		1 => cbor.TimeFormat.UnixMicro
		2 => cbor.TimeFormat.UnixDynamic
		3 => cbor.TimeFormat.Rfc3339
		_ => cbor.TimeFormat.Rfc3339Nano
	}
	cgt_enc(cbor.from_time_as(Time.from_unix_nanos(nanos), fmt, tag: tag), false, 0)
}

fn cgt_large(f: List[Str]) -> Str {
	// the large-value encodes: build the value and answer the first 9
	// bytes of its encoding, the most a 64-bit head takes
	let kind = f[0]
	let n = Int.parse(f[1]) ?? -1
	if n < 0 {
		return "err"
	}
	var v = cbor.Value.Null
	match kind {
		"largebytes" => {
			var b = BytesBuilder.new()
			for _ in 0..n {
				b.write(b"\x64")
			}
			v = cbor.Value.ByteString(b: b.freeze())
		}
		"largetext" => {
			var s = ""
			for _ in 0..n {
				s = s + "d"
			}
			v = cbor.Value.TextString(s: s)
		}
		"largearray" => {
			var xs: List[cbor.Value] = []
			for _ in 0..n {
				xs.push(cbor.Value.TextString(s: "水"))
			}
			v = cbor.Value.Array(items: xs)
		}
		_ => {
			var ps: List[(cbor.Value, cbor.Value)] = []
			for j in 0..n {
				ps.push((cbor.from_int(j), cbor.from_int(j)))
			}
			v = cbor.Value.Map(pairs: ps)
		}
	}
	match cbor.encode(v, deterministic: kind == "largemapcanon") {
		Err(_) => "err"
		Ok(b) => {
			if b.is_empty() {
				return "err"
			}
			let h = match Int(b[0]) & 0x1f {
				24 => 2
				25 => 3
				26 => 5
				27 => 9
				_ => 1
			}
			"ok " + b[0..h.min(b.len())].to_hex()
		}
	}
}

/// The Go structs of fxamacker's TestMarshalStruct and
/// TestMarshalStructVariableLength, field for field, with Go's key names in
/// cbor strings (Xo field names are snake_case). Go's unexported z and
/// unexportedField are not encoded, so they are absent.
struct TgtInner {
	x cbor "X": Int = 0
	y cbor "Y": Int = 0
} derive Cbor

struct TgtOuter {
	int_field cbor "IntField": Int = 0
	float_field cbor "FloatField": Float = 0.0
	bool_field cbor "BoolField": Bool = false
	string_field cbor "StringField": Str = ""
	byte_string_field cbor "ByteStringField": Bytes = b""
	array_field cbor "ArrayField": List[Str] = []
	map_field cbor "MapField": Map[Str, Bool] = {}
	nested_struct_field cbor "NestedStructField": TgtInner = TgtInner{}
} derive Cbor

struct TgtOne {
	f cbor "F,omitempty": Int = 0
} derive Cbor

struct TgtTwentyFour {
	a cbor "A": Int = 0
	b cbor "B": Int = 0
	c cbor "C": Int = 0
	d cbor "D": Int = 0
	e cbor "E": Int = 0
	f cbor "F": Int = 0
	g cbor "G": Int = 0
	h cbor "H": Int = 0
	i cbor "I": Int = 0
	j cbor "J": Int = 0
	k cbor "K": Int = 0
	l cbor "L": Int = 0
	m cbor "M": Int = 0
	n cbor "N": Int = 0
	o cbor "O": Int = 0
	p cbor "P": Int = 0
	q cbor "Q": Int = 0
	r cbor "R": Int = 0
	s cbor "S": Int = 0
	t cbor "T": Int = 0
	u cbor "U": Int = 0
	v cbor "V": Int = 0
	w cbor "W": Int = 0
	x cbor "X,omitempty": Int = 0
} derive Cbor

fn cgt_derive(kase: Str) -> Str {
	match kase {
		"outer" => match cbor.marshal(TgtOuter{
			int_field: 123,
			float_field: 100000.0,
			bool_field: true,
			string_field: "test",
			byte_string_field: b"\x01\x03\x05",
			array_field: ["hello", "world"],
			map_field: {"afternoon": false, "morning": true},
			nested_struct_field: TgtInner{x: 1000, y: 1000000},
		}) {
			Err(_) => "err"
			Ok(b) => "ok " + b.to_hex()
		}
		"omitempty0" => match cbor.marshal(TgtOne{}) {
			Err(_) => "err"
			Ok(b) => "ok " + b.to_hex()
		}
		"omitempty1" => match cbor.marshal(TgtOne{f: 1}) {
			Err(_) => "err"
			Ok(b) => "ok " + b.to_hex()
		}
		"vl23" => match cbor.marshal(TgtTwentyFour{}) {
			Err(_) => "err"
			Ok(b) => "ok " + b.to_hex()
		}
		"vl24" => match cbor.marshal(TgtTwentyFour{x: 1}) {
			Err(_) => "err"
			Ok(b) => "ok " + b.to_hex()
		}
		_ => "err"
	}
}

fn cgt_depth(d: Bytes) -> Str {
	for k in [4, 10, 32] {
		match cbor.decode(d, max_depth: k) {
			Err(e) => match e {
				cbor.CborErr.Limit(_) => return "limit ${k}"
				_ => return "err"
			}
			Ok(_) => {}
		}
	}
	"ok"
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
		"time" => match cbor.decode(d, max_depth: 32) {
			Err(_) => "err"
			Ok(v) => match v.to_time(rule: cbor.TagRule.Ignored) {
				Err(_) => "err"
				Ok(t) => "ok ${t.unix_nanos()}"
			}
		}
		"depth" => cgt_depth(d)
		"nobig" => match cbor.decode_with(d, cbor.DecodeOptions{max_depth: 32, reject_bignum: true}) {
			Err(_) => "err"
			Ok(_) => "ok"
		}
		"big" => match cbor.decode(d, max_depth: 32) {
			Err(_) => "err"
			Ok(v) => match v.to_big() {
				None => "err"
				Some(n) => "ok ${n.display()}"
			}
		}
		"bigenc" => match big.parse(d.to_str() ?? "") {
			Err(_) => "err"
			Ok(n) => match cbor.from_big(n) {
				Err(_) => "err"
				Ok(v) => cgt_enc(v, false, 0)
			}
		}
		"timeenc" => cgt_timeenc(d)
		"large" => cgt_large((d.to_str() ?? "").split(" "))
		"decode" => match cbor.decode(d, max_depth: 32) {
			Ok(_) => "ok"
			Err(_) => "err"
		}
		"derive" => cgt_derive(d.to_str() ?? "")
		_ => match cbor.decode_prefix(d, max_depth: 32) {
			Err(_) => "err"
			Ok((v, n)) => cgt_enc(v, true, n)
		}
	}
}

fn cgt_check(cases: List[(Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (name, h, kind, want) in cases {
		let d = if kind == "bigenc" || kind == "timeenc" || kind == "large" || kind == "derive" { h.bytes() } else { Bytes.from_hex(h) ?? b"" }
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

const citeReasons = `//
// Cite only, with reasons: each named test exercises a Go API, mode or type
// std/cbor does not have.
//   TestDecModeInvalidTimeTag: Go's TimeTag decode mode; std's DecOptions has no TimeTag field
//   TestDecModeInvalidMapKeyByteString: Go's MapKeyByteString mode; no such DecOptions field
//   TestDecModeInvalidExtraError: a DecOptions error value; std's options carry no error fields
//   TestUnmarshalRegisteredTagToInterface: decoding a registered tag into interface{}; std has no tag registry
//   TestDecModeInvalidDefaultByteStringType: DefaultByteStringType; no such DecOptions field
//   TestDecModeInvalidByteStringToStringMode: ByteStringToString; no such DecOptions field
//   TestUnmarshalByteStringToString: the ByteStringToString mode's behavior; no such field
//   TestDecModeInvalidFieldNameByteStringMode: FieldNameByteString; no such DecOptions field
//   TestUnmarshalFieldNameByteString: the FieldNameByteString mode's behavior; no such field
//   TestDecModeInvalidTimeTagToAnyMode: TimeTagToAny; no such DecOptions field
//   TestDecModeInvalidByteStringToTimeMode: ByteStringToTime; no such DecOptions field
//   TestDecModeInvalidBinaryUnmarshaler: a BinaryUnmarshaler mode; std decodes values, not Go types
//   TestDecModeInvalidBignumTag: an invalid BignumTag mode value; std's option refuses no such value
//   TestDecModeInvalidTextUnmarshaler: a TextUnmarshaler mode; std decodes values, not Go types
//   TestTextUnmarshalerModeError: a TextUnmarshaler's error; no Go interfaces
//   TestBinaryMarshalerError: a BinaryMarshaler's error; no Go interfaces
//   TestEncModeInvalidTimeTag: an invalid EncOptions TimeTag; std's encode options are fixed
//   TestEncModeStringType: StringType; std's encoder has no string-type option
//   TestMarshalStringType: the StringType option's behavior; none
//   TestMarshalFieldNameType: FieldNameType; none
//   TestMarshalByteArrayMode: ByteArray and ByteSliceMode; none
//   TestEncModeInvalidBinaryMarshalerMode: an invalid BinaryMarshaler mode; no Go interfaces
//   TestEncModeInvalidTextMarshalerMode: an invalid TextMarshaler mode; no Go interfaces
//   TestBinaryMarshalerMode: Go's BinaryMarshaler; std encodes a Value tree, not Go types
//   TestTextMarshalerMode: Go's TextMarshaler; none
//   TestTextMarshalerModeError: a TextMarshaler's error; none
//   TestJSONMarshalerTranscoderNil: JSONMarshalerTranscoder with a nil transcoder; std has no JSON transcoder
//   TestJSONMarshalerTranscoder: the JSON transcoder option; none
//   TestDiagnoseOptions: DecOptions passed to Diagnose; std's diagnose takes no options
//   TestInvalidDiagnoseOptions: an invalid DecOptions for Diagnose; none
//   TestEncoderError: marshalling a chan, a func and a complex; Go types std cannot express
//   TestAddTagError: AddTag and its errors; std has no tag registry
//   TestAddDuplicateTagContentTypeError: a duplicate tag content type; no registry
//   TestAddDuplicateTagNumError: a duplicate tag number; no registry
//   TestAddDuplicateTagNumsError: duplicate tag numbers; no registry
//   TestAddRemoveTag: AddTag and RemoveTag; no registry
//   TestAddTagTypeAliasError: AddTag over a Go type alias; no Go types
//   TestDecModeWithTagsError: DecMode.WithTags; no registry
//   TestEncModeWithTagsError: EncMode.WithTags; no registry
//   TestTagMarshalError: marshalling a registered tag type; no registration
//   TestMarshalUninitializedTag: a zero-value Tag; std's Value tree has no Tag type
//   TestMarshalUninitializedRawTag: a zero-value RawTag; std has no RawTag type
//   TestMarshalRawTagContainingMalformedCBORData: no RawTag in std; Raw.value() checks the content, so the invalid-builtin row would pass where Go fails
//   TestDecoderNoData: a Decoder over an io.Reader with no data; std's decode takes Bytes
//   TestDecoderSkipNoData: Decoder.Skip with no data; std has no Decoder
//   TestUnmarshalNil: Go's Unmarshal into existing values, where null and undefined are a no-op; std's decode returns a value with no target to leave unchanged
//   TestStructToArrayError: the rows assert Go error texts with Go type names (cbor.nestedCWT), and the toarray marker is a Go struct marker std spells differently
//   TestInvalidTypeMarshal: marshalling a chan, a func and a complex; Go types std cannot express
//   TestMarshalStructCanonical: Go's SortCanonical is RFC 7049 length-first order; std's marshal sorts bytewise (RFC 8949 4.2.1) and has no length-first marshal
//   TestMarshalStructKeyAsIntNumError: a bad keyasint tag is a derive tag parse error, which std checks at compile time; no running row can hold it
//   TestEncodeBuiltinTag: its rows set EncOptions std lacks (ByteSliceLaterFormatBase16, StringToByteString)
`
