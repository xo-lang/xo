package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// lspClient drives `xo lsp` over its standard input and output with LSP's
// Content-Length framing.
type lspClient struct {
	t      *testing.T
	in     io.WriteCloser
	msgs   chan map[string]any
	nextID int
}

func startLSP(t *testing.T, dir string) *lspClient {
	t.Helper()
	return startLSPEnv(t, dir)
}

// startLSPEnv is startLSP with env (K=V) added to the server's environment.
func startLSPEnv(t *testing.T, dir string, env ...string) *lspClient {
	t.Helper()
	cmd := command(t, xoBin(t), "lsp")
	cmd.Dir = dir
	// xo reads its working directory from $PWD (decision 0218 replaces it)
	cmd.Env = append(append(cmd.Env, "PWD="+dir), env...)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &lspClient{t: t, in: in, msgs: make(chan map[string]any, 64)}
	go func() {
		defer close(c.msgs)
		r := bufio.NewReader(out)
		for {
			n := -1
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return
				}
				line = strings.TrimRight(line, "\r\n")
				if line == "" {
					break
				}
				if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(k, "Content-Length") {
					n, _ = strconv.Atoi(strings.TrimSpace(v))
				}
			}
			body := make([]byte, n)
			if _, err := io.ReadFull(r, body); err != nil {
				return
			}
			var m map[string]any
			if err := json.Unmarshal(body, &m); err != nil {
				return
			}
			c.msgs <- m
		}
	}()
	t.Cleanup(func() {
		c.request("shutdown", nil)
		c.notify("exit", nil)
		in.Close()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(30 * time.Second):
			// our own child, by the PID we started
			_ = cmd.Process.Kill()
			<-done
		}
	})
	return c
}

func (c *lspClient) send(m map[string]any) {
	m["jsonrpc"] = "2.0"
	b, err := json.Marshal(m)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(b), b); err != nil {
		c.t.Fatal(err)
	}
}

func (c *lspClient) notify(method string, params any) {
	m := map[string]any{"method": method}
	if params != nil {
		m["params"] = params
	}
	c.send(m)
}

// request sends a request and returns its result, skipping the
// notifications in between.
func (c *lspClient) request(method string, params any) any {
	c.t.Helper()
	c.nextID++
	id := c.nextID
	m := map[string]any{"id": id, "method": method}
	if params != nil {
		m["params"] = params
	}
	c.send(m)
	timeout := time.After(3 * time.Minute)
	for {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				c.t.Fatalf("%s: server closed its output", method)
			}
			if got, ok := msg["id"].(float64); ok && int(got) == id {
				if e, ok := msg["error"]; ok {
					c.t.Fatalf("%s: error %v", method, e)
				}
				return msg["result"]
			}
		case <-timeout:
			c.t.Fatalf("%s: no reply", method)
		}
	}
}

func lspPos(uri string, line, ch int) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": line, "character": ch}}
}

// requestErr sends a request that must answer an LSP error and returns
// the error object.
func (c *lspClient) requestErr(method string, params any) map[string]any {
	c.t.Helper()
	c.nextID++
	id := c.nextID
	m := map[string]any{"id": id, "method": method}
	if params != nil {
		m["params"] = params
	}
	c.send(m)
	timeout := time.After(3 * time.Minute)
	for {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				c.t.Fatalf("%s: server closed its output", method)
			}
			if got, ok := msg["id"].(float64); ok && int(got) == id {
				if e, ok := msg["error"].(map[string]any); ok {
					return e
				}
				c.t.Fatalf("%s: result %v, want an error", method, msg["result"])
			}
		case <-timeout:
			c.t.Fatalf("%s: no reply", method)
		}
	}
}

// lspAt is the position of the end of the first occurrence of mark in
// src (0 based line and character).
func lspAt(t *testing.T, src, mark string) (int, int) {
	t.Helper()
	i := strings.Index(src, mark)
	if i < 0 {
		t.Fatalf("no %q in the source", mark)
	}
	i += len(mark)
	line := strings.Count(src[:i], "\n")
	return line, i - (strings.LastIndex(src[:i], "\n") + 1)
}

func completionLabels(t *testing.T, res any) map[string]map[string]any {
	t.Helper()
	obj, ok := res.(map[string]any)
	if !ok {
		t.Fatalf("completion result = %v", res)
	}
	items, _ := obj["items"].([]any)
	out := map[string]map[string]any{}
	for _, it := range items {
		m := it.(map[string]any)
		out[m["label"].(string)] = m
	}
	return out
}

