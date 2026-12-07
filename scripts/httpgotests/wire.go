package main

// Part 2 of task #1643: net/http's HTTP/1.1 read tables (TestReadRequest's
// reqTests, TestReadRequest_Bad's badRequestTests, TestReadResponse's
// respTests and TestReadResponseErrors' cases) through std/http's HTTP/1.1
// parser. The raw messages are taken from readrequest_test.go and
// response_test.go with go/ast (string literals and their concatenations,
// reqBytes, and TestReadResponseErrors' status, version and contentLength
// helpers, written out here as the test writes them); Go's answers come
// from internal/goref/http (net/http's ReadRequest with its server's
// checks, ReadResponse to the request's method), whose rendering the
// parser's tests in std/native/llrt/http1_test.xo already compare with
// (task #1489). The rows go into a marked block of that test file, which
// runs them through h1_request_answer and h1_response_answer.

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type wireRow struct {
	T, Kind, Method string
	Msg             []byte
	Want            string
}

// strExpr folds a string expression of literals, +, parentheses and
// reqBytes; ok is false for anything else.
func strExpr(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.ParenExpr:
		return strExpr(e.X)
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := strExpr(e.X)
		b, ok2 := strExpr(e.Y)
		return a + b, ok1 && ok2
	case *ast.CallExpr:
		id, ok := e.Fun.(*ast.Ident)
		if !ok || len(e.Args) != 1 {
			return "", false
		}
		s, ok := strExpr(e.Args[0])
		if !ok {
			return "", false
		}
		switch id.Name {
		case "reqBytes": // readrequest_test.go's
			return strings.ReplaceAll(strings.TrimSpace(s), "\n", "\r\n") + "\r\n\r\n", true
		case "string":
			return s, true
		}
	}
	return "", false
}

// field is a composite literal's element by key, or by position when the
// literal has no keys.
func field(cl *ast.CompositeLit, key string, pos int) ast.Expr {
	for i, e := range cl.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == key {
				return kv.Value
			}
			continue
		}
		if i == pos {
			return e
		}
	}
	return nil
}

// respMethod is the method of a respTest's Resp.Request (dummyReq("HEAD")),
// GET when it names none.
func respMethod(e ast.Expr) string {
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return "GET"
	}
	r := field(cl, "Request", -1)
	if ce, ok := r.(*ast.CallExpr); ok && len(ce.Args) == 1 {
		if s, ok := strExpr(ce.Args[0]); ok {
			return s
		}
	}
	return "GET"
}

func varTable(f *ast.File, name string) *ast.CompositeLit {
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, s := range gd.Specs {
			vs := s.(*ast.ValueSpec)
			if len(vs.Names) == 1 && vs.Names[0].Name == name && len(vs.Values) == 1 {
				cl, _ := vs.Values[0].(*ast.CompositeLit)
				return cl
			}
		}
	}
	return nil
}

// wireInputs reads the four tables' messages; skippedN counts the
// elements whose message is not a foldable string.
func wireInputs(dir string) (rows []wireRow, skippedN int, err error) {
	fset := token.NewFileSet()
	rq, err := parser.ParseFile(fset, filepath.Join(dir, "readrequest_test.go"), nil, 0)
	if err != nil {
		return nil, 0, err
	}
	rs, err := parser.ParseFile(fset, filepath.Join(dir, "response_test.go"), nil, 0)
	if err != nil {
		return nil, 0, err
	}
	addReq := func(t string, e ast.Expr) {
		if s, ok := strExpr(e); ok {
			rows = append(rows, wireRow{T: t, Kind: "request", Msg: []byte(s)})
		} else {
			skippedN++
		}
	}
	for name, test := range map[string]string{"reqTests": "TestReadRequest", "badRequestTests": "TestReadRequest_Bad"} {
		cl := varTable(rq, name)
		if cl == nil {
			return nil, 0, fmt.Errorf("readrequest_test.go has no table %s", name)
		}
		pos := 0
		if name == "badRequestTests" {
			pos = 1
		}
		for _, e := range cl.Elts {
			el := e.(*ast.CompositeLit)
			addReq(test, field(el, "req", pos))
		}
	}
	cl := varTable(rs, "respTests")
	if cl == nil {
		return nil, 0, fmt.Errorf("response_test.go has no table respTests")
	}
	for _, e := range cl.Elts {
		el := e.(*ast.CompositeLit)
		if s, ok := strExpr(field(el, "Raw", 0)); ok {
			rows = append(rows, wireRow{T: "TestReadResponse", Kind: "response", Method: respMethod(field(el, "Resp", 1)), Msg: []byte(s)})
		} else {
			skippedN++
		}
	}
	// TestReadResponseErrors: its `tests := []testCase{...}` and helpers
	var errs *ast.CompositeLit
	for _, d := range rs.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "TestReadResponseErrors" {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
				if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == "tests" {
					errs, _ = as.Rhs[0].(*ast.CompositeLit)
					return false
				}
			}
			return true
		})
	}
	if errs == nil {
		return nil, 0, fmt.Errorf("TestReadResponseErrors has no tests literal")
	}
	for _, e := range errs.Elts {
		var msg string
		ok := false
		switch e := e.(type) {
		case *ast.CompositeLit:
			msg, ok = strExpr(field(e, "in", 1))
		case *ast.CallExpr:
			id, _ := e.Fun.(*ast.Ident)
			var a []string
			ok = id != nil
			for _, x := range e.Args {
				if s, sok := strExpr(x); sok {
					a = append(a, s)
				}
			}
			switch {
			case !ok:
			case id.Name == "status" && len(a) >= 1:
				msg = "HTTP/1.1 " + a[0] + "\r\nFoo: bar\r\n\r\n"
			case id.Name == "version" && len(a) >= 1:
				msg = a[0] + " 200 OK\r\n\r\n"
			case id.Name == "contentLength" && len(a) >= 2:
				msg = fmt.Sprintf("HTTP/1.1 %s\r\n%s", a[0], a[1])
			default:
				ok = false
			}
		}
		if ok {
			rows = append(rows, wireRow{T: "TestReadResponseErrors", Kind: "response", Method: "GET", Msg: []byte(msg)})
		} else {
			skippedN++
		}
	}
	return rows, skippedN, nil
}

