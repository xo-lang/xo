// Command httpgotests writes the corpus that runs net/http's own
// exported-API table tests against std/http (task #1643; part 1: cookies,
// part 2: the HTTP/1.1 read tables, wire.go; part 3: ServeMux, mux.go;
// part 4: x/net/http2/hpack, hpack.go; part 5: server validation,
// serve.go; part 6: redirect header copying, redirect.go).
// It reads the local GOROOT's src/net/http/cookie_test.go (go1.26.11 here)
// with go/ast, copies each table's source into a Go program that answers
// every case live through net/http's exported API (ParseCookie,
// ParseSetCookie, Cookie.String, Response.Cookies, Request.Cookies and
// CookiesNamed: the tests' unexported readSetCookies, readCookies and
// sanitize helpers are reached through them), and writes the cases as
// internal/stdtest/testdata/corpus/httpgotests, which TestStdCorpora runs on
// arm64 and LLVM.
//
//	go run ./scripts/httpgotests          # print the corpus
//	go run ./scripts/httpgotests -write   # write it
//
// Each row is (family, Go test, input hex, Go's answer); the families:
// string (a cookie's fields -> Cookie.String), setcookie (a Set-Cookie
// line -> ParseSetCookie), cookie (a Cookie line -> ParseCookie), readset
// (Set-Cookie lines -> Response.Cookies), read (Cookie lines and a name
// filter -> Request.Cookies or CookiesNamed).
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type row struct {
	F, T, In, Want string
}

// tables: the package-level table vars and the in-function `tests :=`
// literals the program copies, by the Go test that reads them.
var varTables = map[string]string{
	"writeSetCookiesTests": "TestWriteSetCookies",
	"readSetCookiesTests":  "TestReadSetCookies",
	"readCookiesTests":     "TestReadCookies",
}

var funcTables = map[string]string{
	"TestParseCookie":         "parseCookieTests",
	"TestParseSetCookie":      "parseSetCookieTests",
	"TestCookieSanitizeValue": "sanitizeValueTests",
	"TestCookieSanitizePath":  "sanitizePathTests",
}

// skipped is the corpus header's list of the cookie tests it does not run.
const skipped = `// Skipped, with reasons: TestCookieValid (std/http has no Cookie.valid; a
// cookie std cannot write displays as ""); TestSetCookie and TestAddCookie
// (a ResponseWriter's and a Request's header plumbing, not a value's
// answer); the rows with a godebug setting (httpcookiemaxnum, a Go runtime
// switch std has no counterpart for); TestWriteSetCookies' nil Cookie row
// (a std Cookie is a value), its row expiring in 1601 (a Time holds 1678
// to 2262, decision 0364), and its log check (Go
// logs the attributes it drops; std drops them silently).`