// TestLSPCompletion drives `xo lsp` (decisions 0114, 0219): completion of
// members, package members, and names in scope, signature help, and hover
// and definition into std.
func TestLSPCompletion(t *testing.T) {
	t.Parallel()
	src := `use std/http

struct Point {
  x: Int
  y: Int
}

fn area(width: Int, height: Int) -> Int {
  width * height
}

fn main(os: Os) {
  let p = Point{x: 1, y: 2}
  let r = http.new_request("GET", "/")
  let total: Int = p.x
  os.stdio.println("${p.y} ${r.path} ${total}")
  let a = area(1, 2)
  os.stdio.println("${a}")
}
`
	// the lines completion is asked at, each a separate edit of src
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspc\n", "main.xo": src})
	path := filepath.Join(dir, "main.xo")
	uri := fileURL(path)
	c := startLSP(t, dir)
	initRes, _ := c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}}).(map[string]any)
	caps, _ := initRes["capabilities"].(map[string]any)
	if _, ok := caps["completionProvider"]; !ok {
		t.Errorf("no completionProvider in %v", caps)
	}
	if _, ok := caps["signatureHelpProvider"]; !ok {
		t.Errorf("no signatureHelpProvider in %v", caps)
	}
	c.notify("initialized", map[string]any{})
	version := 1
	open := func(text string) {
		if version == 1 {
			c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": version, "text": text}})
		} else {
			c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": version}, "contentChanges": []any{map[string]any{"text": text}}})
		}
		version++
	}

	// hover and definition into std (regression checks)
	open(src)
	l, ch := lspAt(t, src, "http.new_req")
	hov, _ := c.request("textDocument/hover", lspPos(uri, l, ch)).(map[string]any)
	if s := fmt.Sprint(hov["contents"]); !strings.Contains(s, "new_request") {
		t.Errorf("hover on new_request = %v", hov)
	}
	l, ch = lspAt(t, src, "${r.pa")
	def, _ := c.request("textDocument/definition", lspPos(uri, l, ch)).(map[string]any)
	if s := fmt.Sprint(def["uri"]); !strings.HasSuffix(s, "/http.xo") {
		t.Errorf("definition of r.path = %v, want a location in std http.xo", def)
	}

	// members of a struct after `p.`, with the line after it intact
	edited := strings.Replace(src, "  let total: Int = p.x\n", "  let total: Int = p.\n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "Int = p.")
	got := completionLabels(t, c.request("textDocument/completion", lspPos(uri, l, ch)))
	for _, want := range []string{"x", "y"} {
		if _, ok := got[want]; !ok {
			t.Errorf("completion after p. has no %q: %v", want, got)
		}
	}
	if x := got["x"]; x != nil && x["detail"] != "x: Int" {
		t.Errorf("detail of x = %v, want \"x: Int\"", x["detail"])
	}

	// package members after `http.`
	edited = strings.Replace(src, "  let total: Int = p.x\n", "  let q = http.\n  let total: Int = p.x\n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "q = http.")
	got = completionLabels(t, c.request("textDocument/completion", lspPos(uri, l, ch)))
	if _, ok := got["new_request"]; !ok {
		t.Errorf("completion after http. has no new_request: %d items", len(got))
	}

	// the request's fields and methods after `r.`
	edited = strings.Replace(src, "  let total: Int = p.x\n", "  r.\n  let total: Int = p.x\n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "  r.")
	got = completionLabels(t, c.request("textDocument/completion", lspPos(uri, l, ch)))
	for _, want := range []string{"method", "path", "headers"} {
		if _, ok := got[want]; !ok {
			t.Errorf("completion after r. has no %q: %d items", want, len(got))
		}
	}

	// a bare prefix: names in scope, module names, keywords
	edited = strings.Replace(src, "  let a = area(1, 2)\n", "  let a = ar\n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "a = ar")
	got = completionLabels(t, c.request("textDocument/completion", lspPos(uri, l, ch)))
	if _, ok := got["area"]; !ok {
		t.Errorf("completion of ar has no area: %v", got)
	}
	edited = strings.Replace(src, "  let a = area(1, 2)\n", "  let a = \n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "let a = ")
	got = completionLabels(t, c.request("textDocument/completion", lspPos(uri, l, ch)))
	for _, want := range []string{"p", "r", "total", "area", "Point", "http", "match", "Str"} {
		if _, ok := got[want]; !ok {
			t.Errorf("completion of an empty name has no %q: %d items", want, len(got))
		}
	}
	if _, ok := got["a"]; ok {
		t.Errorf("completion of an empty name offers `a`, declared after the cursor")
	}
	// the expected type sorts first: `let total: Int = ` ranks Int items
	edited = strings.Replace(src, "  let total: Int = p.x\n", "  let total: Int = \n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "total: Int = ")
	got = completionLabels(t, c.request("textDocument/completion", lspPos(uri, l, ch)))
	if a := got["area"]; a == nil || !strings.HasPrefix(fmt.Sprint(a["sortText"]), "0") {
		t.Errorf("area (-> Int) does not sort first for an Int: %v", a)
	}
	if p := got["p"]; p == nil || strings.HasPrefix(fmt.Sprint(p["sortText"]), "0") {
		t.Errorf("p (a Point) sorts first for an Int: %v", p)
	}

	// signature help inside an open call, second argument
	edited = strings.Replace(src, "  let a = area(1, 2)\n", "  let a = area(1, \n", 1)
	open(edited)
	l, ch = lspAt(t, edited, "area(1, ")
	sh, _ := c.request("textDocument/signatureHelp", lspPos(uri, l, ch)).(map[string]any)
	sigs, _ := sh["signatures"].([]any)
	if len(sigs) != 1 {
		t.Fatalf("signatureHelp = %v", sh)
	}
	if lbl := sigs[0].(map[string]any)["label"]; lbl != "area(width: Int, height: Int) -> Int" {
		t.Errorf("signature label = %v", lbl)
	}
	if ap := sh["activeParameter"]; ap != float64(1) {
		t.Errorf("activeParameter = %v, want 1", ap)
	}
}

// diagnostics waits for the server's publishDiagnostics of uri and
// returns their messages.
func (c *lspClient) diagnostics(uri string) []string {
	c.t.Helper()
	timeout := time.After(3 * time.Minute)
	for {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				c.t.Fatalf("server closed its output before diagnostics of %s", uri)
			}
			if msg["method"] != "textDocument/publishDiagnostics" {
				continue
			}
			p, _ := msg["params"].(map[string]any)
			if p["uri"] != uri {
				continue
			}
			var out []string
			ds, _ := p["diagnostics"].([]any)
			for _, d := range ds {
				m, _ := d.(map[string]any)
				out = append(out, fmt.Sprint(m["message"]))
			}
			return out
		case <-timeout:
			c.t.Fatalf("no diagnostics of %s", uri)
		}
	}
}

// TestLSPModuleCache: xo lsp checks through xo check's module check cache
// (decision 0526). The first session stores the entry of the dependency
// module lib, which no open document is in, and not the open module's;
// a second session with lib's file open and edited (unsaved, a type
// error) checks lib in full and reports the error instead of replaying
// lib's clean entry.
func TestLSPModuleCache(t *testing.T) {
	t.Parallel()
	lib := "pub fn twice(x: Int) -> Int {\n  x * 2\n}\n"
	main := "use example.com/lspmc/lib\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${lib.twice(21)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspmc\n", "main.xo": main, "lib/lib.xo": lib})
	cache := t.TempDir()
	entries := func() int {
		n := 0
		filepath.Walk(filepath.Join(cache, "chk"), func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() && !strings.Contains(fi.Name(), ".tmp-") {
				n++
			}
			return nil
		})
		return n
	}
	open := func(c *lspClient, uri, text string) {
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": text}})
	}
	session := func() *lspClient {
		c := startLSPEnv(t, dir, "XO_BACKEND_CACHE_DIR="+cache, "XO_BACKEND_CACHE=on")
		c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
		c.notify("initialized", map[string]any{})
		return c
	}
	mainURI := fileURL(filepath.Join(dir, "main.xo"))
	libURI := fileURL(filepath.Join(dir, "lib", "lib.xo"))

	c1 := session()
	open(c1, mainURI, main)
	if d := c1.diagnostics(mainURI); len(d) != 0 {
		t.Fatalf("main.xo: %v", d)
	}
	if n := entries(); n != 1 {
		t.Fatalf("after the first check the cache holds %d module entries, want 1 (lib's; the open module's is not stored)", n)
	}

	c2 := session()
	open(c2, mainURI, main)
	open(c2, libURI, strings.Replace(lib, "x * 2", "x * \"2\"", 1))
	var got []string
	for i := 0; i < 4 && len(got) == 0; i++ {
		got = c2.diagnostics(libURI)
	}
	if len(got) == 0 {
		t.Fatalf("lib.xo edited with a type error: no diagnostics (its clean entry replayed?)")
	}
}

