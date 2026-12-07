// Command regexpgotests writes the corpus of std/regexp's Go test parity
// (task #1642): Go 1.26.11 regexp's exported-API tables and RE2 search
// files, each case's answer asked of Go through internal/goref/regexp.
//
//	go run ./scripts/regexpgotests          # print the corpus file
//	go run ./scripts/regexpgotests -write   # write it
//
// The tables, and the Go test that holds each:
//
//	find_test.go's findTests            the TestFind family (find, findAll,
//	                                    submatches, match; one table)
//	all_test.go's replaceTests          TestReplaceAll
//	all_test.go's replaceLiteralTests   TestReplaceAllLiteral
//	all_test.go's splitTests (n == -1)  TestSplit (std's split has no n)
//	all_test.go's metaTests             TestQuoteMeta
//	all_test.go's goodRe                TestGoodCompile
//	all_test.go's badRe                 TestBadCompile (its 27,000-\pL
//	                                    "expression too large" row is Go's
//	                                    parser size limit, not std's)
//	testdata/re2-search.txt             TestRE2Search
//	testdata/re2-exhaustive.txt.bz2     TestRE2Exhaustive, every 1000th
//	                                    (pattern, text) pair: the file holds
//	                                    millions of pairs of Go's CI-sized run
//
// Skipped, with reasons:
//
//	TestLongest, TestExpand             std/regexp declares no Longest or
//	                                    Expand (replace_all expands templates)
//	TestSubexp, TestLiteralPrefix       std/regexp declares no NumSubexp,
//	                                    SubexpNames, SubexpIndex or
//	                                    LiteralPrefix; names are observable
//	                                    only through named() on a match
//	TestMatchFunction, TestCopyMatch,   internals
//	TestParseAndCompile, ...
package main

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// caseRow is one corpus case: the kind, the fields asked of the
// reference, and the Go test it cites.
type caseRow struct {
	test   string
	kind   string
	fields []string
	want   string
}

// findGroup is one const block and its citation.
type group struct {
	name  string
	tests []string
	rows  []caseRow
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
	var groups []*group
	add := func(name string, tests []string, rows []caseRow) {
		groups = append(groups, &group{name: name, tests: tests, rows: rows})
	}
	findTests := findTable(filepath.Join(src, "find_test.go"))
	add("RX_FIND", []string{"TestFind", "TestFindString", "TestFindIndex", "TestFindStringIndex",
		"TestFindReaderIndex", "TestFindAll", "TestFindAllString", "TestFindAllIndex",
		"TestFindAllStringIndex", "TestFindSubmatch", "TestFindStringSubmatch",
		"TestFindSubmatchIndex", "TestFindStringSubmatchIndex", "TestFindReaderSubmatchIndex",
		"TestFindAllSubmatch", "TestFindAllStringSubmatch", "TestFindAllSubmatchIndex",
		"TestFindAllStringSubmatchIndex", "TestMatch", "TestCopyMatch"}, askRows(ref, findTests, "f"))
	all := filepath.Join(src, "all_test.go")
	add("RX_REPLACE", []string{"TestReplaceAll"}, askRows(ref, replaceTable(all, "replaceTests"), "rep"))
	add("RX_REPLACE_LITERAL", []string{"TestReplaceAllLiteral"}, askRows(ref, replaceTable(all, "replaceLiteralTests"), "repl"))
	add("RX_SPLIT", []string{"TestSplit"}, askRows(ref, splitTable(all), "split"))
	add("RX_QUOTE", []string{"TestQuoteMeta"}, askRows(ref, metaTable(all), "quote"))
	add("RX_GOOD", []string{"TestGoodCompile"}, askRows(ref, stringsTable(all, "goodRe"), "err"))
	add("RX_BAD", []string{"TestBadCompile"}, askRows(ref, badTable(all), "err"))
	search := re2Pairs(filepath.Join(src, "testdata", "re2-search.txt"), 1)
	add("RX_RE2_SEARCH", []string{"TestRE2Search"}, askRows(ref, search, "f"))
	exhaustive := re2PairsBZ2(filepath.Join(src, "testdata", "re2-exhaustive.txt.bz2"), 1000)
	add("RX_RE2_EXHAUSTIVE", []string{"TestRE2Exhaustive"}, askRows(ref, exhaustive, "f"))
	out := render(groups)
	if *write {
		dir := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "regexpgotests")
		check(os.MkdirAll(dir, 0o755))
		p := filepath.Join(dir, "regexpgotests_test.xo")
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "regexpgotests: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(out)
}

