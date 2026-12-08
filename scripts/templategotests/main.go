// Command templategotests writes the corpus that runs Go's template test
// data through std/template (task #1711): text/template's execTests rows
// whose data has a JSON form, and html/template's inline execute cases.
// Each case is a request to internal/goref/template (Go's own
// text/template and html/template) and its answer: the output, or "err:"
// and Go's error text. The corpus is
// internal/stdtest/testdata/corpus/templategotests, which TestStdCorpora
// runs on every backend.
//
//	go run ./scripts/templategotests          # print the corpus
//	go run ./scripts/templategotests -write   # write it
//
// Each row carries the Go test that holds it: the // go: citation
// scripts/gotestparity counts.
//
// Skipped, with reasons (the generated header repeats them):
//
//	execTests rows whose data is not JSON  Go structs, pointers, method
//	   values, channels and complex numbers have no json.Value
//	   (tVal, tSliceOfNil, ...)
//	execTests rows whose template calls Go's funcMap  std/template's
//	   parse rejects the name too, so the row would only repeat a parse
//	   error, not the test's subject (add, typeOf, ...)
//	html/template's Clone, Templates and parse-tree tests  std's Template
//	   is a value and has no Clone or Templates API
//	html/template's escaping internals (DecodeCSS, EscapeMap, ...)  they
//	   call unexported functions; their behavior reaches the corpus
//	   through render's output
//	example*, benchmark* and testdata file tests  examples and files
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
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// op is one named template's source.
type op struct {
	Name string `json:"name"`
	Src  string `json:"src"`
}

// row is one corpus case: a request to the reference and its answer.
type row struct {
	cite   string
	html   bool
	ops    []op
	render string
	left   string
	right  string
	data   string // JSON text, "null" for no data
	want   string
}

// skip is a Go test with no case in the corpus, and why; the generated
// header writes it as a // go: citation so gotestparity counts it.
type skip struct {
	name, reason string
}

// skips are html/template's tests outside std/template's exported API.
var skips = func() []skip {
	clone := "std's Template is a value: no Clone, Templates, Lookup or template redirection"
	files := "std has no file or FS template API (ParseFS, ParseFiles, ParseGlob)"
	goAPI := "the case needs a Go funcMap, method value or io.Writer"
	css := "the CSS decoder is unexported; rendering covers styles through render"
	var out []skip
	add := func(reason string, names ...string) {
		for _, n := range names {
			out = append(out, skip{name: n, reason: reason})
		}
	}
	add(clone,
		"TestAddParseTreeHTML", "TestAddParseTreeToUnparsedTemplate", "TestClone",
		"TestCloneCrash", "TestCloneGrowth", "TestClonePipe", "TestCloneRedefinedName",
		"TestCloneThenParse", "TestEmptyTemplateCloneCrash", "TestExecuteOnNewTemplate",
		"TestFuncMapWorksAfterClone", "TestRedefineNestedByNameAfterExecution",
		"TestRedefineNestedByTemplateAfterExecution", "TestTemplateClone",
		"TestTemplateCloneExecuteRace", "TestTemplateCloneLookup",
		"TestTemplateFuncsAfterClone", "TestTemplateLookUp", "TestTemplates")
	add(files, "TestParseFS", "TestParseFiles", "TestParseFilesWithData",
		"TestParseGlob", "TestParseGlobWithData", "TestParseZipFS")
	add(goAPI, "TestExecError", "TestExecuteError", "TestExecuteGivesExecError",
		"TestExecutePanicDuringCall", "TestJSStrEscaper", "TestMultiExecute",
		"TestRecursiveExecute", "TestRecursiveExecuteViaMethod", "TestRedundantFuncs")
	add(css, "TestDecodeCSS")
	return out
}()

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	rows := execRows()
	rows = append(rows, htmlRows()...)
	rows = append(rows, delimRows()...)
	for i := range rows {
		rows[i].want = ask(ref, rows[i])
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].cite != rows[j].cite {
			return rows[i].cite < rows[j].cite
		}
		return rows[i].render+rows[i].ops[0].Src < rows[j].render+rows[j].ops[0].Src
	})
	text := corpus(rows)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "templategotests", "templategotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "templategotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(text)
}