// TestLSPUseCNative: xo lsp checks by the native backends' rules, as
// xo check and xo build do (decision 0248), so a `use c` program that
// xo check accepts gets no XO1201 in the editor. The LSP checked by the
// Go backend's rules and reported `use c "..."` as impossible on the Go
// backend on every such file (2026-11-11, the scarlet session).
func TestLSPUseCNative(t *testing.T) {
	t.Parallel()
	needClang(t)
	h := "#ifndef LCN_H\n#define LCN_H\n#include <stdint.h>\nint64_t lcn_add(int64_t a, int64_t b);\n#endif\n"
	cs := "#include \"lcn.h\"\nint64_t lcn_add(int64_t a, int64_t b) { return a + b; }\n"
	main := "use c \"lcn.h\" link \"lcn.c\" uses none\n\nfn main(os: Os) {\n  os.stdio.println(\"${lcn.lcn_add(1, 2)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspusec\n", "main.xo": main, "lcn.h": h, "lcn.c": cs})
	chk := command(t, xoBin(t), "check", ".")
	chk.Dir = dir
	chk.Env = append(chk.Env, "PWD="+dir)
	if out, err := chk.CombinedOutput(); err != nil {
		t.Fatalf("xo check: %v\n%s", err, out)
	}
	c := startLSPEnv(t, dir, "XO_BACKEND_CACHE_DIR="+t.TempDir(), "XO_BACKEND_CACHE=on")
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": main}})
	if d := c.diagnostics(uri); len(d) != 0 {
		t.Fatalf("main.xo (xo check passes): %v", d)
	}
}

