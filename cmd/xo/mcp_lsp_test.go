package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// The fixture of the xo mcp lookups (decision 0836): two packages, a use
// across them, a non-ASCII line before a use (UTF-16 against byte
// columns), a field, a doc comment and a vet warning.
var mcpLookupFiles = map[string]string{
	"xo.mod": "module example.com/fx\n",
	"lib/lib.xo": `/// A greeting.
pub struct Greeting {
  pub text: Str
}

/// greet: the greeting for name.
pub fn greet(name: Str) -> Greeting {
  Greeting{text: "héllo 😀 " + name}
}

pub fn note(os: Os) -> Str uses fs.read {
  os.fs.read_text("/nonexistent").ok() ?? ""
}
`,
	"app/main.xo": `use example.com/fx/lib

fn main(os: Os) uses stdio {
  let s = "😀😀"; let g = lib.greet("x")
  os.stdio.println("${s} ${g.text}")
  os.stdio.println(lib.greet("y").text)
}
`,
}

// mcpLoc is a location as the mcp tools answer it: 1 based line, byte
// columns.
type mcpLoc struct {
	File              string
	Line, Col, EndCol int
}

// byteCol is the 1 based byte column of the UTF-16 character ch of line
// (0 based) of src.
func byteCol(src string, line, ch int) int {
	lines := strings.Split(src, "\n")
	if line >= len(lines) {
		return 1
	}
	l, units, i := lines[line], 0, 0
	for i < len(l) && units < ch {
		r, n := utf8.DecodeRuneInString(l[i:])
		units += len(utf16.Encode([]rune{r}))
		i += n
	}
	return i + 1
}

// utf16Col is the 0 based UTF-16 character of the 1 based byte column col
// of line (1 based) of src.
func utf16Col(src string, line, col int) int {
	l := strings.Split(src, "\n")[line-1]
	return len(utf16.Encode([]rune(l[:col-1])))
}

func uriPath(t *testing.T, uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		t.Fatal(err)
	}
	return u.Path
}

// lspLoc converts an LSP location of the fixture to an mcpLoc, by the
// test's own UTF-16 arithmetic (not the server's).
func lspLoc(t *testing.T, dir string, loc map[string]any) mcpLoc {
	t.Helper()
	p := uriPath(t, loc["uri"].(string))
	src, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	rng := loc["range"].(map[string]any)
	st, en := rng["start"].(map[string]any), rng["end"].(map[string]any)
	sl, sc := int(st["line"].(float64)), int(st["character"].(float64))
	el, ec := int(en["line"].(float64)), int(en["character"].(float64))
	if sl != el {
		t.Fatalf("a multi-line location: %v", loc)
	}
	rel, _ := filepath.Rel(dir, p)
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		if r2, err := filepath.Rel(r, p); err == nil && !strings.HasPrefix(r2, "..") {
			rel = r2
		}
	}
	// a file of the checker's std: xo mcp names it std/REL (workspace/symbol
	// lists std's declarations, task #2489)
	if r, err := filepath.Rel(xoStd(), p); err == nil && !strings.HasPrefix(r, "..") {
		rel = "std/" + r
	}
	return mcpLoc{File: filepath.ToSlash(rel), Line: sl + 1, Col: byteCol(string(src), sl, sc), EndCol: byteCol(string(src), el, ec)}
}

func mcpLocOf(m map[string]any) mcpLoc {
	n := func(k string) int { f, _ := m[k].(float64); return int(f) }
	f, _ := m["file"].(string)
	return mcpLoc{File: f, Line: n("line"), Col: n("col"), EndCol: n("end_col")}
}

func sortLocs(ls []mcpLoc) []mcpLoc {
	sort.Slice(ls, func(i, j int) bool { return fmt.Sprint(ls[i]) < fmt.Sprint(ls[j]) })
	return ls
}

// at is the 1 based line and byte column of the first occurrence of mark
// in src, plus off bytes.
func at(t *testing.T, src, mark string, off int) (int, int) {
	t.Helper()
	i := strings.Index(src, mark)
	if i < 0 {
		t.Fatalf("no %q", mark)
	}
	i += off
	line := strings.Count(src[:i], "\n") + 1
	return line, i - strings.LastIndex(src[:i], "\n")
}

