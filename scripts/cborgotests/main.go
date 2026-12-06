// Command cborgotests writes the CG_TABLE block of std/cbor_test.xo, the
// CBOR items from fxamacker/cbor v2.9.0's own test tables (task #1621):
// decode_test.go's unmarshalTests and invalidCBORUnmarshalTests, and
// encode_test.go's marshalTests (their encoded data). Each item carries the
// Go test that holds it (the // go: citation scripts/gotestparity counts),
// and std/cbor_test.xo's property draws from the list, so every item is
// checked against fxamacker through internal/goref/cbor.
//
//	go run ./scripts/cborgotests          # print the file
//	go run ./scripts/cborgotests -write   # write it
//
// Skipped, with reasons:
//
//	decode_test.go's reflect.Type tables   the target Go type, not a CBOR item
//	encode_test.go's wantData              the same table's data is taken (the item is the same bytes)
//	stream_test.go, bench_test.go          io interfaces and benchmarks
//	example_test.go                        examples of the Go API (structs, JSON tags)
//	json_test.go                           the JSON options of the Go API
package main

import (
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

// item is one CBOR item and the Go test that holds it.
type item struct {
	test, hex string
}

func main() {
	write := flag.Bool("write", false, "write std/cbor_gotests_test.xo (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	dir, err := moduleDir(root)
	check(err)
	var items []item
	seen := map[string]bool{}
	for _, t := range tables {
		n := 0
		for _, b := range column(dir, t) {
			h := hex.EncodeToString(b)
			n++
			if seen[h] {
				continue
			}
			seen[h] = true
			items = append(items, item{test: t.test, hex: h})
		}
		fmt.Fprintf(os.Stderr, "cborgotests: %s %s: %d items\n", t.file, t.name, n)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].test != items[j].test {
			return items[i].test < items[j].test
		}
		return items[i].hex < items[j].hex
	})
	out := render(items)
	if *write {
		p := filepath.Join(root, "std", "cbor_test.xo")
		src, err := os.ReadFile(p)
		check(err)
		s2, err := replaceBlock(string(src), out)
		check(err)
		check(os.WriteFile(p, []byte(s2), 0o644))
		fmt.Fprintf(os.Stderr, "cborgotests: wrote %s (%d items)\n", p, len(items))
		return
	}
	os.Stdout.WriteString(out)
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

// render is the generated Xo file.
func render(items []item) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/cborgotests from fxamacker/cbor v2.9.0's test tables\n")
	b.WriteString("// (MIT): decode_test.go's unmarshalTests and invalidCBORUnmarshalTests, and\n")
	b.WriteString("// encode_test.go's marshalTests (their encoded data). std/cbor_test.xo's\n")
	b.WriteString("// property draws from CG_TABLE, so each item is checked against fxamacker\n")
	b.WriteString("// through internal/goref/cbor (kind check). Each item carries the Go test\n")
	b.WriteString("// that holds it: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   decode_test.go's reflect.Type tables: the target Go type, not a CBOR item\n")
	b.WriteString("//   stream_test.go, bench_test.go: io interfaces and benchmarks\n")
	b.WriteString("//   example_test.go, json_test.go: the Go API's examples and JSON options\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/cborgotests -write\n")
	b.WriteString("/// CBOR items of fxamacker/cbor's own test tables, as hex.\n")
	b.WriteString("const CG_TABLE: List[Str] = [\n")
	for _, it := range items {
		fmt.Fprintf(&b, "\t// go: %s\n\t%s,\n", it.test, xoStr(it.hex))
	}
	b.WriteString("]\n")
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