// TestLSPStdFilePositionQueries: a file of the checker's own std, open
// from the repository root (std/sse.xo), answers hover, definition,
// references and rename from its std module's check (task #2314). Before,
// a std file's requests were answered from ALL, which checks only user
// directories and holds no std file: hover, definition, references and
// rename answered null while diagnostics and documentSymbol worked.
func TestLSPStdFilePositionQueries(t *testing.T) {
	t.Parallel()
	std := xoStdDir(t)
	b, err := os.ReadFile(filepath.Join(std, "sse.xo"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	lineOf := func(text, mark string) int {
		i := strings.Index(text, mark)
		if i < 0 {
			t.Fatalf("no %q", mark)
		}
		return strings.Count(text[:i], "\n")
	}
	uri := fileURL(filepath.Join(std, "sse.xo"))
	c := startLSP(t, repoRoot)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(repoRoot), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})

	hoverText := func(line, ch int) string {
		t.Helper()
		hov, _ := c.request("textDocument/hover", lspPos(uri, line, ch)).(map[string]any)
		if hov == nil {
			t.Fatalf("hover at sse.xo:%d:%d = null", line, ch)
		}
		return fmt.Sprint(hov["contents"])
	}
	// the use parser(max_line) (line 380) and the declaration pub fn encode
	pl, pc := lspAt(t, src, "var p = pars")
	if h := hoverText(pl, pc); !strings.Contains(h, "parser(") || !strings.Contains(h, "MAX_LINE") {
		t.Errorf("hover on parser(max_line) = %q, want its signature", h)
	}
	el, ec := lspAt(t, src, "pub fn encod")
	if h := hoverText(el, ec); !strings.Contains(h, "encode(data: Str") {
		t.Errorf("hover on pub fn encode = %q, want its signature", h)
	}

	// definition: the declarations in std/sse.xo
	defLine := func(method string, line, ch int) (string, int) {
		t.Helper()
		loc, _ := c.request(method, lspPos(uri, line, ch)).(map[string]any)
		if loc == nil {
			t.Fatalf("%s at sse.xo:%d:%d = null", method, line, ch)
		}
		u, _ := loc["uri"].(string)
		rng, _ := loc["range"].(map[string]any)
		start, _ := rng["start"].(map[string]any)
		l, _ := start["line"].(float64)
		return u, int(l)
	}
	if u, l := defLine("textDocument/definition", pl, pc); !strings.HasSuffix(u, "/sse.xo") || l != lineOf(src, "pub fn parser(") {
		t.Errorf("definition of parser = %s:%d, want sse.xo:%d", u, l, lineOf(src, "pub fn parser("))
	}
	if u, l := defLine("textDocument/definition", el, ec); !strings.HasSuffix(u, "/sse.xo") || l != lineOf(src, "pub fn encode(") {
		t.Errorf("definition of encode = %s:%d, want sse.xo:%d", u, l, lineOf(src, "pub fn encode("))
	}

	// references: the declaration and uses in sse.xo and its test file
	refLines := func(line, ch int) map[string][]int {
		t.Helper()
		res, _ := c.request("textDocument/references", map[string]any{
			"textDocument": map[string]any{"uri": uri},
			"position":     map[string]any{"line": line, "character": ch},
			"context":      map[string]any{"includeDeclaration": true},
		}).([]any)
		out := map[string][]int{}
		for _, x := range res {
			loc, _ := x.(map[string]any)
			u, _ := loc["uri"].(string)
			rng, _ := loc["range"].(map[string]any)
			start, _ := rng["start"].(map[string]any)
			l, _ := start["line"].(float64)
			base := filepath.Base(u)
			out[base] = append(out[base], int(l))
		}
		return out
	}
	has := func(xs []int, want int) bool {
		for _, x := range xs {
			if x == want {
				return true
			}
		}
		return false
	}
	if got := refLines(pl, pc); !has(got["sse.xo"], lineOf(src, "pub fn parser(")) || !has(got["sse.xo"], lineOf(src, "var p = parser(max_line)")) {
		t.Errorf("references of parser = %v, want sse.xo:%d and sse.xo:%d", got, lineOf(src, "pub fn parser("), lineOf(src, "var p = parser(max_line)"))
	}
	if got := refLines(el, ec); !has(got["sse.xo"], lineOf(src, "pub fn encode(")) || len(got["sse_test.xo"]) == 0 {
		t.Errorf("references of encode = %v, want sse.xo:%d and its use in sse_test.xo", got, lineOf(src, "pub fn encode("))
	}

	// rename of a std declaration is refused, not null
	for _, method := range []string{"textDocument/prepareRename", "textDocument/rename"} {
		params := lspPos(uri, el, ec)
		if method == "textDocument/rename" {
			params["newName"] = "encode2"
		}
		e := c.requestErr(method, params)
		if code, _ := e["code"].(float64); code != -32803 || !strings.Contains(fmt.Sprint(e["message"]), "cannot rename") {
			t.Errorf("%s on pub fn encode = %v, want -32803 cannot rename", method, e)
		}
	}

	// an unsaved edit in the std file is what the queries see
	edited := src + "\nfn xw2314_probe(v: Int) -> Int {\n  v + 1\n}\n"
	c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 2}, "contentChanges": []any{map[string]any{"text": edited}}})
	nl, nc := lspAt(t, edited, "fn xw2314_pro")
	if h := hoverText(nl, nc); !strings.Contains(h, "xw2314_probe(v: Int) -> Int") {
		t.Errorf("hover on an unsaved std addition = %q, want its signature", h)
	}
}

// TestLSPStdNestedModuleQueries: a file of a nested std module
// (std/term/vt.xo, module std/term/vt), open from the repository root,
// answers hover, definition and references from its module's check, as a
// top-level std file does (TestLSPStdFilePositionQueries). Before,
// std_module_of gave "" for a std path with a "/" outside native/, so the
// file was never checked and every position query answered null while
// documentSymbol worked (task #2341).
func TestLSPStdNestedModuleQueries(t *testing.T) {
	t.Parallel()
	std := xoStdDir(t)
	path := filepath.Join(std, "term", "vt.xo")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	lineOf := func(mark string) int {
		i := strings.Index(src, mark)
		if i < 0 {
			t.Fatalf("no %q in vt.xo", mark)
		}
		return strings.Count(src[:i], "\n")
	}
	uri := fileURL(path)
	c := startLSP(t, repoRoot)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(repoRoot), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})

	// the use in flush_grapheme and the declaration
	ul, uc := lspAt(t, src, "let end = vt_cluster_e")
	decl := lineOf("fn vt_cluster_end(")
	hov, _ := c.request("textDocument/hover", lspPos(uri, ul, uc)).(map[string]any)
	if h := fmt.Sprint(hov["contents"]); hov == nil || !strings.Contains(h, "vt_cluster_end(rs: List[Rune]") {
		t.Errorf("hover on vt_cluster_end = %v, want its signature", hov)
	}
	loc, _ := c.request("textDocument/definition", lspPos(uri, ul, uc)).(map[string]any)
	u, _ := loc["uri"].(string)
	rng, _ := loc["range"].(map[string]any)
	start, _ := rng["start"].(map[string]any)
	l, _ := start["line"].(float64)
	if !strings.HasSuffix(u, "/term/vt.xo") || int(l) != decl {
		t.Errorf("definition of vt_cluster_end = %v, want term/vt.xo:%d", loc, decl)
	}
	res, _ := c.request("textDocument/references", map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     map[string]any{"line": ul, "character": uc},
		"context":      map[string]any{"includeDeclaration": true},
	}).([]any)
	got := map[int]bool{}
	for _, x := range res {
		loc, _ := x.(map[string]any)
		rng, _ := loc["range"].(map[string]any)
		start, _ := rng["start"].(map[string]any)
		l, _ := start["line"].(float64)
		got[int(l)] = true
	}
	if !got[decl] || !got[ul] {
		t.Errorf("references of vt_cluster_end = %v, want lines %d and %d of term/vt.xo", res, decl, ul)
	}
}

