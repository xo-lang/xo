package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestLSPStdDeclarations: a std source opened in the editor is never
// checked as user code. Opening a release's lib/xo/std/charset.xo (a
// declaration file, its fns bodyless) checked its directory as a package:
// every declaration was "expected `{` to start the body", and the walk
// put problems on most of std's files. The file of another release's std
// tree, a file of the checker's own std, and a native implementation file
// all get no diagnostics, while a user module beside them still does.
func TestLSPStdDeclarations(t *testing.T) {
	t.Parallel()
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	// another release's std tree: prelude.xo and VERSION mark its root
	other := filepath.Join(t.TempDir(), "tools", "xo-v0.44.0-darwin-arm64", "lib", "xo", "std")
	// a module still split into a declaration file and std/native (charset
	// was, until decision 0588 merged it)
	mod := splitStdModule(t, filepath.Join(root, "std"))
	for _, f := range []string{"prelude.xo", "VERSION", mod + ".xo", "json.xo", "native/" + mod + ".xo"} {
		b, err := os.ReadFile(filepath.Join(root, "std", filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(other, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// a user module whose files sit beside a prelude.xo and VERSION of its
	// own: its xo.mod makes it user code
	bad := "fn main(os: Os) {\n  let x: Int = \"no\"\n  os.stdio.println(\"${x}\")\n}\n"
	dir := writeFiles(t, map[string]string{
		"xo.mod":     "module example.com/lspstd\nedition preview\n",
		"prelude.xo": "fn helper() -> Int {\n  1\n}\n",
		"VERSION":    "0.0.0\n",
		"main.xo":    bad,
	})
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	open := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		uri := fileURL(path)
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": string(b)}})
		return uri
	}
	var std []string
	for _, f := range []string{
		filepath.Join(other, mod+".xo"),
		filepath.Join(other, "json.xo"),
		filepath.Join(other, "native", mod+".xo"),
		filepath.Join(root, "std", mod+".xo"),
	} {
		std = append(std, open(f))
	}
	mainURI := open(filepath.Join(dir, "main.xo"))
	// every publish covers every open document: read them until main.xo's
	// type error, keeping each uri's last
	last := map[string][]any{}
	timeout := time.After(3 * time.Minute)
	for len(last[mainURI]) == 0 {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				t.Fatal("server closed its output")
			}
			if msg["method"] != "textDocument/publishDiagnostics" {
				continue
			}
			p, _ := msg["params"].(map[string]any)
			ds, _ := p["diagnostics"].([]any)
			last[fmt.Sprint(p["uri"])] = ds
		case <-timeout:
			t.Fatalf("no diagnostics of main.xo, a user module beside a prelude.xo (want its type error); got %v", last)
		}
	}
	for _, uri := range std {
		if d, ok := last[uri]; ok && len(d) != 0 {
			t.Errorf("%s: %d diagnostics, want none (a std source): %v", uri, len(d), d[0])
		}
	}
	for uri := range last {
		if uri != mainURI && !slices.Contains(std, uri) {
			t.Errorf("diagnostics published for %s, a file no one opened", uri)
		}
	}
}

// TestLSPStdImplementation: definition and type definition on a std name
// answer its declaration file (std/NAME.xo, as xo type/def do), while
// textDocument/implementation answers its native implementation in
// std/native (task #2471: declaration file for definition, native body
// for implementation). Covers a split module's method (Str.split_where,
// str_split_where in std/native/prelude.xo), a std type (http.Request),
// and an intrinsic with no implementation (Str.len).
func TestLSPStdImplementation(t *testing.T) {
	t.Parallel()
	src := "use std/http\n\nfn main(os: Os) {\n  let parts = \"a b\".split_where(fn(r) { r == ' ' })\n  let req: http.Request = http.new_request(\"GET\", \"/\")\n  os.stdio.println(\"${parts.len()} ${\"ab\".len()} ${req.path}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspimpl\nedition preview\n", "main.xo": src})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c := startLSP(t, dir)
	initRes, _ := c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}}).(map[string]any)
	caps, _ := initRes["capabilities"].(map[string]any)
	if caps["typeDefinitionProvider"] != true {
		t.Errorf("typeDefinitionProvider = %v, want true", caps["typeDefinitionProvider"])
	}
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	// the location's file and the text of its line
	at := func(method, after string) (string, string) {
		t.Helper()
		l, ch := lspAt(t, src, after)
		res := c.request(method, lspPos(uri, l, ch))
		if arr, ok := res.([]any); ok {
			if len(arr) == 0 {
				t.Errorf("%s after %q = %v, want a location", method, after, res)
				return "", ""
			}
			res = arr[0]
		}
		loc, _ := res.(map[string]any)
		u, _ := loc["uri"].(string)
		if u == "" {
			t.Errorf("%s after %q = %v, want a location", method, after, loc)
			return "", ""
		}
		path := filepath.FromSlash(strings.TrimPrefix(u, "file://"))
		if len(path) > 2 && path[0] == '\\' && path[2] == ':' {
			path = path[1:] // file:///C:/x
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		r, _ := loc["range"].(map[string]any)
		start, _ := r["start"].(map[string]any)
		line, _ := start["line"].(float64)
		lines := strings.Split(string(b), "\n")
		if int(line) >= len(lines) {
			t.Fatalf("%s: line %v past the end", u, line)
		}
		return filepath.ToSlash(path), lines[int(line)]
	}
	for _, c := range []struct{ method, after, file, line string }{
		{"textDocument/definition", "\".split_wh", "/std/prelude.xo", "fn (s: Str) split_where["},
		{"textDocument/definition", "http.Requ", "/std/http.xo", "struct Request {"},
		{"textDocument/typeDefinition", "let re", "/std/http.xo", "struct Request {"},
		{"textDocument/definition", "\"ab\".le", "/std/prelude.xo", "fn (s: Str) len()"},
		{"textDocument/implementation", "\".split_wh", "/std/native/prelude.xo", "fn str_split_where["},
		{"textDocument/implementation", "http.Requ", "/std/native/http.xo", "struct Request {"},
	} {
		file, line := at(c.method, c.after)
		if !strings.HasSuffix(file, c.file) || !strings.Contains(line, c.line) {
			t.Errorf("%s after %q = %s %q, want %s with %q", c.method, c.after, file, line, c.file, c.line)
		}
	}
}