// execRows reads text/template's execTests and keeps the rows whose data
// has a JSON form (JSON data only: see the header for the skips).
func execRows() []row {
	path := filepath.Join(runtime.GOROOT(), "src", "text", "template", "exec_test.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	check(err)
	var out []row
	found := false
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "execTests" || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		found = true
		for _, e := range cl.Elts {
			line, ok := e.(*ast.CompositeLit)
			if !ok {
				continue
			}
			name, ok1 := rowString(line, "name", 0)
			input, ok2 := rowString(line, "input", 1)
			data, ok3 := rowData(line)
			if !ok1 || !ok2 || !ok3 {
				continue
			}
			// rowString unquotes, so input is the source text
			src := input
			out = append(out, row{cite: "TestExecute", ops: []op{{Name: name, Src: src}}, render: name, data: data, left: "{{", right: "}}"})
		}
		return false
	})
	if !found {
		check(fmt.Errorf("exec_test.go: execTests not found"))
	}
	return out
}

// rowString is a positional or named string field of an execTest row.
func rowString(line *ast.CompositeLit, key string, pos int) (string, bool) {
	var e ast.Expr
	if len(line.Elts) > pos && !isKeyed(line.Elts[0]) {
		e = line.Elts[pos]
	} else {
		for _, el := range line.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == key {
				e = kv.Value
			}
		}
	}
	if e == nil {
		return "", false
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func isKeyed(e ast.Expr) bool { _, ok := e.(*ast.KeyValueExpr); return ok }

// rowData evaluates the row's data field as JSON text.
func rowData(line *ast.CompositeLit) (string, bool) {
	var e ast.Expr
	if len(line.Elts) > 3 && !isKeyed(line.Elts[0]) {
		e = line.Elts[3]
	} else {
		for _, el := range line.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "data" {
				e = kv.Value
			}
		}
	}
	if e == nil {
		return "", false
	}
	return evalData(e)
}

// evalData is a JSON text for a data expression: nil, a number, string or
// bool literal, uint(...), and []int{...} or map[string]int{...} of them.
func evalData(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		switch x.Name {
		case "nil":
			return "null", true
		case "true", "false":
			return x.Name, true
		}
	case *ast.BasicLit:
		switch x.Kind {
		case token.INT, token.FLOAT:
			return strings.ReplaceAll(x.Value, "_", ""), true
		case token.STRING:
			s, err := strconv.Unquote(x.Value)
			if err != nil {
				return "", false
			}
			b, err := json.Marshal(s)
			return string(b), err == nil
		}
	case *ast.UnaryExpr:
		if x.Op == token.SUB {
			if s, ok := evalData(x.X); ok {
				return "-" + s, true
			}
		}
	case *ast.ParenExpr:
		return evalData(x.X)
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok && len(x.Args) == 1 {
			switch id.Name {
			case "uint", "uint8", "uint16", "uint32", "uint64", "int", "int8", "int16", "int32", "int64", "float32", "float64":
				return evalData(x.Args[0])
			}
		}
	case *ast.CompositeLit:
		switch x.Type.(type) {
		case *ast.ArrayType:
			var parts []string
			for _, el := range x.Elts {
				s, ok := evalData(el)
				if !ok {
					return "", false
				}
				parts = append(parts, s)
			}
			return "[" + strings.Join(parts, ",") + "]", true
		case *ast.MapType:
			var parts []string
			for _, el := range x.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					return "", false
				}
				k, ok1 := evalData(kv.Key)
				v, ok2 := evalData(kv.Value)
				if !ok1 || !ok2 {
					return "", false
				}
				parts = append(parts, k+":"+v)
			}
			return "{" + strings.Join(parts, ",") + "}", true
		}
	}
	return "", false
}

