// Command urlgotests writes the corpus of std/url's Go test parity (task
// #1644): Go 1.26.11 net/url's exported-API tables, each case's answer
// asked of Go through internal/goref/neturl.
//
//	go run ./scripts/urlgotests          # print the corpus file
//	go run ./scripts/urlgotests -write   # write it
//
// The tables, and the Go test that holds each:
//
//	url_test.go urltests                TestParse (the parsed URL's String)
//	url_test.go TestParseErrors.tests   TestParseErrors
//	url_test.go parseRequestURLTests    TestParseRequestURI
//	url_test.go unescapeTests           TestUnescape (query, and path for
//	                                    the inputs with a plus)
//	url_test.go queryEscapeTests        TestQueryEscape
//	url_test.go pathEscapeTests         TestPathEscape
//	url_test.go resolveReferenceTests   TestResolveReference (base, ref)
//	url_test.go parseTests              TestParseQuery
//	url_test.go TestURLHostnameAndPort  the Host field through Hostname/Port
//	url_test.go encodeQueryTests        TestEncodeQuery (Values.Add, Encode)
//	url_test.go TestJoinPath            JoinPath
//
// Skipped, with reasons:
//
//	TestQueryValues, TestParseQueryLimits, TestParseStrictIpv6,
//	TestShouldEscape, TestStarRequest, TestJSON, TestGob,
//	TestURLErrorImplementsNetError      internals or Go-only values
//	TestResolvePath, TestRejectControlCharacters  unexported helpers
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
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// row is one corpus case: the fields asked of the reference, its answer,
// and the Go test it cites.
type row struct {
	fields []string
	want   string
}

// group is one const block and its citations.
type group struct {
	name  string
	tests []string
	rows  []row
}

func main() {
	write := flag.Bool("write", false, "write the corpus file")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	defer os.RemoveAll(filepath.Dir(ref))
	src, err := goroot()
	check(err)
	file := filepath.Join(src, "url_test.go")
	var groups []*group
	add := func(name, kind string, tests []string, rows []row) {
		answers := askAll(ref, kind, rows)
		for i := range rows {
			if answers[i] == nil {
				check(fmt.Errorf("%s %q: no answer", name, rows[i].fields[0]))
			}
			rows[i].want = string(answers[i])
		}
		groups = append(groups, &group{name: name, tests: tests, rows: rows})
	}
	// parse: urltests and the parse error table
	var parse []row
	for _, s := range firstStrings(file, "urltests", 0) {
		parse = append(parse, row{fields: []string{s}})
	}
	for _, s := range localStrings(file, "TestParseErrors", "tests", "in") {
		parse = append(parse, row{fields: []string{s}})
	}
	add("URL_PARSE", "parse", []string{"TestParse", "TestParseErrors"}, parse)

	add("URL_REQUEST", "request", []string{"TestParseRequestURI"}, rowsOf(firstStrings(file, "parseRequestURLTests", 0)))
	add("URL_UNESCAPE_QUERY", "unescape", []string{"TestUnescape"},
		prefixed("query", firstStrings(file, "unescapeTests", 0)))
	add("URL_UNESCAPE_PATH", "unescape", []string{"TestUnescape"},
		prefixed("path", plusToSpace(firstStrings(file, "unescapeTests", 0))))
	add("URL_ESCAPE_QUERY", "escape", []string{"TestQueryEscape"}, prefixed("query", firstStrings(file, "queryEscapeTests", 0)))
	add("URL_ESCAPE_PATH", "escape", []string{"TestPathEscape"}, prefixed("path", firstStrings(file, "pathEscapeTests", 0)))
	add("URL_RESOLVE", "resolve", []string{"TestResolveReference"}, firstTwoStrings(file, "resolveReferenceTests"))
	add("URL_QUERY", "query", []string{"TestParseQuery"}, rowsOf(keyedOrFirst(file, "parseTests", func(key string, i int, e ast.Expr) bool {
		return key == "query"
	})))

	var hostport []row
	for _, s := range localStrings(file, "TestURLHostnameAndPort", "tests", "in") {
		hostport = append(hostport, row{fields: []string{s}})
	}
	add("URL_HOSTPORT", "hostport", []string{"TestURLHostnameAndPort"}, hostport)

	var encode []row
	for _, pairs := range valuesPairs(file, "encodeQueryTests") {
		var flat []string
		for _, kv := range pairs {
			flat = append(flat, kv[0], kv[1])
		}
		encode = append(encode, row{fields: flat})
	}
	add("URL_ENCODE", "encode", []string{"TestEncodeQuery"}, encode)

	add("URL_JOIN", "join", []string{"TestJoinPath"}, joinRows(file))

	// the tables that build URL values directly; their want is Go's, and
	// the reference must agree with it
	addURL := func(name, kind string, tests []string, rows []row) {
		answers := askAll(ref, kind, rows)
		for i := range rows {
			got := string(answers[i])
			if got != "ok "+rows[i].want {
				check(fmt.Errorf("%s %q: the reference answered %q, go's table wants %q", name, rows[i].fields, got, "ok "+rows[i].want))
			}
			rows[i].want = got
		}
		groups = append(groups, &group{name: name, tests: tests, rows: rows})
	}
	addURL("URL_STRING", "string", []string{"TestURLString"}, stringURLRows(file))
	addURL("URL_REDACTED", "redacted", []string{"TestURLRedacted"}, redactedRows(file))
	addURL("URL_REQUESTURI", "requ", []string{"TestRequestURI"}, requriRows(file))
	out := render(groups)
	if *write {
		dir := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "urlgotests")
		check(os.MkdirAll(dir, 0o755))
		p := filepath.Join(dir, "urlgotests_test.xo")
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "urlgotests: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(out)
}