const program = `package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	. "net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

var _ = slices.Repeat[[]int]
var _ = strings.Repeat
var _ = fmt.Sprint
var _ = time.Now
var _ = errors.New

STUBS

TABLES

type row struct{ F, T, In, Want string }

var rows []row

func add(f, t, in, want string) {
	rows = append(rows, row{f, t, hex.EncodeToString([]byte(in)), want})
}

func b01(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func samesite(s SameSite) string {
	switch s {
	case SameSiteLaxMode:
		return "lax"
	case SameSiteStrictMode:
		return "strict"
	case SameSiteNoneMode:
		return "none"
	}
	return "default"
}

// expires: "-" for no date and for a year outside a Time's range (1678 to
// 2262, decision 0364: std/http refuses such a date where Go keeps it)
func expires(t time.Time) string {
	if t.IsZero() || t.Year() < 1678 || t.Year() > 2262 {
		return "-"
	}
	return strconv.FormatInt(t.Unix(), 10)
}

// fields: a cookie's fields as the string family's input, tab separated
func fields(c *Cookie) string {
	return strings.Join([]string{c.Name, c.Value, b01(c.Quoted), c.Path, c.Domain, expires(c.Expires), strconv.Itoa(c.MaxAge), b01(c.Secure), b01(c.HttpOnly), samesite(c.SameSite), b01(c.Partitioned)}, "\t")
}

// render: a cookie as the parse families' answer
func render(c *Cookie) string {
	return fmt.Sprintf("%s=%s q=%s path=%s domain=%s exp=%s maxage=%d secure=%s httponly=%s samesite=%s part=%s", c.Name, c.Value, b01(c.Quoted), c.Path, c.Domain, expires(c.Expires), c.MaxAge, b01(c.Secure), b01(c.HttpOnly), samesite(c.SameSite), b01(c.Partitioned))
}

func renderAll(cs []*Cookie) string {
	var s []string
	for _, c := range cs {
		s = append(s, render(c))
	}
	return "[" + strings.Join(s, " ;; ") + "]"
}

func main() {
	for _, tt := range writeSetCookiesTests {
		if tt.Cookie == nil || expires(tt.Cookie.Expires) == "-" && !tt.Cookie.Expires.IsZero() {
			continue
		}
		add("string", "TestWriteSetCookies", fields(tt.Cookie), tt.Cookie.String())
	}
	for _, tt := range sanitizeValueTests {
		c := &Cookie{Name: "cookie", Value: tt.in, Quoted: tt.quoted}
		add("string", "TestCookieSanitizeValue", fields(c), c.String())
	}
	for _, tt := range sanitizePathTests {
		c := &Cookie{Name: "cookie", Value: "v", Path: tt.in}
		add("string", "TestCookieSanitizePath", fields(c), c.String())
	}
	for _, tt := range readSetCookiesTests {
		if tt.godebug != "" {
			continue
		}
		res := &Response{Header: tt.header}
		add("readset", "TestReadSetCookies", strings.Join(tt.header["Set-Cookie"], "\n"), renderAll(res.Cookies()))
	}
	dq := DOUBLEQUOTES
	add("readset", "TestSetCookieDoubleQuotes", strings.Join(dq, "\n"), renderAll((&Response{Header: Header{"Set-Cookie": dq}}).Cookies()))
	for _, tt := range readCookiesTests {
		if tt.godebug != "" {
			continue
		}
		r := &Request{Header: tt.header}
		cs := r.Cookies()
		if tt.filter != "" {
			cs = r.CookiesNamed(tt.filter)
		}
		add("read", "TestReadCookies", tt.filter+"\n"+strings.Join(tt.header["Cookie"], "\n"), renderAll(cs))
	}
	for _, tt := range parseCookieTests {
		if tt.godebug != "" {
			continue
		}
		cs, err := ParseCookie(tt.line)
		if err != nil {
			add("cookie", "TestParseCookie", tt.line, "err "+err.Error())
		} else {
			add("cookie", "TestParseCookie", tt.line, renderAll(cs))
		}
	}
	for _, tt := range parseSetCookieTests {
		c, err := ParseSetCookie(tt.line)
		if err != nil {
			add("setcookie", "TestParseSetCookie", tt.line, "err "+err.Error())
		} else {
			add("setcookie", "TestParseSetCookie", tt.line, render(c))
		}
	}
	json.NewEncoder(os.Stdout).Encode(rows)
}
`

func main() {
	write := flag.Bool("write", false, "write the corpus file")
	flag.Parse()
	if err := run(*write); err != nil {
		fmt.Fprintln(os.Stderr, "httpgotests:", err)
		os.Exit(1)
	}
}