// TestLSPStdEvidenceProgram: a program in the std tree that is no std
// module's file (std/evidence/deque/stress/main.xo, a main package with no
// xo.mod) is checked as its directory's program, as xo check and xo type
// check it: hover and definition answer and its diagnostics are
// published. Before, every file under the toolchain's std was taken as
// std (is_std_copy) and std_module_of named no module for it, so the
// server published nothing and answered null at every position (task
// #2466, found by the #2463 audit: 30 of 30 sampled positions).
func TestLSPStdEvidenceProgram(t *testing.T) {
	t.Parallel()
	std := xoStdDir(t)
	path := filepath.Join(std, "evidence", "deque", "stress", "main.xo")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	uri := fileURL(path)
	c := startLSP(t, repoRoot)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(repoRoot), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	// published, and no error: vet's warnings (XO0903 on a `.ok() ?? ...`)
	// come too since xo lsp runs vet
	for _, d := range c.diagnosticsMaps(uri) {
		if sev, _ := d["severity"].(float64); sev == 1 {
			t.Errorf("error diagnostic of the stress program = %v, want none (it checks clean)", d["message"])
		}
	}

	// a call of the program's own replay, and std/deque's new
	ul, uc := lspAt(t, src, "= repl")
	decl := strings.Count(src[:strings.Index(src, "fn replay(")], "\n")
	hov, _ := c.request("textDocument/hover", lspPos(uri, ul, uc)).(map[string]any)
	if h := fmt.Sprint(hov["contents"]); hov == nil || !strings.Contains(h, "fn replay(cap: Int, ops: Str)") {
		t.Errorf("hover on replay = %v, want its signature", hov)
	}
	loc, _ := c.request("textDocument/definition", lspPos(uri, ul, uc)).(map[string]any)
	u, _ := loc["uri"].(string)
	rng, _ := loc["range"].(map[string]any)
	start, _ := rng["start"].(map[string]any)
	l, _ := start["line"].(float64)
	if !strings.HasSuffix(u, "/evidence/deque/stress/main.xo") || int(l) != decl {
		t.Errorf("definition of replay = %v, want stress/main.xo:%d", loc, decl)
	}
	nl, nc := lspAt(t, src, "deque.ne")
	hov, _ = c.request("textDocument/hover", lspPos(uri, nl, nc)).(map[string]any)
	if h := fmt.Sprint(hov["contents"]); hov == nil || !strings.Contains(h, "fn new") {
		t.Errorf("hover on deque.new = %v, want std/deque's new", hov)
	}
}

// TestLSPRefsSkipDerived: references, rename and incoming calls of a
// variant of a string-backed enum answer only its source: the checker's
// expansion of the enum (FILE.xo#derive, a generated file no editor can
// open) names the variants too, and the server answered its spans as
// locations in file:///.../main.xo%23derive, and a rename edited that
// file (task #2467, found by the #2463 audit in the aws SDK: 3 of 4
// references of MarketType.OnDemand). xo refs skips generated files
// (user_files).
func TestLSPRefsSkipDerived(t *testing.T) {
	t.Parallel()
	src := "pub enum Market: Str {\n  Spot = \"spot\"\n  OnDemand = \"on-demand\"\n  Unknown(value: Str)\n}\n\nfn main(os: Os) uses stdio {\n  let m = Market.OnDemand\n  os.stdio.println(m.value())\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspderive\n", "main.xo": src})
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	if ds := c.diagnostics(uri); len(ds) != 0 {
		t.Fatalf("diagnostics = %v, want none", ds)
	}
	line, ch := lspAt(t, src, "  OnDem")
	p := lspPos(uri, line, ch)
	p["context"] = map[string]any{"includeDeclaration": true}
	locs, _ := c.request("textDocument/references", p).([]any)
	var got []string
	for _, l := range locs {
		m := l.(map[string]any)
		start := m["range"].(map[string]any)["start"].(map[string]any)
		got = append(got, fmt.Sprintf("%s:%v", filepath.Base(m["uri"].(string)), start["line"]))
	}
	if want := "main.xo:2 main.xo:7"; strings.Join(got, " ") != want {
		t.Errorf("references of Market.OnDemand: got %v, want %s", got, want)
	}
	rp := lspPos(uri, line, ch)
	rp["newName"] = "Demand"
	ed, _ := c.request("textDocument/rename", rp).(map[string]any)
	changes, _ := ed["changes"].(map[string]any)
	var files []string
	for u, es := range changes {
		files = append(files, fmt.Sprintf("%s:%d", filepath.Base(u), len(es.([]any))))
	}
	sort.Strings(files)
	if want := "main.xo:2"; strings.Join(files, " ") != want {
		t.Errorf("rename of Market.OnDemand edits %v, want %s", files, want)
	}
}

// TestLSPRefsImporters: references and rename of a declaration reach the
// packages that import its package, though only its own file is open.
// The session checked the open files' packages and what they import, so
// a rename of lib.twice from lib/lib.xo left main.xo calling a name that
// no longer existed (task #2313: Checker.is_unit from compiler/check
// missed compiler/ssa/build.xo).
func TestLSPRefsImporters(t *testing.T) {
	t.Parallel()
	lib := "pub fn twice(x: Int) -> Int {\n  x * 2\n}\n\npub fn four() -> Int {\n  twice(2)\n}\n"
	main := "use example.com/lspri/lib\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${lib.twice(21)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspri\n", "main.xo": main, "lib/lib.xo": lib})
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	libURI := fileURL(filepath.Join(dir, "lib", "lib.xo"))
	mainURI := fileURL(filepath.Join(dir, "main.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": libURI, "languageId": "xo", "version": 1, "text": lib}})
	line, ch := lspAt(t, lib, "pub fn tw")

	p := lspPos(libURI, line, ch)
	p["context"] = map[string]any{"includeDeclaration": true}
	locs, _ := c.request("textDocument/references", p).([]any)
	var got []string
	for _, l := range locs {
		m := l.(map[string]any)
		start := m["range"].(map[string]any)["start"].(map[string]any)
		got = append(got, fmt.Sprintf("%s:%v", filepath.Base(m["uri"].(string)), start["line"]))
	}
	want := []string{"lib.xo:0", "lib.xo:5", "main.xo:3"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("references of twice: got %v, want %v", got, want)
	}

	rp := lspPos(libURI, line, ch)
	rp["newName"] = "double"
	res, _ := c.request("textDocument/rename", rp).(map[string]any)
	changes, _ := res["changes"].(map[string]any)
	for _, u := range []string{libURI, mainURI} {
		if _, ok := changes[u]; !ok {
			t.Errorf("rename of twice: no edit of %s (edits %v)", filepath.Base(u), changes)
		}
	}
	if edits, _ := changes[mainURI].([]any); len(edits) != 1 {
		t.Errorf("rename of twice: main.xo gets %d edits, want 1", len(edits))
	}
}