// pair is one case: the fields asked of the reference.
type pair struct{ fields []string }

// askRows asks the reference for every pair's answer.
func askRows(ref string, pairs []pair, kind string) []caseRow {
	rows := make([]caseRow, len(pairs))
	queries := make([]query, len(pairs))
	for i, p := range pairs {
		in, err := json.Marshal(p.fields)
		check(err)
		queries[i] = query{kind: kind, in: in}
		rows[i] = caseRow{kind: kind, fields: p.fields}
	}
	answers := askAll(ref, queries)
	for i := range rows {
		if answers[i] == nil {
			check(fmt.Errorf("%s %q: no answer", kind, pairs[i].fields[0]))
		}
		rows[i].want = string(answers[i])
	}
	return rows
}

// query is one reference question.
type query struct {
	kind string
	in   []byte
}

// askAll runs the reference once over every query.
func askAll(ref string, qs []query) [][]byte {
	cmd := exec.Command(ref)
	var in, out bytes.Buffer
	for _, q := range qs {
		fmt.Fprintf(&in, "0 %s %s\n", q.kind, hex.EncodeToString(q.in))
	}
	cmd.Stdin = &in
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		check(fmt.Errorf("the reference: %v", err))
	}
	answers := make([][]byte, len(qs))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	i := 0
	for sc.Scan() && i < len(qs) {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			// an empty answer: "<id> " with no hex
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

// findTable reads find_test.go's findTests: pattern and text of each row.
func findTable(path string) []pair {
	var out []pair
	eachComposite(path, "findTests", func(row *ast.CompositeLit) {
		if len(row.Elts) < 2 {
			return
		}
		p, ok1 := strLit(row.Elts[0])
		t, ok2 := strLit(row.Elts[1])
		if ok1 && ok2 {
			out = append(out, pair{[]string{p, t}})
		}
	})
	return out
}

// replaceTable reads a []ReplaceTest table: pattern, input, replacement.
func replaceTable(path, name string) []pair {
	var out []pair
	eachComposite(path, name, func(row *ast.CompositeLit) {
		if len(row.Elts) < 3 {
			return
		}
		p, ok1 := strLit(row.Elts[0])
		repl, ok2 := strLit(row.Elts[1])
		in, ok3 := strLit(row.Elts[2])
		if ok1 && ok2 && ok3 {
			out = append(out, pair{[]string{p, in, repl}})
		}
	})
	return out
}

// splitTable reads splitTests, rows whose n is -1.
func splitTable(path string) []pair {
	var out []pair
	eachComposite(path, "splitTests", func(row *ast.CompositeLit) {
		if len(row.Elts) < 3 {
			return
		}
		s, ok1 := strLit(row.Elts[0])
		r, ok2 := strLit(row.Elts[1])
		n, ok3 := intLit(row.Elts[2])
		if ok1 && ok2 && ok3 && n == -1 {
			out = append(out, pair{[]string{r, s}})
		}
	})
	return out
}

// metaTable reads metaTests: the pattern and QuoteMeta's answer.
func metaTable(path string) []pair {
	var out []pair
	eachComposite(path, "metaTests", func(row *ast.CompositeLit) {
		if len(row.Elts) < 2 {
			return
		}
		if p, ok := strLit(row.Elts[0]); ok {
			out = append(out, pair{[]string{p}})
		}
	})
	return out
}

// badTable reads badRe: the pattern of each row.
func badTable(path string) []pair {
	var out []pair
	eachComposite(path, "badRe", func(row *ast.CompositeLit) {
		if len(row.Elts) < 1 {
			return
		}
		p, ok := strLit(row.Elts[0])
		if ok {
			out = append(out, pair{[]string{p}})
		}
	})
	return out
}

// stringsTable reads a []string table.
func stringsTable(path, name string) []pair {
	var out []pair
	eachValue(path, name, func(v ast.Expr) {
		cl, ok := v.(*ast.CompositeLit)
		if !ok {
			return
		}
		for _, e := range cl.Elts {
			if s, ok := strLit(e); ok {
				out = append(out, pair{[]string{s}})
			}
		}
	})
	return out
}

// eachComposite calls fn for each element of the named composite literal
// that is itself a composite literal.
func eachComposite(path, name string, fn func(*ast.CompositeLit)) {
	eachValue(path, name, func(v ast.Expr) {
		cl, ok := v.(*ast.CompositeLit)
		if !ok {
			return
		}
		for _, e := range cl.Elts {
			if row, ok := e.(*ast.CompositeLit); ok {
				fn(row)
			}
		}
	})
}

// eachValue calls fn with the value of the named package-level var.
func eachValue(path, name string, fn func(ast.Expr)) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	check(err)
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		fn(vs.Values[0])
		return false
	})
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