// TestMCPLookupsMatchLSP: xo mcp's refs, hover, symbols and vet answer
// what xo lsp answers at the same positions (decision 0836 point 5),
// after the one conversion of LSP's 0 based UTF-16 positions to 1 based
// byte columns, which the test does itself.
func TestMCPLookupsMatchLSP(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, mcpLookupFiles)
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	lsp := startLSP(t, dir)
	lsp.request("initialize", map[string]any{"rootUri": fileURL(filepath.Join(dir)), "capabilities": map[string]any{}, "initializationOptions": map[string]any{"hoverDocLinks": false}})
	lsp.notify("initialized", map[string]any{})
	uris := map[string]string{}
	for _, f := range []string{"lib/lib.xo", "app/main.xo"} {
		uris[f] = fileURL(filepath.Join(dir, f))
		lsp.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uris[f], "languageId": "xo", "version": 1, "text": mcpLookupFiles[f]}})
	}
	published := map[string][]map[string]any{}
	for _, f := range []string{"lib/lib.xo", "app/main.xo"} {
		published[f] = lsp.diagnosticsMaps(uris[f])
	}
	mcp, wait := startMCPIn(t, dir)
	mcp.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	defer wait()

	lspPosOf := func(file string, line, col int) map[string]any {
		return lspPos(uris[file], line-1, utf16Col(mcpLookupFiles[file], line, col))
	}

	// refs against references (with the declaration) and definition
	type pos struct {
		file, mark string
		off        int
	}
	refsAt := []pos{
		{"app/main.xo", "lib.greet(\"x\")", 4},
		{"app/main.xo", "g.text", 2},
		{"lib/lib.xo", "fn greet", 3},
		{"lib/lib.xo", "struct Greeting", 7},
	}
	for _, p := range refsAt {
		line, col := at(t, mcpLookupFiles[p.file], p.mark, p.off)
		target := fmt.Sprintf("%s:%d:%d", p.file, line, col)
		params := lspPosOf(p.file, line, col)
		params["context"] = map[string]any{"includeDeclaration": true}
		var want []mcpLoc
		for _, l := range lsp.request("textDocument/references", params).([]any) {
			want = append(want, lspLoc(t, dir, l.(map[string]any)))
		}
		got, isErr := mcp.tool("refs", map[string]any{"target": target})
		if isErr {
			t.Fatalf("refs %s: %v", target, got)
		}
		var have []mcpLoc
		decls := 0
		for _, r := range got["references"].([]any) {
			m := r.(map[string]any)
			have = append(have, mcpLocOf(m))
			if m["declaration"] == true {
				decls++
			}
		}
		if fmt.Sprint(sortLocs(have)) != fmt.Sprint(sortLocs(want)) || len(want) < 2 {
			t.Errorf("refs %s:\n mcp %v\n lsp %v", target, sortLocs(have), sortLocs(want))
		}
		def := lsp.request("textDocument/definition", lspPosOf(p.file, line, col))
		var dl map[string]any
		switch d := def.(type) {
		case []any:
			dl = d[0].(map[string]any)
		case map[string]any:
			dl = d
		}
		if w, g := lspLoc(t, dir, dl), mcpLocOf(got["declaration"].(map[string]any)); w != g || decls != 1 {
			t.Errorf("refs %s: declaration %v (%d marked), lsp definition %v", target, g, decls, w)
		}
	}
	// a name resolves to its declaration's references
	byName, _ := mcp.tool("refs", map[string]any{"target": "greet"})
	l1, c1 := at(t, mcpLookupFiles["lib/lib.xo"], "fn greet", 3)
	byPos, _ := mcp.tool("refs", map[string]any{"target": fmt.Sprintf("lib/lib.xo:%d:%d", l1, c1)})
	if fmt.Sprint(byName["references"]) != fmt.Sprint(byPos["references"]) {
		t.Errorf("refs greet:\n %v\nrefs at the declaration:\n %v", byName["references"], byPos["references"])
	}

	// hover: the fields, joined as the lsp joins them, equal its markdown
	hoverAt := []pos{
		{"app/main.xo", "lib.greet(\"x\")", 4},
		{"app/main.xo", "g.text", 2},
		{"app/main.xo", "let g", 4},
		{"lib/lib.xo", "pub text", 4},
	}
	for _, p := range hoverAt {
		line, col := at(t, mcpLookupFiles[p.file], p.mark, p.off)
		target := fmt.Sprintf("%s:%d:%d", p.file, line, col)
		h := lsp.request("textDocument/hover", lspPosOf(p.file, line, col))
		want := ""
		if hm, ok := h.(map[string]any); ok {
			want = hm["contents"].(map[string]any)["value"].(string)
		}
		got, isErr := mcp.tool("hover", map[string]any{"position": target})
		if isErr {
			t.Fatalf("hover %s: %v", target, got)
		}
		var parts []string
		for _, it := range got["items"].([]any) {
			m := it.(map[string]any)
			if s := m["signature"].(string); s != "" {
				parts = append(parts, "```xo\n"+s+"\n```")
			}
			if d := m["doc"].(string); d != "" {
				parts = append(parts, d)
			}
		}
		if ty, _ := got["type"].(string); len(parts) == 0 && ty != "" {
			parts = append(parts, "```xo\n"+ty+"\n```")
		}
		if g := strings.Join(parts, "\n\n"); g != want || want == "" {
			t.Errorf("hover %s:\n mcp %q\n lsp %q", target, g, want)
		}
	}

	// symbols: workspace/symbol, and documentSymbol flattened
	type sym struct {
		Name, File string
		Line       int
	}
	var wantW []sym
	for _, s := range lsp.request("workspace/symbol", map[string]any{"query": "gree"}).([]any) {
		m := s.(map[string]any)
		l := lspLoc(t, dir, m["location"].(map[string]any))
		wantW = append(wantW, sym{m["name"].(string), l.File, l.Line})
	}
	gotS, _ := mcp.tool("symbols", map[string]any{"query": "gree"})
	var haveW []sym
	for _, s := range gotS["symbols"].([]any) {
		m := s.(map[string]any)
		haveW = append(haveW, sym{m["name"].(string), m["file"].(string), int(m["line"].(float64))})
	}
	if fmt.Sprint(haveW) != fmt.Sprint(wantW) || len(wantW) < 2 {
		t.Errorf("symbols gree:\n mcp %v\n lsp %v", haveW, wantW)
	}
	var wantD []sym
	var walk func(items []any)
	walk = func(items []any) {
		for _, s := range items {
			m := s.(map[string]any)
			sl := m["selectionRange"].(map[string]any)["start"].(map[string]any)
			wantD = append(wantD, sym{m["name"].(string), "lib/lib.xo", int(sl["line"].(float64)) + 1})
			if ch, ok := m["children"].([]any); ok {
				walk(ch)
			}
		}
	}
	walk(lsp.request("textDocument/documentSymbol", map[string]any{"textDocument": map[string]any{"uri": uris["lib/lib.xo"]}}).([]any))
	gotD, _ := mcp.tool("symbols", map[string]any{"file": "lib/lib.xo"})
	var haveD []sym
	for _, s := range gotD["symbols"].([]any) {
		m := s.(map[string]any)
		haveD = append(haveD, sym{m["name"].(string), m["file"].(string), int(m["line"].(float64))})
	}
	if fmt.Sprint(haveD) != fmt.Sprint(wantD) || len(wantD) < 3 {
		t.Errorf("symbols lib/lib.xo:\n mcp %v\n lsp %v", haveD, wantD)
	}

	// vet: the warnings xo lsp published for the open files
	var wantV []string
	for _, f := range []string{"app/main.xo", "lib/lib.xo"} {
		for _, d := range published[f] {
			st := d["range"].(map[string]any)["start"].(map[string]any)
			wantV = append(wantV, fmt.Sprintf("%v %s:%d:%d", d["code"], f, int(st["line"].(float64))+1, byteCol(mcpLookupFiles[f], int(st["line"].(float64)), int(st["character"].(float64)))))
		}
	}
	gotV, _ := mcp.tool("vet", map[string]any{"dirs": []string{"app", "lib"}})
	var haveV []string
	for _, d := range gotV["diagnostics"].([]any) {
		m := d.(map[string]any)
		sp := m["span"].(map[string]any)
		haveV = append(haveV, fmt.Sprintf("%v %v:%d:%d", m["code"], sp["file"], int(sp["line"].(float64)), int(sp["col"].(float64))))
	}
	sort.Strings(wantV)
	sort.Strings(haveV)
	if fmt.Sprint(haveV) != fmt.Sprint(wantV) || len(wantV) == 0 {
		t.Errorf("vet:\n mcp %v\n lsp published %v", haveV, wantV)
	}
}

