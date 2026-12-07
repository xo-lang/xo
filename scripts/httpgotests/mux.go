package main

// Part 3 of task #1643: net/http's ServeMux tables through std/http's
// Router (spec/std.md 4.1: Go 1.22's ServeMux matching). Each case is a
// set of patterns, a method and a request target, taken from
// TestFindHandler, TestServeMuxHandler (serveMuxRegister and
// serveMuxTests), TestExactMatch and TestEscapedPathsAndPatterns with
// go/ast. Go's answer comes from a ServeMux of the same patterns serving
// the request to an httptest.ResponseRecorder: the status, the Location
// header, and which pattern's handler ran. A host pattern
// (codesearch.google.com/search) is left out of the mux on both sides, as
// std/http's patterns have no host; the request's host is example.com.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type muxCase struct {
	T        string
	Patterns []string
	Method   string
	Target   string
	Want     string
}

// lits is the string literals of a composite literal's elements, in order.
func lits(cl *ast.CompositeLit) []string {
	var out []string
	for _, e := range cl.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			e = kv.Value
		}
		if s, ok := strExpr(e); ok {
			out = append(out, s)
		}
	}
	return out
}

// sliceLits is the elements of a []struct{...}{...} literal as their
// string literals, and of a []string{...} element as its strings.
func structRows(cl *ast.CompositeLit) [][]string {
	var out [][]string
	for _, e := range cl.Elts {
		el, ok := e.(*ast.CompositeLit)
		if !ok {
			continue
		}
		out = append(out, lits(el))
	}
	return out
}

// funcLits is the []struct literals in a test function's body, in order.
func funcLits(f *ast.File, name string) []*ast.CompositeLit {
	var out []*ast.CompositeLit
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != name {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if at, ok := cl.Type.(*ast.ArrayType); ok {
				if _, ok := at.Elt.(*ast.StructType); ok {
					out = append(out, cl)
					return false
				}
			}
			return true
		})
	}
	return out
}

func pathPatterns(ps []string) []string {
	var out []string
	for _, p := range ps {
		if strings.HasPrefix(p, "/") || strings.Contains(p, " /") {
			out = append(out, p)
		}
	}
	return out
}

func muxInputs(dir string) ([]muxCase, error) {
	fset := token.NewFileSet()
	sv, err := parser.ParseFile(fset, filepath.Join(dir, "server_test.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	st, err := parser.ParseFile(fset, filepath.Join(dir, "serve_test.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var cases []muxCase
	// TestFindHandler: its patterns, then its (method, path, want) rows
	fl := funcLits(sv, "TestFindHandler")
	if len(fl) < 2 {
		return nil, fmt.Errorf("TestFindHandler: %d struct tables", len(fl))
	}
	var pats []string
	for _, r := range structRows(fl[0]) {
		pats = append(pats, r[0])
	}
	for _, r := range structRows(fl[1]) {
		if len(r) >= 2 && strings.HasPrefix(r[1], "/") {
			cases = append(cases, muxCase{T: "TestFindHandler", Patterns: pats, Method: r[0], Target: r[1]})
		}
	}
	// TestServeMuxHandler: serveMuxRegister's path patterns, serveMuxTests'
	// method and path
	reg := varTable(st, "serveMuxRegister")
	tests := varTable(st, "serveMuxTests")
	if reg == nil || tests == nil {
		return nil, fmt.Errorf("serve_test.go has no serveMuxRegister or serveMuxTests")
	}
	pats = nil
	for _, r := range structRows(reg) {
		pats = append(pats, r[0])
	}
	pats = pathPatterns(pats)
	for _, r := range structRows(tests) {
		cases = append(cases, muxCase{T: "TestServeMuxHandler", Patterns: pats, Method: r[0], Target: r[2]})
	}
	// TestExactMatch: each pattern alone, GET its path
	fl = funcLits(sv, "TestExactMatch")
	if len(fl) < 1 {
		return nil, fmt.Errorf("TestExactMatch has no table")
	}
	for _, r := range structRows(fl[0]) {
		if len(r) >= 2 && r[0] != "" {
			cases = append(cases, muxCase{T: "TestExactMatch", Patterns: []string{r[0]}, Method: "GET", Target: r[1]})
		}
	}
	// TestEscapedPathsAndPatterns: every pattern, each path that matches
	// one (the latest reading, not Go 1.21's)
	fl = funcLits(sv, "TestEscapedPathsAndPatterns")
	if len(fl) < 1 {
		return nil, fmt.Errorf("TestEscapedPathsAndPatterns has no table")
	}
	pats = nil
	var paths []string
	for _, e := range fl[0].Elts {
		el := e.(*ast.CompositeLit)
		p, _ := strExpr(el.Elts[0])
		pats = append(pats, p)
		if pl, ok := el.Elts[1].(*ast.CompositeLit); ok {
			paths = append(paths, lits(pl)...)
		}
	}
	for _, p := range paths {
		cases = append(cases, muxCase{T: "TestEscapedPathsAndPatterns", Patterns: pats, Method: "GET", Target: p})
	}
	return cases, nil
}

const muxProgram = `package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
)

type muxCase struct {
	T        string
	Patterns []string
	Method   string
	Target   string
	Want     string
}

func main() {
	var cases []muxCase
	if err := json.NewDecoder(os.Stdin).Decode(&cases); err != nil {
		panic(err)
	}
	for i, c := range cases {
		mux := http.NewServeMux()
		for _, p := range c.Patterns {
			mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("h:" + p))
			})
		}
		u, err := url.ParseRequestURI(c.Target)
		if err != nil {
			cases[i].Want = "bad target"
			continue
		}
		r := &http.Request{Method: c.Method, Host: "example.com", URL: u, RequestURI: c.Target, Header: http.Header{}}
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, r)
		h := ""
		if b := rr.Body.String(); len(b) > 2 && b[:2] == "h:" {
			h = b[2:]
		}
		cases[i].Want = strconv.Itoa(rr.Code) + " loc=" + rr.Header().Get("Location") + " h=" + h
	}
	json.NewEncoder(os.Stdout).Encode(cases)
}
`

func muxAnswers(cases []muxCase, goMod string) ([]muxCase, error) {
	tmp, err := os.MkdirTemp("", "httpgotests-mux")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "main.go"), []byte(muxProgram), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(goMod), 0o644); err != nil {
		return nil, err
	}
	in, err := json.Marshal(cases)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GO111MODULE=on", "GODEBUG=", "GOFLAGS=-mod=mod")
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("the mux program: %v\n%s", err, stderr.String())
	}
	var got []muxCase
	if err := json.Unmarshal(out, &got); err != nil {
		return nil, err
	}
	var kept []muxCase
	for _, c := range got {
		if c.Want != "bad target" {
			kept = append(kept, c)
		}
	}
	return kept, nil
}