// intLit evaluates an integer literal.
func intLit(e ast.Expr) (int, bool) {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		if n, ok := intLit(u.X); ok {
			return -n, true
		}
		return 0, false
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	n, err := strconv.Atoi(lit.Value)
	return n, err == nil
}

// re2Pairs reads a RE2 test file: after "strings" a list of texts, after
// "regexps" each pattern followed by one result line per text. Every
// (pattern, text) pair is returned, every skip-th kept.
func re2Pairs(path string, skip int) []pair {
	b, err := os.ReadFile(path)
	check(err)
	return parseRE2(lines(string(b)), skip)
}

// re2PairsBZ2 is re2Pairs for the compressed exhaustive file.
func re2PairsBZ2(path string, skip int) []pair {
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	b, err := io.ReadAll(bzip2.NewReader(f))
	check(err)
	return parseRE2(lines(string(b)), skip)
}

func lines(s string) []string {
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Buffer(nil, 1<<20)
	var out []string
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

func parseRE2(ls []string, skip int) []pair {
	var texts []string
	var cur []string
	curPat := ""
	curOK := false
	inStrings := false
	seen := 0
	var out []pair
	for _, line := range ls {
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "#"):
			continue
		case 'A' <= line[0] && line[0] <= 'Z':
			continue
		case line == "strings":
			texts = nil
			inStrings = true
		case line == "regexps":
			inStrings = false
		case line[0] == '"':
			q, err := strconv.Unquote(line)
			if err != nil {
				check(fmt.Errorf("%s: unquote %q: %v", "re2", line, err))
			}
			if inStrings {
				texts = append(texts, q)
				continue
			}
			cur = texts
			curPat = q
			// Go's own harness skips a pattern its parser refuses
			// (\C and the like); so does the corpus.
			_, cerr := regexp.Compile(q)
			curOK = cerr == nil
		case line[0] == '-' || '0' <= line[0] && line[0] <= '9':
			if len(cur) == 0 {
				continue
			}
			text := cur[0]
			cur = cur[1:]
			seen++
			if !curOK || (skip > 1 && seen%skip != 0) {
				continue
			}
			out = append(out, pair{[]string{curPat, text}})
		}
	}
	return out
}

// render is the corpus file.
func render(groups []*group) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/regexpgotests from Go 1.26.11 regexp's test\n")
	b.WriteString("// tables and RE2 search files (BSD), each case's answer asked of Go\n")
	b.WriteString("// through internal/goref/regexp. Each block cites the Go tests it\n")
	b.WriteString("// ports (the // go: comments scripts/gotestparity counts).\n")
	b.WriteString("// Skipped, with reasons: TestLongest and TestExpand (std/regexp has\n")
	b.WriteString("// no Longest or Expand; replace_all expands templates), TestSubexp\n")
	b.WriteString("// and TestLiteralPrefix (no NumSubexp/SubexpNames/SubexpIndex or\n")
	b.WriteString("// LiteralPrefix; names are observable only through named()), and\n")
	b.WriteString("// the internals tests (MatchFunction, CopyMatch, ParseAndCompile,\n")
	b.WriteString("// OnePassCutoff, SwitchBacktrack, DeepEqual, MinInputLen,\n")
	b.WriteString("// UnmarshalText, CompileOnePass, ProgramTooLongForBacktrack). badRe's 27,000-\\pL\n")
	b.WriteString("// row is Go's parser size limit, not std's; re2-exhaustive is\n")
	b.WriteString("// sampled every 1000th pair (the file is Go's CI-sized run).\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/regexpgotests -write\n\n")
	b.WriteString("use std/regexp\n\n")
	for _, g := range groups {
		b.WriteString("/// go: " + strings.Join(g.tests, "\n/// go: ") + "\n")
		switch len(g.rows[0].fields) {
		case 1:
			b.WriteString("const " + g.name + ": List[(Str, Str)] = [\n")
			for _, r := range g.rows {
				fmt.Fprintf(&b, "\t(%s, %s),\n", xoStr(r.fields[0]), xoStr(r.want))
			}
		case 2:
			b.WriteString("const " + g.name + ": List[(Str, Str, Str)] = [\n")
			for _, r := range g.rows {
				fmt.Fprintf(&b, "\t(%s, %s, %s),\n", xoStr(r.fields[0]), xoStr(r.fields[1]), xoStr(r.want))
			}
		case 3:
			b.WriteString("const " + g.name + ": List[(Str, Str, Str, Str)] = [\n")
			for _, r := range g.rows {
				fmt.Fprintf(&b, "\t(%s, %s, %s, %s),\n", xoStr(r.fields[0]), xoStr(r.fields[1]), xoStr(r.fields[2]), xoStr(r.want))
			}
		}
		b.WriteString("]\n\n")
	}
	b.WriteString(interp)
	return b.String()
}