// TestMCPLookupsSeeDiskEdit: a file changed on disk between two calls is
// read again (decision 0836 point 2): a use added after the first refs
// is in the second, and the repeat with no change answers from the warm
// check.
func TestMCPLookupsSeeDiskEdit(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, mcpLookupFiles)
	mcp, wait := startMCPIn(t, dir)
	defer wait()
	mcp.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	count := func() int {
		t.Helper()
		got, isErr := mcp.tool("refs", map[string]any{"target": "greet"})
		if isErr {
			t.Fatalf("refs greet: %v", got)
		}
		return len(got["references"].([]any))
	}
	before := count()
	start := time.Now()
	if again := count(); again != before {
		t.Fatalf("refs greet repeated: %d, then %d", before, again)
	}
	warm := time.Since(start)
	p := filepath.Join(dir, "app", "main.xo")
	src := strings.Replace(mcpLookupFiles["app/main.xo"], "\n}\n", "\n  os.stdio.println(lib.greet(\"z\").text)\n}\n", 1)
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if after := count(); after != before+1 {
		t.Errorf("refs greet after a use was added on disk: %d, want %d (before %d; warm repeat %v)", after, before+1, before, warm)
	}
	l, c := at(t, src, "greet(\"z\")", 0)
	h, _ := mcp.tool("hover", map[string]any{"position": fmt.Sprintf("app/main.xo:%d:%d", l, c)})
	if items, _ := h["items"].([]any); len(items) != 1 {
		t.Errorf("hover on the added use: %v", h)
	}
}