// urlSpec is a url.URL composite literal as the reference's fixed field
// list (scheme, opaque, user, has_user, has_pass, password, host, path,
// raw_path, raw_query, force_query, fragment, raw_fragment, omit_host).
func urlSpec(e ast.Expr) ([]string, bool) {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	f := make([]string, 14)
	for _, el := range cl.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return nil, false
		}
		id, ok := kv.Key.(*ast.Ident)
		if !ok {
			return nil, false
		}
		switch id.Name {
		case "Scheme", "Opaque", "Host", "Path", "RawPath", "RawQuery", "Fragment", "RawFragment":
			s, ok := strLit(kv.Value)
			if !ok {
				return nil, false
			}
			i := map[string]int{"Scheme": 0, "Opaque": 1, "Host": 6, "Path": 7, "RawPath": 8, "RawQuery": 9, "Fragment": 11, "RawFragment": 12}[id.Name]
			f[i] = s
		case "ForceQuery", "OmitHost":
			b, ok := kv.Value.(*ast.Ident)
			if !ok || (b.Name != "true" && b.Name != "false") {
				return nil, false
			}
			i := 10
			if id.Name == "OmitHost" {
				i = 13
			}
			if b.Name == "true" {
				f[i] = "1"
			}
		case "User":
			call, ok := kv.Value.(*ast.CallExpr)
			if !ok || len(call.Args) < 1 || len(call.Args) > 2 {
				return nil, false
			}
			fn, ok := call.Fun.(*ast.Ident)
			if !ok || (fn.Name != "User" && fn.Name != "UserPassword") {
				return nil, false
			}
			name, ok := strLit(call.Args[0])
			if !ok {
				return nil, false
			}
			f[2], f[3] = name, "1"
			if fn.Name == "UserPassword" {
				pass, ok := strLit(call.Args[1])
				if !ok {
					return nil, false
				}
				f[4], f[5] = "1", pass
			}
		default:
			return nil, false
		}
	}
	return f, true
}

// keyedRow returns the row's url literal and want, keyed or positional.
func keyedRow(cl *ast.CompositeLit) ([]string, string, bool) {
	var urlExpr ast.Expr
	var want string
	haveURL, haveWant := false, false
	for i, el := range cl.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			id, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			switch id.Name {
			case "url":
				urlExpr, haveURL = kv.Value, true
			case "want", "out":
				want, haveWant = strLit(kv.Value)
			}
			continue
		}
		if i == 0 {
			urlExpr, haveURL = el, true
		} else if i == 1 {
			want, haveWant = strLit(el)
		}
	}
	if !haveURL || !haveWant {
		return nil, "", false
	}
	f, ok := urlSpec(urlExpr)
	return f, want, ok
}