// wireAnswers fills each row's Want from internal/goref/http.
func wireAnswers(root string, rows []wireRow) error {
	var in bytes.Buffer
	for i, r := range rows {
		b := r.Msg
		if r.Kind == "response" {
			var n [2]byte
			binary.BigEndian.PutUint16(n[:], uint16(len(r.Method)))
			b = append(append(n[:], r.Method...), r.Msg...)
		}
		fmt.Fprintf(&in, "%d %s %s\n", i, r.Kind, hex.EncodeToString(b))
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "http")
	cmd.Stdin = &in
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("internal/goref/http: %v\n%s", err, stderr.String())
	}
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		id, ans, ok := strings.Cut(l, " ")
		i, err := strconv.Atoi(id)
		if !ok || err != nil || i < 0 || i >= len(rows) {
			return fmt.Errorf("internal/goref/http: bad line %q", l)
		}
		rows[i].Want = ans
		n++
	}
	if n != len(rows) {
		return fmt.Errorf("internal/goref/http answered %d of %d", n, len(rows))
	}
	return nil
}

const wireBegin = "// BEGIN scripts/httpgotests wire rows"
const wireEnd = "// END scripts/httpgotests wire rows"

func wireBlock(rows []wireRow, skippedN int, goVersion string) string {
	var b strings.Builder
	b.WriteString(wireBegin + "\n")
	fmt.Fprintf(&b, `// net/http's HTTP/1.1 read tables (%s; Go's net/http tests are
// Copyright 2009 The Go Authors, BSD-style license) through this parser
// (task #1643, part 2): TestReadRequest's reqTests, TestReadRequest_Bad's
// badRequestTests, TestReadResponse's respTests (to the method of each
// case's Request) and TestReadResponseErrors' cases, each answered by
// internal/goref/http (net/http's ReadRequest with its server's checks,
// or ReadResponse) as the task #1489 rows above. %d table elements whose
// message is built at run time are not here. Do not edit: regenerate with
// go run ./scripts/httpgotests -write.

/// (Go test, kind, the response's request method, message hex, Go's answer)
const H1_GO: List[(Str, Str, Str, Str, Str)] = [
`, goVersion, skippedN)
	for _, r := range rows {
		fmt.Fprintf(&b, "  // go: %s\n  (%s, %s, %s, %s, %s),\n", r.T, xoStr(r.T), xoStr(r.Kind), xoStr(r.Method), xoStr(hex.EncodeToString(r.Msg)), xoStr(r.Want))
	}
	b.WriteString(`]

/// The rows whose answer is not net/http's.
fn h1_go_check(rows: List[(Str, Str, Str, Str, Str)]) -> List[Str] {
  var bad: List[Str] = []
  for r in rows {
    let msg = Bytes.from_hex(r.3).or_fault("hex")
    let got = if r.1 == "request" { h1_request_answer(msg) } else { h1_response_answer(r.2, msg) }
    if got != r.4 {
      bad.push("${r.0} ${msg.to_str_lossy().quote()}: got ${got}, Go ${r.4}")
    }
  }
  bad
}

test "net/http's HTTP/1.1 read tables agree with the parser (task #1643)" {
  let bad = h1_go_check(H1_GO)
  if !bad.is_empty() {
    fault("${bad.len()} of ${H1_GO.len()} cases differ:\n${bad.join("\n")}")
  }
}

test "the HTTP/1.1 read rows catch a wrong answer: every corrupted want differs (task #1643)" {
  let bad = H1_GO.map(fn(r) -> (Str, Str, Str, Str, Str) { (r.0, r.1, r.2, r.3, r.4 + "!") })
  let diff = h1_go_check(bad)
  if diff.len() != H1_GO.len() {
    fault("${H1_GO.len() - diff.len()} of ${H1_GO.len()} corrupted wants were not caught")
  }
}
`)
	b.WriteString(wireEnd + "\n")
	return b.String()
}

// runWire writes the wire rows into std/native/llrt/http1_test.xo's
// marked block (appended the first time).
func runWire(root, dir, goVersion string, write bool) error {
	rows, skippedN, err := wireInputs(dir)
	if err != nil {
		return err
	}
	if err := wireAnswers(root, rows); err != nil {
		return err
	}
	block := wireBlock(rows, skippedN, goVersion)
	if !write {
		fmt.Print(block)
		return nil
	}
	p := filepath.Join(root, "std", "native", "llrt", "http1_test.xo")
	old, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(old)
	i, j := strings.Index(s, wireBegin), strings.Index(s, wireEnd)
	switch {
	case i < 0 && j < 0:
		s = strings.TrimRight(s, "\n") + "\n\n" + block
	case i >= 0 && j > i:
		s = s[:i] + block + s[j+len(wireEnd)+1:]
	default:
		return fmt.Errorf("%s: unbalanced %q markers", p, wireBegin)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}