// splitStdModule is a std module, other than json, with a declaration file
// and a std/native implementation (not merged, decision 0588), read from
// the tree so a later merge does not break the test.
func splitStdModule(t *testing.T, std string) string {
	t.Helper()
	natives, err := filepath.Glob(filepath.Join(std, "native", "*.xo"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(natives)
	for _, n := range natives {
		m := strings.TrimSuffix(filepath.Base(n), ".xo")
		if m == "json" || m == "prelude" || strings.HasSuffix(m, "_test") {
			continue
		}
		if _, err := os.Stat(filepath.Join(std, m+".xo")); err == nil {
			return m
		}
	}
	t.Skip("no split std module left")
	return ""
}

// xoStdDir is the std the xo under test checks, found as
// compiler/check/locate.xo std_dir finds it: $XO_STD, else lib/xo/std of
// an installed layout, else std beside the binary or in its parent
// directory (a checkout's bin/xo, a release archive's bin/xo).
func xoStdDir(t *testing.T) string {
	t.Helper()
	if e := os.Getenv("XO_STD"); e != "" {
		return e
	}
	exe, err := filepath.EvalSymlinks(xoBin(t))
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(exe) {
		if exe, err = filepath.Abs(exe); err != nil {
			t.Fatal(err)
		}
	}
	d := filepath.Dir(exe)
	for _, c := range []string{filepath.Join(d, "..", "lib", "xo", "std"), filepath.Join(d, "std"), filepath.Join(d, "..", "std")} {
		if _, err := os.Stat(filepath.Join(c, "prelude.xo")); err == nil {
			return filepath.Clean(c)
		}
	}
	t.Fatalf("no std beside %s", exe)
	return ""
}

// TestLSPStdModuleDiagnostics: a file of the checker's own std, open in
// the editor, is checked as the std module it belongs to (as `xo test
// --std-module` checks it, with its test file) and its diagnostics are
// published, so an agent editing std sees its errors (task #898). Before,
// an open std file was only a std copy: never checked, no diagnostics.
// The planted error in std/uuid.xo (a merged module, decision 0588) and
// in the native implementation file of a split module each get a
// diagnostic on their own line; restoring uuid.xo's text clears its.
// The files are the std of the xo under test (xoStdDir): a release's xo
// checks its own lib/xo/std, so errors planted in the checkout's std got
// no diagnostics and the test timed out (task #1080).
func TestLSPStdModuleDiagnostics(t *testing.T) {
	t.Parallel()
	std := xoStdDir(t)
	split := splitStdModule(t, std)
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspstdmod\nedition preview\n", "main.xo": "fn main(os: Os) {\n  os.stdio.println(\"ok\")\n}\n"})
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	bad := "\nfn xw898_bad() -> Int {\n  \"not an int\"\n}\n"
	type doc struct {
		uri  string
		orig string
		line int
	}
	var docs []doc
	for _, f := range []string{"uuid.xo", filepath.Join("native", split+".xo")} {
		b, err := os.ReadFile(filepath.Join(std, f))
		if err != nil {
			t.Fatal(err)
		}
		text := string(b) + bad
		d := doc{uri: fileURL(filepath.Join(std, f)), orig: string(b), line: strings.Count(string(b), "\n") + 1}
		docs = append(docs, d)
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": d.uri, "languageId": "xo", "version": 1, "text": text}})
	}
	last := map[string][]any{}
	// wait until cond holds of the last diagnostics of each uri
	wait := func(what string, cond func() bool) {
		t.Helper()
		timeout := time.After(3 * time.Minute)
		for !cond() {
			select {
			case msg, ok := <-c.msgs:
				if !ok {
					t.Fatal("server closed its output")
				}
				if msg["method"] != "textDocument/publishDiagnostics" {
					continue
				}
				p, _ := msg["params"].(map[string]any)
				ds, _ := p["diagnostics"].([]any)
				last[fmt.Sprint(p["uri"])] = ds
			case <-timeout:
				t.Fatalf("%s: timed out; last diagnostics %v", what, last)
			}
		}
	}
	onLine := func(d doc) bool {
		for _, x := range last[d.uri] {
			m, _ := x.(map[string]any)
			r, _ := m["range"].(map[string]any)
			s, _ := r["start"].(map[string]any)
			if l, ok := s["line"].(float64); ok && (int(l) == d.line || int(l) == d.line+1) {
				return true
			}
		}
		return false
	}
	wait("the planted errors", func() bool { return onLine(docs[0]) && onLine(docs[1]) })
	for _, d := range docs {
		for _, x := range last[d.uri] {
			m, _ := x.(map[string]any)
			r, _ := m["range"].(map[string]any)
			s, _ := r["start"].(map[string]any)
			if l, _ := s["line"].(float64); int(l) != d.line && int(l) != d.line+1 {
				t.Errorf("%s: a diagnostic off the planted lines %d and %d+1: %v", d.uri, d.line, d.line, m)
			}
		}
	}
	c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": docs[0].uri, "version": 2}, "contentChanges": []any{map[string]any{"text": docs[0].orig}}})
	wait("uuid.xo restored", func() bool { d, ok := last[docs[0].uri]; return ok && len(d) == 0 })
}

// TestLSPStdRefsOtherModules: references to a std declaration, asked in
// its std file, include its uses in the other std modules (std/timego.xo
// uses time.Zone.abbreviation_at), as `xo refs --dir=std` finds them. The
// std module's own view holds only the module and its imports, never the
// modules that import it (task #2469, found by the #2463 audit: 16 of 32
// sampled std declarations).
func TestLSPStdRefsOtherModules(t *testing.T) {
	t.Parallel()
	std := xoStdDir(t)
	b, err := os.ReadFile(filepath.Join(std, "time.xo"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	uri := fileURL(filepath.Join(std, "time.xo"))
	c := startLSP(t, repoRoot)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(repoRoot), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	l, ch := lspAt(t, src, "fn (z: Zone) abbreviation_a")
	refs, _ := c.request("textDocument/references", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": l, "character": ch - 1}, "context": map[string]any{"includeDeclaration": false}}).([]any)
	var got []string
	timego := 0
	for _, r := range refs {
		loc, _ := r.(map[string]any)
		u, _ := loc["uri"].(string)
		rng, _ := loc["range"].(map[string]any)
		start, _ := rng["start"].(map[string]any)
		ln, _ := start["line"].(float64)
		got = append(got, fmt.Sprintf("%s:%d", filepath.Base(u), int(ln)+1))
		if strings.HasSuffix(u, "/timego.xo") {
			timego++
		}
	}
	// std/timego.xo uses it four times (xo refs --dir=std)
	if timego < 4 {
		t.Errorf("references to time.Zone.abbreviation_at = %v, want its 4 uses in timego.xo", got)
	}
}

// TestLSPStdRefsTestsAndPrograms: references to a std declaration, asked
// in its std file, include its uses in other std modules' test files and
// in the workspace's programs, as `xo refs --dir=std NAME` and `xo refs
// NAME` at the root list them; the std module's check held neither
// (task #2480: std/testing_test.xo for Zone.abbreviation_at,
// bench/perf/png/main.xo for png.encode).
func TestLSPStdRefsTestsAndPrograms(t *testing.T) {
	t.Parallel()
	std := xoStdDir(t)
	c := startLSP(t, repoRoot)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(repoRoot), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	for _, tc := range []struct{ file, at, want string }{
		{"time.xo", "fn (z: Zone) abbreviation_a", "/std/testing_test.xo"},
		{"png.xo", "pub fn encode(", "/bench/perf/png/main.xo"},
	} {
		b, err := os.ReadFile(filepath.Join(std, tc.file))
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		uri := fileURL(filepath.Join(std, tc.file))
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
		l, ch := lspAt(t, src, tc.at)
		refs, _ := c.request("textDocument/references", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": l, "character": ch - 1}, "context": map[string]any{"includeDeclaration": false}}).([]any)
		var got []string
		found := false
		for _, r := range refs {
			loc, _ := r.(map[string]any)
			u, _ := loc["uri"].(string)
			got = append(got, filepath.Base(u))
			if strings.HasSuffix(u, tc.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("references at %s in std/%s = %v, want a use in %s", tc.at, tc.file, got, tc.want)
		}
	}
}

// TestRefsRealtimeLazyBody: refs (body_words lazy parsing) on a workspace
// holding duplicate or unparsed `uses realtime` functions must not fault
// in check_realtime() on LazyStmt (task #2647).
func TestRefsRealtimeLazyBody(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module rtdup\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "fn dup() -> Int uses realtime { 1 }\nfn dup() -> Int uses realtime { 2 }\nfn other() -> Int { 3 }\n"
	if err := os.WriteFile(filepath.Join(dir, "a.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := command(t, xoBin(t), "refs", "--dir="+dir, "other")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("xo refs on workspace with duplicate uses realtime failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "a.xo:3:") {
		t.Fatalf("expected declaration of other at a.xo:3:, got:\n%s", out)
	}
}