// TestLSPWorkspaceSymbol: workspace/symbol answers the declarations of
// the workspace's files (the modules under the initialize roots) filtered
// by the query, as SymbolInformation with the file and range (task #2315).
// Before, the request was -32601 method not supported.
func TestLSPWorkspaceSymbol(t *testing.T) {
	t.Parallel()
	main := "struct Point {\n  x: Int\n}\n\nfn twice(x: Int) -> Int {\n  x * 2\n}\n\nfn main(os: Os) {\n  os.stdio.println(\"${twice(1)}\")\n}\n"
	lib := "pub fn triple(x: Int) -> Int {\n  x * 3\n}\n\npub struct Shape {\n  w: Int\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspws\nedition preview\n", "main.xo": main, "lib/lib.xo": lib})
	c := startLSP(t, dir)
	initRes, _ := c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}}).(map[string]any)
	caps, _ := initRes["capabilities"].(map[string]any)
	if caps["workspaceSymbolProvider"] != true {
		t.Errorf("workspaceSymbolProvider = %v, want true", caps["workspaceSymbolProvider"])
	}
	c.notify("initialized", map[string]any{})
	query := func(q string) []map[string]any {
		t.Helper()
		res, _ := c.request("workspace/symbol", map[string]any{"query": q}).([]any)
		var out []map[string]any
		for _, x := range res {
			m, _ := x.(map[string]any)
			out = append(out, m)
		}
		return out
	}
	byName := func(syms []map[string]any, name string) map[string]any {
		for _, s := range syms {
			if s["name"] == name {
				return s
			}
		}
		return nil
	}
	all := query("")
	for _, name := range []string{"Point", "Point.x", "twice", "triple", "Shape", "Shape.w"} {
		s := byName(all, name)
		if s == nil {
			t.Errorf("empty query has no %q: %d symbols", name, len(all))
			continue
		}
		loc, _ := s["location"].(map[string]any)
		if u, _ := loc["uri"].(string); !strings.HasSuffix(u, ".xo") {
			t.Errorf("%s: location.uri = %q, want a .xo file", name, u)
		}
	}
	// the workspace's own matches first; std's (task #2489) after them
	var tri []map[string]any
	for _, s := range query("TRI") {
		loc, _ := s["location"].(map[string]any)
		if u, _ := loc["uri"].(string); strings.Contains(u, "/std/") {
			break
		}
		tri = append(tri, s)
	}
	if len(tri) != 1 || tri[0]["name"] != "triple" {
		t.Errorf("query TRI = %v, want only triple from the workspace", tri)
	} else {
		loc, _ := tri[0]["location"].(map[string]any)
		u, _ := loc["uri"].(string)
		start, _ := loc["range"].(map[string]any)["start"].(map[string]any)
		if !strings.HasSuffix(u, "/lib/lib.xo") || start["line"] != float64(0) {
			t.Errorf("triple location = %s line %v, want lib/lib.xo line 0", u, start["line"])
		}
		if k, _ := tri[0]["kind"].(float64); k != 12 {
			t.Errorf("triple kind = %v, want 12 (Function)", tri[0]["kind"])
		}
	}
	if none := query("no-such-name"); len(none) != 0 {
		t.Errorf("query no-such-name = %v, want none", none)
	}
}