// stringURLRows reads stringURLTests.
func stringURLRows(file string) []row {
	var out []row
	eachRow(file, "stringURLTests", func(cl *ast.CompositeLit) {
		if f, want, ok := keyedRow(cl); ok {
			out = append(out, row{fields: f, want: want})
		}
	})
	return out
}

// requriRows reads requritests.
func requriRows(file string) []row {
	var out []row
	eachRow(file, "requritests", func(cl *ast.CompositeLit) {
		if f, want, ok := keyedRow(cl); ok {
			out = append(out, row{fields: f, want: want})
		}
	})
	return out
}

// redactedRows reads TestURLRedacted's cases.
func redactedRows(file string) []row {
	var out []row
	eachLocalRow(file, "TestURLRedacted", "cases", func(cl *ast.CompositeLit) {
		if f, want, ok := keyedRow(cl); ok {
			out = append(out, row{fields: f, want: want})
		}
	})
	return out
}

func rowsOf(ss []string) []row {
	var out []row
	for _, s := range ss {
		out = append(out, row{fields: []string{s}})
	}
	return out
}

func prefixed(prefix string, ss []string) []row {
	var out []row
	for _, s := range ss {
		out = append(out, row{fields: []string{prefix, s}})
	}
	return out
}

// plusToSpace keeps the unescape rows Go's TestUnescape runs through
// PathUnescape: only the inputs with a plus (as %20).
func plusToSpace(ss []string) []string {
	var out []string
	for _, s := range ss {
		if strings.Contains(s, "+") {
			out = append(out, strings.ReplaceAll(s, "+", "%20"))
		}
	}
	return out
}

// askAll runs the reference once over every row.
func askAll(ref, kind string, rows []row) [][]byte {
	cmd := exec.Command(ref)
	var in, out bytes.Buffer
	for _, r := range rows {
		b, err := json.Marshal(r.fields)
		check(err)
		fmt.Fprintf(&in, "0 %s %s\n", kind, hex.EncodeToString(b))
	}
	var errb bytes.Buffer
	cmd.Stdin = &in
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		check(fmt.Errorf("the reference: %v\n%s", err, errb.String()))
	}
	answers := make([][]byte, len(rows))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	i := 0
	for sc.Scan() && i < len(rows) {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			answers[i] = []byte{}
			i++
			continue
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			return answers
		}
		answers[i] = b
		i++
	}
	return answers
}

// firstStrings reads the first string literal of each row of a package
// var's table.
func firstStrings(path, name string, field int) []string {
	return keyedOrFirst(path, name, func(key string, i int, e ast.Expr) bool {
		return i == field
	})
}

// firstTwoStrings reads the first two fields of each row (resolve tests).
func firstTwoStrings(path, name string) []row {
	var out []row
	eachRow(path, name, func(r *ast.CompositeLit) {
		if len(r.Elts) < 2 {
			return
		}
		a, ok1 := strLit(r.Elts[0])
		b, ok2 := strLit(r.Elts[1])
		if ok1 && ok2 {
			out = append(out, row{fields: []string{a, b}})
		}
	})
	return out
}

// keyedOrFirst extracts one field per row: by key when the row is keyed,
// else by position.
func keyedOrFirst(path, name string, pick func(key string, i int, e ast.Expr) bool) []string {
	var out []string
	eachRow(path, name, func(r *ast.CompositeLit) {
		for i, e := range r.Elts {
			key := ""
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok {
					key = id.Name
				}
				if !pick(key, i, kv.Value) {
					continue
				}
				if s, ok := strLit(kv.Value); ok {
					out = append(out, s)
				}
				continue
			}
			if pick("", i, e) {
				if s, ok := strLit(e); ok {
					out = append(out, s)
				}
			}
		}
	})
	return out
}