func run(write bool) error {
	dir := filepath.Join(runtime.GOROOT(), "src", "net", "http")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, "cookie_test.go"), nil, 0)
	if err != nil {
		return err
	}
	src := func(n ast.Node) string {
		var b bytes.Buffer
		printer.Fprint(&b, fset, n)
		return b.String()
	}
	var tables []string
	found := map[string]bool{}
	var dq []string
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			for _, s := range d.Specs {
				vs := s.(*ast.ValueSpec)
				if len(vs.Names) == 1 && len(vs.Values) == 1 {
					if _, ok := varTables[vs.Names[0].Name]; ok {
						tables = append(tables, "var "+vs.Names[0].Name+" = "+src(vs.Values[0]))
						found[vs.Names[0].Name] = true
					}
				}
			}
		case *ast.FuncDecl:
			name := d.Name.Name
			if v, ok := funcTables[name]; ok {
				ast.Inspect(d.Body, func(n ast.Node) bool {
					as, ok := n.(*ast.AssignStmt)
					if ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
						if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == "tests" {
							tables = append(tables, "var "+v+" = "+src(as.Rhs[0]))
							found[v] = true
							return false
						}
					}
					return true
				})
			}
			if name == "TestSetCookieDoubleQuotes" {
				// res.Header.Add("Set-Cookie", LINE) calls, in order
				ast.Inspect(d.Body, func(n ast.Node) bool {
					ce, ok := n.(*ast.CallExpr)
					if ok && len(ce.Args) == 2 && strings.HasSuffix(src(ce.Fun), ".Add") {
						dq = append(dq, src(ce.Args[1]))
					}
					return true
				})
			}
		}
	}
	for v := range varTables {
		if !found[v] {
			return fmt.Errorf("cookie_test.go has no table %s", v)
		}
	}
	for _, v := range funcTables {
		if !found[v] {
			return fmt.Errorf("cookie_test.go has no tests literal for %s", v)
		}
	}
	if len(dq) == 0 {
		return fmt.Errorf("TestSetCookieDoubleQuotes adds no Set-Cookie lines")
	}
	// the unexported names the tables use: cookie.go's err* sentinels and
	// defaultCookieMaxNum, copied from its source
	cs, err := os.ReadFile(filepath.Join(dir, "cookie.go"))
	if err != nil {
		return err
	}
	var stubs []string
	for _, m := range regexp.MustCompile(`(?m)^\s*(err[A-Za-z]+)\s*=\s*(errors\.New\("[^"]*"\))`).FindAllStringSubmatch(string(cs), -1) {
		stubs = append(stubs, "var "+m[1]+" = "+m[2])
	}
	if m := regexp.MustCompile(`(?m)^const defaultCookieMaxNum = \d+`).FindString(string(cs)); m != "" {
		stubs = append(stubs, m)
	}
	prog := strings.NewReplacer("STUBS", strings.Join(stubs, "\n"), "TABLES", strings.Join(tables, "\n\n"), "DOUBLEQUOTES", "[]string{"+strings.Join(dq, ", ")+"}").Replace(program)
	tmp, err := os.MkdirTemp("", "httpgotests")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	p := filepath.Join(tmp, "main.go")
	if err := os.WriteFile(p, []byte(prog), 0o644); err != nil {
		return err
	}
	// a module at the toolchain's Go version, so its GODEBUG defaults are
	// that version's (outside a module the cookie limit, httpcookiemaxnum,
	// was off and the limit rows read every cookie)
	gv := strings.TrimPrefix(runtime.Version(), "go")
	if parts := strings.SplitN(gv, ".", 3); len(parts) >= 2 {
		gv = parts[0] + "." + parts[1]
	}
	goMod := "module httpgotests\n\ngo " + gv + "\n"
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(goMod), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GO111MODULE=on", "GODEBUG=", "GOFLAGS=-mod=mod")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("the answer program: %v\n%s", err, stderr.String())
	}
	var rows []row
	if err := json.Unmarshal(out, &rows); err != nil {
		return err
	}
	text := corpus(rows)
	root, err := repoRoot()
	if err != nil {
		return err
	}
	if !write {
		fmt.Print(text)
		if err := runWire(root, dir, runtime.Version(), false); err != nil {
			return err
		}
		if err := runMux(root, dir, runtime.Version(), goMod, false); err != nil {
			return err
		}
		if err := runHpack(root, false); err != nil {
			return err
		}
		if err := runServe(root, dir, runtime.Version(), goMod, false); err != nil {
			return err
		}
		if err := runRedirect(root, dir, runtime.Version(), false); err != nil {
			return err
		}
		return runMethodRedirects(root, dir, runtime.Version(), false)
	}
	cd := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "httpgotests")
	if err := os.MkdirAll(cd, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cd, "httpgotests_test.xo"), []byte(text), 0o644); err != nil {
		return err
	}
	if err := runWire(root, dir, runtime.Version(), true); err != nil {
		return err
	}
	if err := runMux(root, dir, runtime.Version(), goMod, true); err != nil {
		return err
	}
	if err := runHpack(root, true); err != nil {
		return err
	}
	if err := runServe(root, dir, runtime.Version(), goMod, true); err != nil {
		return err
	}
	if err := runRedirect(root, dir, runtime.Version(), true); err != nil {
		return err
	}
	return runMethodRedirects(root, dir, runtime.Version(), true)
}

func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString(`// Generated by scripts/httpgotests from net/http's own exported-API cookie
// tests (` + runtime.Version() + `; Go's net/http tests are Copyright 2009 The Go
// Authors, BSD-style license): each case's input and Go's answer through
// net/http's exported API (task #1643). Each case carries its Go test name:
// the // go: citation scripts/gotestparity counts. A date outside a Time's
// range (1678 to 2262) reads "-", as std/http refuses it (decision 0364).
// Families: string, setcookie, cookie, readset, read.
`)
	b.WriteString(skipped)
	b.WriteString(`
// Do not edit: regenerate with go run ./scripts/httpgotests -write

use std/http

`)
	b.WriteString(checker)
	b.WriteString("\n/// (family, Go test, input in hex, Go's answer)\nconst HG: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.T, xoStr(r.F), xoStr(r.T), xoStr(r.In), xoStr(r.Want))
	}
	b.WriteString("]\n\n" + tests)
	return b.String()
}