func muxCorpus(cases []muxCase, goVersion string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `// Generated by scripts/httpgotests (mux.go) from net/http's ServeMux tests
// (%s; Go's net/http tests are Copyright 2009 The Go Authors, BSD-style
// license): TestFindHandler, TestServeMuxHandler, TestExactMatch and
// TestEscapedPathsAndPatterns (task #1643, part 3). Each case registers
// its patterns on a Router whose handler for pattern P answers "h:P",
// sends the method and target to example.com, and compares the status,
// the Location header and the pattern that answered with a ServeMux of
// the same patterns. Host patterns (serveMuxRegister's
// codesearch.google.com/ and example.com/) are left out on both sides:
// std/http's patterns have no host. Do not edit: regenerate with
// go run ./scripts/httpgotests -write

use std/http

/// The status, Location and answering pattern of target on a Router of
/// pats, as the Go program renders a ServeMux's.
fn hm_answer(pats: List[Str], method: Str, target: Str) -> Str {
  var r = http.router()
  for p in pats {
    let q = p
    r.handle(q, fn(req: http.Request) -> http.Response { http.text(200, "h:${q}") })
  }
  let resp = r.call(http.new_request(method, "http://example.com${target}"))
  let body = resp.body.to_str_lossy()
  let h = if body.starts_with("h:") { body[2..] } else { "" }
  "${resp.status} loc=${resp.header("Location") ?? ""} h=${h}"
}

/// The cases whose answer is not Go's.
fn hm_check(rows: List[(Str, Str, Str, Str, Str)]) -> List[Str] {
  var bad: List[Str] = []
  for r in rows {
    let got = hm_answer(r.1.split("\n"), r.2, r.3)
    if got != r.4 {
      bad.push("${r.0} [${r.1.split("\n").join(" ")}] ${r.2} ${r.3}: got ${got}, Go ${r.4}")
    }
  }
  bad
}

/// (Go test, patterns joined by newlines, method, target, Go's answer)
const HM: List[(Str, Str, Str, Str, Str)] = [
`, goVersion)
	for _, c := range cases {
		fmt.Fprintf(&b, "  // go: %s\n  (%s, %s, %s, %s, %s),\n", c.T, xoStr(c.T), xoStr(strings.Join(c.Patterns, "\n")), xoStr(c.Method), xoStr(c.Target), xoStr(c.Want))
	}
	b.WriteString(`]

test "net/http's ServeMux tables agree with std/http's Router (task #1643)" {
  let bad = hm_check(HM)
  if !bad.is_empty() {
    fault("${bad.len()} of ${HM.len()} cases differ:\n${bad.join("\n")}")
  }
}

test "the mux corpus catches a wrong answer: every corrupted want differs (task #1643)" {
  let bad = HM.map(fn(r) -> (Str, Str, Str, Str, Str) { (r.0, r.1, r.2, r.3, r.4 + "!") })
  let diff = hm_check(bad)
  if diff.len() != HM.len() {
    fault("${HM.len() - diff.len()} of ${HM.len()} corrupted wants were not caught")
  }
}
`)
	return b.String()
}

// runMux writes internal/stdtest/testdata/corpus/httpmuxgotests.
func runMux(root, dir, goVersion, goMod string, write bool) error {
	cases, err := muxInputs(dir)
	if err != nil {
		return err
	}
	cases, err = muxAnswers(cases, goMod)
	if err != nil {
		return err
	}
	text := muxCorpus(cases, goVersion)
	if !write {
		fmt.Print(text)
		return nil
	}
	cd := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "httpmuxgotests")
	if err := os.MkdirAll(cd, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(cd, "httpmuxgotests_test.xo"), []byte(text), 0o644)
}