// eachRow calls fn for each row of a package-level table.
func eachRow(path, name string, fn func(*ast.CompositeLit)) {
	eachComposite(path, name, fn)
}

// eachComposite walks the package var's elements.
func eachComposite(path, name string, fn func(*ast.CompositeLit)) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	check(err)
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range cl.Elts {
			if r, ok := e.(*ast.CompositeLit); ok {
				fn(r)
			}
		}
		return false
	})
}

// localStrings reads a field of a table declared inside a function.
func localStrings(path, fn, name string, keys ...string) []string {
	var out []string
	eachLocalRow(path, fn, name, func(r *ast.CompositeLit) {
		for _, e := range r.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			id, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			for _, k := range keys {
				if id.Name != k {
					continue
				}
				if s, ok := strLit(kv.Value); ok {
					out = append(out, s)
				}
			}
		}
	})
	return out
}

// eachLocalRow finds `<name> := []struct{...}{...}` inside the named func.
func eachLocalRow(path, fnName, name string, fn func(*ast.CompositeLit)) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	check(err)
	ast.Inspect(f, func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != fnName {
			return true
		}
		ast.Inspect(fd.Body, func(y ast.Node) bool {
			as, ok := y.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
				return true
			}
			id, ok := as.Lhs[0].(*ast.Ident)
			if !ok || id.Name != name {
				return true
			}
			cl, ok := as.Rhs[0].(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, e := range cl.Elts {
				if r, ok := e.(*ast.CompositeLit); ok {
					fn(r)
				}
			}
			return false
		})
		return false
	})
}

// valuesPairs reads encodeQueryTests: each row's Values map as pairs.
func valuesPairs(path, name string) [][][2]string {
	var out [][][2]string
	eachRow(path, name, func(r *ast.CompositeLit) {
		if len(r.Elts) == 0 {
			out = append(out, nil)
			return
		}
		vm, ok := r.Elts[0].(*ast.CompositeLit)
		if !ok {
			out = append(out, nil)
			return
		}
		var pairs [][2]string
		for _, e := range vm.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			k, ok := strLit(kv.Key)
			if !ok {
				continue
			}
			vs, ok := kv.Value.(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, ve := range vs.Elts {
				if v, ok := strLit(ve); ok {
					pairs = append(pairs, [2]string{k, v})
				}
			}
		}
		out = append(out, pairs)
	})
	return out
}

// joinRows reads TestJoinPath: base and elements.
func joinRows(path string) []row {
	var out []row
	eachLocalRow(path, "TestJoinPath", "tests", func(r *ast.CompositeLit) {
		base, elem := "", []string{}
		for _, e := range r.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			id, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			switch id.Name {
			case "base":
				base, _ = strLit(kv.Value)
			case "elem":
				elem = stringList(kv.Value)
			}
		}
		fields := append([]string{base}, elem...)
		out = append(out, row{fields: fields})
	})
	return out
}