// TestMCPLookupsUseCheckCache: xo mcp's resident lsp Session checks
// through xo check's module check cache, as xo lsp does (decision 0526):
// a lookup stores the entries of the modules its check checked. compiler/xo
// gave the cache to `xo lsp` alone, so every mcp lookup checked all of std
// and the runtime eagerly: the first refs on a two-file module held 1,447
// MB, 779 MB with the cache (task #2512, heavy.sh c1-2512-bc3).
func TestMCPLookupsUseCheckCache(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	dir := writeFiles(t, mcpLookupFiles)
	// the cache on: a gate exports XO_BACKEND_CACHE=off
	mcp, wait := startMCPEnv(t, dir, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	defer wait()
	mcp.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	l, c := at(t, mcpLookupFiles["app/main.xo"], "greet(", 0)
	if h, isErr := mcp.tool("hover", map[string]any{"position": fmt.Sprintf("app/main.xo:%d:%d", l, c)}); isErr {
		t.Fatalf("hover: %v", h)
	}
	var entries []string
	filepath.WalkDir(cache, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.Contains(filepath.ToSlash(p), "/chk/") {
			entries = append(entries, p)
		}
		return nil
	})
	if len(entries) == 0 {
		t.Errorf("xo mcp's hover stored no module check cache entry under %s: its lookups do not check through xo check's cache", cache)
	}
}