// copyStd copies the checker's std to DIR/std and returns that path.
func copyStd(t *testing.T, dir string) string {
	t.Helper()
	dst := filepath.Join(dir, "std")
	err := filepath.WalkDir(xoStd(), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(xoStd(), p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// TestLSPWorkspaceSymbolStd: workspace/symbol lists the declarations of
// std's public modules after the workspace's own, with the checker's std
// under a workspace root (the xo checkout, task #2479) and outside every
// root (task #2489), from the module's file with the name's range; std's
// test files, std/native and std/internal are no public modules and give
// none. Before #2479, std/time.LayoutErr gave no result from the xo
// checkout's root; before #2489, none from any other workspace.
func TestLSPWorkspaceSymbolStd(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"app/xo.mod":  "module example.com/app\n",
		"app/main.xo": "struct LayoutBox {\n  w: Int\n}\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${LayoutBox{w: 1}.w}\")\n}\n",
	})
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	std := copyStd(t, dir)
	// the line of LayoutErr's name in std/time.xo, 0 based
	src, err := os.ReadFile(filepath.Join(std, "time.xo"))
	if err != nil {
		t.Fatal(err)
	}
	line := -1
	for i, l := range strings.Split(string(src), "\n") {
		if strings.Contains(l, "struct LayoutErr") || strings.Contains(l, "enum LayoutErr") || strings.Contains(l, "type LayoutErr") {
			line = i
			break
		}
	}
	if line < 0 {
		t.Fatal("std/time.xo declares no LayoutErr")
	}
	names := func(root, query string) []string {
		c := startLSPEnv(t, root, "XO_STD="+std)
		c.request("initialize", map[string]any{"rootUri": fileURL(root), "capabilities": map[string]any{}})
		c.notify("initialized", map[string]any{})
		var out []string
		for _, x := range c.request("workspace/symbol", map[string]any{"query": query}).([]any) {
			m := x.(map[string]any)
			loc := m["location"].(map[string]any)
			rel, _ := filepath.Rel(dir, uriPath(t, loc["uri"].(string)))
			s := m["name"].(string) + " " + filepath.ToSlash(rel)
			if m["name"] == "LayoutErr" {
				start := loc["range"].(map[string]any)["start"].(map[string]any)
				s += fmt.Sprintf(":%v %v", start["line"], m["containerName"])
			}
			out = append(out, s)
		}
		return out
	}
	own := []string{"LayoutBox app/main.xo", "LayoutBox.w app/main.xo"}
	errAt := fmt.Sprintf("LayoutErr std/time.xo:%d std/time", line)
	for _, root := range []string{dir, filepath.Join(dir, "app")} {
		got := names(root, "Layout")
		if len(got) < 3 || !slices.Equal(got[:2], own) || !slices.Contains(got[2:], errAt) {
			t.Errorf("workspace/symbol Layout from %s: %v, want %v first, then %s", root, got, own, errAt)
		}
		for _, g := range got[min(2, len(got)):] {
			if !strings.HasPrefix(strings.SplitN(g, " ", 2)[1], "std/") || strings.Contains(g, "_test.xo") || strings.Contains(g, "std/native/") || strings.Contains(g, "std/internal") {
				t.Errorf("workspace/symbol Layout from %s: %q is no public std module's", root, g)
			}
		}
	}
}

// TestLSPImplementation: textDocument/implementation on an interface type
// answers the types that implement it, and on an interface method the
// methods of those types, across the workspace (the open file's package
// and another package that imports it) (task #2316). Before, the request
// was -32601 method not supported.
func TestLSPImplementation(t *testing.T) {
	t.Parallel()
	lib := `pub interface Shape {
  fn area(self) -> Int
}

pub struct Line {
  n: Int
}

pub fn (l: Line) area() -> Int {
  l.n
}

pub struct Label {
  text: Str
}
`
	main := `use example.com/lspimpl/lib

struct Rect {
  w: Int
  h: Int
}

pub fn (r: Rect) area() -> Int {
  r.w * r.h
}

fn main(os: Os) {
  let s: lib.Shape = Rect{w: 2, h: 3}
  os.stdio.println("${s.area()}")
}
`
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspimpl\nedition preview\n", "main.xo": main, "lib/lib.xo": lib})
	c := startLSP(t, dir)
	initRes, _ := c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}}).(map[string]any)
	caps, _ := initRes["capabilities"].(map[string]any)
	if caps["implementationProvider"] != true {
		t.Errorf("implementationProvider = %v, want true", caps["implementationProvider"])
	}
	c.notify("initialized", map[string]any{})
	libURI := fileURL(filepath.Join(dir, "lib", "lib.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": libURI, "languageId": "xo", "version": 1, "text": lib}})
	lineOf := func(src, mark string) int {
		i := strings.Index(src, mark)
		if i < 0 {
			t.Fatalf("no %q in the source", mark)
		}
		return strings.Count(src[:i], "\n")
	}
	got := func(after string) map[string]bool {
		t.Helper()
		l, ch := lspAt(t, lib, after)
		res, _ := c.request("textDocument/implementation", lspPos(libURI, l, ch)).([]any)
		out := map[string]bool{}
		for _, x := range res {
			m, _ := x.(map[string]any)
			u, _ := m["uri"].(string)
			start, _ := m["range"].(map[string]any)["start"].(map[string]any)
			out[fmt.Sprintf("%s:%v", filepath.Base(u), start["line"])] = true
		}
		return out
	}
	wantType := map[string]bool{
		fmt.Sprintf("main.xo:%d", lineOf(main, "struct Rect")):   true,
		fmt.Sprintf("lib.xo:%d", lineOf(lib, "pub struct Line")): true,
	}
	gotType := got("interface Sha")
	if len(gotType) != len(wantType) || !gotType[fmt.Sprintf("main.xo:%d", lineOf(main, "struct Rect"))] || !gotType[fmt.Sprintf("lib.xo:%d", lineOf(lib, "pub struct Line"))] {
		t.Errorf("implementation of Shape = %v, want %v", gotType, wantType)
	}
	wantMethod := map[string]bool{
		fmt.Sprintf("main.xo:%d", lineOf(main, "pub fn (r: Rect) area")): true,
		fmt.Sprintf("lib.xo:%d", lineOf(lib, "pub fn (l: Line) area")):   true,
	}
	gotMethod := got("fn are")
	if len(gotMethod) != len(wantMethod) || !gotMethod[fmt.Sprintf("main.xo:%d", lineOf(main, "pub fn (r: Rect) area"))] || !gotMethod[fmt.Sprintf("lib.xo:%d", lineOf(lib, "pub fn (l: Line) area"))] {
		t.Errorf("implementation of Shape.area = %v, want %v", gotMethod, wantMethod)
	}
}