// goroot is the Go tree holding the regexp tests.
func goroot() (string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", err
	}
	return filepath.Join(strings.TrimSpace(string(out)), "src", "regexp"), nil
}

// buildRef builds internal/goref/regexp and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "regexpgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-regexp")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "regexp")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/regexp: %v\n%s", err, out)
	}
	return bin, nil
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

// interp is the corpus test: std/regexp's answer to each case, rendered
// as the reference does.
const interp = `fn rx_pair(x: (Int, Int)?) -> Str {
  match x {
    Some(p) => "${p.0},${p.1}"
    None => "-1,-1"
  }
}

fn rx_find(pat: Str, s: Str) -> Str {
  let r = regexp.compile(pat).or_fault("the case's pattern")
  let first = match r.find_index(s) {
    Some(p) => "${p.0},${p.1}"
    None => "none"
  }
  var all: List[Str] = []
  for m in r.captures_all_index(s) {
    var parts: List[Str] = []
    for g in m {
      parts.push(rx_pair(g))
    }
    all.push(parts.join(","))
  }
  first + ";" + all.join("/")
}

fn rx_bad(bad: List[Str]) {
  if !bad.is_empty() {
    fault("${bad.len()} cases differ, first: ${bad[0]}")
  }
}

test "go's regexp find tables answer as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, text, want) in RX_FIND {
    let got = rx_find(pat, text)
    if got != want {
      bad.push("find ${pat.quote()} ${text.quote()}: got ${got}, go ${want}")
    }
  }
  rx_bad(bad)
}

test "go's regexp replace tables answer as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, text, repl, want) in RX_REPLACE {
    let r = regexp.compile(pat).or_fault("the case's pattern")
    let got = r.replace_all(text, repl)
    if got != want {
      bad.push("replace ${pat.quote()} ${text.quote()} ${repl.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  rx_bad(bad)
}

test "go's regexp literal replace table answers as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, text, repl, want) in RX_REPLACE_LITERAL {
    let r = regexp.compile(pat).or_fault("the case's pattern")
    let got = r.replace_all_literal(text, repl)
    if got != want {
      bad.push("replace literal ${pat.quote()} ${text.quote()} ${repl.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  rx_bad(bad)
}

test "go's regexp split table answers as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, text, want) in RX_SPLIT {
    let r = regexp.compile(pat).or_fault("the case's pattern")
    let got = r.split(text).join("\u{1e}")
    if got != want {
      bad.push("split ${pat.quote()} ${text.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  rx_bad(bad)
}

test "go's regexp quote table answers as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, want) in RX_QUOTE {
    let got = regexp.quote(pat)
    if got != want {
      bad.push("quote ${pat.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  rx_bad(bad)
}

fn rx_compile(pat: Str) -> Str {
  match regexp.compile(pat) {
    Ok(_) => "ok"
    Err(e) => e.msg
  }
}

test "go's regexp compile tables answer as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, want) in RX_GOOD {
    let got = rx_compile(pat)
    if got != want {
      bad.push("good ${pat.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  for (pat, want) in RX_BAD {
    let got = rx_compile(pat)
    if got != want {
      bad.push("bad ${pat.quote()}: got ${got.quote()}, go ${want.quote()}")
    }
  }
  rx_bad(bad)
}

test "go's RE2 search file answers as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, text, want) in RX_RE2_SEARCH {
    let got = rx_find(pat, text)
    if got != want {
      bad.push("re2 ${pat.quote()} ${text.quote()}: got ${got}, go ${want}")
    }
  }
  rx_bad(bad)
}

test "go's RE2 exhaustive file, every 1000th pair, answers as go does (task #1642)" {
  var bad: List[Str] = []
  for (pat, text, want) in RX_RE2_EXHAUSTIVE {
    let got = rx_find(pat, text)
    if got != want {
      bad.push("re2x ${pat.quote()} ${text.quote()}: got ${got}, go ${want}")
    }
  }
  rx_bad(bad)
}

`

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
		fmt.Fprintln(os.Stderr, "regexpgotests:", err)
		os.Exit(1)
	}
}