// TestMCPFirstRefsLazyStd: with xo check's record of std in its cache, the
// first refs reads std's declarations from it (the lazy check, decision
// 0526) instead of checking all of std and the runtime: its resident set
// stays well under the eager check's (XO_CHECK_EAGER=1). Before xo mcp had
// the cache both were eager: 1,806 MB each on the Mac; now 1,138 MB
// against 1,806 (task #2512, heavy.sh c1-2512-restest).
func TestMCPFirstRefsLazyStd(t *testing.T) {
	if testing.Short() {
		t.Skip("runs two xo mcp servers' checks (about 1.5 GB eager)")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("reads the resident set from /proc or ps")
	}
	// not parallel: the servers' resident sets are the measure
	cache := t.TempDir()
	dir := writeFiles(t, mcpLookupFiles)
	// xo check writes std's record into the cache
	chk := command(t, xoBin(t), "check", "./...")
	chk.Dir = dir
	// the cache on: a gate exports XO_BACKEND_CACHE=off
	chk.Env = append(chk.Env, "PWD="+dir, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	if out, err := chk.CombinedOutput(); err != nil {
		t.Fatalf("xo check: %v\n%s", err, out)
	}
	first := func(env ...string) int {
		t.Helper()
		mcp, wait := startMCPEnv(t, dir, append([]string{"XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR=" + cache}, env...)...)
		defer wait()
		mcp.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
		if got, isErr := mcp.tool("refs", map[string]any{"target": "greet"}); isErr {
			t.Fatalf("refs greet: %v", got)
		}
		return residentMB(t, mcp.pid)
	}
	lazy := first()
	eager := first("XO_CHECK_EAGER=1")
	t.Logf("resident MB after the first refs: %d with std's record, %d with XO_CHECK_EAGER=1", lazy, eager)
	// Before #2512 made ALL, WORKSPACE and wide_check use lazy std/stdx,
	// lazy was ~1,138 MB against ~1,806 MB eager; after, it is ~186 MB.
	if lazy*4 > eager {
		t.Errorf("the first refs held %d MB against the eager check's %d MB, want at most one quarter: ALL/WORKSPACE/wide_check did not use std's record", lazy, eager)
	}
	if lazy > 512 {
		t.Errorf("the first refs held %d MB with std's record, want at most 512 MB", lazy)
	}
}

// residentMB is process pid's resident set in MB now: /proc on Linux, ps
// on macOS; -1 elsewhere.
func residentMB(t *testing.T, pid int) int {
	t.Helper()
	switch runtime.GOOS {
	case "linux":
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) >= 2 && f[0] == "VmRSS:" {
				kb, _ := strconv.Atoi(f[1])
				return kb / 1024
			}
		}
		t.Fatalf("no VmRSS in /proc/%d/status", pid)
	case "darwin":
		out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
		if err != nil {
			t.Fatal(err)
		}
		kb, _ := strconv.Atoi(strings.TrimSpace(string(out)))
		return kb / 1024
	}
	return -1
}

// TestMCPLookupsFlatAcrossEdits: the in-process tools hold one check per
// view however many times a file changes on disk (task #2500). The
// McpLsp was changed inside Mutex.with, whose closure keeps the value it
// was given (core 5.4), so the views map was shared at every store and
// became a log table (decision 0291) that kept each replaced check: on
// this fixture, refs after each edit added about 1.6 GB (resident MB
// 1806 2918 2929 3501 5084 6666 8250 9833 on the Mac, heavy.sh
// c1-2500-test-before), where it now stays near 2,280 MB
// (c1-2500-test-ab). The loop stops once the bound is passed, so a
// regression costs a few GB, not ten.
func TestMCPLookupsFlatAcrossEdits(t *testing.T) {
	if testing.Short() {
		t.Skip("runs xo mcp checks after seven edits (a few GB before the fix)")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("reads the resident set from /proc or ps")
	}
	// not parallel: the server's resident set is the measure
	dir := writeFiles(t, mcpLookupFiles)
	mcp, wait := startMCPIn(t, dir)
	defer wait()
	mcp.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	p := filepath.Join(dir, "lib", "lib.xo")
	var rss []int
	for i := 0; i <= 7; i++ {
		if i > 0 {
			f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(f, "\n// edit %d\n", i)
			f.Close()
		}
		got, isErr := mcp.tool("refs", map[string]any{"target": "greet"})
		if isErr {
			t.Fatalf("refs greet after edit %d: %v", i, got)
		}
		rss = append(rss, residentMB(t, mcp.pid))
		if i > 2 && rss[i]-rss[2] > 512 {
			break
		}
	}
	t.Logf("resident MB after the first refs and after each edit: %v", rss)
	if last := len(rss) - 1; rss[last]-rss[2] > 512 {
		t.Errorf("xo mcp's resident set grew %d MB from the second edit to edit %d (%v): want at most 512, one check per view", rss[last]-rss[2], last, rss)
	}
}