// htmlRows are html/template's inline execute cases.
func htmlRows() []row {
	r := func(cite, name, src, render, data string, ops ...op) row {
		all := append([]op{{Name: name, Src: src}}, ops...)
		return row{cite: cite, html: true, ops: all, render: render, data: data, left: "{{", right: "}}"}
	}
	idem := `{{define "main"}}<body>{{template "hello"}}</body>{{end}}`
	hello := `{{define "hello"}}Hello, {{"Ladies & Gentlemen!"}}{{end}}`
	return []row{
		r("TestIdempotentExecute", "", idem, "hello", "null", op{"", hello}),
		r("TestIdempotentExecute", "", idem, "main", "null", op{"", hello}),
		r("TestAliasedParseTreeDoesNotOverescape", "foo", "{{.}}", "foo", `"<baz>"`, op{"bar", "{{.}}"}),
		r("TestAliasedParseTreeDoesNotOverescape", "foo", "{{.}}", "bar", `"<baz>"`, op{"bar", "{{.}}"}),
		r("TestErrorOnUndefined", "undefined", "", "undefined", "null"),
		r("TestEmptyTemplateHTML", "page", "", "page", `"nothing"`),
		r("TestOrphanedTemplate", "foo", `<a href="{{.}}">link1</a>`, "foo", "null", op{"foo", "bar"}),
		r("TestMessageForExecuteEmpty", "empty", "", "empty", "0"),
		r("TestUnterminatedStringError", "X", "hello\n\n{{`unterminated\n\n\n\n}}\n some more\n\n", "X", "null"),
		// TestEmptyTemplate: each defn of the case parses into a child named
		// by the case's in, and the last one is executed with in as data.
		r("TestEmptyTemplate", "", "x", "", `""`, op{"", "y"}),
		r("TestEmptyTemplate", "once", "", "once", `"once"`),
		r("TestEmptyTemplate", "twice", "", "twice", `"twice"`, op{"twice", ""}),
		r("TestEmptyTemplate", "twice", "{{.}}", "twice", `"twice"`, op{"twice", "{{.}}"}),
		r("TestEmptyTemplate", "comment", "{{/* a comment */}}", "comment", `"comment"`, op{"comment", "{{/* a comment */}}"}),
		r("TestEmptyTemplate", "twice", "{{.}}", "twice", `"twice"`, op{"twice", ""}),
	}
}

// delimRows are html/template's delimPairs rows of TestDelims.
func delimRows() []row {
	pairs := [][2]string{{"", ""}, {"{{", "}}"}, {"<<", ">>"}, {"|", "|"}, {"(日)", "(本)"}}
	var out []row
	for _, p := range pairs {
		left, right := p[0], p[1]
		trueLeft, trueRight := left, right
		if left == "" {
			trueLeft = "{{"
		}
		if right == "" {
			trueRight = "}}"
		}
		src := trueLeft + ".Str" + trueRight + trueLeft + "/*comment*/" + trueRight + trueLeft + `"` + trueLeft + `"` + trueRight
		out = append(out, row{cite: "TestDelims", html: true, ops: []op{{Name: "delims", Src: src}}, render: "delims", left: left, right: right, data: `{"Str":"Hello, world"}`})
	}
	return out
}

// buildRef builds internal/goref/template and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "templategotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-tmplparity")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "tmplparity")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/tmplparity: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs the reference on one row and returns its answer.
func ask(ref string, r row) string {
	req := map[string]any{
		"html":   r.html,
		"ops":    r.ops,
		"render": r.render,
		"left":   r.left,
		"right":  r.right,
		"data":   json.RawMessage(r.data),
	}
	in, err := json.Marshal(req)
	check(err)
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 render " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		check(fmt.Errorf("goref/template: %v", err))
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		check(fmt.Errorf("goref/template: no answer"))
	}
	id, payload, ok := strings.Cut(sc.Text(), " ")
	if !ok {
		check(fmt.Errorf("goref/template: bad answer %q", sc.Text()))
	}
	_ = id
	var b []byte
	if payload != "" {
		b, err = hex.DecodeString(payload)
		check(err)
	}
	return string(b)
}