const checker = `fn hg_b01(b: Bool) -> Str { if b { "1" } else { "0" } }

fn hg_samesite(s: http.SameSite) -> Str {
	match s {
		http.SameSite.Lax => "lax"
		http.SameSite.Strict => "strict"
		http.SameSite.None => "none"
		http.SameSite.Default => "default"
	}
}

fn hg_expires(t: Time?) -> Str {
	match t {
		Some(x) => "${x.unix()}"
		None => "-"
	}
}

fn hg_render(c: http.Cookie) -> Str {
	"${c.name}=${c.value} q=${hg_b01(c.quoted)} path=${c.path} domain=${c.domain} exp=${hg_expires(c.expires)} maxage=${c.max_age} secure=${hg_b01(c.secure)} httponly=${hg_b01(c.http_only)} samesite=${hg_samesite(c.same_site)} part=${hg_b01(c.partitioned)}"
}

fn hg_render_all(cs: List[http.Cookie]) -> Str {
	"[" + cs.map(hg_render).join(" ;; ") + "]"
}

/// The string family's input: the fields fields() wrote, tab separated.
fn hg_cookie(s: Str) -> http.Cookie {
	let f = s.split("\t")
	let ss = match f[9] {
		"lax" => http.SameSite.Lax
		"strict" => http.SameSite.Strict
		"none" => http.SameSite.None
		_ => http.SameSite.Default
	}
	let exp: Time? = if f[5] == "-" { None } else { Some(Time.from_unix_millis((Int.parse(f[5]) ?? 0) * 1000)) }
	http.Cookie{name: f[0], value: f[1], quoted: f[2] == "1", path: f[3], domain: f[4], expires: exp, max_age: Int.parse(f[6]) ?? 0, secure: f[7] == "1", http_only: f[8] == "1", same_site: ss, partitioned: f[10] == "1"}
}

/// std/http's answer for one row.
fn hg_answer(family: Str, input: Str) -> Str {
	match family {
		"string" => hg_cookie(input).display()
		"setcookie" => match http.parse_set_cookie(input) {
			Ok(c) => hg_render(c)
			Err(e) => "err " + e.display()
		}
		"cookie" => match http.parse_cookie(input) {
			Ok(cs) => hg_render_all(cs)
			Err(e) => "err " + e.display()
		}
		"readset" => {
			var r = http.empty(200)
			for l in input.split("\n") {
				r = r.add_header("Set-Cookie", l)
			}
			hg_render_all(r.cookies())
		}
		"read" => {
			let ls = input.split("\n")
			var q = http.new_request("GET", "http://example.com/")
			for l in ls[1..] {
				q = q.add_header("Cookie", l)
			}
			let cs = q.cookies()
			hg_render_all(if ls[0].is_empty() { cs } else { cs.filter(fn(c) { c.name == ls[0] }) })
		}
		_ => "unknown family ${family}"
	}
}

/// The rows whose answer is not std/http's.
fn hg_check(rows: List[(Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for r in rows {
		let input = Bytes.from_hex(r.2).or_fault("hex").to_str_lossy()
		let got = hg_answer(r.0, input)
		if got != r.3 {
			bad.push("${r.1} ${r.0} ${input}: got ${got}, want ${r.3}")
		}
	}
	bad
}
`

const tests = `test "net/http's cookie table tests agree with std/http (task #1643)" {
	let bad = hg_check(HG)
	if !bad.is_empty() {
		fault("${bad.len()} of ${HG.len()} cases differ, first: ${bad[0]}")
	}
}

test "the http corpus catches a wrong answer: every corrupted want differs (task #1643)" {
	let bad = HG.map(fn(r) -> (Str, Str, Str, Str) { (r.0, r.1, r.2, r.3 + "!") })
	let diff = hg_check(bad)
	if diff.len() != HG.len() {
		fault("${HG.len() - diff.len()} of ${HG.len()} corrupted wants were not caught")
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
		q := filepath.Dir(p)
		if q == p {
			return "", fmt.Errorf("no xo checkout above the working directory")
		}
		p = q
	}
}