// stringList evaluates a []string literal.
func stringList(e ast.Expr) []string {
	var out []string
	switch x := e.(type) {
	case *ast.Ident:
		if x.Name == "nil" {
			return nil
		}
	case *ast.CompositeLit:
		for _, el := range x.Elts {
			if s, ok := strLit(el); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

// strLit evaluates a string literal.
func strLit(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// render is the corpus file.
func render(groups []*group) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/urlgotests from Go 1.26.11 net/url's test\n")
	b.WriteString("// tables (BSD), each case's answer asked of Go through\n")
	b.WriteString("// internal/goref/neturl. Each block cites the Go tests it ports\n")
	b.WriteString("// (the // go: comments scripts/gotestparity counts).\n")
	b.WriteString("// Skipped, with reasons: stringURLTests and requritests (they build\n")
	b.WriteString("// URL values directly, not from text), TestURLRedacted (URL values;\n")
	b.WriteString("// userinfo redaction is in std's own tests), and the internals tests\n")
	b.WriteString("// (QueryValues, ParseQueryLimits, ParseStrictIpv6, ShouldEscape,\n")
	b.WriteString("// StarRequest, JSON, Gob, URLErrorImplementsNetError, ResolvePath,\n")
	b.WriteString("// RejectControlCharacters).\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/urlgotests -write\n\n")
	b.WriteString("use std/url\n\n")
	for _, g := range groups {
		names := append([]string(nil), g.tests...)
		sortStrings(names)
		for _, t := range names {
			b.WriteString("/// go: " + t + "\n")
		}
		switch g.name {
		case "URL_RESOLVE":
			b.WriteString("const " + g.name + ": List[(Str, Str, Str)] = [\n")
			for _, r := range g.rows {
				fmt.Fprintf(&b, "\t(%s, %s, %s),\n", xoStr(r.fields[0]), xoStr(r.fields[1]), xoStr(r.want))
			}
		case "URL_ENCODE":
			b.WriteString("const " + g.name + ": List[(List[(Str, Str)], Str)] = [\n")
			for _, r := range g.rows {
				var pairs []string
				for i := 0; i+1 < len(r.fields); i += 2 {
					pairs = append(pairs, "("+xoStr(r.fields[i])+", "+xoStr(r.fields[i+1])+")")
				}
				fmt.Fprintf(&b, "\t([%s], %s),\n", strings.Join(pairs, ", "), xoStr(r.want))
			}
		case "URL_JOIN":
			b.WriteString("const " + g.name + ": List[(Str, List[Str], Str)] = [\n")
			for _, r := range g.rows {
				var elems []string
				for _, s := range r.fields[1:] {
					elems = append(elems, xoStr(s))
				}
				fmt.Fprintf(&b, "\t(%s, [%s], %s),\n", xoStr(r.fields[0]), strings.Join(elems, ", "), xoStr(r.want))
			}
		case "URL_STRING", "URL_REDACTED", "URL_REQUESTURI":
			b.WriteString("const " + g.name + ": List[(List[Str], Str)] = [\n")
			for _, r := range g.rows {
				var fs []string
				for _, s := range r.fields {
					fs = append(fs, xoStr(s))
				}
				fmt.Fprintf(&b, "\t([%s], %s),\n", strings.Join(fs, ", "), xoStr(r.want))
			}
		default:
			if len(g.rows) > 0 && len(g.rows[0].fields) == 2 {
				b.WriteString("const " + g.name + ": List[(Str, Str, Str)] = [\n")
				for _, r := range g.rows {
					fmt.Fprintf(&b, "\t(%s, %s, %s),\n", xoStr(r.fields[0]), xoStr(r.fields[1]), xoStr(r.want))
				}
				break
			}
			b.WriteString("const " + g.name + ": List[(Str, Str)] = [\n")
			for _, r := range g.rows {
				fmt.Fprintf(&b, "\t(%s, %s),\n", xoStr(r.fields[0]), xoStr(r.want))
			}
		}
		b.WriteString("]\n\n")
	}
	b.WriteString(interp)
	return b.String()
}

func sortStrings(ss []string) {
	for i := 1; i < len(ss); i++ {
		for j := i; j > 0 && ss[j] < ss[j-1]; j-- {
			ss[j], ss[j-1] = ss[j-1], ss[j]
		}
	}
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

// interp is the corpus test: std/url's answer to each case, rendered as
// the reference does.
const interp = `fn u_bad(bad: List[Str]) {
  if !bad.is_empty() {
    fault("${bad.len()} cases differ, first: ${bad[0]}")
  }
}

test "go's net/url parse tables answer as go does (task #1644)" {
  var bad: List[Str] = []
  for (raw, want) in URL_PARSE {
    let got = match url.parse(raw) {
      Ok(u) => "ok " + u.display()
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("parse ${raw.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's ParseRequestURI table answers as go does (task #1644)" {
  var bad: List[Str] = []
  for (raw, want) in URL_REQUEST {
    let got = match url.parse_request_uri(raw) {
      Ok(u) => "ok " + u.display()
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("request ${raw.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

fn u_unescape(which: Str, s: Str) -> Str {
  let r = if which == "query" { url.query_unescape(s) } else { url.path_unescape(s) }
  match r {
    Ok(x) => "ok " + x
    Err(e) => "err " + e.display()
  }
}

test "go's unescape tables answer as go does (task #1644)" {
  var bad: List[Str] = []
  for (which, s, want) in URL_UNESCAPE_QUERY {
    let got = u_unescape(which, s)
    if got != want {
      bad.push("unescape ${which} ${s.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  for (which, s, want) in URL_UNESCAPE_PATH {
    let got = u_unescape(which, s)
    if got != want {
      bad.push("unescape ${which} ${s.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's escape tables answer as go does (task #1644)" {
  var bad: List[Str] = []
  for (which, s, want) in URL_ESCAPE_QUERY {
    let got = "ok " + if which == "query" { url.query_escape(s) } else { url.path_escape(s) }
    if got != want {
      bad.push("escape ${which} ${s.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  for (which, s, want) in URL_ESCAPE_PATH {
    let got = "ok " + if which == "query" { url.query_escape(s) } else { url.path_escape(s) }
    if got != want {
      bad.push("escape ${which} ${s.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's ResolveReference table answers as go does (task #1644)" {
  var bad: List[Str] = []
  for (base, rel, want) in URL_RESOLVE {
    let got = match url.parse(base) {
      Ok(b) => match b.parse_ref(rel) {
        Ok(u) => "ok " + u.display()
        Err(e) => "err " + e.display()
      }
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("resolve ${base.quote()} ${rel.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's ParseQuery table answers as go does (task #1644)" {
  var bad: List[Str] = []
  for (raw, want) in URL_QUERY {
    let got = match url.parse_query(raw) {
      Ok(v) => "ok " + v.encode()
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("query ${raw.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's Hostname and Port table answers as go does (task #1644)" {
  var bad: List[Str] = []
  for (host, want) in URL_HOSTPORT {
    let u = url.Url{host: host}
    let got = "ok " + u.hostname() + "|" + u.port()
    if got != want {
      bad.push("hostport ${host.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's EncodeQuery table answers as go does (task #1644)" {
  var bad: List[Str] = []
  for (pairs, want) in URL_ENCODE {
    var v = url.values()
    for (k, x) in pairs {
      v.add(k, x)
    }
    let got = "ok " + v.encode()
    if got != want {
      bad.push("encode: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

fn u_from(f: List[Str]) -> url.Url {
  let user = if f[3] != "1" {
    None
  } else if f[4] == "1" {
    Some(url.Userinfo{username: f[2], password: Some(f[5])})
  } else {
    Some(url.Userinfo{username: f[2]})
  }
  url.Url{scheme: f[0], opaque: f[1], user: user, host: f[6], path: f[7], raw_path: f[8], raw_query: f[9], omit_host: f[13] == "1", force_query: f[10] == "1", fragment: f[11], raw_fragment: f[12]}
}

test "go's URL value tables answer as go does (task #1644)" {
  var bad: List[Str] = []
  for (f, want) in URL_STRING {
    let got = "ok " + u_from(f).display()
    if got != want {
      bad.push("string: got ${got.quote()}, go ${want.quote()}")
    }
  }
  for (f, want) in URL_REDACTED {
    let got = "ok " + u_from(f).redacted()
    if got != want {
      bad.push("redacted: got ${got.quote()}, go ${want.quote()}")
    }
  }
  for (f, want) in URL_REQUESTURI {
    let got = "ok " + u_from(f).request_uri()
    if got != want {
      bad.push("request uri: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}

test "go's JoinPath table answers as go does (task #1644)" {
  var bad: List[Str] = []
  for (base, elems, want) in URL_JOIN {
    let got = match url.join_path(base, elems) {
      Ok(s) => "ok " + s
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("join ${base.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  u_bad(bad)
}
`

// goroot is the Go tree holding the net/url tests.
func goroot() (string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", err
	}
	return filepath.Join(strings.TrimSpace(string(out)), "src", "net", "url"), nil
}

// buildRef builds internal/goref/neturl and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "urlgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-neturl")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "neturl")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/neturl: %v\n%s", err, out)
	}
	return bin, nil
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
		fmt.Fprintln(os.Stderr, "urlgotests:", err)
		os.Exit(1)
	}
}