// corpus renders the Xo test file.
func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/templategotests from Go's text/template and\n")
	b.WriteString("// html/template tests (go1.26.11; Copyright 2009 The Go Authors,\n")
	b.WriteString("// BSD-style license; task #1711): each row is a request answered by\n")
	b.WriteString("// internal/goref/template (Go's own templates), which std/template\n")
	b.WriteString("// must give exactly: the output, or err: and Go's error text.\n")
	b.WriteString("// Each row carries the Go test that holds it: the // go: citation\n")
	b.WriteString("// scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with reasons:\n")
	b.WriteString("//   execTests rows whose data is not JSON: Go structs, pointers,\n")
	b.WriteString("//     method values, channels and complex numbers (tVal, ...)\n")
	b.WriteString("//   execTests rows that call Go's funcMap: std's parse rejects the\n")
	b.WriteString("//     name too, so the row would only repeat a parse error\n")
	b.WriteString("//   html/template's escaping internals and examples\n")
	for _, s := range skips {
		fmt.Fprintf(&b, "// go: %s skipped: %s\n", s.name, s.reason)
	}
	b.WriteString("// Do not edit: regenerate with go run ./scripts/templategotests -write\n")
	b.WriteString("\nuse std/json\nuse std/template\n\n")
	b.WriteString("/// (the Go test, html mode, the first name and source, added names\n")
	b.WriteString("/// and sources, the rendered name, the delimiters, the data as JSON,\n")
	b.WriteString("/// Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Bool, Str, Str, List[(Str, Str)], Str, Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		var adds []string
		for _, o := range r.ops[1:] {
			adds = append(adds, fmt.Sprintf("(%s, %s)", xoStr(o.Name), xoStr(o.Src)))
		}
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %t, %s, %s, [%s], %s, %s, %s, %s, %s),\n",
			r.cite, xoStr(r.cite), r.html, xoStr(r.ops[0].Name), xoStr(r.ops[0].Src),
			strings.Join(adds, ", "), xoStr(r.render), xoStr(r.left), xoStr(r.right), xoStr(r.data), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: build the set and render it.
const machinery = `fn tgt_run(cite: Str, html: Bool, name: Str, src: Str, adds: List[(Str, Str)], render: Str, left: Str, right: Str, data: Str) -> Str {
	let t = match (if html { template.parse_html(name, src, left: left, right: right) } else { template.parse(name, src, left: left, right: right) }) {
		Ok(t) => t
		Err(e) => return "err:" + e.display()
	}
	var t2 = t
	for (n, s) in adds {
		match t2.add(n, s) {
			Ok(x) => { t2 = x }
			Err(e) => return "err:" + e.display()
		}
	}
	let d = json.decode_str(data).or_fault("data")
	match t2.render_named(render, d) {
		Ok(s) => s
		Err(e) => "err:" + e.display()
	}
}

fn tgt_check(cases: List[(Str, Bool, Str, Str, List[(Str, Str)], Str, Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (cite, html, name, src, adds, render, left, right, data, want) in cases {
		let got = tgt_run(cite, html, name, src, adds, render, left, right, data)
		if got != want {
			bad.push("go: ${cite}: ${render}: got ${got} want ${want}")
		}
	}
	bad
}

test "std/template answers Go's template test data as it does (task #1711)" {
	let bad = tgt_check(CASES)
	if !bad.is_empty() {
		fault("${bad.len()} of ${CASES.len()} cases differ, first: ${bad[0]}")
	}
}

test "the corpus catches a wrong answer (task #1711)" {
	let bad = tgt_check(CASES.map(fn(c: (Str, Bool, Str, Str, List[(Str, Str)], Str, Str, Str, Str, Str)) -> (Str, Bool, Str, Str, List[(Str, Str)], Str, Str, Str, Str, Str) {
		(c.0, c.1, c.2, c.3, c.4, c.5, c.6, c.7, c.8, c.9 + "!")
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
		fmt.Fprintln(os.Stderr, "templategotests:", err)
		os.Exit(1)
	}
}