// TestLSPCallHierarchy: prepareCallHierarchy names the function at the
// cursor; incomingCalls lists the functions that call it, each with its
// call sites, in its own package and the packages that import it (as
// references reach them, task #2313); outgoingCalls lists the functions
// it calls (task #2317, decision 917: Claude Code's LSP tool asks for
// both, and the server answered "method not supported").
// TestLSPVanishedDocumentDir: an open document whose directory is
// deleted without didClose (Claude Code sends none) no longer breaks the
// checks over the open directories: prepareCallHierarchy, references and
// rename on another file answer. Before, each failed with `stat DIR: no
// such file or directory` until the server restarted (task #2342).
func TestLSPVanishedDocumentDir(t *testing.T) {
	t.Parallel()
	lib := "pub fn twice(x: Int) -> Int {\n  x + x\n}\n"
	main := "use example.com/lspgone/lib\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${lib.twice(21)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspgone\n", "main.xo": main, "lib/lib.xo": lib})
	scratch := "fn main(os: Os) uses stdio {\n  os.stdio.println(\"x\")\n}\n"
	gone := writeFiles(t, map[string]string{"main.xo": scratch})
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	goneURI := fileURL(filepath.Join(gone, "main.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": goneURI, "languageId": "xo", "version": 1, "text": scratch}})
	libURI := fileURL(filepath.Join(dir, "lib", "lib.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": libURI, "languageId": "xo", "version": 1, "text": lib}})
	line, ch := lspAt(t, lib, "pub fn tw")
	// both directories exist: the open files check
	c.request("textDocument/hover", lspPos(libURI, line, ch))
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	items, _ := c.request("textDocument/prepareCallHierarchy", lspPos(libURI, line, ch)).([]any)
	if len(items) != 1 {
		t.Fatalf("prepareCallHierarchy at twice after deleting %s: %v, want one item", gone, items)
	}
	res, _ := c.request("callHierarchy/incomingCalls", map[string]any{"item": items[0]}).([]any)
	if len(res) != 1 {
		t.Errorf("incomingCalls of twice: %v, want main", res)
	}
	refs, _ := c.request("textDocument/references", map[string]any{
		"textDocument": map[string]any{"uri": libURI},
		"position":     map[string]any{"line": line, "character": ch},
		"context":      map[string]any{"includeDeclaration": true},
	}).([]any)
	if len(refs) != 2 {
		t.Errorf("references of twice: %v, want the declaration and main's call", refs)
	}
}

func TestLSPCallHierarchy(t *testing.T) {
	t.Parallel()
	lib := "pub fn twice(x: Int) -> Int {\n  add(x, x)\n}\n\nfn add(a: Int, b: Int) -> Int {\n  a + b\n}\n\npub fn four() -> Int {\n  twice(2) + twice(0)\n}\n"
	main := "use example.com/lspch/lib\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${lib.twice(21)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspch\n", "main.xo": main, "lib/lib.xo": lib})
	c := startLSP(t, dir)
	init, _ := c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}}).(map[string]any)
	if caps, _ := init["capabilities"].(map[string]any); caps["callHierarchyProvider"] != true {
		t.Errorf("capabilities: callHierarchyProvider %v, want true", caps["callHierarchyProvider"])
	}
	c.notify("initialized", map[string]any{})
	libURI := fileURL(filepath.Join(dir, "lib", "lib.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": libURI, "languageId": "xo", "version": 1, "text": lib}})
	line, ch := lspAt(t, lib, "pub fn tw")

	items, _ := c.request("textDocument/prepareCallHierarchy", lspPos(libURI, line, ch)).([]any)
	if len(items) != 1 {
		t.Fatalf("prepareCallHierarchy at twice: %v, want one item", items)
	}
	item := items[0].(map[string]any)
	sel := item["selectionRange"].(map[string]any)["start"].(map[string]any)
	if item["name"] != "twice" || item["uri"] != libURI || sel["line"] != float64(0) || sel["character"] != float64(7) {
		t.Errorf("prepareCallHierarchy item: %v, want twice at lib.xo 0:7", item)
	}

	calls := func(method, key string) []string {
		res, _ := c.request(method, map[string]any{"item": item}).([]any)
		var got []string
		for _, r := range res {
			m := r.(map[string]any)
			other := m[key].(map[string]any)
			var at []string
			for _, fr := range m["fromRanges"].([]any) {
				st := fr.(map[string]any)["start"].(map[string]any)
				at = append(at, fmt.Sprintf("%v:%v", st["line"], st["character"]))
			}
			got = append(got, fmt.Sprintf("%s in %s at %s", other["name"], filepath.Base(other["uri"].(string)), strings.Join(at, ",")))
		}
		return got
	}
	if got, want := strings.Join(calls("callHierarchy/incomingCalls", "from"), "; "), "four in lib.xo at 9:2,9:13; main in main.xo at 3:26"; got != want {
		t.Errorf("incomingCalls of twice:\n got %s\nwant %s", got, want)
	}
	if got, want := strings.Join(calls("callHierarchy/outgoingCalls", "to"), "; "), "add in lib.xo at 1:2"; got != want {
		t.Errorf("outgoingCalls of twice:\n got %s\nwant %s", got, want)
	}
}

// TestLSPDiagnosticsVersion (task #2433): publishDiagnostics names the
// version of the text its check read (LSP 3.17), never the document's
// current one, so a client can drop an older text's diagnostics. A
// document opened with a type error (version 1) and changed at once to a
// clean text (version 2): every publish for it carries a version, those
// labelled 1 hold the error and those labelled 2 none, and one labelled 2
// comes. Before, publishes carried no version, and a check of the old
// text that ended after the change looked current (hxo 92b58b9).
func TestLSPDiagnosticsVersion(t *testing.T) {
	t.Parallel()
	good := "fn main(os: Os) uses stdio {\n  os.stdio.println(\"ok\")\n}\n"
	bad := "fn main(os: Os) uses stdio {\n  let n: Int = \"s\"\n  os.stdio.println(\"${n}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspver\n", "main.xo": good})
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": bad}})
	c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 2}, "contentChanges": []any{map[string]any{"text": good}}})
	timeout := time.After(3 * time.Minute)
	for {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				t.Fatal("server closed its output before a version 2 publish")
			}
			if msg["method"] != "textDocument/publishDiagnostics" {
				continue
			}
			p, _ := msg["params"].(map[string]any)
			if p["uri"] != uri {
				continue
			}
			ds, _ := p["diagnostics"].([]any)
			v, ok := p["version"].(float64)
			if !ok {
				t.Fatalf("a publish for the open document has no version: %v", p)
			}
			switch int(v) {
			case 1:
				if len(ds) == 0 {
					t.Fatalf("version 1 (the text with the type error) published no diagnostics")
				}
			case 2:
				if len(ds) != 0 {
					t.Fatalf("version 2 (the clean text) published %v", ds)
				}
				return
			default:
				t.Fatalf("version %v: neither text's", v)
			}
		case <-timeout:
			t.Fatal("no version 2 publish")
		}
	}
}
